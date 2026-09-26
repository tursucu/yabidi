import SwiftUI

/// `YbDebts` · Borçlar: toplam borç, Çığ/Kartopu yöntemi, aylık ödeme bütçesi, kapanış planı, iki yöntemin faiz karşılaştırması
/// ve ödeme sırası. Tüm rakamlar `DebtPlanner` simülasyonundan gelir.
struct PlanDebtsSection: View {
    @Environment(AppStore.self) private var store
    @Environment(Router.self) private var router
    @Environment(\.accessibilityReduceMotion) private var reduceMotion

    private let budgetStep: Decimal = 500

    var body: some View {
        @Bindable var store = store

        if store.debtPlanInputs.isEmpty {
            emptyState
        } else {
            let plan = store.debtPlan()
            let avalanche = store.debtPlan(strategy: .avalanche)
            let snowball = store.debtPlan(strategy: .snowball)
            let entries = orderedDebts(plan)

            VStack(alignment: .leading, spacing: YBSpace.s4) {
                totalCard(plan)

                VStack(alignment: .leading, spacing: YBSpace.s2) {
                    Text("Yöntem")
                        .font(.subheadline.weight(.medium))
                        .foregroundStyle(.ybText)
                    Picker("Yöntem", selection: $store.debtStrategy) {
                        ForEach(PayoffStrategy.allCases) { strategy in
                            Text(strategy.title).tag(strategy)
                        }
                    }
                    .pickerStyle(.segmented)
                    .labelsHidden()
                    Text(store.debtStrategy.explanation)
                        .font(.footnote)
                        .foregroundStyle(.ybTextSecondary)
                        .fixedSize(horizontal: false, vertical: true)
                }
                .sensoryFeedback(.selection, trigger: store.debtStrategy)

                budgetControl(plan)

                timelineCard(plan, entries: entries)

                // Yalnızca faizsiz borç kaldıysa iki yöntemin faiz karşılaştırması anlamsız.
                if avalanche.totalInterest > 0 || snowball.totalInterest > 0 {
                    comparisonCard(avalanche: avalanche, snowball: snowball)
                }

                YBSectionHeader(title: "Ödeme sırası")
                YBList {
                    ForEach(Array(entries.enumerated()), id: \.element.id) { index, account in
                        NavigationLink(value: Route.debtDetail(account.id)) {
                            orderRow(index: index, account: account, plan: plan)
                        }
                        .buttonStyle(.ybRow)
                    }
                }

                SimulationNote(text: "Tahminler bugünkü faiz oranlarıyla hesaplandı. Simülasyondur, tavsiye değildir.")
                    .fixedSize(horizontal: false, vertical: true)
            }
            .animation(reduceMotion ? nil : .smooth(duration: 0.3), value: store.debtStrategy)
            .animation(reduceMotion ? nil : .smooth(duration: 0.3), value: store.debtMonthlyBudget)
        }
    }

    // MARK: Boş durum

    @ViewBuilder
    private var emptyState: some View {
        if store.debtAccounts.isEmpty {
            YBEmptyState(systemImage: "creditcard",
                         title: "Borç eklenmedi",
                         message: "Kart, kredi ya da birine olan borcunu ekle; en hızlı ve en az faizli kapanış planını çıkarayım.",
                         actionTitle: "Borç ekle") {
                router.plansPath.append(Route.addAccount)
            }
            .ybCard()
        } else {
            YBEmptyState(systemImage: "checkmark.circle",
                         title: "Tüm borçların kapandı",
                         message: "Yeni bir borç eklersen kapanış planını yeniden hesaplarım.",
                         actionTitle: "Borç ekle") {
                router.plansPath.append(Route.addAccount)
            }
            .ybCard()
        }
    }

    // MARK: Toplam borç

    private func totalCard(_ plan: DebtPlanResult) -> some View {
        VStack(alignment: .leading, spacing: 10) {
            Text("Toplam borç")
                .font(.subheadline)
                .foregroundStyle(.ybTextSecondary)
            YBAmount(value: store.liabilitiesTotal, style: .large)
            VStack(alignment: .leading, spacing: 6) {
                Text("Ödenen \(Fmt.percent(store.debtPaidRatio * 100)) · başlangıç \(PlanText.money(store.debtOriginalTotal, in: store))")
                    .font(.footnote)
                    .foregroundStyle(.ybText)
                YBProgressBar(value: store.debtPaidRatio, state: .done)
            }
            YBDivider()
            HStack(alignment: .top, spacing: YBSpace.s3) {
                KVItem(label: "Borçsuz tahmini",
                       value: plan.isFeasible ? Fmt.monthYear(plan.debtFreeDate()) : "Hesaplanamadı")
                KVItem(label: "Toplam faiz",
                       value: "≈ " + store.money(plan.totalInterest, decimals: false),
                       alignment: .trailing)
            }
        }
        .ybCard(large: true)
    }

    // MARK: Aylık ödeme bütçesi

    private var minimumTotal: Decimal {
        store.debtPlanInputs.reduce(0) { $0 + $1.minimumPayment }
    }

    private func budgetControl(_ plan: DebtPlanResult) -> some View {
        let lower = max(budgetStep, PlanText.roundUp(minimumTotal, step: budgetStep))
        let upper: Decimal = 100_000
        let binding = Binding<Double>(
            get: { store.debtMonthlyBudget.doubleValue },
            set: { store.debtMonthlyBudget = Decimal($0).rounded(0) }
        )
        return VStack(alignment: .leading, spacing: YBSpace.s3) {
            HStack(spacing: YBSpace.s3) {
                VStack(alignment: .leading, spacing: 2) {
                    Text("Aylık ödeme bütçesi")
                        .font(.subheadline.weight(.medium))
                        .foregroundStyle(.ybText)
                    Text("Ayda \(PlanText.money(store.debtMonthlyBudget, in: store))")
                        .ybAmountSmall()
                        .foregroundStyle(.ybText)
                    Text("Asgari ödemeler toplamı \(store.money(minimumTotal))")
                        .font(.footnote)
                        .foregroundStyle(.ybTextSecondary)
                }
                .frame(maxWidth: .infinity, alignment: .leading)
                Stepper("Aylık ödeme bütçesi", value: binding,
                        in: lower.doubleValue...upper.doubleValue,
                        step: budgetStep.doubleValue)
                    .labelsHidden()
                    .accessibilityValue(store.money(store.debtMonthlyBudget))
            }
            if !plan.isFeasible {
                YBBanner(tone: .warning, text: "Bu bütçe asgari ödemeleri karşılamıyor; tahminler eksik kalır.")
            }
        }
        .ybCard()
        .sensoryFeedback(.selection, trigger: store.debtMonthlyBudget)
    }

    // MARK: Kapanış planı

    private func timelineCard(_ plan: DebtPlanResult, entries: [Account]) -> some View {
        VStack(alignment: .leading, spacing: YBSpace.s3) {
            HStack(alignment: .firstTextBaseline, spacing: YBSpace.s3) {
                Text("Kapanış planı")
                    .font(.ybTitle3)
                    .foregroundStyle(.ybText)
                Spacer(minLength: 0)
                Text("\(store.debtStrategy.title) · ayda \(PlanText.money(store.debtMonthlyBudget, in: store))")
                    .font(.footnote)
                    .foregroundStyle(.ybTextSecondary)
            }
            PlanPayoffTimelineChart(
                rows: entries.map { PlanPayoffTimelineChart.Row(id: $0.id, name: $0.name, month: plan.payoffMonth[$0.id]) },
                months: plan.months
            )
        }
        .ybCard()
    }

    // MARK: Çığ ve Kartopu

    private func comparisonCard(avalanche: DebtPlanResult, snowball: DebtPlanResult) -> some View {
        VStack(alignment: .leading, spacing: YBSpace.s3) {
            HStack(alignment: .firstTextBaseline, spacing: YBSpace.s3) {
                Text("Çığ ve Kartopu")
                    .font(.ybTitle3)
                    .foregroundStyle(.ybText)
                Spacer(minLength: 0)
                Text("Birikimli faiz")
                    .font(.footnote)
                    .foregroundStyle(.ybTextSecondary)
            }
            PlanStrategyLegend()
            PlanStrategyChart(
                avalanche: avalanche.cumulativeInterest,
                snowball: snowball.cumulativeInterest,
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

    private func chartSummary(avalanche: DebtPlanResult, snowball: DebtPlanResult) -> String {
        let av = store.amountsHidden ? "gizli tutar" : Fmt.money(avalanche.totalInterest, decimals: false)
        let sb = store.amountsHidden ? "gizli tutar" : Fmt.money(snowball.totalInterest, decimals: false)
        let end = avalanche.months == snowball.months
            ? "İkisi de \(avalanche.months). ayda bitiyor."
            : "Çığ \(avalanche.months). ayda, Kartopu \(snowball.months). ayda bitiyor."
        return "Birikimli faiz: Çığ \(av), Kartopu \(sb). " + end
    }

    /// Seçili yönteme göre karşılaştırma cümlesi (tasarımdaki script'in karşılığı; rakamlar simülasyondan).
    private func comparisonText(avalanche: DebtPlanResult, snowball: DebtPlanResult) -> String {
        let diff = snowball.totalInterest - avalanche.totalInterest
        let amount = store.money(diff < 0 ? -diff : diff, decimals: false)
        let first: String
        switch store.debtStrategy {
        case .avalanche:
            if diff > 0 { first = "Kartopu ≈ \(amount) daha fazla faiz çıkarıyor." }
            else if diff < 0 { first = "Kartopu ≈ \(amount) daha az faiz çıkarıyor." }
            else { first = "İki yöntem de aynı faizi çıkarıyor." }
        case .snowball:
            if diff > 0 { first = "Çığ ≈ \(amount) daha az faiz çıkarıyor." }
            else if diff < 0 { first = "Çığ ≈ \(amount) daha fazla faiz çıkarıyor." }
            else { first = "İki yöntem de aynı faizi çıkarıyor." }
        }

        let avEnd = Fmt.monthYear(avalanche.debtFreeDate())
        let sbEnd = Fmt.monthYear(snowball.debtFreeDate())
        var second = avEnd == sbEnd
            ? "İkisi de \(PlanText.locative(avEnd)) bitiyor."
            : "Çığ \(PlanText.locative(avEnd)), Kartopu \(PlanText.locative(sbEnd)) bitiyor."

        // Kartopu seçiliyken: Çığ'a göre en erken kapanan "hızlı kazanım".
        if store.debtStrategy == .snowball {
            let quickWin = snowball.order.first { id in
                guard let s = snowball.payoffMonth[id] else { return false }
                return s < (avalanche.payoffMonth[id] ?? Int.max)
            }
            if let id = quickWin, let account = store.account(id), let date = snowball.payoffDate(id) {
                let month = PlanText.locative(Fmt.monthName(date))
                second = account.kind == .person
                    ? "Kartopu’nda \(PlanText.dative(account.name)) borcun \(month) kapanıyor."
                    : "Kartopu’nda \(account.name) \(month) kapanıyor."
            }
        }
        return first + " " + second
    }

    // MARK: Ödeme sırası

    /// Plan sırası; planda kapanmayan açık borçlar en sonda.
    private func orderedDebts(_ plan: DebtPlanResult) -> [Account] {
        let active = store.debtAccounts.filter { $0.balance > 0 }
        let ordered = plan.order.compactMap { id in active.first { $0.id == id } }
        return ordered + active.filter { !plan.order.contains($0.id) }
    }

    private func orderRow(index: Int, account: Account, plan: DebtPlanResult) -> some View {
        let info = subtitle(for: account, plan: plan)
        return YBRow(title: "\(index + 1) · \(account.name)") {
            YBAccountBadge(kind: account.kind)
        } subtitle: {
            HStack(spacing: 6) {
                Text(info.text)
                if let due = info.due {
                    let days = AppClock.daysBetween(AppClock.today, due)
                    YBBadge(text: Fmt.dayMonth(due), systemImage: "calendar", tone: days <= 30 ? .warning : .neutral)
                }
            }
        } trailing: {
            YBAmount(value: account.balance)
        }
        .accessibilityElement(children: .combine)
    }

    /// Tasarımdaki alt satır kuralları:
    /// kart "Kredi kartı · %4,25 · Eki’de kapanır" ya da son ödeme rozeti; kredi "Akbank · %3,19 · taksit 19/36";
    /// faizsiz kişi "Faizsiz · sona koydum" (Çığ) / "Faizsiz · Kas’ta kapanır". Faiz oranı yalnızca Çığ'da yazılır.
    private func subtitle(for account: Account, plan: DebtPlanResult) -> (text: String, due: Date?) {
        let rate = PlanDebtInfo.rate(account)
        var parts: [String] = []
        var due: Date?

        switch account.kind {
        case .creditCard: parts.append("Kredi kartı")
        case .loan: parts.append(account.institution)
        case .person: parts.append(rate > 0 ? "Kişi" : "Faizsiz")
        default: parts.append(account.kind.title)
        }
        if store.debtStrategy == .avalanche && rate > 0 {
            parts.append(PlanText.rate(rate))
        }

        let month = plan.payoffMonth[account.id]
        if account.kind == .loan, let paid = account.installmentsPaid, let total = account.installmentsTotal {
            parts.append("taksit \(min(paid + 1, total))/\(total)")
        } else if rate == 0 && store.debtStrategy == .avalanche {
            parts.append("sona koydum")
        } else if let month, month <= 2, let date = plan.payoffDate(account.id) {
            parts.append(PlanText.locative(Fmt.monthShort(date)) + " kapanır")
        } else if account.kind == .creditCard, let next = account.nextPaymentDate {
            due = next
        } else if let date = plan.payoffDate(account.id) {
            let label = (month ?? 0) <= 12 ? Fmt.monthShort(date) : Fmt.monthYearShort(date)
            parts.append(PlanText.locative(label) + " kapanır")
        } else if month == nil {
            parts.append("planda kapanmıyor")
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
