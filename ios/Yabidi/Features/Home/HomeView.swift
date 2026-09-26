import SwiftUI

/// `YbHome`: Özet sekmesinin kökü — net değer, en önemli tek uyarı, bu ay, bütçe,
/// yaklaşan ödemeler, bugünün hareketleri ve asistan içgörüsü.
struct HomeView: View {
    @Environment(AppStore.self) private var store
    @Environment(Router.self) private var router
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
                insightCard
            }
        }
        .refreshable { await sync() }
        .navigationTitle("Özet")
        .navigationBarTitleDisplayMode(.large)
        .navigationSubtitle(subtitle)
        .toolbar { toolbarContent }
        .sensoryFeedback(.selection, trigger: visibilityToggles)
    }

    // MARK: - Gezinme çubuğu

    /// "26 Eyl, Cumartesi"; aşağı çekince "Eşitleniyor…".
    private var subtitle: Text {
        if isSyncing { return Text("Eşitleniyor…") }
        return Text(verbatim: Fmt.dayMonth(AppClock.today) + ", " + Fmt.weekday(AppClock.today))
    }

    @ToolbarContentBuilder
    private var toolbarContent: some ToolbarContent {
        ToolbarItemGroup(placement: .topBarTrailing) {
            Button {
                store.amountsHidden.toggle()
                visibilityToggles += 1
            } label: {
                Image(systemName: store.amountsHidden ? "eye" : "eye.slash")
            }
            .accessibilityLabel(store.amountsHidden ? Text("Tutarları göster") : Text("Tutarları gizle"))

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
            .accessibilityLabel("Profil ve ayarlar")
        }

        ToolbarSpacer(.fixed, placement: .topBarTrailing)

        ToolbarItem(placement: .topBarTrailing) {
            Button {
                router.present(.addTransaction())
            } label: {
                Image(systemName: "plus")
            }
            .buttonStyle(.glassProminent)
            .tint(.ybPrimary)
            .accessibilityLabel("Hareket ekle")
        }
    }

    private var notificationsLabel: Text {
        let unread = store.unreadNotificationCount
        return unread > 0 ? Text("Bildirimler, \(unread) yeni") : Text("Bildirimler")
    }

    /// Aşağı çekme: hesapları eşitler (mock, 1 sn).
    private func sync() async {
        isSyncing = true
        try? await Task.sleep(for: .seconds(1))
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
                    Text("Net değer")
                        .font(.subheadline)
                        .foregroundStyle(.ybTextSecondary)
                    Spacer(minLength: YBSpace.s3)
                    HomeChevron()
                }
                VStack(alignment: .leading, spacing: 0) {
                    AmountText(value: store.netWorth, style: .large)
                    HStack(spacing: YBSpace.s1) {
                        Image(systemName: change < 0 ? "arrow.down.right" : "arrow.up.right")
                            .font(.system(size: 10, weight: .bold))
                            .accessibilityHidden(true)
                        Text("\(store.money(change, sign: .always)) bu ay")
                    }
                    .font(.footnote)
                    // Negatif değişim kırmızı gösterilmez.
                    .foregroundStyle(change < 0 ? Color.ybTextSecondary : Color.ybPositive)
                }
                HStack(alignment: .top, spacing: YBSpace.s3) {
                    KVItem(label: "Varlıklar", value: store.money(store.assetsTotal))
                    KVItem(label: "Borçlar", value: store.money(store.liabilitiesTotal))
                }
            }
            .padding(YBSpace.s5)
            .frame(maxWidth: .infinity, alignment: .leading)
            .contentShape(Rectangle())
        }
        .buttonStyle(.ybPressable(radius: YBRadius.xl))
        .ybCard(large: true, padding: 0)
        .accessibilityHint("Hesapları açar")
    }

    // MARK: - En önemli tek uyarı

    @ViewBuilder
    private var alertCard: some View {
        let alert = store.topBudgetAlert
        if let over = alert.over {
            alertButton(symbol: "exclamationmark.circle.fill", fg: .ybNegative, bg: .ybNegativeSoft,
                        title: Text("\(over.category.title) bütçesi aşıldı"),
                        subtitle: overSubtitle(over, alsoWarning: alert.warning))
        } else if let warning = alert.warning {
            let pct = Int((warning.progress * 100).rounded())
            alertButton(symbol: "exclamationmark.triangle.fill", fg: .ybWarning, bg: .ybWarningSoft,
                        title: Text("\(warning.category.title) bütçesinin \(Fmt.percent(Double(pct)))’\(HomeSuffix.percentPossessive(pct)) doldu"),
                        subtitle: Text("\(fraction(warning.spent, warning.limit)) · \(store.money(warning.remaining, decimals: false)) kaldı"))
        }
    }

    /// "1.720 / 1.500 ₺ · Yeme-içme de %82’de"
    private func overSubtitle(_ over: BudgetStatus, alsoWarning warning: BudgetStatus?) -> Text {
        let base = fraction(over.spent, over.limit)
        guard let warning else { return Text(verbatim: base) }
        let name = warning.category.title
        let pct = Int((warning.progress * 100).rounded())
        return Text("\(base) · \(name) \(HomeSuffix.conjunction(after: name)) \(Fmt.percent(Double(pct)))’\(HomeSuffix.percentLocative(pct))")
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
                HomeChevron()
            }
            .padding(.horizontal, YBSpace.s4)
            .padding(.vertical, YBSpace.s3)
            .contentShape(Rectangle())
        }
        .buttonStyle(.ybPressable(radius: YBRadius.lg))
        .ybCard(padding: 0)
        .accessibilityHint("Bütçeyi açar")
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
                    AmountText(value: store.monthNet, sign: .always, colorPositive: true)
                }
                VStack(spacing: YBSpace.s2) {
                    BarRow(label: String(localized: "Gelir"), fraction: ratio(income, of: top),
                           value: store.money(income, decimals: false), isIncome: true)
                    BarRow(label: String(localized: "Gider"), fraction: ratio(expense, of: top),
                           value: store.money(expense, decimals: false))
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
        .accessibilityHint("Aylık raporu açar")
    }

    /// "Gider geçen aya göre %6,8 az."
    private var expenseChangeText: Text {
        let change = store.expenseChangeVsLastMonth
        let pct = Fmt.percent(abs(change) * 100, fraction: 1)
        if abs(change) < 0.0005 { return Text("Gider geçen ayla aynı seviyede.") }
        return change < 0 ? Text("Gider geçen aya göre \(pct) az.") : Text("Gider geçen aya göre \(pct) fazla.")
    }

    // MARK: - Bütçe

    private var budgetCard: some View {
        let progress = store.budgetProgress
        let state: BudgetState = progress > 1 ? .over : (progress >= 0.8 ? .warning : .normal)
        return Button {
            router.openPlans(.budget)
        } label: {
            HStack(spacing: YBSpace.s4) {
                YBRing(value: progress, state: state)
                VStack(alignment: .leading, spacing: 2) {
                    Text("\(Fmt.monthName(store.currentMonth)) bütçesi")
                        .font(.headline)
                        .foregroundStyle(.ybText)
                    Text(verbatim: fraction(store.budgetSpentTotal, store.budgetLimitTotal))
                        .ybAmountSmall()
                        .foregroundStyle(.ybText)
                    budgetFootnote(state: state)
                }
                .frame(maxWidth: .infinity, alignment: .leading)
                HomeChevron()
            }
            .padding(YBSpace.s4)
            .contentShape(Rectangle())
        }
        .buttonStyle(.ybPressable(radius: YBRadius.lg))
        .ybCard(padding: 0)
        .accessibilityHint("Bütçeyi açar")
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
        return HStack(spacing: YBSpace.s1) {
            if let symbol {
                Image(systemName: symbol)
                    .font(.system(size: 11, weight: .semibold))
                    .accessibilityHidden(true)
            }
            if remaining < 0 {
                Text("\(store.money(-remaining)) aşıldı · \(days) gün")
            } else {
                Text("Kalan \(store.money(remaining)) · \(days) gün")
            }
        }
        .font(.footnote)
        .foregroundStyle(color)
    }

    // MARK: - Yaklaşan

    @ViewBuilder
    private var upcomingSection: some View {
        let payments = store.upcomingPayments
        if !payments.isEmpty {
            YBSectionHeader(title: String(localized: "Yaklaşan"), actionTitle: String(localized: "Tümü")) {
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
                            AmountText(value: payment.amount)
                        }
                    }
                    .buttonStyle(.ybRow)
                }
            }
        }
    }

    /// Borç planındaki kart ödemesi "Planda · 16 gün", diğerleri "Akbank · 5 gün".
    private func upcomingSubtitle(_ payment: UpcomingPayment) -> Text {
        let inPlan = store.account(payment.accountID)?.kind == .creditCard
        let days = payment.daysLeft
        switch (inPlan, days) {
        case (true, 0): return Text("Planda · bugün")
        case (true, 1): return Text("Planda · yarın")
        case (true, _): return Text("Planda · \(days) gün")
        case (false, 0): return Text("\(payment.institution) · bugün")
        case (false, 1): return Text("\(payment.institution) · yarın")
        case (false, _): return Text("\(payment.institution) · \(days) gün")
        }
    }

    // MARK: - Bugün

    @ViewBuilder
    private var todaySection: some View {
        let items = store.todaysTransactions
        let total = items.reduce(Decimal(0)) { $0 + $1.signedAmount }
        YBSectionHeader(title: String(localized: "Bugün"), trailing: items.isEmpty ? nil : store.money(total))
        YBList {
            if items.isEmpty {
                Text("Bugün henüz hareket yok.")
                    .font(.subheadline)
                    .foregroundStyle(.ybTextSecondary)
                    .frame(maxWidth: .infinity, minHeight: 52, alignment: .leading)
                    .padding(.horizontal, YBSpace.s4)
            } else {
                ForEach(items) { transaction in
                    NavigationLink(value: Route.transactionDetail(transaction.id)) {
                        TransactionRow(transaction: transaction)
                    }
                    .buttonStyle(.ybRow)
                }
            }
        }
    }

    // MARK: - Asistan içgörüsü

    private var insightCard: some View {
        let current = store.spent(.market)
        let last = MockData.lastMonthByCategory[.market] ?? 0
        let change = last > 0 ? ((current - last) / last).doubleValue : 0
        return Button {
            router.tab = .assistant
        } label: {
            VStack(alignment: .leading, spacing: YBSpace.s3) {
                HStack {
                    InsightIcon(systemImage: "sparkles")
                    Spacer(minLength: YBSpace.s3)
                    YBBadge(text: String(localized: "Asistan"), tone: .ai)
                }
                insightTitle(change: change)
                    .font(.headline)
                    .foregroundStyle(.ybText)
                insightBody(current: current, change: change)
                    .font(.callout)
                    .foregroundStyle(.ybText)
                    .fixedSize(horizontal: false, vertical: true)
                Text("Asistana sor")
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
        if change < -0.005 { return Text("Market harcaman azaldı") }
        if change > 0.005 { return Text("Market harcaman arttı") }
        return Text("Market harcaman değişmedi")
    }

    /// "Eylül’de markete 4.210 ₺ harcadın, Ağustos’tan %12 az."
    private func insightBody(current: Decimal, change: Double) -> Text {
        let month = Fmt.monthName(store.currentMonth)
        let previous = Fmt.monthName(AppClock.addMonths(-1, to: store.currentMonth))
        let inMonth = HomeSuffix.locative(month)
        let fromMonth = HomeSuffix.ablative(previous)
        let amount = store.money(current, decimals: false)
        let pct = Fmt.percent(abs(change) * 100)
        if change < -0.005 {
            return Text("\(month)’\(inMonth) markete \(amount) harcadın, \(previous)’\(fromMonth) \(pct) az.")
        }
        if change > 0.005 {
            return Text("\(month)’\(inMonth) markete \(amount) harcadın, \(previous)’\(fromMonth) \(pct) fazla.")
        }
        return Text("\(month)’\(inMonth) markete \(amount) harcadın, \(previous) ile aynı.")
    }

    // MARK: - Boş durum

    private var emptyState: some View {
        VStack(spacing: YBSpace.s2) {
            YBEmptyState(systemImage: "chart.pie",
                         title: String(localized: "Özetin burada oluşacak"),
                         message: String(localized: "Bir hesap ekle ya da ekstreni yükle; net değerin, bütçen ve yaklaşan ödemelerin burada görünür."),
                         actionTitle: String(localized: "Hesap ekle")) {
                router.open(.addAccount, in: .accounts)
            }
            Button("Ekstre yükle") { router.tab = .assistant }
                .buttonStyle(.yb(.secondary))
                .padding(.bottom, YBSpace.s6)
        }
        .ybCard(large: true, padding: 0)
    }

    // MARK: - Yardımcılar

    /// "1.720 / 1.500 ₺" (gizli modda "••••").
    private func fraction(_ spent: Decimal, _ limit: Decimal) -> String {
        store.amountsHidden ? Fmt.hidden : Fmt.number(spent, fraction: 0) + " / " + Fmt.money(limit, decimals: false)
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
        .environment(AppStore())
        .environment(Router())
}
