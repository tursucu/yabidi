#!/usr/bin/env python3
"""Check App Store metadata drafts in i18n/appstore/*.json against App Store Connect limits.

Usage: python3 i18n/tools/check_appstore.py
Limits (characters): name 30, subtitle 30, promotional text 170, description 4000, keywords 100 (comma-separated,
no spaces after commas), what's new 4000. Also warns when a keyword repeats a word of the name or subtitle.
"""
import glob, json, os, re, sys

LIMITS = {"name": 30, "subtitle": 30, "promotionalText": 170, "description": 4000, "keywords": 100, "whatsNew": 4000}
here = os.path.dirname(os.path.abspath(__file__))
ok = True
for path in sorted(glob.glob(os.path.join(here, '..', 'appstore', '*.json'))):
    d = json.load(open(path, encoding='utf-8'))
    loc = d.get('locale', os.path.basename(path))
    report = []
    for field, limit in LIMITS.items():
        v = d.get(field)
        if v is None:
            report.append(f"missing {field}"); ok = False; continue
        n = len(v)
        flag = '' if n <= limit else '  <-- TOO LONG'
        if flag:
            ok = False
        report.append(f"{field}: {n}/{limit}{flag}")
    kw = d.get('keywords', '')
    if ', ' in kw or kw.startswith(' ') or kw.endswith(' '):
        report.append('keywords: remove spaces after commas'); ok = False
    words = set(re.findall(r"[\w’']+", (d.get('name', '') + ' ' + d.get('subtitle', '')).lower()))
    dup = [k for k in kw.lower().split(',') if k in words]
    if dup:
        report.append(f"keywords repeat name/subtitle words: {dup}"); ok = False
    if '!' in d.get('description', '') + d.get('promotionalText', '') + d.get('subtitle', ''):
        report.append('exclamation mark found (voice rule: none)'); ok = False
    print(f"{loc}: " + '; '.join(report))
sys.exit(0 if ok else 1)
