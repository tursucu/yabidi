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
    /// Öneri sunucuda uygulanıyor.
    @State private var applying = false

    var body: some View {
        if store.budgets.isEmpty {
            // Yeni kullanıcı: bütçe yokken halka "%0 · 0 / 0 ₺" göstermek yerine ilk bütçeye davet.
            YBEmptyState(systemImage: "chart.pie",
                         title: String(localized: .budgetEmptyTitle),
                         message: String(localized: .budgetEmptyMessage),
                         actionTitle: String(localized: .budgetEmptyAction)) {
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

            YBSectionHeader(title: .budgetCategories, actionTitle: isEditing ? LocalizedStringResource.commonDone : .commonEdit) {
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
                        .accessibilityHint(.budgetRowEditHint)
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

    /// Halkanın durumu (sunucu).
    private var ringState: BudgetState { store.budgetState }

    private var summaryCard: some View {
        HStack(spacing: YBSpace.s4) {
            YBRing(value: store.budgetProgress, state: ringState, large: true)
            VStack(alignment: .leading, spacing: 2) {
                Text(.budgetSummaryMonthTitle(monthName: Fmt.monthName(store.currentMonth)))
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
        let dayText = days > 0 ? String(localized: .budgetSummaryDaysLeft(daysLeft: days)) : String(localized: .budgetSummaryLastDay)
        switch ringState {
        case .over:
            YBStatusLine(symbol: "exclamationmark.circle.fill",
                         text: String(localized: .budgetSummaryOver(overAmount: store.money(-store.budgetRemaining), daysText: dayText)),
                         color: .ybNegative)
        case .warning:
            YBStatusLine(symbol: "exclamationmark.triangle.fill",
                         text: String(localized: .budgetSummaryRemaining(remainingAmount: store.money(store.budgetRemaining), daysText: dayText)),
                         color: .ybWarning)
        default:
            Text(.budgetSummaryRemaining(remainingAmount: store.money(store.budgetRemaining), daysText: dayText))
                .font(.footnote)
                .foregroundStyle(.ybTextSecondary)
        }
    }

    // MARK: Asistan önerisi (`yb-ai`)

    /// Sunucunun önerisi: son ayların ortalaması bütçenin üstündeyse (yoksa kart görünmez).
    private var suggestion: BudgetSuggestion? {
        guard !suggestionDismissed else { return nil }
        return store.budgetSuggestion
    }

    private func suggestionCard(_ s: BudgetSuggestion) -> some View {
        let nextMonth = Fmt.monthName(AppClock.addMonths(1, to: store.currentMonth))
        let average = PlanText.money(s.average, in: store)
        let limit = PlanText.money(s.limit, in: store)
        let suggested = PlanText.money(s.suggestedLimit, in: store)
        // Türkçede kategori küçük harfle ve yönelme ekiyle: "markete". Diğer dillerde adı olduğu gibi.
        let name = L10n.isTurkish
            ? s.category.title.lowercased(with: Fmt.locale) + TurkishSuffix.dativeSuffix(s.category.title.lowercased(with: Fmt.locale))
            : s.category.title
        return VStack(alignment: .leading, spacing: YBSpace.s3) {
            HStack(spacing: YBSpace.s2) {
                AssistantAvatar()
                Text(.budgetCategoryName(categoryName: s.category.title))
                    .font(.headline)
                    .foregroundStyle(.ybText)
                Spacer(minLength: YBSpace.s2)
                YBBadge(text: .budgetSuggestionBadge, tone: .ai)
            }
            Text(s.months > 1
                 ? .budgetSuggestionMessageMonths(months: s.months, averageSpent: average, categoryName: name, currentLimit: limit,
                                                  nextMonth: nextMonth, suggestedLimit: suggested)
                 : .budgetSuggestionMessageLastMonth(spent: average, categoryName: name, currentLimit: limit, nextMonth: nextMonth,
                                                     suggestedLimit: suggested))
                .font(.callout)
                .foregroundStyle(.ybText)
                .fixedSize(horizontal: false, vertical: true)
            HStack(spacing: YBSpace.s2) {
                Button {
                    apply(s)
                } label: {
                    Text(store.amountsHidden ? String(localized: .budgetSuggestionApply) : String(localized: .budgetSuggestionApplyAmount(suggestedLimit: suggested))).ybBusy(applying)
                }
                    .buttonStyle(.yb(.primary, size: .compact))
                    .disabled(applying)
                Button(.commonNotNow) {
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

    private func apply(_ s: BudgetSuggestion) {
        let category = s.category
        let oldLimit = s.limit
        let store = store
        applying = true
        Task {
            let done = await router.perform { try await store.perform(.setBudget(category: category, limit: s.suggestedLimit)) }
            applying = false
            guard done else { return }
            appliedTick += 1
            router.showToast(.budgetSuggestionAppliedToast(categoryName: category.title, newLimit: PlanText.money(s.suggestedLimit, in: store)), undo: router.undo {
                try await store.perform(.setBudget(category: category, limit: oldLimit))
            })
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
                Text(.budgetAddCategoryBudget)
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
        .accessibilityLabel(.budgetCategoryName(categoryName: status.category.title))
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
            return ("checkmark.circle.fill", String(localized: .budgetRowFixedPaid), .ybPositive)
        case .warning:
            let left = PlanText.money(status.remaining, in: store)
            return ("exclamationmark.triangle.fill", String(localized: .budgetRowWarning(spentPercent: Fmt.percent(status.progress * 100), remainingAmount: left)), .ybWarning)
        case .over:
            return ("exclamationmark.circle.fill", String(localized: .budgetRowOver(overAmount: store.money(-status.remaining))), .ybNegative)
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
    @State private var saving = false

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
                            Text(.budgetEditorSpentThisMonth(spent: PlanText.money(store.spent(target.category), in: store)))
                                .font(.footnote)
                                .foregroundStyle(.ybTextSecondary)
                        }
                    }
                    VStack(alignment: .leading, spacing: YBSpace.s2) {
                        Text(.budgetEditorMonthlyLimit).font(.subheadline.weight(.medium)).foregroundStyle(.ybText)
                        PlanAmountField(text: $text,
                                        error: !text.isEmpty && !isValid ? String(localized: .plansAmountFieldInvalidAmount) : nil,
                                        accessibilityTitle: String(localized: .budgetEditorMonthlyLimit))
                    }
                }
                .padding(YBSpace.s4)
            }
            .scrollDismissesKeyboard(.interactively)
            .background(Color.ybSurface)
            .navigationTitle(target.isNew ? String(localized: .budgetEditorAddTitle) : String(localized: .budgetEditorEditTitle))
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    Button(.commonCancel) { dismiss() }
                }
                ToolbarItem(placement: .confirmationAction) {
                    Button(action: save) {
                        Text(.commonSave).ybBusy(saving, tint: .ybPrimary)
                    }
                    .disabled(!isValid || saving)
                }
            }
            .ybKeyboardDone()
        }
        .ybSheet(detents: [.medium, .large])
        .interactiveDismissDisabled(saving)
        .sensoryFeedback(.success, trigger: savedTick)
        .onAppear {
            guard !didLoad else { return }
            didLoad = true
            if let currentLimit { text = PlanText.inputString(currentLimit) }
        }
    }

    private func save() {
        guard let amount, amount > 0, !saving else { return }
        let category = target.category
        let old = currentLimit
        let message = target.isNew ? String(localized: .budgetEditorAddedToast(categoryName: category.title)) : String(localized: .budgetEditorUpdatedToast(categoryName: category.title))
        let store = store
        let router = router
        saving = true
        Task {
            let done = await router.perform { try await store.perform(.setBudget(category: category, limit: amount)) }
            saving = false
            guard done else { return }
            savedTick += 1
            router.showToast(message, undo: router.undo {
                if let old {
                    try await store.perform(.setBudget(category: category, limit: old))
                } else {
                    try await store.perform(.deleteBudget(category))
                }
            })
            dismiss()
        }
    }
}

#Preview {
    NavigationStack {
        YBPage { PlanBudgetSection(suggestionDismissed: .constant(false)) }
    }
    .environment(AppStore(mode: .demo))
    .environment(Router())
}
