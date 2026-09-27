#!/usr/bin/env python3
"""strings.json -> the app's String Catalogs and Swift accessors (English is the source language).

strings.json stays the source of truth: edit it, run this script, commit the generated files. Xcode does not extract
strings from code (SWIFT_EMIT_LOC_STRINGS = NO), so the catalogs change only through this script.

Usage:
  python3 i18n/tools/to_xcstrings.py                   # writes into ios/ (launch set: tr, fr, fr-CA)
  python3 i18n/tools/to_xcstrings.py --check           # exit 1 when the files in ios/ are out of date
  python3 i18n/tools/to_xcstrings.py --langs tr,fr,fr-CA,de --out /tmp/catalogs

Writes (paths relative to the repo root):
  ios/Shared/Localizable.xcstrings         surfaces ios + widget. ios/Shared is in both the app and the widget target.
  ios/Yabidi/InfoPlist.xcstrings           surface infoPlist (keys are Info.plist keys, e.g. NSCameraUsageDescription)
  ios/Yabidi/AppShortcuts.xcstrings        App Shortcut phrases, keyed by the English phrase
  ios/Shared/Model/Strings.generated.swift one LocalizedStringResource accessor per Localizable key

Rules:
- Keys are the stable ids ("tx.add.title"), extractionState "manual". Code uses the accessors, which carry the English
  as default value (shown when a key is missing, e.g. in the SwiftPM model tests that have no catalog):
      Text(.txAddTitle)   String(localized: .txSplitCount(people: 3))   Button(.commonSave) { … }
- Positional placeholders are renumbered so the English source reads %1$, %2$, … in order; every language gets the
  same renumbering and the accessor takes its arguments in that order, labelled with the placeholder names.
- Turkish uses `trCatalog` when present, else `tr`, and is one form (Turkish does not inflect after numbers).
- Plural entries: one placeholder -> plural variations; several -> a substitution on the counting placeholder that
  holds the whole sentence.
- A one-form translation of a plural entry (Turkish) gets the same plural structure as the English, with the same text
  in every plural category of its language, so it compiles into that language's stringsdict like the English. A plain
  translation next to an English stringsdict entry made SwiftUI's Text show the English sentence for keys with a
  substitution (Turkish UI, 27 Sep 2026); ios/YabidiTests/LocalizationPluralTests.swift guards it.
- States: en and tr "translated"; other languages "needs_review" while machine, "translated" once reviewed or final.
- fr-CA is an overlay in strings.json (only where Québec wording differs). The catalog gets a complete fr-CA (fr plus
  the overlay), because iOS does not fall back key by key from fr-CA to fr: a missing key shows the English default.
"""
import argparse, json, os, re, sys

HERE = os.path.dirname(os.path.abspath(__file__))
ROOT = os.path.normpath(os.path.join(HERE, '..', '..'))
LAUNCH_LANGS = "tr,fr,fr-CA"
STATE = {"machine": "needs_review", "reviewed": "translated", "final": "translated"}
# CLDR cardinal plural categories of the catalog languages (a one-form translation fills each of them).
PLURAL_CATEGORIES = {"en": ["one", "other"], "tr": ["one", "other"], "fr": ["one", "many", "other"],
                     "de": ["one", "other"], "it": ["one", "many", "other"], "es": ["one", "many", "other"],
                     "nl": ["one", "other"]}
POS = re.compile(r'%(\d+)\$')
TOKEN = re.compile(r'%(?:\d+\$)?(?:@|lld)')
SWIFT_KEYWORDS = {"as", "break", "case", "catch", "class", "continue", "default", "defer", "do", "else", "enum",
                  "extension", "fallthrough", "false", "for", "func", "guard", "if", "import", "in", "init", "inout",
                  "internal", "is", "let", "nil", "operator", "private", "protocol", "public", "repeat", "return",
                  "self", "static", "struct", "subscript", "super", "switch", "throw", "throws", "true", "try",
                  "var", "where", "while"}


# MARK: - Placeholder order

def text_forms(v):
    """Plain text or plural dict -> list of texts."""
    if isinstance(v, dict):
        return list(v.values())
    return [v]


def english_order(entry):
    """Old positions in the order the English ('other' form) uses them, or None when nothing to renumber."""
    en = entry["en"]
    text = en.get("other") if isinstance(en, dict) else en
    order = []
    for m in POS.finditer(text):
        n = int(m.group(1))
        if n not in order:
            order.append(n)
    # Positions that the English 'other' form skips keep their relative order at the end.
    everything = sorted({int(n) for t in text_forms(en) for n in POS.findall(t)} |
                        {int(n) for p in entry.get("placeholders", []) for n in POS.findall(p["token"])})
    order += [n for n in everything if n not in order]
    if len(order) < 2 or order == sorted(order):
        return None
    return {old: new for new, old in enumerate(order, start=1)}


def renumber(text, mapping):
    if not mapping or text is None:
        return text
    return POS.sub(lambda m: f"%{mapping[int(m.group(1))]}$", text)


def renumber_value(v, mapping):
    if isinstance(v, dict):
        return {k: renumber(t, mapping) for k, t in v.items()}
    return renumber(v, mapping)


def placeholders_in_order(entry, mapping):
    """[(position or None, token after renumbering, placeholder)] sorted by position."""
    out = []
    for p in entry.get("placeholders", []):
        tok = renumber(p["token"], mapping)
        m = POS.match(tok)
        out.append((int(m.group(1)) if m else None, tok, p))
    out.sort(key=lambda x: x[0] or 0)
    return out


# MARK: - Catalog

def unit(value, state="translated"):
    return {"stringUnit": {"state": state, "value": value}}


def plural_localization(forms, state, entry, mapping):
    """Plural forms -> xcstrings. One placeholder: top-level plural variation. Several: a substitution named after the
    counting placeholder whose forms hold the whole sentence."""
    ph = placeholders_in_order(entry, mapping)
    counts = [x for x in ph if x[2].get("type") == "count"] or [x for x in ph if x[2].get("type") == "int"]
    variations = {cat: unit(text, state) for cat, text in forms.items()}
    if len(ph) <= 1 or not counts:
        return {"variations": {"plural": variations}}
    pos, tok, p = counts[0]
    name = p.get("name", "count")
    spec = TOKEN.sub(lambda m: m.group(0).split("$")[-1].lstrip("%"), tok)
    sub_forms = {cat: unit(text.replace(tok, "%arg"), state) for cat, text in forms.items()}
    return {"stringUnit": {"state": state, "value": f"%#@{name}@"},
            "substitutions": {name: {"argNum": pos or 1, "formatSpecifier": spec,
                                     "variations": {"plural": sub_forms}}}}


def localization(value, state, entry, mapping, lang="en"):
    value = renumber_value(value, mapping)
    if isinstance(entry["en"], dict) and not isinstance(value, dict):
        # One form for a plural entry: every plural category of the language gets it (see the module notes).
        value = {cat: value for cat in PLURAL_CATEGORIES.get(lang.split("-")[0], ["one", "other"])}
    if isinstance(value, dict):
        return plural_localization(value, state, entry, mapping)
    return unit(value, state)


def build(entries, langs):
    catalog = {"sourceLanguage": "en", "strings": {}, "version": "1.0"}
    for e in entries:
        key = e["id"].split("infoPlist.", 1)[-1] if e["surface"] == "infoPlist" else e["id"]
        mapping = english_order(e)
        loc = {"en": localization(e["en"], "translated", e, mapping)}
        for lang in langs:
            if lang == "tr":
                loc["tr"] = localization(e.get("trCatalog") or e["tr"], "translated", e, mapping, "tr")
                continue
            t = e.get(lang)
            if not t and "-" in lang:
                # Regional overlay (fr-CA): the catalog gets the full language, because iOS does not fall back from a
                # missing fr-CA key to fr (it shows the English default instead).
                t = e.get(lang.split("-")[0])
            if not t:
                continue
            state = STATE[t.get("state", "machine")]
            loc[lang] = localization(t["plural"] if "plural" in t else t["value"], state, e, mapping, lang)
        item = {"extractionState": "manual", "localizations": loc}
        comment = e.get("context", "")
        if e.get("maxChars"):
            comment += f" (max ~{e['maxChars']} chars)"
        if comment:
            item["comment"] = comment
        if e["surface"] == "infoPlist" and e["id"].endswith("CFBundleDisplayName"):
            item["shouldTranslate"] = False
        catalog["strings"][key] = item
    return catalog


# MARK: - Swift accessors

def camel(identifier):
    parts = re.split(r'[.\-_]', identifier)
    return parts[0] + "".join(p[:1].upper() + p[1:] for p in parts[1:])


def swift_string(text):
    return (text.replace("\\", "\\\\").replace('"', '\\"').replace("\n", "\\n"))


def swift_param(name, used):
    name = re.sub(r'[^A-Za-z0-9_]', '', name) or "value"
    if name[0].isdigit():
        name = "v" + name
    base, n = name, 2
    while name in used:
        name, n = f"{base}{n}", n + 1
    used.add(name)
    return f"`{name}`" if name in SWIFT_KEYWORDS else name


def accessor(e):
    name = camel(e["id"])
    mapping = english_order(e)
    en = renumber_value(e["en"], mapping)
    text = en.get("other") if isinstance(en, dict) else en
    ph = placeholders_in_order(e, mapping)
    doc = text.replace("*/", "* /")
    lines = [f"    /// {line}" for line in doc.split("\n")]
    if not ph:
        default = swift_string(text)
        lines.append(f"    static var {name}: LocalizedStringResource {{")
        lines.append(f"        LocalizedStringResource(\"{e['id']}\", defaultValue: \"{default}\", locale: L10n.locale,"
                     f" bundle: .main)")
        lines.append("    }")
        return lines
    used, params, by_token = set(), [], {}
    for pos, tok, p in ph:
        pname = swift_param(p.get("name") or "value", used)
        ptype = "Int" if tok.endswith("lld") else "String"
        params.append(f"{pname}: {ptype}")
        by_token[tok] = pname.strip("`")
    # Default value: the English with each token replaced by its argument. Interpolation order must equal the
    # positional order, which the renumbering guarantees for the English source.
    pieces, last = [], 0
    seen = []
    for m in TOKEN.finditer(text):
        pieces.append(swift_string(text[last:m.start()].replace("%%", "%")))
        tok = m.group(0)
        if not POS.match(tok) and len(ph) == 1:
            tok = ph[0][1]
        arg = by_token.get(tok)
        if arg is None:
            raise SystemExit(f"{e['id']}: token {m.group(0)} has no placeholder")
        seen.append(tok)
        pieces.append(f"\\({arg})")
        last = m.end()
    pieces.append(swift_string(text[last:].replace("%%", "%")))
    ordered = [tok for _, tok, _ in ph]
    if seen != ordered:
        # The English skips or repeats a placeholder: pass the arguments in positional order instead.
        pieces = [f"\\({by_token[tok]})" for tok in ordered]
    default = "".join(pieces)
    lines.append(f"    static func {name}({', '.join(params)}) -> LocalizedStringResource {{")
    lines.append(f"        LocalizedStringResource(\"{e['id']}\", defaultValue: \"{default}\", locale: L10n.locale,"
                 f" bundle: .main)")
    lines.append("    }")
    return lines


def plural_samples(entries):
    """DEBUG list of every plural entry's accessor with sample arguments (texts "A1", "B2"…, counts 3), for the tests
    that check each language renders its own plural text (ios/YabidiTests/LocalizationPluralTests.swift)."""
    out = ["", "#if DEBUG",
           "/// Testler için: İngilizcesi çoğul olan her anahtar, örnek argümanlarla (metinler \"A1\", \"B2\"…, sayılar 3).",
           "nonisolated enum L10nSamples {",
           "    static var plural: [(key: String, resource: LocalizedStringResource)] {",
           "        ["]
    for e in entries:
        if not isinstance(e["en"], dict):
            continue
        ph = placeholders_in_order(e, english_order(e))
        used, args = set(), []
        for i, (pos, tok, p) in enumerate(ph):
            label = swift_param(p.get("name") or "value", used)
            value = "3" if tok.endswith("lld") else f'"{chr(ord("A") + i)}{i + 1}"'
            args.append(f"{label}: {value}")
        call = f".{camel(e['id'])}({', '.join(args)})" if ph else f".{camel(e['id'])}"
        out.append(f"            (\"{e['id']}\", {call}),")
    out += ["        ]", "    }", "}", "#endif"]
    return out


def swift_file(entries):
    out = ["// Bu dosya üretilir; elle değiştirme. Kaynak: i18n/strings.json, araç: i18n/tools/to_xcstrings.py.",
           "// Her metin Localizable.xcstrings'teki anahtarına bağlanır; varsayılan değer İngilizcedir (katalog yoksa, ör.",
           "// SwiftPM model testlerinde, bu görünür). Kullanım: Text(.txAddTitle), String(localized: .txSplitCount(people: 3)).",
           "",
           "import Foundation",
           "",
           "nonisolated extension LocalizedStringResource {"]
    for i, e in enumerate(entries):
        if i:
            out.append("")
        out += accessor(e)
    out.append("}")
    out += plural_samples(entries)
    return "\n".join(out) + "\n"


# MARK: - Main

def dump(obj):
    return json.dumps(obj, ensure_ascii=False, indent=2, sort_keys=True) + "\n"


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--src", default=os.path.join(HERE, "..", "strings.json"))
    ap.add_argument("--out", help="write every file into this folder instead of ios/")
    ap.add_argument("--langs", default=LAUNCH_LANGS)
    ap.add_argument("--check", action="store_true")
    a = ap.parse_args()
    strings = json.load(open(a.src, encoding="utf-8"))
    langs = [l for l in a.langs.split(",") if l]
    app = [e for e in strings if e["surface"] in ("ios", "widget") and ".phrase." not in e["id"]]
    phrases = [e for e in strings if e["id"].startswith("intent.") and ".phrase." in e["id"]]
    shortcuts = build(phrases, langs)
    # App Shortcut phrases are keyed by their English text, not by id.
    shortcuts["strings"] = {v["localizations"]["en"]["stringUnit"]["value"]: {k: x for k, x in v.items()}
                            for v in shortcuts["strings"].values()}
    files = {
        "ios/Shared/Localizable.xcstrings": dump(build(app, langs)),
        "ios/Yabidi/InfoPlist.xcstrings": dump(build([e for e in strings if e["surface"] == "infoPlist"], langs)),
        "ios/Yabidi/AppShortcuts.xcstrings": dump(shortcuts),
        "ios/Shared/Model/Strings.generated.swift": swift_file(app),
    }
    stale = []
    for rel, content in files.items():
        path = os.path.join(a.out, os.path.basename(rel)) if a.out else os.path.join(ROOT, rel)
        if a.check:
            old = open(path, encoding="utf-8").read() if os.path.exists(path) else None
            if old != content:
                stale.append(rel)
            continue
        os.makedirs(os.path.dirname(path), exist_ok=True)
        with open(path, "w", encoding="utf-8") as f:
            f.write(content)
        print(f"{rel}: {content.count(chr(10))} lines")
    if a.check:
        for rel in stale:
            print(f"out of date: {rel} (run python3 i18n/tools/to_xcstrings.py)")
        return 1 if stale else 0
    return 0


if __name__ == "__main__":
    sys.exit(main())
