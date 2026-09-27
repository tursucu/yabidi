# i18n apply: what phase 1 left for phase 2

Phase 1 (27 Sep 2026) made English (US) the source language, kept Turkish exactly as it was, and added French with the Canadian overlay (`fr`, `fr-CA`). It covered the app screens, the design system, the model layer, the server's reminders and in-app notifications, and the sign-in and email-change emails. This file lists what it deliberately did not touch, so phase 2 can pick it up.

## Özet (Türkçe)

- Diğer ekiplerin dosyaları (asistan ve ses, widget'lar, abonelik, örnek veri) ilk aşamada değişmedi; hâlâ Türkçe metin içeriyorlar (aşağıda dosya dosya).
- Sunucudaki bütçe ve borç adımları (500, 250) TRY büyüklüğünde; taban para birimine göre ölçeklenmeli.
- Asistanın yerel ayrıştırıcısı (AssistantParser) Türkçe cümle anlıyor; İngilizce ve Fransızca için çeviri değil yeni kurallar gerekir.
- Avrupa dilleri (de, it, es, nl) ilk aşamada eklenen ya da kısalan 63 metnin çevirisini bekliyor.

## How phase 1 works (for whoever continues)

- Source of truth: `i18n/strings.json`. After editing it run `python3 i18n/tools/to_xcstrings.py` (writes `ios/Shared/Localizable.xcstrings`, `ios/Yabidi/InfoPlist.xcstrings`, `ios/Yabidi/AppShortcuts.xcstrings` and the accessors in `ios/Shared/Model/Strings.generated.swift`) and `python3 i18n/tools/to_server.py` (writes `api/internal/i18n/messages.gen.json`). Both have `--check`. Then `python3 i18n/tools/validate.py`.
- Swift uses the generated accessors, never string keys: `Text(.homeGreetingMorning)`, `String(localized: .txAddTitle)`, `LocalizedStringResource` parameters in the design system (`YBTextField(label: .addAccountFormBank, …)`). Accessors carry the English default, so the SwiftPM tests and previews show English without the catalog.
- Turkish suffix logic (`TxTurkish`, `HomeSuffix`, `acct…Suffix`) runs only when `L10n.isTurkish`; the Turkish catalog value takes the suffixed word as its argument ("suffix in argument"), every other language gets the plain word.
- Money, numbers, percentages and dates: `Fmt` and `ChartAxis` format for `L10n.locale` (device region with the app language). Turkish keeps the design's own style ("1.250,50 ₺", "%82", "15 bin ₺"); other languages use CLDR ("$1,250.50", "1 250,50 $", "82 %", "$15K"). Amounts without a currency use `Fmt.defaultCurrency`: the profile's `baseCurrency` in live mode (set by `AppStore.apply`), the device region's currency until the profile arrives, the market's currency in demo mode.
- Country and currency: on first load the app sends `country` (App Store storefront, else device region, else US) and `locale`; the server sets `baseCurrency` from the country when the user never chose one (US USD, CA CAD, TR TRY, others USD). Profile › General shows and changes both.
- Server texts: `api/internal/i18n` picks the language from `profile.locale`, else the newest device's locale, else Turkish for a legacy user without a country, else English.

## 1. Files owned by other teams in phase 1

Counts are string literals that look Turkish (UI text; log lines excluded) on 27 Sep 2026.

| Area | Files | Turkish literals | Notes |
|---|---|---:|---|
| Assistant and voice | `ios/Yabidi/Features/Assistant/*` (AssistantModel 72, AssistantCardViews 61, AssistantToolCardViews 47, AssistantParser 43, VoiceViews 42, AssistantEngine 40, AssistantSettingsView 25, AssistantSpeech 17, AssistantView 14, AssistantMessageViews 12, CameraView 12, AssistantSupport 8, SpeechTranscription 4, AssistantToolCards 3, VoiceConversation 1), `ios/Yabidi/Services/ChatProtocol.swift` 4 | ~405 | 186 entries in `strings.json` point at `Features/Assistant` and are already in the catalog with accessors; the views still use Turkish literals and need the same conversion as the other screens (texts added on main since 26 Sep, such as the AI consent and memory screens, are not in `strings.json` yet). `AssistantParser` and the local engine understand Turkish sentences ("85 lira kahve"): English and French need their own parsing rules and examples, not a translation. Server side: `api/internal/chat` (system prompt, tool results, refusals, quota texts; surface `api` in `strings.json`). |
| Widgets | `ios/YabidiWidgets/YabidiWidgets.swift` (31) | 31 | The 21 widget strings (surface `widget`) are already in `ios/Shared/Localizable.xcstrings`, and `ios/Shared` belongs to the widget target, so the generated accessors work there; only the widget code needs converting. |
| Subscriptions | `ios/Yabidi/Features/Home/PaywallView.swift` (51), `SubscriptionRow.swift` (12), `ios/Yabidi/Services/SubscriptionService.swift` (16; error and status texts), `api/internal/billing`, `deploy/` | 79 | 30 entries in `strings.json` point at the older `PaywallView`; the StoreKit 2 screen and the subscription row merged on 27 Sep have new texts that are not in `strings.json` yet. Prices come from StoreKit and are localized by the system. |
| Demo data | `ios/Shared/Model/MockData.swift` (49) | 49 | This is the Turkish demo set and stays Turkish on purpose; the US and Canadian sets are `DemoData/mock-view.us.json` and `mock-view.ca.json`. Related demo-only Turkish: the split suggestion notes in `SplitView.swift` (`SplitSeed`, "Gıda, 9 kalem") shown only for the Turkish demo receipt, and the demo profile ("Ayşe Yılmaz", ad@ornek.com) in `ProfileService.swift`, which also appears in the US and Canadian demo screens. The Canadian set is English only: in fr-CA its account names ("Chequing", "Savings"), goal names and notifications stay English, so French App Store screenshots need a French variant of the set. |

## 2. Server work

- **Budget and debt steps are TRY-sized** (`api/internal/calc`): `DebtBudgetStep = 500` and `DebtBudgetMax = 100_000` (debt budget stepper range and step), `SuggestionStep = 500` (budget suggestion rounding), `OverBudgetStep = 250` (over-budget suggestion), and the setup budget presets in `Book.BudgetStart`. For a USD or CAD user the stepper moves in $500 steps and starts at $500 at least. Suggested fix: pick the step from `rates.Base()` (for example USD, CAD, EUR and GBP 50 / 25, TRY as today), keeping the Turkish goldens unchanged. The app only shows what the server sends (`debts.budgetMin`, `budgetStep`); its pre-load defaults in `ios/Shared/Model/FinanceView.swift` (500) are replaced by the first response.
- **Variable-bill detection** (`RecurringView.isVariable`) matches title keywords in Turkish, English and French on the phone. It belongs on the server with the category rules, per country.
- **Institution and category rules per country** (bank lists, keyword → category) were out of scope.
- **Exchange rates** are fixed (USD 46.20, EUR 50.10, CAD about 33.48 TRY). A rate source is needed before multi-currency totals matter.

## 3. App code kept on purpose

- `ios/Shared/Model/Models.swift` `displayInstitution`, `displayNote`, `personNote` read the Turkish defaults older servers wrote into records ("Nakit", "Aracı kurum", "Kişisel", "Elle güncelleniyor", "Faizsiz · …", "tarih yok"). The server now writes nothing and strips them on read (`ledger.StripLegacyDefaults`); the app check can go once old records are migrated.
- Turkish-only helpers: `TurkishSuffix` in `Rules.swift` (vowel harmony, month and number words), `TxTurkish`, `HomeSuffix` and the `acct…Suffix` functions run only for Turkish. `acctMockIBAN` knows Turkish bank codes; it only builds the demo IBAN.
- `AuthService.useDevToken` names the DEBUG developer session "Geliştirici" (DEBUG builds only).
- Developer logs (`Logger`) stay Turkish.
- The app-hosted tests (`ios/YabidiTests`, assistant and voice) expect Turkish text and formats, so the scheme's test action runs them with language `tr` and region `TR`. Drop that once the assistant is localized.
- `ios/Shared/Model/FinanceView.swift` pre-load defaults (`budgetMin`, `budgetStep` 500) as above.

## 4. Languages beyond the launch set

`validate.py` reports de, it, es and nl as incomplete: 63 strings (62 added in phase 1: profile editing, email change, name step, country row, currency option, email-change email, assistant settings row, launch sample amount; plus the shortened `addAccount.chooser.privacyNote`) have no translation in those languages yet. Use the kit in `tools/translation-brief.md`. `fr-CA` overrides exist only where Canadian usage differs; everything else falls back to `fr` when the catalog is built.

## 5. Layout notes from the en-US and fr-CA screenshot run

- `YBBadge` never shrinks (`.fixedSize()`), so a long badge next to other content pushes the row, and then the whole page, wider than the screen. Keep badge translations within `maxChars`; phase 1 shortened fr `onboarding.accounts.fromBankStatementBadge` for this reason. `accounts.row.disconnectedBadge` (fr "Connexion interrompue", 21 > 18) was not seen in the demo screens and is worth a check.
- 37 fr and fr-CA entries are longer than their `maxChars` and carry a `"short"` form. The catalog uses `"value"` only; the screens seen in the demo all fit, so the short forms were not wired in. If a tight spot shows up, either use the short form as the value or give that spot its own key.
- Money inputs place the symbol by locale (`Fmt.symbolLeads`): "$ 0.00" leads, "0,00 $" and "0,00 ₺" trail.

## 6. Checks worth adding

- A build step (or CI job) that runs `to_xcstrings.py --check` and `to_server.py --check`, so an edited `strings.json` cannot ship without regenerated catalogs.
- Snapshot runs per market: `YB_DEMO_MARKET=us YB_LANG=en YB_LOCALE=en_US ios/scripts/snap.sh …`, `YB_DEMO_MARKET=ca YB_LANG=fr-CA YB_LOCALE=fr_CA …`, and the Turkish baseline with `YB_LANG=tr YB_LOCALE=tr_TR`. Onboarding steps can be opened directly in DEBUG with `-yb.session onboarding -ybOnboardingStep budget`.
