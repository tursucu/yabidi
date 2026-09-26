import SwiftUI
import UIKit

/// `YbAccountDetail`: hesap kartı (bakiye, IBAN), bu ayın giren/çıkanı, hızlı eylemler ve son hareketler.
/// Nakitte bakiye elle güncellenir; yatırımda "Değeri güncelle" vardır. Rakamlar sunucudan (`accountStats`); değer
/// geçmişi sunucuda tutulmadığı için grafiği yalnızca örnek veride (tasarımdaki hazır değerler) görünür.
struct AccountDetailView: View {
    let accountID: UUID

    @Environment(AppStore.self) private var store
    @Environment(Router.self) private var router
    @Environment(\.dismiss) private var dismiss
    @Environment(\.dynamicTypeSize) private var typeSize
    /// Arşivlenince pop animasyonu bitene kadar son görünen hâl.
    @State private var cached: Account?
    @State private var prompt: AmountPrompt?
    @State private var amountText = ""
    @State private var showEdit = false
    @State private var confirmArchive = false
    @State private var savedTick = 0
    @State private var archivedTick = 0

    var body: some View {
        Group {
            if let account = store.account(accountID) ?? cached {
                content(account)
            } else {
                YBEmptyState(systemImage: "questionmark.folder", title: "Hesap bulunamadı",
                             message: "Bu hesap arşivlenmiş ya da silinmiş olabilir.")
                    .frame(maxWidth: .infinity, maxHeight: .infinity)
                    .background(Color.ybBg.ignoresSafeArea())
            }
        }
        .onAppear { if let a = store.account(accountID) { cached = a } }
        .onChange(of: store.account(accountID)) { _, new in if let new { cached = new } }
    }

    // MARK: İçerik

    private func content(_ account: Account) -> some View {
        YBPage {
            headerCard(account)
            if account.kind == .investment, let points = AcctDemoValueHistory.points(for: account, in: store) {
                valueHistoryCard(points, currency: account.currency)
            }
            monthCard(account)
            actions(account)
            recentSection(account)
        }
        .navigationTitle(account.name)
        .navigationBarTitleDisplayMode(.inline)
        .toolbar {
            ToolbarItem(placement: .topBarTrailing) {
                Menu {
                    Button("Düzenle", systemImage: "pencil") { showEdit = true }
                    Button("Bakiyeyi düzelt") { ask(account.kind == .investment ? .updateValue : .fixBalance, account) }
                    Divider()
                    if account.isArchived {
                        Button("Arşivden çıkar") { unarchive(account) }
                    } else {
                        Button("Arşivle", role: .destructive) { confirmArchive = true }
                    }
                } label: {
                    Image(systemName: "ellipsis")
                }
                .accessibilityLabel("Daha fazla")
            }
        }
        .alert(Text(prompt?.title ?? ""), isPresented: promptBinding, presenting: prompt) { prompt in
            TextField("Tutar", text: $amountText)
                .keyboardType(.decimalPad)
            Button("Vazgeç", role: .cancel) {}
            Button("Kaydet") { apply(prompt, to: account) }
        } message: { prompt in
            Text(prompt.message)
        }
        .acctArchiveDialog(account, isPresented: $confirmArchive, store: store, router: router) {
            archivedTick += 1
            dismiss()
        }
        .sheet(isPresented: $showEdit) {
            AcctEditAccountSheet(account: account)
                .environment(store)
                .environment(router)
        }
        .sensoryFeedback(.success, trigger: savedTick)
        .sensoryFeedback(.warning, trigger: archivedTick)
    }

    // MARK: Hesap kartı

    private func headerCard(_ account: Account) -> some View {
        VStack(alignment: .leading, spacing: 10) {
            HStack(spacing: YBSpace.s3) {
                HStack(spacing: 10) {
                    IconTile(systemImage: account.kind.symbol)
                    VStack(alignment: .leading, spacing: 2) {
                        Text(account.institution).font(.headline).foregroundStyle(.ybText)
                        Text(headerSubtitle(account)).font(.footnote).foregroundStyle(.ybTextSecondary)
                    }
                }
                Spacer(minLength: YBSpace.s3)
                if let time = headerTime(account) {
                    Text(Fmt.time(time))
                        .font(.footnote)
                        .monospacedDigit()
                        .foregroundStyle(.ybTextSecondary)
                        .accessibilityLabel("Son güncelleme " + Fmt.time(time))
                }
            }
            .accessibilityElement(children: .combine)

            VStack(alignment: .leading, spacing: 2) {
                YBAmount(value: account.balance, currency: account.currency, style: .large)
                if account.isLiability {
                    Text("borç").font(.footnote).foregroundStyle(.ybTextSecondary)
                } else if account.kind == .investment, let pct = account.monthChangePercent {
                    changeLine(pct: pct, account: account)
                }
            }

            if account.kind == .bank, let lastFour = account.lastFour {
                HStack(spacing: YBSpace.s3) {
                    Text(acctMaskedIBAN(lastFour))
                        .font(.footnote)
                        .monospacedDigit()
                        .foregroundStyle(.ybTextSecondary)
                        .accessibilityLabel("IBAN, son dört hane " + lastFour)
                    Spacer(minLength: YBSpace.s3)
                    // Tam IBAN tutulmuyor: kopyalama yalnızca örnek veride (örnek IBAN).
                    if store.mode == .demo {
                        Button("IBAN’ı kopyala") { copyIBAN(account) }
                            .font(.footnote.weight(.semibold))
                            .foregroundStyle(.ybPrimary)
                            // Dokunma alanı 44 pt; yerleşim yüksekliği değişmez.
                            .padding(.vertical, 12)
                            .contentShape(Rectangle())
                            .padding(.vertical, -12)
                    }
                }
            }
        }
        .ybCard(large: true)
    }

    /// Bu ayki değişim: yüzde hesabın kaydında, tutar sunucudan (bakiye − ay başı değeri).
    private func changeLine(pct: Double, account: Account) -> some View {
        let sign = pct > 0 ? "+" : (pct < 0 ? Fmt.minus : "")
        let delta = store.accountStat(account.id)?.monthChange
        return HStack(spacing: YBSpace.s1) {
            Image(systemName: pct >= 0 ? "arrow.up.right" : "arrow.down.right").font(.caption.weight(.bold))
            Text(sign + Fmt.percent(abs(pct), fraction: 1)
                 + (delta.map { " · " + store.money($0, sign: .always) } ?? "") + " bu ay")
                .monospacedDigit()
        }
        .font(.footnote)
        .foregroundStyle(pct >= 0 ? Color.ybPositive : Color.ybTextSecondary)
        .accessibilityElement(children: .combine)
    }

    private func headerSubtitle(_ account: Account) -> String {
        switch account.kind {
        case .bank: acctBankType(account) + " · " + account.currency
        case .cash: (account.note ?? "Elle güncelleniyor") + " · " + account.currency
        case .investment: (account.note ?? "Yatırım") + " · " + account.currency
        default: account.kind.title + " · " + account.currency
        }
    }

    /// Son eşitleme saati yalnızca örnek veride (banka bağlantısı henüz yok).
    private func headerTime(_ account: Account) -> Date? {
        switch account.kind {
        case .bank, .creditCard, .loan, .investment: acctSyncTime(store)
        case .cash, .person: nil
        }
    }

    // MARK: Yatırım değer geçmişi (örnek veri)

    private func valueHistoryCard(_ points: [AcctTrendPoint], currency: String) -> some View {
        VStack(alignment: .leading, spacing: YBSpace.s3) {
            Text("Değer geçmişi").font(.ybTitle3).foregroundStyle(.ybText).accessibilityAddTraits(.isHeader)
            AcctTrendChart(points: points, currency: currency, summary: valueSummary(points))
            SimulationNote(text: "Yalnızca takip içindir, tavsiye değildir.")
        }
        .ybCard()
    }

    private func valueSummary(_ points: [AcctTrendPoint]) -> String {
        guard let first = points.first, let last = points.last else { return "Değer geçmişi" }
        let trend = last.value >= first.value ? "yükseliyor" : "düşüyor"
        return "Yatırım değeri, \(Fmt.monthName(first.month)) \(Fmt.money(first.value)) ile "
            + "\(Fmt.monthName(last.month)) \(Fmt.money(last.value)) arasında \(trend)."
    }

    // MARK: Bu ay

    /// Bu ayki giren (gelir + gelen transfer) ve çıkan (gider + giden transfer); sunucudan.
    private func monthCard(_ account: Account) -> some View {
        let stat = store.accountStat(account.id)
        let incoming = stat?.monthIn ?? 0
        let outgoing = stat?.monthOut ?? 0
        return VStack(alignment: .leading, spacing: YBSpace.s3) {
            Text("Bu ay").font(.ybTitle3).foregroundStyle(.ybText).accessibilityAddTraits(.isHeader)
            HStack(alignment: .top, spacing: YBSpace.s3) {
                KVItem(label: "Giren", value: store.money(incoming, currency: account.currency, sign: .always),
                       valueColor: incoming > 0 ? .ybPositive : .ybText)
                // Çıkan tutar eksi işaretiyle gösterilir.
                KVItem(label: "Çıkan", value: store.money(-outgoing, currency: account.currency))
            }
        }
        .ybCard()
    }

    // MARK: Eylemler

    @ViewBuilder
    private func actions(_ account: Account) -> some View {
        // Etiketler yan yana tek satıra sığmazsa (uzun çeviri, büyük yazı) butonlar alt alta geçer.
        YBButtonRow {
            switch account.kind {
            case .cash:
                actionButton("Bakiyeyi güncelle", systemImage: "square.and.pencil", kind: .primary) { ask(.updateBalance, account) }
                actionButton("Hareket ekle", systemImage: "plus", kind: .secondary) { addTransaction() }
            case .investment:
                actionButton("Değeri güncelle", systemImage: "square.and.pencil", kind: .primary) { ask(.updateValue, account) }
                if Capabilities.documentReading {
                    actionButton("Döküm yükle", systemImage: "doc.text", kind: .secondary) { router.tab = .assistant }
                }
            default:
                actionButton("Hareket ekle", systemImage: "plus", kind: .secondary) { addTransaction() }
                if Capabilities.documentReading {
                    actionButton("Döküm yükle", systemImage: "doc.text", kind: .secondary) { router.tab = .assistant }
                }
            }
        }
    }

    private func actionButton(_ title: String, systemImage: String, kind: YBButtonKind, action: @escaping () -> Void) -> some View {
        Button(action: action) {
            Label(title, systemImage: systemImage)
                .frame(maxWidth: .infinity)
        }
        .buttonStyle(.yb(kind))
    }

    private func addTransaction() {
        router.present(.addTransaction(draft: TransactionDraft(accountID: accountID)))
    }

    // MARK: Son hareketler

    @ViewBuilder
    private func recentSection(_ account: Account) -> some View {
        let related = store.transactions
            .filter { $0.accountID == account.id || $0.toAccountID == account.id }
            .sorted { $0.date > $1.date }
        YBSectionHeader(title: "Son hareketler", actionTitle: related.isEmpty ? nil : "Tümü") { showAll(account) }
        if related.isEmpty {
            YBEmptyState(systemImage: "list.bullet.rectangle", title: "Henüz hareket yok",
                         message: "Bu hesaba ilk hareketi ekle ya da dökümünü yükle.")
                .ybCard(padding: 0)
        } else {
            YBList {
                ForEach(related.prefix(5)) { tx in
                    NavigationLink(value: Route.transactionDetail(tx.id)) {
                        YBTransactionRow(transaction: tx, showDate: true, perspectiveAccountID: account.id)
                    }
                    .buttonStyle(.ybRow)
                }
            }
        }
    }

    /// "Tümü": Hareketler sekmesi bu hesaba süzülmüş açılır.
    private func showAll(_ account: Account) {
        var filter = TransactionFilter()
        filter.accountIDs = [account.id]
        router.transactionFilter = filter
        router.transactionsPath = NavigationPath()
        router.tab = .transactions
    }

    // MARK: Bakiye / değer güncelleme

    private enum AmountPrompt: Identifiable {
        case fixBalance, updateBalance, updateValue
        var id: Self { self }

        var title: String {
            switch self {
            case .fixBalance: "Bakiyeyi düzelt"
            case .updateBalance: "Bakiyeyi güncelle"
            case .updateValue: "Değeri güncelle"
            }
        }

        var message: String {
            switch self {
            case .fixBalance: "Hesaptaki güncel bakiyeyi yaz. Aradaki fark hareket olarak eklenmez."
            case .updateBalance: "Cüzdanındaki güncel tutarı yaz."
            case .updateValue: "Yatırımının bugünkü toplam değerini yaz."
            }
        }
    }

    private var promptBinding: Binding<Bool> {
        Binding(get: { prompt != nil }, set: { if !$0 { prompt = nil } })
    }

    private func ask(_ kind: AmountPrompt, _ account: Account) {
        amountText = acctAmountFieldText(account.balance)
        prompt = kind
    }

    /// Bakiye ya da değer sunucuda güncellenir (fark hareket olarak eklenmez; yatırımda bu ayki değişimi sunucu yeniden
    /// hesaplar). "Geri al" hesabın önceki kaydını geri koyar.
    private func apply(_ kind: AmountPrompt, to account: Account) {
        guard let value = acctParseAmount(amountText), value >= 0 else {
            router.showToast("Tutar okunamadı, tekrar dene", systemImage: "exclamationmark.circle.fill")
            return
        }
        guard let original = store.account(account.id), original.balance != value else { return }
        let store = store
        let router = router
        Task {
            guard await router.perform({ try await store.perform(.adjustBalance(id: original.id, balance: value)) }) else { return }
            savedTick += 1
            router.showToast(kind == .updateValue ? "Değer güncellendi" : "Bakiye güncellendi", undo: router.undo {
                try await store.perform(.restoreAccount(original))
            })
        }
    }

    private func unarchive(_ account: Account) {
        let store = store
        let router = router
        Task {
            guard await router.perform({ try await store.perform(.setAccountArchived(id: account.id, archived: false)) }) else { return }
            router.showToast("Arşivden çıkarıldı")
        }
    }

    // MARK: IBAN, arşiv

    /// Yalnızca örnek veride: hesaba özgü örnek IBAN.
    private func copyIBAN(_ account: Account) {
        UIPasteboard.general.string = acctMockIBAN(for: account)
        router.showToast("IBAN kopyalandı", systemImage: "doc.on.doc")
    }

    /// Hesap listelerden kalkar (hareketleri durur); "Geri al" aynı yere geri koyar.
}

#Preview {
    NavigationStack {
        AccountDetailView(accountID: MockData.ID.maas)
    }
    .environment(AppStore(mode: .demo))
    .environment(Router())
}
