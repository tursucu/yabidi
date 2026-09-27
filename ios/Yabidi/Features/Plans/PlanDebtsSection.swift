import SwiftUI

/// `YbDebts` · Borçlar: toplam borç, Çığ/Kartopu yöntemi, aylık ödeme bütçesi, kapanış planı, iki yöntemin faiz karşılaştırması
/// ve ödeme sırası. Bütün rakamlar sunucunun borç planından gelir (`DebtsOverview`); yöntem ve bütçe değişikliği sunucuya
/// gider ve plan yeniden hesaplanır.
/// Ücretsiz planda birden çok açık borç varsa plan Premium'dadır (`debts.planLocked`): planın yerinde Premium kartı, altında
/// borç listesi (bakiye, faiz, son ödeme; satır borç detayını açar) durur.
struct PlanDebtsSection: View {
    @Environment(AppStore.self) private var store
    @Environment(Router.self) private var router
    @Environment(\.accessibilityReduceMotion) private var reduceMotion

    /// Sunucuya giden yöntem ve aylık bütçe (yanıt gelene kadar seçili görünür).
    @State private var pendingStrategy: PayoffStrategy?
    @State private var pendingBudget: Decimal?
    @State private var budgetTask: Task<Void, Never>?

    private var strategy: PayoffStrategy { pendingStrategy ?? store.debtStrategy }
    private var monthlyBudget: Decimal { pendingBudget ?? store.debtMonthlyBudget }
    private var isRecalculating: Bool { pendingStrategy != nil || pendingBudget != nil }

    var body: some View {
        if store.openDebts.isEmpty {
            emptyState
        } else if store.isDebtPlanLocked {
            lockedPlan
        } else if let plan = store.debtPlan {
            let avalanche = store.debtPlan(for: .avalanche)
            let snowball = store.debtPlan(for: .snowball)
            let entries = orderedDebts()

            VStack(alignment: .leading, spacing: YBSpace.s4) {
                totalCard(plan)

                VStack(alignment: .leading, spacing: YBSpace.s2) {
                    HStack(spacing: YBSpace.s2) {
                        Text(.debtsStrategyLabel)
                            .font(.subheadline.weight(.medium))
                            .foregroundStyle(.ybText)
                        if isRecalculating {
                            ProgressView()
                                .controlSize(.small)
                                .accessibilityLabel(.debtsRecalculatingAccessibilityLabel)
                        }
                    }
                    Picker(.debtsStrategyLabel, selection: strategyBinding) {
                        ForEach(PayoffStrategy.allCases) { strategy in
                            Text(strategy.title).tag(strategy)
                        }
                    }
                    .pickerStyle(.segmented)
                    .labelsHidden()
                    Text(strategy.explanation)
                        .font(.footnote)
                        .foregroundStyle(.ybTextSecondary)
                        .fixedSize(horizontal: false, vertical: true)
                }
                .sensoryFeedback(.selection, trigger: strategy)

                budgetControl(plan)

                timelineCard(plan, entries: entries)

                // Yalnızca faizsiz borç kaldıysa iki yöntemin faiz karşılaştırması anlamsız.
                if let avalanche, let snowball, avalanche.totalInterest > 0 || snowball.totalInterest > 0 {
                    comparisonCard(avalanche: avalanche, snowball: snowball)
                }

                YBSectionHeader(title: .debtsPayoffOrder)
                YBList {
                    ForEach(Array(entries.enumerated()), id: \.element.id) { index, account in
                        NavigationLink(value: Route.debtDetail(account.id)) {
                            orderRow(index: index, account: account, plan: plan)
                        }
                        .buttonStyle(.ybRow)
                    }
                }

                SimulationNote(text: .debtsEstimatesNote)
                    .fixedSize(horizontal: false, vertical: true)
            }
            .animation(reduceMotion ? nil : .smooth(duration: 0.3), value: store.debtStrategy)
            .animation(reduceMotion ? nil : .smooth(duration: 0.3), value: store.debtMonthlyBudget)
        }
    }

    // MARK: Yöntem ve bütçe (sunucuya gider)

    private var strategyBinding: Binding<PayoffStrategy> {
        Binding(get: { strategy }, set: { value in
            guard value != store.debtStrategy else { return }
            pendingStrategy = value
            let store = store
            Task {
                await router.perform { try await store.perform(.setDebtPlan(strategy: value, monthlyBudget: nil)) }
                pendingStrategy = nil
            }
        })
    }

    /// Adımlayıcı hızlı basılınca her adım gitmesin: son değer kısa bir beklemeyle sunucuya gider.
    private func setBudget(_ value: Decimal) {
        pendingBudget = value
        budgetTask?.cancel()
        let store = store
        let router = router
        budgetTask = Task {
            try? await Task.sleep(for: .milliseconds(500))
            guard !Task.isCancelled else { return }
            if value != store.debtMonthlyBudget {
                await router.perform { try await store.perform(.setDebtPlan(strategy: nil, monthlyBudget: value)) }
            }
            guard !Task.isCancelled else { return }
            pendingBudget = nil
        }
    }

    // MARK: Boş durum

    @ViewBuilder
    private var emptyState: some View {
        if store.debtAccounts.isEmpty {
            YBEmptyState(systemImage: "creditcard",
                         title: .debtsEmptyNoDebtsTitle,
                         message: .debtsEmptyNoDebtsMessage,
                         actionTitle: .debtsAddDebt) {
                router.plansPath.append(Route.addAccount)
            }
            .ybCard()
        } else {
            YBEmptyState(systemImage: "checkmark.circle",
                         title: .debtsAllPaidOff,
                         message: .debtsEmptyAllPaidOffMessage,
                         actionTitle: .debtsAddDebt) {
                router.plansPath.append(Route.addAccount)
            }
            .ybCard()
        }
    }

    // MARK: Premium kapısı (ücretsiz plan, birden çok borç)

    /// Plan kilitliyken: toplam borç, Premium kartı ve borç listesi. Liste ücretsizdir: bakiye, faiz, son ödeme ya da
    /// taksit; satır borç detayını açar (ödeme, ekstre, hareketler).
    private var lockedPlan: some View {
        VStack(alignment: .leading, spacing: YBSpace.s4) {
            totalCard(nil)
            PlanPremiumCard()
            YBSectionHeader(title: .debtsListTitle)
            YBList {
                ForEach(store.openDebts) { account in
                    NavigationLink(value: Route.debtDetail(account.id)) {
                        debtRow(account)
                    }
                    .buttonStyle(.ybRow)
                }
            }
        }
    }

    /// Plansız borç satırı: tür ya da kurum, faiz oranı; kredide sıradaki taksit, diğerlerinde son ödeme rozeti.
    private func debtRow(_ account: Account) -> some View {
        let status = store.debtStatus(account.id)
        let rate = PlanDebtInfo.rate(account)
        var parts: [String] = []
        switch account.kind {
        case .creditCard: parts.append(String(localized: .debtsOrderCreditCard))
        case .loan: parts.append(account.institution)
        case .person: parts.append(rate > 0 ? String(localized: .debtsOrderPerson) : String(localized: .debtsNoInterest))
        default: parts.append(account.kind.title)
        }
        if rate > 0 { parts.append(PlanText.rate(rate)) }
        var due = account.nextPaymentDate
        if account.kind == .loan, let next = status?.nextInstallments.first, let total = account.installmentsTotal {
            parts.append(String(localized: .debtsOrderLoanPayment(nextPaymentNumber: next.number, totalPayments: total)))
            due = nil
        }
        return YBRow(title: account.name) {
            YBAccountBadge(kind: account.kind)
        } subtitle: {
            HStack(spacing: 6) {
                Text(parts.joined(separator: " · "))
                if let due {
                    YBBadge(text: Fmt.dayMonth(due), systemImage: "calendar", tone: PlanDebtInfo.tone(status?.dueTone))
                }
            }
        } trailing: {
            YBAmount(value: account.balance, currency: account.currency)
        }
        .accessibilityElement(children: .combine)
    }

    // MARK: Toplam borç

    /// Toplam borç ve ödenen oran; plan varsa kalan borcun eğrisi, borçsuz olma tahmini ve toplam faiz.
    private func totalCard(_ plan: DebtPlan?) -> some View {
        VStack(alignment: .leading, spacing: 10) {
            Text(.debtsTotalDebt)
                .font(.subheadline)
                .foregroundStyle(.ybTextSecondary)
            YBAmount(value: store.liabilitiesTotal, style: .large)
            VStack(alignment: .leading, spacing: 6) {
                Text(.debtsPaidOfOriginal(paidPercent: Fmt.percent(store.debtPaidRatio * 100), originalBalance: PlanText.money(store.debtOriginalTotal, in: store)))
                    .font(.footnote)
                    .foregroundStyle(.ybText)
                YBProgressBar(value: store.debtPaidRatio, state: .done)
            }
            if let plan {
                // Kalan borcun plan boyunca azalışı; faizsiz borçta da görünür, bütçe değişince eğimi değişir.
                if plan.totalBalance.count > 1 {
                    PlanBalanceChart(values: plan.totalBalance.map(\.value))
                }
                YBDivider()
                HStack(alignment: .top, spacing: YBSpace.s3) {
                    KVItem(label: .debtsDebtFreeEstimate,
                           value: plan.isFeasible ? Fmt.monthYear(plan.debtFreeDate) : String(localized: .debtsCannotEstimate))
                    KVItem(label: .debtsTotalInterest,
                           value: "≈ " + store.money(plan.totalInterest, decimals: false),
                           alignment: .trailing)
                }
            }
        }
        .ybCard(large: true)
    }

    // MARK: Aylık ödeme bütçesi

    private func budgetControl(_ plan: DebtPlan) -> some View {
        let debts = store.debts
        let lower = debts.budgetMin
        let upper = max(debts.budgetMax, lower)
        let binding = Binding<Double>(
            get: { monthlyBudget.doubleValue },
            set: { setBudget(Decimal($0).rounded(0)) }
        )
        return VStack(alignment: .leading, spacing: YBSpace.s3) {
            HStack(spacing: YBSpace.s3) {
                VStack(alignment: .leading, spacing: 2) {
                    Text(.debtsMonthlyBudgetLabel)
                        .font(.subheadline.weight(.medium))
                        .foregroundStyle(.ybText)
                    Text(.debtsMonthlyBudgetValue(monthlyBudget: PlanText.money(monthlyBudget, in: store)))
                        .ybAmountSmall()
                        .foregroundStyle(.ybText)
                    Text(.debtsMonthlyBudgetMinimumsTotal(minimumsTotal: store.money(debts.minimumTotal)))
                        .font(.footnote)
                        .foregroundStyle(.ybTextSecondary)
                }
                .frame(maxWidth: .infinity, alignment: .leading)
                Stepper(String(localized: .debtsMonthlyBudgetLabel), value: binding,
                        in: lower.doubleValue...upper.doubleValue,
                        step: debts.budgetStep.doubleValue)
                    .labelsHidden()
                    .accessibilityValue(store.money(monthlyBudget))
            }
            if !plan.isFeasible {
                YBBanner(tone: .warning, text: .debtsMonthlyBudgetBelowMinimums)
            }
        }
        .ybCard()
        .sensoryFeedback(.selection, trigger: monthlyBudget)
    }

    // MARK: Kapanış planı

    private func timelineCard(_ plan: DebtPlan, entries: [Account]) -> some View {
        VStack(alignment: .leading, spacing: YBSpace.s3) {
            HStack(alignment: .firstTextBaseline, spacing: YBSpace.s3) {
                Text(.debtsPayoffPlanTitle)
                    .font(.ybTitle3)
                    .foregroundStyle(.ybText)
                Spacer(minLength: 0)
                Text(.debtsPayoffPlanSubtitle(strategyName: plan.strategy.title, monthlyBudget: PlanText.money(plan.monthlyBudget, in: store)))
                    .font(.footnote)
                    .foregroundStyle(.ybTextSecondary)
            }
            PlanPayoffTimelineChart(
                rows: entries.map { account in
                    let status = store.debts.items.first { $0.accountID == account.id }
                    return PlanPayoffTimelineChart.Row(id: account.id, name: account.name, month: plan.payoffMonth(account.id),
                                                       paid: status?.paidRatio ?? 0, closed: status?.isClosed ?? false)
                },
                months: plan.months
            )
        }
        .ybCard()
    }

    // MARK: Çığ ve Kartopu

    private func comparisonCard(avalanche: DebtPlan, snowball: DebtPlan) -> some View {
        VStack(alignment: .leading, spacing: YBSpace.s3) {
            HStack(alignment: .firstTextBaseline, spacing: YBSpace.s3) {
                Text(.debtsComparisonTitle)
                    .font(.ybTitle3)
                    .foregroundStyle(.ybText)
                Spacer(minLength: 0)
                Text(.debtsComparisonCaption)
                    .font(.footnote)
                    .foregroundStyle(.ybTextSecondary)
            }
            PlanStrategyLegend()
            PlanStrategyChart(
                avalanche: avalanche.cumulativeInterest.map(\.value),
                snowball: snowball.cumulativeInterest.map(\.value),
                avalancheLabel: store.money(avalanche.totalInterest, decimals: false),
                snowballLabel: store.money(snowball.totalInterest, decimals: false),
                hidden: store.amountsHidden
            )
            .accessibilityElement(children: .ignore)
            .accessibilityLabel(chartSummary(avalanche: avalanche, snowball: snowball))
            Text(comparisonText(avalanche: avalanche, snowball: snowball))
                .font(.footnote)
                .foregroundStyle(.ybTextSecondary)
                .fixedSize(horizontal: false, vertical: true)
        }
        .ybCard()
    }

    private func chartSummary(avalanche: DebtPlan, snowball: DebtPlan) -> String {
        let av = store.amountsHidden ? String(localized: .commonHiddenAmount) : Fmt.money(avalanche.totalInterest, decimals: false)
        let sb = store.amountsHidden ? String(localized: .commonHiddenAmount) : Fmt.money(snowball.totalInterest, decimals: false)
        let end = avalanche.months == snowball.months
            ? String(localized: .debtsComparisonAccessibilitySameEndMonth(months: avalanche.months))
            : String(localized: .debtsComparisonAccessibilityEndMonths(avalancheMonths: avalanche.months, snowballMonths: snowball.months))
        return String(localized: .debtsComparisonAccessibilitySummary(avalancheInterest: av, snowballInterest: sb, endSentence: end))
    }

    /// Seçili yönteme göre karşılaştırma cümlesi (faiz farkı ve hızlı kazanım sunucudan).
    private func comparisonText(avalanche: DebtPlan, snowball: DebtPlan) -> String {
        let diff = store.debts.interestDifference
        let amount = store.money(diff < 0 ? -diff : diff, decimals: false)
        let first: String
        switch strategy {
        case .avalanche:
            if diff > 0 { first = String(localized: .debtsComparisonSnowballMoreInterest(interestDifference: amount)) }
            else if diff < 0 { first = String(localized: .debtsComparisonSnowballLessInterest(interestDifference: amount)) }
            else { first = String(localized: .debtsComparisonSameInterest) }
        case .snowball:
            if diff > 0 { first = String(localized: .debtsComparisonAvalancheLessInterest(interestDifference: amount)) }
            else if diff < 0 { first = String(localized: .debtsComparisonAvalancheMoreInterest(interestDifference: amount)) }
            else { first = String(localized: .debtsComparisonSameInterest) }
        }

        let avEnd = Fmt.monthYear(avalanche.debtFreeDate)
        let sbEnd = Fmt.monthYear(snowball.debtFreeDate)
        var second = avEnd == sbEnd
            ? String(localized: .debtsComparisonBothFinish(debtFreeMonth: PlanText.locative(avEnd)))
            : String(localized: .debtsComparisonFinishDates(avalancheEnd: PlanText.locative(avEnd), snowballEnd: PlanText.locative(sbEnd)))

        // Kartopu seçiliyken: Çığ'a göre en erken kapanan "hızlı kazanım".
        if strategy == .snowball, let id = store.debts.quickWinAccountID, let account = store.account(id),
           let date = snowball.payoffDate(id) {
            let month = PlanText.locative(Fmt.monthName(date))
            second = account.kind == .person
                ? String(localized: .debtsComparisonQuickWinPerson(personName: PlanText.dative(account.name), payoffMonth: month))
                : String(localized: .debtsComparisonQuickWinAccount(debtName: account.name, payoffMonth: month))
        }
        return first + " " + second
    }

    // MARK: Ödeme sırası

    /// Plan sırası; planda kapanmayan açık borçlar en sonda (sunucunun sırası).
    private func orderedDebts() -> [Account] {
        let open = Set(store.openDebts.map(\.id))
        return store.debts.items.filter { open.contains($0.accountID) }.compactMap { store.account($0.accountID) }
    }

    private func orderRow(index: Int, account: Account, plan: DebtPlan) -> some View {
        let status = store.debtStatus(account.id)
        let info = subtitle(for: account, plan: plan, status: status)
        return YBRow(title: "\(index + 1) · \(account.name)") {
            YBAccountBadge(kind: account.kind)
        } subtitle: {
            HStack(spacing: 6) {
                Text(info.text)
                if let due = info.due {
                    YBBadge(text: Fmt.dayMonth(due), systemImage: "calendar", tone: PlanDebtInfo.tone(status?.dueTone))
                }
            }
        } trailing: {
            YBAmount(value: account.balance, currency: account.currency)
        }
        .accessibilityElement(children: .combine)
    }

    /// Tasarımdaki alt satır kuralları:
    /// kart "Kredi kartı · %4,25 · Eki’de kapanır" ya da son ödeme rozeti; kredi "Akbank · %3,19 · taksit 19/36";
    /// faizsiz kişi "Faizsiz · sona koydum" (Çığ) / "Faizsiz · Kas’ta kapanır". Faiz oranı yalnızca Çığ'da yazılır.
    private func subtitle(for account: Account, plan: DebtPlan, status: DebtStatus?) -> (text: String, due: Date?) {
        let rate = PlanDebtInfo.rate(account)
        var parts: [String] = []
        var due: Date?

        switch account.kind {
        case .creditCard: parts.append(String(localized: .debtsOrderCreditCard))
        case .loan: parts.append(account.institution)
        case .person: parts.append(rate > 0 ? String(localized: .debtsOrderPerson) : String(localized: .debtsNoInterest))
        default: parts.append(account.kind.title)
        }
        if strategy == .avalanche && rate > 0 {
            parts.append(PlanText.rate(rate))
        }

        let month = plan.payoffMonth(account.id)
        if account.kind == .loan, let next = status?.nextInstallments.first, let total = account.installmentsTotal {
            parts.append(String(localized: .debtsOrderLoanPayment(nextPaymentNumber: next.number, totalPayments: total)))
        } else if rate == 0 && strategy == .avalanche {
            parts.append(String(localized: .debtsOrderPaidLast))
        } else if let month, month <= 2, let date = plan.payoffDate(account.id) {
            parts.append(String(localized: .debtsOrderPaidOffIn(payoffMonth: PlanText.locative(Fmt.monthShort(date)))))
        } else if account.kind == .creditCard, let next = account.nextPaymentDate {
            due = next
        } else if let date = plan.payoffDate(account.id) {
            let label = (month ?? 0) <= 12 ? Fmt.monthShort(date) : Fmt.monthYearShort(date)
            parts.append(String(localized: .debtsOrderPaidOffIn(payoffMonth: PlanText.locative(label))))
        } else if month == nil {
            parts.append(String(localized: .debtsOrderNotPaidOffInPlan))
        }
        return (parts.joined(separator: " · "), due)
    }
}

#Preview {
    NavigationStack {
        YBPage { PlanDebtsSection() }
    }
    .environment(AppStore(mode: .demo))
    .environment(Router())
}

#Preview("Premium kapısı") {
    let store = AppStore(mode: .demo)
    store.replaceViewForPreview { $0 = $0.lockedForFreePlan() }
    return NavigationStack {
        YBPage { PlanDebtsSection() }
    }
    .environment(store)
    .environment(Router())
}
