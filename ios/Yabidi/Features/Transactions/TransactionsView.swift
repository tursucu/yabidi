import SwiftUI

/// `YbTransactions`: günlere göre hareket listesi, arama alanı, filtre çipleri, kaydırma eylemleri ve bağlam menüsü.
/// Hiç hareket yokken `YbTransactionsEmpty`; filtre sonuç vermezse "Sonuç yok".
struct TransactionsView: View {
    @Environment(AppStore.self) private var store
    @Environment(Router.self) private var router
    @Environment(\.accessibilityReduceMotion) private var reduceMotion

    @State private var pendingDelete: Transaction?
    @State private var confirmDelete = false
    @State private var categoryTarget: Transaction?
    @State private var deleteFeedback = 0
    /// Süzülmüş listenin gün toplamları (sunucu): hangi hareketler için alındığıyla birlikte.
    @State private var filteredTotals: (ids: [UUID], days: [Date: Decimal])?

    private var filter: TransactionFilter { router.transactionFilter }

    /// Tür, hesap, kategori, kaynak ya da kontrol süzgeci varsa gün toplamı süzgeçsiz toplamdan farklıdır; sunucudan istenir.
    private var needsFilteredTotals: Bool {
        filter.kind != .all || filter.activeCount > 0
    }

    /// Tür ve ay dahil etkin filtre sayısı (araç çubuğu rozeti).
    private var activeFilterCount: Int {
        filter.activeCount + (filter.kind == .all ? 0 : 1) + (filter.month == store.currentMonth ? 0 : 1)
    }

    var body: some View {
        Group {
            if store.transactions.isEmpty {
                TransactionsEmptyState()
            } else {
                list
            }
        }
        .navigationTitle(.txListTitle)
        .navigationBarTitleDisplayMode(.large)
        .toolbar { toolbarContent }
        .ybConfirmDialog(Text(.txDeleteConfirmTitle), isPresented: $confirmDelete,
                         message: Text(verbatim: pendingDelete.map { TxCopy.deleteMessage($0, store: store) } ?? ""),
                         confirmTitle: .commonDelete, systemImage: "trash") {
            if let tx = pendingDelete { delete(tx) }
            pendingDelete = nil
        }
        .sheet(item: $categoryTarget) { tx in
            TxCategorySheet(selected: tx.category) { category in
                changeCategory(of: tx.id, to: category)
            }
        }
        .sensoryFeedback(.warning, trigger: deleteFeedback)
    }

    // MARK: Araç çubuğu

    @ToolbarContentBuilder
    private var toolbarContent: some ToolbarContent {
        if !store.transactions.isEmpty {
            ToolbarItemGroup(placement: .topBarTrailing) {
                Button {
                    router.transactionsPath.append(Route.recurring)
                } label: {
                    Image(systemName: "repeat")
                }
                .accessibilityLabel(.txListRecurringButton)

                Button {
                    router.present(.filter)
                } label: {
                    Image(systemName: "line.3.horizontal.decrease")
                        .foregroundStyle(activeFilterCount > 0 ? Color.ybPrimary : Color.ybText)
                }
                .badge(activeFilterCount)
                .accessibilityLabel(activeFilterCount > 0 ? String(localized: .txListFilterButtonActive(activeFilterCount: activeFilterCount)) : String(localized: .txListFilterButton))
            }
            ToolbarSpacer(.fixed, placement: .topBarTrailing)
        }
        ToolbarItem(placement: .topBarTrailing) {
            YBToolbarAddButton(.txAddAction) { router.present(.addTransaction()) }
        }
    }

    // MARK: Liste

    private var list: some View {
        let filtered = store.transactions.filter { filter.matches($0) }
        let ids = filtered.map(\.id)
        let totals: [Date: Decimal]? = needsFilteredTotals ? (filteredTotals?.ids == ids ? filteredTotals?.days ?? [:] : [:]) : nil
        let sections = store.daySections(filtered, totals: totals)
        return ScrollViewReader { proxy in
            List {
                controls
                    .listRowInsets(EdgeInsets(top: YBSpace.s2, leading: 0, bottom: 0, trailing: 0))
                    .listRowSeparator(.hidden)
                    .listRowBackground(Color.clear)

                if sections.isEmpty {
                    YBEmptyState(systemImage: "line.3.horizontal.decrease", title: .txNoResults,
                                 message: .txListNoResultsMessage,
                                 actionTitle: .txListClearFilter) {
                        router.transactionFilter = TransactionFilter()
                    }
                    .listRowInsets(EdgeInsets())
                    .listRowSeparator(.hidden)
                    .listRowBackground(Color.clear)
                } else {
                    ForEach(sections) { section in
                        Section {
                            ForEach(Array(section.items.enumerated()), id: \.element.id) { index, tx in
                                row(tx, position: YBListRowPosition(index: index, count: section.items.count))
                            }
                        } header: {
                            DayHeader(title: Fmt.dayHeader(section.day), total: section.total)
                        }
                        .listSectionSeparator(.hidden)
                    }
                }
            }
            .listStyle(.plain)
            .listSectionSpacing(0)
            .scrollContentBackground(.hidden)
            .background(Color.ybBg.ignoresSafeArea())
            .environment(\.defaultMinListRowHeight, 1)
            .onChange(of: store.highlightedTransactionID) { _, id in
                guard let id, filtered.contains(where: { $0.id == id }) else { return }
                withAnimation(reduceMotion ? nil : .smooth(duration: 0.35)) {
                    proxy.scrollTo(id, anchor: .center)
                }
            }
            .task(id: needsFilteredTotals ? ids : []) { await loadTotals(ids) }
        }
    }

    /// Süzülmüş listenin gün toplamlarını sunucudan ister (kısa bekleme: süzgeç art arda değişince tek istek).
    private func loadTotals(_ ids: [UUID]) async {
        guard needsFilteredTotals, !ids.isEmpty, filteredTotals?.ids != ids else { return }
        try? await Task.sleep(for: .milliseconds(250))
        guard !Task.isCancelled,
              case .transactionTotals(let result)? = try? await store.preview(.transactionTotals(ids: ids)) else { return }
        filteredTotals = (ids, AppStore.dayLookup(result.days))
    }

    private func row(_ tx: Transaction, position: YBListRowPosition) -> some View {
        Button {
            router.transactionsPath.append(Route.transactionDetail(tx.id))
        } label: {
            YBTransactionRow(transaction: tx, showTime: true)
        }
        .buttonStyle(.ybRow)
        .clipShape(position.shape)
        .contentShape(.contextMenuPreview, position.shape)
        .listRowInsets(EdgeInsets(top: 0, leading: YBSpace.s4, bottom: 0, trailing: YBSpace.s4))
        .listRowSeparator(.hidden)
        .listRowBackground(YBListRowBackground(position: position))
        .swipeActions(edge: .trailing, allowsFullSwipe: false) {
            Button {
                pendingDelete = tx
                confirmDelete = true
            } label: {
                Label(.commonDelete, systemImage: "trash")
            }
            .tint(.ybNegative)
        }
        .swipeActions(edge: .leading, allowsFullSwipe: true) {
            if tx.kind == .expense {
                Button {
                    categoryTarget = tx
                } label: {
                    Label(.txListSwipeCategory, systemImage: "square.grid.2x2")
                }
                .tint(.ybPrimary)
            }
        }
        .contextMenu { contextMenu(for: tx) }
    }

    @ViewBuilder
    private func contextMenu(for tx: Transaction) -> some View {
        Button {
            router.present(.addTransaction(editing: tx.id))
        } label: {
            Label(.commonEdit, systemImage: "pencil")
        }
        Button(.txListDuplicate) { duplicate(tx) }
        Button(tx.isRecurring ? String(localized: .txRecurringRemove) : String(localized: .txRecurringMake)) { toggleRecurring(tx) }
        Divider()
        Button(role: .destructive) {
            pendingDelete = tx
            confirmDelete = true
        } label: {
            Label(.commonDelete, systemImage: "trash")
        }
    }

    // MARK: Arama ve çipler

    private var controls: some View {
        VStack(alignment: .leading, spacing: YBSpace.s4) {
            Button {
                router.transactionsPath.append(Route.search)
            } label: {
                SearchCapsule()
            }
            .buttonStyle(.plain)
            .padding(.horizontal, YBSpace.s4)

            ScrollView(.horizontal, showsIndicators: false) {
                HStack(spacing: YBSpace.s2) {
                    kindChip(.all, title: String(localized: .commonAll))
                    kindChip(.expense, title: String(localized: .commonExpense))
                    kindChip(.income, title: String(localized: .commonIncome))
                    monthMenu
                    accountMenu
                    if !filter.isDefault {
                        YBChip(title: .txClear, systemImage: "xmark") {
                            router.transactionFilter = TransactionFilter()
                        }
                        .accessibilityLabel(.txListClearFiltersA11y)
                    }
                }
                .padding(.horizontal, YBSpace.s4)
            }
            .sensoryFeedback(.selection, trigger: filter.month)
            .sensoryFeedback(.selection, trigger: filter.accountIDs)

            if let saved = router.savedInOtherMonth, saved.month != filter.month {
                YBBanner(tone: .info, text: saved.message, actionTitle: String(localized: .txListSavedElsewhereShow)) {
                    showSaved(saved)
                }
                .padding(.horizontal, YBSpace.s4)
            }
        }
        .onChange(of: filter.month) { _, month in
            if router.savedInOtherMonth?.month == month { router.savedInOtherMonth = nil }
        }
    }

    /// Bandın "Göster"i: o aya geçer, en yeni kaydı vurgular (liste o ayla yeniden kurulduktan sonra).
    private func showSaved(_ saved: SavedInOtherMonth) {
        router.showTransactions(month: saved.month)
        let id = saved.transactionID
        Task { @MainActor in store.highlightedTransactionID = id }
    }

    private func kindChip(_ kind: TransactionFilter.Kind, title: String) -> some View {
        let selected = filter.kind == kind
        return YBChip(title: title, systemImage: selected ? "checkmark" : nil, isSelected: selected) {
            router.transactionFilter.kind = kind
        }
    }

    private var monthMenu: some View {
        let title = TxFilterOptions.monthTitle(filter.month)
        return Menu {
            ForEach(TxFilterOptions.recentMonths(), id: \.self) { month in
                Button {
                    router.transactionFilter.month = month
                } label: {
                    if month == filter.month {
                        Label(TxFilterOptions.monthTitle(month), systemImage: "checkmark")
                    } else {
                        Text(TxFilterOptions.monthTitle(month))
                    }
                }
            }
        } label: {
            YBChipLabel(title: title, trailingSymbol: "chevron.down", isSelected: filter.month != store.currentMonth)
        }
        .menuStyle(.button)
        .buttonStyle(.plain)
        .accessibilityLabel(.txFilterChipMonthA11y(monthTitle: title))
    }

    private var accountMenu: some View {
        let title = accountChipTitle
        return Menu {
            Button {
                router.transactionFilter.accountIDs = []
            } label: {
                if filter.accountIDs.isEmpty {
                    Label(.txFilterChipAllAccounts, systemImage: "checkmark")
                } else {
                    Text(.txFilterChipAllAccounts)
                }
            }
            Divider()
            ForEach(TxFilterOptions.accounts(store, including: filter.accountIDs)) { account in
                Button {
                    router.transactionFilter.accountIDs = [account.id]
                } label: {
                    if filter.accountIDs == [account.id] {
                        Label(account.name, systemImage: "checkmark")
                    } else {
                        Text(account.name)
                    }
                }
            }
        } label: {
            YBChipLabel(title: title, trailingSymbol: "chevron.down", isSelected: !filter.accountIDs.isEmpty)
        }
        .menuStyle(.button)
        .buttonStyle(.plain)
        .accessibilityLabel(.txFilterChipAccountA11y(accountTitle: title))
    }

    private var accountChipTitle: String {
        switch filter.accountIDs.count {
        case 0: return String(localized: .txFilterChipAccount)
        case 1: return store.accountName(filter.accountIDs.first)
        default: return String(localized: .txFilterChipAccountCount(accountCount: filter.accountIDs.count))
        }
    }

    // MARK: Eylemler

    private func delete(_ tx: Transaction) {
        let store = store
        Task {
            guard await router.perform({ try await store.perform(.deleteTransaction(tx.id)) }) else { return }
            deleteFeedback += 1
            router.showToast(.txToastDeleted(title: tx.title), undo: router.undo { try await store.perform(.restoreTransaction(tx)) })
        }
    }

    private func changeCategory(of id: UUID, to category: Category) {
        guard let original = store.transaction(id), original.category != category else { return }
        let store = store
        Task {
            guard await router.perform({ try await store.perform(.setTransactionCategory(id: id, category: category)) }) else { return }
            store.highlightedTransactionID = id
            router.showToast(.txToastCategoryChanged(categoryName: category.title), undo: router.undo { try await store.perform(.restoreTransaction(original)) })
        }
    }

    /// Bugünün tarihiyle kopya (sunucu kopyalar).
    private func duplicate(_ tx: Transaction) {
        let copyID = UUID()
        let store = store
        Task {
            guard await router.perform({ try await store.perform(.duplicateTransaction(id: tx.id, newID: copyID)) }) else { return }
            store.highlightedTransactionID = copyID
            router.showToast(.txToastDuplicated(title: tx.title), undo: router.undo { try await store.perform(.deleteTransaction(copyID)) })
        }
    }

    private func toggleRecurring(_ tx: Transaction) {
        let store = store
        let router = router
        Task { await TxRecurring.set(!tx.isRecurring, for: tx, store: store, router: router) }
    }
}

// MARK: - Parçalar

/// Gün başlığı: "Bugün" / "25 Eyl, Cuma" ve sağda günün net toplamı (sunucu; artıysa `positive`). Liste bölüm başlığı
/// olduğu için `YBSectionHeader`'ın kendi boşluklarına (yatay 4, üst 8) sayfa kenarı ve satır aralığı eklenir: yatay 20,
/// üst 16, alt 12. Süzülmüş listenin toplamı henüz gelmediyse boş kalır.
private struct DayHeader: View {
    @Environment(AppStore.self) private var store
    let title: String
    let total: Decimal?

    var body: some View {
        YBSectionHeader(title: title, trailing: total.map { store.money($0, sign: .always) },
                        trailingColor: (total ?? 0) > 0 ? .ybPositive : .ybTextSecondary, spacing: YBSpace.s3)
            .padding(.horizontal, YBSpace.s4)
            .padding(.top, YBSpace.s2)
            .padding(.bottom, YBSpace.s3)
            .frame(maxWidth: .infinity)
            .background(Color.ybBg)
            .listRowInsets(EdgeInsets())
            .accessibilityElement(children: .combine)
            .accessibilityAddTraits(.isHeader)
    }
}

/// `yb-search`: listeden aramaya geçiş kapsülü.
private struct SearchCapsule: View {
    var body: some View {
        HStack(spacing: YBSpace.s2) {
            Image(systemName: "magnifyingglass")
                .foregroundStyle(.ybTextSecondary)
            Text(.searchPlaceholder)
                .font(.body)
                .foregroundStyle(.ybTextTertiary)
                .frame(maxWidth: .infinity, alignment: .leading)
            Image(systemName: "mic")
                .foregroundStyle(.ybTextSecondary)
        }
        .padding(.horizontal, YBSpace.s4)
        .frame(minHeight: YBSize.controlMd)
        .background(.ybSurface2, in: Capsule())
        .contentShape(Capsule())
        .accessibilityElement(children: .ignore)
        .accessibilityLabel(.searchPlaceholder)
    }
}

/// `YbTransactionsEmpty`: ilk kullanım boş durumu.
private struct TransactionsEmptyState: View {
    @Environment(Router.self) private var router

    var body: some View {
        ScrollView {
            VStack(spacing: YBSpace.s4) {
                VStack(spacing: YBSpace.s3) {
                    Image(systemName: "list.bullet")
                        .font(.system(size: 26, weight: .semibold))
                        .foregroundStyle(.ybTextSecondary)
                        .frame(width: 64, height: 64)
                        .background(.ybSurface2, in: Circle())
                        .accessibilityHidden(true)
                    Text(.txListEmptyTitle)
                        .font(.ybTitle3)
                        .foregroundStyle(.ybText)
                        .padding(.top, YBSpace.s1)
                    Text(.txListEmptyMessage)
                        .font(.subheadline)
                        .foregroundStyle(.ybTextSecondary)
                        .multilineTextAlignment(.center)
                        .frame(maxWidth: 280)
                    HStack(spacing: YBSpace.s2) {
                        Button {
                            router.present(.addTransaction())
                        } label: {
                            Label(.txAddAction, systemImage: "plus")
                        }
                        .buttonStyle(.yb(.primary, size: .compact))
                        if Capabilities.documentReading {
                            Button(.txListEmptyUploadStatement) { router.requestAttachment(.file) }
                                .buttonStyle(.yb(.text, size: .compact))
                        }
                    }
                    .padding(.top, YBSpace.s1)
                }
                .padding(.top, 64)
                .padding(.bottom, YBSpace.s8)
                .padding(.horizontal, YBSpace.s6)

                YBFlowLayout(centered: true) {
                    if Capabilities.documentReading {
                        YBAIChip(title: .txListEmptyScanReceipt, systemImage: "camera") {
                            router.requestAttachment(.camera)
                        }
                    }
                    YBAIChip(title: .txListEmptyTypeExample, systemImage: "sparkles") {
                        router.tab = .assistant
                    }
                }
            }
            .frame(maxWidth: .infinity)
            .padding(.horizontal, YBSpace.s4)
        }
        .background(Color.ybBg.ignoresSafeArea())
    }
}

#Preview("Liste") {
    NavigationStack { TransactionsView() }
        .environment(AppStore(mode: .demo))
        .environment(Router())
}

#Preview(String(localized: .authCodeFieldEmpty)) {
    let store = AppStore(mode: .demo)
    store.replaceViewForPreview { $0.transactions = [] }
    return NavigationStack { TransactionsView() }
        .environment(store)
        .environment(Router())
}
