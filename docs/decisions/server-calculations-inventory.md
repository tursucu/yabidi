# Telefondaki hesapların envanteri

Sunucuya taşıma (`server-calculations.md`) için çıkarılan tam liste (26 Eylül 2026, calc-inventory ajanı).
Satır numaraları o günkü `main`'e göredir. Özet: §0 kesişen bulgular (sahte sayılar, para birimi, eksik periyodik kurallar), §1 veriyi değiştiren iş kuralları, §2 ekranda gösterilen hesaplar, §3 işlem çağrı yerleri, §4 telefonda kalabilecek sunum işleri, §5 spec kapsamı.

---

# Inventory: financial calculations and business rules in the iOS app (for the move to the server)

## File legend
Every file name below is unique, so `File:line` points to exactly one of these:
- /Users/mehmettursucu/github.com/tursucu/yabidi/ios/Shared/Model/{AppStore, Models, DebtPlanner, Rules, Formatting, MockData, FinanceDiff, FinanceState}.swift
- /Users/mehmettursucu/github.com/tursucu/yabidi/ios/Yabidi/Features/Home/{HomeView, ReportView, NotificationsView, SettingsView, PaywallView}.swift
- /Users/mehmettursucu/github.com/tursucu/yabidi/ios/Yabidi/Features/Transactions/{TransactionsView, TransactionDetailView, AddTransactionView, SplitView, RecurringView, SearchView, FilterView, TxComponents}.swift
- /Users/mehmettursucu/github.com/tursucu/yabidi/ios/Yabidi/Features/Plans/{PlansView, PlanBudgetSection, PlanGoalsSection, PlanDebtsSection, PlanDebtCharts, PlanSupport, DebtDetailView, PaymentView, AddMoneyView, NewGoalView, GoalDoneView, PaidOffView}.swift
- /Users/mehmettursucu/github.com/tursucu/yabidi/ios/Yabidi/Features/Accounts/{AccountsView, AccountDetailView, AddAccountView, AccountsShared}.swift
- /Users/mehmettursucu/github.com/tursucu/yabidi/ios/Yabidi/Features/Assistant/{AssistantModel, AssistantParser, AssistantCardViews, AssistantSupport, AssistantView, AssistantMessageViews}.swift
- /Users/mehmettursucu/github.com/tursucu/yabidi/ios/Yabidi/Features/Onboarding/{OnboardingFlow, OnbBudgetStep, OnbAccountsStep, OnbNotifyStep}.swift
- /Users/mehmettursucu/github.com/tursucu/yabidi/ios/Yabidi/Services/{FinanceSnapshotBuilder, FinanceSnapshot, FinanceSync, APICoding}.swift
- /Users/mehmettursucu/github.com/tursucu/yabidi/ios/Yabidi/Navigation/Router.swift
- /Users/mehmettursucu/github.com/tursucu/yabidi/ios/Yabidi/DesignSystem/{TransactionRow, Display, Navigation}.swift
- /Users/mehmettursucu/github.com/tursucu/yabidi/ios/Yabidi/App/{AppIntents, MainTabView, RootView}.swift
- /Users/mehmettursucu/github.com/tursucu/yabidi/ios/YabidiWidgets/YabidiWidgets.swift
- Existing decision doc: /Users/mehmettursucu/github.com/tursucu/yabidi/docs/decisions/server-calculations.md. It has a coarse list of these rules and the planned operation names used in §3. `api/internal/finance/calc` does not exist yet.

## 0. Cross-cutting findings (read these first)
1. **The screens don't run the tested helpers.** These helpers in Rules.swift have spec fixtures but are never called by any screen or widget: `DueRule`, `BudgetState.classify(progress:)`, `ChartAxis`, `AmountParser`, `TurkishSuffix`. The screens use their own inline copies:
   - **Progress → budget state:** HomeView:226, PlanBudgetSection:72-77, YabidiWidgets:98-100, AssistantCardViews:845.
   - **Due-date badges:** PlanSupport:168-176, RecurringView:215-224, AccountsView:257-278, PlanDebtsSection:277-278, DebtDetailView:417-422 and 433-440, `UpcomingPayment.isSoon` (AppStore:26).
   - **Chart axes:** ReportView:648-676, PlanDebtCharts:218-236, AccountsShared:97-128.
   - **Amount input parsing:** TxComponents:54-98, PlanSupport:35-50, AccountsShared:133-156.
   - **Turkish suffixes:** HomeView:428-478, TxComponents:193-219, PlanSupport:74-153, AssistantSupport:147-171, AccountsShared:167-181.
2. **All money math ignores currency.** `income`, `expense` and `spent` add up `amount`; `assetsTotal` adds up `balance` across TRY/USD/EUR accounts; `applyBalanceEffect` adds a transaction's amount to an account's balance even when the currencies differ. The FX rates are hard-coded (TxComponents:104-110: USD 46.20, EUR 50.10). The "base currency" setting (SettingsView:18) is stored on the phone only and is never used.
3. **The phone writes computed values into data that gets synced:**
   - account balances;
   - card `minimumPayment`, `nextPaymentAmount`, `nextPaymentDate`, `originalBalance`; loan `installmentsTotal`;
   - `Transaction.approxTRY`;
   - goal `saved`, `savedThisMonth`, `completedAt`;
   - recurring payments created automatically;
   - investment `monthChangePercent`;
   - `netWorthSnapshots` (written as a side effect of the `financeState` getter);
   - `aiMessagesUsed`.
4. **Periodic rules that exist nowhere yet:**
   - no monthly reset of `savedThisMonth` or `aiMessagesUsed`;
   - no advance of a recurring payment's `nextDate` after it is paid;
   - after a debt payment, no update of card/loan `nextPaymentDate`, `nextPaymentAmount`, `minimumPayment` or `installmentsPaid`;
   - only one transaction is ever written for an N-installment purchase;
   - no notification is ever generated on the phone.
5. **The chat snapshot builder is dead code today.** `FinanceSnapshotBuilder.build(from:)` is called only by DEBUG helpers (lines 282-297). `AssistantModel` is a local, scripted assistant, and `ChatStreamClient` is not connected to it.
6. **Invented numbers sit on real-user code paths:**
   - food 3-month average 3,240 (PlanBudgetSection:128);
   - a table of "previous prices" (RecurringView:15-17);
   - made-up past returns for the investment value history (AccountDetailView:203);
   - last 3 card statements always shown as "Ödendi" (DebtDetailView:379-389);
   - fake IBAN (AccountsShared:212-229);
   - fake "last sync 09:41" (AccountsShared:12);
   - "Fiş · 12 kalem" (TransactionDetailView:230);
   - notification taps go to hard-coded demo account IDs (NotificationsView:101-102);
   - the FX rate label "‹today› kuru" (TxComponents:117).

---

## 1. Business rules that change data (class a)

### 1.1 Transactions and account balances
- **AppStore:457-472 `applyBalanceEffect(of:sign:)`**
  - Expense: a liability account goes up by the amount, an asset account goes down.
  - Income: the reverse.
  - Transfer: the source account is treated like an expense, the destination like income.
  - Called with +1 to apply and −1 to undo. Input is a Transaction; output is a change to `accounts[i].balance`.
- **AppStore:414-418 `add`**: append, apply the balance effect, highlight the row.
- **AppStore:420-425 `update`**: undo the old effect, replace the transaction, apply the new effect.
- **AppStore:428-434 `delete`**: remove and undo the effect; returns the removed transaction so it can be restored.
- **AppStore:436-440 `restore`**: add it back if missing and re-apply the effect.
- **AppStore:443-455 `split`**
  - The first part updates the original transaction's category and amount.
  - The other parts become new transactions copying only title, kind, account, date, note and source.
  - Dropped from the new parts: `toAccountID`, currency, `approxTRY`, installments, recurring flag, receipt flags.
  - The first part keeps the `approxTRY` that was computed for the full amount.
- **SplitView:36, 46-48 (split validation)**: 2 to 6 parts, every part > 0, and the parts must add up exactly to the original amount.
- **AppStore:370-377 `recordPayment`**: creates a transfer titled "‹borç› ödemesi" (category `other`) from the source account to the debt. Returns true when the debt balance reaches 0 or below.
- **AddTransactionView:555-608 `save`**
  - Installments are allowed only for an expense on a credit card (64).
  - The stored amount is one installment: total / N rounded to 2 decimals (559-560). It saves `installmentCurrent = min(original ?? 1, N)` and `installmentTotal = N` (580-581). Only one transaction is written.
  - Category is forced to `.income` for income and `.other` for transfers (561-566).
  - Title when left empty (`finalTitle`, 543-553):
    - expense → the category name;
    - income → "Gelir";
    - transfer → "‹hedef› ödemesi" if the destination is a debt, otherwise "‹hedef› transferi".
  - `needsReview` is reset on every save (582).
  - `approxTRY` is computed per installment (585).
  - The recurring link is updated (591, 599).
  - The date is the chosen day plus the time of day from `timeSource` (531-541).
- **AddTransactionView:67-74 `canSave`**: amount > 0; an expense needs a category; a transfer needs two different accounts.
- **AddTransactionView:688-730 `AddRules`**
  - `eligibleAccounts` (689-697):
    - expense: bank, cash, card;
    - income: bank, cash, investment;
    - transfer source: bank, cash, investment;
    - transfer destination: any active account except the source (314).
  - `defaultAccount` (700-709): the account of the most recent transaction of the same kind.
  - `defaultDestination` (711-718): the most recent transfer destination.
  - `normalize` (721-730): replaces an account that isn't allowed and forces 1 installment unless it's a card expense.
- **AddTransactionView:642-686 `AddSeed`**
  - When editing an installment transaction, the form shows amount × total installments (644-647).
  - "Hareket ekle" started from a loan or person account becomes a transfer to that account (675-679).
- **TxComponents:112-114 `TxFX.approxTRY`**: (amount × fixed rate), rounded to 2 decimals. It is stored in `Transaction.approxTRY`.
- **TransactionsView:296-302 `duplicate`**: copies the transaction with today's date. The source becomes manual and installment, recurring and receipt flags are dropped.
- **TransactionDetailView:298-303 `markReviewed`**: sets `needsReview` to false.
- **TransactionsView:286-293 and TransactionDetailView:290-296 `changeCategory`**: changes the category through `update`.
- **AssistantModel:355-409 `confirm`**
  - If a receipt matches an existing transaction, it sets `receiptMatched = true` on that transaction (362-377).
  - Otherwise it creates one transaction per selected item, with source `.ai`, `.receipt` or `.statement` and installment fields (379-389).
  - For a statement, if the card balance differs from the statement debt, it asks whether to update the balance (399-408).
- **AssistantModel:801-819 `updateBalance`**: sets the balance directly to the statement debt, without creating a transaction.
- **AssistantModel:747-763 `receiptResult`**: receipt-to-transaction matching (an expense with the same amount on the same day, 751-753). The receipt content itself is fake (642.50).
- **AssistantModel:765-799 `statementResult`**: fake statement items. "14 transactions, 11 already recorded" is invented (779-780). The statement debt is taken as `card.balance`.

### 1.2 Link between transactions and recurring payments (TxComponents)
- **136-142 `matches`**: same income/expense type, same category for expenses, and titles that are prefixes of each other (at least 3 characters) or equal.
- **156-167 `sync`**
  - Marking a transaction recurring with no existing match appends a monthly `RecurringPayment` (title, amount, category, account, isIncome).
  - Its `nextDate` comes from `nextMonthly(after:)` (184-188): the first monthly repeat after today.
  - Unmarking removes the matched recurring payment.
- **171-182 `set`**: toggles `isRecurring` and syncs. Undo restores the whole recurring list.

### 1.3 Accounts
- **AddAccountView:408-483 `buildAccount`**
  - Cash (421-426): institution "Nakit", `isManual`.
  - Investment (427-432): default institution "Aracı kurum".
  - Card (433-457):
    - it checks whether the balance or minimum-payment percent changed (437-438); the percent defaults to 20 (439);
    - if the balance changed, both `balance` and `nextPaymentAmount` are set to it (446-449);
    - `minimumPayment` is recomputed from balance × percent (451-453);
    - `nextPaymentDate` comes from `acctNextDate(dueDay)` (454-456);
    - `originalBalance = max(old originalBalance ?? balance, balance)` (457).
  - Loan (458-473): `installmentsTotal = paid + remaining`; `minimumPayment` and `nextPaymentAmount` = installment amount; `nextPaymentDate` from `acctNextDate`; same `originalBalance` max rule.
  - Person (474-480): interest-free (`monthlyInterestPercent = nil`), note "Faizsiz · …".
- **AppStore:408-410 `minimumPayment(balance:percent:)`**: max(balance, 0) × percent / 100, rounded to 2 decimals. Only caller: AddAccountView:452.
- **AccountsShared:184-195 `acctNextDate(day:)`**: the first date on or after today with that day of the month, clamped to the month's length.
- **AddAccountView:355-393 validation**
  - name required; institution required for bank, card and loan; last four = exactly 4 digits;
  - cash/investment ≥ 0; card limit > 0, debt between 0 and the limit, minimum percent 1–100;
  - loan: balance > 0, installments 1–480, installment amount > 0; person amount > 0;
  - interest rate 0–20.
- **AccountDetailView:353-374 `apply`**
  - Fix/update balance sets the balance directly; the difference is not recorded as a transaction (337).
  - For investments, the new value recomputes `monthChangePercent` as (value / month-start value − 1) × 100 (362). Month-start value = balance / (1 + pct/100) (195-198).
- **AppStore:402-405 `setArchived`**: archived accounts drop out of `activeAccounts` (213), and therefore out of totals, pickers, the debt plan and upcoming payments.
- **AppStore:394, 396-399**: `addAccount`, `updateAccount` (replaces the whole record).
- **Reconnect (mock): AccountsView:123-141 and DebtDetailView:313-318**: set `connectionBroken = false`.

### 1.4 Budgets
- **AppStore:285-295 `createDefaultBudgets(total:)`**
  - Only when there are no budgets.
  - Shares: home 30, market 18, food 10, bills 10, transport 8, shopping 8, entertainment 5, health 4, other 4, education 3 (%).
  - Each rounded to the nearest 50; the remainder goes to home; zero limits are dropped.
  - Only caller: OnboardingFlow:179.
- **OnboardingFlow:176-198 `applyBudget`** (this rule lives in a view)
  - When budgets already exist, they are rescaled proportionally to the new total.
  - Fixed budgets stay unchanged, unless the target is ≤ the fixed total or the fixed total ≥ the current total.
  - Rounded to the nearest 10, remainder added to the largest, then `setBudget` for each.
- **AppStore:297-303 `setBudget`**: insert or update by category.
- **PlanBudgetSection:377-392 limit editor**: limit must be > 0; undo deletes a budget that was new.
- **PlanBudgetSection:128-137, 174-184 suggestion**: mock average 3,240 rounded up to a step of 500. Shown when the current limit is lower; applying it calls `setBudget`.
- **AssistantModel:665 (with 869-874) and 494-509**: the "over budget" suggestion sets the new limit to spent rounded up to a step of 250; applying it calls `setBudget`.
- **AssistantParser:56-58 `budgetSet` intent**: "Market bütçemi 5.000 TL yap".

### 1.5 Goals
- **AppStore:337 `addGoal`.**
- **AppStore:340-348 `addMoney`**
  - Adds the amount to `saved` and `savedThisMonth`.
  - Sets `completedAt` the first time `saved ≥ target`.
  - Returns true only when the goal was just completed.
  - Does not move money between accounts.
- **Models:255 `Goal.isCompleted`**: `completedAt != nil` or `saved ≥ target`.
- **AddMoneyView:137-141 undo**: edits the goal directly (`saved −=`, `savedThisMonth −=`) and does not clear `completedAt`.
- **NewGoalView defaults**
  - Default deadline: last day of the month 12 months ahead (23-26); minimum deadline is tomorrow (193-195).
  - Savings account choices: asset accounts except investment (42); default = first goal's account, else first bank (235-240).

### 1.6 Debt plan settings
- **PlanDebtsSection:30**: the strategy picker writes `debtStrategy`.
- **PlanDebtsSection:122-159**: monthly debt budget stepper.
  - minimum = max(500, sum of minimum payments rounded up to 500) (127);
  - maximum 100,000 (128), step 500 (10), whole numbers only (131);
  - for real users the default is 0 (AppStore:60; demo uses 7,500 at :82), so the plan is infeasible until changed.
- **AssistantModel:465-475 `applyPlan`**: monthly debt budget = current + extra.
- **PaymentView defaults**
  - default choice: a loan's installment, otherwise the full balance (127-131);
  - payment sources: asset accounts except investment, bank first (167-172);
  - payment date: today means now, any other day means 12:00 (303-307).

### 1.7 Profile, AI quota, notifications, sync side effects
- **AppStore:110-122 `financeState` getter (real mode only)**: writes `netWorthSnapshots["YYYY-MM"] = netWorth` (111-113) and keeps the last 120 (68, 114). It runs on every sync (FinanceSync:267).
- **AssistantModel:238-240 `canSend` and 876-880 `countMessage`**
  - Free plan: `aiMessagesUsed < 10` (limit hard-coded at AppStore:63, not synced).
  - Counts on send (249), receipt (307), statement (331) and document photo (339).
  - Nothing ever resets it monthly.
- **AppStore:478-480 and NotificationsView:94-96**: mark notifications read.
- **FinanceSync:107-110**: `onboarded = true`.
- **FinanceSync:206**: onboarding is needed when not onboarded and there are no accounts.
- **Navigation:38 and SettingsView:231**: `amountsHidden`.
- **PaywallView:243 and SettingsView:423**: `isPremium` (mock purchase; not synced).

### 1.8 Local assistant parser (creates transactions from typed text)
- **AssistantParser:38-79 `intent`**
  - Topics it refuses (83-92).
  - Recognized intents: debtPayment, simulation, budgetSet, goalDeposit, expenses, summary, debts, budget, portfolio, goals, help, greeting.
- **Amount detection**
  - "bin" means ×1000 (120).
  - Valid range is above 0 and below 100,000,000 (121).
  - Numbers followed by a unit word are ignored (112-113, 124).
  - Amounts written with a currency are preferred (104-106).
  - Separator handling (134-156).
- **Line items (162-195)**
  - Keyword → title and category (221-308).
  - Unknown words become "Harcama"/`other`. Sentences with "yattı/geldi/kazandım" become income.
  - Day offset: "dün" = −1, "önceki/evvelsi" = −2 (197-201).
  - Account hint (203-209).
- **AssistantModel:570 and 853-867 (date and account of created transactions)**
  - Date = now + day offset.
  - Account:
    - income → bank, else cash;
    - a hinted card, cash or bank account is used;
    - rent and bills → bank;
    - amount ≤ 500 → cash;
    - otherwise card, then bank, then cash.
- **AssistantModel:683-687**: matches a goal by the first 5 letters of words.

---

## 2. Numbers computed and shown to the user (class b)

### 2.0 Shared model values and where they're shown
AppStore:
- **`BudgetStatus.progress` (13) = spent / limit (0 if no limit); `.remaining` (14) = limit − spent.**
  - progress: HomeView:138, 150; PlanBudgetSection:245, 292, 301; AssistantModel:656-660; AssistantCardViews:157; YabidiWidgets:40, 204.
  - remaining: HomeView:141; PlanBudgetSection:291, 294; AssistantModel:660; FinanceSnapshotBuilder:73.
- **`UpcomingPayment.daysLeft` (24), `isSoon` (26, ≤ 7 days):** HomeView:285, 301; YabidiWidgets:302.
- **`DaySection.total` (34) = sum of signed amounts (transfers count as 0):** TransactionsView:104; SearchView:183-184.
- **`history` (159-174)**
  - Demo: the fixed `MockData.history`.
  - Real users: up to 6 previous months, from the first transaction month on. Each has income, expense, and net worth = saved snapshot, else current net worth − signed flow after that month.
  - Used by: ReportView:511, 547; AccountsView:86; AssistantCardViews:179; OnbBudgetStep:34, 148; FinanceSnapshotBuilder:60.
- **`lastMonthByCategory` (177-183):** HomeView:23, 341; ReportView:571.
- **`lastMonthCumulative` (186-196), daily running total of last month's spending:** ReportView:526.
- **`activeAccounts`, `assetAccounts`, `debtAccounts` (213-215)**: archived excluded; debt kinds = card, loan, person (Models:107).
- **`assetsTotal` (216):** HomeView:115; AccountsView:64; AssistantModel:715; FinanceSnapshotBuilder:44.
- **`liabilitiesTotal` (217):** HomeView:116; AccountsView:65; PlanDebtsSection:101; PaidOffView:30; AssistantModel:634, 639; FinanceSnapshotBuilder:45.
- **`netWorth` (218):** HomeView:103; AccountsView:58, 88-89, 96; ReportView:581; YabidiWidgets:47, 248; FinanceSnapshotBuilder:43.
- **`netWorthChangeThisMonth` (220) = net worth − last month's net worth:** HomeView:90; AccountsView:72; YabidiWidgets:48.
- **`transactions(in:)`, `income(in:)`, `expense(in:)` (226-238).**
- **`monthIncome` (240):** HomeView:183; ReportView:508, 550, 558; RecurringView:122-123; OnbBudgetStep:135; AssistantCardViews:205, 241; FinanceSnapshotBuilder:46.
- **`monthExpense` (241):** HomeView:184; ReportView:509, 551, 558; AssistantModel:626; AssistantCardViews:206, 242, 274-275; FinanceSnapshotBuilder:47.
- **`monthNet` (242):** HomeView:193; NewGoalView:217; AssistantCardViews:243-244; FinanceSnapshotBuilder:48.
- **`savingsRate` (244):** not used anywhere (ReportView has its own copy).
- **`expenseChangeVsLastMonth` (246-249):** HomeView:216; AssistantCardViews:180.
- **`spent(_:in:)` (251-253):** HomeView:23, 340; PlanBudgetSection:340; SearchView:315; AssistantModel:624, 670; AssistantCardViews:226.
- **`daysLeftInMonth` (255-258) = max(0, days until the 1st of next month − 1):** HomeView:255; PlanBudgetSection:101; YabidiWidgets:45; FinanceSnapshotBuilder:54.
- **`budgetStatuses` (262-268, uses `classify`):** PlanBudgetSection:132, 190; AssistantModel:655; YabidiWidgets:38; FinanceSnapshotBuilder:68.
- **`budgetLimitTotal` (270):** HomeView:236; PlanBudgetSection:86; AssistantModel:654; OnboardingFlow:155, 182; OnbBudgetStep:160; FinanceSnapshotBuilder:51.
- **`budgetSpentTotal` (271, counts only categories that have a budget):** HomeView:236; PlanBudgetSection:86; AssistantModel:654; FinanceSnapshotBuilder:52.
- **`budgetRemaining` (272):** HomeView:254; PlanBudgetSection:106-113; AssistantModel:654; AssistantCardViews:245; YabidiWidgets:44; FinanceSnapshotBuilder:53.
- **`budgetProgress` (273):** HomeView:225; PlanBudgetSection:73, 81; YabidiWidgets:43.
- **`topBudgetAlert` (276-280), the over-budget and 80%-warning statuses with the highest progress:** HomeView:132; AssistantModel:663; AssistantCardViews:154.
- **`todaysTransactions` (314-316):** HomeView:316; YabidiWidgets:37.
- **`upcomingPayments` (321-329)**: active debt accounts with a date and amount, balance > 0, due in 0–30 days, sorted by date. Recurring payments are not included.
  - Used by: HomeView:276; AssistantModel:609, 640; AssistantCardViews:169; YabidiWidgets:49; FinanceSnapshotBuilder:126.
- **`activeGoals` (333):** PlanGoalsSection:20; GoalDoneView:16; AssistantModel:682, 699.
- **`totalSaved` (334), active goals only:** PlanGoalsSection:41, 44.
- **`savedThisMonth` (335):** PlanGoalsSection:45, 47; AssistantModel:705.
- **`debtOriginalTotal` (352), `debtPaidRatio` (353-356):** PlanDebtsSection:103, 106.
- **`debtPlanInputs` (358-363):** PlanDebtsSection:15, 123; AssistantModel:589; FinanceSnapshotBuilder:114.
- **`debtPlan()` (365-367):** PlanDebtsSection:18-20; DebtDetailView:80; PaymentView:110; PaidOffView:16; AssistantModel:595-596, 638; FinanceSnapshotBuilder:115.
- **`recurringExpenses` (381); `recurringMonthlyTotal` (382-390)**: excludes paused and income; weekly ×4, monthly ×1, yearly ÷12 rounded to 2 decimals. Used by: RecurringView:19, 108, 123.
- **`unreadNotificationCount` (476):** HomeView:52, 76.

Models:
- **`Transaction.signedAmount` (204-210)**: income +, expense −, transfer 0.
- **`Goal.progress` (254)** = min(1, saved / target).
- **`Goal.monthlyNeeded` (258-262)** = (target − saved) / max(1, whole months until the deadline), rounded to whole units. Used by: PlanGoalsSection:142; NewGoalView:229; FinanceSnapshotBuilder:89.

DebtPlanner:
- **`simulate` (65-143)**, monthly loop for up to 240 months:
  - interest = balance × monthly rate / 100, rounded to 2 decimals (98-104);
  - minimum payments in input order, as far as the budget allows; a shortfall sets `isFeasible` to false (106-116);
  - leftover budget by priority (79-91, 118-126): avalanche = highest rate first, ties go to the smaller balance; snowball = smallest balance first, ties go to the higher rate;
  - stops when infeasible and the total balance isn't going down (137);
  - outputs: payoff order, payoff month per debt, first-month payment per debt, cumulative interest and total-balance series, total interest rounded to 2 decimals.
- **`payoffDate` (53-56), `debtFreeDate` (58-60)**: today + N months.

Rules:
- **`BudgetState.classify(spent:limit:isFixed:)` (58-64)**: the only rules function the app actually runs (through AppStore:266).

Formatting:
- **`AppClock` (5-58)**: the date basis for every rule — Istanbul calendar, weeks start Monday, calendar-day differences, adding months clamps to the month's last day, demo "today" is fixed at 2026-09-26.

MockData (demo mode):
- Stores precomputed demo numbers: `history` (183-191), `lastMonthByCategory` (194-197), a made-up daily curve (200-207), card minimum 1748.46 (36) and notification texts (164-179).
- Demo mode starts with `debtMonthlyBudget` 7,500 and `aiMessagesUsed` 7 (AppStore:82-83).

### 2.1 Özet / Home (HomeView)
- **Insight card gating (22-25)**: shown only if last month's market spending > 0 and this month's > 0.
- **Net worth card (89-126)**: net worth, change this month (its sign sets the arrow and color), assets, liabilities.
- **Top alert (131-152)**:
  - percent = rounded `progress × 100` (138, 150);
  - "spent / limit" text and amount remaining (141).
- **Month card (182-212)**: income, expense, net; bar widths = value / max(income, expense) (185, 196-199, 422-424).
- **Spending vs last month (215-220)**: "same as last month" when the change is below 0.05% (218).
- **Budget card (224-270)**
  - progress, with an inline state (over 1 = over, 0.8+ = warning) at 226;
  - spent / limit totals, amount remaining ("aşıldı" when negative), days left in the month.
- **Upcoming (275-310)**: warning tone when due within 7 days; subtitle says "Planda" for credit cards, plus days left.
- **Today (315-335)**: total = inline sum of signed amounts (317).
- **Market insight (339-392)**: change = (this month − last month) / last month; "no change" band is ±0.5%.

### 2.2 Hareketler / Transactions
- **TransactionsView**
  - Filtered by the router filter (defaults to the current month; Router:156), grouped by day (79-80).
  - Day header shows the day total, with a + sign and green color when positive (104, 315-332).
- **TransactionDetailView**
  - Signed hero amount; for non-TRY transactions, the saved `approxTRY` with the invented "kuru" date label (104-113).
  - Installment "c/t" or "Tek çekim" (189-197).
- **AddTransactionView**
  - "≈ TRY" preview (204-208).
  - Installment note: "N × part · toplam" (426-434).
  - Card statement month (`statementLabel`, 437-444): purchase day ≤ statement day → this month's cut, otherwise next month's; the label shows the month after the cut.
  - Category suggestion (499-523): the category of the most recent expense whose title starts with what was typed (≥ 3 characters). Shown as "AI önerisi".
- **SplitView**
  - Remaining / over amount (46-48, 222-241).
  - The first part auto-balances to fill the remainder until the user edits it (266-294).
  - A new part is prefilled with what's left (296-302).
  - Invented AI split for the demo receipt (326-339).
- **RecurringView**
  - "Paid this month" = a matching transaction exists this month (22-32, via TxComponents:149-152).
  - Upcoming list sorted by `nextDate`.
  - "Bu ay ödendi" total uses the scheduled amounts, not the amounts actually charged (62).
  - Monthly total (108).
  - "Gelirinin %X'i" = monthly total / month income (120-125).
  - Price-increase insight from invented previous prices; yearly difference = difference × 12 (137-146, 158, 190-193).
  - "Hatırlat" only shows a toast; nothing is saved (177-181).
  - Due badge with a 7-day window (215-224).
  - "Variable bill" detection by title (249-253).

### 2.3 Planlar — Bütçe (PlanBudgetSection)
- Ring state computed inline (72-77).
- Summary: spent / limit totals, remaining or "aşıldı", days left or "son gün" (79-117).
- Suggestion card (128-137).
- Category rows (225-307): progress bar; fixed expense shows done; warning shows "%p · kalan"; over shows "X aşıldı"; accessibility percent.
- Editor: "Bu ay X harcandı" (340).

### 2.4 Planlar — Hedefler
- **PlanGoalsSection**
  - Total card: total saved and saved this month (active goals only) (36-57).
  - Goal ring (118-127).
  - Detail line (129-146): remaining = max(target − saved, 0); "Tarih geçti"; monthly amount needed.
- **NewGoalView (216-231)**: months until the deadline, monthly amount preview, this month's net surplus.
- **AddMoneyView**: remaining (49), progress percent (59-70), "Kalanın tamamı" chip (85-89), amount left to target (115-120).
- **GoalDoneView (13-16)**: completed / total, and the next goal = active goal with the highest progress.

### 2.5 Planlar — Borçlar
- **PlanDebtsSection**
  - Three simulations run on every render (18-21).
  - Total card (96-118): total debt, percent paid and starting total, debt-free month (or "Hesaplanamadı"), total interest.
  - Sum of minimum payments (122-124); warning banner when the plan isn't feasible (153).
  - Payoff timeline (163-180).
  - Strategy comparison (184-258): cumulative interest for both strategies; interest difference (snowball − avalanche); debt-free month for each; "quick win" (245-256).
  - Payment order (263-267).
  - Row subtitles (269-321): rate shown only in avalanche; loan "taksit n/N"; "sona koydum"; payoff-month labels; card due badge warns within 30 days (277-278); "planda kapanmıyor".
- **PlanSupport**
  - This month's interest = balance × rate / 100, rounded to 2 decimals (163-165).
  - Due badge (168-176): "Kapandı", "Tarih yok", "Gecikti", "Bugün", "Yarın", "N gün".
  - Statement cut date, clamped to the month's length (62-70).
  - Round up to a step (53-59).
- **PlanDebtCharts**: accessibility text with each debt's payoff month (97-103).
- **DebtDetailView**
  - Card usage = min(1, owed / limit) (151); available = max(limit − owed, 0) (156); warning at 80% usage (161).
  - Loan: installments paid / total and remaining (164-176). Other debts: percent paid (177-186).
  - Tiles (201-245): "Planda bu ay" = first-month payment from the plan (206-207), and payoff month.
  - Statement cut caption (349-352).
  - Statements tab (356-398): whether this month's statement is already cut, and the current amount = next payment amount or balance. The past 3 months are invented.
  - Installments tab (402-440): remaining count, next 6 due dates (next payment date + k months), 7-day warning.
  - Available limit (463).
  - Interest footnote (500).
- **PaymentView**
  - Options (106-124):
    - "Planned" = the plan's first-month payment, shown if it's between 0 and the balance and different from the minimum;
    - "Minimum" = shown if between 0 and the balance;
    - "Full" = the balance.
  - Balance after payment, or "Bakiye yetmiyor" (220-237).
  - Remaining debt and interest note (258-292).
- **PaidOffView**: closed count, next debt from the plan order, remaining total, amount closed = max(balance + last payment, 0) (13-17, 30, 46-52).

### 2.6 Hesaplar / Accounts
- **AccountsView**
  - Net worth card (54-69) and change line (71-82).
  - Net worth series = past months + current (85-91); trend sentence (93-101).
  - Group totals by account kind (145-157); these ignore currency.
  - Due line within 30 days (257-278).
- **AccountDetailView**
  - Investment change this month = balance − month-start value (146-157).
  - Invented value history (178-213).
  - "Bu ay" Giren = income + incoming transfers; Çıkan = expenses + outgoing transfers (225-250).
  - Fake "last updated" times (168-174).
- **AccountsShared**
  - `acctBankType` (200-204): account subtype guessed from the name and currency.
  - Fake IBAN (212-229).
  - Fake sync state (8-17).

### 2.7 Rapor / Report (ReportView)
- Net (449); savings rate = net / income (450).
- **Week (461-498)**: last 7 days — income/expense, daily bars, category breakdown, running spend vs the 7 days before, top merchants.
- **Month (501-539)**
  - Bars: up to the 5 previous months plus this one.
  - Categories for this month.
  - Running spend vs `lastMonthCumulative` (drawn only if any value > 0).
  - Axis domain = days in the month (or last month's length if longer).
- **Year (542-590)**
  - Income/expense = previous months of this year from history + this month.
  - Categories: real users = all expenses since 1 January; demo = this month + last month.
  - Net worth line; top merchants for the calendar year.
- **Category slices (593-609)**: top 4 categories excluding `other`; everything else, including `other`, is grouped as "Diğer". Legend share % (185-210).
- **Cumulative spend (620-630).**
- **Top merchants (633-643)**: grouped by exact title; top 3 by total.

### 2.8 Search / Filter
- **Router:153-188 `TransactionFilter`**
  - `matches`: type, month window, accounts (source or destination), categories, sources, needs-review.
  - `activeCount`, `isDefault`.
- **FilterView**: live match count (27, 177-194); month chips going back 12 months (78-106).
- **TransactionsView:18-20**: filter badge count.
- **SearchView**
  - Matching (261-296): title, note, category name, account name, or amount digits.
  - Matching categories (298-300).
  - Summary "N hareket · period" (302-311).
  - Total = sum of signed amounts (151). Transfers count as 0 in the total but rows show them as negative (370-372).
  - "Bütçe spent / limit" line (314-321).
  - 20 results per page (18, 195-199).
- **TxComponents:258-261**: account choices = accounts that appear in any transaction.

### 2.9 Assistant / chat
- **AssistantCardViews**
  - Insight sentences (151-189): budget alert, next upcoming payment (credit card first), spending trend (±0.5% counts as the same).
  - Month overview (194-218).
  - Spending summary (221-279): income, expense, net, budget remaining; top 3 categories; share of total spending (273-278).
  - Confirmation result total (541-551).
  - Simulation card (671-792): debt-free date old vs new, total interest rounded to whole units, remaining-balance series.
  - Suggestion card: progress and inline state (844-845).
- **AssistantModel replies**
  - Expenses total (577).
  - Simulation: plan at the base budget vs base + extra (588-598).
  - Which debt a payment is for (600-619).
  - Summary: largest category (621-631).
  - Debts (633-650): total, debt-free date, next payment, interest.
  - Budget (652-667): top 2 over-budget and top 2 warning categories.
  - Budget-set reply (669-679); goal deposit (681-696); goals (698-711).
  - Portfolio (713-733): each asset's share %.
- **AssistantView:104-106 and AssistantMessageViews:245**: free-message quota checks.
- **FinanceSnapshotBuilder** (the chat context; not called anywhere yet)
  - Spend windows (10-35): last 30 days, this week (starting Monday), last week.
  - Totals (39-55): days left clamped to 0–31; last month's totals from history, else from transactions (58-65).
  - Budgets (67-78): `usedPercent` rounded half-up, capped at 10,000, max 20 rows (220-224).
  - Goals (80-92): `progressPercent` capped at 100.
  - Debt plan (113-123): months clamped to 0–600.
  - Upcoming payments with their kind (125-135); recurring sorted by date, max 40 (138-153); accounts, max 30 (156-167).
  - Category amounts per window, sorted, max 11 (170-189).
  - Top merchants (192-215): grouped by lowercased title, top 8.
  - Name cleaning (242-247).

### 2.10 Widgets (YabidiWidgets)
- For real users the summary is empty and widgets only say "yabidi'yi aç"; data shows in demo mode only (10-23).
- `YabidiSummary` (25-51): today's total and count, budget progress and remaining, days left, 2 most critical budgets, net worth and change, next payment.
- Inline progress → state rule (98-100).
- Critical budget rows spent/limit (197, 204); "Kalan X · N gün" (214).
- Net worth change always shows the up arrow and positive color, even when negative (254).
- Lock-screen gauge (292-295); next payment days left (302); today's total (312).

### 2.11 Notifications
- **Nothing on the phone generates notifications.** Only OnbNotifyStep:67 asks for permission. Text, tone and numbers arrive precomputed (MockData:164-179).
- Unread count: AppStore:476.
- Grouping and styling: NotificationsView:41-48, 110-169.
- Tapping a notification opens hard-coded demo IDs (101-102); notifications don't carry a target record.
- Notification preferences are stored on the phone only (SettingsView:18-22, 212-217): payment reminder 3 days before, budget alerts at 80% and over, weekly summary Sunday 19:00. The server cannot read them.

### 2.12 Other screens
- **OnboardingFlow:155**: starting budget = budget total.
- **OnbBudgetStep**
  - "Gelirinin %X'i" (134-142).
  - Average spend of up to the last 3 months, rounded to 100 (147-156).
  - Preset options: the suggested amount and two lower multiples of 5,000 (159-165).
- **SettingsView**: transaction count (275); CSV export signed amounts — expense −, income and transfer + (295-324).
- **PaywallView (269-279)**: yearly price ÷ 12, and the yearly discount %. This belongs to StoreKit, not the finance server.
- **AppIntents:27**: Siri amount rounded to 2 decimals.

---

## 3. Mutation call sites by record type
Operation names are the planned ones from docs/decisions/server-calculations.md; "—" means no operation for it exists in that list yet.

**Transactions**
- **AddTransactionView**: 598 add → `addTransaction`; 602 delete (undo); 590 update → `updateTransaction`; 594 update (undo).
- **TransactionsView**
  - 281 delete → `deleteTransaction`; 283 restore → `restoreTransaction`;
  - 290/292 category change + undo → `updateTransaction`;
  - 300 add (duplicate), 301 delete (undo);
  - 306 `TxRecurring.set`.
- **TransactionDetailView**: 294/295 category + undo; 301/302 mark reviewed + undo; 309 delete; 312 restore; 286 `TxRecurring.set`.
- **TxComponents**: 176/179 `isRecurring` update + undo.
- **SplitView**: 313 split → `splitTransaction`; 319 delete parts + 320 update original (undo) → —.
- **PaymentView**: 311 `recordPayment` → `recordDebtPayment`; 326 delete (undo).
- **AssistantModel**: 389 add ×N; 394 delete ×N (undo); 365/372 `receiptMatched` update + undo.
- **Inside AppStore**: `recordPayment` calls add (375); `split` calls update (448) and add (453); every transaction op changes balances through 457-472.
- **Previews only**: PaidOffView:68, TransactionsView:423.

**Accounts**
- AddAccountView:119 → `addAccount`.
- AddAccountView:121 `accounts.removeAll` (undo add, a hard delete) → —.
- AddAccountView:548/552 (edit + undo) → `updateAccount`.
- AccountDetailView:366/372 (fix balance / update value + undo) → `adjustBalance`.
- AccountsView:134, DebtDetailView:316 (reconnect) → `updateAccount`.
- AssistantModel:805/810 (balance from statement + undo) → `adjustBalance`.
- AccountsShared:264/267, AccountDetailView:60, DebtDetailView:301 → `setAccountArchived`.
- OnboardingFlow:168 → `addAccount`; OnboardingFlow:170 `accounts.removeAll` → —.

**Budgets**
- PlanBudgetSection:381/386, 178/182 → `setBudget`.
- PlanBudgetSection:388 `budgets.removeAll` → `deleteBudget`.
- AssistantModel:498/503 → `setBudget`; AssistantModel:505 → `deleteBudget`.
- OnboardingFlow:179 → `createDefaultBudgets`.
- OnboardingFlow:196 (setBudget for each, the rescale) → —.

**Goals**
- NewGoalView:246 → `addGoal`; NewGoalView:250 `goals.removeAll` (undo) → —.
- AddMoneyView:124 → `addMoneyToGoal`; AddMoneyView:139-140 direct `saved`/`savedThisMonth` edit (undo) → —.
- No screen calls `updateGoal`. Preview only: GoalDoneView:62.

**Recurring payments**
- TxComponents:161 append (reached from AddTransactionView:591/599 and TxComponents:177).
- TxComponents:165 removeAll.
- TxComponents:180, AddTransactionView:595 and 603: whole list replaced to undo.
- No screen edits `nextDate`, `isPaused`, frequency or amount.

**Notifications**
- NotificationsView:36 (mark all read); NotificationsView:95 (mark one read).

**Profile**
- PlanDebtsSection:30 → `setDebtStrategy`.
- PlanDebtsSection:131, AssistantModel:468/472 (monthly debt budget) → `updateProfile`.
- AssistantModel:879 (`aiMessagesUsed`) → should be counted by the server.
- Navigation:38 (the eye button on HomeView:47 and AccountsView:40) and SettingsView:231 (`amountsHidden`) → `updateProfile`.
- FinanceSync:108 (`onboarded`) → `updateProfile`.
- AppStore:113 (`netWorthSnapshots`) → a server job.
- PaywallView:243, SettingsView:423 (`isPremium`, not synced).

**Screen-only state (never synced)**: `highlightedTransactionID` at AppStore:417, AddTransactionView:592, TransactionsView:291, AssistantModel:366, MainTabView:82.

**Sync plumbing (this is what the operations replace)**: FinanceSync:200 `apply`; FinanceSync:149 and RootView:164 `clearAll`; FinanceSync:267 `FinanceDiff.batches` (FinanceDiff whole file).

---

## 4. Display-only logic (class c; can stay on the phone)
- **Formatting**: `Fmt` (Formatting:70-159), `AppStore.money` (485-487), `Decimal.rounded`/`doubleValue` (Formatting:161-171).
- **Wire formats**: Models:335-386, APICoding:8-57, FinanceState:36-42.
- **Turkish suffixes**: TurkishSuffix and the 5 view copies listed in §0.1.
- **Amount input parsing and typing**: AmountParser, TxComponents:54-98, PlanSupport:32-50 and 246-250, AccountsShared:133-162, OnbBudgetStep:53-64.
- **Chart axes and ticks**: ChartAxis, ReportView:70-73 and 648-676, PlanDebtCharts:20-28, 84-91, 134-144, 218-236, AccountsShared:97-128, AssistantCardViews:735-740, HomeView:422-424.
- **Grouping and sorting**
  - AppStore `daySections` grouping (307-312).
  - NotificationsView:41-48, 83-89, 110-135.
  - DebtDetailView:334.
  - PlanBudgetSection:189-196.
  - PlanGoalsSection:20-25.
  - AccountsView:145-152.
  - TxComponents:245-255.
  - SearchView:323-329.
- **Signs and labels**: TransactionRow:24-28, 52-80; TxComponents:225-238; TransactionDetailView:140-157; Display:127-210 and 425-445; PlanSupport:8-29 and 179-195; AccountsShared:207-209; AssistantSupport:9-108.
- **Date input normalization**: AddTransactionView:527-541 and 732-739; PaymentView:303-307.
- **CSV export**: SettingsView:295-324 (could move to the server).

---

## 5. Coverage by shared test fixtures in spec/
Fixtures checked by iOS tests (run with `cd ios && swift test`; the tests only compile Shared/Model):

| Fixture | What it pins | Do the screens actually use this code? |
|---|---|---|
| format.json | `Fmt` money/number/percent/date formats, `dayHeader`, and `AppClock` today/startOfMonth/addMonths/daysBetween | Yes |
| debt-plan.json (6 cases, including the demo debts at 7,500/month for both strategies) | `DebtPlanner.simulate`: order, payoff months, months, debt-free month, total interest, first-month payments, feasibility. DebtPlanTests also checks `AppStore.debtPlanInputs` on demo data | Yes |
| budget-thresholds.json | `classify(spent:limit:isFixed:)`, `classify(progress:)`, and demo September spending per category | First two: yes, through `budgetStatuses`. `classify(progress:)`: no — the 4 inline copies are untested |
| due-badges.json | `DueRule` with 30- and 7-day windows, and demo due dates | No — every screen uses an inline copy |
| amount-parse.json | `AmountParser` (phone-only by design) | No |
| turkish-suffix.json | `TurkishSuffix` | No |
| chart-axis.json | `ChartAxis` | No |
| mock-data.json | Model JSON format and demo data (also read by the API tests in api/graph/finance_test.go) | Yes |

Other coverage:
- **spec/fixtures/snapshot.json** (owned by the API; its shape is checked in api/internal/chat/handler_test.go). It pins the expected chat snapshot for the demo data:
  - totals (net worth 23,397.70; month income/expense; budget 37,500 / 31,860.40 / 5,639.60; days left = 4);
  - `usedPercent` per budget; goal `progressPercent` and `monthlyNeeded` (3,844 / 1,333);
  - debt plan (9 months, 2027-06-26, interest 7,442.76);
  - upcoming and recurring payments, accounts, 30-day window, both weeks, top merchants.
  - No iOS test runs it: `FinanceSnapshotBuilder.differences(fromFixture:)` is DEBUG-only and the builder isn't in the test package.
- **Tested without a fixture**: the net-worth snapshot side effect (FinanceDiffTests:237-255, in the `AppStoreFinanceStateTests` suite).
- **spec/chat-scope.jsonl** is the API's evaluation set for the LLM; it doesn't cover the local AsstParser.

**No fixture covers these** (except where the demo snapshot pins the demo output, noted in brackets):
- account balance effects for add/update/delete/restore/split;
- `recordPayment` and debt-closed detection;
- `addMoney`, goal completion and `savedThisMonth`; `Goal.progress` and `monthlyNeeded` [demo snapshot only];
- `createDefaultBudgets` and the onboarding rescale; `setBudget`;
- card `minimumPayment` rule; account form rules (original balance, loan installments total, `acctNextDate`); investment value update and `monthChangePercent`;
- net worth, assets, liabilities, change this month, `history` and snapshots [totals in demo snapshot only];
- month income/expense/net, savings rate, change vs last month, days left [demo snapshot partly];
- budget totals, progress, `topBudgetAlert`;
- 30-day upcoming-payments filter [demo snapshot only];
- recurring monthly total (weekly ×4, yearly ÷12); recurring matching, auto-creation and next date;
- installment division and statement-month label; FX conversion; split validation;
- `cumulativeInterest` and `totalBalance` series used by the charts;
- debt budget stepper bounds; payment options and balance after payment;
- card usage, available limit, 80% warning; statement cut dates and installment schedule;
- report week/month/year series, top-4 + "Diğer" slices, top-3 merchants;
- snapshot windows and top-8 merchants [demo snapshot only];
- search/filter matching; the assistant's parser, account choice and reply numbers; AI quota;
- budget suggestion round-ups (250/500); widget summary; paid-off and goal-done counts.
