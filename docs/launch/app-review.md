# App Review readiness: yabidi v1 (US, Canada, Turkey)

Last updated: 27 September 2026. Reviewed against `main` at `d96d72c` (assistant connected to Claude, website merged, pricing decision).
Apple sources were fetched on the same day; links are at the end. File references are `path:line` on that commit.

Update (27 September 2026, later): receipt and document reading shipped in v1 (`docs/decisions/launch-v1.md` › Güncelleme). A3 is closed; A2, A10, A14, M1, P2, P6, §1, §2.8, §3, §5, §6, §7 and §10 say what changed. File references added in this update are on `2425677`.

Goal (founder, 27 Sep 2026): convince App Review that yabidi is an **AI-powered personal finance manager** and that the user flows are organised around that.

## Özet (Türkçe)

- **Bugünkü haliyle gönderilirse reddedilir.** En büyük nedenler: satın alma sahte (mock), ödeme ekranı var olmayan özellikleri satıyor, uygulama yalnızca Türkçe ve ₺, canlı sunucu ve inceleme hesabı yok, gizlilik manifesti yüklemeyi durdurur, gizlilik politikası uygulamada yalnızca kısa bir özet.
- **Konumlandırma hazır:** asistan Claude'a bağlı, onay ekranı, "Bildir", kapsam ve kriz kuralları var. Eksik olan, bunun ilk 60 saniyede görünmesi: karşılama, kurulum ve Özet'te asistan yok.
- **İnceleme hesabı:** canlı sunucuda yalnızca belirli adreslere sabit kodla giriş (izin listesi, denetim kaydı, hız sınırı), ABD örnek verisiyle dolu hesap. API değişikliği §4'te; lead atar.
- **Kurucu kararları (en önemlisi):** bireysel geliştirici hesabı mı, şirket hesabı mı (kural 5.1.1(ix)); uygulama adı yapay zekâyı öne çıkarsın mı; örnek veri modu v1'de olacak mı; ses ve widget'lar v1'de mi; en düşük yaş 18 mi. Tam liste §10'un sonunda.
- Engellerin tam listesi §2'de, sahip ve önem derecesiyle.
- **Fiş ve belge okuma v1'de (27 Eylül, sonraki güncelleme):** asistanın "+" menüsünde Fotoğraf çek, Fotoğraf seç, Dosya seç. Belge telefonda okunur ve maskelenir; sunucuya ve Claude'a yalnızca maskelenmiş metin gider, fotoğraf ya da dosya telefondan çıkmaz; hareketler onay kartıyla önerilir. A3 kapandı; inceleme notlarında (§5) inceleme hesabıyla nasıl deneneceği yazıyor.

## 1. Positioning

**EN.** yabidi is an AI-powered personal finance manager for iPhone. People track spending and income, set budgets, save toward goals and plan their debt payoff, and they can do all of it by talking to an AI assistant, by text or voice. Say "coffee $4.50" and the assistant prepares the transaction for you to confirm; snap a receipt or attach a statement and it proposes the transactions it reads, after the phone has masked card numbers and other sensitive details; ask "Where did my money go this month?" or "What if I paid $200 more on my cards?" and it answers from your own numbers, which yabidi's calculation engine produces, not the AI. yabidi is a tracking and planning tool: it is not a bank, doesn't connect to bank accounts, doesn't hold, move or invest money, and doesn't give financial, investment, tax or legal advice. Every change the assistant proposes waits for your confirmation and can be undone.

**TR.** yabidi, iPhone için yapay zekâ destekli bir kişisel finans yöneticisidir. Harcamanı ve gelirini takip eder, bütçe kurar, hedeflerin için birikim yapar ve borç kapatma planını izlersin; bunların hepsini yazarak ya da konuşarak bir yapay zekâ asistanıyla da yapabilirsin. "Kahve 85 lira" dersin, asistan hareketi hazırlar, sen onaylarsın; fişin fotoğrafını çekersin ya da ekstreni eklersin, telefon kart numarası gibi hassas bilgileri maskeler, asistan okuduğu hareketleri önerir; "Bu ay param nereye gitti?" ya da "Kartlarıma ayda 1.000 TL fazla ödesem?" diye sorarsın, cevap kendi rakamlarından gelir. Rakamları yapay zekâ değil, yabidi'nin hesap motoru üretir. yabidi bir takip ve planlama aracıdır: banka değildir, banka hesabına bağlanmaz, para tutmaz, taşımaz ya da yatırmaz; finansal, yatırım, vergi ya da hukuk tavsiyesi vermez. Asistanın önerdiği her değişiklik senin onayını bekler ve geri alınabilir.

How each main flow demonstrates it (and what App Review should see):

| Flow | Where | What shows "AI-powered, tracking only" |
|---|---|---|
| Welcome and sign-in | `LaunchView` | Should say "Manage your money by talking" (today: a 3-slide carousel, §3 F1). Apple, Google or email sign-in. |
| Setup | `OnboardingFlow` | Should end with "Meet your assistant" and the AI data-sharing permission (§3 F2). Today: goals, accounts, budget, notifications; no AI. |
| Assistant (center tab) | `AssistantView`, `AssistantModel` | Text (and voice when enabled) to Claude via our server. Confirmation cards for transactions, budgets, goal deposits, debt payments; summary and simulation cards; "Simulation, not advice"; advice requests get a limit card; crisis support card; Report. Header: "You're chatting with AI". Receipts and statements: + › Take photo (document scanner), Choose photo, Choose file (PDF or image); read and masked on the phone, transactions proposed on a confirmation card. |
| Summary (Home) | `HomeView` | Should open with an "Ask yabidi" card (§3 F5). Net worth, month, budget, upcoming payments. |
| Transactions | `TransactionsView`, `AddTransactionView` | Add by form or by telling the assistant; search, filters, splits, recurring. |
| Plans | `PlansView` | Budgets (80% and over states, assistant suggestions), goals (monthly amount needed), debt plan (avalanche/snowball, "what if" via the assistant). All figures from the server engine. |
| Accounts | `AccountsView` | Manual tracking of bank, cash, cards, loans, investments; net worth. No bank connection. |
| Reminders | server scheduler | Payment, recurring bill, budget and weekly summary pushes, even when the app is closed. |
| Premium | `PaywallView` | Unlimited assistant messages (free: 10 per month), unlimited savings goals (free: 1 active goal) and one payoff plan across several debts (free: the plan works with 1 debt). Budgets, accounts, transactions, reminders and the debt list stay free (founder, 27 Sep 2026; `docs/decisions/pricing-and-subscriptions.md`). |

## 2. Blockers and risks

Severity: **blocker** = rejection or upload refusal is near certain; **high** = likely rejection or legal exposure; **medium** = possible rejection or reviewer confusion; **low** = polish.
Owners: teammates `assistant-voice`, `widgets`, `i18n`, `demo-data`, `web`; `lead→iOS` / `lead→api` = work the lead must assign; `founder` = account, legal or design decision.

### 2.1 App completeness and reviewer access (2.1, 2.2, 2.5)

| # | Guideline | What could trigger rejection | Evidence | Fix | Owner | Severity |
|---|---|---|---|---|---|---|
| A1 | 2.1(b), 3.1.1 | Purchase and restore are mocks: "7-day free trial" shows "Premium activated" after 1 s with no App Store sheet; the server never grants Premium, so the chat keeps returning 402 and reopening the paywall. | `ios/Yabidi/Features/Home/PaywallView.swift:3-4`, `:237-260`; `ios/Shared/Model/AppStore.swift:54-55`; `api/internal/chat/quota.go:33-37`; `api/README.md:492` | StoreKit 2 purchase and restore; send the signed transaction (JWS) to the server; server verifies, stores the entitlement, exposes it on `me`, wires `Quota.IsPremium`; app reads Premium from the server only. See §9. | lead→iOS, lead→api | blocker |
| A2 | 2.1(a), 2.3.1(a) | "Coming soon" and placeholder UI in the live app: "Connect bank · Soon" row and footnote; budget currency picker offers only TRY with "Other currencies coming soon"; assistant replies "Receipt and statement reading is coming soon"; first intro slide promises receipt photos; help page explains receipt scanning; setup promises a "summary when your statement closes" (no such reminder exists); empty Transactions says "or upload your statement". | `ios/Yabidi/Features/Accounts/AddAccountView.swift:76`, `:205-207`, `:346-366`; `ios/Yabidi/Features/Onboarding/OnbBudgetStep.swift:122-142`; `ios/Yabidi/Features/Assistant/AssistantEngine.swift:290-291`; `ios/Yabidi/Features/Assistant/AssistantModel.swift:866-875`; `ios/Yabidi/Features/Launch/LaunchView.swift:310`; `ios/Yabidi/Features/Home/HomeShared.swift:19-20`, `:39-40`; `ios/Yabidi/Features/Onboarding/OnbNotifyStep.swift:34`; `ios/Yabidi/Features/Transactions/TransactionsView.swift:400` | Remove every entry point and every "soon" line from the shipped binary (compile-time flags, §3 F7); rewrite copy so it only describes what works; currency picker shows the profile's currency. **Update 27 Sep:** receipt and statement reading shipped, so receipt-photo, receipt-help and "upload your statement" copy may stay where it describes the real flow; the "coming soon" reply is gone (`ios/Yabidi/Features/Assistant/AssistantModel.swift:1188-1193`). Bank connection and the currency picker items remain. | lead→iOS (flags), i18n (copy), assistant-voice (replies) | blocker |
| A3 | 2.1(a), 2.3.1 | **Closed 27 Sep 2026: receipt and statement reading shipped.** Was: a "Send receipt" chip that did nothing. Now the assistant's + menu offers Take photo (VisionKit document scanner, camera permission), Choose photo (system photo picker, no library permission) and Choose file (PDF or image). The text is read on the phone (Vision; PDFKit, OCR for scanned pages) and card numbers (last four kept), IBANs, national ID numbers (TCKN, SSN, SIN), email addresses and the user's name are masked there; only the masked text goes to our server and Claude, never the image or file. Claude proposes the transactions on a confirmation card; nothing is saved without Confirm. Limits: 10 pages, 30,000 characters. The server no longer offers a `scan_receipt` screen (documents arrive as attachments); an older server's `scan_receipt` chip opens the scanner. Remaining risk: a reviewer on a device without a camera, or a blurry photo (the app explains both). | `ios/Yabidi/Features/Assistant/AssistantView.swift:88-97`, `:296`; `ios/Yabidi/Services/DocumentReader.swift`; `ios/Yabidi/Services/DocumentMasker.swift`; `spec/document-masking.json`; `api/internal/chat/attachments.go:47`; `api/internal/chat/tools.go:92-97`; `ios/Yabidi/Features/Assistant/AssistantToolCards.swift:147`; `ios/Yabidi/App/Capabilities.swift:7` | Keep. The review notes (§5) say how to try it; the review account is a signed-in account, so reading is on (it is off only in sample-data mode). Before submission, try a receipt photo and a PDF statement on the release build. | lead, assistant-voice | done |
| A4 | 2.1(a), 2.5.16 | Home Screen widgets show only "Open yabidi" for real users; Control Center "Scan receipt" opens the Assistant tab instead. | `ios/YabidiWidgets/YabidiWidgets.swift:5-24`, `:97-112`, `:359-368`, `:383-394`; `ios/Yabidi/App/MainTabView.swift:98-99` | Ship server-fed widgets, or remove the widget kinds from the bundle for v1. Remove `ScanReceiptControl`; keep "Add expense" and "Ask assistant" controls. Update 27 Sep: the control is out of the bundle (`ios/YabidiWidgets/YabidiWidgets.swift:94`), and the `yabidi://scan` link now opens the document scanner (`ios/Yabidi/App/MainTabView.swift:100-101`). | widgets | high |
| A5 | 2.1(a), 2.3.1 | "iCloud backup" toggle (Premium) does nothing: data lives on our server, the toggle only writes a local flag. | `ios/Yabidi/Features/Home/SettingsView.swift:21`, `:292-323` | Remove the row and the Premium gate. | lead→iOS | high |
| A6 | 2.1(a) | App is Turkish-only with Turkish formats: development region `tr`, hard-coded Turkish strings, TRY defaults, `tr_TR` number and date formats, monthly interest input, masked account number "TR•• •••• •••• 1234" for every bank account, no CAD in Settings, server replies in Turkish for any non-English locale. A US or Canadian reviewer sees ₺ and Turkish. | `ios/Yabidi.xcodeproj/project.pbxproj:216`; `ios/Yabidi/Features/Accounts/AccountsShared.swift:208-210`; `ios/Yabidi/Features/Home/SettingsView.swift:174-179`; `api/internal/chat/handler.go:339-349`; hazard list in `i18n/README.md` on branch `worktree-agent-a0dbb37f41b5dc78d` | Ship the i18n plan: English source strings, fr-CA (the markets decision notes French for Quebec), tr; locale formats; USD/CAD/TRY from the country profile; APR input for US/CA; server fallback to English (not Turkish) for fr. | i18n, lead→api | blocker |
| A7 | 2.1(a) "demo account … turn on your back-end service" | No production-safe reviewer login: the fixed test code is staging-only and the server refuses to start with it in production. | `api/internal/config/config.go:237-251`; `api/internal/otp/otp.go:63-68` | Review-login allowlist on production (§4). Enter it in App Review Information. | lead→api, founder | blocker |
| A8 | 2.1(a) | Production API is not live yet; without it the app shows a full-screen "No connection". | `deploy/README.md:216-227`; `docs/decisions/data-on-server.md:61`; `ios/Yabidi/App/RootView.swift:82-86` | Deploy `api.yabidi.com` (`APP_ENV=production`) with Anthropic key, APNs production key, Resend, review allowlist; uptime alert during review. | founder, lead→api | blocker |
| A9 | 2.1(a) | Submitting a build that points at the test server (`test.yabidi.com`, fixed OTP code). | `ios/scripts/testflight.sh:40-42` (server comes from `DOMAIN`) | Archive the submission build with `DOMAIN=api.yabidi.com` and the production client key; smoke-test sign-in on that exact build. | lead | high |
| A10 | 2.1(a), 2.2 | Sample-data mode is not reachable by users, is read-only and uses the on-device rule-based assistant instead of Claude. (Update 27 Sep: document reading is now a live feature and is off in sample-data mode, so sample mode no longer simulates it.) The i18n description draft promises "Try yabidi with sample data, no sign-up needed" (update 27 Sep: removed from the en-US, en-CA, fr-CA and tr drafts; still in the European drafts). A demo mode used *instead of* a demo account needs Apple's prior approval. | `ios/Shared/Model/DataMode.swift:19-28`; `ios/Shared/Model/FinanceOperationError.swift:13`; `ios/Yabidi/Features/Assistant/AssistantModel.swift:479-483`; `ios/Yabidi/App/Capabilities.swift:3-5`; `i18n/appstore/en-US.json` (branch `worktree-agent-a0dbb37f41b5dc78d`) | v1: don't ship or promise sample mode; reviewers use the review account (§4). If the founder wants it: see §3 F8 for the minimum bar. | founder, demo-data, i18n | high |
| A11 | Upload (privacy manifest) | App Store Connect refuses uploads that use required-reason APIs without a declared reason. Voice uses `systemUptime` (System boot time, not declared). The widget extension compiles `Shared/Model/DataMode.swift`, which reads `UserDefaults`, but has no privacy manifest. | `ios/Yabidi/Features/Assistant/Voice/VoiceDictation.swift:140`; `ios/Yabidi/Features/Assistant/Voice/VoiceConversation.swift:54`; `ios/Yabidi/PrivacyInfo.xcprivacy:5-16`; `ios/Shared/Model/DataMode.swift:24-25` | Add `NSPrivacyAccessedAPICategorySystemBootTime` with reason `35F9.1` to `ios/Yabidi/PrivacyInfo.xcprivacy`; add a `PrivacyInfo.xcprivacy` to `YabidiWidgets` declaring `NSPrivacyAccessedAPICategoryUserDefaults` (`CA92.1`, `1C8F.1`), tracking false. | assistant-voice, widgets | blocker |
| A12 | 2.1(a) | Google sign-in fails for reviewers if the Google OAuth consent screen is still in "Testing"; email sign-in returns 503 in production without Resend. | `api/README.md:60` (`RESEND_API_KEY`); Google Cloud console (not in repo) | Publish the OAuth consent screen to "In production"; verify Resend domain (DKIM/SPF) and send a real code from the production build. | founder | high |
| A13 | 2.1, 2.4.1, 2.5.5 | Reviewers use the current OS (Apple opened iOS 27 submissions on 9 Sep 2026), may run iPhone-only apps on iPad, and test on IPv6-only networks. | `ios/Yabidi.xcodeproj/project.pbxproj:392` (`TARGETED_DEVICE_FAMILY = 1`) | Test the release build on an iOS 27 iPhone, an iPad in compatibility mode and a NAT64 network (macOS Internet Sharing). | lead | medium |
| A14 | 2.3.1(a) | Hidden, dormant features in the shipped binary: the demo-mode switch, reachable only by launch argument today. (Update 27 Sep: document reading is no longer simulated; it ships as a live feature.) | `ios/Shared/Model/DataMode.swift:19-28`; `ios/Yabidi/App/Capabilities.swift:5` | Compile them out of Release (or ship as a documented feature). Never enable features later with a server flag; new features ship in a reviewed update. | lead→iOS, demo-data | medium |

### 2.2 Metadata accuracy (2.3)

| # | Guideline | What could trigger rejection | Evidence | Fix | Owner | Severity |
|---|---|---|---|---|---|---|
| M1 | 2.3.1, 2.3.3 | Screenshots showing features or data the live app doesn't have. The Turkish sample set has a "connection broken" bank banner, receipt and statement sources; website screenshots are temporary Turkish ones. | `spec/mock-data.json:95`, `:431`, `:559`; `web/README.md:115-117` | Shoot from the US review dataset (§4) in English: no broken connections, no receipt or statement badges, fictional bank and merchant names (5.2.1), AI screens first (§6). Sample-data screenshots are fine if they match the live UI. Update 27 Sep: receipt and statement reading shipped, so "From receipt" and "From statement" badges are real now (confirmed document transactions carry them, `ios/Yabidi/Features/Assistant/AssistantModel.swift:1309-1313`); a receipt screenshot is allowed if it shows the live flow. | demo-data, i18n | high |
| M2 | 2.3.1, 2.3.2 | Description claims features that aren't in the build: widgets with today's spending, budget and net worth; "Try yabidi with sample data". Premium must be marked as a paid extra. | `i18n/appstore/en-US.json` description (branch `worktree-agent-a0dbb37f41b5dc78d`, commit `2612cab`) | Keep only shipped features (see §6); keep the Premium and auto-renewal paragraph; add Terms of Use and Privacy links. Update 27 Sep: en-US, en-CA, fr-CA and tr drop the sample-data sentence, add receipt and statement reading and describe voice chat accurately; the widget line and the Terms/Privacy links are still to check. | i18n | high |
| M3 | 2.3.7 | Keywords that repeat name or subtitle words, prices or competitor names; name over 30 characters. | §6 | Use §6 (checked: names ≤ 30 characters, keywords ≤ 100 bytes, no repeats). | i18n | low |
| M4 | 2.3.1 | "AI suggestion" badge on categories that come from the user's history, not from the AI. | `ios/Yabidi/Features/Transactions/AddTransactionView.swift:40-41`, `:307`; `ios/Yabidi/Features/Transactions/TxCategorySheet.swift:76` | Label history-based suggestions "Suggested"; keep "AI" only for assistant output. | i18n | low |

### 2.3 Subscriptions (3.1.1, 3.1.2)

| # | Guideline | What could trigger rejection | Evidence | Fix | Owner | Severity |
|---|---|---|---|---|---|---|
| S1 | 3.1.2(c), 2.3.1 | Paywall and Settings sell features that don't exist: unlimited document reading, multi-currency with live rates, advanced simulations and reports, iCloud backup. The pricing decision says Premium = unlimited assistant. | `ios/Yabidi/Features/Home/PaywallView.swift:22`, `:82-85`; `ios/Yabidi/Features/Home/SettingsView.swift:140`; `docs/decisions/pricing-and-subscriptions.md:5-7` | One benefit: "No monthly limit on AI assistant messages (text and voice)". State what Free keeps. Copy in §9. Update 27 Sep: document reading now exists for everyone; a message with a document counts as one assistant message (`api/README.md` › Ekler › Kota), so it is not a separate Premium feature. Update 27 Sep (later, founder): Premium also sells unlimited savings goals and one payoff plan across several debts, both real features gated by the server; the paywall lists the three benefits and the whole free plan (§9). | i18n, lead→iOS | blocker |
| S2 | 3.1.2(c), Schedule 2 | Prices are hard-coded lira (99.99 / 799.99); the trial is shown to everyone; "Terms" and "Privacy" open in-app summaries, not the Terms of Use and Privacy Policy; the renewal sentence lacks the 24-hour cancellation rule. | `PaywallView.swift:268-270`, `:147-151`, `:158-162`, `:207-227`, `:290`; `ios/Yabidi/Features/Home/HomeShared.swift:27-44` | `Product.displayPrice`; show the trial only when `isEligibleForIntroOffer`; billed amount is the most prominent price; full renewal text; links to `https://yabidi.com/terms` and `/privacy`. Consider StoreKit's `SubscriptionStoreView`. | lead→iOS, web | blocker |
| S3 | 3.1.1 | Restore Purchases exists but is a mock. | `PaywallView.swift:193-205`, `:251-260` | `AppStore.sync()` then `Transaction.currentEntitlements` → server; show the result. | lead→iOS | blocker (part of A1) |
| S4 | 2.1(b) | Subscriptions not created in App Store Connect; the first subscription must be submitted with an app version; sandbox needs the Paid Apps Agreement. | App Store Connect | §9 and checklist §10. | founder | blocker |
| S5 | 2.1(b) | App Review buys in the **sandbox**. If the production server rejects sandbox transactions, Premium never unlocks for the reviewer. | Not implemented yet (`api/internal/chat/quota.go:36`) | Accept `environment = Sandbox` JWS in production; configure App Store Server Notifications V2 production and sandbox URLs; bind purchases with `appAccountToken` = yabidi user ID. | lead→api | blocker |
| S6 | 3.1.2 | The chat's "can send" check trusts a local Premium flag. | `ios/Yabidi/Features/Assistant/AssistantModel.swift:513-516` | Read entitlement and remaining quota from the server. | assistant-voice | high |

### 2.4 Sign-in (4.8)

| # | Guideline | What could trigger rejection | Evidence | Fix | Owner | Severity |
|---|---|---|---|---|---|---|
| L1 | 4.8, HIG | Apple, Google and email are offered, which satisfies 4.8. The Apple button is a custom drawing with an SF Symbol and the Google logo is a placeholder "G". | `ios/Yabidi/Features/Launch/LaunchView.swift:105-138`; `design/open-questions.md` #21 | Use the system `SignInWithAppleButton` ("Continue with Apple", localized by iOS) and Google's official logo asset. Needs design approval (#21 option A). | lead→iOS, founder | medium |
| L2 | 4.8 | Hide My Email relay addresses now also come from `private.icloud.com` (Apple news, 24 Aug 2026). | `api/internal/auth/email.go:87-124` (no domain allowlist, fine) | No change; register sending domains in "Sign in with Apple for Email Communication" before emailing relay addresses. | founder | low |

### 2.5 Privacy and data (5.1.1, 5.1.2)

| # | Guideline | What could trigger rejection | Evidence | Fix | Owner | Severity |
|---|---|---|---|---|---|---|
| P1 | 5.1.1(i) | The in-app "Privacy policy" is a four-paragraph summary that omits AI sharing, accounts, email and photos, and describes document processing that doesn't exist. On the launch screen "Terms" and "Privacy" are bold text, not links. | `ios/Yabidi/Features/Home/HomeShared.swift:36-44`; `ios/Yabidi/Features/Launch/LaunchView.swift:152-156`; `ios/Yabidi/Features/Home/SettingsView.swift:394-416` | Link to `https://yabidi.com/privacy` and `/terms` (localized) from the launch screen, Settings › Support, the paywall and the AI consent sheet. | lead→iOS, i18n | blocker |
| P2 | 5.1.1(i), 2.1(a) | Website policy and terms are drafts: `TODO` marks and a "Draft — pending legal review" banner; the site isn't deployed; the policy still lists a separate "subscription management provider". | `web/src/content/legal/en/privacy.md:13`, `:18`, `:22`, `:72`, `:78`, `:82`, `:86-88`, `:98`, `:105`, `:110`, `:112`, `:152`, `:156`, `:170`; `web/src/content/legal/en/terms.md:5`, `:9`, `:75`, `:85`, `:99`; `web/src/i18n/en.json:224`; `web/README.md:151-171` | Close every TODO, remove the draft banner, name Apple as the subscription seller, deploy to Cloudflare Pages, check every URL in §10. **Update 27 Sep:** banner and review notes removed; Turkish privacy policy and terms added (`/tr/privacy`, `/tr/terms`); the subscription row is gone (Apple sells and bills); both texts cover document reading and voice. Still open: the operator's name (the only visible placeholder; the founder's decision, an individual developer with no company, waits for his own confirmation before it goes into the public texts), postal address (not published), governing law (not set) and deployment. | web, founder | blocker |
| P3 | 5.1.1(v), account deletion guidance | In-app deletion exists and warns about subscriptions, but the Sign in with Apple token isn't revoked. | `ios/Yabidi/Features/Home/SettingsView.swift:59-61`, `:340-351`, `:459-486`; `api/README.md:131`, `:495`; `ios/Yabidi/Services/AuthService.swift:55` (code is sent, server ignores it) | Exchange the authorization code for a refresh token at Apple sign-in (or re-authorize at deletion) and call Apple's `/auth/revoke` in `deleteMyAccount`. Needs a Sign in with Apple key (.p8). | lead→api, founder | high |
| P4 | 5.1.1(ii), 5.1.2(i) | The policy says users can see and delete assistant memory, delete chat history and withdraw AI consent in the app. The API exists but no screen does; `AIConsent.revoke()` is never called. | `ios/Yabidi/Services/APIClient.swift:145-165`; `ios/Yabidi/Features/Assistant/AssistantModel.swift:1549-1560`; `web/src/content/legal/en/privacy.md:124` | Settings › "Assistant and AI": AI data sharing (on/off), Memory (list, delete one, delete all), Delete chat history, Privacy Policy link. | assistant-voice | high |
| P5 | 5.1.2(i) | The consent sheet names Anthropic but doesn't mention conversation history, memory, account names or merchants; it has no Privacy link; consent is stored only on the device and not enforced by the server. | `ios/Yabidi/Features/Assistant/Voice/VoiceViews.swift:199-213`; `ios/Yabidi/Features/Assistant/AssistantModel.swift:620-647`, `:1549-1560`; `api/internal/chat/snapshot.go:134-145` (institution, last four, merchants) | Copy in §3 F2; record consent on the server (`POST /v1/me/ai-consent {version}`, `DELETE` to withdraw) and make `/v1/chat` and memory extraction return 403 `ai_consent_required` without it. | assistant-voice, lead→api | high |
| P6 | 5.1.1(iii) | Data minimisation is good (no full card numbers, CVV, IBAN, national ID; last four optional; photo via the system picker). ~~The camera purpose string describes receipt scanning, which the live app doesn't do.~~ Update 27 Sep: scanning ships, so the camera string is accurate ("Take photos of receipts and documents so the assistant can add them for you."). Documents are masked on the phone before sending; the photo picker gives the app only the chosen photo (no photo library permission). | `ios/Yabidi/Features/Accounts/AddAccountView.swift:257`; `ios/Yabidi.xcodeproj/project.pbxproj:373`, `:411`; `ios/Yabidi/Services/DocumentMasker.swift` | Keep the camera string; English purpose strings exist for camera, Face ID, microphone and speech (`project.pbxproj:373-376`). | i18n | done |
| P7 | 5.1.1(ix) | Finance apps "should be submitted by a legal entity … not by an individual developer". The account is individual; the app shows debt, loans, cards and investments; the bank-connection teaser signals regulated aggregation. | `docs/decisions/markets-and-localization.md:108-111`; `AddAccountView.swift:346-366` | See §2.7. | founder | high |
| P8 | Privacy label vs manifest | The manifest lacks data the server keeps: push token, message counts, subscription status (once shipped). | `ios/Yabidi/PrivacyInfo.xcprivacy:17-91` | Update the manifest and the App Store Connect answers together (§7). | lead→iOS | medium |

### 2.6 AI chat content and safety (1.2, 4.7.1, age rating)

| # | Guideline | What could trigger rejection | Evidence | Fix | Owner | Severity |
|---|---|---|---|---|---|---|
| C1 | 1.2, 4.7.1 | "Report" exists but only behind a long-press menu, so reviewers may not find it; reports are only written to the server log, with no review process. The website says "Tap Report under the reply". | `ios/Yabidi/Features/Assistant/AssistantMessageViews.swift:79-94`; `api/README.md:493`; `web/src/i18n/en.json:261` | Visible flag button under every assistant reply (keep long-press); store reports in a collection and email support; answer within 2 business days and say so on the support page. | assistant-voice, lead→api, web | high |
| C2 | 1.2, 4.7.1 | Filtering objectionable output: finance-only scope, no-advice and prompt-injection rules exist server-side; phone numbers are stripped. | `api/internal/chat/prompt_en.go:16-52`; `api/README.md:241` | Run the eval set in English before submission and fix failures: `ANTHROPIC_API_KEY=… go run ./cmd/eval` (`spec/chat-scope.jsonl`). | assistant-voice | medium |
| C3 | Safety | Crisis support lines are chosen by device region: US and CA get 988; Turkey falls back to 112; no gambling helplines anywhere; no Turkish debt-advice line. | `ios/Yabidi/Features/Assistant/AssistantToolCardViews.swift:409-433`; `api/internal/chat/prompt_en.go:43-48` | Take lines from the country profile (not device region); add and verify gambling and debt lines per country (for example the US National Problem Gambling Helpline); re-verify numbers before launch as the markets decision requires. | assistant-voice, lead→api | medium |
| C4 | AI disclosure | Label exists: "Yapay zekayla konuşuyorsun" under the Assistant title and a no-advice line. | `ios/Yabidi/Features/Assistant/AssistantView.swift:66-67`; `AssistantMessageViews.swift:43-49` | English: "You're chatting with AI"; show it in the voice panel too. | i18n | low |
| C5 | 2.1 | When the server is unreachable, an on-device rule-based assistant answers (with a notice); its parser is Turkish-only. | `ios/Yabidi/Features/Assistant/AssistantModel.swift:686-695` | English-capable fallback or a plain "Assistant unavailable, try again" state. | assistant-voice | medium |
| C6 | 2.3.6 | Terms and policy set a minimum age of 18. Apple: if the EULA's minimum age is higher than the calculated rating, you must override to a matching rating. | `web/src/content/legal/en/terms.md:9`; `web/src/content/legal/en/privacy.md:156` | Age rating per §8 (override to 18+ if the founder keeps 18). | founder | medium |

### 2.7 Regulated financial services (5.1.1(ix)): assessment

- **Risk: high, not certain.** yabidi provides no banking, payments, lending, brokerage, credit scoring or advice, and connects to no bank. Reviewers still read "debt", "loans", "credit cards", "investments" and "AI assistant" together and may ask for an organization account. The chance rises if the app looks like it connects to banks or moves money.
- **Present it as a tool, not a service:**
  - First sentence of the description and review notes: "tracking and planning tool; not a bank; no bank connections; no payments or money movement; no lending; no trading; no financial advice".
  - Wording: "Record a payment", never "Pay"; "Transfer between your accounts (record only)"; "Track investments (values you enter)".
  - Remove the "Connect bank · Soon" teaser (A2).
  - Keep "Simulation, not advice" on every projection; the assistant's limit card for investment questions stays.
- **Account decision (founder, before the first release):**
  - Organization enrollment needs a legal entity and a D-U-N-S number; the entity becomes the seller name.
  - Apple says to contact them to convert an individual account to an organization; ask whether the Team ID is kept.
  - Moving the app to another team later is an App Transfer: Sign in with Apple users need transfer identifiers, the subscription shared secret must be handed over, and keychain access groups change (everyone signs in again). Deciding before launch avoids that.
- **If rejected under 5.1.1(ix):** reply in Resolution Center with the facts above and ask for reconsideration; if Apple insists, enroll the company and convert or transfer.

### 2.8 Already in place (keep)

- **4.8:** Apple, Google and email sign-in on one screen (`ios/Yabidi/Features/Launch/LaunchView.swift:103-143`).
- **5.1.1(v):** in-app deletion with confirmation and a subscription warning (`ios/Yabidi/Features/Home/SettingsView.swift:59-61`, `:340-351`); web guide `web/src/views/DeleteAccountPage.astro`.
- **5.1.2(i):** permission sheet before the first message, naming Anthropic (`ios/Yabidi/Features/Assistant/AssistantModel.swift:620-647`); voice mode goes through the same sheet (`ios/Yabidi/Features/Assistant/Voice/VoiceConversation.swift:93`).
- **AI transparency:** "talking to AI" label and a no-advice line (`ios/Yabidi/Features/Assistant/AssistantView.swift:66-67`, `AssistantMessageViews.swift:43-49`); report form and endpoint (`ios/Yabidi/Features/Assistant/Voice/VoiceViews.swift:288-346`, `api/cmd/api/routes.go:74-75`).
- **Safety:** finance-only scope, crisis tool, "tool output is data" rule (`api/internal/chat/prompt_en.go:33-52`); no change is saved without confirmation, and changes can be undone (`api/README.md:16`).
- **Minimum data:** no full card numbers, CVV, expiry, IBAN or national ID (`ios/Yabidi/Features/Accounts/AddAccountView.swift:257`); voice is transcribed on the device (`ios/Yabidi/Features/Assistant/Voice/SpeechTranscription.swift:5-10`). Attached receipts and statements are read on the device and masked before sending: card numbers except the last four digits, IBANs, TCKN, SSN, SIN, email addresses and the user's name (`ios/Yabidi/Services/DocumentMasker.swift`, `spec/document-masking.json`); the server masks any card number the phone missed (`api/internal/chat/cardmask.go`); the image or file never leaves the device.
- **No tracking:** `NSPrivacyTracking` false, no third-party SDKs (`ios/Yabidi/PrivacyInfo.xcprivacy:92-95`).
- **Export compliance:** `ITSAppUsesNonExemptEncryption = false` (`ios/Config/Info.plist:24-25`).
- **System features:** notifications are optional, as 5.1.2(i) requires ("Not now", `ios/Yabidi/Features/Onboarding/OnbNotifyStep.swift:51`); Face ID uses LocalAuthentication, as 2.5.13 requires (`ios/Yabidi/Features/Lock/LockView.swift:2`, `:46`).

## 3. User-flow proposals: AI-first in the first 60 seconds

A reviewer's first minute today: launch animation (≈3 s) → carousel whose first slide promises receipt photos (accurate since document reading shipped on 27 Sep) → sign-in → 4–5 setup steps with no AI → Summary empty state ("Add account"). The assistant appears only if they open the center tab. With the review account (setup already done) they land on Summary, where the only AI element is the last card, shown only when last month's grocery data exists (`ios/Yabidi/Features/Home/HomeView.swift:24-27`).

Target minute: welcome says "Manage your money by talking" → sign-in → "Meet your assistant" (permission) → Assistant opens with a chip → one tap adds a transaction through a confirmation card → Summary opens with "Ask yabidi".

There is **no separate review build.** The binary App Review approves is the one users get, so every change below ships to everyone.

| # | Proposal | Files | Claude Design approval |
|---|---|---|---|
| F1 | **Welcome copy leads with AI.** Adopt YbWelcome ("Manage your money by talking." / "Paranı konuşarak yönet.") with three benefit lines, or keep the carousel with new slides: 1) "Just tell it" – "Type or say 'coffee $4.50'. The assistant prepares it; you confirm." 2) "Ask about your money" – "'Where did my money go this month?' Answers come from your own numbers." 3) "Budgets, goals and a debt plan" – "Simulation, not advice." ~~Remove the receipt-photo claim.~~ The receipt-photo line may stay: document reading shipped (27 Sep). | `ios/Yabidi/Features/Launch/LaunchView.swift:77-99`, `:309-313`; `design/open-questions.md` #20 | Yes (#20: option B or C) |
| F2 | **Setup ends with "Meet your assistant".** New last step using `YBPermissionPrimer`: title "Your assistant uses AI"; body "To answer, yabidi sends Anthropic, the maker of Claude, your message, the recent conversation, what the assistant remembers and a summary of your yabidi data: totals, budgets, goals, debts, accounts and recent spending by category and merchant."; bullets "Only the text of what you type or say is sent; voice stays on your iPhone", "Your email and full card numbers are never sent", "Anthropic doesn't train models on it" (confirm against Anthropic's commercial terms), "Turn it off anytime in Profile › Assistant and AI"; buttons "Allow and continue" / "Not now"; Privacy Policy link. Same sheet stays before the first message for anyone who chose "Not now". | `ios/Yabidi/Features/Onboarding/OnboardingFlow.swift:118-139`, `:257-260`; `ios/Yabidi/Features/Assistant/Voice/VoiceViews.swift:199-213` | Yes |
| F3 | **Land on the Assistant** the first time a user reaches the main screen on a device (new users and the review account). | `ios/Yabidi/App/RootView.swift:187-193`; `ios/Yabidi/Navigation/Router.swift:72` | Yes (behaviour) |
| F4 | **First-run chip that adds a transaction through the AI.** First opening chip: "Add coffee $4.50" (same in CA; "Kahve 85 TL ekle" in TR; amount in the profile's currency). Tapping sends it to Claude → `propose_transactions` card → Confirm → toast with Undo → follow-up chips "Where did my money go this month?" and "What if I pay $200 more on my cards?". The empty Transactions chip should send, not just switch tabs. Decide whether this first message counts toward the 10 free messages. | `ios/Yabidi/Features/Assistant/AssistantModel.swift:1388-1397`; `ios/Yabidi/Features/Transactions/TransactionsView.swift:429-431` | Yes (chip copy) |
| F5 | **"Ask yabidi" at the top of Summary.** Move the assistant card under net worth and always show it with two suggested questions (not only when last month's grocery data exists); empty state adds "Tell the assistant what you spent" next to "Add account". | `ios/Yabidi/Features/Home/HomeView.swift:15-28`, `:343-374`, `:401-418` | Yes |
| F6 | **Tab bar.** Keep the Assistant in the center. Settle the label (memory note: "Asistan" was to become "Sohbet"; EN "Assistant" or "Chat") and consider a small "AI" marker. | `ios/Yabidi/App/MainTabView.swift:31` | Yes |
| F7 | **Remove unfinished features with compile-time flags** in `Capabilities` (not remote flags; 2.3.1(a) forbids dormant features): ~~`documentReading = false` (also in sample mode)~~ `documentReading` stays on with real data (shipped 27 Sep; off in sample mode), `bankConnection = false` (row and footnote gone), `iCloudBackup = false`, `voice` (replaces `AssistantView.voiceEnabled`), `widgets`, `sampleDataEntry`. Each flag removes the entry point and every "soon" line; the feature returns in a reviewed update described in What's New. | `ios/Yabidi/App/Capabilities.swift:1-6`; `ios/Yabidi/Features/Assistant/AssistantView.swift:28`; A2, A4, A5 evidence | No (removal only) |
| F8 | **Sample data (only if the founder wants it in v1).** Minimum bar: "Explore with sample data" under the sign-in buttons; persistent "Sample data · changes aren't saved" banner; dataset per storefront (US, CA, TR); the assistant either runs on Claude through a short-lived server guest session or is replaced by a "Sign in to chat with the AI assistant" call to action (no rule-based stand-in presented as AI); document reading off. | `ios/Shared/Model/DataMode.swift`; `ios/Yabidi/Features/Launch/LaunchView.swift:103-159` | Yes |
| F9 | **Visible Report.** Small flag button under each assistant reply, opening the existing form. | `ios/Yabidi/Features/Assistant/AssistantMessageViews.swift:79-94` | Yes |
| F10 | **Settings › Assistant and AI.** AI data sharing on/off, Memory, Delete chat history, Privacy Policy. | `ios/Yabidi/Features/Home/SettingsView.swift:33-48`; `ios/Yabidi/Services/APIClient.swift:145-165` | Yes |

## 4. Review account (spec)

### 4.1 Accounts

| Address | Purpose | Data | AI allowance |
|---|---|---|---|
| `review-us@yabidi.com` | Main account for App Review (all storefronts) | US dataset, en-US | No monthly message limit (exempt from the AI quota); otherwise on the **free plan** |
| ~~`review-limit@yabidi.com` (optional)~~ | ~~Shows the free limit and the upgrade path~~ | – | Not needed: every review account is quota-exempt, and the main account already reaches the purchase screen through the free plan's limits (below) |

**Plan (founder decision relayed by the coordinator, 27 Sep 2026; `docs/decisions/launch-v1.md` §10):** review accounts are **not** Premium. They stay on the free plan so App Review can find the in-app purchase: the US dataset has two active goals and four open debts, so Plans › Goals › New goal and Plans › Debts (the Premium card instead of the payoff plan) open the purchase screen, and Summary › profile icon › yabidi Premium shows the plans. A sandbox purchase makes the account Premium like anyone else. Only the monthly AI message limit is waived, so reviewers never hit the 10-message wall.

Both are aliases on the founder's Google Workspace, so a code would reach us if one were ever sent. Sign in with Apple and Google keep working for reviewers who prefer them (they get an empty account and the normal setup).

### 4.2 API change (for the lead to assign)

**Why:** `OTP_TEST_CODE` is staging-only by design (`api/internal/config/config.go:237-251`); production needs a narrower mechanism.

**Config** (`api/internal/config/config.go`):
- `REVIEW_LOGIN_ENABLED` (default `false`).
- `REVIEW_ACCOUNTS`: JSON from the secret env file, never in the repo, for example `[{"email":"review-us@yabidi.com","codeHMAC":"<hex>","dataset":"us","aiMonthlyLimit":100,"usedAfterSeed":0}]`.
- `codeHMAC = HMAC-SHA256(HKDF(JWT_SECRET, "yabidi/review/v1"), email + "\x00" + code)`; the plaintext code lives only in App Store Connect and the founder's password manager. A small CLI (`go run ./cmd/review hmac -email … -code …`) prints the value.
- Startup validation: addresses must end in `@yabidi.com`; at most 5 entries; dataset must exist; refuse weak codes (000000, 123456, repeated or sequential digits, the staging test code); ignored in `dev`.

**Behaviour** (`api/internal/auth/email.go:39-82`):
- `POST /v1/auth/email/start`: for an allowlisted address, issue nothing and send nothing, return 204 exactly like other addresses; log `review_login_start` with the masked address.
- `POST /v1/auth/email/verify`: for an allowlisted address, compare the HMAC in constant time. Other addresses keep the normal OTP path unchanged.
- On success: upsert the email user, set `users.review = true`, run `review.EnsureSeeded`, issue tokens as usual.
- Failures: 5 wrong codes in 15 minutes → 429 `too_many_requests` with `Retry-After`; 20 in a day → entry disabled until reset, alert. Existing IP limits stay (`api/cmd/api/routes.go:45-50`). At most 50 successful review sign-ins per day.

**Seeding** (new `api/internal/review/`):
- Dataset from demo-data (proposed path `spec/demo/us.json`), loaded through the same operations the app uses, so the server derives balances, budgets and plans.
- **Dates are relative to now:** 90 days of history ending today. A fixed-date set such as the Turkish one (26 Sep 2026) would leave "this month" empty during review.
- Seed when the account has no finance data (new, or deleted by the reviewer), or when the last seed is older than 24 h and there was no activity in the last 12 h.
- Content:
  - Profile: onboarded, country US, USD, en-US, name "Alex Rivera" (fictional).
  - Accounts: checking, savings, cash, one credit card due in 2 days, one card at about 85% utilization, an auto loan, an investment account with a manual value.
  - Budgets with one category at 80–99% and one over; two goals ("Emergency fund" about 40%, "Summer trip"); recurring bills; debt strategy set.
  - Three past server reminders in the notifications list.
  - Fictional bank and merchant names (screenshots reuse this set).
  - AI consent **not** granted (the reviewer must see the permission screen); chat history and memory empty.

**Limits for review users:**
- Chat quota: review accounts are exempt, server-only (`billing.Service.AIQuotaExempt` → `chat.Quota.IsExempt`; `me.aiQuota.limit` is null). They stay on the free plan (`me.plan` FREE): the goal limit and the debt-plan lock apply. Built instead of the per-entry `aiMonthlyLimit` proposed above.
- `POST /v1/me/email/start` returns 403 `forbidden_for_review_account`, so nobody can take the address over.
- Account deletion stays allowed (5.1.1(v) test); the next sign-in re-creates and re-seeds the account.
- Push works normally (production APNs).

**Audit:**
- New `reviewLogins` collection (`at`, masked email, `userId`, IP, user agent, app version, result, request ID; TTL 400 days).
- Structured log line `"msg":"review login"`; never log the code or the full address.
- Optional email to the founder on each successful review sign-in (at most one per hour).

**Operations:** keep the entry enabled for every future review (App Store Connect: demo accounts must not expire). Rotate the code if it leaks, then update App Store Connect. Re-seed on demand with `go run ./cmd/review reset -email …` (a CLI, so no new public endpoint).

**Tests:**
- Production config accepts review entries and still refuses `OTP_TEST_CODE`.
- The allowlisted address signs in only with the right code; wrong codes count and lock.
- Other addresses behave as before; no email is sent for allowlisted addresses.
- Seeded dates are relative; email change is blocked; delete then sign-in re-seeds.
- The quota override is applied; an audit row is written; logs contain no code and no full address.

**Docs:** `api/README.md` environment table; placeholders only in `deploy/.env.production.example`.

### 4.3 AI within the free quota

- The review account has no monthly message limit, and the notes say so. A normal free account has 10.
- It is otherwise a free account: "New goal" (two active goals already) and the debt plan (four open debts) open the purchase screen, and so does the assistant's multi-debt simulation.
- A sandbox purchase grants Premium through the server (S5) and unlocks goals and the debt plan. Sandbox renewals are accelerated and eventually stop; the account then returns to the free plan (still without a message limit).

## 5. App Review Notes (draft, English)

**Before pasting,** check each line against the submitted build:
- Button labels must match the English UI exactly.
- Remove the voice line if voice mode is off.
- Remove "tap the flag" if F9 didn't ship (keep long-press).
- Remove "revokes the Sign in with Apple token" if the §2.5 P3 fix isn't done.
- Remove "Profile > Assistant and AI" if F10 didn't ship.
- Remove the chip line if F4 didn't ship; the "no message limit" sentence describes the quota-exempt review account (§4).
- Remove the "Receipts" line if document reading is off in the submitted build; check its menu labels (Take photo, Choose photo, Choose file) against the English UI.
- Purchase screens (27 Sep 2026, free-plan limits): the review account is on the free plan, so check that "New goal" (Plans > Goals) and "See Premium" (Plans > Debts) open the purchase screen with the review dataset, and that the "What if I pay $200 more" question does too.

App Review Information → Sign-in required: **User name** `review-us@yabidi.com`, **Password** the 6-digit review code. The field limit is 4000 bytes; this draft is ASCII-only and about 3,910 bytes including the contact placeholder, so the real contact line has about 90 bytes of room.

```text
SIGN IN (NO PASSWORD)
yabidi has no passwords: email sign-in uses a one-time 6-digit code. For review:
1. Tap "Continue with email".
2. Enter review-us@yabidi.com and tap "Send code".
3. Type the 6-digit code from the Password field above. No email is sent to this address; this code is fixed for App Review.
The account is prefilled with US sample data. If you delete it, signing in again creates a fresh copy. Sign in with Apple and Google also work.

WHAT YABIDI IS
yabidi is an AI-powered personal finance manager. People track spending, income, budgets, savings goals and debt payoff, also by talking to an AI assistant by text or voice. It is a tracking and planning tool only: not a bank, no bank connections, no payments or money movement, no lending, no trading and no financial advice. Figures come from our server's deterministic calculations; the AI (Claude by Anthropic, via our server) explains them and prepares changes the user must confirm.

AI ASSISTANT (center tab "Assistant")
- Before the first message, a screen asks permission to share data with Anthropic. Tap "Allow and continue".
- Tap the chip "Add coffee $4.50" or type "spent 45 dollars on groceries yesterday". A card appears; nothing is saved until you tap Confirm, and Undo is offered.
- Ask "Where did my money go this month?" for a summary of your own data.
- Ask "What if I pay $200 more on my cards each month?": free accounts get the purchase screen; Premium gets a simulation marked "Simulation, not advice".
- Ask "Which stock should I buy?": the assistant declines to advise and offers your own data.
- Voice: with the message field empty, tap the blue waveform button at its right end, allow microphone and speech recognition, and speak. Speech is transcribed on the device; only text is sent.
- Report: tap the flag under any assistant reply (or long-press it) and choose a reason.
- Receipts: tap + and choose Take photo, Choose photo or Choose file (PDF or image). The iPhone reads the text and masks card numbers, IBANs, ID numbers, emails and the user's name; only that text is sent, never the image or file. The assistant proposes the transactions; nothing is saved until you confirm.
The header always says "You're chatting with AI". This account has no message limit; free accounts get 10 a month.

PLANS
This account is on the free plan (1 active goal, a payoff plan for 1 debt). Plans tab: Budget (80% and over-budget states), Goals ("Add money" works), Debts (the list is free; the plan shows a Premium card).

REMINDERS AND NOTIFICATIONS
Our server sends payment, recurring bill, budget and weekly summary reminders even when the app is closed. Allowing notifications is optional. A sample card is due in 2 days, so a reminder arrives at 9:00 local time; earlier reminders are under the bell icon on Summary. Settings: Summary > profile icon > Notifications.

SUBSCRIPTION (sandbox)
yabidi Premium (monthly, or yearly with a 7-day free trial) adds unlimited assistant messages and goals, and one payoff plan for several debts. Purchase screen: Plans > Goals > New goal, Plans > Debts > See Premium, or Summary > profile icon > yabidi Premium; it shows price, period, auto-renewal, trial terms, Restore Purchases, Terms and Privacy. Our server verifies the sandbox transaction and unlocks Premium.

ACCOUNT DELETION
Summary > profile icon > Data > "Delete my account and data" > confirm. This deletes the account and all its data on our server and revokes the Sign in with Apple token.

AI DATA SHARING
Before the first message, the app asks for explicit permission to send the user's message, masked document text, recent conversation, assistant memory and a summary of their yabidi data to Anthropic to write replies. Users can withdraw permission, view and delete memory and delete chat history in Profile > Assistant and AI. Anthropic does not train models on this data. Privacy Policy: https://yabidi.com/privacy

Contact: Mehmet Tursucu, mehmet.tursucu@yabidi.com
```

Subscription review notes (one per product, same text): "Premium adds unlimited AI assistant messages (free: 10 a month), unlimited savings goals (free: 1 active goal) and one payoff plan across several debts (free: 1 debt). Open Plans > Goals > New goal, Plans > Debts > See Premium, or Summary > profile icon > yabidi Premium. Review account: see the app's review notes."

### 5.1 Reply to "Guideline 2.1 - Information Needed" (27 Sep 2026)

The first submission (1.0 build 346 with both subscriptions) came back as "Information Needed", as is usual for developer accounts with little review history. App Review asked for a screen recording on a physical device with the latest iOS, starting from launch: sign-up, login and account deletion, reporting of generated content, and the subscription flow showing each plan's title, length, price and the Terms of Use and Privacy Policy links. It also asked for answers 2–7 below, both in the reply and in the Notes field. The text below replaced the draft above in the Notes field (3,978 bytes, ASCII) and is the reply; the founder attaches the recording.

```text
1. SCREEN RECORDING
Attached. Recorded on a physical iPhone with the latest iOS, starting from launch: sign-up with a new email, the main features, the AI assistant and reporting a reply, buying Premium with each plan's title, length and price and the Terms of Use and Privacy Policy links, and account deletion.

2. PURPOSE AND AUDIENCE
yabidi is an AI-powered personal finance manager for adults (18+) in the US, Canada and Turkey. Many people give up on budgeting because entering and understanding their numbers takes too long. In yabidi they record spending and income by typing, speaking or adding a receipt, and see budgets, savings goals and a debt payoff plan in one place. It is a tracking and planning tool only: not a bank, no bank connections, no payments or money movement, no lending, trading or financial advice.

3. SETUP AND ACCESS
Sign-in has no password. Tap "Continue with email", enter review-us@yabidi.com, tap "Send code" and type the 6-digit code from the Password field. No email is sent; the code is fixed for review. The account has US sample data; if you delete it, signing in again creates a fresh copy. Sign in with Apple and Google also work.
Tabs: Summary, Transactions, Assistant (center), Plans (Budget, Goals, Debts), Accounts. The + button on Summary adds a transaction.
Assistant: tap "Allow and continue" on the AI consent screen, then type "spent 45 dollars on groceries yesterday". Nothing is saved until you tap Confirm. Report: tap the flag under any reply and choose a reason. There is no content from other users, so there is no one to block; users can also delete their chat history. Voice: with the message field empty, tap the waveform button. Receipts: tap + in the Assistant, then Take photo, Choose photo or Choose file; any receipt works, no sample file is needed.
Delete account: Summary > profile icon > Data > "Delete my account and data".

4. EXTERNAL SERVICES
- Our own server (Go and MongoDB on Hetzner Cloud, Finland) stores accounts and data and does all calculations.
- Anthropic Claude API, called by our server: assistant replies and memory. The app asks for permission before the first message; Anthropic does not train on this data.
- Sign in with Apple, Google Sign-In, and Resend (sends email sign-in codes).
- Apple In-App Purchase and App Store Server Notifications; Apple Push Notification service for reminders.
- On-device Apple frameworks: Vision (receipt text), Speech (voice to text) and PDFKit.
No bank data aggregators, no analytics or advertising SDKs, and no other payment processors.

5. REGIONAL DIFFERENCES
Features work the same in the US, Canada and Turkey. Only these differ: language (English, Canadian French, Turkish), currency and number formats, local bank names for labeling accounts, debt conventions (APR in the US and Canada, monthly rate in Turkey) and subscription prices.

6. REGULATION
yabidi is not a financial institution and needs no financial license: it does not hold, move or lend money, connect to bank accounts, or give investment, tax or legal advice. Users enter their own records, and projections are labeled "Simulation, not advice". Bank names appear only as text; there are no third-party logos or other protected material.

7. IN-APP PURCHASES
yabidi Premium, an auto-renewable subscription: monthly (USD 12.99 / CAD 14.99 / TRY 149.99) or yearly (USD 99.99 / CAD 109.99 / TRY 1,199.99, with a 7-day free trial for new subscribers). It adds unlimited assistant messages (free: 10 a month), unlimited savings goals (free: 1 active) and one payoff plan across several debts (free: 1 debt). Budgets, accounts, transactions and reminders are free.
Purchase screen: Summary > profile icon > yabidi Premium; Plans > Goals > New goal (this account already has one goal); or Plans > Debts > See Premium. It shows each plan's title, length and price, auto-renewal terms, Restore purchases, Terms of Use and Privacy Policy.

Contact: Mehmet Tursucu, mehmet.tursucu@yabidi.com
```

## 6. App Store metadata

Checked on 27 Sep 2026: names and subtitles ≤ 30 characters; keywords ≤ 100 **bytes** (UTF-8; Turkish and French letters count 2 bytes) with no word from the name or subtitle; promotional text ≤ 170 characters.

The i18n drafts (`i18n/appstore/*.json`, branch `worktree-agent-a0dbb37f41b5dc78d`) name the app "yabidi: Budget & Debt Planner" and lead the description with budgeting. The founder's goal points to AI-first names below; the i18n subscription paragraph and the fr-CA vocabulary notes stay as they are. Final choice: founder.

| Field | en-US | en-CA | fr-CA | tr |
|---|---|---|---|---|
| Name | yabidi: AI Budget Planner (25) | same as en-US | yabidi : budget avec l’IA (25) | yabidi: Yapay Zekâ ile Bütçe (28) |
| Subtitle | Expense tracker & debt payoff (29) | same as en-US | Dépenses, épargne et dettes (27) | Harcama takibi ve borç planı (28) |
| Keywords | money,manager,assistant,chat,spending,savings,goals,bills,subscription,finance,credit,card,loan (95 B) | same as en-US | argent,assistant,finances,personnelles,abonnements,factures,suivi,crédit,prêt,paie,objectifs (94 B) | para,asistan,gider,gelir,birikim,hedef,kredi,kartı,taksit,fatura,abonelik,finans,cüzdan,sohbet (96 B) |
| Promotional text | Tell the AI assistant what you spent, ask where your money went, and plan budgets, goals and debt payoff. Answers come from your own numbers. Simulation, not advice. (165) | same as en-US | Dites à l’assistant IA ce que vous avez dépensé, demandez où va votre argent et planifiez budget, épargne et dettes. Simulation, pas un conseil. (144) | Harcamayı yapay zekâ asistanına yaz ya da söyle, paranın nereye gittiğini sor; bütçeni, hedeflerini ve borç planını tek yerde yönet. Tavsiye değil, net rakam. (158) |

Alternatives: en "yabidi: AI Budget & Debt Plan" (29) if debt should stay in the name; tr "Zeka" instead of "Zekâ" if i18n's style guide prefers it. fr-CA follows the i18n typography notes (non-breaking space before the colon).

**Description, first lines** (the part shown before "more"):

- **en-US / en-CA:** "yabidi is an AI-powered personal finance manager. Tell the assistant what you spent, by text or voice, and it prepares the transaction for you to confirm. Ask where your money went, how your budgets are doing or when you could be debt-free, and get answers from your own numbers.
  Tracking only: yabidi isn't a bank, doesn't connect to your bank or move money, and doesn't give financial advice. Every projection is a simulation, not advice."
- **fr-CA:** "yabidi est un gestionnaire de finances personnelles propulsé par l’IA. Dites à l’assistant ce que vous avez dépensé, par écrit ou à voix haute, et il prépare la transaction pour que vous la confirmiez. Demandez où est passé votre argent, où en sont vos budgets ou quand vous pourriez être libéré de vos dettes : les réponses viennent de vos propres chiffres.
  Suivi seulement : yabidi n’est pas une banque, ne se connecte pas à votre compte bancaire, ne déplace pas d’argent et ne donne aucun conseil financier. Chaque projection est une simulation, pas un conseil."
- **tr:** "yabidi, yapay zekâ destekli kişisel finans yöneticindir. Harcamanı asistana yaz ya da söyle; asistan hareketi hazırlar, sen onaylarsın. Paranın nereye gittiğini, bütçelerinin ne durumda olduğunu ya da borçlarının ne zaman bitebileceğini sor; cevaplar kendi rakamlarından gelir.
  Yalnızca takip: yabidi banka değildir, banka hesabına bağlanmaz, para taşımaz ve finansal tavsiye vermez. Her projeksiyon simülasyondur, tavsiye değildir."

**Description rules for every locale:**
- Keep only features in the build: no widgets or sample-data sentence unless shipped; "by text or voice" only if voice ships.
- Receipts and statements from a photo or PDF are in v1 (27 Sep): say they're read on the iPhone, that card numbers and other sensitive details are masked before anything is sent, and that the assistant proposes transactions for the user to confirm. Don't say every number is masked (US and Canadian bank account numbers, addresses and phone numbers aren't). The i18n drafts (`i18n/appstore/en-US.json`, `en-CA.json`, `fr-CA.json`, `tr.json`) carry this wording.
- Include the i18n Premium paragraph (Premium adds unlimited assistant messages, unlimited savings goals and a payoff plan across several debts; the free plan has 10 assistant messages a month, 1 active goal and a payoff plan for 1 debt; charged to the Apple Account; auto-renews unless cancelled at least 24 hours before the period ends).
- End with "Terms of Use: https://yabidi.com/terms · Privacy Policy: https://yabidi.com/privacy" (localized paths for tr).

**Categories:** primary **Finance** (matches `LSApplicationCategoryType`); secondary **Productivity** (fits the assistant framing; Lifestyle is the fallback).

**Screenshots** (6.9-inch iPhone set; English, fr-CA and Turkish sets from the matching dataset):
1. Assistant adding "coffee $4.50" with the confirmation card.
2. "Where did my money go?" summary.
3. Debt "what if" simulation with "Simulation, not advice".
4. Budgets.
5. Goals.
6. Summary with "Ask yabidi".
7. Privacy: Face ID, hidden amounts, delete account.

Captions may overlay (2.3.3). No prices in screenshots (2.3.7); any Premium-only claim must say so (2.3.2).

## 7. App Privacy answers (nutrition label)

"Data used to track you": **none** (`NSPrivacyTracking` false, no ads, no third-party SDKs; `project.pbxproj` has no package references). Data sent to Anthropic, Apple, Google, Resend and hosting is processing on our behalf, not tracking.

| Data type | Collected | Linked to user | Tracking | Purpose | Source |
|---|---|---|---|---|---|
| Name | Yes | Yes | No | App Functionality | Apple/Google sign-in, setup name step, Profile |
| Email Address | Yes | Yes | No | App Functionality | Sign-in, email change, account notices |
| Phone Number | No | – | – | – | Removed from v1 |
| User ID | Yes | Yes | No | App Functionality | yabidi account ID; Apple/Google subject |
| Device ID | Yes (conservative: the APNs push token) | Yes | No | App Functionality | `devices` collection |
| Other Financial Info | Yes | Yes | No | App Functionality | Accounts, balances, transactions, budgets, goals, debts, rates, optional card last four; the masked text of attached receipts and statements (deleted from the server within 24 hours, nightly backups up to 30 days) |
| Payment Info | No | – | – | – | Apple handles payment; we never see card numbers |
| Credit Info | No | – | – | – | No credit scores |
| Photos or Videos | Yes | Yes | No | App Functionality | Optional profile photo, re-encoded on the server. Receipt and document photos are read on the device and never sent, so they aren't collected; only their masked text is (Other Financial Info). |
| Audio Data | No | – | – | – | Speech is transcribed on the device (`requiresOnDeviceRecognition`); only text is sent |
| Other User Content | Yes | Yes | No | App Functionality | Assistant messages and replies, memory facts, notes, report notes |
| Customer Support | No | – | – | – | Support is by email outside the app |
| Purchase History | Yes, once subscriptions ship | Yes | No | App Functionality | Subscription transactions and status |
| Product Interaction | Yes | Yes | No | App Functionality | Monthly assistant message count, notification read state |
| Crash Data, Performance Data | No today | – | – | – | Add both if a crash SDK (for example Sentry) is added |
| Location, Contacts, Health and Fitness, Browsing History, Search History, Sensitive Info, Other Data | No | – | – | – | – |

**Manifest changes** (`ios/Yabidi/PrivacyInfo.xcprivacy`):
- Add `NSPrivacyCollectedDataTypeDeviceID`, `NSPrivacyCollectedDataTypeProductInteraction` and (with subscriptions) `NSPrivacyCollectedDataTypePurchaseHistory`, each linked, not tracking, App Functionality.
- Add the System boot time API reason (A11).
- Give the widget extension its own manifest (A11).

**URLs:** Privacy Policy `https://yabidi.com/privacy`; User Privacy Choices (optional) `https://yabidi.com/delete-account`; Turkish `https://yabidi.com/tr/privacy` (`web/README.md:204-216`).

## 8. Age rating questionnaire

| Section | Item | Answer | Why |
|---|---|---|---|
| In-app controls | Parental Controls | No | None in the app |
| | Age Assurance | No (Yes only if the Declared Age Range API is adopted) | See the Texas note below |
| Capabilities | Unrestricted Web Access | No | Only fixed links to yabidi.com and Settings |
| | User-Generated Content | No | Nothing a user writes is shown to other users |
| | Social Media (new, required from Sept 2026) | No | No feeds, no sharing between users |
| | Messaging and Chat | No | Users can't talk to each other; the AI chat is one-to-one with the assistant |
| | Advertising | No | No ads |
| Mature themes | Profanity or Crude Humor; Horror/Fear; Alcohol, Tobacco or Drugs | None | Finance-only assistant; no such content from the app |
| Medical or wellness | Medical or Treatment Information | None | Crisis card refers people to a helpline; no medical guidance |
| | Health or Wellness Topics | No | No health advice ("health" spending category is only a label) |
| Sexuality or nudity | All items | None | – |
| Violence | All items | None | – |
| Chance-based | Contests, Loot Boxes, Simulated Gambling, Gambling | None / No | The assistant only points people with gambling problems to help |

- **Calculated rating:** 4+.
- **Override:** the Terms and policy require users to be 18+, and Apple requires the rating to match a stricter EULA age. Choose **Override to Higher Age Rating → 18+**, and set Age Suitability URL `https://yabidi.com/terms`. If the founder lowers the minimum age instead, update both legal texts first.
- **AI chatbot:** there's no chatbot question, but an 18+ rating plus the finance-only scope, crisis handling and Report keep the exposure low.
- **Texas SB 2420:** Apple says it applies from 4 June 2026 to new Texas Apple Accounts of minors (Declared Age Range API, Significant Change API, StoreKit age rating property, consent-revoked notification). Legal should confirm yabidi's obligations for the US launch.

## 9. Subscription setup

Decided (`docs/decisions/pricing-and-subscriptions.md:5-40`): one group, two products at the same level, 7-day free trial on yearly only, StoreKit 2 and our server (no RevenueCat). Prices (the founder updated them in App Store Connect on 2026-09-27): US $12.99 / $99.99 (base country), Canada CA$14.99 / CA$109.99, Turkey ₺149.99 / ₺1,199.99. The other 172 territories carry Apple's equalised prices; the subscriptions are on sale only in these three.

| | Monthly | Yearly |
|---|---|---|
| Group reference / display name | yabidi Premium / yabidi Premium (no diacritics allowed in group names) | same group |
| Reference name (≤ 64) | Premium Monthly | Premium Yearly |
| Product ID (≤ 100, permanent, never reusable) | `com.yabidi.app.premium.monthly` | `com.yabidi.app.premium.yearly` |
| Duration / level | 1 month / level 1 | 1 year / level 1 (same level: crossgrade) |
| Introductory offer | none | Free trial, 1 week, new subscribers (one intro offer per group) |
| Availability | United States, Canada, Turkey | same |
| Family Sharing | Off for v1 (can't be turned off once on) | Off |
| Review screenshot | The paywall with monthly selected, sandbox prices | The paywall with yearly selected and the trial line |

**Localizations** (display name 2–30 characters, description ≤ 45):

| Locale | Monthly name | Yearly name | Description (both) |
|---|---|---|---|
| en-US (en-CA falls back) | Premium Monthly | Premium Yearly | Unlimited AI chat, goals and debt plans |
| fr-CA | Premium mensuel | Premium annuel | IA, objectifs et plans de dettes illimités |
| tr | Premium Aylık | Premium Yıllık | Sınırsız asistan, hedef ve borç planı |

**Paywall content** (for i18n and whoever builds the StoreKit paywall):
- Title "yabidi Premium".
- Intro "yabidi Premium lifts the limits of the free plan." Three benefits: "Unlimited assistant messages, typed or spoken"; "As many savings goals as you like"; "One plan for all your debts, with strategies and what-if simulations".
- Free plan summary under the benefits (replaces "Everything else stays free…", which is no longer true): "Free plan: unlimited budgets, accounts, transactions and reminders, 1 active goal, a payoff plan for 1 debt and 10 assistant messages a month." The message count comes from the server (`me.aiQuota.limit`).
- Opened from a Premium feature, the paywall first says why in an info banner: "More than one active goal is part of Premium." (Plans › Goals › New goal) or "Planning several debts together is part of Premium." (Plans › Debts › See Premium, debt detail, the assistant's simulation).
- Plan cards: yearly shows the billed amount "$99.99/year" most prominently, "about $8.33/month" smaller, "7-day free trial" only when eligible; monthly shows "$12.99/month". All prices come from `Product.displayPrice`.
- Footer: "Payment is charged to your Apple Account when you confirm (or when the free trial ends). The subscription renews automatically at the same price unless you cancel at least 24 hours before the end of the current period. Manage or cancel in Settings › your name › Subscriptions."
- Links: Restore Purchases, Terms of Use (`/terms` or Apple's standard EULA), Privacy Policy.
- Subscribers get "Manage subscription" (`manageSubscriptionsSheet`) in Settings.

**Server and App Store Connect:**
- App Store Server Notifications V2 production and sandbox URLs on `api.yabidi.com` (Caddy opens only that path).
- Accept sandbox transactions in production (S5).
- Create an In-App Purchase key if the server queries the App Store Server API.
- Submit both subscriptions with version 1.0 (App Store Connect requires the first subscription to go with an app version).

## 10. Pre-submission checklist

Ordered; the owner follows the dash. Items marked (ASC) happen in App Store Connect.

**Accounts, agreements and keys**
1. Decide individual vs organization developer account (§2.7); if organization, get a D-U-N-S number and contact Apple before any release. — founder
2. Paid Apps Agreement, tax forms and banking active (ASC › Business); needed even for sandbox purchases. — founder
3. Sandbox Apple Accounts for internal tests (ASC › Users and Access › Sandbox). — founder
4. Keys: APNs production key; Sign in with Apple key for token revocation; In-App Purchase key (if used). App ID capabilities: Sign in with Apple, Push, App Groups (widgets). — founder
5. Google OAuth consent screen "In production"; Resend domain verified. — founder
6. DSA trader status: not needed while distribution is US, CA and TR only; required before any EU storefront. — founder (later)

**Legal and website**
7. Legal identity, postal address and support contact decided; every `TODO` closed in privacy and terms; draft banner removed. — founder, web. Update 27 Sep: banner and review notes removed, Turkish texts added; the only visible placeholder left is the operator's name (founder's decision relayed: an individual developer, no company; writing the name and contact into the public texts waits for the founder's own confirmation). No postal address is published; governing law is not set (the terms keep only the consumer-protection sentence).
8. yabidi.com deployed (Cloudflare account and DNS move are the founder's); these URLs load on a phone: `/privacy`, `/terms`, `/support`, `/delete-account`, `/tr/privacy`, `/tr/terms`, `/tr/support`. The support page shows a way to contact us. — founder, web
9. Website copy matches the app: Report button, no "coming soon" promises the app contradicts, English screenshots with US data. — web

**Server (production)**
10. `api.yabidi.com` live with Anthropic, APNs, Resend, backups and an uptime alert. — lead→api
11. Review-login allowlist and US review dataset (§4). — lead→api, demo-data
12. StoreKit entitlement verification, ASSN V2 (production and sandbox), `me` entitlement, quota wiring (A1, S5). — lead→api
13. Sign in with Apple token revocation in `deleteMyAccount` (P3). — lead→api
14. AI consent recorded and enforced; chat reports stored and emailed; `scan_receipt` removed from tools (done: documents arrive as attachments, A3); English fallback locale; crisis lines from country profiles (P5, C1, A3, A6, C3). — lead→api

**App**
15. English UI and US/CA formats; fr-CA and tr; English purpose strings (A6, P6). — i18n
16. Unfinished features removed with compile-time flags; paywall and Settings copy fixed (A2, A4, A5, S1, F7). — lead→iOS, i18n, widgets
17. StoreKit 2 paywall with real prices, eligibility, restore and legal links (A1, S2, S3). — lead→iOS
18. Legal links to yabidi.com from launch, Settings, paywall, AI consent (P1). — lead→iOS
19. AI consent copy, Settings › Assistant and AI, visible Report (P4, P5, F2, F9, F10). — assistant-voice
20. Privacy manifests: System boot time reason; widget manifest; new data types (A11, §7). — assistant-voice, widgets
21. Official Sign in with Apple button and Google logo (L1). — lead→iOS
22. AI-first flow changes approved in Claude Design, then built (§3). — founder, then lead→iOS

**App Store Connect**
23. (ASC) Metadata for en-US, en-CA, fr-CA, tr (§6); copyright "2026 <seller name>". — i18n, founder
24. (ASC) Screenshots from the review dataset (§6); no IAP promotion images needed. — demo-data
25. (ASC) Categories Finance + Productivity. — founder
26. (ASC) Age rating per §8, including the social media questions. — founder
27. (ASC) App Privacy per §7, with Privacy Policy URL. — founder
28. (ASC) Subscriptions per §9, with review screenshots and notes. — founder
29. (ASC) Pricing and availability: United States, Canada, Turkey only; free app. — founder
30. (ASC) App Review Information: contact name, email, phone; sign-in with the review account; notes from §5 after the pre-paste check. — founder
31. (ASC) Export compliance: already answered by `ITSAppUsesNonExemptEncryption = false` (`ios/Config/Info.plist:24-25`; HTTPS and Keychain only); just confirm no prompt appears for the build. — founder
32. (ASC) Version release: Manual, so the website's `APP_STORE_LIVE` switch and launch happen together. — founder

**Test and submit**
33. Release build pointing at `api.yabidi.com`, tested on an iOS 27 iPhone, an iPad (compatibility mode), a NAT64 network; flows: Apple (with Hide My Email), Google, email, review login, consent, chat, voice, report, sandbox buy, restore, trial, delete account, notifications. — lead
34. Optional: TestFlight external beta review as a dry run. — lead
35. Submit version 1.0 with both subscriptions attached; watch Resolution Center daily until approval. — founder

### Decisions the founder must make

1. Individual or organization developer account before launch (5.1.1(ix); later migration is costly).
2. App name and subtitle: AI-first ("yabidi: AI Budget Planner", "yabidi: Yapay Zekâ ile Bütçe") or the i18n drafts.
3. Sample-data mode in v1: drop it (recommended) or build it to the F8 bar.
4. Voice mode and widgets in v1, or held for an update.
5. Minimum age 18 with an 18+ rating override, or a lower age with rewritten legal texts.
6. Claude Design approvals: welcome screen (#20), "Meet your assistant" step, first-run chip, Home "Ask yabidi" card, visible Report button, Settings › Assistant and AI, tab label, official sign-in buttons (#21).
7. Whether the first-run demo message counts toward the 10 free messages; review account allowance (decided 27 Sep: free plan, exempt from the message limit; §4).
8. Legal identity and the public contact details for the policy, support page and App Store Connect (27 Sep: decided as an individual developer, no company; the name and legal contact go into the texts once the founder confirms them himself); Texas SB 2420 check with legal; Anthropic terms for the "no training" line.
9. Confirm prices, the yearly-only trial and Family Sharing off; secondary category.

## Sources (fetched 27 Sep 2026)

- App Review Guidelines: https://developer.apple.com/app-store/review/guidelines/ (2.1, 2.2, 2.3, 2.4.1, 2.5.5, 2.5.16, 3.1.1, 3.1.2, 4.7, 4.8, 5.1.1, 5.1.2, 1.2)
- Guideline updates: 13 Nov 2025 (5.1.2(i) third-party AI, 5.1.1(ix)) https://developer.apple.com/news/?id=ey6d8onl; 6 Feb 2026 https://developer.apple.com/news/?id=d75yllv4
- Offering account deletion in your app: https://developer.apple.com/support/offering-account-deletion-in-your-app/
- App privacy details: https://developer.apple.com/app-store/app-privacy-details/
- Privacy manifest requirement for uploads: https://developer.apple.com/news/?id=r1henawx
- Auto-renewable subscriptions (sign-up screen requirements): https://developer.apple.com/app-store/subscriptions/
- Offer auto-renewable subscriptions: https://developer.apple.com/help/app-store-connect/manage-subscriptions/offer-auto-renewable-subscriptions
- In-app purchase information (limits, review screenshot): https://developer.apple.com/help/app-store-connect/reference/in-app-purchases-and-subscriptions/in-app-purchase-information
- Platform version information (keywords 100 bytes, review notes 4000 bytes, demo account must not expire): https://developer.apple.com/help/app-store-connect/reference/app-information/platform-version-information
- Age ratings: https://developer.apple.com/help/app-store-connect/reference/app-information/age-ratings-values-and-definitions and https://developer.apple.com/help/app-store-connect/manage-app-information/set-an-app-age-rating
- Social media age rating questions (required from Sept 2026): https://developer.apple.com/news/?id=tlur8uvi
- Texas SB 2420 update (effective 4 Jun 2026): https://developer.apple.com/news/?id=sg176nne
- Sign in with Apple relay domain: https://developer.apple.com/news/?id=1ptvdtcm
- Enrollment (organization, D-U-N-S, converting an individual account): https://developer.apple.com/support/enrollment/
- App transfer (Sign in with Apple and subscriptions): https://developer.apple.com/help/app-store-connect/transfer-an-app/overview-of-app-transfer
