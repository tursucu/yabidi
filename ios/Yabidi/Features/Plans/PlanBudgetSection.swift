import SwiftUI

/// `YbPlans` · Bütçe: ay halkası, asistan önerisi ve kategori bütçeleri. "Düzenle" ile satıra dokununca limit değişir.
struct PlanBudgetSection: View {
    @Environment(AppStore.self) private var store
    @Environment(Router.self) private var router
    @Environment(\.accessibilityReduceMotion) private var reduceMotion
    @Binding var suggestionDismissed: Bool

    @State private var isEditing = false
    @State private var editing: PlanBudgetEditTarget?
    @State private var appliedTick = 0

    var body: some View {
        if store.budgets.isEmpty {
            // Yeni kullanıcı: bütçe yokken halka "%0 · 0 / 0 ₺" göstermek yerine ilk bütçeye davet.
            YBEmptyState(systemImage: "chart.pie",
                         title: String(localized: "Henüz bütçe yok"),
                         message: String(localized: "Bir kategoriye aylık limit koy; harcadıkça ne kadar kaldığını burada görürsün."),
                         actionTitle: String(localized: "Bütçe koy")) {
                editing = PlanBudgetEditTarget(category: .market, isNew: true)
            }
            .ybCard(large: true, padding: 0)
            .sheet(item: $editing) { target in
                PlanBudgetLimitEditor(target: target)
            }
        } else {
            budgetContent
        }
    }

    private var budgetContent: some View {
        VStack(alignment: .leading, spacing: YBSpace.s4) {
            summaryCard

            if let suggestion {
                suggestionCard(suggestion)
                    .transition(.opacity.combined(with: .scale(scale: 0.97, anchor: .top)))
            }

            YBSectionHeader(title: "Kategoriler", actionTitle: isEditing ? "Bitti" : "Düzenle") {
                withAnimation(reduceMotion ? nil : .smooth(duration: 0.25)) { isEditing.toggle() }
            }

            YBList(separatorInset: YBSpace.s4) {
                ForEach(sortedStatuses) { status in
                    if isEditing {
                        Button {
                            editing = PlanBudgetEditTarget(category: status.category, isNew: false)
                        } label: {
                            PlanBudgetRow(status: status, isEditing: true)
                        }
                        .buttonStyle(.ybRow)
                        .accessibilityHint("Limiti düzenle")
                    } else {
                        PlanBudgetRow(status: status, isEditing: false)
                    }
                }
                if isEditing && !missingCategories.isEmpty {
                    addBudgetRow
                }
            }
        }
        .sheet(item: $editing) { target in
            PlanBudgetLimitEditor(target: target)
        }
        .sensoryFeedback(.success, trigger: appliedTick)
    }

    // MARK: Ay özeti

    private var ringState: BudgetState {
        let p = store.budgetProgress
        if p > 1 { return .over }
        if p >= 0.8 { return .warning }
        return .normal
    }

    private var summaryCard: some View {
        HStack(spacing: YBSpace.s4) {
            YBRing(value: store.budgetProgress, state: ringState, large: true)
            VStack(alignment: .leading, spacing: 2) {
                Text("\(Fmt.monthName(store.currentMonth)) bütçesi")
                    .font(.headline)
                    .foregroundStyle(.ybText)
                Text(PlanText.pair(store.budgetSpentTotal, store.budgetLimitTotal, hidden: store.amountsHidden))
                    .ybAmountSmall()
                    .foregroundStyle(.ybText)
                    .lineLimit(1)
                    .minimumScaleFactor(0.8)
                remainingLine
            }
            .frame(maxWidth: .infinity, alignment: .leading)
        }
        .ybCard()
        .accessibilityElement(children: .combine)
    }

    @ViewBuilder
    private var remainingLine: some View {
        let days = store.daysLeftInMonth
        let dayText = days > 0 ? "\(days) gün" : "son gün"
        switch ringState {
        case .over:
            YBStatusLine(symbol: "exclamationmark.circle.fill",
                         text: "\(store.money(-store.budgetRemaining)) aşıldı · \(dayText)",
                         color: .ybNegative)
        case .warning:
            YBStatusLine(symbol: "exclamationmark.triangle.fill",
                         text: "Kalan \(store.money(store.budgetRemaining)) · \(dayText)",
                         color: .ybWarning)
        default:
            Text("Kalan \(store.money(store.budgetRemaining)) · \(dayText)")
                .font(.footnote)
                .foregroundStyle(.ybTextSecondary)
        }
    }

    // MARK: Asistan önerisi (`yb-ai`)

    private struct Suggestion {
        let status: BudgetStatus
        let average: Decimal
        let suggested: Decimal
    }

    /// Asistanın örnek içgörüsü: yeme-içmede son 3 ayın ortalaması (mock; geçmiş kategori verisi uygulamada yok).
    private static let foodThreeMonthAverage: Decimal = 3_240

    private var suggestion: Suggestion? {
        guard !suggestionDismissed,
              let status = store.budgetStatuses.first(where: { $0.category == .food }) else { return nil }
        let average = Self.foodThreeMonthAverage
        let suggested = PlanText.roundUp(average, step: 500)
        guard status.limit < suggested else { return nil }
        return Suggestion(status: status, average: average, suggested: suggested)
    }

    private func suggestionCard(_ s: Suggestion) -> some View {
        let nextMonth = Fmt.monthName(AppClock.addMonths(1, to: store.currentMonth))
        let average = PlanText.money(s.average, in: store)
        let limit = PlanText.money(s.status.limit, in: store)
        let suggested = PlanText.money(s.suggested, in: store)
        return VStack(alignment: .leading, spacing: YBSpace.s3) {
            HStack(spacing: YBSpace.s2) {
                AssistantAvatar()
                Text("\(s.status.category.title) bütçesi")
                    .font(.headline)
                    .foregroundStyle(.ybText)
                Spacer(minLength: YBSpace.s2)
                YBBadge(text: "Öneri", tone: .ai)
            }
            Text("Son 3 ayda yeme-içmeye ortalama \(average) harcadın; bütçen \(limit). \(nextMonth) için \(suggested) yapmamı ister misin?")
                .font(.callout)
                .foregroundStyle(.ybText)
                .fixedSize(horizontal: false, vertical: true)
            HStack(spacing: YBSpace.s2) {
                Button(store.amountsHidden ? "Uygula" : "\(suggested) yap") { apply(s) }
                    .buttonStyle(.yb(.primary, size: .compact))
                Button("Şimdi değil") {
                    withAnimation(reduceMotion ? nil : .smooth(duration: 0.3)) { suggestionDismissed = true }
                }
                .buttonStyle(.yb(.text, size: .compact))
            }
        }
        .padding(YBSpace.s4)
        .frame(maxWidth: .infinity, alignment: .leading)
        .background(.ybSurface, in: RoundedRectangle(cornerRadius: YBRadius.xl, style: .continuous))
        .overlay {
            RoundedRectangle(cornerRadius: YBRadius.xl, style: .continuous).strokeBorder(.ybBorder, lineWidth: 1)
        }
    }

    private func apply(_ s: Suggestion) {
        let category = s.status.category
        let oldLimit = s.status.limit
        withAnimation(reduceMotion ? nil : .smooth(duration: 0.3)) {
            store.setBudget(category, limit: s.suggested)
        }
        appliedTick += 1
        router.showToast("\(category.title) bütçesi \(PlanText.money(s.suggested, in: store)) oldu") { [store] in
            store.setBudget(category, limit: oldLimit)
        }
    }

    // MARK: Kategoriler

    /// Tasarımdaki sıra: sabit gider (kira) önce, sonra bütçe sırası.
    private var sortedStatuses: [BudgetStatus] {
        let all = store.budgetStatuses
        return all.filter(\.isFixed) + all.filter { !$0.isFixed }
    }

    private var missingCategories: [Category] {
        Category.expenseCases.filter { c in !store.budgets.contains { $0.category == c } }
    }

    private var addBudgetRow: some View {
        Menu {
            ForEach(missingCategories) { category in
                Button {
                    editing = PlanBudgetEditTarget(category: category, isNew: true)
                } label: {
                    Label(category.title, systemImage: category.symbol)
                }
            }
        } label: {
            HStack(spacing: YBSpace.s3) {
                YBIconBadge(systemImage: "plus", fg: .ybPrimary, bg: .ybPrimarySoft)
                Text("Kategori bütçesi ekle")
                    .font(.body)
                    .foregroundStyle(.ybPrimary)
                Spacer(minLength: 0)
            }
            .padding(.horizontal, YBSpace.s4)
            .padding(.vertical, 10)
            .frame(minHeight: 52)
            .contentShape(Rectangle())
        }
    }
}

// MARK: - Bütçe satırı

private struct PlanBudgetRow: View {
    @Environment(AppStore.self) private var store
    let status: BudgetStatus
    let isEditing: Bool

    var body: some View {
        HStack(spacing: YBSpace.s3) {
            YBCategoryBadge(category: status.category)
            VStack(alignment: .leading, spacing: 6) {
                ViewThatFits(in: .horizontal) {
                    HStack(alignment: .firstTextBaseline, spacing: YBSpace.s3) {
                        title
                        Spacer(minLength: 0)
                        amounts
                    }
                    VStack(alignment: .leading, spacing: 2) {
                        title
                        amounts
                    }
                }
                YBProgressBar(value: status.progress, state: barState)
                statusLine
            }
            if isEditing {
                Image(systemName: "pencil")
                    .font(.body.weight(.semibold))
                    .foregroundStyle(.ybTextSecondary)
                    .accessibilityHidden(true)
            }
        }
        .padding(.horizontal, YBSpace.s4)
        .padding(.vertical, 10)
        .frame(minHeight: 52)
        .contentShape(Rectangle())
        .accessibilityElement(children: .ignore)
        .accessibilityLabel("\(status.category.title) bütçesi")
        .accessibilityValue(accessibilityValue)
    }

    private var title: some View {
        Text(status.category.title).font(.headline).foregroundStyle(.ybText)
    }

    private var amounts: some View {
        Text(PlanText.pair(status.spent, status.limit, hidden: store.amountsHidden))
            .font(.footnote)
            .monospacedDigit()
            .foregroundStyle(.ybTextSecondary)
    }

    private var barState: BudgetState {
        status.isFixed && status.state == .done ? .done : status.state
    }

    @ViewBuilder
    private var statusLine: some View {
        if let info = statusInfo {
            YBStatusLine(symbol: info.symbol, text: info.text, color: info.color)
        }
    }

    private var statusInfo: (symbol: String, text: String, color: Color)? {
        switch status.state {
        case .done where status.isFixed:
            return ("checkmark.circle.fill", "Sabit gider, ödendi", .ybPositive)
        case .warning:
            let left = PlanText.money(status.remaining, in: store)
            return ("exclamationmark.triangle.fill", "\(Fmt.percent(status.progress * 100)) · \(left) kaldı", .ybWarning)
        case .over:
            return ("exclamationmark.circle.fill", "\(store.money(-status.remaining)) aşıldı", .ybNegative)
        default:
            return nil
        }
    }

    private var accessibilityValue: String {
        var parts = [Fmt.percent(status.progress * 100)]
        if !store.amountsHidden {
            parts.append(Fmt.money(status.spent) + " / " + Fmt.money(status.limit))
        }
        if let info = statusInfo { parts.append(info.text) }
        return parts.joined(separator: ", ")
    }
}

// MARK: - Limit düzenleme sheet'i

private struct PlanBudgetEditTarget: Identifiable {
    let category: Category
    let isNew: Bool
    var id: String { category.rawValue }
}

private struct PlanBudgetLimitEditor: View {
    @Environment(AppStore.self) private var store
    @Environment(Router.self) private var router
    @Environment(\.dismiss) private var dismiss
    let target: PlanBudgetEditTarget

    @State private var text = ""
    @State private var didLoad = false
    @State private var savedTick = 0

    private var currentLimit: Decimal? { store.budgets.first { $0.category == target.category }?.limit }
    private var amount: Decimal? { PlanText.parseAmount(text) }
    private var isValid: Bool { (amount ?? 0) > 0 }

    var body: some View {
        NavigationStack {
            ScrollView {
                VStack(alignment: .leading, spacing: YBSpace.s4) {
                    HStack(spacing: YBSpace.s3) {
                        YBCategoryBadge(category: target.category, large: true)
                        VStack(alignment: .leading, spacing: 2) {
                            Text(target.category.title).font(.headline).foregroundStyle(.ybText)
                            Text("Bu ay \(PlanText.money(store.spent(target.category), in: store)) harcandı")
                                .font(.footnote)
                                .foregroundStyle(.ybTextSecondary)
                        }
                    }
                    VStack(alignment: .leading, spacing: YBSpace.s2) {
                        Text("Aylık limit").font(.subheadline.weight(.medium)).foregroundStyle(.ybText)
                        PlanAmountField(text: $text,
                                        error: !text.isEmpty && !isValid ? "Geçerli bir tutar yaz." : nil,
                                        accessibilityTitle: "Aylık limit")
                    }
                }
                .padding(YBSpace.s4)
            }
            .scrollDismissesKeyboard(.interactively)
            .background(Color.ybSurface)
            .navigationTitle(target.isNew ? "Bütçe ekle" : "Limiti düzenle")
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    Button("Vazgeç") { dismiss() }
                }
                ToolbarItem(placement: .confirmationAction) {
                    Button("Kaydet", action: save).disabled(!isValid)
                }
            }
            .ybKeyboardDone()
        }
        .ybSheet(detents: [.medium, .large])
        .sensoryFeedback(.success, trigger: savedTick)
        .onAppear {
            guard !didLoad else { return }
            didLoad = true
            if let currentLimit { text = PlanText.inputString(currentLimit) }
        }
    }

    private func save() {
        guard let amount, amount > 0 else { return }
        let category = target.category
        let old = currentLimit
        store.setBudget(category, limit: amount)
        savedTick += 1
        let message = target.isNew ? "\(category.title) bütçesi eklendi" : "\(category.title) bütçesi güncellendi"
        router.showToast(message) { [store] in
            if let old {
                store.setBudget(category, limit: old)
            } else {
                store.budgets.removeAll { $0.category == category }
            }
        }
        dismiss()
    }
}

#Preview {
    NavigationStack {
        YBPage { PlanBudgetSection(suggestionDismissed: .constant(false)) }
    }
    .environment(AppStore(mode: .demo))
    .environment(Router())
}
