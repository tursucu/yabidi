import SwiftUI

/// `YbSearch`: odaklı arama alanı ve "Vazgeç", son aramalar, dönem/hesap kapsamı, sonuç sayısı ve toplamı,
/// eşleşen kategori (bütçesiyle) ve günlere göre sonuçlar. Başlık, not, kategori, hesap ve tutar metninde arar.
struct SearchView: View {
    @Environment(AppStore.self) private var store
    @Environment(Router.self) private var router
    @Environment(\.dismiss) private var dismiss
    @AppStorage("yb.tx.recentSearches") private var recentRaw = SearchView.demoRecents

    @State private var query = ""
    @State private var monthScope: Date?
    @State private var accountScope: UUID?
    @State private var showAll = false
    @State private var didAppear = false
    /// Sonuçların toplamı ve gün toplamları (sunucu), hangi hareketler için alındığıyla.
    @State private var totals: (ids: [UUID], result: TransactionTotals)?
    @FocusState private var fieldFocused: Bool

    private static let pageSize = 20

    /// Son aramalar ilk açılışta boştur; örnek veride setin işyeri ve hesaplarından örnekler (Türkiye seti bugünküyle
    /// aynı).
    private static var demoRecents: String {
        guard DataMode.current == .demo else { return "" }
        switch DemoMarket.current {
        case .tr: return "market\nkira\nabone\nGaranti"
        case .us: return "Whole Foods\nStarbucks\nNetflix\nChase"
        case .ca: return "Loblaws\nTim Hortons\nNetflix\nRBC"
        }
    }

    init() {
        // Tohum ilk karede görünsün diye okunur; `onAppear` tüketir.
        _query = State(initialValue: TxSearchSeed.pending ?? "")
    }

    private var trimmedQuery: String { query.trimmingCharacters(in: .whitespacesAndNewlines) }

    private var recents: [String] {
        recentRaw.split(separator: "\n").map(String.init).filter { !$0.isEmpty }
    }

    var body: some View {
        VStack(spacing: 0) {
            header
            ScrollView {
                VStack(alignment: .leading, spacing: YBSpace.s4) {
                    if trimmedQuery.isEmpty {
                        recentSection
                    } else {
                        results(for: trimmedQuery)
                    }
                }
                .padding(.horizontal, YBSpace.s4)
                .padding(.top, YBSpace.s2)
                .padding(.bottom, YBSpace.s8)
            }
            .scrollDismissesKeyboard(.interactively)
        }
        .background(Color.ybBg.ignoresSafeArea())
        .toolbar(.hidden, for: .navigationBar)
        .onAppear {
            guard !didAppear else { return }
            didAppear = true
            if let seed = TxSearchSeed.take(), query.isEmpty {
                query = seed
            }
        }
        .task {
            guard trimmedQuery.isEmpty else { return }
            try? await Task.sleep(for: .milliseconds(350))
            fieldFocused = true
        }
        .onChange(of: trimmedQuery) { _, _ in showAll = false }
        .sensoryFeedback(.selection, trigger: monthScope)
        .sensoryFeedback(.selection, trigger: accountScope)
    }

    // MARK: Arama alanı

    private var header: some View {
        HStack(spacing: YBSpace.s2) {
            HStack(spacing: YBSpace.s2) {
                Image(systemName: "magnifyingglass")
                    .foregroundStyle(.ybTextSecondary)
                    .accessibilityHidden(true)
                TextField(.searchPlaceholder, text: $query,
                          prompt: Text(.searchPlaceholder).foregroundStyle(Color.ybTextTertiary))
                    .font(.body)
                    .foregroundStyle(.ybText)
                    .focused($fieldFocused)
                    .submitLabel(.search)
                    .autocorrectionDisabled()
                    .onSubmit { remember(trimmedQuery) }
                if !query.isEmpty {
                    Button {
                        query = ""
                        fieldFocused = true
                    } label: {
                        Image(systemName: "xmark.circle.fill")
                            .foregroundStyle(.ybTextTertiary)
                            .frame(minWidth: 28, minHeight: YBSize.touchMin)
                    }
                    .buttonStyle(.plain)
                    .accessibilityLabel(.searchClearA11y)
                }
            }
            .padding(.leading, YBSpace.s4)
            .padding(.trailing, query.isEmpty ? YBSpace.s4 : YBSpace.s2)
            .frame(minHeight: YBSize.controlMd)
            .background(.ybSurface2, in: Capsule())
            .overlay {
                Capsule().strokeBorder(fieldFocused ? Color.ybPrimary : Color.clear, lineWidth: 2)
            }

            Button(.commonCancel) { dismiss() }
                .buttonStyle(.yb(.text, size: .compact))
        }
        .padding(.horizontal, YBSpace.s4)
        .padding(.vertical, YBSpace.s2)
    }

    // MARK: Son aramalar

    @ViewBuilder
    private var recentSection: some View {
        if !recents.isEmpty {
            YBSectionHeader(title: .searchRecentTitle, actionTitle: .txClear) { recentRaw = "" }
            YBFlowLayout {
                ForEach(recents, id: \.self) { term in
                    Button {
                        query = term
                        fieldFocused = false
                    } label: {
                        YBChipLabel(title: term, systemImage: "clock.arrow.circlepath")
                    }
                    .buttonStyle(.plain)
                    .accessibilityLabel(.searchRecentItemA11y(term: term))
                }
            }
        }
        Text(.searchHint)
            .font(.footnote)
            .foregroundStyle(.ybTextSecondary)
            .padding(.horizontal, YBSpace.s1)
    }

    // MARK: Sonuçlar

    @ViewBuilder
    private func results(for q: String) -> some View {
        let all = matches(for: q)
        let shown = showAll ? all : Array(all.prefix(Self.pageSize))
        let categories = matchingCategories(for: q)
        let ids = all.map(\.id)
        let loaded = totals?.ids == ids ? totals?.result : nil

        scopeChips

        HStack(spacing: YBSpace.s3) {
            Text(summaryText(count: all.count, items: all))
                .font(.subheadline)
                .foregroundStyle(.ybTextSecondary)
            Spacer(minLength: YBSpace.s3)
            if let loaded {
                YBAmount(value: loaded.total, colorPositive: true)
            } else if !all.isEmpty {
                ProgressView().controlSize(.small)
            }
        }
        .ybCard()
        .accessibilityElement(children: .combine)
        .task(id: ids) { await loadTotals(ids) }

        if !categories.isEmpty {
            YBSectionHeader(title: .searchSectionCategories)
            YBList {
                ForEach(categories) { category in
                    Button {
                        router.openPlans(.budget)
                    } label: {
                        YBRow(title: category.title) {
                            YBCategoryBadge(category: category)
                        } subtitle: {
                            Text(budgetText(for: category))
                        } trailing: {
                            YBChevron()
                        }
                    }
                    .buttonStyle(.ybRow)
                    .accessibilityHint(.searchCategoryOpenBudgetHint)
                }
            }
        }

        if all.isEmpty {
            YBEmptyState(systemImage: "magnifyingglass", title: .txNoResults,
                         message: .searchEmptyMessage(query: q))
        } else {
            ForEach(store.daySections(shown, totals: loaded.map { AppStore.dayLookup($0.days) } ?? [:])) { section in
                YBSectionHeader(title: Fmt.dayHeader(section.day),
                                trailing: section.total.map { store.money($0, sign: .always) },
                                trailingColor: (section.total ?? 0) > 0 ? .ybPositive : .ybTextSecondary)
                YBList {
                    ForEach(section.items) { tx in
                        NavigationLink(value: Route.transactionDetail(tx.id)) {
                            ResultRow(transaction: tx, query: q)
                        }
                        .buttonStyle(.ybRow)
                        .simultaneousGesture(TapGesture().onEnded { remember(q) })
                    }
                }
            }
            if all.count > shown.count {
                Button(.searchMoreResults(remaining: all.count - shown.count)) { showAll = true }
                    .buttonStyle(.yb(.text, size: .compact))
                    .frame(maxWidth: .infinity)
            }
        }
    }

    private var scopeChips: some View {
        let isAll = monthScope == nil && accountScope == nil
        let monthTitle = monthScope.map { TxFilterOptions.monthTitle($0) } ?? String(localized: .searchScopeDate)
        let accountTitle = accountScope.map { store.accountName($0) } ?? String(localized: .txFilterChipAccount)
        return ScrollView(.horizontal, showsIndicators: false) {
            HStack(spacing: YBSpace.s2) {
                YBChip(title: .commonAll, systemImage: isAll ? "checkmark" : nil, isSelected: isAll) {
                    monthScope = nil
                    accountScope = nil
                }
                Menu {
                    Button(.searchScopeAllTime) { monthScope = nil }
                    Divider()
                    ForEach(TxFilterOptions.recentMonths(), id: \.self) { month in
                        Button {
                            monthScope = month
                        } label: {
                            if month == monthScope {
                                Label(TxFilterOptions.monthTitle(month), systemImage: "checkmark")
                            } else {
                                Text(TxFilterOptions.monthTitle(month))
                            }
                        }
                    }
                } label: {
                    YBChipLabel(title: monthTitle, trailingSymbol: "chevron.down", isSelected: monthScope != nil)
                }
                .menuStyle(.button)
                .buttonStyle(.plain)
                .accessibilityLabel(.txFilterChipDateA11y(monthTitle: monthTitle))
                Menu {
                    Button(.txFilterChipAllAccounts) { accountScope = nil }
                    Divider()
                    ForEach(TxFilterOptions.accounts(store, including: accountScope.map { [$0] } ?? [])) { account in
                        Button {
                            accountScope = account.id
                        } label: {
                            if account.id == accountScope {
                                Label(account.name, systemImage: "checkmark")
                            } else {
                                Text(account.name)
                            }
                        }
                    }
                } label: {
                    YBChipLabel(title: accountTitle, trailingSymbol: "chevron.down", isSelected: accountScope != nil)
                }
                .menuStyle(.button)
                .buttonStyle(.plain)
                .accessibilityLabel(.txFilterChipAccountA11y(accountTitle: accountTitle))
            }
        }
        .contentMargins(.horizontal, YBSpace.s4, for: .scrollContent)
        .padding(.horizontal, -YBSpace.s4)
    }

    // MARK: Eşleştirme

    private func matches(for q: String) -> [Transaction] {
        store.transactions
            .filter { tx in
                if let monthScope {
                    let end = AppClock.addMonths(1, to: monthScope)
                    if tx.date < monthScope || tx.date >= end { return false }
                }
                if let accountScope, tx.accountID != accountScope, tx.toAccountID != accountScope { return false }
                return isMatch(tx, q)
            }
            .sorted { $0.date > $1.date }
    }

    private func contains(_ text: String?, _ q: String) -> Bool {
        guard let text else { return false }
        return text.range(of: q, options: [.caseInsensitive, .diacriticInsensitive], locale: Fmt.locale) != nil
    }

    private func isMatch(_ tx: Transaction, _ q: String) -> Bool {
        if contains(tx.title, q) || contains(tx.note, q) { return true }
        let categoryText: String
        switch tx.kind {
        case .expense: categoryText = tx.category.title
        case .income: categoryText = String(localized: .commonIncome)
        case .transfer: categoryText = String(localized: .commonTransfer)
        }
        if contains(categoryText, q) { return true }
        if contains(store.account(tx.accountID)?.name, q) { return true }
        // Tutar: "642,5", "1.200", "1200" gibi yazımlar.
        if q.contains(where: \.isNumber), q.allSatisfy({ $0.isNumber || $0 == "," || $0 == "." }) {
            let needle = q.replacingOccurrences(of: ".", with: "")
            let haystack = Fmt.number(tx.amount).replacingOccurrences(of: ".", with: "")
            if haystack.contains(needle) { return true }
        }
        return false
    }

    private func matchingCategories(for q: String) -> [Category] {
        Category.expenseCases.filter { contains($0.title, q) }
    }

    private func summaryText(count: Int, items: [Transaction]) -> String {
        let period: String
        if let monthScope {
            period = TxFilterOptions.monthTitle(monthScope)
        } else {
            let months = Set(items.map { AppClock.startOfMonth($0.date) })
            period = months.count == 1 ? TxFilterOptions.monthTitle(months.first!) : String(localized: .searchScopeAllTime)
        }
        return String(localized: .searchSummary(count: count, period: period))
    }

    /// "Bütçe 4.210 / 6.000 ₺" ("$4,210 of $6,000 budget")
    private func budgetText(for category: Category) -> String {
        let spent = store.spent(category)
        guard let budget = store.budgets.first(where: { $0.category == category }) else {
            return String(localized: .searchCategorySpentThisMonth(spent: store.money(spent)))
        }
        if store.amountsHidden { return String(localized: .searchCategoryBudgetHidden(hiddenMask: Fmt.hidden)) }
        // Türkçe simgeyi bir kez yazar ("4.210 / 6.000 ₺").
        let spentText = L10n.isTurkish ? Fmt.number(spent, fraction: 0) : Fmt.money(spent, decimals: false)
        return String(localized: .searchCategoryBudgetProgress(spent: spentText, limit: Fmt.money(budget.limit, decimals: false)))
    }

    private func remember(_ term: String) {
        let trimmed = term.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !trimmed.isEmpty else { return }
        let key = TxText.key(trimmed)
        let rest = recents.filter { TxText.key($0) != key }
        recentRaw = ([trimmed] + rest).prefix(6).joined(separator: "\n")
    }

    /// Sonuçların toplamını sunucudan ister (yazarken kısa bekleme; aynı sonuç kümesi için tekrar istenmez).
    private func loadTotals(_ ids: [UUID]) async {
        guard !ids.isEmpty, totals?.ids != ids else { return }
        try? await Task.sleep(for: .milliseconds(300))
        guard !Task.isCancelled, case .transactionTotals(let result)? = try? await store.preview(.transactionTotals(ids: ids)) else { return }
        totals = (ids, result)
    }
}

/// Arama sonucu satırı: eşleşen kısım kalın.
private struct ResultRow: View {
    @Environment(AppStore.self) private var store
    let transaction: Transaction
    let query: String

    var body: some View {
        HStack(spacing: YBSpace.s3) {
            TxTransactionBadge(transaction: transaction)
            VStack(alignment: .leading, spacing: 2) {
                Text(highlightedTitle)
                    .font(.body)
                    .foregroundStyle(.ybText)
                    .lineLimit(2)
                Text(subtitle)
                    .font(.footnote)
                    .foregroundStyle(.ybTextSecondary)
                    .lineLimit(1)
            }
            .frame(maxWidth: .infinity, alignment: .leading)
            YBAmount(value: displayValue, currency: transaction.currency, colorPositive: true)
        }
        .padding(.horizontal, YBSpace.s4)
        .padding(.vertical, 10)
        .frame(minHeight: 52)
        .contentShape(Rectangle())
        .accessibilityElement(children: .ignore)
        .accessibilityLabel(accessibilityText)
    }

    private var highlightedTitle: AttributedString {
        var text = AttributedString(transaction.title)
        if let range = text.range(of: query, options: [.caseInsensitive, .diacriticInsensitive], locale: Fmt.locale) {
            text[range].font = .body.weight(.semibold)
        }
        return text
    }

    private var displayValue: Decimal {
        transaction.kind == .income ? transaction.amount : -transaction.amount
    }

    private var subtitle: String {
        let categoryText: String
        switch transaction.kind {
        case .expense: categoryText = transaction.category.title
        case .income: categoryText = String(localized: .commonIncome)
        case .transfer: categoryText = String(localized: .commonTransfer)
        }
        if let label = YBTransactionRow.accountLabel(store.account(transaction.accountID)) {
            return categoryText + " · " + label
        }
        return categoryText
    }

    private var accessibilityText: String {
        let amount = store.amountsHidden ? String(localized: .commonHiddenAmount) : Fmt.money(displayValue, currency: transaction.currency, sign: .always)
        return [transaction.title, amount, subtitle, Fmt.dayMonth(transaction.date)].joined(separator: ", ")
    }
}

#Preview {
    NavigationStack { SearchView() }
        .environment(AppStore(mode: .demo))
        .environment(Router())
}
