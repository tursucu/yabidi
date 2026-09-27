#!/usr/bin/env python3
"""Merge a finished translation into i18n/strings.json and i18n/glossary.json.

Usage:
  python3 i18n/tools/merge_translation.py <lang> --strings out1.json [out2.json ...] [--glossary gl_<lang>.json]

Translation files: {"lang": "<lang>", "strings": {"<id>": {"value": "...", "short": "..."} | {"plural": {...}}}}
Glossary file:     {"lang": "<lang>", "terms": {"<term id>": {"value": "...", "notes": "...", "short": "..."}}}
Every merged value gets "state": "machine". Run tools/validate.py afterwards.
"""
import argparse, json, os

HERE = os.path.dirname(os.path.abspath(__file__))
ROOT = os.path.normpath(os.path.join(HERE, '..'))
LANG_ORDER = ["de", "fr", "fr-CA", "it", "es", "nl", "pt-PT", "pl", "sv", "da", "nb", "fi", "cs", "sk", "hu", "ro", "bg",
              "el", "hr", "sl", "et", "lv", "lt", "is", "ga", "mt", "uk", "sr", "sq", "mk", "bs"]
BASE = ["id", "surface", "tr", "trCatalog", "en", "enState", "context", "locations", "placeholders", "plural", "maxChars",
        "localeExample", "notes"]
GL_BASE = ["id", "group", "pos", "tr", "en", "notes", "doNotTranslate", "designEnumsEn"]


def reorder(e, base):
    o = {k: e[k] for k in base if k in e}
    o.update({L: e[L] for L in LANG_ORDER if L in e})
    o.update({k: v for k, v in e.items() if k not in o})
    return o


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('lang')
    ap.add_argument('--strings', nargs='*', default=[])
    ap.add_argument('--glossary')
    a = ap.parse_args()
    sp = os.path.join(ROOT, 'strings.json')
    strings = json.load(open(sp, encoding='utf-8'))
    by_id = {e['id']: e for e in strings}
    got = {}
    for f in a.strings:
        got.update(json.load(open(f, encoding='utf-8')).get('strings', {}))
    n = 0
    for sid, t in got.items():
        e = by_id.get(sid)
        if not e:
            continue
        if e['plural'] and 'plural' in t:
            e[a.lang] = {"plural": t['plural'], "state": "machine"}
        elif not e['plural'] and 'value' in t:
            e[a.lang] = {"value": t['value'], "state": "machine"}
            if t.get('short') and t['short'] != t['value']:
                e[a.lang]['short'] = t['short']
        else:
            continue
        n += 1
    with open(sp, 'w', encoding='utf-8') as f:
        json.dump([reorder(e, BASE) for e in strings], f, ensure_ascii=False, indent=1)
        f.write('\n')
    print(f"{a.lang}: merged {n} strings; missing {sum(1 for e in strings if a.lang not in e)}")
    if a.glossary:
        gp = os.path.join(ROOT, 'glossary.json')
        glossary = json.load(open(gp, encoding='utf-8'))
        terms = json.load(open(a.glossary, encoding='utf-8')).get('terms', {})
        k = 0
        for t in glossary:
            v = terms.get(t['id'])
            if isinstance(v, dict) and v.get('value'):
                t[a.lang] = {"value": v['value'], "state": "machine",
                             **{x: v[x] for x in ('short', 'notes', 'frCA', 'es419', 'nlBE') if v.get(x)}}
                k += 1
        with open(gp, 'w', encoding='utf-8') as f:
            json.dump([reorder(t, GL_BASE) for t in glossary], f, ensure_ascii=False, indent=1)
            f.write('\n')
        print(f"{a.lang}: glossary {k}/{len(glossary)} terms")


if __name__ == '__main__':
    main()
