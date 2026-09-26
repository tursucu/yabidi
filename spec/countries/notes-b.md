# Country profiles, set B: DE, AT, CH, FR, BE, NL, LU, IT, ES, PT

Written by countries-b and researched on 26 Sep 2026 (UTC). All ten files pass countries-a's `validate.mjs` against `schema.json` with no errors and no warnings.

## How this was researched
- The session's shared web-search budget ran out after the Germany research. After that, every fact in the other nine files was checked by fetching the official page directly, or it is marked as not re-verified.
- Nothing in the `support` blocks comes from memory:
  - Every entry was fetched from the service's own site or a government page.
  - Each entry is dated `verified: 2026-09-26`, the UTC date. A few pages were fetched shortly after midnight Istanbul time.
- Institution ranks are an editorial suggestion order. They blend size and consumer reach from published customer and asset figures. For DE the sources are the Bundesbank counts, the Wikipedia list of the largest banks and the Statista ranking of direct banks. For the other countries the ranks were not re-checked one by one.
- Merchant patterns are written in normalised form: upper case, ASCII, apostrophes removed.
  - Generic words that would mis-match were avoided or made specific: DIA, NOS, RICARDO, ZURICH, AMS, BASE, MEGA, JACKS, DM and MÜLLER.
  - The file notes the ones that remain ambiguous, such as the surnames HOFER and MÜLLER.

## Counts

| Country | Institutions | Subtypes | Merchants | Recurring | Support (crisis/debt/gambling) |
|---|---|---|---|---|---|
| DE | 26 | 17 | 151 | 32 | 1 / 2 / 1 |
| AT | 17 | 12 | 122 | 25 | 2 / 1 / 1 |
| CH | 20 | 11 | 136 | 25 | 1 / 1 / 1 |
| FR | 25 | 19 | 149 | 27 | 1 / 1 / 1 |
| BE | 18 | 14 | 140 | 22 | 2 / 2 / 1 |
| NL | 20 | 13 | 171 | 29 | 2 / 1 / 1 |
| LU | 16 | 12 | 82 | 18 | 1 / 1 / 0 |
| IT | 26 | 17 | 127 | 28 | 1 / 1 / 1 |
| ES | 25 | 15 | 161 | 27 | 1 / 0 / 2 |
| PT | 18 | 13 | 117 | 23 | 1 / 1 / 0 |

Merchant lists are above the requested 60–100 in most countries. Each extra entry is a distinct, common brand or generic keyword (e.g. APOTHEKE, FARMACIA, STADTWERKE), so they can stay or be trimmed.

## Conventions used (agreed with countries-a and countries-c)
- **Category policy:**

  | Merchant type | Category |
  |---|---|
  | Supermarkets, discounters, drugstores | market |
  | Pharmacies, opticians, gyms | health |
  | Rail, public transport, taxi, parking, tolls, vehicle inspection | transport |
  | Fuel stations | other + fuel |
  | Airlines, hotels, car rental, Booking/Airbnb | other + travel |
  | Telecom, energy, water, broadcast fees | bills |
  | Streaming | entertainment |
  | Gambling | entertainment + `tags: ["gambling"]` |
  | Insurers, incl. health funds | other + insurance |
  | Tax and fines authorities | other + taxes |
  | Charities | other + giftsDonations |
  | Pet shops | other + pets |
  | Toy and baby shops; childcare | other + kids |
  | Beauty and perfumery chains | other + personalCare |
  | Bookstores | education |

- **Transfers, processors and BNPL:**
  - P2P networks (Wero, Bizum, MB WAY, TWINT, Tikkie, Payconiq, Satispay, Digicash) use `transactionKind: "transfer"`.
  - Processor prefixes (PAYPAL, SUMUP, IDEAL, ADYEN, MOLLIE, BANCONTACT …) use `tags: ["processor"]`.
  - BNPL (Klarna, Riverty, in3, Scalapay, SeQura, Aplazame, Oney, Floa) is `shopping` with `tags: ["bnpl"]`.
  - ATM lines use `other`, `transfer` and `["atm"]`.
  - Salary and benefit payers use `income` with `transactionKind: "income"`.
- **Default minimum payment:** `cards.minimumPayment.defaultPercent` is "100" with floor "0" wherever charge or deferred-debit cards are the norm, which covers all ten countries. The revolving minimum is described in `rule`.
- **Extra loan keys:** `leasing` and `salaryAssignment` (Italy's cessione del quinto).

## Proposed categories: how often each would be used

| Key | Merchants | Recurring | Fallback today if not approved |
|---|---|---|---|
| insurance | 104 | 36 | bills |
| travel | 61 | 0 | transport (airlines, car rental) or other (hotels) |
| fuel | 58 | 0 | transport |
| giftsDonations | 38 | 1 | other |
| taxes | 26 | 30 | bills |
| personalCare | 25 | 0 | shopping |
| pets | 19 | 0 | shopping |
| kids | 18 | 8 | shopping (toys) / education (childcare) |
| savings | 0 | 18 | other (a transfer to own savings) |
| fees | 0 | 0 | not used: bank-fee statement texts could not be verified |

- **insurance** is by far the strongest case in Europe. Households pay health insurance directly: the Krankenkasse in CH, the zorgverzekering in NL, the ziekenfonds or mutualité in BE and the mutuelle in FR.
- **taxes** is next. People pay tax instalments themselves in CH, FR (acomptes), ES (TGSS for the self-employed), PT (IMI/IUC) and NL (municipal and water-board taxes).

## Product-relevant findings
1. **Card minimum should not default to Türkiye's 20%.** In DE, AT, CH, FR, BE, NL, LU and IT, credit cards are charge or deferred-debit cards collected in full each month, and Spanish bank cards default to full payment at month end.
   - Portugal is the exception: each holder picks 100%, a percentage or a fixed amount, and revolving balances are common. The file keeps 100% with `chargeCardsCommon: false`, and the app should ask.
2. **Usury caps.**
   - IT caps every loan quarterly (tassi soglia = TEGM × 1.25 + 4 points, maximum TEGM + 8). Italy has the only `rateCaps` block, listed per product: revolving credit is 23.18% for Q3 2025. This is the latest quarter in Banca d'Italia's downloadable series, which ended at Q3 2025 when fetched.
   - FR (taux d'usure), PT (quarterly maximum TAEG), BE (maximum JKP/TAEG), NL (statutory interest + 10 points) and CH (KKG maximum) also have caps. Their current values could not be fetched, so no numbers are given.
   - DE, AT, ES and LU have no statutory cap; courts decide usury.
3. **Extra salary payments are the norm.**

   | Country | Extra payments |
   |---|---|
   | AT | 14 salaries (June, November) |
   | ES | 14 pagas |
   | PT | 14 payments; can be paid in twelfths |
   | IT | tredicesima; quattordicesima in many CCNL |
   | BE | double holiday pay (May–June) and a 13th month |
   | NL | ≥ 8% holiday pay (May–June) |
   | CH | 13th salary |
   | DE | Weihnachtsgeld only under collective agreements |

   BE blue-collar workers are paid twice a month. Some Dutch payrolls pay every 4 weeks (`fourWeekly`), which the app itself does not support yet. Every file lists these payments in `payFrequency.extraPayments` with the months they arrive.
4. **Broadcast fees.**

   | Country | Fee and billing |
   |---|---|
   | DE | Rundfunkbeitrag 18.36 EUR/month, billed quarterly. A Federal Constitutional Court ruling on an increase is pending (hearing 23 Jun 2026). |
   | AT | ORF-Beitrag 15.30 EUR/month since 2024, plus a state levy in 4 states; billed 6, 2 or 1 times a year |
   | CH | Serafe CHF 335/year, CHF 312 from 2027 |
   | IT | canone RAI, inside the electricity bill |
   | PT | contribuição audiovisual, inside the electricity bill |
   | FR | abolished 2022 |
   | NL, BE, LU | none |

5. **Wero is replacing national schemes.** It has replaced giropay and Kwitt in DE and Paylib in FR, and is taking over from Payconiq in BE/LU and iDEAL in NL. N26 added Wero in DE and FR on 11 Aug 2026. Statement matching needs both old and new names, which the files include as aliases.
6. **Local wallets dominate P2P:** Bizum (ES), MB WAY (PT), TWINT (CH), Satispay and Postepay (IT), Tikkie (NL). Italy's Postepay Evolution prepaid card with IBAN often replaces a current account.
7. **Loans the fixed-instalment model only partly fits:**
   - Italy's cessione del quinto is deducted from gross pay and never appears on the bank statement.
   - Dutch DUO student debt is income-dependent over 35 years.
   - Swiss mortgages are interest-only, with indirect amortisation through pillar 3a.
   - Euribor-linked variable mortgages are standard in PT and ES.
   - Car leasing is huge in CH and FR (LOA/LLD).
8. **Tax-advantaged wrappers:**
   - FR: Livret A and LDDS pay 1.7% from 1 Aug 2026.
   - CH: pillar 3a, CHF 7,258 for employees with a pension fund.
   - DE: the Altersvorsorgedepot replaces new Riester contracts from 2027 (law promulgated 29 May 2026), and the Frühstart-Rente pays 10 EUR/month for children aged 6–18.
   - Also: PEA, assurance-vie, PIR, PPR (PT), lijfrente, pensioensparen and art. 111bis in LU.
9. **Rebrands and mergers encoded as aliases:**
   - DE: Barclays is now easybank (BAWAG; brand since Feb 2026, cards reissued until mid-2027). N26 Bank AG became N26 Bank SE (Jan 2025). Scalable Capital got a full banking licence in Sep 2025.
   - Other: Credit Suisse into UBS, Boursorama into BoursoBank, Crédit du Nord into SG, Orange Bank into Hello bank!, Bankia into CaixaBank, Liberbank into Unicaja, Cepsa into Moeve, T-Mobile NL into Odido, CheBanca! into Mediobanca Premier, AXA Bank into Crelan, UBI into Intesa, AfterPay into Riverty.
10. **LU and BE regional structure:**
    - In Luxembourg public transport has been free since 1 Mar 2020, and nearly half the workforce commutes across the border, so users often hold accounts in two countries.
    - Belgian support services are split by region and language. The files use `regions` on support entries, and the app should pick lines by region.
11. **Two support domains are unsafe:**
    - `aide-aux-joueurs.be`, formerly the Walloon gambling help line, now redirects to an online-casino site.
    - `kjt.lu` (Kanner-Jugendtelefon) redirects to an unrelated third-party staging host.

    Neither is used, and support links should always be re-verified before each release.

## Unverified or omitted
Support lines were left out because no official page could be fetched on 26 Sep 2026:
- FR: SOS Amitié (connection refused) and Joueurs Info Service (connection aborted repeatedly). The ANJ self-exclusion service is listed instead.
- IT: Samaritans Onlus (TLS error), the Telefono Verde Nazionale gioco d'azzardo on iss.it (request rejected) and Telefono Azzurro 19696 (not attempted).
- ES: Teléfono de la Esperanza (the page had no readable content) and jugarbien.es (DNS failure). No national public debt-advice line exists, so `debt` is empty.
- NL: OpenOverGokken, formerly Loket Kansspel (TLS error). The 0800-0113 alternative number for 113 was not shown on the fetched page.
- AT: the Spielsuchthilfe phone number could not be read; the site is listed as web-only.
- CH: Pro Juventute 147 was not fetched.
- BE: Tele-Onthaal 106 and Télé-Accueil 107 were not fetched. The Flemish debt help (CAW/OCMW) could not be verified. The Aide aux joueurs domain now redirects to a casino (see finding 11).
- PT: SNS 24 (808 24 24 24) had no readable content, Linha Vida 1414 (ICAD) was not fetched, and SRIJ self-exclusion returned HTTP 500. The Banco de Portugal client portal and consumidor.gov.pt returned 403.
- LU: the Ligue médico-sociale debt service (redirect loop), Anonym Glécksspiller (DNS failure) and Kanner-Jugendtelefon 116 111 (suspicious redirect) were left out.

Facts from general knowledge that were not re-verified after the search budget ran out (worth checking before release):
- DE:
  - giropay closing at end-2024 and Wero replacing the banks' Kwitt P2P
  - Klarna offering savings accounts in Germany
  - the OASIS national self-exclusion register, mentioned in the note of the BIÖG entry
- FR:
  - current taux d'usure values
  - the PEL rate for new plans
  - the Navigo 2026 price (the Île-de-France Mobilités site returned 403)
  - Orange Bank's migration to Hello bank!
  - Lydia now operating as Sumeria
- IT:
  - the canone RAI 2026 amount (the site blocked the fetch)
  - the MPS/Mediobanca and BPER/Pop. Sondrio deals (deliberately not encoded)
- ES:
  - the typical revolving TAE (about 18–24%)
  - the failure of BBVA's 2025 bid for Sabadell
  - the details of Orden ETD/699/2020
- NL:
  - the current maximum credit rate
  - de Volksbank's move to a single ASN Bank brand
  - BUX's acquisition by ABN AMRO
  - Knab's acquisition by BAWAG
  - the timeline for moving iDEAL to Wero
- AT: 2026 prices of the KlimaTicket, the Wiener Linien annual pass and the vignette, and the Bausparprämie rate (all left out as numbers).
- CH:
  - the KKG maximum rates and the FOPH 2026 average premium (both left out)
  - the pillar 3a limits, which are the 2025 values and assumed unchanged in 2026
  - the Eigenmietwert referendum of 2025
- BE: the pensioensparen and regulated-savings ceilings (not given as numbers).
- PT:
  - BPCE's 2025 agreement to acquire Novo Banco
  - the certificados de aforro rate (not given)
  - the contribuição audiovisual amount (not given)
- LU: the art. 111bis ceiling (4,500 EUR) and the share of cross-border workers.

## Schema gaps (raised with countries-a, now closed)
countries-a added all three to `schema.json`, and the set-B files use them:
- **Frequencies:** `fourWeekly` and `bimonthly` now exist.
  - NL payroll is `["monthly", "fourWeekly"]`.
  - IT household electricity and gas are `bimonthly`.
  - The AT ORF-Beitrag is `yearly`, which is the standard payment slip; direct debit allows 6 or 2 instalments a year.
- **Pay months:** every file now has `payFrequency.extraPayments` with the months the 13th/14th salaries and holiday pay usually arrive, so income forecasts can include them.
- **Rate caps by product:** `rateCaps.tiers[].product` lets the Italian usury thresholds be listed per product (Q3 2025):

  | Product | Threshold |
  |---|---|
  | revolving | 23.18% |
  | cardInstallment | 17.88% |
  | overdraft up to 5,000 EUR | 16.73% |
  | overdraft above 5,000 EUR | 15.14% |
  | unarrangedOverdraft | 22.89% |
  | personal | 17.78% |
  | salaryAssignment up to 15,000 EUR | 20.41% |
  | salaryAssignment above 15,000 EUR | 15.29% |

The app itself still supports only weekly, monthly and yearly recurrences.

## Numbers that expire soon

| Country | Value | When it changes |
|---|---|---|
| FR | Livret A / LDDS rate | next revision 1 Feb 2027 |
| DE | Rundfunkbeitrag | court ruling pending |
| DE | Deutschlandticket | indexed from 2027 |
| CH | Serafe | falls to CHF 312 on 1 Jan 2027 |
| CH | Krankenkasse premiums | reset every January |
| IT | tassi soglia | quarterly |
| PT | usury limits | quarterly |
| BE | maximum JKP | periodic |
| all | support contacts | re-verify before each release |

## Key sources fetched

| Country | Topic | Source |
|---|---|---|
| DE | card and overdraft rates (Jul 2026) | https://www.bundesbank.de/resource/blob/650658/3c0651ca01e0b73b3f1d20aee3f2d105/mL/s510atsuhde-data.pdf |
| DE | Sparkassen and cooperative-bank counts | https://www.bundesbank.de/de/presse/pressemitteilungen/bankstellenentwicklung-im-jahr-2025-951792 |
| DE | Barclays becomes easybank | https://www.easybank.de/easybank-de/barclays-deutschland-wird-easybank |
| DE | easybank repayment options | https://www.easybank.de/easybank-de/hilfe-und-kontakt/rueckzahlungsoptionen/ |
| DE | pension reform (Altersvorsorgedepot) | https://www.bundestag.de/dokumente/textarchiv/2026/kw13-de-altersvorsorge-1156798 |
| DE | crisis line | https://www.telefonseelsorge.de/ |
| DE | gambling help line | https://www.bioeg.de/service/infotelefone/gluecksspielsucht/ |
| DE | debt advice | https://www.meine-schulden.de/ |
| DE | debt advice finder | https://sozialplattform.de/schuldnerberatung |
| FR | Livret A | https://www.service-public.gouv.fr/particuliers/vosdroits/F2365 |
| FR | LDDS | https://www.service-public.gouv.fr/particuliers/vosdroits/F2368 |
| FR | LEP | https://www.service-public.gouv.fr/particuliers/vosdroits/F2367 |
| FR | crisis line 3114 | https://3114.fr/ |
| FR | Banque de France 34 14 | https://www.banque-france.fr/fr/a-votre-service/particuliers/faire-face-difficultes-financieres-ou-dettes |
| FR | gambling self-exclusion | https://interdictiondejeux.anj.fr/ |
| IT | usury thresholds (TEGM) | https://www.bancaditalia.it/compiti/vigilanza/compiti-vigilanza/tegm/index.html (TEGM_serie_storica.zip) |
| IT | crisis line | https://www.telefonoamico.it/ |
| IT | debt help | https://www.consultantiusura.it/ |
| IT | gambling self-exclusion | https://www.adm.gov.it/portale/giochi |
| ES | crisis line 024 | https://www.sanidad.gob.es/linea024/home.htm |
| ES | gambling help line | https://www.fejar.org/ |
| ES | gambling self-exclusion | https://www.ordenacionjuego.es/ |
| ES | card payment modalities | https://clientebancario.bde.es/pcb/es/menu-horizontal/productosservici/serviciospago/tarjetas/ |
| NL | crisis line 113 | https://www.113.nl/ |
| NL | listening line | https://www.deluisterlijn.nl/ |
| NL | debt help | https://www.geldfit.nl/ |
| NL | gambling regulator | https://www.kansspelautoriteit.nl/ |
| AT | crisis line | https://www.telefonseelsorge.at/ |
| AT | youth line | https://www.rataufdraht.at/ |
| AT | debt advice | https://www.schuldenberatung.at/ |
| AT | gambling help | https://www.spielsuchthilfe.at/ |
| AT | ORF-Beitrag | https://www.obs.at/zahlung |
| CH | crisis line 143 | https://www.143.ch/ |
| CH | debt advice | https://www.schulden.ch/ |
| CH | gambling help line | https://www.sos-spielsucht.ch/ |
| CH | Serafe fee | https://www.serafe.ch/ |
| BE | crisis line (Flanders) | https://www.zelfmoord1813.be/ |
| BE | crisis line (French-speaking) | https://www.preventionsuicide.be/ |
| BE | gambling help (Flanders) | https://www.druglijn.be/ |
| BE | debt mediation (Wallonia) | https://www.observatoire-credit.be/ |
| BE | debt mediation (Brussels) | https://www.mediationdedettes.be/ |
| PT | crisis line | https://www.sosvozamiga.org/ |
| PT | debt counselling | https://www.deco.pt/ |
| LU | crisis line | https://454545.lu/notre-offre/telephone/ |
| LU | debt advice | https://www.inter-actions.lu/ |
