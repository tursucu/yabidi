# yabidi i18n: strings, glossary, style and translations

Prepared on 26 Sep 2026 for the decision in `docs/decisions/markets-and-localization.md`: the US is the primary market, English becomes the source language, and the app ships in parallel in the US, Canada, Europe and Turkey.

This folder is the source of truth for every user-facing string. The code refactor (27 Sep 2026; phase 1: English source strings, String Catalogs, locale-aware formatting, server texts per locale; phase 2: assistant and voice, widgets, paywall and subscriptions) generates the app catalogs and the server messages from `strings.json`; what is Turkish on purpose and what is left is in `APPLY-TODO.md`.

**Launch set (founder, 27 Sep 2026): the US, Canada and Turkey launch first; Europe comes later.** The launch set is `en` (source), `tr`, `fr` with its `fr-CA` overlay, and the App Store files `en-US`, `en-CA`, `fr-CA` and `tr`. The European languages below are prepared for the later launch.

## Özet (Türkçe)

- **İlk çıkış ABD, Kanada ve Türkiye** (kurucu kararı, 27 Eylül 2026). Bunun için hazır olanlar: İngilizce kaynak, Türkçe, Kanada için Fransızca (`fr` + `fr-CA` farkları) ve App Store metinleri (`en-US`, `en-CA`, `fr-CA`, `tr`). Avrupa dilleri sonraki çıkış için hazırlandı.

- `strings.json`: uygulamanın, widget'ların, izin metinlerinin, bildirimlerin, giriş e-postasının ve kullanıcının gördüğü sunucu metinlerinin tamamı (1596 metin). Her metinde bugünkü Türkçe, yeni İngilizce (ABD) kaynak, çevirmen için bağlam, koddaki yerleri, yer tutucular, çoğul ve uzunluk bilgisi var. Çeviriler dil başına alan olarak ekli ve hepsi `"state": "machine"`, yani ana dili konuşan birinin kontrolünü bekliyor.
- `glossary.json`: 143 terim, her hedef dilde karşılığıyla.
- `style.md`: dil başına hitap önerisi (de "du", fr "vous", it "tu", es "tú", nl "je", tr "sen"…), yerel fintech örnekleriyle. Kararı kurucu verir.
- `appstore/`: ABD için App Store metinleri ve ilk Avrupa dalgası.
- `refactor-hazards.json`: kod dönüşümünde değişmesi gereken 508 yer (birleştirilen cümleler, Türkçe ek mantığı, sabit ₺/TRY, tr_TR, Europe/Istanbul, String alan bileşenler).
- Açık sorular en altta.

## Files

| File | What it is |
|---|---|
| `strings.json` | Every user-facing string with Turkish (current), English (new source), context, code locations, placeholders, plural flag, length hint, and one field per translated language. |
| `excluded.json` | Strings found in the code that are deliberately not translated, with the reason. |
| `glossary.json` | 143 product and finance terms with tr, en and every translated language, plus usage notes. |
| `style.md` | Voice rules for all languages, form of address per language with local fintech evidence, punctuation, capitalisation, gender-neutral wording. |
| `refactor-hazards.json` | Code locations the refactor must change, by kind. |
| `appstore/*.json` | App Store Connect metadata drafts per locale. |
| `tools/validate.py` | Checks `strings.json` (ids, placeholders, plural categories, style). |
| `tools/check_appstore.py` | Checks the App Store drafts against Apple's limits. |
| `tools/to_xcstrings.py` | `strings.json` → `ios/Shared/Localizable.xcstrings`, `ios/Yabidi/InfoPlist.xcstrings`, `ios/Yabidi/AppShortcuts.xcstrings` and the Swift accessors `ios/Shared/Model/Strings.generated.swift`. Run after every edit; `--check` fails when the outputs are stale. |
| `tools/to_server.py` | `strings.json` (surfaces `push`, `email`, `api`) → `api/internal/i18n/messages.gen.json`. `--check` as above. |
| `APPLY-TODO.md` | How the localized code fits together, what stays Turkish on purpose (local assistant parser, suffix helpers, Turkish demo data) and what is left (deferred languages, server rules per country). |
| `tools/translation-brief.md`, `tools/languages.json` | Kit for the deferred languages: steps, hard rules, lessons from wave 1, and per-language address, plural categories, local apps and APR term hints. |
| `tools/make_translation_input.py`, `tools/check_translation.py`, `tools/check_glossary.py`, `tools/merge_translation.py` | Make translator inputs, check a translation or glossary, merge a finished language. |

## Status

**1596 strings** (after the code refactor and the email design, 27 Sep 2026) · 54 plural · 350 with placeholders · 19 locale examples · 143 glossary terms · 465 excluded items · 508 refactor hazards.

| Surface | Strings | What |
|---|---:|---|
| `ios` | 1482 | App screens, including `ios/Shared` model titles, errors, toasts, VoiceOver labels |
| `widget` | 26 | Widget extension (gallery names, widget labels, Control Center) |
| `infoPlist` | 5 | Permission texts and display name (InfoPlist.xcstrings) |
| `push` | 34 | Reminders sent as push and saved as in-app notifications (`api/internal/reminder`) |
| `email` | 19 | Sign-in and email-change code emails (`api/internal/sender`) |
| `api` | 30 | Other server text users see: chat errors and quota, disclaimer, refusal, stored default titles and notes, category names |

| Language | Wave | Strings translated | Glossary | App Store | State |
|---|---|---:|---:|---|---|
| English (`en`, source) | launch | 1596/1596 | 143/143 | en-US, en-CA | machine (needs US copy review) |
| Turkish (`tr`, current) | launch | 1596/1596 | 143/143 | tr | current app text; 6 `trCatalog` rewrites |
| French (`fr`) | launch (Canada) | 1596/1596 | 143/143 | fr-CA, fr-FR | machine (complete) |
| French, Canada (`fr-CA`) | launch (Canada) | 242 overrides on `fr` | 22 `frCA` notes | fr-CA | machine (overlay; falls back to `fr`) |
| German (`de`) | 1 | 1279/1596 | 143/143 | de-DE | machine (317 strings added or rewritten since wave 1 still to translate) |
| Italian (`it`) | 1 | 1279/1596 | 143/143 | it | machine (317 strings added or rewritten since wave 1 still to translate) |
| Spanish (Spain) (`es`) | 1 | 1279/1596 | 143/143 | es-ES | machine (317 strings added or rewritten since wave 1 still to translate) |
| Dutch (`nl`) | 1 | 1279/1596 | 143/143 | nl-NL | machine (317 strings added or rewritten since wave 1 still to translate) |
| Portuguese (Portugal) (`pt-PT`) | 2 | 0/1596 | 143/143 | – | glossary only; strings deferred |
| Polish (`pl`) | 2 | 0/1596 | 143/143 | – | glossary only; strings deferred |
| Swedish (`sv`) | 2 | 0/1596 | 143/143 | – | glossary only; strings deferred |
| Danish (`da`) | 2 | 0/1596 | 143/143 | – | glossary only; strings deferred |
| Norwegian Bokmål (`nb`) | 2 | 0/1596 | 143/143 | – | glossary only; strings deferred |
| Finnish (`fi`) | 2 | 0/1596 | 0/143 | – | deferred |
| Czech (`cs`) | 2 | 0/1596 | 143/143 | – | glossary only; strings deferred |
| Slovak (`sk`) | 2 | 0/1596 | 143/143 | – | glossary only; strings deferred |
| Hungarian (`hu`) | 2 | 0/1596 | 0/143 | – | deferred |
| Romanian (`ro`) | 2 | 0/1596 | 143/143 | – | glossary only; strings deferred |
| Bulgarian (`bg`) | 2 | 0/1596 | 143/143 | – | glossary only; strings deferred |
| Greek (`el`) | 2 | 0/1596 | 0/143 | – | deferred |
| Croatian (`hr`) | 2 | 0/1596 | 0/143 | – | deferred |
| Slovenian (`sl`) | 2 | 0/1596 | 0/143 | – | deferred |
| Estonian (`et`) | 2 | 0/1596 | 0/143 | – | deferred |
| Latvian (`lv`) | 2 | 0/1596 | 0/143 | – | deferred |
| Lithuanian (`lt`) | 2 | 0/1596 | 0/143 | – | deferred |
| Icelandic (`is`) | 3 | 0/1596 | 0/143 | – | deferred |
| Irish (`ga`) | 3 | 0/1596 | 0/143 | – | deferred |
| Maltese (`mt`) | 3 | 0/1596 | 0/143 | – | deferred |
| Ukrainian (`uk`) | 3 | 0/1596 | 0/143 | – | deferred |
| Serbian (Cyrillic) (`sr`) | 3 | 0/1596 | 0/143 | – | deferred |
| Albanian (`sq`) | 3 | 0/1596 | 0/143 | – | deferred |
| Macedonian (`mk`) | 3 | 0/1596 | 0/143 | – | deferred |
| Bosnian (`bs`) | 3 | 0/1596 | 0/143 | – | deferred |

**Deferred (waves 2–3).** Europe launches after the US, Canada and Turkey, so the remaining languages are deferred (lead, 27 Sep 2026).
- Glossaries are done and merged for pt-PT, pl, sv, da, nb, cs, sk, ro and bg.
- String translations for the deferred languages are not in `strings.json`. Unmerged part-1 drafts (about half the strings, 0 checker errors) exist for cs, da, pl, pt-PT and ro in the session scratchpad.
- To resume, follow `tools/translation-brief.md`.

## File formats

### strings.json

A JSON array, one object per user-facing string, sorted by surface and id.

| Field | Meaning |
|---|---|
| `id` | Stable dotted id: `<area>.<screen or component>.<element>`, e.g. `settings.signOut.confirmTitle`. Never reuse or rename an id; add a new one when the meaning changes. Shared strings live under `common.*` and `model.*`. |
| `surface` | `ios` (app, including `ios/Shared`), `widget` (widget extension), `infoPlist` (permission texts), `push` (reminders sent as push + in-app notification), `email`, `api` (other server text users see: chat errors, stored defaults). |
| `tr` | The current Turkish text, exactly as in the code. Swift interpolations are replaced by the entry's placeholder tokens. |
| `en` | New US English copy, the future source language. For plural entries an object `{"one": …, "other": …}`. |
| `enState` | Review state of the English copy (`machine` until a US English copywriter or the founder approves it). |
| `context` | Where the text appears and what it does, for translators. |
| `locations` | Every `path:line` where the literal (or its pieces) lives today. |
| `placeholders` | `[{token, name, type, source, meaning, example}]`. `source` is the Swift/Go expression today; `example` is a US value. |
| `plural` | `true` when the wording depends on a count. |
| `maxChars` | Length budget hint for tight UI (tabs 12, badges and chips 18, buttons 28 …), `null` when the text wraps. |
| `localeExample` | `true` when the Turkish uses a Turkey-specific example (₺ amounts, Turkish banks or names). The English uses a US example; every language adapts it to its market. |
| `notes` | How the string is built in code today, or anything the refactor or translators must know. |
| `trCatalog` | Only where the Turkish is built today with suffix arguments or helper functions: the suffix-free Turkish to put in the catalog (same tokens as `en`). Otherwise `tr` is the catalog value. |
| `de`, `fr`, `it`, `es`, `nl`, `pt-PT`, … | One field per target language: `{"value": "…", "state": "machine"}`, optionally `"short": "…"` (shorter variant for tight UI). Plural entries: `{"plural": {"one": "…", "few": "…", "other": "…"}, "state": "machine"}` with the CLDR categories of that language. |
| `fr-CA` | Sparse overlay on `fr` for Canada: present only where Québec wording differs (transaction, épicerie, valeur nette, courriel, taux d’intérêt annuel…). iOS falls back from fr-CA to `fr` for every other key. |

**Placeholder syntax depends on the surface.**
- App surfaces (`ios`, `widget`, `infoPlist`) use String Catalog format specifiers: `%@` for strings (including pre-formatted money, dates and percentages), `%lld` for integers. Strings with two or more placeholders use positional forms (`%1$@`, `%2$lld`) so translations can reorder them. A literal percent sign next to placeholders is `%%`. App Shortcut phrases use `${applicationName}`.
- Server surfaces (`push`, `email`, `api`) use named tokens: `{name}`, `{amount}`, `{date}`. The Go code formats values for the user's locale first, then replaces the tokens.

**Plural categories (CLDR, cardinal) each language must provide:**

| Categories | Languages |
|---|---|
| one, other | en, tr, de, nl, sv, da, nb, fi, hu, bg, el, et, is, sq, mk |
| one, (many), other | fr, it, es, pt-PT (`many` optional: large round numbers; copy `other`) |
| one, few, (many), other | cs, sk, lt (`many` optional: fractions) |
| one, few, other | ro, hr, sr, bs |
| one, few, many, other | pl, uk |
| one, two, few, other | sl |
| zero, one, other | lv |
| one, two, few, many, other | ga, mt |

Turkish does not inflect nouns after numbers, so `tr` stays one string.

### excluded.json

Strings found in the code that are **not** translated, with the reason: `debug` (previews, DEBUG-only), `log` (logger messages), `parserVocabulary` (words used to match user input), `mockData` (sample data, recreated per country), `identifier`, `developerFacing` (never shown to users), `modelFacing` (prompts and tool descriptions for the AI model), `localeData` (Turkish-only formatting tables). Fields: `text`, `locations`, `reason`, `note`, `surface`.

### glossary.json

About 140 product and finance terms. Fields: `id`, `group`, `pos`, `tr`, `en`, `notes`, optional `doNotTranslate` and `designEnumsEn` (the English draft in `design/enums.json`, kept to show where this glossary differs). One field per language: `{"value": "…", "state": "machine", "notes": "…", "short": "…"}` (fr may add `frCA`, es `es419`, nl `nlBE`).

### refactor-hazards.json

Code patterns the refactor must change (concatenation, Turkish suffix logic, hard-coded ₺/TRY, tr_TR, Europe/Istanbul, String-typed UI parameters, server texts). Fields: `location` (`path:line`), `kind`, `detail`, `area`.

### appstore/*.json

App Store Connect metadata per locale: `name` (≤30), `subtitle` (≤30), `promotionalText` (≤170), `description` (≤4000), `keywords` (≤100, comma-separated, no spaces after commas, no words from the name or subtitle), `whatsNew`, plus `storefronts`, `state` and `notes`. `tools/check_appstore.py` checks the limits.

## Review states

| State | Meaning | Who sets it |
|---|---|---|
| `machine` | AI draft (all translations today, and the English copy). Usable for internal builds and screenshots, not for release. | This task |
| `reviewed` | A native speaker checked it against `style.md`, the glossary, the screen and `maxChars`. | Native reviewer |
| `final` | Approved for release; legal-sensitive strings (disclaimers, subscription, privacy, deletion) also approved by legal. | Founder / legal |

Reviewers change only `value`/`plural`/`short` and `state`. Changing `en` after translations exist resets every language of that id to `machine`.

## From strings.json to the String Catalog (sketch for the code refactor)

`tools/to_xcstrings.py` shows the conversion; it is **not** wired into the build.

```
python3 i18n/tools/to_xcstrings.py --out /tmp/catalogs --langs tr,fr,fr-CA   # launch set; add de,it,es,nl for Europe
# → Localizable.xcstrings (ios + widget), InfoPlist.xcstrings, AppShortcuts.xcstrings
```

1. **Project:** `developmentRegion = en`; `knownRegions` gets every shipped language. Add `Localizable.xcstrings` to **both** the app and the widget target, because `ios/Shared` is compiled into both.
2. **Keys are the ids** (`"tx.add.title"`), `extractionState: manual`, English as the source value, the context as the translator comment. States map `machine → needs_review`, `reviewed/final → translated`.
3. **Code:** replace each literal with its id: `Text("tx.add.title")`, `String(localized: "tx.add.title")`, `LocalizedStringResource("tx.add.title")`, or Xcode 26 generated symbols (`Text(.txAddTitle)`), which also catch typos at compile time. Interpolations become format arguments: `String(localized: "tx.split.count \(n)")` style keys or `String(format: String(localized: "…"), n)`; plural keys use the catalog's plural variations.
4. **Components that take `String`** (YBBadge, YBSectionHeader, YBTextField, YBEmptyState, YBBanner, KVItem, YBChip, showToast…) must take `LocalizedStringResource` (or `LocalizedStringKey`) so literals are localized; enum `title` properties (`Category.title`, `AccountKind.title`, `PlansSection.title`…) return `LocalizedStringResource`. See `refactor-hazards.json` (`kind: stringParam`).
5. **InfoPlist.xcstrings** holds `NSCameraUsageDescription`, `NSFaceIDUsageDescription` and `CFBundleDisplayName` (always "yabidi").
6. **AppShortcuts.xcstrings** holds the Siri phrases (keyed by the English phrase, each containing `${applicationName}`).
7. **Formatting** moves to the user's locale: `Fmt`/`AppClock` stop forcing `tr_TR` and Europe/Istanbul; money uses `Decimal.FormatStyle.Currency` with the account currency (default from the country profile), percentages `.percent`, dates `Date.FormatStyle` without fixed patterns. Turkish suffix helpers run only when the text language is Turkish.
8. **Server:** a small Go package loads `strings.json` (surfaces `push`, `email`, `api`), picks the user's language with **English as the fallback** (today non-English falls back to Turkish), formats amounts and dates with CLDR data, then replaces `{tokens}`. Reminders need the user's locale (not stored today).

Converter outline (what `to_xcstrings.py` does):

```
load strings.json
for each catalog (Localizable: ios+widget, InfoPlist: infoPlist, AppShortcuts: intent.phrase.*):
    catalog = {sourceLanguage: "en", version: "1.0", strings: {}}
    for entry in catalog entries:
        loc = {"en": unit(entry.en) or plural(entry.en)}
        loc["tr"] = unit(entry.trCatalog or entry.tr)   # Turkish: one form, suffix-free where needed
        for lang in selected languages with state >= --min-state:
            loc[lang] = unit(value, state) or plural(forms, state)   # one placeholder: variations.plural
                                                                     # several: substitutions (%#@count@)
        catalog.strings[entry.id] = {comment: context (+maxChars), extractionState: "manual", localizations: loc}
    write catalog as JSON (sorted keys, 2-space indent) → drop into ios/Yabidi/
```

## Refactor watch list (summary)

`refactor-hazards.json` has all 508 items with `path:line`. The ones that break a US launch if missed:

**Formatting is forced to Turkish.**
- `ios/Shared/Model/Formatting.swift:71`: `Fmt.locale = tr_TR` drives every number, money, percent and date string.
- `ios/Shared/Model/Formatting.swift:8-10`: `AppClock` uses tr_TR, Europe/Istanbul and Monday as the first weekday. For a US user, "Today" flips in the afternoon.
- `ios/Shared/Model/Formatting.swift:93`, `:109`, `:149`: money is built as number + NBSP + symbol ("1.250,50 ₺"), percentages as "%82", and time is forced to 24 hours.
- `ios/Shared/Model/Formatting.swift:152-158`: day headers are "Bugün"/"Dün" plus a date glued with ", ".
- `ios/Shared/Model/Models.swift:321`: dates are encoded in Istanbul time. `ios/Shared/Model/FinanceView.swift:16`: the server's time zone is ignored.

**Money defaults to TRY.**
- `ios/Shared/Model/Formatting.swift:91` (`Fmt.money`) and `ios/Shared/Model/AppStore.swift:297` (`store.money`) default to TRY; most calls omit the currency.
- `ios/Yabidi/DesignSystem/Display.swift:426` (YBAmount) and `ios/Shared/Model/Models.swift:118` and `:199` (account and transaction currency) default to TRY; so does `ios/Shared/Model/FinanceProfile.swift:27`.
- `ios/Yabidi/Features/Accounts/AccountsShared.swift:202` hard-codes TRY as the home currency. Card, loan and person debts are always ₺ (`ios/Yabidi/Features/Accounts/AddAccountView.swift:252`, `:278`, `:297`).
- On the server: `api/internal/calc/rates.go:13` (BaseCurrency) and `api/internal/calc/clock.go:9` (Europe/Istanbul).

**Amount input reads Turkish separators.** A US user typing "1,250" gets 1.25.
- `ios/Shared/Model/Rules.swift:52` (`AmountParser.parse`) and `:126` (`normalizeTyping`).
- `ios/Yabidi/Features/Accounts/AccountsShared.swift:148` (`acctParseAmount`).
- Switch parsing and formatting together, or saving an unchanged form turns 17,080.00 into 17.08.

**UI text passed as plain `String` is never localized** (119 `stringParam` items).
- Components: `ios/Yabidi/DesignSystem/Display.swift:33` (YBBadge), `:216` (YBSectionHeader), `:454` (KVItem) and `:570` (SimulationNote default); `ios/Yabidi/DesignSystem/Controls.swift:150` (YBChip) and `:266` (YBTextField); `ios/Yabidi/DesignSystem/Feedback.swift:41` (YBBanner) and `:69` (YBEmptyState); `ios/Yabidi/Navigation/Router.swift:101` (showToast).
- Enum titles: `ios/Shared/Model/Models.swift:15` (Category), `:73` and `:85` (AccountKind), `ios/Shared/Model/PayoffStrategy.swift:12`, `ios/Yabidi/Navigation/Router.swift:143` (PlansSection) and `ios/Yabidi/App/RootView.swift:12` (appearance).
- Launch and lock: `ios/Yabidi/Features/Launch/LaunchView.swift:295` (intro slides) and `ios/Yabidi/Features/Lock/LockView.swift:53` (Face ID reason).
- `ios/Yabidi/App/AppIntents.swift:20`: the Siri default title "Harcama" is saved as data.

**Turkish suffix logic** (34 items) must run only for Turkish.
- Helpers: `ios/Shared/Model/Rules.swift:182` (TurkishSuffix), `ios/Yabidi/Features/Assistant/AssistantSupport.swift:155` (AsstTurkish), `ios/Yabidi/Features/Transactions/TxComponents.swift:129` (TxTurkish).
- `ios/Yabidi/Features/Home/HomeView.swift:146`, `:157` and `:391` pass suffixes as extra format arguments; `trCatalog` gives suffix-free Turkish for these.
- `ios/Yabidi/App/AppIntents.swift:40`: the Siri phrase glues "’ye" to the app name.

**Sentences built from pieces** (68 `concatenation` items).
- `ios/Yabidi/DesignSystem/TransactionRow.swift:91` ("Transfer · " + date).
- `ios/Shared/Model/Models.swift:205` ("Taksit c/t").
- `ios/Shared/Model/Rules.swift:369` (chart axis "bin"/"mn" + ₺).
- Celebration messages in Plans.
- Every server reminder in `api/internal/reminder/text.go:50-141`.

`strings.json` gives whole-sentence templates for all of these.

**Assistant and language plumbing.**
- `ios/Yabidi/Features/Assistant/AssistantModel.swift` and `AssistantParser.swift`: the Assistant tab runs a local, Turkish-only rule-based parser for every typed message. English users need the server assistant wired in.
- `ios/Yabidi/Services/ChatProtocol.swift:28`: the chat locale defaults to "tr-TR".
- `ios/Yabidi/Services/PushService.swift:154`: the push locale falls back to "tr".
- `ios/Yabidi.xcodeproj/project.pbxproj:167`: `developmentRegion = tr`.

**The server writes Turkish text into user data.**
- `api/internal/calc/balance.go:307` and `:351-363`: default transaction titles ("… ödemesi", "… transferi", "Gelir").
- `api/graph/finance_views_ops.go:602-686`: account defaults ("Nakit", "Elle güncelleniyor", "Aracı kurum", "Kişisel", "Faizsiz · …").
- `ios/Yabidi/Features/Accounts/AddAccountView.swift:511-512` parses "Faizsiz · " and "tarih yok" back out of the note. Store structured fields instead of text.

**Server language fallback is Turkish.**
- `api/internal/chat/handler.go:339-349` (`normalizeLocale`, `isEnglish`) and `api/internal/chat/prompt_en.go:83`: every non-English locale (de-DE, fr-FR…) is mapped to tr-TR, so a German user gets Turkish replies and errors.
- `api/internal/reminder/scheduler.go:110`: reminders have no user locale at all.
- `api/internal/reminder/text.go:33-48`: Turkish money and percent formatting.
- `api/internal/sender/resend.go:81` and `:87`: the email has no locale parameter and a hard-coded `lang="tr"`.
- `api/internal/textfmt/textfmt.go:9`: chat money tokens exist only for TRY.
- `api/internal/chat/prompt_en.go:25` and `:66` say "This is a simulation, not advice.", while the app says "Simulation, not advice.". Align them.

**Layouts that clip longer languages.**
- `ios/Yabidi/DesignSystem/Display.swift:478`: BarRow's 56 pt label.
- `ios/Yabidi/Features/Launch/LaunchView.swift:37`: the intro carousel's fixed 380 pt height.

## Open questions for the founder

1. **Form of address per language** (`style.md` §2). The proposal:
   - Informal: de du, it tu, es tú, nl je, pt-PT tu, pl ty, sv/da/nb du, fi sinä, hu te, ro tu, bg ти, lv tu, et sina.
   - Formal: fr vous (France and Québec), cs/sk vy, el εσείς, hr/sl vi, lt jūs.
   - Approve or change before native review starts.
2. **English names that differ from the design drafts in `design/enums.json`:**
   - "Transportation", not "Transport".
   - "Housing", not "Home & rent".
   - "Review", not "Check this".
   - "Overdue" everywhere.

   The tab stays "Summary", as in the design. If you approve, the design file is updated to match.
3. **Interest rate input.** The app asks for a **monthly** rate (Turkish convention).
   - The US, Canada and the EU quote an annual rate (APR, effektiver Jahreszins, TAEG, TAE, JKP).
   - The strings mark these places with notes, but the APR variants and the conversion need a product decision and an engine change.
   - The legal "effective" annual rates (effektiver Jahreszins, TAEG, TAE) include compounding and fees. The rate the engine actually needs is the nominal one (Italy: TAN, Spain: TIN), converted to monthly as (1 + annual)^(1/12) − 1 when the input is an effective rate.
4. **Turkish-market rules shown in the UI:**
   - The minimum payment default is 20%.
   - The card-usage warning fires at 80%.
   - Quick amounts are 500 / 1,000 / 2,000, and "≤ 500 means cash" in the assistant.

   Should these come from the country profile (`spec/countries`)?
5. **Claims the product doesn't back up yet.**
   - Paywall: unlimited document reading, multi-currency with live rates, "advanced simulations and reports", iCloud backup, and a hard-coded 7-day trial and lira prices.
   - Onboarding: a summary when a statement closes.
   - Launch slide: receipt photos (sample data only today).

   The App Store drafts avoid all of them. Change the in-app copy, hide these items, or ship the features first?
6. **The assistant is not the AI yet.**
   - The Assistant tab runs a local rule-based parser that only understands Turkish. English, German and other users can't type expenses until the server assistant is wired in.
   - On the server, `normalizeLocale` turns every non-English locale into Turkish.
   - The chat policy items are also missing from the app: the "You're talking to AI" header, the consent screen before the first message, and the per-message "Report" button (EU AI Act art. 50). Their wording is in the glossary; the screens still need to be built.
7. **Text the server stores in Turkish.**
   - Default titles ("… ödemesi", "… transferi").
   - Account notes and institutions ("Faizsiz · …", "Elle güncelleniyor", "Kişisel", "Aracı kurum").

   These are written into user data and never change language. Proposal: store keys or structured fields and let each client render them.
8. **One disclaimer.** The server's English says "This is a simulation, not advice."; the app says "Simulation, not advice.". Proposal: the short one everywhere.
9. **Goal projections** (months to goal, monthly amount) have no "Simulation, not advice." next to them (`PlanGoalsSection.swift:148`, `NewGoalView.swift:241`), unlike debt projections. Add it?
10. **Legal texts** need legal review per market, not just translation:
    - terms, the privacy summary in Settings, subscription and cancellation wording, and account deletion;
    - the relevant laws: US state laws (CCPA/CPRA), GDPR, and Québec's Law 25.
11. **App Store names.** Every locale now follows the positioning "AI-powered personal finance manager".
    - Launch set:
      - en-US and en-CA: "yabidi: AI Money Manager"
      - fr-CA: "yabidi : gestion financière IA"
      - tr: "yabidi: yapay zeka ile bütçe"
    - European drafts, which keep each market's main search term next to AI:
      - de-DE: "yabidi: KI-Haushaltsbuch"
      - fr-FR: "yabidi : gestion de budget IA"
      - it: "yabidi: spese e budget con IA"
      - es-ES: "yabidi: presupuesto con IA"
      - nl-NL: "yabidi: huishoudboekje met AI"
    - Approve the names, or use "yabidi" alone everywhere.
    - "AI" vs "IA": decide per language once, everywhere (it, es, fr, ro wrote "IA", as the local AI Act texts do).
12. **Canada.** The proposal is one `fr` translation plus `fr-CA` overrides only where a Québec reader would find the word foreign; the glossary lists about 20. `en-CA` is the same as `en-US` apart from spelling. Is that enough, or do you want full fr-CA strings?
13. **Wave 3** (is, ga, mt, uk, sr, sq, mk, bs):
    - Iceland, Ireland and Malta mostly use English apps. Ukrainian, Serbian and the Balkan languages matter more for the diaspora.
    - Confirm the list, and pick Serbian Cyrillic or Latin.
14. **CSV export headers:** localize them, or keep them in English for spreadsheets?
15. **Help and settings texts** name menu paths ("Profile > Data", "Plans > Budget"). They have to match the translated screen names; reviewers should check them together.
