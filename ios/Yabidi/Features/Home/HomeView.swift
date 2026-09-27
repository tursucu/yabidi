import SwiftUI

/// `YbHome`: Özet sekmesinin kökü — net değer, en önemli tek uyarı, bu ay, bütçe,
/// yaklaşan ödemeler, bugünün hareketleri ve asistan içgörüsü.
struct HomeView: View {
    @Environment(AppStore.self) private var store
    @Environment(Router.self) private var router
    /// Gerçek veride görünümü yenilemek için (önizlemelerde yok).
    @Environment(FinanceSync.self) private var financeSync: FinanceSync?
    @State private var isSyncing = false
    @State private var visibilityToggles = 0

    var body: some View {
        YBPage {
            if store.activeAccounts.isEmpty && store.transactions.isEmpty {
                emptyState
            } else {
                netWorthCard
                alertCard
                monthCard
                budgetCard
                upcomingSection
                todaySection
                // Karşılaştıracak geçen ay verisi yoksa (yeni kullanıcı) içgörü gösterilmez.
                if let market = store.categorySpend(.market), market.previousAmount > 0, market.amount > 0 {
                    insightCard(market)
                }
            }
        }
        .refreshable { await sync() }
        .navigationTitle(.homeNavTitle)
        .navigationBarTitleDisplayMode(.large)
        .navigationSubtitle(subtitle)
        .toolbar { toolbarContent }
        .sensoryFeedback(.selection, trigger: visibilityToggles)
    }

    // MARK: - Gezinme çubuğu

    /// "26 Eyl, Cumartesi" ("Saturday, Sep 26"); aşağı çekince "Eşitleniyor…".
    private var subtitle: Text {
        if isSyncing { return Text(.homeNavSubtitleSyncing) }
        return Text(verbatim: Fmt.dayMonthWeekday(AppClock.today))
    }

    @ToolbarContentBuilder
    private var toolbarContent: some ToolbarContent {
        ToolbarItemGroup(placement: .topBarTrailing) {
            YBHideAmountsButton { visibilityToggles += 1 }

            NavigationLink(value: Route.notifications) {
                Image(systemName: "bell")
                    .overlay(alignment: .topTrailing) {
                        if store.unreadNotificationCount > 0 {
                            Circle()
                                .fill(Color.ybPrimary)
                                .frame(width: 8, height: 8)
                                .offset(x: 3, y: -1)
                        }
                    }
            }
            .accessibilityLabel(notificationsLabel)

            NavigationLink(value: Route.settings) {
                Image(systemName: "person")
            }
            .accessibilityLabel(.homeToolbarProfileA11y)
        }

        ToolbarSpacer(.fixed, placement: .topBarTrailing)

        ToolbarItem(placement: .topBarTrailing) {
            YBToolbarAddButton(.homeToolbarAddTransactionA11y) { router.present(.addTransaction()) }
        }
    }

    private var notificationsLabel: Text {
        let unread = store.unreadNotificationCount
        return unread > 0 ? Text(.homeToolbarNotificationsUnreadA11y(unreadCount: unread)) : Text(.notificationsTitle)
    }

    /// Aşağı çekme: görünüm sunucudan yenilenir (örnek veride kısa bir bekleme).
    private func sync() async {
        isSyncing = true
        if let financeSync {
            await financeSync.refresh()
        } else {
            try? await Task.sleep(for: .seconds(1))
        }
        isSyncing = false
    }

    // MARK: - Net değer

    private var netWorthCard: some View {
        let change = store.netWorthChangeThisMonth
        return Button {
            router.tab = .accounts
        } label: {
            VStack(alignment: .leading, spacing: 10) {
                HStack {
                    Text(.homeNetWorthTitle)
                        .font(.subheadline)
                        .foregroundStyle(.ybTextSecondary)
                    Spacer(minLength: YBSpace.s3)
                    YBChevron()
                }
                VStack(alignment: .leading, spacing: 0) {
                    YBAmount(value: store.netWorth, style: .large)
                    HStack(spacing: YBSpace.s1) {
                        Image(systemName: change < 0 ? "arrow.down.right" : "arrow.up.right")
                            .font(.system(size: 10, weight: .bold))
                            .accessibilityHidden(true)
                        Text(.homeNetWorthChangeThisMonth(change: store.money(change, sign: .always)))
                    }
                    .font(.footnote)
                    // Negatif değişim kırmızı gösterilmez.
                    .foregroundStyle(change < 0 ? Color.ybTextSecondary : Color.ybPositive)
                }
                HStack(alignment: .top, spacing: YBSpace.s3) {
                    KVItem(label: .homeNetWorthAssets, value: store.money(store.assetsTotal))
                    KVItem(label: .homeNetWorthDebts, value: store.money(store.liabilitiesTotal))
                }
            }
            .padding(YBSpace.s5)
            .frame(maxWidth: .infinity, alignment: .leading)
            .contentShape(Rectangle())
        }
        .buttonStyle(.ybPressable(radius: YBRadius.xl))
        .ybCard(large: true, padding: 0)
        .accessibilityHint(.homeNetWorthHint)
    }

    // MARK: - En önemli tek uyarı

    @ViewBuilder
    private var alertCard: some View {
        let alert = store.topBudgetAlert
        if let over = alert.over {
            alertButton(symbol: "exclamationmark.circle.fill", fg: .ybNegative, bg: .ybNegativeSoft,
                        title: Text(.homeAlertOverBudgetTitle(categoryName: over.category.title)),
                        subtitle: overSubtitle(over, alsoWarning: alert.warning))
        } else if let warning = alert.warning {
            let pct = Int((warning.progress * 100).rounded())
            let percent = Fmt.percent(Double(pct))
            // Türkçede yüzde iyelik ekiyle gelir: "Yeme-içme bütçesinin %82’si doldu".
            let percentUsed = L10n.isTurkish ? percent + TurkishSuffix.apostrophe + HomeSuffix.percentPossessive(pct) : percent
            alertButton(symbol: "exclamationmark.triangle.fill", fg: .ybWarning, bg: .ybWarningSoft,
                        title: Text(.homeAlertNearLimitTitle(percentUsed: percentUsed, categoryName: warning.category.title)),
                        subtitle: Text(.homeAlertNearLimitSubtitle(spentOfLimit: fraction(warning.spent, warning.limit),
                                                                   remaining: store.money(warning.remaining, decimals: false))))
        }
    }

    /// "1.720 / 1.500 ₺ · Yeme-içme de %82’de" ("$1,720 / $1,500 · Food & dining is also at 82%")
    private func overSubtitle(_ over: BudgetStatus, alsoWarning warning: BudgetStatus?) -> Text {
        let base = fraction(over.spent, over.limit)
        guard let warning else { return Text(verbatim: base) }
        let name = warning.category.title
        let pct = Int((warning.progress * 100).rounded())
        let percent = Fmt.percent(Double(pct))
        // Türkçede ada "de/da", yüzdeye bulunma eki gelir.
        let otherCategory = L10n.isTurkish ? name + " " + HomeSuffix.conjunction(after: name) : name
        let percentUsed = L10n.isTurkish ? percent + TurkishSuffix.apostrophe + HomeSuffix.percentLocative(pct) : percent
        return Text(.homeAlertOverBudgetSubtitleWithWarning(spentOfLimit: base, otherCategoryName: otherCategory,
                                                            percentUsed: percentUsed))
    }

    private func alertButton(symbol: String, fg: Color, bg: Color, title: Text, subtitle: Text) -> some View {
        Button {
            router.openPlans(.budget)
        } label: {
            HStack(spacing: YBSpace.s3) {
                InsightIcon(systemImage: symbol, fg: fg, bg: bg)
                VStack(alignment: .leading, spacing: 2) {
                    title
                        .font(.headline)
                        .foregroundStyle(.ybText)
                    subtitle
                        .font(.footnote)
                        .foregroundStyle(.ybTextSecondary)
                }
                .frame(maxWidth: .infinity, alignment: .leading)
                YBChevron()
            }
            .padding(.horizontal, YBSpace.s4)
            .padding(.vertical, YBSpace.s3)
            .contentShape(Rectangle())
        }
        .buttonStyle(.ybPressable(radius: YBRadius.lg))
        .ybCard(padding: 0)
        .accessibilityHint(.homeHintOpensBudget)
    }

    // MARK: - Bu ay

    private var monthCard: some View {
        let income = store.monthIncome
        let expense = store.monthExpense
        let top = max(income, expense)
        return NavigationLink(value: Route.report) {
            VStack(alignment: .leading, spacing: YBSpace.s3) {
                HStack(alignment: .firstTextBaseline) {
                    Text(verbatim: Fmt.monthName(store.currentMonth))
                        .font(.ybTitle3)
                        .foregroundStyle(.ybText)
                    Spacer(minLength: YBSpace.s3)
                    YBAmount(value: store.monthNet, sign: .always, colorPositive: true)
                }
                let labelWidth = BarRow.labelWidth(for: [String(localized: .commonIncome), String(localized: .commonExpense)])
                VStack(spacing: YBSpace.s2) {
                    BarRow(label: .commonIncome, fraction: ratio(income, of: top),
                           value: store.money(income, decimals: false), isIncome: true, labelWidth: labelWidth)
                    BarRow(label: .commonExpense, fraction: ratio(expense, of: top),
                           value: store.money(expense, decimals: false), labelWidth: labelWidth)
                }
                expenseChangeText
                    .font(.footnote)
                    .foregroundStyle(.ybTextSecondary)
            }
            .padding(YBSpace.s4)
            .frame(maxWidth: .infinity, alignment: .leading)
            .contentShape(Rectangle())
        }
        .buttonStyle(.ybPressable(radius: YBRadius.lg))
        .ybCard(padding: 0)
        .accessibilityHint(.homeMonthHint)
    }

    /// "Gider geçen aya göre %6,8 az."
    private var expenseChangeText: Text {
        let change = store.expenseChangeVsLastMonth
        let pct = Fmt.percent(abs(change) * 100, fraction: 1)
        if abs(change) < 0.0005 { return Text(.homeMonthExpenseSame) }
        return change < 0 ? Text(.homeMonthExpenseDown(percentChange: pct)) : Text(.homeMonthExpenseUp(percentChange: pct))
    }

    // MARK: - Bütçe

    private var budgetCard: some View {
        let progress = store.budgetProgress
        let state = store.budgetState
        return Button {
            router.openPlans(.budget)
        } label: {
            HStack(spacing: YBSpace.s4) {
                YBRing(value: progress, state: state)
                VStack(alignment: .leading, spacing: 2) {
                    Text(.homeBudgetTitle(monthName: Fmt.monthName(store.currentMonth)))
                        .font(.headline)
                        .foregroundStyle(.ybText)
                    Text(verbatim: fraction(store.budgetSpentTotal, store.budgetLimitTotal))
                        .ybAmountSmall()
                        .foregroundStyle(.ybText)
                    budgetFootnote(state: state)
                }
                .frame(maxWidth: .infinity, alignment: .leading)
                YBChevron()
            }
            .padding(YBSpace.s4)
            .contentShape(Rectangle())
        }
        .buttonStyle(.ybPressable(radius: YBRadius.lg))
        .ybCard(padding: 0)
        .accessibilityHint(.homeHintOpensBudget)
    }

    /// "Kalan 5.639,60 ₺ · 4 gün" (uyarıda `warning`, aşımda `negative`).
    private func budgetFootnote(state: BudgetState) -> some View {
        let remaining = store.budgetRemaining
        let days = store.daysLeftInMonth
        let symbol: String? = switch state {
        case .over: "exclamationmark.circle.fill"
        case .warning: "exclamationmark.triangle.fill"
        default: nil
        }
        let color: Color = switch state {
        case .over: .ybNegative
        case .warning: .ybWarning
        default: .ybTextSecondary
        }
        let text = remaining < 0
            ? Text(.homeBudgetOverFootnote(overAmount: store.money(-remaining), daysLeft: days))
            : Text(.homeBudgetRemainingFootnote(remaining: store.money(remaining), daysLeft: days))
        return YBStatusLine(symbol: symbol, text: text, color: color, symbolWeight: .semibold, alignment: .center)
    }

    // MARK: - Yaklaşan

    @ViewBuilder
    private var upcomingSection: some View {
        let payments = store.upcomingPayments
        if !payments.isEmpty {
            YBSectionHeader(title: .homeUpcomingHeader, actionTitle: .homeUpcomingSeeAll) {
                router.openPlans(.debts)
            }
            YBList {
                ForEach(payments) { payment in
                    NavigationLink(value: Route.debtDetail(payment.accountID)) {
                        YBRow(title: payment.title) {
                            DateTile(date: payment.date, tone: payment.isSoon ? .warning : .normal, compact: true)
                        } subtitle: {
                            upcomingSubtitle(payment)
                        } trailing: {
                            YBAmount(value: payment.amount, currency: store.currency(ofAccount: payment.accountID))
                        }
                    }
                    .buttonStyle(.ybRow)
                }
            }
        }
    }

    /// Borç planındaki kart ödemesi "Planda · 16 gün", diğerleri "Akbank · 5 gün". Plan Premium kapısındaysa (ücretsiz
    /// plan, birden çok borç) kart da kurumuyla yazılır.
    private func upcomingSubtitle(_ payment: UpcomingPayment) -> Text {
        let inPlan = payment.kind == .creditCard && !store.isDebtPlanLocked
        let days = payment.daysLeft
        switch (inPlan, days) {
        case (true, 0): return Text(.homeUpcomingInPlanToday)
        case (true, 1): return Text(.homeUpcomingInPlanTomorrow)
        case (true, _): return Text(.homeUpcomingInPlanDays(daysLeft: days))
        case (false, 0): return Text(.homeUpcomingInstitutionToday(institution: payment.institution))
        case (false, 1): return Text(.homeUpcomingInstitutionTomorrow(institution: payment.institution))
        case (false, _): return Text(.homeUpcomingInstitutionDays(institution: payment.institution, daysLeft: days))
        }
    }

    // MARK: - Bugün

    @ViewBuilder
    private var todaySection: some View {
        let items = store.todaysTransactions
        let total = store.todayTotal
        YBSectionHeader(title: .commonToday, trailing: items.isEmpty ? nil : store.money(total))
        YBList {
            if items.isEmpty {
                Text(.homeTodayEmpty)
                    .font(.subheadline)
                    .foregroundStyle(.ybTextSecondary)
                    .frame(maxWidth: .infinity, minHeight: 52, alignment: .leading)
                    .padding(.horizontal, YBSpace.s4)
            } else {
                ForEach(items) { transaction in
                    NavigationLink(value: Route.transactionDetail(transaction.id)) {
                        YBTransactionRow(transaction: transaction)
                    }
                    .buttonStyle(.ybRow)
                }
            }
        }
    }

    // MARK: - Asistan içgörüsü

    private func insightCard(_ market: CategorySpend) -> some View {
        let current = market.amount
        let change = market.change ?? 0
        return Button {
            router.tab = .assistant
        } label: {
            VStack(alignment: .leading, spacing: YBSpace.s3) {
                HStack {
                    InsightIcon(systemImage: "sparkles")
                    Spacer(minLength: YBSpace.s3)
                    YBBadge(text: .homeInsightBadge, tone: .ai)
                }
                insightTitle(change: change)
                    .font(.headline)
                    .foregroundStyle(.ybText)
                insightBody(current: current, change: change)
                    .font(.callout)
                    .foregroundStyle(.ybText)
                    .fixedSize(horizontal: false, vertical: true)
                Text(.homeAskAssistant)
                    .font(.subheadline.weight(.semibold))
                    .foregroundStyle(.ybPrimary)
            }
            .padding(YBSpace.s4)
            .frame(maxWidth: .infinity, alignment: .leading)
            .contentShape(Rectangle())
        }
        .buttonStyle(.ybPressable(radius: YBRadius.lg))
        .ybCard(padding: 0)
    }

    private func insightTitle(change: Double) -> Text {
        if change < -0.005 { return Text(.homeInsightGroceriesDownTitle) }
        if change > 0.005 { return Text(.homeInsightGroceriesUpTitle) }
        return Text(.homeInsightGroceriesSameTitle)
    }

    /// "Eylül’de markete 4.210 ₺ harcadın, Ağustos’tan %12 az." ("You spent $412 on groceries in September, 12% less
    /// than in August.")
    private func insightBody(current: Decimal, change: Double) -> Text {
        let month = Fmt.monthName(store.currentMonth)
        let previous = Fmt.monthName(AppClock.addMonths(-1, to: store.currentMonth))
        // Türkçede ay adları ekle gelir: "Eylül’de", "Ağustos’tan".
        let inMonth = L10n.isTurkish ? month + TurkishSuffix.apostrophe + HomeSuffix.locative(month) : month
        let fromMonth = L10n.isTurkish ? previous + TurkishSuffix.apostrophe + HomeSuffix.ablative(previous) : previous
        let amount = store.money(current, decimals: false)
        let pct = Fmt.percent(abs(change) * 100)
        if change < -0.005 {
            return Text(.homeInsightGroceriesDownBody(amount: amount, monthName: inMonth, percentChange: pct,
                                                      previousMonthName: fromMonth))
        }
        if change > 0.005 {
            return Text(.homeInsightGroceriesUpBody(amount: amount, monthName: inMonth, percentChange: pct,
                                                    previousMonthName: fromMonth))
        }
        return Text(.homeInsightGroceriesSameBody(amount: amount, monthName: inMonth, previousMonthName: previous))
    }

    // MARK: - Boş durum

    private var emptyState: some View {
        VStack(spacing: YBSpace.s2) {
            // Hesap yokken ekstre hareketleri bağlanacak hesap bulamaz: belgeden hesap açılmadıkça yalnızca "Hesap ekle".
            YBEmptyState(systemImage: "chart.pie",
                         title: String(localized: .homeEmptyTitle),
                         message: Capabilities.accountsFromDocuments
                            ? String(localized: .homeEmptyMessageWithDocuments)
                            : String(localized: .homeEmptyMessage),
                         actionTitle: String(localized: .homeEmptyAddAccount)) {
                router.open(.addAccount, in: .accounts)
            }
            if Capabilities.accountsFromDocuments {
                Button(.homeEmptyUploadStatement) { router.requestAttachment(.file) }
                    .buttonStyle(.yb(.secondary))
                    .padding(.bottom, YBSpace.s6)
            }
        }
        .ybCard(large: true, padding: 0)
    }

    // MARK: - Yardımcılar

    /// "1.720 / 1.500 ₺" (Türkçe simgeyi bir kez yazar), "$1,720 / $1,500" (gizli modda "••••").
    private func fraction(_ spent: Decimal, _ limit: Decimal) -> String {
        if store.amountsHidden { return Fmt.hidden }
        let first = L10n.isTurkish ? Fmt.number(spent, fraction: 0) : Fmt.money(spent, decimals: false)
        return first + " / " + Fmt.money(limit, decimals: false)
    }

    private func ratio(_ value: Decimal, of total: Decimal) -> Double {
        total > 0 ? (value / total).doubleValue : 0
    }
}

/// Türkçe ek seçimi (büyük ünlü uyumu, ünsüz benzeşmesi): "Eylül’de", "Ağustos’tan", "Yeme-içme de", "%82’de".
enum HomeSuffix {
    private static func isBackVowel(_ word: String) -> Bool {
        for character in word.lowercased(with: Fmt.locale).reversed() {
            if "aıou".contains(character) { return true }
            if "eiöü".contains(character) { return false }
        }
        return false
    }

    private static func endsHard(_ word: String) -> Bool {
        guard let last = word.lowercased(with: Fmt.locale).last else { return false }
        return "çfhkpsşt".contains(last)
    }

    /// Bulunma eki: Eylül’de, Mayıs’ta.
    static func locative(_ word: String) -> String {
        (endsHard(word) ? "t" : "d") + (isBackVowel(word) ? "a" : "e")
    }

    /// Ayrılma eki: Ağustos’tan, Ekim’den.
    static func ablative(_ word: String) -> String { locative(word) + "n" }

    /// "de/da" bağlacı: "Yeme-içme de", "Ulaşım da".
    static func conjunction(after word: String) -> String { isBackVowel(word) ? "da" : "de" }

    /// Yüzdenin okunuşuna göre bulunma eki: %82’de, %85’te, %90’da, %100’de.
    static func percentLocative(_ value: Int) -> String {
        // Birler: bir, iki, üç, dört, beş, altı, yedi, sekiz, dokuz — onlar: on, yirmi, otuz, kırk, elli, altmış, yetmiş, seksen, doksan
        spokenSuffix(value,
                     ones: ["", "de", "de", "te", "te", "te", "da", "de", "de", "da"],
                     tens: ["", "da", "de", "da", "ta", "de", "ta", "te", "de", "da"],
                     zero: "da", hundred: "de")
    }

    /// Yüzdenin okunuşuna göre iyelik eki: %82’si, %85’i, %90’ı, %100’ü.
    static func percentPossessive(_ value: Int) -> String {
        spokenSuffix(value,
                     ones: ["", "i", "si", "ü", "ü", "i", "sı", "si", "i", "u"],
                     tens: ["", "u", "si", "u", "ı", "si", "ı", "i", "i", "ı"],
                     zero: "ı", hundred: "ü")
    }

    /// Sayının son okunan kelimesine göre ek seçer (yüz ve üstü için yalnızca tam yüzler).
    private static func spokenSuffix(_ value: Int, ones: [String], tens: [String], zero: String, hundred: String) -> String {
        let n = abs(value)
        if n == 0 { return zero }
        if n % 10 != 0 { return ones[n % 10] }
        if n % 100 != 0 { return tens[(n / 10) % 10] }
        return hundred
    }
}

#Preview {
    NavigationStack { HomeView() }
        .environment(AppStore(mode: .demo))
        .environment(Router())
}
