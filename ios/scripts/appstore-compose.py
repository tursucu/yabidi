#!/usr/bin/env python3
"""App Store ekran görüntülerini ve web sitesi görsellerini ham simülatör çekimlerinden kurar (Pillow).

Ham çekimler ios/scripts/snap.sh'ın çıktısıdır: <ekran>-<tema>.png, 1320 × 2868 (iPhone 17 Pro Max). Genelde
ios/scripts/appstore-shots.sh çağırır; elle:

  appstore-compose.py store --locale tr --raw <klasör> --out design/appstore/tr [--theme light|dark] [--ui-lang tr]
  appstore-compose.py web --raw <klasör> --out web/src/assets/screens/en

store: ios/scripts/appstore-captions.json'daki sırayla her ekranı marka zeminine (tasarım tokenları), cihaz
çerçevesine ve üstüne alt yazıyla koyar; zemin ve yazı renkleri temanın görünüşünden (themes.light / themes.dark).
6,9" (1320 × 2868) ve 6,5" (1242 × 2688), alfasız PNG. Arayüz dili mağaza dilinden farklıysa (--ui-lang) görüntüler
taslaktır ve üstünde "DRAFT" etiketi durur.
web: ekranları olduğu gibi (çerçeve sitede CSS ile çizilir) 256 renge sıkıştırıp <ekran>-<light|dark>.png yazar.
"""
import argparse
import json
import os
import sys
from datetime import date

from PIL import Image, ImageDraw, ImageFilter, ImageFont

HERE = os.path.dirname(os.path.abspath(__file__))
ROOT = os.path.dirname(os.path.dirname(HERE))
CAPTIONS = os.path.join(HERE, "appstore-captions.json")
TOKENS = os.path.join(ROOT, "design", "system", "tokens.json")

SIZES = {"6.9": (1320, 2868), "6.5": (1242, 2688)}
WEB_SCREENS = {
    # web adı: ham çekim (snap.sh adı)
    "home": "home",
    "transactions": "transactions",
    "plans-budget": "plans-budget",
    "plans-goals": "plans-goals",
    "plans-debts": "plans-debts",
    "report": "report",
    "assistant": "assistant-chat-dining",
}


# MARK: - Tokenlar


def token_color(name, theme, tokens):
    """Tasarım tokenının rengi ("primary" → "#2B5CF0"); "{on-primary}" gibi göndermeleri çözer."""
    table = {t["name"]: t["value"] for t in tokens["color"]["tokens"]}
    value = table[name][theme]
    while value.startswith("{"):
        value = table[value.strip("{}")][theme]
    return value


def rgb(value):
    value = value.lstrip("#")
    return tuple(int(value[i:i + 2], 16) for i in (0, 2, 4))


# MARK: - Yazı


def load_font(style, size):
    for path in style["fonts"]:
        if os.path.exists(path):
            font = ImageFont.truetype(path, size)
            weight = style.get("weight")
            if weight:
                try:
                    font.set_variation_by_name(weight)
                except (OSError, ValueError):
                    pass
            return font
    sys.exit("alt yazı fontu bulunamadı: " + ", ".join(style["fonts"]))


def text_width(font, text):
    return font.getlength(text)


def wrap(caption, font, max_width):
    """Elle bölünmemişse tek satır; sığmazsa iki satır, satır genişlikleri dengeli. Sığmazsa None."""
    if "\n" in caption:
        lines = [line.strip() for line in caption.split("\n")]
        return lines if all(text_width(font, l) <= max_width for l in lines) else None
    if text_width(font, caption) <= max_width:
        return [caption]
    words = caption.split()
    best = None
    for k in range(1, len(words)):
        a, b = " ".join(words[:k]), " ".join(words[k:])
        wa, wb = text_width(font, a), text_width(font, b)
        if max(wa, wb) > max_width:
            continue
        key = (max(wa, wb), abs(wa - wb))
        if best is None or key < best[0]:
            best = (key, [a, b])
    return best[1] if best else None


def fit_caption(caption, style, width):
    """Alt yazıyı en çok iki satıra sığdırır; gerekirse yazıyı küçültür (uyarıyla)."""
    size = round(style["size"] * width)
    max_width = style["maxWidth"] * width
    minimum = round(style["minSize"] * width)
    while size >= minimum:
        font = load_font(style, size)
        lines = wrap(caption, font, max_width)
        if lines and len(lines) <= 2:
            if size != round(style["size"] * width):
                print(f"  uyarı: \"{caption}\" sığmadı, yazı {size} px", file=sys.stderr)
            return font, lines
        size -= 2
    sys.exit(f"alt yazı iki satıra sığmıyor: {caption!r}")


# MARK: - Çizim


def rounded_mask(size, radius, scale=4):
    """Kenarları yumuşatılmış yuvarlak köşeli dikdörtgen maskesi (4 kat büyük çizip küçültür)."""
    w, h = size
    big = Image.new("L", (w * scale, h * scale), 0)
    ImageDraw.Draw(big).rounded_rectangle((0, 0, w * scale - 1, h * scale - 1), radius=radius * scale, fill=255)
    return big.resize((w, h), Image.LANCZOS)


def device_layer(screen, width, device):
    """Ekranı web sitesindeki çerçeveyle aynı oranlarda saran cihaz (src/components/PhoneScreen.astro):
    kenar %3,2, dış köşe %16,8, ekran köşesi %13,6, en dışta %0,6 açık kenar çizgisi. RGBA döner."""
    bezel = round(device["bezel"] * width)
    sw = width - 2 * bezel
    sh = round(screen.height * sw / screen.width)
    height = sh + 2 * bezel
    layer = Image.new("RGBA", (width, height), (0, 0, 0, 0))
    outer = round(device["outerRadius"] * width)
    layer.paste(Image.new("RGBA", (width, height), rgb(device["edgeColor"]) + (255,)), (0, 0),
                rounded_mask((width, height), outer))
    ring = max(1, round(device["edge"] * width))
    layer.paste(Image.new("RGBA", (width - 2 * ring, height - 2 * ring), rgb(device["bezelColor"]) + (255,)),
                (ring, ring), rounded_mask((width - 2 * ring, height - 2 * ring), outer - ring))
    shot = screen.convert("RGB").resize((sw, sh), Image.LANCZOS)
    layer.paste(shot, (bezel, bezel), rounded_mask((sw, sh), round(device["screenRadius"] * width)))
    return layer


def look(config, theme):
    """Temanın görünüşü: ortak ayarlar + themes.<tema> (cihaz ayarları anahtar anahtar birleşir)."""
    if theme not in config["themes"]:
        sys.exit(f"{CAPTIONS}: '{theme}' teması yok ({', '.join(config['themes'])})")
    specific = config["themes"][theme]
    style = {**config, **specific}
    style["device"] = {**config["device"], **specific.get("device", {})}
    return style


def compose(raw, caption, canvas, style, tokens, draft=None):
    W, H = canvas
    layout = style["layout"]
    theme = style["tokenTheme"]
    background = rgb(token_color(style["background"], theme, tokens))
    ink = rgb(token_color(style["captionColor"], theme, tokens))
    image = Image.new("RGB", (W, H), background)
    draw = ImageDraw.Draw(image)

    # Telefon: sabit genişlikte, tuvalin alt kenarından taşar. Kenar, ekranı sekme çubuğunun hemen üstünden keser
    # (layout.screenCrop): camın arkasında kırılan, aynalanan metin ve tutarlar görünmez; asistanın yazma alanı kalır.
    device = style["device"]
    width = round(layout["deviceWidth"] * W)
    bezel = round(device["bezel"] * width)
    scale = (width - 2 * bezel) / raw.width
    device_top = round(H - layout["screenCrop"] * raw.height * scale - bezel)
    phone = device_layer(raw, width, device)
    x, y = (W - phone.width) // 2, device_top

    # Alt yazı bloğu: her zaman iki satırlık yer, zeminin tepesiyle telefonun arasında ortada; satırlar blokta
    # dikey ortalanır (büyük harf üstü ile son taban çizgisi arası).
    font, lines = fit_caption(caption, style["caption"], W)
    line_height = round(style["caption"]["lineHeight"] * font.size)
    block = 2 * round(style["caption"]["lineHeight"] * round(style["caption"]["size"] * W))
    top = (device_top - block) / 2
    cap = -font.getbbox("H", anchor="ls")[1]
    ink_height = (len(lines) - 1) * line_height + cap
    baseline = top + (block - ink_height) / 2 + cap
    for i, line in enumerate(lines):
        draw.text((W / 2, baseline + i * line_height), line, font=font, fill=ink, anchor="ms")

    # Gölge yalnızca yüzen katmanda, telefonun altında (tasarım sistemi kuralı).
    shadow = style.get("shadow")
    if shadow:
        mask = Image.new("L", (W, H), 0)
        mask.paste(phone.getchannel("A").point(lambda v: round(v * shadow["opacity"])),
                   (x, y + round(shadow["offsetY"] * W)))
        mask = mask.filter(ImageFilter.GaussianBlur(shadow["blur"] * W))
        image.paste(Image.new("RGB", (W, H), rgb(shadow["color"])), (0, 0), mask)
    image.paste(phone, (x, y), phone)

    if draft:
        draft_label(image, draft, style)
    return image


def draft_label(image, text, style):
    """Taslak görüntünün yanlışlıkla yüklenmemesi için üst kenarda etiket."""
    W = image.width
    font = load_font({"fonts": style["caption"]["fonts"], "weight": "Semibold"}, round(0.022 * W))
    pad_x, pad_y = round(0.022 * W), round(0.010 * W)
    tw = text_width(font, text)
    box_h = round(0.022 * W * 1.2) + 2 * pad_y
    x0 = round((W - tw) / 2 - pad_x)
    y0 = round(0.025 * W)
    x1, y1 = round(x0 + tw + 2 * pad_x), y0 + box_h
    overlay = Image.new("RGBA", image.size, (0, 0, 0, 0))
    d = ImageDraw.Draw(overlay)
    d.rounded_rectangle((x0, y0, x1, y1), radius=box_h // 2, fill=(17, 19, 23, 190))
    d.text(((x0 + x1) / 2, (y0 + y1) / 2), text, font=font, fill=(255, 255, 255, 255), anchor="mm")
    image.paste(overlay, (0, 0), overlay)


# MARK: - Komutlar


def load_raw(folder, capture, theme):
    path = os.path.join(folder, f"{capture}-{theme}.png")
    if not os.path.exists(path):
        sys.exit(f"ham çekim yok: {path}")
    return Image.open(path).convert("RGB")


def store(args):
    config = json.load(open(CAPTIONS, encoding="utf-8"))
    tokens = json.load(open(TOKENS, encoding="utf-8"))
    style = look(config, args.theme)
    captions = config["captions"].get(args.locale)
    if not captions:
        sys.exit(f"{CAPTIONS}: '{args.locale}' için alt yazı yok")
    language = args.locale.split("-")[0]
    draft = None
    if args.ui_lang and args.ui_lang != language:
        draft = f"DRAFT · app UI is in '{args.ui_lang}', not '{language}' · do not upload"
    os.makedirs(args.out, exist_ok=True)
    written = []
    for shot in config["shots"]:
        name = shot["file"]
        caption = captions.get(name)
        if not caption:
            sys.exit(f"{CAPTIONS}: {args.locale} › {name} alt yazısı yok")
        raw = load_raw(args.raw, shot["capture"], args.theme)
        for size_name in args.sizes.split(","):
            canvas = SIZES[size_name]
            image = compose(raw, caption, canvas, style, tokens, draft)
            folder = args.out if size_name == "6.9" else os.path.join(args.out, f"iphone-{size_name}")
            os.makedirs(folder, exist_ok=True)
            path = os.path.join(folder, f"{name}.png")
            image.save(path, optimize=True)
            written.append(os.path.relpath(path, ROOT))
        print(f"  {name}: {caption}")
    manifest = {
        "locale": args.locale,
        "market": args.market,
        "uiLanguage": args.ui_lang or language,
        "draft": bool(draft),
        "theme": args.theme,
        "generated": date.today().isoformat(),
        "commit": args.commit,
        "files": written,
    }
    with open(os.path.join(args.out, "manifest.json"), "w", encoding="utf-8") as f:
        json.dump(manifest, f, ensure_ascii=False, indent=2)
        f.write("\n")


def web(args):
    config = json.load(open(CAPTIONS, encoding="utf-8"))
    crop = config["layout"]["screenCrop"]
    os.makedirs(args.out, exist_ok=True)
    for name, capture in WEB_SCREENS.items():
        for theme in ("light", "dark"):
            raw = load_raw(args.raw, capture, theme)
            # Mağaza görüntüleri gibi sekme çubuğunun üstünden kesilir; sitede telefon alta doğru solar
            # (src/components/PhoneScreen.astro). Site görüntüyü derlemede AVIF/WebP'ye ve en çok 900 px
            # genişliğe çevirir; kaynak 256 renkle yeter.
            raw = raw.crop((0, 0, raw.width, round(crop * raw.height)))
            image = raw.quantize(colors=256, method=Image.Quantize.MEDIANCUT, dither=Image.Dither.NONE)
            image.save(os.path.join(args.out, f"{name}-{theme}.png"), optimize=True)
            print(f"  {name}-{theme}")


def main():
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    sub = parser.add_subparsers(dest="command", required=True)
    s = sub.add_parser("store", help="App Store görüntüleri")
    s.add_argument("--locale", required=True, help="mağaza dili: en-US, en-CA, fr-CA, tr")
    s.add_argument("--market", default="", help="örnek veri seti: us, ca, tr (bilgi için)")
    s.add_argument("--raw", required=True, help="ham çekimlerin klasörü")
    s.add_argument("--out", required=True, help="çıktı klasörü (design/appstore/<dil>, koyu: .../<dil>/dark)")
    s.add_argument("--theme", default="light", help="uygulamanın görünüşü ve zemin: light (varsayılan) ya da dark")
    s.add_argument("--ui-lang", default="", help="görüntüdeki arayüzün dili; mağaza dilinden farklıysa taslak")
    s.add_argument("--sizes", default="6.9,6.5", help="6.9 (1320 × 2868) ve/veya 6.5 (1242 × 2688)")
    s.add_argument("--commit", default="", help="çekimin alındığı commit (bilgi için)")
    s.set_defaults(run=store)
    w = sub.add_parser("web", help="web sitesi görselleri")
    w.add_argument("--raw", required=True)
    w.add_argument("--out", required=True, help="web/src/assets/screens/<en|tr>")
    w.set_defaults(run=web)
    args = parser.parse_args()
    args.run(args)


if __name__ == "__main__":
    main()
