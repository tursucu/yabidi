import SwiftUI

/// `YbTransactions`: günlere göre hareket listesi, arama alanı, filtre çipleri, kaydırma eylemleri ve bağlam menüsü.
/// Hiç hareket yokken `YbTransactionsEmpty`; filtre sonuç vermezse "Sonuç yok".
struct TransactionsView: View {
    @Environment(AppStore.self) private var store
    @Environment(Router.self) private var router
    @Environment(\.accessibilityReduceMotion) private var reduceMotion

    @State private var pendingDelete: Transaction?
    @State private var categoryTarget: Transaction?
    @State private var deleteFeedback = 0

    private var filter: TransactionFilter { router.transactionFilter }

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
        .navigationTitle("Hareketler")
        .navigationBarTitleDisplayMode(.large)
        .toolbar { toolbarContent }
        .alert("Hareket silinsin mi?", isPresented: deleteAlertShown, presenting: pendingDelete) { tx in
            Button("Vazgeç", role: .cancel) {}
            Button("Sil", role: .destructive) { delete(tx) }
        } message: { tx in
            Text(TxCopy.deleteMessage(tx, store: store))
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
                .accessibilityLabel("Tekrarlayan ödemeler")

                Button {
                    router.present(.filter)
                } label: {
                    Image(systemName: "line.3.horizontal.decrease")
                        .foregroundStyle(activeFilterCount > 0 ? Color.ybPrimary : Color.ybText)
                }
                .badge(activeFilterCount)
                .accessibilityLabel(activeFilterCount > 0 ? "Filtrele, \(activeFilterCount) filtre etkin" : "Filtrele")
            }
            ToolbarSpacer(.fixed, placement: .topBarTrailing)
        }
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

    // MARK: Liste

    private var list: some View {
        let filtered = store.transactions.filter { filter.matches($0) }
        let sections = store.daySections(filtered)
        return ScrollViewReader { proxy in
            List {
                controls
                    .listRowInsets(EdgeInsets(top: YBSpace.s2, leading: 0, bottom: 0, trailing: 0))
                    .listRowSeparator(.hidden)
                    .listRowBackground(Color.clear)

                if sections.isEmpty {
                    YBEmptyState(systemImage: "line.3.horizontal.decrease", title: "Sonuç yok",
                                 message: "Bu filtreyle eşleşen hareket bulunamadı.",
                                 actionTitle: "Filtreyi temizle") {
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
        }
    }

    private func row(_ tx: Transaction, position: YBListRowPosition) -> some View {
        Button {
            router.transactionsPath.append(Route.transactionDetail(tx.id))
        } label: {
            TransactionRow(transaction: tx, showTime: true)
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
            } label: {
                Label("Sil", systemImage: "trash")
            }
            .tint(.ybNegative)
        }
        .swipeActions(edge: .leading, allowsFullSwipe: true) {
            if tx.kind == .expense {
                Button {
                    categoryTarget = tx
                } label: {
                    Label("Kategori", systemImage: "square.grid.2x2")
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
            Label("Düzenle", systemImage: "pencil")
        }
        Button("Kopyala") { duplicate(tx) }
        Button(tx.isRecurring ? "Tekrarlayan kaldır" : "Tekrarlayan yap") { toggleRecurring(tx) }
        Divider()
        Button(role: .destructive) {
            pendingDelete = tx
        } label: {
            Label("Sil", systemImage: "trash")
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
                    kindChip(.all, title: "Tümü")
                    kindChip(.expense, title: "Gider")
                    kindChip(.income, title: "Gelir")
                    monthMenu
                    accountMenu
                    if !filter.isDefault {
                        YBChip(title: "Temizle", systemImage: "xmark") {
                            router.transactionFilter = TransactionFilter()
                        }
                        .accessibilityLabel("Filtreleri temizle")
                    }
                }
                .padding(.horizontal, YBSpace.s4)
            }
            .sensoryFeedback(.selection, trigger: filter.month)
            .sensoryFeedback(.selection, trigger: filter.accountIDs)
        }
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
        .accessibilityLabel("Ay: \(title)")
    }

    private var accountMenu: some View {
        let title = accountChipTitle
        return Menu {
            Button {
                router.transactionFilter.accountIDs = []
            } label: {
                if filter.accountIDs.isEmpty {
                    Label("Tüm hesaplar", systemImage: "checkmark")
                } else {
                    Text("Tüm hesaplar")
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
        .accessibilityLabel("Hesap: \(title)")
    }

    private var accountChipTitle: String {
        switch filter.accountIDs.count {
        case 0: return "Hesap"
        case 1: return store.accountName(filter.accountIDs.first)
        default: return "\(filter.accountIDs.count) hesap"
        }
    }

    // MARK: Eylemler

    private var deleteAlertShown: Binding<Bool> {
        Binding(get: { pendingDelete != nil }, set: { if !$0 { pendingDelete = nil } })
    }

    private func delete(_ tx: Transaction) {
        guard let removed = store.delete(tx.id) else { return }
        deleteFeedback += 1
        router.showToast("Silindi · \(removed.title)", undo: { store.restore(removed) })
    }

    private func changeCategory(of id: UUID, to category: Category) {
        guard let original = store.transaction(id), original.category != category else { return }
        var updated = original
        updated.category = category
        store.update(updated)
        store.highlightedTransactionID = id
        router.showToast("Kategori: \(category.title)", undo: { store.update(original) })
    }

    /// Bugünün tarihiyle kopya.
    private func duplicate(_ tx: Transaction) {
        let copy = Transaction(id: UUID(), title: tx.title, amount: tx.amount, kind: tx.kind, category: tx.category,
                               accountID: tx.accountID, toAccountID: tx.toAccountID, date: AppClock.now, note: tx.note,
                               currency: tx.currency, approxTRY: tx.approxTRY)
        store.add(copy)
        router.showToast("Kopyalandı · \(copy.title)", undo: { store.delete(copy.id) })
    }

    private func toggleRecurring(_ tx: Transaction) {
        let isOn = !tx.isRecurring
        let undo = TxRecurring.set(isOn, for: tx.id, in: store)
        router.showToast(isOn ? "Tekrarlayan yapıldı" : "Tekrarlayanlardan çıkarıldı", undo: undo)
    }
}

// MARK: - Parçalar

/// Gün başlığı: "Bugün" / "25 Eyl, Cuma" ve sağda günün net toplamı (artıysa `positive`).
private struct DayHeader: View {
    @Environment(AppStore.self) private var store
    let title: String
    let total: Decimal

    var body: some View {
        HStack(alignment: .firstTextBaseline, spacing: YBSpace.s3) {
            Text(title)
                .font(.headline)
                .foregroundStyle(.ybText)
            Spacer(minLength: YBSpace.s3)
            Text(store.money(total, sign: .always))
                .font(.subheadline)
                .monospacedDigit()
                .foregroundStyle(total > 0 ? Color.ybPositive : Color.ybTextSecondary)
        }
        .padding(.horizontal, YBSpace.s5)
        .padding(.top, YBSpace.s4)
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
            Text("Hareketlerde ara")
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
        .accessibilityLabel("Hareketlerde ara")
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
                    Text("Henüz hareket yok")
                        .font(.ybTitle3)
                        .foregroundStyle(.ybText)
                        .padding(.top, YBSpace.s1)
                    Text("İlk harcamanı ekle ya da ekstreni yükle; hareketleri kategorilere ben ayırırım.")
                        .font(.subheadline)
                        .foregroundStyle(.ybTextSecondary)
                        .multilineTextAlignment(.center)
                        .frame(maxWidth: 280)
                    HStack(spacing: YBSpace.s2) {
                        Button {
                            router.present(.addTransaction())
                        } label: {
                            Label("Hareket ekle", systemImage: "plus")
                        }
                        .buttonStyle(.yb(.primary, size: .compact))
                        Button("Ekstre yükle") { router.tab = .assistant }
                            .buttonStyle(.yb(.text, size: .compact))
                    }
                    .padding(.top, YBSpace.s1)
                }
                .padding(.top, 64)
                .padding(.bottom, YBSpace.s8)
                .padding(.horizontal, YBSpace.s6)

                YBFlowLayout(centered: true) {
                    YBAIChip(title: "Fiş fotoğrafı gönder", systemImage: "camera") {
                        router.presentFullScreen(.camera)
                    }
                    YBAIChip(title: "“Kahve 85 lira” yaz", systemImage: "sparkles") {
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
        .environment(AppStore())
        .environment(Router())
}

#Preview("Boş") {
    let store = AppStore()
    store.transactions = []
    return NavigationStack { TransactionsView() }
        .environment(store)
        .environment(Router())
}
