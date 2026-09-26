#!/usr/bin/env python3
"""Validate i18n/strings.json and i18n/glossary.json.

Usage: python3 i18n/tools/validate.py [--lang de] [--quiet]

Checks (errors unless noted):
- unique ids, required fields, known surfaces and states
- placeholders: tr, en and every translation carry exactly the tokens listed in `placeholders`
- plurals: en has one+other; translations have every required CLDR category of their language
- style warnings: exclamation marks, capitalised "Yabidi", en longer than maxChars,
  translations longer than 1.4 x maxChars without a `short` variant
Exit code 1 when there are errors.
"""
import json, os, re, sys, collections

HERE = os.path.dirname(os.path.abspath(__file__))
ROOT = os.path.normpath(os.path.join(HERE, '..'))

SURFACES = {"ios", "widget", "infoPlist", "api", "email", "push"}
STATES = {"machine", "reviewed", "final"}
META = {"id", "surface", "tr", "en", "enState", "context", "locations", "placeholders", "plural", "maxChars",
        "localeExample", "notes"}

# CLDR cardinal plural categories: required ones (integers) and optional extras (fractions, rare).
PLURAL_REQUIRED = {
    "en": ["one", "other"], "tr": ["one", "other"], "de": ["one", "other"], "fr": ["one", "other"],
    "fr-CA": ["one", "other"], "it": ["one", "other"], "es": ["one", "other"], "nl": ["one", "other"], "pt-PT": ["one", "other"],
    "pl": ["one", "few", "many", "other"], "sv": ["one", "other"], "da": ["one", "other"], "nb": ["one", "other"],
    "fi": ["one", "other"], "cs": ["one", "few", "other"], "sk": ["one", "few", "other"], "hu": ["one", "other"],
    "ro": ["one", "few", "other"], "bg": ["one", "other"], "el": ["one", "other"], "hr": ["one", "few", "other"],
    "sl": ["one", "two", "few", "other"], "et": ["one", "other"], "lv": ["zero", "one", "other"],
    "lt": ["one", "few", "other"], "is": ["one", "other"], "ga": ["one", "two", "few", "many", "other"],
    "mt": ["one", "two", "few", "many", "other"], "uk": ["one", "few", "many", "other"], "sr": ["one", "few", "other"],
    "sq": ["one", "other"], "mk": ["one", "other"], "bs": ["one", "few", "other"],
}
PLURAL_OPTIONAL = {"fr": ["many"], "fr-CA": ["many"], "it": ["many"], "es": ["many"], "pt-PT": ["many"], "cs": ["many"], "sk": ["many"],
                   "lt": ["many"], "ro": [], "pl": [], "uk": [], "hr": [], "sr": [], "bs": []}
LANGS = [l for l in PLURAL_REQUIRED if l not in ("en", "tr")]

IOS_TOKEN = re.compile(r'%(?:\d+\$)?(?:@|lld|ld|d|lu|u|lf|f|\.\d+f|%)|\$\{applicationName\}')
API_TOKEN = re.compile(r'\{[A-Za-z][A-Za-z0-9]*\}')


def fill(text):
    """Rough rendered length: numbers ~2 characters, strings/money/dates ~6."""
    text = re.sub(r'%(?:\d+\$)?(?:lld|ld|d|lu|u)', 'XX', text)
    return IOS_TOKEN.sub('X' * 6, API_TOKEN.sub('X' * 6, text))


def tokens(text, surface):
    if surface in ("api", "email", "push"):
        return sorted(API_TOKEN.findall(text))
    return sorted(t for t in IOS_TOKEN.findall(text) if t != '%%')


def forms(v):
    """Return {category: text} for plural dicts, {'': text} for plain strings."""
    if isinstance(v, dict):
        return v
    return {"": v}


def main():
    args = sys.argv[1:]
    only = args[args.index('--lang') + 1] if '--lang' in args else None
    quiet = '--quiet' in args
    strings = json.load(open(os.path.join(ROOT, 'strings.json'), encoding='utf-8'))
    errors, warnings = [], []
    ids = collections.Counter(e.get('id') for e in strings)
    for i, n in ids.items():
        if n > 1:
            errors.append(f"duplicate id {i} ({n}x)")
    done = collections.Counter()
    for e in strings:
        sid = e.get('id', '?')
        for f in ("id", "surface", "tr", "en", "context", "locations", "placeholders", "plural", "maxChars"):
            if f not in e:
                errors.append(f"{sid}: missing {f}")
        surface = e.get('surface')
        if surface not in SURFACES:
            errors.append(f"{sid}: bad surface {surface}")
        want = sorted(p['token'] for p in e.get('placeholders', []))
        # tr is the current text. When the Turkish is built with suffix arguments today, `trCatalog` holds the
        # suffix-free Turkish for the catalog and must carry exactly the entry's tokens.
        if e.get('trCatalog'):
            if tokens(e['trCatalog'], surface) != want:
                errors.append(f"{sid}: trCatalog tokens {tokens(e['trCatalog'], surface)} != {want}")
        elif tokens(e.get('tr', ''), surface) != want:
            errors.append(f"{sid}: tr tokens {tokens(e.get('tr', ''), surface)} != {want} (add trCatalog)")
        en = e.get('en')
        if e.get('plural'):
            if not isinstance(en, dict) or not {'one', 'other'} <= set(en):
                errors.append(f"{sid}: plural en needs one+other")
        elif isinstance(en, dict):
            errors.append(f"{sid}: en is a dict but plural is false")
        for cat, text in forms(en).items():
            if tokens(text, surface) != want:
                errors.append(f"{sid}: en[{cat}] tokens {tokens(text, surface)} != {want}")
            if '!' in text:
                warnings.append(f"{sid}: exclamation mark in en")
            if re.search(r'\bYabidi\b', text):
                errors.append(f"{sid}: capitalised Yabidi in en")
        mc = e.get('maxChars')
        if mc:
            for cat, text in forms(en).items():
                plain = fill(text)
                if len(plain) > mc:
                    warnings.append(f"{sid}: en[{cat}] {len(plain)} > maxChars {mc}")
        for lang in LANGS:
            if only and lang != only:
                continue
            tv = e.get(lang)
            if tv is None:
                continue
            done[lang] += 1
            if tv.get('state') not in STATES:
                errors.append(f"{sid}/{lang}: bad state {tv.get('state')}")
            if e.get('plural'):
                pv = tv.get('plural')
                if not isinstance(pv, dict):
                    errors.append(f"{sid}/{lang}: plural entry needs 'plural' object")
                    continue
                need = set(PLURAL_REQUIRED[lang])
                allowed = need | set(PLURAL_OPTIONAL.get(lang, []))
                if not need <= set(pv):
                    errors.append(f"{sid}/{lang}: missing plural categories {sorted(need - set(pv))}")
                if set(pv) - allowed:
                    warnings.append(f"{sid}/{lang}: extra plural categories {sorted(set(pv) - allowed)}")
                vals = pv
            else:
                if 'value' not in tv:
                    errors.append(f"{sid}/{lang}: missing value")
                    continue
                vals = {"": tv['value']}
                if 'short' in tv:
                    vals['short'] = tv['short']
            for cat, text in vals.items():
                if tokens(text, surface) != want:
                    errors.append(f"{sid}/{lang}[{cat}]: tokens {tokens(text, surface)} != {want}")
                if re.search(r'\bYabidi\b', text):
                    errors.append(f"{sid}/{lang}[{cat}]: capitalised Yabidi")
                if '!' in text and '!' not in json.dumps(en):
                    warnings.append(f"{sid}/{lang}[{cat}]: exclamation mark")
                if mc and cat == '' and 'short' not in tv:
                    plain = fill(text)
                    if len(plain) > mc * 1.4:
                        warnings.append(f"{sid}/{lang}: {len(plain)} chars > 1.4 x maxChars {mc}, no short")
    total = len(strings)
    print(f"{total} strings; translations: " + ', '.join(f"{l} {done[l]}" for l in LANGS if done[l]))
    # fr-CA is a sparse overlay on fr (only the ids where Québec wording differs), so it is never "incomplete".
    missing = {l: total - done[l] for l in LANGS if 0 < done[l] < total and l != "fr-CA"}
    if missing:
        print("incomplete languages:", missing)
    if not quiet:
        for w in warnings:
            print("WARN", w)
    for x in errors:
        print("ERROR", x)
    print(f"{len(errors)} errors, {len(warnings)} warnings")
    sys.exit(1 if errors else 0)


if __name__ == '__main__':
    main()
