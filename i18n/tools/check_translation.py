#!/usr/bin/env python3
"""Check a translation output against its input.

Usage: python3 i18n/tools/check_translation.py <lang> --in <input.jsonl> [<input2.jsonl> ...] --out <output.json> [<output2.json> ...]
Prints errors (must fix) and warnings (review). Exit 1 on errors.
"""
import json, re, sys

PLURAL_REQUIRED = {
    "de": ["one", "other"], "fr": ["one", "other"], "fr-CA": ["one", "other"], "it": ["one", "other"], "es": ["one", "other"],
    "nl": ["one", "other"], "pt-PT": ["one", "other"], "pl": ["one", "few", "many", "other"], "sv": ["one", "other"],
    "da": ["one", "other"], "nb": ["one", "other"], "fi": ["one", "other"], "cs": ["one", "few", "other"],
    "sk": ["one", "few", "other"], "hu": ["one", "other"], "ro": ["one", "few", "other"], "bg": ["one", "other"],
    "el": ["one", "other"], "hr": ["one", "few", "other"], "sl": ["one", "two", "few", "other"], "et": ["one", "other"],
    "lv": ["zero", "one", "other"], "lt": ["one", "few", "other"], "is": ["one", "other"],
    "ga": ["one", "two", "few", "many", "other"], "mt": ["one", "two", "few", "many", "other"],
    "uk": ["one", "few", "many", "other"], "sr": ["one", "few", "other"], "sq": ["one", "other"], "mk": ["one", "other"],
    "bs": ["one", "few", "other"],
}
OPTIONAL = {"fr": ["many"], "fr-CA": ["many"], "it": ["many"], "es": ["many"], "pt-PT": ["many"], "cs": ["many"], "sk": ["many"], "lt": ["many"]}
IOS_TOKEN = re.compile(r'%(?:\d+\$)?(?:@|lld|ld|d|lu|u|lf|f|\.\d+f)|\$\{applicationName\}')
API_TOKEN = re.compile(r'\{[A-Za-z][A-Za-z0-9]*\}')


def toks(text, surface):
    if surface in ("api", "email", "push"):
        return sorted(API_TOKEN.findall(text))
    return sorted(IOS_TOKEN.findall(text))


def main():
    a = sys.argv[1:]
    lang = a[0]
    i_in, i_out = a.index('--in'), a.index('--out')
    ins = a[i_in + 1:i_out] if i_in < i_out else a[i_in + 1:]
    outs = a[i_out + 1:i_in] if i_out < i_in else a[i_out + 1:]
    src = {}
    for f in ins:
        for line in open(f, encoding='utf-8'):
            line = line.strip()
            if line:
                d = json.loads(line)
                src[d['id']] = d
    got = {}
    errors, warns = [], []
    import os
    for f in outs:
        if not os.path.exists(f):
            continue
        try:
            d = json.load(open(f, encoding='utf-8'))
        except Exception as ex:
            errors.append(f"{f}: invalid JSON: {ex}")
            continue
        for k, v in d.get('strings', {}).items():
            got[k] = v
    need = PLURAL_REQUIRED[lang]
    allowed = set(need) | set(OPTIONAL.get(lang, []))
    for sid, s in src.items():
        if sid not in got:
            errors.append(f"{sid}: missing translation")
            continue
        t = got[sid]
        surface = s.get('s', 'ios')
        en = s['en']
        want = toks(en['other'] if isinstance(en, dict) else en, surface)
        if s.get('pl'):
            pv = t.get('plural') if isinstance(t, dict) else None
            if not isinstance(pv, dict):
                errors.append(f"{sid}: plural entry needs {{'plural': {{...}}}}")
                continue
            if set(need) - set(pv):
                errors.append(f"{sid}: missing plural categories {sorted(set(need) - set(pv))}")
            if set(pv) - allowed:
                errors.append(f"{sid}: unexpected plural categories {sorted(set(pv) - allowed)} (allowed {sorted(allowed)})")
            vals = pv
        else:
            if not isinstance(t, dict) or 'value' not in t:
                errors.append(f"{sid}: missing value")
                continue
            vals = {'value': t['value']}
            if 'short' in t:
                vals['short'] = t['short']
        for cat, text in vals.items():
            if not isinstance(text, str) or not text.strip():
                errors.append(f"{sid}[{cat}]: empty")
                continue
            if toks(text, surface) != want:
                errors.append(f"{sid}[{cat}]: tokens {toks(text, surface)} != {want}")
            if '!' in text and '!' not in json.dumps(en):
                errors.append(f"{sid}[{cat}]: exclamation mark")
            if re.search(r'\bYabidi\b', text):
                errors.append(f"{sid}[{cat}]: capitalised Yabidi")
            en_ref = en['other'] if isinstance(en, dict) else en
            if text.count('**') != en_ref.count('**'):
                warns.append(f"{sid}[{cat}]: markdown ** count differs from English")
        m = s.get('m')
        if m and not s.get('pl'):
            plain = IOS_TOKEN.sub('X' * 6, API_TOKEN.sub('X' * 6, t['value']))
            if len(plain) > m * 1.3 and 'short' not in t:
                warns.append(f"{sid}: {len(plain)} chars > 1.3 x m={m}; consider \"short\"")
    extra = sorted(set(got) - set(src))
    if extra:
        warns.append(f"ids not in input (ignored): {extra[:10]}{' …' if len(extra) > 10 else ''}")
    for w in warns:
        print("WARN", w)
    for e in errors:
        print("ERROR", e)
    print(f"{lang}: {len(src)} inputs, {len(got)} outputs, {len(errors)} errors, {len(warns)} warnings")
    sys.exit(1 if errors else 0)


if __name__ == '__main__':
    main()
