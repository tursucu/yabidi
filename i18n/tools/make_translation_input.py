#!/usr/bin/env python3
"""Write compact translation inputs from i18n/strings.json for a translator (human or agent).

Usage: python3 i18n/tools/make_translation_input.py --out <dir> [--parts 2] [--missing <lang>]
Writes <dir>/txin_part1.jsonl … txin_partN.jsonl, one JSON object per line:
  {"id", "en", "tr", "c": context, "m": maxChars, "p": [placeholder meanings], "pl": 1 if plural,
   "x": 1 if locale example, "s": surface when not ios, "n": notes (short)}
--missing <lang> keeps only the strings that have no <lang> field yet.
"""
import argparse, json, math, os

HERE = os.path.dirname(os.path.abspath(__file__))


def compact(e):
    d = {"id": e['id'], "en": e['en'], "tr": e.get('trCatalog') or e['tr'], "c": e['context']}
    if e.get('maxChars'):
        d['m'] = e['maxChars']
    if e.get('placeholders'):
        d['p'] = [f"{p['token']} = {p.get('meaning') or p.get('name')}" + (f" (e.g. {p['example']})" if p.get('example') else '')
                  for p in e['placeholders']]
    if e.get('plural'):
        d['pl'] = 1
    if e.get('localeExample'):
        d['x'] = 1
    if e['surface'] != 'ios':
        d['s'] = e['surface']
    if e.get('notes') and len(e['notes']) < 400:
        d['n'] = e['notes']
    return d


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--src', default=os.path.join(HERE, '..', 'strings.json'))
    ap.add_argument('--out', required=True)
    ap.add_argument('--parts', type=int, default=2)
    ap.add_argument('--missing')
    a = ap.parse_args()
    strings = json.load(open(a.src, encoding='utf-8'))
    if a.missing:
        strings = [e for e in strings if a.missing not in e]
    os.makedirs(a.out, exist_ok=True)
    size = math.ceil(len(strings) / a.parts) if strings else 0
    for i in range(a.parts):
        part = strings[i * size:(i + 1) * size]
        with open(os.path.join(a.out, f"txin_part{i + 1}.jsonl"), 'w', encoding='utf-8') as f:
            for e in part:
                f.write(json.dumps(compact(e), ensure_ascii=False) + '\n')
        print(f"part{i + 1}: {len(part)} strings")


if __name__ == '__main__':
    main()
