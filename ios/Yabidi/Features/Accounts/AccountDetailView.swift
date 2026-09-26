import SwiftUI
import UIKit

/// `YbAccountDetail`: hesap kartı (bakiye, IBAN), bu ayın giren/çıkanı, hızlı eylemler ve son hareketler.
/// Nakitte bakiye elle güncellenir; yatırımda değer geçmişi grafiği ve "Değeri güncelle" vardır.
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
    private let sync = AcctSyncState.shared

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
            if account.kind == .investment {
                valueHistoryCard(account)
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
                    Button("Arşivle", role: .destructive) { confirmArchive = true }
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
        .confirmationDialog(Text("“\(account.name)” arşivlensin mi?"), isPresented: $confirmArchive, titleVisibility: .visible) {
            Button("Arşivle", role: .destructive) { archive(account) }
            Button("Vazgeç", role: .cancel) {}
        } message: {
            Text("Hesap listelerden kalkar; geçmiş hareketlerin silinmez.")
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
                AmountText(value: account.balance, currency: account.currency, style: .large)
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
        .ybCard(large: true)
    }

    private func changeLine(pct: Double, account: Account) -> some View {
        let delta = account.balance - monthStartValue(account)
        let sign = pct > 0 ? "+" : (pct < 0 ? Fmt.minus : "")
        return HStack(spacing: YBSpace.s1) {
            Image(systemName: pct >= 0 ? "arrow.up.right" : "arrow.down.right").font(.caption.weight(.bold))
            Text(sign + Fmt.percent(abs(pct), fraction: 1) + " · " + store.money(delta, sign: .always) + " bu ay")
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

    private func headerTime(_ account: Account) -> Date? {
        switch account.kind {
        case .bank, .creditCard, .loan: sync.lastSync
        case .investment: sync.valuationTime(for: account.id)
        case .cash, .person: nil
        }
    }

    // MARK: Yatırım değer geçmişi

    private func valueHistoryCard(_ account: Account) -> some View {
        VStack(alignment: .leading, spacing: YBSpace.s3) {
            Text("Değer geçmişi").font(.ybTitle3).foregroundStyle(.ybText).accessibilityAddTraits(.isHeader)
            if account.monthChangePercent != nil {
                let points = valuePoints(account)
                AcctTrendChart(points: points, currency: account.currency, summary: valueSummary(points))
            } else {
                Text("Değeri güncelledikçe geçmiş burada oluşur.")
                    .font(.subheadline)
                    .foregroundStyle(.ybTextSecondary)
            }
            SimulationNote(text: "Yalnızca takip içindir, tavsiye değildir.")
        }
        .ybCard()
    }

    /// Ay başı değeri: bu ayki değişimden (mağaza) geriye doğru.
    private func monthStartValue(_ account: Account) -> Decimal {
        guard let pct = account.monthChangePercent, pct > -100 else { return account.balance }
        return (account.balance / Decimal(1 + pct / 100)).rounded(2)
    }

    /// Hesap bazında değer geçmişi mağazada yok: son iki nokta mağazadan (ay başı ve güncel değer), önceki aylar
    /// örnek aylık getirilerle (Ağu, Tem, Haz, May) geriye doğru hesaplanır.
    private func valuePoints(_ account: Account) -> [AcctTrendPoint] {
        let illustrativeReturns: [Double] = [1.2, 2.1, -0.9, 1.8]
        var values: [Decimal] = [account.balance, monthStartValue(account)]
        for r in illustrativeReturns {
            values.append((values[values.count - 1] / Decimal(1 + r / 100)).rounded(2))
        }
        values.reverse()
        let first = AppClock.addMonths(-(values.count - 1), to: store.currentMonth)
        return values.enumerated().map { i, v in
            AcctTrendPoint(index: i, month: AppClock.addMonths(i, to: first), value: v)
        }
    }

    private func valueSummary(_ points: [AcctTrendPoint]) -> String {
        guard let first = points.first, let last = points.last else { return "Değer geçmişi" }
        let trend = last.value >= first.value ? "yükseliyor" : "düşüyor"
        return "Yatırım değeri, \(Fmt.monthName(first.month)) \(Fmt.money(first.value)) ile "
            + "\(Fmt.monthName(last.month)) \(Fmt.money(last.value)) arasında \(trend)."
    }

    // MARK: Bu ay

    /// Bu ayki giren (gelir + gelen transfer) ve çıkan (gider + giden transfer).
    private func monthFlow(_ account: Account) -> (incoming: Decimal, outgoing: Decimal) {
        store.transactions(in: store.currentMonth).reduce((Decimal(0), Decimal(0))) { acc, tx in
            var (i, o) = acc
            switch tx.kind {
            case .income: if tx.accountID == account.id { i += tx.amount }
            case .expense: if tx.accountID == account.id { o += tx.amount }
            case .transfer:
                if tx.toAccountID == account.id { i += tx.amount }
                if tx.accountID == account.id { o += tx.amount }
            }
            return (i, o)
        }
    }

    private func monthCard(_ account: Account) -> some View {
        let flow = monthFlow(account)
        return VStack(alignment: .leading, spacing: YBSpace.s3) {
            Text("Bu ay").font(.ybTitle3).foregroundStyle(.ybText).accessibilityAddTraits(.isHeader)
            HStack(alignment: .top, spacing: YBSpace.s3) {
                KVItem(label: "Giren", value: store.money(flow.incoming, currency: account.currency, sign: .always),
                       valueColor: flow.incoming > 0 ? .ybPositive : .ybText)
                KVItem(label: "Çıkan", value: store.money(-flow.outgoing, currency: account.currency))
            }
        }
        .ybCard()
    }

    // MARK: Eylemler

    @ViewBuilder
    private func actions(_ account: Account) -> some View {
        // Erişilebilirlik boyutlarında butonlar alt alta geçer.
        let layout = typeSize.isAccessibilitySize
            ? AnyLayout(VStackLayout(spacing: YBSpace.s3))
            : AnyLayout(HStackLayout(spacing: YBSpace.s3))
        layout {
            switch account.kind {
            case .cash:
                actionButton("Bakiyeyi güncelle", systemImage: "square.and.pencil", kind: .primary) { ask(.updateBalance, account) }
                actionButton("Hareket ekle", systemImage: "plus", kind: .secondary) { addTransaction() }
            case .investment:
                actionButton("Değeri güncelle", systemImage: "square.and.pencil", kind: .primary) { ask(.updateValue, account) }
                actionButton("Döküm yükle", systemImage: "doc.text", kind: .secondary) { router.tab = .assistant }
            default:
                actionButton("Hareket ekle", systemImage: "plus", kind: .secondary) { addTransaction() }
                actionButton("Döküm yükle", systemImage: "doc.text", kind: .secondary) { router.tab = .assistant }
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
                        TransactionRow(transaction: tx, showDate: true, perspectiveAccountID: account.id)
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

    private func apply(_ kind: AmountPrompt, to account: Account) {
        guard let value = acctParseAmount(amountText), value >= 0 else {
            router.showToast("Tutar okunamadı, tekrar dene", systemImage: "exclamationmark.circle.fill")
            return
        }
        guard var updated = store.account(account.id), updated.balance != value else { return }
        let old = (balance: updated.balance, pct: updated.monthChangePercent)
        if kind == .updateValue {
            let base = monthStartValue(updated)
            if base > 0 { updated.monthChangePercent = ((value / base) - 1).doubleValue * 100 }
            sync.valuedAt[account.id] = AppClock.now
        }
        updated.balance = value
        store.updateAccount(updated)
        savedTick += 1
        router.showToast(kind == .updateValue ? "Değer güncellendi" : "Bakiye güncellendi") { [store] in
            guard var current = store.account(account.id) else { return }
            current.balance = old.balance
            current.monthChangePercent = old.pct
            store.updateAccount(current)
        }
    }

    // MARK: IBAN, arşiv

    private func copyIBAN(_ account: Account) {
        UIPasteboard.general.string = acctMockIBAN(for: account)
        router.showToast("IBAN kopyalandı", systemImage: "doc.on.doc")
    }

    /// Hesap listelerden kalkar (hareketleri durur); "Geri al" aynı yere geri koyar.
    private func archive(_ account: Account) {
        guard let index = store.accounts.firstIndex(where: { $0.id == account.id }) else { return }
        let removed = store.accounts[index]
        cached = removed
        archivedTick += 1
        store.accounts.remove(at: index)
        dismiss()
        router.showToast("Hesap arşivlendi") { [store] in
            guard store.account(removed.id) == nil else { return }
            store.accounts.insert(removed, at: min(index, store.accounts.count))
        }
    }
}

#Preview {
    NavigationStack {
        AccountDetailView(accountID: MockData.ID.maas)
    }
    .environment(AppStore())
    .environment(Router())
}
