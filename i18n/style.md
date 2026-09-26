# yabidi writing style per language

Status: **proposal** (26 Sep 2026). The founder decides the form of address per language; native reviewers confirm the rest.
Every translation in `strings.json` and `glossary.json` follows this file and the terms in `glossary.json`.

Source rules: `design/system/README.md` (İçerik ve ses) and `docs/README.md` (Ürün ilkeleri, Sohbet politikası).

## 1. Rules for every language

**Voice.** Calm, clear, short, warm. The app shows data, offers options and asks; it never pushes.

- **No advice language.** Never "you should", "we recommend", "the best", "must" or their equivalents (de "solltest", "empfehlen"; fr "vous devriez", "nous recommandons"; es "deberías", "te recomendamos"). Use "you can", "want to…?", "one option is…".
- **Possibility, not promises.** "You could be debt-free by May 2027", never "you will be".
- **Result first, then the reason.** Include the number.
- **The disclaimer** "Simulation, not advice." sits next to every projection. It is one fixed sentence per language (see `glossary.json` › `product.simulationNotAdvice`); the app and the server must use the identical text.
- **AI disclosure.** The chat header says "You're talking to AI" (EU AI Act art. 50). Short and in the app's form of address.
- **No exclamation marks and no emoji,** in any language, including celebrations ("Nice work. Chase Freedom is paid off.").
- **Errors** say what happened and how to fix it. No apology chains; at most one short "sorry" equivalent, preferably none.
- **Calm about money trouble.** No alarm words for debt or late payments ("looks unpaid", not "LATE!"). Debt is never framed as failure.

**Brand and names.**

- **yabidi** is always lowercase and never translated, inflected with an apostrophe, or capitalised, even at the start of a sentence or in a title. Rephrase instead of inflecting: de "in yabidi", not "yabidis"; fi "yabidissa" is not allowed, use "sovelluksessa yabidi" or restructure.
- **Premium** (the paid plan) stays "Premium" in every language.
- **Apple names** use Apple's official localized names: Face ID, iCloud, App Store and Apple Wallet keep their English names, but the iOS "Settings" app is "Einstellungen" (de), "Réglages" (fr), "Impostazioni" (it), "Ajustes" (es), "Instellingen" (nl). Standard buttons (Save, Cancel, Done, Edit, Delete, OK, Undo) use the wording Apple uses in iOS for that language.

**Case.** Sentence case everywhere: titles, buttons, tabs, section headers, notification titles. Capitalise only the first word and what the language's grammar capitalises (German nouns; English proper nouns). Month and weekday names follow the language: they are lowercase in fr, es, it, nl, pt, pl, cs, sk, sv, da, nb, fi, hu, ro, bg, hr, sl, et, lv, lt, el, uk, sr, mk, bs and sq, and capitalised in en, de and ga.

**Numbers, money, dates.** Never type a currency symbol, decimal separator or date pattern into a translation. Amounts, dates and percentages are placeholders that the platform formats for the user's locale (CLDR), for example "$1,250.50", "1.250,50 €", "1 250,50 €", "82 %", "Oct 12", "12. Okt.". The design uses a real minus sign (U+2212) for expenses; the formatter handles it.

**Placeholders.** Copy every placeholder exactly (`%@`, `%lld`, `%1$@`, `{name}`) and keep each one exactly once. You may reorder positional placeholders (`%1$@`, `%2$@`) to fit the grammar. Keep markdown markers (`**bold**`) around the same content.

**Plurals.** Entries with `"plural": true` need every CLDR plural category of the language (one/few/many/other…). See `README.md` › Plural categories.

**Length.** German, Finnish, Dutch, Hungarian and Greek run 30–40% longer than English. Respect `maxChars`. When the natural translation is too long, put a shorter version in `"short"` next to `"value"`; the layout uses it when space is tight (tabs, chips, badges, widgets).

**Gender-neutral wording.** Address the user directly and avoid words that force a gender on them:

- **Adjectives and past participles** that agree with the user ("ready", "welcome", "you spent"). Rephrase: "All set" instead of "You are ready"; "Spending this week: $324" instead of a gendered past tense.
- **Role nouns.** Avoid "the user" and gendered job nouns; talk to "you".
- **Typographic inclusive forms** (German gender star, French point médian, Spanish -e/-x, Italian schwa) are not used in UI text. They hurt readability and screen readers; rephrasing is always possible.

**Punctuation.** Use the typographic apostrophe ’ and the language's own quotation marks (table below), the ellipsis character …, and the middle dot · as a separator in compact rows ("$87.40 · due Oct 12"). No exclamation marks.

## 2. Form of address: proposal

Evidence was checked on 26 Sep 2026 on the companies' public websites (the app copy usually matches the website). Where the evidence is thin, the row says "verify".

| Language | Proposal | Local practice (evidence) | Note |
|---|---|---|---|
| en-US / en-CA | you | universal | Contractions welcome (you're, can't). |
| tr | **sen** (current) | Current app copy. | Unchanged. |
| de | **du** | N26 ([n26.com/de-de](https://n26.com/de-de)), Finanzguru ([finanzguru.de](https://www.finanzguru.de/)) and Trade Republic ([traderepublic.com/de-de](https://traderepublic.com/de-de)) all use du/dein. Traditional banks (Sparkassen) still use Sie. | Lowercase du/dein in UI text. |
| fr (France + Canada) | **vous** | N26 France ([n26.com/fr-fr](https://n26.com/fr-fr)), Bankin' ([bankin.com](https://bankin.com/)) and Linxo ([linxo.com](https://www.linxo.com/)) use vous. In Canada, Wealthsimple ([wealthsimple.com/fr-ca](https://www.wealthsimple.com/fr-ca)) and KOHO ([koho.ca/fr](https://www.koho.ca/fr/)) use vous. Only youth-oriented Sumeria (ex-Lydia, [sumeria.eu](https://sumeria.eu/)) mixes in tu. | See §3.2 for the reasoning. |
| it | **tu** | Satispay ([satispay.com/it-it](https://www.satispay.com/it-it/)), N26 Italy ([n26.com/it-it](https://n26.com/it-it)) and Hype ([hype.it](https://www.hype.it/)) use tu. | |
| es (Spain) | **tú** | N26 Spain ([n26.com/es-es](https://n26.com/es-es)) and Bizum ([bizum.com/es](https://bizum.com/es/)) use tú. BBVA's app is informal too (not re-checked). | US Spanish (es-US) and Latin America later; tú works there too. |
| nl | **je** | Knab ([knab.nl](https://www.knab.nl/)) uses je/jouw. ING and bunq are informal too (not re-checked; their sites did not load). | "jij" only for emphasis; lowercase. |
| pt-PT | **tu** | Moey! (Crédito Agrícola's digital bank, [moey.pt](https://www.moey.pt/)) uses tu. Traditional banks such as ActivoBank ([activobank.pt](https://www.activobank.pt/)) use the third-person form ("você" implied). | Verify: the founder may prefer the third person for older users. Never "você" spelled out. |
| pl | **ty** | mBank ([mbank.pl](https://www.mbank.pl/indywidualny/)) uses informal forms with capitalised "Twoje/Twoich". | Capitalise Ty/Twój/Twoje in full sentences, as mBank does. Avoid gendered past tense. |
| sv | **du** | Klarna ([klarna.com/se](https://www.klarna.com/se/)) uses du, as Swedish banks generally do. | |
| da | **du** | MobilePay ([mobilepay.dk](https://www.mobilepay.dk/)) uses du. | |
| nb | **du** | Vipps ([vipps.no](https://www.vipps.no/)) uses du; De is archaic. | |
| fi | **sinä** (mostly implicit) | Nordea Finland ([nordea.fi](https://www.nordea.fi/henkiloasiakkaat/)) uses singular imperatives. | Prefer imperatives and passive forms; avoid spelling out "sinä/sinun". |
| cs | **vy** | Air Bank ([airbank.cz](https://www.airbank.cz/)) and Česká spořitelna/George ([csas.cz](https://www.csas.cz/cs/osobni-finance)) use vy. | Lowercase vy/váš in UI. Past tense with vy is gendered for one person: rephrase. |
| sk | **vy** | Same practice as Czech banks (Slovenská sporiteľňa, Tatra banka). Verify. | Lowercase in UI. |
| hu | **te** | Granit Bank ([granitbank.hu](https://granitbank.hu/)) uses te; OTP ([otpbank.hu](https://www.otpbank.hu/portal/hu/Magan)) still uses Ön. | Fintech practice is te; founder decides. |
| ro | **tu** | Salt Bank ([salt.bank](https://salt.bank/)), Banca Transilvania's digital bank, uses tu. | |
| bg | **ти** | DSK Bank ([dskbank.bg](https://dskbank.bg/)) uses ти in its app features. Verify: many banks still use Вие. | |
| el | **εσείς** (formal) | National Bank of Greece ([nbg.gr](https://www.nbg.gr/el/idiwtes)) uses the formal plural. Verify whether Greek fintechs use εσύ. | Formal is the safe default for money in Greek. |
| hr | **vi** (formal) | Zagrebačka banka ([zaba.hr](https://www.zaba.hr/home/)) uses formal imperatives. Verify. | Capitalise Vi/Vaš in running text per Croatian convention. |
| sl | **vi** (formal) | NLB ([nlb.si](https://www.nlb.si/)) uses vi. | |
| et | **sina** | Estonian digital services commonly use sina. Verify (LHV, Swedbank). | |
| lv | **tu** | Citadele ([citadele.lv](https://www.citadele.lv/lv/private/)) uses tu in its customer chat. Verify for app copy. | |
| lt | **jūs** (formal) | Swedbank Lithuania ([swedbank.lt](https://www.swedbank.lt/private)) uses jūs. | |
| is | **þú** | Icelandic uses þú universally; formal þér is archaic. | Wave 3. |
| ga | **tú** (singular) | Irish-language services address one person as tú. | Wave 3; most Irish users use English. |
| mt | **int** (informal) | Maltese apps mostly ship English; if Maltese, informal. Verify. | Wave 3. |
| uk | **ви** (formal) | PrivatBank and most banks use ви; monobank's app is famously informal. Verify with the founder. | Wave 3. Capitalised Ви only in letters, not in UI. |
| sr | **vi** (formal) | Serbian banks use vi. Script: Cyrillic (`sr`), Latin (`sr-Latn`) as a later option. | Wave 3. |
| sq | **ju** (formal) | Albanian banks use ju. Verify. | Wave 3. |
| mk | **вие** (formal) | Macedonian banks use вие. Verify. | Wave 3. |
| bs | **vi** (formal) | Same as Croatian and Serbian practice. Verify. | Wave 3. |

The pattern: informal address in Germanic, Italian, Spanish, Dutch, Nordic, Romanian, Hungarian and Portuguese fintech; formal in French, Czech, Slovak, Greek, Slovenian, Croatian, Lithuanian and most Balkan languages.

## 3. Wave 1 languages in detail

### 3.1 German (de)

- **Address:** du, dein, lowercase. Imperatives in du form: "Füge eine Ausgabe hinzu", "Tippe auf…".
- **Tone:** direct and friendly, as N26 and Finanzguru write. Avoid bureaucratic nouns ("Durchführung", "Vornahme"); prefer verbs.
- **Terms:** Umsatz / Umsätze (transaction, also the tab; German bank apps list "Umsätze", "Transaktion" sounds like trading), Umbuchung (transfer between own accounts; "Überweisung" would suggest the app sends money), Ausgabe, Einnahme, Budget, Sparziel, Schulden, Rückzahlungsplan, Kreditkarte, Kreditrahmen, Abrechnung (card statement; "Kontoauszug" is the current-account statement), Fälligkeitsdatum, Mindestbetrag, effektiver Jahreszins, Rate / Raten, Beleg (receipt), Nettovermögen. A money account is "Konto"; the yabidi login is "Account". Follow `glossary.json`.
- **Length:** the longest language in wave 1. Tabs and chips need the `short` variant often ("Transaktionen" → "Umsätze").
- **Punctuation:** quotation marks „…“; decimal comma handled by the platform; "82 %" with a space (formatter). Compound nouns are written together or with a hyphen, never as separate words.
- **Capitalisation:** nouns capitalised (grammar); otherwise sentence case. Buttons use infinitives, as iOS German does: "Fertig", "Abbrechen", "Bearbeiten", "Löschen", "Widerrufen", "Speichern" (Apple itself often writes "Sichern"; pick one and keep it).
- **Gender:** no gender star; address "du" and use neutral plurals ("alle", "Personen").

### 3.2 French (fr, fr-CA)

- **Address: vous.** Why not tu: French banking and budgeting apps overwhelmingly use vous (N26 France, Bankin', Linxo), and so do Canadian fintechs in Québec (Wealthsimple, KOHO). Tu reads as youth marketing (Sumeria/Lydia) and would feel too familiar to people discussing debt. Vous is also the norm in Québec, where French-language obligations (Law 25 context, Charter of the French language) make Canada a priority market. With vous the assistant stays warm through wording, not through the pronoun.
- **Imperatives:** "Ajoutez une dépense", "Touchez…". Buttons use the infinitive, as Apple does: "Enregistrer", "Annuler", "Modifier", "Supprimer"; the Done button is "OK", as in iOS French (Contacts, Notes).
- **Spaces:** a non-breaking space (U+00A0) before the colon; a narrow non-breaking space (U+202F) before ; ? ! and inside guillemets « … » in fr-FR. In fr-CA (OQLF), keep the non-breaking space before ":" and **no** space before ; ? !. The app uses almost no ; or ! anyway.
- **Quotes:** « … » with the spaces above.
- **Capitalisation:** sentence case; no capitals on months or days (septembre, lundi).
- **Terms:** opération (transaction), dépense, revenu, virement, budget, objectif d'épargne, dette, carte de crédit, plafond (credit limit), relevé (statement), date d'échéance, paiement minimum, TAEG (APR), paiement en plusieurs fois (installments), patrimoine net (net worth). The Summary tab is "Synthèse" and Settings is "Réglages". Avoid "soldé" (also means "on sale"), "Rapport" for the monthly report (clashes with the Report button; use "bilan") and "chat" (use "conversation"). Follow the glossary.
- **fr-CA differences:** transaction, compte chèques, courriel, épicerie, magasinage, limite de crédit, taux d'intérêt annuel (there is no TAEG in Canada), valeur nette, Sommaire. The glossary's `frCA` field lists them. Keep one `fr` translation and add `fr-CA` overrides only where a Canadian reader would find the French term foreign (see `appstore/fr-CA.json`).
- **Gender:** avoid agreement with the user ("Vous êtes prêt(e)" → "Tout est prêt"); no point médian.

### 3.3 Italian (it)

- **Address:** tu (Satispay, N26, Hype). Imperatives: "Aggiungi una spesa", "Tocca…". Buttons as Apple Italian: "Salva", "Annulla", "Modifica", "Elimina", "Fine".
- **Quotes:** « … » or “ … ”; be consistent (use “ … ” in the app, like Apple's Italian UI).
- **Capitalisation:** sentence case; months and days lowercase.
- **Terms:** movimento (tab "Movimenti"; "transazione" sounds technical), spesa, entrata, trasferimento, budget, obiettivo di risparmio, debito, carta di credito, plafond, estratto conto, scadenza, rata minima (what Italian revolving cards say), TAEG (note: the rate that drives interest is the TAN; label the field TAN if it feeds the calculation), rate, patrimonio netto, piano di rimborso (not "piano di rientro", which implies missed payments). Money accounts are "conti"; the user's yabidi login is "account". "Apple Account" stays as Apple writes it in Italian.
- **Gender:** avoid "Sei pronto/a", "Benvenuto/a"; use "Tutto pronto", "Ti diamo il benvenuto". No schwa or asterisk.

### 3.4 Spanish (es, Spain)

- **Address:** tú (N26, Bizum, BBVA). Imperatives: "Añade un gasto", "Toca…". Buttons as Apple Spanish: "Guardar", "Cancelar", "Editar", "Eliminar", "OK", "Deshacer".
- **Punctuation:** opening ¿ and ¡ are mandatory (the app avoids ¡ anyway). Quotes « … » (RAE) or “ … ”; use “ … ” consistently in UI.
- **Capitalisation:** sentence case; months and days lowercase.
- **Terms:** movimiento (transaction, tab "Movimientos"; "transacción" reads translated), gasto, ingreso, transferencia, presupuesto, objetivo de ahorro, deuda, tarjeta de crédito, límite de crédito, extracto, fecha de cierre (statement date), fecha de vencimiento, pago mínimo, TAE (the engine's monthly rate matches the TIN; label the field TIN if it feeds the calculation), cuota (one installment), pago a plazos, pago único, patrimonio neto, ticket (receipt; "recibo" is a direct-debited bill in Spain), factura, nómina (paycheck), importe (amount). Apple names: "Ajustes", "Aspecto", "Cuenta de Apple"; Done is "OK".
- **Gender:** avoid "Bienvenido/a" and "-e/-x"; use "Te damos la bienvenida", "Todo listo".

### 3.5 Dutch (nl)

- **Address:** je/jouw, lowercase (Knab, ING, Rabobank, bunq). Imperatives: "Voeg een uitgave toe", "Tik op…". Buttons as Apple Dutch: "Bewaar", "Annuleer", "Wijzig", "Verwijder", "Gereed", "Herstel".
- **Quotes:** “ … ” or ‘ … ’; use ‘ … ’ consistently, as Dutch UI copy commonly does.
- **Capitalisation:** sentence case; months and days lowercase.
- **Terms:** transactie, uitgave, inkomsten, overboeking/overschrijving, budget, spaardoel, schuld, creditcard, bestedingslimiet, bestedingsruimte, afschrift (statement), uiterste betaaldatum (due date; "vervaldatum" next to a card reads as the card's expiry date), betaaldatum verstreken (overdue; "achterstallig" suggests arrears and BKR), minimumbedrag, JKP (jaarlijks kostenpercentage), in termijnen betalen, nettovermogen, bezittingen (assets), factuur (bill; "rekening" already means account), beleggingen (never "investeringen"), buffer (emergency fund). "Bedrag toevoegen" for goals, because "geld toevoegen" reads like an iDEAL top-up. Follow the glossary.
- **Length:** long compounds; use `short` for tabs and chips.

### 3.6 Turkish (tr)

- Existing copy stays: "sen", warm and short. Turkish suffix logic (`TurkishSuffix`, `AsstTurkish`, `api/internal/calc/tr`) is used **only** for Turkish.
- Turkish writes the percent sign first ("%82") and attaches case suffixes to numbers and dates with an apostrophe ("1 Eki’de"). No other language does this.

## 4. Wave 2 and 3 notes

- **Portuguese (pt-PT):** European Portuguese, never Brazilian forms: "ecrã" (not "tela"), "telemóvel", "utilizador"; imperative in tu form ("Adiciona uma despesa"). Quotes « … ».
- **Polish (pl):** informal; capitalised Twój/Twoje in full sentences. Past tense is gendered ("wydałeś/wydałaś"): use present tense, impersonal forms ("Wydatki w tym tygodniu: …") or "Masz…". Quotes „…”.
- **Swedish, Danish, Norwegian Bokmål:** du; short and plain. Swedish quotes ”…”, Danish »…« or “…”, Norwegian «…».
- **Finnish:** imperatives and passive voice; avoid possessive suffix clashes with placeholders (write "tili %@" rather than attaching case endings to a placeholder). Quotes ”…”. Very long compounds: provide `short`.
- **Czech, Slovak:** vy, lowercase. Avoid gendered past participles ("utratil/utratila jste"): use nouns or present tense. Quotes „…“.
- **Hungarian:** te; word order puts the number first often; avoid suffixes on placeholders (write "%@ összeg" style). Quotes „…”.
- **Romanian:** tu, with correct diacritics ș ț (comma below, not cedilla). Quotes „…”.
- **Bulgarian:** ти; Cyrillic. Quotes „…“.
- **Greek:** formal plural; final question mark is the Greek ";" (U+037E or ;) for questions. Quotes «…».
- **Croatian, Slovenian, Lithuanian:** formal; avoid gendered past tense. Quotes: hr „…“, sl „…“ or »…«, lt „…“.
- **Estonian, Latvian:** informal (verify). Latvian participles are gendered: rephrase. Quotes: et „…“, lv “…”.
- **Placeholders with case endings** (fi, hu, et, lv, lt and all Slavic languages): never attach a case ending to `%@`. Restructure so the placeholder stands in its base form, for example "Account: %@" style, or put the placeholder after a noun that takes the case.
- **Wave 3** (is, ga, mt, uk, sr, sq, mk, bs): same principles; forms of address in §2 need native confirmation before translation starts.

## 5. Quotation marks

| Language | Primary | Language | Primary |
|---|---|---|---|
| en | “…” | pl | „…” |
| de | „…“ | cs, sk | „…“ |
| fr | « … » (with spaces) | hu | „…” |
| it | “…” (UI) | ro | „…” |
| es | “…” (UI) | bg | „…“ |
| nl | ‘…’ | el | «…» |
| pt-PT | «…» | hr, bs, sr | „…“ |
| sv, fi | ”…” | sl | „…“ |
| da | “…” | et | „…“ |
| nb | «…» | lv | “…” |
| tr | “…” | lt | „…“ |
| uk, mk | «…» / „…“ | is | „…“ |

## 6. Checklist for native reviewers

1. Would a local fintech app say it this way? Rewrite instead of translating word by word.
2. Is the form of address consistent (§2)?
3. Is there any advice wording, promise or exclamation mark? Remove it.
4. Are placeholders, markdown and plural forms intact?
5. Does it fit `maxChars`? If not, add `short`.
6. Are finance terms the ones in `glossary.json` and the ones your market's banks use (APR equivalent, statement, minimum payment)?
7. Set `"state": "reviewed"` for every entry you checked.
