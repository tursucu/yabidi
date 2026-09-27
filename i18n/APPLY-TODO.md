# i18n apply: status and what is left

The code refactor made English (US) the source language, kept Turkish exactly as it was, and added French with the Canadian overlay (`fr`, `fr-CA`).

- Phase 1 (27 Sep 2026): app screens, design system, model layer, the server's reminders and in-app notifications, and the sign-in and email-change emails.
- Phase 2 (27 Sep 2026): assistant and voice (including the AI consent sheet and assistant settings), widgets and Control Center, the paywall, subscription row and subscription errors, and the US and Canadian rules merged from main (frequency, "every 2 weeks", "twice a month", APR, automatic minimum payment). Also the assistant language setting (Turkish, English, French) and account amounts in the account's own currency.

No user-facing Turkish literal is left in the app code except the ones listed in section 1, which are Turkish on purpose.

## Özet (Türkçe)

- Uygulamanın tamamı İngilizce kaynak metinle; Türkçe görünüm aynı kaldı (ekran görüntüleriyle karşılaştırıldı).
- Bilerek Türkçe kalanlar: asistanın yerel ayrıştırıcısı (yalnızca Türkçe; canlıda asistan Claude, örnek veride İngilizce ve Fransızca çipler niyetini taşır), Türkçe ek kuralları, Türkiye örnek verisi, eski kayıtların okuyucuları, DEBUG geliştirici adı.
- Asistan dili ayarı: Otomatik (uygulamanın dili), Türkçe, English, Français. Tanıma, sesli okuma ve sohbet aynı dilde; tanıma hazır değilse indirme ya da dil değiştirme sayfası.
- Almanca, İtalyanca, İspanyolca ve Felemenkçe: kod dönüşümünde eklenen ya da değişen 307 metnin çevirisi eksik (sonraki çıkış).
- Kanada örnek verisi yalnızca İngilizce; fr-CA App Store görselleri v1'de gerekmiyor.
- Kamera izin metni kaldırıldı: v1'de kamerayı kullanan kod yok (belge okuma kapalı).

## How it works (for whoever continues)

- Source of truth: `i18n/strings.json`. After editing it run `python3 i18n/tools/to_xcstrings.py` (writes `ios/Shared/Localizable.xcstrings`, `ios/Yabidi/InfoPlist.xcstrings`, `ios/Yabidi/AppShortcuts.xcstrings` and the accessors in `ios/Shared/Model/Strings.generated.swift`) and `python3 i18n/tools/to_server.py` (writes `api/internal/i18n/messages.gen.json`). Both have `--check`. Then `python3 i18n/tools/validate.py`.
- Swift uses the generated accessors, never string keys: `Text(.homeGreetingMorning)`, `String(localized: .txAddTitle)`, `LocalizedStringResource` parameters in the design system (`YBTextField(label: .addAccountFormBank, …)`). Accessors carry the English default, so the SwiftPM tests and previews show English without the catalog. The widget extension compiles `ios/Shared` too, so the same accessors work there.
- Plural entries: `to_xcstrings.py` gives every language the English plural structure, so a one-form translation (Turkish) is written into each plural category and compiles into that language's stringsdict. A plain Turkish string next to an English stringsdict entry with a substitution made SwiftUI's `Text` show the English sentence at runtime (Summary budget card, 27 Sep 2026); `ios/YabidiTests/LocalizationPluralTests.swift` guards the structure and renders every plural key in tr and en (`L10nSamples`, DEBUG).
- Turkish suffix logic (`TurkishSuffix`, `TxTurkish`, `HomeSuffix`, `acct…Suffix`, `AsstTurkish`) runs only when `L10n.isTurkish`; the Turkish catalog value takes the suffixed word as its argument ("suffix in argument"), every other language gets the plain word. Counts that Turkish writes with a suffix ("2’si") are text arguments: the suffixed word in Turkish, `Fmt.number` elsewhere.
- Money, numbers, percentages and dates: `Fmt` and `ChartAxis` format for `L10n.locale` (device region with the app language). Turkish keeps the design's own style ("1.250,50 ₺", "%82", "15 bin ₺"); other languages use CLDR ("$1,250.50", "1 250,50 $", "82 %", "$15K"). Amounts without a currency use `Fmt.defaultCurrency`: the profile's `baseCurrency` in live mode (set by `AppStore.apply`), the device region's currency until the profile arrives, the market's currency in demo mode. Totals, budgets and plans are server values in the base currency; amounts tied to one account (balance, instalment, minimum payment, upcoming and recurring payments, card limit) use the account's own currency (`AppStore.currency(ofAccount:)`), so switching the base currency never relabels a lira instalment with "$".
- Country and currency: on first load the app sends `country` (App Store storefront, else device region, else US) and `locale`; the server sets `baseCurrency` from the country when the user never chose one (US USD, CA CAD, TR TRY, others USD). Profile › General shows and changes both. The server's market rules (`calc.MarketOf`) come from the profile's `country`, else from the currency, else Turkey.
- Market rules in the finance view (`marketRules`): `interestBasis` (monthly rate in Turkey, APR in the US and Canada; forms and the assistant send `annualInterestPercent` for annual markets), `weekStart` (Sunday in the US and Canada; the weekly summary and its settings row use the week's last day) and `amountUnit` (10 for TRY, 1 for USD and CAD; quick amounts in Add money and the assistant's debt chips are multiples of it, and `Fmt.amountUnit` falls back to the currency until the view arrives).
- Server texts: `api/internal/i18n` picks the language from `profile.locale`, else the newest device's locale, else Turkish for a legacy user without a country, else English. The chat package (`api/internal/chat`) has its own prompts (`prompt_tr.go`, `prompt_en.go` with a reply language) and uses `api.chat.*` from `strings.json` for the texts it shows.
- Assistant language (`AsstLanguage` in `ios/Yabidi/Features/Assistant/Voice/AssistantSpeech.swift`): Settings › Assistant and AI › Assistant language, Automatic (default: the app language; English when the app is in another language), Türkçe, English or Français, stored per device. The one resolved language drives speech recognition (tr-TR, en-US or en-CA, fr-FR or fr-CA by device region), the text-to-speech voice (best installed voice: premium, enhanced, default) and the chat request `locale`. When on-device recognition isn't ready, dictation and voice chat open a sheet instead (download the language model with progress, or the keyboard and Dictation path when the iPhone has no recognizer for that language, or change the language; typing keeps working). With only a default-quality voice installed, voice chat shows a one-time hint per language (Settings › Accessibility › Spoken Content › Voices). In demo mode the local engine still answers in the app language.
- Widgets: the entry and views are in `ios/Shared/Widgets/WidgetViews.swift`, shared by the widget extension and the app. In DEBUG, `-ybWidgetGallery YES` (with `-ybDemoData YES`) opens a gallery of every widget size and state in the app, so widgets can be checked and captured in any language without adding them to a home screen.

## 1. App code that stays Turkish on purpose

Counts are string literals that look Turkish (logs excluded), 27 Sep 2026.

| Where | Literals | Why |
|---|---:|---|
| `ios/Yabidi/Features/Assistant/AssistantParser.swift` | 43 | The local rule-based parser understands Turkish sentences only. In live mode the assistant is Claude on the server; the local engine is the fallback only for Turkish (`AsstLanguage.supportsLocalEngine`). In demo mode the English and French chips carry their intents (`AsstQuestion.intent`), so they work without parser rules; typed English or French text in demo mode still goes through the Turkish parser, so most sentences get the localized "didn't understand" reply with the question chips. |
| `ios/Yabidi/Features/Assistant/Voice/AssistantSpeech.swift` | 14 | Language data for text to speech (Turkish number and currency words, Turkish month abbreviations), next to the English and French tables. |
| Suffix helpers: `Shared/Model/Rules.swift` (`TurkishSuffix`), `Transactions/TxComponents.swift` (`TxTurkish`), `Home/HomeView.swift` (`HomeSuffix`), `Accounts/AccountsShared.swift` (`acct…Suffix`), `Assistant/AssistantSupport.swift` (`AsstTurkish`) | about 60 | Vowel harmony and suffixes; they run only when `L10n.isTurkish`. `acctMockIBAN` also knows Turkish bank codes for the demo IBAN. |
| `ios/Shared/Model/MockData.swift` | 49 | The Turkish demo set. The US and Canadian sets are `DemoData/mock-view.us.json` and `mock-view.ca.json`. Also Turkish demo-only: the split suggestion notes in `SplitView.swift` (`SplitSeed`, Turkish demo receipt) and the sample statement rows in `AssistantModel.swift` (document reading is off in v1). |
| `ios/Yabidi/Services/ProfileService.swift` | 1 | The demo profile per market: Ayşe Yılmaz (Turkey), Emily Carter (US), Sophie Tremblay (Canada). |
| `ios/Shared/Model/Models.swift` `displayInstitution`, `displayNote`, `personNote` | 5 | Read the Turkish defaults older servers wrote into records ("Nakit", "Aracı kurum", "Kişisel", "Elle güncelleniyor", "Faizsiz · …", "tarih yok"). The server writes nothing now and strips them on read (`ledger.StripLegacyDefaults`); the app check can go once old records are migrated. |
| `ios/Yabidi/Features/Transactions/RecurringView.swift` `isVariable` | 2 | Variable-bill keywords in Turkish, English and French (see section 2). |
| Decoding errors in `APICoding.swift`, `FinanceView.swift`, `Models.swift`, `AuthModels.swift` | 5 | Developer-facing `DecodingError` descriptions, not shown in the UI. |
| `ios/Yabidi/Services/AuthService.swift` `useDevToken` | 1 | The DEBUG developer session's name "Geliştirici" (DEBUG builds only). |

Also kept:

- Developer logs (`Logger`) and code comments stay Turkish.
- The app-hosted tests (`ios/YabidiTests`, assistant and voice) send Turkish sentences to the local engine and check its Turkish replies and formats, so the scheme's test action runs them with language `tr` and region `TR`.
- The Canadian demo set is English only: in fr-CA its account names ("Chequing", "Savings"), goal names and notifications stay English. fr-CA App Store screenshots are not needed for v1 (en-US, en-CA and tr only); a French variant of the set is needed before they are.

## 2. Server work

- **Variable-bill detection** (`RecurringView.isVariable`) matches title keywords in Turkish, English and French on the phone. It belongs on the server with the category rules, per country.
- **Institution and category rules per country** (bank lists, keyword → category) were out of scope.
- **Exchange rates** are fixed (USD 46.20, EUR 50.10, CAD about 33.48 TRY). A rate source is needed before multi-currency totals matter.
- Done during phase 2 (on main and in the refactor): budget and debt steps by currency (`calc.StepsFor`), with the unit sent to the app as `marketRules.amountUnit`; the weekly reminder at the end of the market's week, in the base currency; reminder labels for the "every 2 weeks" and "twice a month" frequencies; market rules from the profile's `country`.

## 3. Languages beyond the launch set

`validate.py` reports de, it, es and nl as incomplete: 307 strings added or rewritten by the code refactor (phase 1: profile editing, email change, name step, country row, currency option, email-change email; phase 2: assistant, voice, assistant language, consent, widgets, paywall, subscription row, US and Canadian rules) have no translation in those languages yet. Where the English meaning changed, the old translation was removed rather than left stale. Use the kit in `tools/translation-brief.md`. `fr-CA` overrides exist only where Canadian usage differs; everything else falls back to `fr` when the catalog is built.

## 4. Layout notes from the screenshot runs (en-US, fr-CA, tr)

- `YBBadge` never shrinks (`.fixedSize()`), so a long badge next to other content pushes the row, and then the whole page, wider than the screen. Keep badge translations within `maxChars`; phase 1 shortened fr `onboarding.accounts.fromBankStatementBadge` for this reason. `accounts.row.disconnectedBadge` (fr "Connexion interrompue", 21 > 18) was not seen in the demo screens and is worth a check.
- fr and fr-CA entries longer than their `maxChars` carry a `"short"` form. The catalog uses `"value"` only; the screens seen in the demo all fit, so the short forms were not wired in. If a tight spot shows up, either use the short form as the value or give that spot its own key.
- The paywall footer puts Restore, Terms of Use and Privacy Policy on one line and moves Restore to its own line when they don't fit (`ViewThatFits`), which French needs.
- Money inputs place the symbol by locale (`Fmt.symbolLeads`): "$ 0.00" leads, "0,00 $" and "0,00 ₺" trail.

## 5. Checks worth adding

- A build step (or CI job) that runs `to_xcstrings.py --check` and `to_server.py --check`, so an edited `strings.json` cannot ship without regenerated catalogs.
- Snapshot runs per market: `YB_DEMO_MARKET=us YB_LANG=en YB_LOCALE=en_US ios/scripts/snap.sh …`, `YB_DEMO_MARKET=ca YB_LANG=fr-CA YB_LOCALE=fr_CA …`, and the Turkish baseline with `YB_LANG=tr YB_LOCALE=tr_TR`. Onboarding steps open directly in DEBUG with `-yb.session onboarding -ybOnboardingStep budget`, the widget gallery with `-ybWidgetGallery YES`, and an assistant turn with `-ybOpen yabidi://assistant -ybAsstSend "…"` (Turkish sentences; the cards render in the app language), and the speech language sheets with `-ybVoiceScript "…" -ybSpeechAvailability needsDownload|unsupported -ybVoiceAuto dictation|voice`.
