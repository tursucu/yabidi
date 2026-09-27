# Country profiles, set C: Nordics, Central and Eastern Europe, Baltics, GR, CY, MT

Written by countries-c and researched on 26 Sep 2026 (UTC). This set covers 19 countries:
- Nordics: SE, NO, DK, FI, IS
- Central and Eastern Europe: PL, CZ, SK, HU, RO, BG, HR, SI
- Baltics: EE, LV, LT
- South-east and islands: GR, CY, MT

All 19 files pass countries-a's `validate.mjs` against `schema.json` with no errors and no warnings.

## How this was researched
- **No subagents.** The planned research subagents could not start because the session had reached its limit of concurrent subagents, so one agent did all 19 countries in sequence.
- **Search budget.** The session's shared web-search budget ran out during the Sweden research. After that, facts were checked by fetching the official page directly: the supervisor or government, the organisation's own site, or the issuer's own page.
  - Recent corporate changes were confirmed on Wikipedia pages, which cite their own sources.
  - Anything that could not be fetched is marked "not verified" or "not re-verified" in the file and listed below.
- **Support lines.**
  - Every `support` entry was fetched from the service's own site or an official page on 26 Sep 2026 (UTC). No number comes from memory.
  - Every support URL was then followed again. None lands on a different host.
  - Where no national page could be reached, 112 is sourced from the European Commission's 112 page.
- **Institution ranks** are an editorial suggestion order that blends size and consumer reach. They are not an official ranking. SE used Finance Sweden's 2025 competition report; the other countries used each country's list of banks and the banks' own reporting.
- **Merchant patterns** are written normalised (upper case, accents removed).
  - Greek (GR, CY) and Cyrillic (BG) forms are merchant and institution aliases, because the matcher now keeps every script.
  - Short or generic words that would mis-match were removed or made specific. Removed examples: TOP (LV, clashes with "top up"), PUBLIC and BAZAAR (GR), FRESH (SK), ZNANJE (HR) and LOT (PL). Made-specific examples: BITE LATVIJA and BITE LIETUVA, ARMS LTD (MT), PLL LOT (PL) and MAX BURGERS (SE and NO).
  - EPIC GAMES and GOOGLE PLAY were added so that the telecom brands Epic (CY, MT) and Play (PL) do not catch them.

## Counts

| Country | Institutions | Subtypes | Merchants | Recurring | Support (crisis/debt/gambling) |
|---|---|---|---|---|---|
| SE | 20 | 11 | 96 | 28 | 5 / 2 / 1 |
| NO | 16 | 10 | 95 | 26 | 5 / 1 / 1 |
| DK | 19 | 10 | 94 | 26 | 3 / 1 / 1 |
| FI | 16 | 9 | 91 | 23 | 2 / 2 / 1 |
| IS | 10 | 7 | 81 | 18 | 3 / 1 / 1 |
| PL | 20 | 10 | 95 | 26 | 3 / 2 / 1 |
| CZ | 18 | 10 | 90 | 25 | 3 / 1 / 0 |
| SK | 14 | 10 | 82 | 23 | 3 / 1 / 0 |
| HU | 14 | 12 | 88 | 22 | 3 / 1 / 0 |
| RO | 17 | 10 | 89 | 21 | 3 / 0 / 1 |
| BG | 13 | 9 | 80 | 19 | 3 / 0 / 0 |
| HR | 16 | 11 | 87 | 21 | 3 / 0 / 0 |
| SI | 13 | 9 | 72 | 20 | 5 / 0 / 0 |
| EE | 13 | 9 | 82 | 19 | 5 / 0 / 0 |
| LV | 12 | 7 | 76 | 18 | 3 / 0 / 0 |
| LT | 12 | 7 | 74 | 15 | 4 / 0 / 0 |
| GR | 10 | 7 | 91 | 17 | 4 / 0 / 0 |
| CY | 8 | 7 | 58 | 16 | 2 / 0 / 2 |
| MT | 11 | 8 | 52 | 16 | 5 / 0 / 1 |

Merchant tags across the set:
- `gambling` 47
- `processor` 60
- `bnpl` 22
- `atm` 12

`transactionKind` across the set: `transfer` 24 and `income` 34.

## Conventions used (the a + b policy, plus these)
- **Market:** alcohol-monopoly shops (Systembolaget, Vinmonopolet, Alko, Vínbúðin) and drugstores (dm, Rossmann, Matas, Müller, Teta, Drogas).
- **Ferries:** cruise and overnight ferries (Viking Line, Tallink Silja, Color Line, Stena Line, DFDS, Blue Star, Seajets, Virtu) are `other` + `travel`. Local ferries (Jadrolinija, Gozo Channel, Scandlines) are `transport`.
- **Bookstores** are `education` with `altCategories: ["shopping"]`.
- **P2P rails are institutions with `kinds: []`:** Swish, Vipps, MobilePay, BLIK, IRIS, Flik, KEKS Pay, Easypay and ePay.bg. Their statement lines are `other` + `transfer`.
  - Wallets that hold a balance get `kinds: ["bank"]`: Aircash, Paysera and iCard.
- **ATM networks** are `other` + `transfer` + `atm`: BANKOMAT (SE), MINIBANK (NO), OTTO (FI), HRADBANKI (IS) and EURONET (CEE, GR).
- **Charge-card default.** `minimumPayment.defaultPercent` is "100" with floor "0" where charge or deferred-payment cards are the norm: DK, IS, HR and SI.
- **Loan keys.**
  - New key `housingSavings` for building-savings loans (CZ, SK, HR).
  - `cardInstallment` is used for PL, HU, RO, HR, SI, GR and IS.
  - `leasing` is used for CZ, SK, PL, RO, HR, SI and the Baltics.
- **Pay frequency.** `payFrequency.extraPayments` is filled only for GR and MT, where statutory extra payments exist. Both are marked not re-verified.

## Proposed categories: how often each would be used

| Key | Merchants | Recurring | Fallback today if not approved |
|---|---|---|---|
| fuel | 81 | 0 | transport |
| travel | 74 | 0 | transport (airlines, ferries) or other (hotels) |
| insurance | 69 | 35 | bills |
| taxes | 25 | 26 | bills |
| kids | 7 | 19 | shopping (toys) / education (childcare) |
| savings | 0 | 14 | other (transfer to own savings) |
| giftsDonations | 13 | 0 | other |
| personalCare | 10 | 0 | shopping |
| pets | 9 | 0 | shopping |
| fees | 0 | 0 | not used: bank-fee statement texts could not be verified |

Per country (merchants/recurring):

| Country | insurance | travel | fuel | taxes | kids | personalCare | pets | giftsDonations | savings |
|---|---|---|---|---|---|---|---|---|---|
| SE | 3/3 | 5/0 | 5/0 | 2/1 | 1/1 | 1/0 | 1/0 | 1/0 | 0/0 |
| NO | 2/2 | 6/0 | 5/0 | 2/1 | 1/2 | 2/0 | 1/0 | 1/0 | 0/0 |
| DK | 3/2 | 5/0 | 5/0 | 3/2 | 1/1 | 0/0 | 1/0 | 1/0 | 0/0 |
| FI | 3/3 | 4/0 | 4/0 | 2/2 | 0/1 | 0/0 | 1/0 | 1/0 | 0/0 |
| IS | 4/1 | 3/0 | 4/0 | 1/2 | 0/1 | 0/0 | 0/0 | 1/0 | 0/0 |
| PL | 3/2 | 4/0 | 4/0 | 1/1 | 1/1 | 0/0 | 1/0 | 1/0 | 0/0 |
| CZ | 3/2 | 3/0 | 4/0 | 1/1 | 0/1 | 1/0 | 1/0 | 1/0 | 0/2 |
| SK | 4/2 | 3/0 | 4/0 | 1/1 | 0/1 | 0/0 | 1/0 | 1/0 | 0/2 |
| HU | 4/2 | 4/0 | 4/0 | 1/2 | 0/1 | 0/0 | 1/0 | 1/0 | 0/1 |
| RO | 3/2 | 3/0 | 5/0 | 2/1 | 1/1 | 1/0 | 1/0 | 1/0 | 0/1 |
| BG | 4/1 | 4/0 | 6/0 | 1/2 | 0/0 | 0/0 | 0/0 | 0/0 | 0/1 |
| HR | 4/1 | 4/0 | 4/0 | 1/1 | 0/1 | 1/0 | 0/0 | 1/0 | 0/2 |
| SI | 4/2 | 2/0 | 4/0 | 1/1 | 0/1 | 1/0 | 0/0 | 1/0 | 0/1 |
| EE | 3/2 | 4/0 | 4/0 | 1/1 | 0/1 | 0/0 | 0/0 | 0/0 | 0/1 |
| LV | 4/1 | 2/0 | 5/0 | 1/1 | 0/1 | 0/0 | 0/0 | 0/0 | 0/1 |
| LT | 5/1 | 2/0 | 4/0 | 1/1 | 0/1 | 0/0 | 0/0 | 0/0 | 0/1 |
| GR | 5/1 | 6/0 | 6/0 | 1/2 | 1/1 | 2/0 | 0/0 | 1/0 | 0/0 |
| CY | 4/2 | 5/0 | 3/0 | 1/2 | 1/1 | 1/0 | 0/0 | 0/0 | 0/0 |
| MT | 4/3 | 5/0 | 1/0 | 1/1 | 0/1 | 0/0 | 0/0 | 0/0 | 0/1 |

- **insurance** has the widest use:
  - Home and car insurance is a separate recurring bill everywhere.
  - SI has a compulsory monthly health contribution (OZP).
  - The Nordics have unemployment-fund (a-kasse) fees.
- **taxes** covers vehicle tax, property and land tax, municipal fees and the tax authority. CY, GR, HU, DK and IS each have two or more recurring tax lines.
- **savings** appears only in CEE and the Baltics. There, monthly transfers to building-savings or third-pillar pension contracts are normal.

## Product-relevant findings
1. **Card instalments like Türkiye's are common in GR, RO, HU, HR, SI and PL.** The app's taksit fields fit, and every one of these files has a `cardInstallment` loan detail with `appFit: "fits"`.

   | Country | Evidence |
   |---|---|
   | SI | NLB "nakup na obroke": 2-24 instalments (up to 60) at more than 4,200 shops |
   | GR | NBG "Επιλογή σε Δόσεις": up to 12 instalments; public debts in up to 12 interest-free instalments; shops advertise άτοκες δόσεις |
   | HU | OTP Telekom card: 24 interest-free instalments on device purchases |
   | HR | PBZ Card lets you split a purchase into instalments afterwards in the MyWay app; "na rate" at shops is common (not re-verified per issuer) |
   | PL | Balances can be split into 3-60 instalments |
   | RO | Shopping cards with "rate fără dobândă" (general practice, issuer terms not re-verified); Garanti BBVA România belongs to Türkiye Garanti Bankası |
   | IS | Card bills spread over up to 36 months (Landsbankinn); merchant raðgreiðslur not re-verified |

2. **Card minimums differ a lot. Keep the country default and let the user change it.**

   | Country | Card model and minimum |
   |---|---|
   | SE | re:member 3%, at least 200 SEK; SEB 1/20. Cap: reference rate + 20 points = 22% since 1 Jul 2026 (all consumer credit except mortgages, since 1 Mar 2025). |
   | NO | 1/60 of the balance plus interest and fees, at least 150 NOK (`plusInterestAndFees`). |
   | FI | Nordea 3-100% chosen by the holder; S-Pankki at least 40 EUR. Card rates are Euribor-linked. |
   | DK | Bank credit cards are settled in full monthly (Danske Bank). |
   | IS | Bill paid in full, with an optional 36-month spread at 15.70%. |
   | SI | Deferred cards paid on the 8th, 18th or 28th. |
   | HR | Charge (deferred full-payment) cards are common; issuer terms not re-verified. |
   | PL | Statutory maximum interest is 2 × (NBP reference rate + 3.5 points) = 15% at 4.00%. |
   | HU | OTP cards show THM 42-45%. |
   | Others | Issuer minimums could not be read and are marked "not verified". The default is "5". |

3. **Currencies.**
   - **Bulgaria has used the euro since 1 Jan 2026** at 1.95583 BGN (ECB press release). History imported from before 2026 is in BGN.
   - HR (euro since 2023) also has old kuna history.
   - The ISO minor unit is 0 for ISK, so no decimals should be shown.
   - The forint is used without fillér, and cash is rounded to 5 HUF.
4. **Week start.** CLDR lists **Iceland and Malta with Sunday** as the first day of the week, so `weekStart` is "sunday" for both. Every other country in the set is "monday".
5. **Scripts and languages.**
   - Greek (GR, CY) and Cyrillic (BG) aliases are included.
   - EE and LV have large Russian-speaking minorities. Estonia's suicide line (Eluliin) runs a separate Russian line, so a Russian UI would matter there.
   - CY lists el, en and tr, and MT lists mt and en.
6. **North Cyprus.** `cy.json` covers the Republic of Cyprus (EUR). The north uses the Turkish lira and its own banks, and Wikipedia has a list of banks in the TRNC. Turkish-speaking users there may arrive through the CY or TR App Store. This is a product decision for the founder.
7. **Mergers and renames to keep as aliases**, because old statements show the old names:

   | Country | Change |
   |---|---|
   | PL | Santander Bank Polska → Erste Bank Polska (Jan 2026); Getin → VeloBank, which is taking over Citi Handlowy retail |
   | DK | Sydbank + Arbejdernes Landsbank + Vestjysk → AL Sydbank (8 Dec 2025); Nykredit bought Spar Nord |
   | NO | Sparebanken Vest + Sør → Sparebanken Norge (2 May 2025); SR-Bank + Sørøst → SpareBank 1 Sør-Norge (1 Oct 2024); Danske's personal customers → Nordea (18 Nov 2024); Sbanken → DNB concept |
   | FI | S-Pankki made a tender offer for Oma Säästöpankki (Jul 2026, pending) |
   | IS | The Arion-Kvika merger talks were called off (Apr 2026) |
   | HU | MKB + Budapest Bank + Takarékbank → MBH (1 May 2023) |
   | RO | OTP Bank România → Banca Transilvania; Alpha Bank România → UniCredit (2025) |
   | LT | Šiaulių bankas → Artea; Medicinos bankas → Urbo bankas (31 Jan 2024); General Financing → GF bankas; Mokilizingas → Inbank |
   | GR | Attica + Pancreta → CrediaBank (2025) |
   | CY | Hellenic Bank → Eurobank Cyprus (1 Sep 2025); Astrobank → Alpha Bank |
   | MT | HSBC Bank Malta: 70% agreed to be sold to CrediaBank (2025); completion not verified |

8. **Broadcast and household charges.**

   | Country | Fee |
   |---|---|
   | CZ | TV fee 150 CZK and radio fee 55 CZK a month (since 1 May 2025, any capable device) |
   | SI | RTV prispevek 14.02 EUR a month (since Jan 2025), plus the OZP health contribution |
   | PL | Abonament RTV still exists; a reform has been planned since 2024 |
   | HR | HRT pristojba; amount not re-verified |
   | SE, NO, FI, IS | Financed through income tax |
   | DK | Media licence abolished |
   | HU, EE, LV, LT, CY, MT | No licence bill |
   | RO | Abolished in 2017 (not re-verified) |
   | SK | Abolished in 2023 (not re-verified) |
   | GR | ERT fee on electricity bills not verified |

9. **Loans the fixed-instalment model cannot fully show.**
   - IS CPI-indexed mortgages (verðtryggð): the principal grows with inflation (`appFit: "missing"`).
   - DK realkredit: a bond-funded mortgage from a separate lender, often paid quarterly.
   - NO rammelån: an interest-only home-equity line.
   - Euribor-reset mortgages in FI, the Baltics and SI.
   - FI housing-company loans are paid inside the monthly yhtiövastike.
   - SE mortgages amortise by legal rules, with the LTV cap at 90% since 1 Apr 2026.
10. **Recurring frequencies the app does not support yet.**
    - Bimonthly utility bills: CY EAC and MT ARMS.
    - Quarterly bills: Nordic water, DK realkredit, PL property tax.
    - Semiannual: NO property tax.
    - Extra salary payments: GR (Christmas, Easter, holiday allowance) and MT (statutory bonus in June and December, weekly allowance in March and September).
11. **Crisis lines with limited hours**, where the chat should point to 112 outside those hours:

    | Line | Hours |
    |---|---|
    | RO ARPS 0800 801 200 | Fri-Sun 19:00-07:00 only |
    | CY Samaritans | 16:00-24:00 |
    | SI Klic v duševni stiski | Nights only |
    | EE Eluliin Russian line | 19:00-07:00 |
    | NO Hjelpelinjen (gambling) | Weekdays 09-18 |

    Norway uses **113, not 112, for medical emergencies**. The file lists 112, 113 and 116 117.
12. **Payment habits.**
    - Swish (SE), Vipps (NO), MobilePay (DK, FI), BLIK (PL) and IRIS (GR) are transfers, not spending.
    - Many CZ bills are paid through SIPO at the post office.
    - BG households pay bills at Easypay and ePay.
    - Revolut is very large in PL, HU, RO and HR and in the Baltics.
    - Tallinn and Malta offer free public transport to residents: Malta with a personalised Tallinja card (verified on Malta Public Transport), Tallinn for registered residents (not re-verified).

## Unverified or left out (re-check before launch)
- **Support lines not verified:**
  - PL 116 123: the operator's site now shows a hosting placeholder.
  - SK Linka dôvery Nezábudka: the site did not load.
  - RO Telefonul Sufletului: the domain did not resolve.
  - LV 116 111: bernulinija.lv did not resolve.
  - CY 116 111 and a CY suicide-prevention number.
  - GR 10306: listed by the Ministry of Health only as a pandemic-era line.
  - GR 1018: the number is shown on Klimaka's site, but the hours were not verified.
- **Debt advice not found or not verifiable:** RO, BG, HR, SI, EE, LV, LT, GR, CY and MT.
  - GR: keyd.gov.gr refused connections.
  - EE: rahatarkus.ee did not resolve.
- **Gambling helplines not found or not verifiable:** CZ, SK, HU, BG, HR, SI, EE, LV, LT and GR.
  - GR: the Gaming Commission site lists no number, and the KETHEA domains did not respond.
- **Card terms not read** (issuer pages blocked or script-rendered): PL, CZ, SK, HU (minimum only), RO, BG, the Baltics, GR, CY and MT. These files use `defaultPercent: "5"` and say "not verified" in `rule`.
- **Statutory caps not confirmed:**
  - DK: the ÅOP and borrowing-rate caps. Retsinformation could not be read.
  - FI: the current cap level after the 20% introduced in 2019.
  - HU: the THM cap for cards.
  - RO, BG, SK, EE, LV and LT: the caps.
  - PL: the NBP reference rate for 2026. The last confirmed rate is 4.00%, from 4 Dec 2025.
- **Other items not re-verified:** the GR and MT extra salary payments, the CY and MT utility billing cycles, and the SK and RO licence-fee abolition. BKS Bank (SI) was left out because bks.si is now a domain-sale page.
