# Translation brief (for the deferred languages)

Use this to translate yabidi into one more language, by a person or an agent. Waves 2–3 (pt-PT, pl, sv, da, nb, fi, cs, sk, hu, ro, bg, el, hr, sl, et, lv, lt; then is, ga, mt, uk, sr, sq, mk, bs) are deferred until the European launch. Wave 1 (de, fr, it, es, nl) is done and is a good reference for tone and terms.

## Steps for one language

1. **Make the input.** Run `python3 i18n/tools/make_translation_input.py --out /tmp/yb --parts 2`. It writes `txin_part1.jsonl` and `txin_part2.jsonl`, about 660 strings each. Add `--missing <lang>` to get only the strings that are not translated yet.
2. **Translate the glossary first:**
   - Translate every term in `i18n/glossary.json`, using the words your market's banks and fintech apps show. `languages.json` lists them, with the proposed form of address, the CLDR plural categories and a hint for the legal APR term.
   - Write `gl_<lang>.json` as `{"lang": "<lang>", "terms": {"<id>": {"value": "…", "notes": "…", "short": "…"}}}`.
   - Check it with `python3 i18n/tools/check_glossary.py <lang> gl_<lang>.json`.
3. **Translate the strings.** Give each part to its own translator, with the glossary from step 2, and split the output into files of at most 250 strings:
   `{"lang": "<lang>", "strings": {"<id>": {"value": "…", "short": "…"} | {"plural": {…}}}}`.
   Check the files with `python3 i18n/tools/check_translation.py <lang> --in txin_part1.jsonl --out out_1.json out_2.json out_3.json` and fix until it reports 0 errors.
4. **Merge and validate:**
   - Run `python3 i18n/tools/merge_translation.py <lang> --strings out_*.json --glossary gl_<lang>.json`, then `python3 i18n/tools/validate.py`.
   - Add the language to `LANGS` in `tools/to_xcstrings.py` runs when it ships.

Input line format: `{"id", "en", "tr", "c": context, "m": maxChars, "p": placeholder meanings, "pl": 1 if plural, "x": 1 if locale example, "s": surface if not ios, "n": notes}`. For plural entries (`pl: 1`) `en` is `{"one", "other"}` and the output needs exactly the language's CLDR categories.

## Hard rules

1. **Placeholders.** Copy every token exactly, each once: `%@`, `%lld`, `%1$@`, `%2$lld`, `{name}`, `${applicationName}`.
   - You may reorder positional and named tokens.
   - Never attach a case ending or suffix to a token.
   - Keep `**bold**` around the same words.
2. **Names.** "yabidi" is always lowercase, never translated or inflected. "Premium" and Apple names (Face ID, iCloud, App Store, Siri, Apple Account in its local form) stay as they are.
3. **Voice.** Calm, warm and short.
   - No exclamation marks, no emoji, no advice words ("should", "recommend", "best"), no promises.
   - Use sentence case and the form of address in `style.md` §2.
4. **Fixed sentences.** "Simulation, not advice." and "You're talking to AI" are one fixed text each per language (take them from the glossary). App and server must use the identical sentence.
5. **Numbers, money, dates.** These are placeholders the platform formats. Never type currency symbols or separators, except in locale examples (`x: 1`). Adapt locale examples to your market: local currency and amounts, and a local bank or merchant only where the English uses one.
6. **Length.** When your text is more than about 30% over `m`, also give `short`.
7. **Buttons.** Standard buttons use the words iOS uses in your language (Cancel, Done, Edit, Delete, Save, OK, Undo, Settings).
8. **Gender-neutral.** Avoid adjectives and past participles that agree with the user, and use label forms instead.

## Lessons from wave 1

- **Unknown placeholders.** A placeholder can hold a name, amount or month whose gender, case or first sound you can't know. Use label forms: "Budget: %@", "Paid off: %2$lld of %1$lld", "Selected: %lld", "%@: fully funded".
- **Words before a placeholder.** Put no article or preposition that changes form right before one (Italian "il/l’", French "de/d’" before a month). Use a colon.
- **Counts that aren't plural entries.** Use a label form, as in "Unread notifications: %lld".
- **Fallback names.** The `*.fallbackName` strings are inserted into another sentence, so write them to fit the template you wrote.
- **Day of month.** It is a plain integer; add your ordinal marker if the language needs one (German "am %lld.").
- **Statements.** A bank statement and a card statement may be different words in your market.
- **Wording checks:**
  - Check "Add money" (goals), "Overdue", "Minimum payment" and "monthly interest" against local practice, and note in your report where the source assumes Turkish card rules.
  - The app asks for a monthly interest rate today; European lenders quote annual rates.
