import SwiftUI

/// `YbTxDetail`: hareket detayı. Kategori değiştirme, hesaba gitme, fiş kartı, bölme, tekrarlayan yapma,
/// aynı yerdeki diğer hareketler ve silme (`YbDeleteConfirm` onayı, geri alınabilir).
struct TransactionDetailView: View {
    let transactionID: UUID

    @Environment(AppStore.self) private var store
    @Environment(Router.self) private var router
    @Environment(\.dismiss) private var dismiss

    /// Silinirken geri dönüş animasyonu boyunca gösterilen kopya.
    @State private var snapshot: Transaction?
    @State private var isDeleting = false
    @State private var confirmDelete = false
    @State private var showCategorySheet = false
    @State private var deleteFeedback = 0

    init(transactionID: UUID) {
        self.transactionID = transactionID
    }

    private var transaction: Transaction? {
        if let tx = store.transaction(transactionID) { return tx }
        return isDeleting ? snapshot : nil
    }

    var body: some View {
        Group {
            if let tx = transaction {
                content(tx)
            } else {
                YBEmptyState(systemImage: "doc.text.magnifyingglass", title: "Hareket bulunamadı",
                             message: "Bu hareket silinmiş olabilir.", actionTitle: "Geri dön") { dismiss() }
                    .frame(maxWidth: .infinity, maxHeight: .infinity)
                    .background(Color.ybBg.ignoresSafeArea())
            }
        }
        .navigationTitle("Hareket")
        .navigationBarTitleDisplayMode(.inline)
        .toolbar {
            if transaction != nil && !isDeleting {
                ToolbarItem(placement: .topBarTrailing) {
                    Button("Düzenle") {
                        router.present(.addTransaction(editing: transactionID))
                    }
                }
            }
        }
        .ybConfirmDialog(Text("Hareket silinsin mi?"), isPresented: $confirmDelete,
                         message: Text(verbatim: transaction.map { TxCopy.deleteMessage($0, store: store) } ?? ""),
                         confirmTitle: "Sil", systemImage: "trash") {
            if let tx = transaction { delete(tx) }
        }
        .sheet(isPresented: $showCategorySheet) {
            if let tx = transaction {
                TxCategorySheet(selected: tx.category,
                                suggestion: tx.source == .receipt ? tx.category : nil,
                                suggestionReason: tx.source == .receipt ? "Fişteki ürünlere göre" : nil) { category in
                    changeCategory(to: category)
                }
            }
        }
        .sensoryFeedback(.warning, trigger: deleteFeedback)
    }

    private func content(_ tx: Transaction) -> some View {
        YBPage {
            hero(tx)
            if tx.needsReview {
                YBBanner(tone: .warning, text: "Bu hareket kontrol bekliyor. Bilgiler doğruysa onayla.",
                         actionTitle: "Doğru, onayla") { markReviewed(tx) }
            }
            infoList(tx)
            if tx.source == .receipt || tx.receiptMatched {
                receiptCard(tx)
            }
            actionsList(tx)
            YBList {
                Button {
                    confirmDelete = true
                } label: {
                    Text("Hareketi sil")
                        .font(.body)
                        .foregroundStyle(.ybNegative)
                        .ybBusy(isDeleting, tint: .ybNegative)
                        .frame(maxWidth: .infinity, minHeight: 52)
                        .contentShape(Rectangle())
                }
                .buttonStyle(.ybRow)
                .disabled(isDeleting)
            }
        }
    }

    // MARK: Üst bölüm

    private func hero(_ tx: Transaction) -> some View {
        VStack(spacing: 6) {
            TxTransactionBadge(transaction: tx, large: true)
            Text(tx.title)
                .font(.headline)
                .foregroundStyle(.ybText)
                .multilineTextAlignment(.center)
                .padding(.top, 6)
            YBAmount(value: tx.kind == .expense ? -tx.amount : tx.amount,
                     currency: tx.currency,
                     sign: tx.kind == .transfer ? .never : .always,
                     style: .large,
                     colorPositive: tx.kind == .income)
            if tx.currency != "TRY", let approx = tx.approxTRY {
                Text("≈ \(store.money(approx))")
                    .font(.footnote)
                    .foregroundStyle(.ybTextSecondary)
            }
            Text(Fmt.dayMonthYear(tx.date) + ", " + Fmt.time(tx.date))
                .font(.subheadline)
                .monospacedDigit()
                .foregroundStyle(.ybTextSecondary)
            let badges = badges(for: tx)
            if !badges.isEmpty {
                YBFlowLayout(spacing: 6, lineSpacing: 6, centered: true) {
                    ForEach(badges, id: \.text) { badge in
                        YBBadge(text: badge.text, systemImage: badge.symbol, tone: badge.tone)
                    }
                }
                .padding(.top, YBSpace.s1)
            }
        }
        .frame(maxWidth: .infinity)
        .padding(.top, YBSpace.s2)
        .padding(.bottom, YBSpace.s1)
        .accessibilityElement(children: .combine)
    }

    private struct BadgeInfo {
        let text: String
        let symbol: String?
        let tone: YBBadgeTone
    }

    private func badges(for tx: Transaction) -> [BadgeInfo] {
        var list: [BadgeInfo] = []
        switch tx.source {
        case .receipt:
            list.append(BadgeInfo(text: "Fişten", symbol: "doc.text", tone: .neutral))
            list.append(BadgeInfo(text: "AI ile eklendi", symbol: "sparkles", tone: .ai))
        case .statement:
            list.append(BadgeInfo(text: "Ekstreden", symbol: "doc.text", tone: .neutral))
        case .ai:
            list.append(BadgeInfo(text: "AI ile eklendi", symbol: "sparkles", tone: .ai))
        case .manual:
            break
        }
        if tx.needsReview { list.append(BadgeInfo(text: "Kontrol et", symbol: "exclamationmark.circle.fill", tone: .warning)) }
        if tx.isRecurring { list.append(BadgeInfo(text: "Tekrarlayan", symbol: "repeat", tone: .neutral)) }
        if let installment = tx.installmentText { list.append(BadgeInfo(text: installment, symbol: nil, tone: .neutral)) }
        return list
    }

    // MARK: Bilgi satırları

    private func infoList(_ tx: Transaction) -> some View {
        YBList(separatorInset: YBSpace.s4) {
            switch tx.kind {
            case .expense:
                Button {
                    showCategorySheet = true
                } label: {
                    DetailRow(title: "Kategori") {
                        YBCategoryBadge(category: tx.category)
                        Text(tx.category.title)
                        YBChevron()
                    }
                }
                .buttonStyle(.ybRow)
                accountRow(title: "Hesap", accountID: tx.accountID)
            case .income:
                DetailRow(title: "Kategori") {
                    YBIconBadge(systemImage: "arrow.down.left", fg: .ybPositive, bg: .ybPositiveSoft)
                    Text("Gelir")
                }
                accountRow(title: "Hesap", accountID: tx.accountID)
            case .transfer:
                accountRow(title: "Nereden", accountID: tx.accountID)
                accountRow(title: "Nereye", accountID: tx.toAccountID)
            }
            DetailRow(title: "Tarih") {
                Text(Fmt.dayMonthYear(tx.date)).monospacedDigit()
            }
            if tx.installmentTotal != nil || store.account(tx.accountID)?.kind == .creditCard {
                DetailRow(title: "Taksit") {
                    if let current = tx.installmentCurrent, let total = tx.installmentTotal {
                        Text("\(current)/\(total)").monospacedDigit()
                    } else {
                        Text("Tek çekim")
                    }
                }
            }
            if let note = tx.note, !note.isEmpty {
                DetailRow(title: "Not") {
                    Text(note).lineLimit(3)
                }
            }
        }
    }

    @ViewBuilder
    private func accountRow(title: LocalizedStringKey, accountID: UUID?) -> some View {
        if let account = store.account(accountID) {
            NavigationLink(value: Route.accountDetail(account.id)) {
                DetailRow(title: title) {
                    Text(account.name)
                    YBChevron()
                }
            }
            .buttonStyle(.ybRow)
        } else {
            DetailRow(title: title) { Text("—") }
        }
    }

    // MARK: Fiş

    private func receiptCard(_ tx: Transaction) -> some View {
        Button {
            router.tab = .assistant
        } label: {
            HStack(spacing: YBSpace.s3) {
                IconTile(systemImage: "doc.text", primary: true)
                VStack(alignment: .leading, spacing: 2) {
                    // Kalem sayısı fişi okuyan asistandan gelir; bugün yalnızca örnek fişte var.
                    Text(store.mode == .demo ? "Fiş · 12 kalem" : "Fiş")
                        .font(.headline)
                        .foregroundStyle(.ybText)
                    Text(tx.receiptMatched ? "Asistan okudu, tutar eşleşti" : "Asistan okudu")
                        .font(.footnote)
                        .foregroundStyle(.ybTextSecondary)
                }
                .frame(maxWidth: .infinity, alignment: .leading)
                if tx.receiptMatched {
                    YBBadge(text: "Eşleşti", systemImage: "checkmark.circle", tone: .positive)
                }
            }
            .padding(YBSpace.s4)
            .frame(maxWidth: .infinity, alignment: .leading)
        }
        .buttonStyle(.ybPressable(radius: YBRadius.lg))
        .ybCard(padding: 0)
        .accessibilityElement(children: .combine)
        .accessibilityHint("Asistanda fişi aç")
    }

    // MARK: Eylemler

    private func actionsList(_ tx: Transaction) -> some View {
        YBList(separatorInset: YBSpace.s4) {
            if tx.kind == .expense {
                Button {
                    router.present(.split(tx.id))
                } label: {
                    linkRow("Hareketi böl")
                }
                .buttonStyle(.ybRow)
            }
            Button {
                toggleRecurring(tx)
            } label: {
                linkRow(tx.isRecurring ? "Tekrarlayan kaldır" : "Tekrarlayan yap")
            }
            .buttonStyle(.ybRow)
            Button {
                TxSearchSeed.pending = tx.title
                router.txPush(.search)
            } label: {
                linkRow(tx.title + TxTurkish.locativeKi(tx.title) + " diğer hareketler", chevron: true)
            }
            .buttonStyle(.ybRow)
        }
    }

    /// Bağlantı renginde eylem satırı.
    private func linkRow(_ title: String, chevron: Bool = false) -> some View {
        YBSettingsRow(title: Text(verbatim: title), titleColor: .ybPrimary, accessory: chevron ? .chevron : .none)
    }

    private func toggleRecurring(_ tx: Transaction) {
        let store = store
        let router = router
        Task { await TxRecurring.set(!tx.isRecurring, for: tx, store: store, router: router) }
    }

    private func changeCategory(to category: Category) {
        guard let original = store.transaction(transactionID), original.category != category else { return }
        let store = store
        Task {
            guard await router.perform({ try await store.perform(.setTransactionCategory(id: original.id, category: category)) })
            else { return }
            router.showToast("Kategori: \(category.title)", undo: router.undo { try await store.perform(.restoreTransaction(original)) })
        }
    }

    private func markReviewed(_ tx: Transaction) {
        let store = store
        Task {
            guard await router.perform({ try await store.perform(.markTransactionReviewed(tx.id)) }) else { return }
            router.showToast("Onaylandı", undo: router.undo { try await store.perform(.restoreTransaction(tx)) })
        }
    }

    /// Silme sunucuda yapılır; bu sırada ekran silinen hareketi göstermeye devam eder, başarılıysa geri dönülür.
    private func delete(_ tx: Transaction) {
        snapshot = tx
        isDeleting = true
        let store = store
        Task {
            guard await router.perform({ try await store.perform(.deleteTransaction(tx.id)) }) else {
                isDeleting = false
                return
            }
            deleteFeedback += 1
            dismiss()
            router.showToast("Silindi · \(tx.title)", undo: router.undo { try await store.perform(.restoreTransaction(tx)) })
        }
    }
}

// MARK: - Satırlar

/// `yb-row` anahtar-değer satırı: solda başlık, sağda ikincil renkte değer.
private struct DetailRow<Value: View>: View {
    let title: LocalizedStringKey
    @ViewBuilder var value: Value

    var body: some View {
        HStack(spacing: YBSpace.s3) {
            Text(title)
                .font(.body)
                .foregroundStyle(.ybText)
            Spacer(minLength: YBSpace.s3)
            HStack(spacing: YBSpace.s1) { value }
                .font(.body)
                .foregroundStyle(.ybTextSecondary)
                .multilineTextAlignment(.trailing)
        }
        .padding(.horizontal, YBSpace.s4)
        .padding(.vertical, 10)
        .frame(minHeight: 52)
        .contentShape(Rectangle())
        .accessibilityElement(children: .combine)
    }
}

#Preview {
    NavigationStack {
        TransactionDetailView(transactionID: MockData.ID.mahalleMarketToday)
    }
    .environment(AppStore(mode: .demo))
    .environment(Router())
}
