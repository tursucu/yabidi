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
                YBEmptyState(systemImage: "questionmark.folder", title: .accountNotFoundTitle,
                             message: .accountNotFoundMessage)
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
                    Button(.commonEdit, systemImage: "pencil") { showEdit = true }
                    Button(.accountFixBalance) { ask(account.kind == .investment ? .updateValue : .fixBalance, account) }
                    Divider()
                    if account.isArchived {
                        Button(.accountUnarchive) { unarchive(account) }
                    } else {
                        Button(.accountArchive, role: .destructive) { confirmArchive = true }
                    }
                } label: {
                    Image(systemName: "ellipsis")
                }
                .accessibilityLabel(.accountMenuMoreA11y)
            }
        }
        .alert(Text(prompt?.title ?? ""), isPresented: promptBinding, presenting: prompt) { prompt in
            TextField(.accountPromptAmountPlaceholder, text: $amountText)
                .keyboardType(.decimalPad)
            Button(.commonCancel, role: .cancel) {}
            Button(.commonSave) { apply(prompt, to: account) }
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
                        Text(account.displayInstitution).font(.headline).foregroundStyle(.ybText)
                        Text(headerSubtitle(account)).font(.footnote).foregroundStyle(.ybTextSecondary)
                    }
                }
                Spacer(minLength: YBSpace.s3)
                if let time = headerTime(account) {
                    Text(Fmt.time(time))
                        .font(.footnote)
                        .monospacedDigit()
                        .foregroundStyle(.ybTextSecondary)
                        .accessibilityLabel(.accountHeaderLastUpdatedA11y(time: Fmt.time(time)))
                }
            }
            .accessibilityElement(children: .combine)

            VStack(alignment: .leading, spacing: 2) {
                YBAmount(value: account.balance, currency: account.currency, style: .large)
                if account.isLiability {
                    Text(.accountLiabilityCaption).font(.footnote).foregroundStyle(.ybTextSecondary)
                } else if account.kind == .investment, let pct = account.monthChangePercent {
                    changeLine(pct: pct, account: account)
                }
            }

            if account.kind == .bank, let lastFour = account.lastFour {
                let iban = acctShowsIBAN(account, store: store)
                HStack(spacing: YBSpace.s3) {
                    Text(acctMaskedAccountNumber(lastFour, iban: iban))
                        .font(.footnote)
                        .monospacedDigit()
                        .foregroundStyle(.ybTextSecondary)
                        .accessibilityLabel(iban ? .accountHeaderIbanA11y(lastFour: lastFour) : .accountHeaderLastFourA11y(lastFour: lastFour))
                    Spacer(minLength: YBSpace.s3)
                    // Tam IBAN tutulmuyor: kopyalama yalnızca örnek veride (örnek Türk IBAN'ı).
                    if store.mode == .demo && iban {
                        Button(.accountHeaderCopyIban) { copyIBAN(account) }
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
            Text(delta.map {
                String(localized: .accountChangeWithAmount(percentChange: sign + Fmt.percent(abs(pct), fraction: 1),
                                                           amountChange: store.money($0, sign: .always)))
            } ?? String(localized: .accountsChangeThisMonth(signedChange: sign + Fmt.percent(abs(pct), fraction: 1))))
                .monospacedDigit()
        }
        .font(.footnote)
        .foregroundStyle(pct >= 0 ? Color.ybPositive : Color.ybTextSecondary)
        .accessibilityElement(children: .combine)
    }

    private func headerSubtitle(_ account: Account) -> String {
        switch account.kind {
        case .bank: acctBankType(account) + " · " + account.currency
        case .cash: (account.displayNote ?? String(localized: .accountManualNote)) + " · " + account.currency
        case .investment: (account.displayNote ?? String(localized: .accountHeaderInvestmentFallback)) + " · " + account.currency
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
            Text(.accountValueHistoryTitle).font(.ybTitle3).foregroundStyle(.ybText).accessibilityAddTraits(.isHeader)
            AcctTrendChart(points: points, currency: currency, summary: valueSummary(points))
            SimulationNote(text: .accountTrackingOnlyNote)
        }
        .ybCard()
    }

    private func valueSummary(_ points: [AcctTrendPoint]) -> String {
        guard let first = points.first, let last = points.last else { return String(localized: .accountValueHistoryTitle) }
        let startValue = Fmt.money(first.value), endValue = Fmt.money(last.value)
        let startMonth = Fmt.monthName(first.month), endMonth = Fmt.monthName(last.month)
        return last.value >= first.value
            ? String(localized: .accountValueHistorySummaryRising(startValue: startValue, startMonth: startMonth, endValue: endValue,
                                                                  endMonth: endMonth))
            : String(localized: .accountValueHistorySummaryFalling(startValue: startValue, startMonth: startMonth, endValue: endValue,
                                                                   endMonth: endMonth))
    }

    // MARK: Bu ay

    /// Bu ayki giren (gelir + gelen transfer) ve çıkan (gider + giden transfer); sunucudan.
    private func monthCard(_ account: Account) -> some View {
        let stat = store.accountStat(account.id)
        let incoming = stat?.monthIn ?? 0
        let outgoing = stat?.monthOut ?? 0
        return VStack(alignment: .leading, spacing: YBSpace.s3) {
            Text(.commonThisMonth).font(.ybTitle3).foregroundStyle(.ybText).accessibilityAddTraits(.isHeader)
            HStack(alignment: .top, spacing: YBSpace.s3) {
                KVItem(label: .accountMonthMoneyIn, value: store.money(incoming, currency: account.currency, sign: .always),
                       valueColor: incoming > 0 ? .ybPositive : .ybText)
                // Çıkan tutar eksi işaretiyle gösterilir.
                KVItem(label: .accountMonthMoneyOut, value: store.money(-outgoing, currency: account.currency))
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
                actionButton(.accountUpdateBalance, systemImage: "square.and.pencil", kind: .primary) { ask(.updateBalance, account) }
                actionButton(.accountAddTransaction, systemImage: "plus", kind: .secondary) { addTransaction() }
            case .investment:
                actionButton(.accountUpdateValue, systemImage: "square.and.pencil", kind: .primary) { ask(.updateValue, account) }
                if Capabilities.documentReading {
                    actionButton(.accountUploadStatement, systemImage: "doc.text", kind: .secondary) { router.tab = .assistant }
                }
            default:
                actionButton(.accountAddTransaction, systemImage: "plus", kind: .secondary) { addTransaction() }
                if Capabilities.documentReading {
                    actionButton(.accountUploadStatement, systemImage: "doc.text", kind: .secondary) { router.tab = .assistant }
                }
            }
        }
    }

    private func actionButton(_ title: LocalizedStringResource, systemImage: String, kind: YBButtonKind,
                              action: @escaping () -> Void) -> some View {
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
        YBSectionHeader(title: .accountRecentTitle, actionTitle: related.isEmpty ? nil : .accountRecentSeeAll) { showAll(account) }
        if related.isEmpty {
            YBEmptyState(systemImage: "list.bullet.rectangle", title: .accountRecentEmptyTitle,
                         message: .accountRecentEmptyMessage)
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
            case .fixBalance: String(localized: .accountFixBalance)
            case .updateBalance: String(localized: .accountUpdateBalance)
            case .updateValue: String(localized: .accountUpdateValue)
            }
        }

        var message: String {
            switch self {
            case .fixBalance: String(localized: .accountPromptFixBalanceMessage)
            case .updateBalance: String(localized: .accountPromptUpdateBalanceMessage)
            case .updateValue: String(localized: .accountPromptUpdateValueMessage)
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
            router.showToast(.accountToastAmountUnreadable, systemImage: "exclamationmark.circle.fill")
            return
        }
        guard let original = store.account(account.id), original.balance != value else { return }
        let store = store
        let router = router
        Task {
            guard await router.perform({ try await store.perform(.adjustBalance(id: original.id, balance: value)) }) else { return }
            savedTick += 1
            router.showToast(kind == .updateValue ? String(localized: .accountToastValueUpdated) : String(localized: .accountToastBalanceUpdated), undo: router.undo {
                try await store.perform(.restoreAccount(original))
            })
        }
    }

    private func unarchive(_ account: Account) {
        let store = store
        let router = router
        Task {
            guard await router.perform({ try await store.perform(.setAccountArchived(id: account.id, archived: false)) }) else { return }
            router.showToast(.accountToastUnarchived)
        }
    }

    // MARK: IBAN, arşiv

    /// Yalnızca örnek veride: hesaba özgü örnek IBAN.
    private func copyIBAN(_ account: Account) {
        UIPasteboard.general.string = acctMockIBAN(for: account)
        router.showToast(.accountToastIbanCopied, systemImage: "doc.on.doc")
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
