import Foundation

/// Finans görünümü ve işlemlerinin GraphQL belgeleri (api/graph/schema/finance_views.graphqls). Görünümün seçim kümesi tek
/// yerdedir: `financeView` sorgusu ve bütün işlem mutasyonları aynı kümeyi ister. Takma adlar (`reportWeek`, `txExtras`)
/// uygulama modelinin (`FinanceView`) anahtarlarıdır; spec/mock-view.json da bu belgenin yanıtıdır, küme değişirse
/// yeniden üretilir. Değişkenler JSON nesnesi olarak (`Data`) üretilir: tutar ondalık metin, tarih ISO 8601, kimlik UUID.
enum FinanceDocuments {
    /// İşlemin mutasyon belgesi ve değişkenleri. Yanıt her zaman `result` takma adıyla görünümdür.
    struct Request {
        let document: String
        /// JSON nesnesi.
        let variables: Data
    }

    static func mutation(_ operation: FinanceOperation) throws -> Request {
        var values = Variables()
        let signature: String
        let call: String
        switch operation {
        case .addTransaction(let form):
            try values.set("input", form)
            (signature, call) = ("$input: TransactionFormInput!", "addTransaction(input: $input)")
        case .addTransactions(let forms):
            try values.set("inputs", forms)
            (signature, call) = ("$inputs: [TransactionFormInput!]!", "addTransactions(inputs: $inputs)")
        case .updateTransaction(let form):
            try values.set("input", form)
            (signature, call) = ("$input: TransactionFormInput!", "updateTransaction(input: $input)")
        case .deleteTransaction(let id):
            values.set("id", id)
            (signature, call) = ("$id: ID!", "deleteTransaction(id: $id)")
        case .deleteTransactions(let ids):
            values.set("ids", ids)
            (signature, call) = ("$ids: [ID!]!", "deleteTransactions(ids: $ids)")
        case .restoreTransaction(let transaction):
            try values.set("transaction", transaction)
            (signature, call) = ("$transaction: TransactionInput!", "restoreTransaction(transaction: $transaction)")
        case let .splitTransaction(id, parts):
            values.set("id", id)
            try values.set("parts", parts)
            (signature, call) = ("$id: ID!, $parts: [SplitPartInput!]!", "splitTransaction(id: $id, parts: $parts)")
        case let .revertSplit(original, partIDs):
            try values.set("original", original)
            values.set("partIDs", partIDs)
            (signature, call) = ("$original: TransactionInput!, $partIDs: [ID!]!", "revertSplit(original: $original, partIDs: $partIDs)")
        case let .duplicateTransaction(id, newID):
            values.set("id", id)
            values.set("newID", newID)
            (signature, call) = ("$id: ID!, $newID: ID!", "duplicateTransaction(id: $id, newID: $newID)")
        case let .setTransactionCategory(id, category):
            values.set("id", id)
            values.raw["category"] = category.rawValue
            (signature, call) = ("$id: ID!, $category: CategoryKey!", "setTransactionCategory(id: $id, category: $category)")
        case .markTransactionReviewed(let id):
            values.set("id", id)
            (signature, call) = ("$id: ID!", "markTransactionReviewed(id: $id)")
        case let .setReceiptMatched(id, matched):
            values.set("id", id)
            values.raw["matched"] = matched
            (signature, call) = ("$id: ID!, $matched: Boolean!", "setReceiptMatched(id: $id, matched: $matched)")
        case let .setTransactionRecurring(id, isRecurring, recurringID):
            values.set("id", id)
            values.raw["isRecurring"] = isRecurring
            if let recurringID { values.set("recurringID", recurringID) }
            (signature, call) = ("$id: ID!, $isRecurring: Boolean!, $recurringID: ID",
                                 "setTransactionRecurring(id: $id, isRecurring: $isRecurring, recurringID: $recurringID)")
        case .addAccount(let form):
            try values.set("input", form)
            (signature, call) = ("$input: AccountFormInput!", "addAccount(input: $input)")
        case .updateAccount(let form):
            try values.set("input", form)
            (signature, call) = ("$input: AccountFormInput!", "updateAccount(input: $input)")
        case .restoreAccount(let account):
            try values.set("account", account)
            (signature, call) = ("$account: AccountInput!", "restoreAccount(account: $account)")
        case .deleteAccount(let id):
            values.set("id", id)
            (signature, call) = ("$id: ID!", "deleteAccount(id: $id)")
        case let .setAccountArchived(id, archived):
            values.set("id", id)
            values.raw["archived"] = archived
            (signature, call) = ("$id: ID!, $archived: Boolean!", "setAccountArchived(id: $id, archived: $archived)")
        case let .adjustBalance(id, balance):
            values.set("id", id)
            values.set("balance", balance)
            (signature, call) = ("$id: ID!, $balance: Decimal!", "adjustBalance(id: $id, balance: $balance)")
        case .reconnectAccount(let id):
            values.set("id", id)
            (signature, call) = ("$id: ID!", "reconnectAccount(id: $id)")
        case let .setBudget(category, limit):
            values.raw["category"] = category.rawValue
            values.set("limit", limit)
            (signature, call) = ("$category: CategoryKey!, $limit: Decimal!", "setBudget(category: $category, limit: $limit)")
        case .deleteBudget(let category):
            values.raw["category"] = category.rawValue
            (signature, call) = ("$category: CategoryKey!", "deleteBudget(category: $category)")
        case .createDefaultBudgets(let total):
            values.set("total", total)
            (signature, call) = ("$total: Decimal!", "createDefaultBudgets(total: $total)")
        case .rescaleBudgets(let total):
            values.set("total", total)
            (signature, call) = ("$total: Decimal!", "rescaleBudgets(total: $total)")
        case .addGoal(let form):
            try values.set("input", form)
            (signature, call) = ("$input: GoalFormInput!", "addGoal(input: $input)")
        case .deleteGoal(let id):
            values.set("id", id)
            (signature, call) = ("$id: ID!", "deleteGoal(id: $id)")
        case let .addMoneyToGoal(goalID, contributionID, amount):
            values.set("goalID", goalID)
            values.set("contributionID", contributionID)
            values.set("amount", amount)
            (signature, call) = ("$goalID: ID!, $contributionID: ID!, $amount: Decimal!",
                                 "addMoneyToGoal(goalID: $goalID, contributionID: $contributionID, amount: $amount)")
        case let .removeGoalContribution(goalID, contributionID):
            values.set("goalID", goalID)
            values.set("contributionID", contributionID)
            (signature, call) = ("$goalID: ID!, $contributionID: ID!",
                                 "removeGoalContribution(goalID: $goalID, contributionID: $contributionID)")
        case .recordDebtPayment(let form):
            try values.set("input", form)
            (signature, call) = ("$input: DebtPaymentInput!", "recordDebtPayment(input: $input)")
        case let .setDebtPlan(strategy, monthlyBudget):
            if let strategy { values.raw["strategy"] = strategy.rawValue }
            if let monthlyBudget { values.set("monthlyBudget", monthlyBudget) }
            (signature, call) = ("$strategy: PayoffStrategy, $monthlyBudget: Decimal",
                                 "setDebtStrategy(strategy: $strategy, monthlyBudget: $monthlyBudget)")
        case .deleteRecurring(let id):
            values.set("id", id)
            (signature, call) = ("$id: ID!", "deleteRecurring(id: $id)")
        case .restoreRecurring(let payment):
            try values.set("recurring", payment)
            (signature, call) = ("$recurring: RecurringPaymentInput!", "restoreRecurring(recurring: $recurring)")
        case .markNotificationRead(let id):
            values.set("id", id)
            (signature, call) = ("$id: ID!", "markNotificationRead(id: $id)")
        case .markAllNotificationsRead:
            (signature, call) = ("", "markAllNotificationsRead")
        case .updateProfile(let change):
            try values.set("input", change)
            (signature, call) = ("$input: ProfileUpdateInput!", "updateProfile(input: $input)")
        }
        let name = operation.name.prefix(1).uppercased() + operation.name.dropFirst()
        let header = signature.isEmpty ? "mutation \(name)" : "mutation \(name)(\(signature))"
        let document = header + " {\n  result: " + call + " { " + viewSelection + " }\n}\n\n" + viewFragments
        return Request(document: document, variables: try values.data())
    }

    /// Önizleme sorgusunun belgesi ve değişkenleri.
    static func preview(_ request: FinancePreviewRequest) throws -> Request {
        var values = Variables()
        let document: String
        switch request {
        case let .transaction(kind, amount, accountID, date, installments, currency):
            var input: [String: Any] = [
                "kind": kind.rawValue, "amount": WireFormat.decimalString(amount), "date": WireFormat.dateString(date),
                "installments": installments, "currency": currency,
            ]
            if let accountID { input["accountID"] = accountID.uuidString }
            values.raw["input"] = input
            document = transactionPreviewQuery
        case let .payment(debtID, amount, fromAccountID):
            values.set("debtID", debtID)
            values.set("amount", amount)
            if let fromAccountID { values.set("fromAccountID", fromAccountID) }
            document = paymentPreviewQuery
        case let .goal(target, deadline):
            values.set("target", target)
            if let deadline { values.raw["deadline"] = WireFormat.dateString(deadline) }
            document = goalPreviewQuery
        case .transactionTotals(let ids):
            values.set("ids", ids)
            document = transactionTotalsQuery
        }
        return Request(document: document, variables: try values.data())
    }

    /// Borç planı simülasyonunun belgesi ve değişkenleri.
    static func debtPlan(_ request: DebtPlanRequest) throws -> Request {
        var values = Variables()
        if let strategy = request.strategy { values.raw["strategy"] = strategy.rawValue }
        if let budget = request.monthlyBudget { values.set("monthlyBudget", budget) }
        if let extra = request.extraMonthly { values.set("extraMonthly", extra) }
        return Request(document: debtPlanQuery, variables: try values.data())
    }

    /// Değişken nesnesi: tutar ondalık metin, kimlik büyük harf UUID, modeller Codable biçimiyle.
    private struct Variables {
        var raw: [String: Any] = [:]

        mutating func set(_ key: String, _ id: UUID) { raw[key] = id.uuidString }
        mutating func set(_ key: String, _ ids: [UUID]) { raw[key] = ids.map(\.uuidString) }
        mutating func set(_ key: String, _ value: Decimal) { raw[key] = WireFormat.decimalString(value) }

        mutating func set(_ key: String, _ value: some Encodable) throws {
            raw[key] = try JSONSerialization.jsonObject(with: JSONEncoder().encode(value), options: [.fragmentsAllowed])
        }

        func data() throws -> Data {
            try JSONSerialization.data(withJSONObject: raw, options: [.sortedKeys])
        }
    }

    // MARK: - Belgeler

    /// Görünümün seçim kümesi.
    static let viewFragments = """
    fragment View on FinanceView {
      today currentMonth daysLeftInMonth timeZone serverTime
      marketRules { interestBasis weekStart amountUnit }
      profile {
        userName onboarded debtStrategy debtMonthlyBudget aiMessagesUsed amountsHidden
        netWorthSnapshots { month value }
        notifyPayments paymentReminderDays notifyBudget notifyWeekly timeZone baseCurrency
      }
      accounts {
        id name institution lastFour kind balance currency note monthChangePercent connectionBroken isManual isArchived
        cardLimit statementDay monthlyInterestPercent annualInterestPercent minimumPayment minimumPaymentPercent nextPaymentAmount
        nextPaymentDate originalBalance installmentsPaid installmentsTotal
      }
      transactions {
        id title amount kind category accountID toAccountID date note source isRecurring installmentCurrent
        installmentTotal needsReview receiptMatched currency approxTRY
      }
      txExtras: transactions { id installmentTotalAmount }
      budgets { id category limit isFixed }
      goals { id name symbol target saved deadline savedThisMonth completedAt accountID }
      recurring { id title amount category accountID frequency nextDate isSubscription isIncome isPaused }
      notifications { id title body date kind isRead tone link }
      dashboard {
        netWorth { value assets liabilities changeThisMonth }
        month { ...Month }
        budget { ...Budget }
        upcomingPayments { accountID title institution kind amount date daysLeft isSoon }
        todayTransactionIDs todayTotal unreadNotificationCount
      }
      history { ...Month }
      spending { category amount previousAmount change share }
      goalsOverview {
        items {
          goalID progress progressPercent remaining savedThisMonth isCompleted monthsLeft monthlyNeeded deadlinePassed
        }
        totalSaved savedThisMonth activeCount completedCount nextGoalID canAddGoal
      }
      debts {
        items {
          accountID isClosed owed paidRatio cardUtilization cardAvailable monthlyInterest installmentsLeft
          dueDaysLeft dueTone plannedThisMonth payoffMonth payoffDate order
          nextInstallments { number date amount daysLeft }
          statement { cutDate isCut amount }
          lastPaymentAmount closedAmount
        }
        liabilitiesTotal originalTotal paidRatio minimumTotal budgetMin budgetMax budgetStep closedCount planLocked
        plan { ...Plan }
        avalanche { ...Plan }
        snowball { ...Plan }
        interestDifference quickWinAccountID
      }
      accountStats { accountID monthIn monthOut monthStartValue monthChange dueDaysLeft dueTone assetShare }
      accountGroups { kind kinds accountIDs total isLiability }
      recurringOverview {
        monthlyTotal incomeSharePercent activeCount paidTotal
        items {
          recurringID state paidTransactionID daysLeft dueTone
          priceChange { previousAmount newAmount difference yearlyDifference }
        }
      }
      reportWeek: report(period: week) { ...Report }
      reportMonth: report(period: month) { ...Report }
      reportYear: report(period: year) { ...Report }
      dayTotals { day total count }
      budgetStart { averageExpense averageMonths suggestedTotal presets }
    }

    fragment Month on MonthSummary { month income expense net savingsRate expenseChange netWorth }

    fragment Line on BudgetLine {
      budgetID category limit spent remaining progress usedPercent state isFixed suggestedLimit
    }

    fragment Budget on BudgetOverview {
      month lines { ...Line } limitTotal spentTotal remaining progress state daysLeft
      topAlert { over { ...Line } warning { ...Line } }
      suggestion { category months average limit suggestedLimit }
    }

    fragment Plan on DebtPlan {
      strategy monthlyBudget months debtFreeDate totalInterest isFeasible order
      payoffs { accountID month date }
      firstMonthPayments { accountID amount }
      cumulativeInterest totalBalance
    }

    fragment Report on Report {
      from to income expense net savingsRate
      bars { key income expense isCurrent }
      categories { category amount share }
      categoryTotal
      series { id points { x key value } }
      xMax
      merchants { title category count total latestTransactionID }
    }
    """

    /// Görünümün seçimi: `View` parçası ve profilin ülke ve dil alanları. Ülke ve dil parçanın dışında seçilir; parça
    /// örnek verinin dışa aktarımıyla (api/internal/calc/demoexport) birebir aynı kalır.
    static let viewSelection = "...View profile { country locale }"

    static let financeViewQuery = "query FinanceView {\n  financeView { " + viewSelection + " }\n}\n\n" + viewFragments

    static let debtPlanQuery = """
    query DebtPlan($strategy: PayoffStrategy, $monthlyBudget: Decimal, $extraMonthly: Decimal) {
      debtPlan(strategy: $strategy, monthlyBudget: $monthlyBudget, extraMonthly: $extraMonthly) { ...Plan }
    }

    fragment Plan on DebtPlan {
      strategy monthlyBudget months debtFreeDate totalInterest isFeasible order
      payoffs { accountID month date }
      firstMonthPayments { accountID amount }
      cumulativeInterest totalBalance
    }
    """

    static let transactionPreviewQuery = """
    query TransactionPreview($input: TransactionPreviewInput!) {
      transactionPreview(input: $input) { installments installmentAmount approxTRY fxRate statementMonth }
    }
    """

    static let paymentPreviewQuery = """
    query PaymentPreview($debtID: ID!, $amount: Decimal!, $fromAccountID: ID) {
      paymentPreview(debtID: $debtID, amount: $amount, fromAccountID: $fromAccountID) {
        debtRemaining closesDebt sourceRemaining insufficientFunds
      }
    }
    """

    static let goalPreviewQuery = """
    query GoalPreview($target: Decimal!, $deadline: Time) {
      goalPreview(target: $target, deadline: $deadline) { months monthlyNeeded }
    }
    """

    static let transactionTotalsQuery = """
    query TransactionTotals($ids: [ID!]!) {
      financeView { transactionTotals(ids: $ids) { count total income expense days { day total count } } }
    }
    """

    static let deleteMyAccountMutation = "mutation DeleteMyAccount { deleteMyAccount }"
}
