#!/usr/bin/env python3
"""Sketch: turn i18n/strings.json into Xcode String Catalogs with English as the source language.

NOT wired into the build. The code refactor runs it once (then edits the catalogs in Xcode, or keeps
strings.json as the source of truth and re-runs it).

Usage:
  python3 i18n/tools/to_xcstrings.py --out /tmp/catalogs [--langs de,fr,it,es,nl,tr] [--min-state machine]

Writes:
  Localizable.xcstrings   surface ios + widget (add the file to BOTH the app and the widget target,
                          because ios/Shared code is compiled into both)
  InfoPlist.xcstrings     surface infoPlist (keys are the Info.plist keys, e.g. NSCameraUsageDescription)
  AppShortcuts.xcstrings  App Shortcut phrases (ids like "intent.addExpense.phrase.add")
Server surfaces (api, email, push) are skipped; the Go refactor embeds strings.json (or a per-language
export) and replaces {name} tokens itself.

Keys are the stable ids ("tx.add.title"), extractionState "manual". Code then uses
  Text("tx.add.title")                         // LocalizedStringKey lookup
  String(localized: "tx.add.title")            // plain String
or Xcode 26 generated symbols (Text(.txAddTitle)) when "Generate String Catalog Symbols" is on.
"""
import argparse, json, os, re, sys

HERE = os.path.dirname(os.path.abspath(__file__))
STATE = {"machine": "needs_review", "reviewed": "translated", "final": "translated"}
XC_LANG = {"pt-PT": "pt-PT", "nb": "nb", "sr": "sr", "zh": "zh-Hans"}  # xcstrings uses BCP 47 codes


def unit(value, state="translated"):
    return {"stringUnit": {"state": state, "value": value}}


def plural_localization(forms, state, entry):
    """Plural forms -> xcstrings. One placeholder: top-level plural variation.
    Several placeholders: a substitution named after the count argument whose forms hold the whole
    sentence (verify in Xcode; if it complains, split the sentence so only the counted phrase varies)."""
    tokens = [p for p in entry.get("placeholders", [])]
    count = next((p for p in tokens if p.get("type") in ("count", "int")), None)
    variations = {cat: unit(text, state) for cat, text in forms.items()}
    if len(tokens) <= 1 or count is None:
        return {"variations": {"plural": variations}}
    arg = count.get("name", "count")
    m = re.match(r"%(\d+)\$", count["token"])
    arg_num = int(m.group(1)) if m else 1
    spec = re.sub(r"^%(\d+\$)?", "", count["token"])
    sub_forms = {cat: unit(text.replace(count["token"], "%arg"), state) for cat, text in forms.items()}
    return {"stringUnit": {"state": state, "value": f"%#@{arg}@"},
            "substitutions": {arg: {"argNum": arg_num, "formatSpecifier": spec, "variations": {"plural": sub_forms}}}}


def build(entries, langs, min_state):
    order = ["machine", "reviewed", "final"]
    catalog = {"sourceLanguage": "en", "strings": {}, "version": "1.0"}
    for e in entries:
        key = e["id"].split("infoPlist.", 1)[-1] if e["surface"] == "infoPlist" else e["id"]
        loc = {}
        en = e["en"]
        loc["en"] = plural_localization(en, "translated", e) if isinstance(en, dict) else unit(en)
        for lang in langs:
            if lang == "tr":
                loc["tr"] = unit(e.get("trCatalog") or e["tr"])  # one form: Turkish does not inflect after numbers
                continue
            t = e.get(lang)
            if not t or order.index(t.get("state", "machine")) < order.index(min_state):
                continue
            state = STATE[t.get("state", "machine")]
            code = XC_LANG.get(lang, lang)
            loc[code] = plural_localization(t["plural"], state, e) if "plural" in t else unit(t["value"], state)
        item = {"extractionState": "manual", "localizations": loc}
        comment = e.get("context", "")
        if e.get("maxChars"):
            comment += f" (max ~{e['maxChars']} chars)"
        item["comment"] = comment
        catalog["strings"][key] = item
    return catalog


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--src", default=os.path.join(HERE, "..", "strings.json"))
    ap.add_argument("--out", required=True)
    ap.add_argument("--langs", default="tr,de,fr,it,es,nl")
    ap.add_argument("--min-state", default="machine", choices=["machine", "reviewed", "final"])
    a = ap.parse_args()
    strings = json.load(open(a.src, encoding="utf-8"))
    langs = [l for l in a.langs.split(",") if l]
    os.makedirs(a.out, exist_ok=True)
    groups = {
        "Localizable.xcstrings": [e for e in strings if e["surface"] in ("ios", "widget") and ".phrase." not in e["id"]],
        "InfoPlist.xcstrings": [e for e in strings if e["surface"] == "infoPlist"],
        "AppShortcuts.xcstrings": [e for e in strings if e["id"].startswith("intent.") and ".phrase." in e["id"]],
    }
    for name, entries in groups.items():
        cat = build(entries, langs, a.min_state)
        if name == "AppShortcuts.xcstrings":
            # App Shortcut phrases are keyed by their English text, not by id.
            cat["strings"] = {v["localizations"]["en"]["stringUnit"]["value"]: {k: x for k, x in v.items() if k != "extractionState"}
                              for v in cat["strings"].values()}
        with open(os.path.join(a.out, name), "w", encoding="utf-8") as f:
            json.dump(cat, f, ensure_ascii=False, indent=2, sort_keys=True)
        print(f"{name}: {len(cat['strings'])} keys")


if __name__ == "__main__":
    sys.exit(main())
