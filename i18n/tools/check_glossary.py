#!/usr/bin/env python3
"""Check a glossary translation file against i18n/glossary.json.

Usage: python3 i18n/tools/check_glossary.py <lang> <gl_lang.json>
The file looks like {"lang": "<lang>", "terms": {"<term id>": {"value": "...", "notes": "...", "short": "..."}}}.
"""
import json, os, re, sys

HERE = os.path.dirname(os.path.abspath(__file__))
lang, path = sys.argv[1], sys.argv[2]
base = json.load(open(os.path.join(HERE, '..', 'glossary.json'), encoding='utf-8'))
d = json.load(open(path, encoding='utf-8'))
terms = d.get('terms', {})
errors = []
for t in base:
    v = terms.get(t['id'])
    if not isinstance(v, dict) or not str(v.get('value', '')).strip():
        errors.append(f"{t['id']}: missing value")
        continue
    if t.get('doNotTranslate') and v['value'] != t['en']:
        errors.append(f"{t['id']}: must stay '{t['en']}'")
    if re.search(r'\bYabidi\b', v['value']):
        errors.append(f"{t['id']}: capitalised Yabidi")
    if '!' in v['value']:
        errors.append(f"{t['id']}: exclamation mark")
for e in errors:
    print('ERROR', e)
print(f"{lang}: {len(base)} terms, {len(terms)} given, {len(errors)} errors")
sys.exit(1 if errors else 0)
