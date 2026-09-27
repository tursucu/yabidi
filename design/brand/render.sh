#!/usr/bin/env bash
# Marka PNG'lerini tasarım sistemindeki SVG'lerden üretir (design/system/assets/AppIcon/app-icon-default.svg):
#   design/brand/yabidi-icon-1024.png         kare, köşesiz: Google Workspace ve hesap profil fotoğrafı (sistem daireye kırpar)
#   api/internal/sender/email/yabidi-icon.png 168 × 168, iOS köşeli, şeffaf kenar: e-postadaki 56 pt ikon (3x)
# Gerekenler: Google Chrome (başsız ekran görüntüsü) ve Python 3 + Pillow (PNG sıkıştırma).
# Kullanım: design/brand/render.sh
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
SRC="$ROOT/design/system/assets/AppIcon/app-icon-default.svg"
CHROME="${CHROME:-/Applications/Google Chrome.app/Contents/MacOS/Google Chrome}"
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT

# iOS ikon köşesi: kenarın %22,37'si (1024'te 229).
sed 's|<rect width="1024" height="1024" fill="#2B5CF0"></rect>|<rect width="1024" height="1024" rx="229" ry="229" fill="#2B5CF0"></rect>|' "$SRC" >"$TMP/rounded.svg"
grep -q 'rx="229"' "$TMP/rounded.svg" || { echo "app-icon-default.svg beklenen biçimde değil" >&2; exit 1; }

# render <svg> <kenar px> <çıktı>
render() {
  printf '<!doctype html><html><head><style>html,body{margin:0;padding:0;background:transparent}img{display:block;width:%spx;height:%spx}</style></head><body><img src="file://%s"></body></html>' "$2" "$2" "$1" >"$TMP/page.html"
  "$CHROME" --headless=new --disable-gpu --hide-scrollbars --force-device-scale-factor=1 \
    --window-size="$2,$2" --default-background-color=00000000 --allow-file-access-from-files \
    --screenshot="$TMP/shot.png" "file://$TMP/page.html" >/dev/null 2>&1
  python3 - "$TMP/shot.png" "$3" "$2" <<'PY'
import sys
from PIL import Image
src, dst, size = sys.argv[1], sys.argv[2], int(sys.argv[3])
im = Image.open(src)
assert im.size == (size, size), im.size
# Kare ikonun kenarı opak: alfa kanalı gereksiz.
if im.mode == "RGBA" and im.getextrema()[3] == (255, 255):
    im = im.convert("RGB")
im.save(dst, optimize=True)
print(dst, im.size, im.mode)
PY
}

render "$SRC" 1024 "$ROOT/design/brand/yabidi-icon-1024.png"
render "$TMP/rounded.svg" 168 "$ROOT/api/internal/sender/email/yabidi-icon.png"
