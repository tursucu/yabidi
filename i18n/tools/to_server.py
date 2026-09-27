#!/usr/bin/env python3
"""strings.json -> the server's message catalog (api/internal/i18n/messages.gen.json).

strings.json stays the source of truth: edit it, run this script, commit the generated file. The Go package
api/internal/i18n embeds the file and fills the {tokens} after formatting amounts and dates for the user's locale.

Usage:
  python3 i18n/tools/to_server.py            # writes api/internal/i18n/messages.gen.json
  python3 i18n/tools/to_server.py --check    # exit 1 when the file is out of date

Output: {id: {"en": …, "tr": …, "fr": …, "fr-CA": …}} for the surfaces push, email and api.
- Plural entries keep their plural object: en {"one", "other"}, fr and fr-CA {"one", "many", "other"}. Turkish is one
  string (Turkish does not inflect nouns after numbers).
- tr is `trCatalog` when present (the suffix-free Turkish), else `tr`.
- fr-CA is the fr-CA overlay when present, else fr (the server falls back per id, like the app).
- A language missing from an entry is left out; the server falls back to en.
- Sorted keys, 2-space indent, UTF-8 (ensure_ascii False), trailing newline: the output is deterministic.
"""
import argparse, json, os, sys

HERE = os.path.dirname(os.path.abspath(__file__))
ROOT = os.path.normpath(os.path.join(HERE, '..', '..'))
OUT = os.path.join('api', 'internal', 'i18n', 'messages.gen.json')
SURFACES = ('push', 'email', 'api')


def translated(field):
    """A language field of strings.json ({"value"} or {"plural"}) -> text or plural object, or None."""
    if not isinstance(field, dict):
        return None
    if 'plural' in field:
        return dict(field['plural'])
    return field.get('value')


def message(entry):
    out = {'en': entry['en'], 'tr': entry.get('trCatalog') or entry['tr']}
    fr = translated(entry.get('fr'))
    if fr is not None:
        out['fr'] = fr
        overlay = translated(entry.get('fr-CA'))
        out['fr-CA'] = overlay if overlay is not None else fr
    return out


def build(strings):
    catalog = {}
    for entry in strings:
        if entry.get('surface') not in SURFACES:
            continue
        if entry['id'] in catalog:
            raise SystemExit(f"duplicate id: {entry['id']}")
        catalog[entry['id']] = message(entry)
    return catalog


def dump(obj):
    return json.dumps(obj, ensure_ascii=False, indent=2, sort_keys=True) + '\n'


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--src', default=os.path.join(HERE, '..', 'strings.json'))
    ap.add_argument('--out', default=os.path.join(ROOT, OUT))
    ap.add_argument('--check', action='store_true')
    a = ap.parse_args()
    with open(a.src, encoding='utf-8') as f:
        catalog = build(json.load(f))
    content = dump(catalog)
    if a.check:
        old = open(a.out, encoding='utf-8').read() if os.path.exists(a.out) else None
        if old != content:
            print(f'out of date: {OUT} (run python3 i18n/tools/to_server.py)')
            return 1
        return 0
    os.makedirs(os.path.dirname(a.out), exist_ok=True)
    with open(a.out, 'w', encoding='utf-8') as f:
        f.write(content)
    print(f'{OUT}: {len(catalog)} messages')
    return 0


if __name__ == '__main__':
    sys.exit(main())
