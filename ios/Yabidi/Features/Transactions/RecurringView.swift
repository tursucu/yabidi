import SwiftUI

/// `YbRecurring`: aylık sabit ödemeler (gelir hariç), zam içgörüsü, yaklaşan ve bu ay ödenenler.
/// "+" ve yaklaşan satırı, "Tekrarlayan" açık başlayan hareket ekleme sheet'ini açar.
struct RecurringView: View {
    @Environment(AppStore.self) private var store
    @Environment(Router.self) private var router
    @Environment(\.accessibilityReduceMotion) private var reduceMotion
    @SceneStorage("yb.tx.priceInsightDismissed") private var insightDismissed = false
    @State private var addRequest: AddRequest?

    init() {}

    /// Zamlı abonelikler için bilinen önceki fiyat (örnek veri; mağazada fiyat geçmişi tutulmuyor).
    private static let previousPrices: [String: (price: Decimal, headline: String)] = [
        "video aboneliği": (Decimal(19999) / 100, "Video aboneliğin zamlandı"),
    ]

    private var expenses: [RecurringPayment] { store.recurringExpenses }
    private var active: [RecurringPayment] { expenses.filter { !$0.isPaused } }

    private func paidTransaction(_ payment: RecurringPayment) -> Transaction? {
        TxRecurring.latestTransaction(for: payment, in: store.currentMonth, store: store)
    }

    private var paid: [(payment: RecurringPayment, tx: Transaction)] {
        active.compactMap { payment in paidTransaction(payment).map { (payment, $0) } }
    }

    private var upcoming: [RecurringPayment] {
        active.filter { paidTransaction($0) == nil }.sorted { $0.nextDate < $1.nextDate }
    }

    var body: some View {
        YBPage {
            summaryCard
            if let change = priceChange, !insightDismissed {
                insightCard(change)
                    .transition(.opacity)
            }
            if expenses.isEmpty {
                YBEmptyState(systemImage: "repeat", title: "Tekrarlayan ödeme yok",
                             message: "Kira, fatura ya da abonelik ekle; ödeme günü yaklaşınca hatırlatayım.",
                             actionTitle: "Tekrarlayan ekle") { addRequest = AddRequest(draft: TransactionDraft()) }
            }
            if !upcoming.isEmpty {
                YBSectionHeader(title: "Yaklaşan")
                YBList {
                    ForEach(upcoming) { payment in
                        Button {
                            addRequest = AddRequest(draft: TransactionDraft(title: payment.title, amount: payment.amount, kind: .expense,
                                                                            category: payment.category, accountID: payment.accountID))
                        } label: {
                            row(payment, paidTx: nil)
                        }
                        .buttonStyle(.ybRow)
                        .accessibilityHint("Ödemeyi kaydet")
                    }
                }
            }
            if !paid.isEmpty {
                YBSectionHeader(title: "Bu ay ödendi", trailing: store.money(paid.reduce(Decimal(0)) { $0 + $1.payment.amount }))
                YBList {
                    ForEach(paid, id: \.payment.id) { item in
                        NavigationLink(value: Route.transactionDetail(item.tx.id)) {
                            row(item.payment, paidTx: item.tx)
                        }
                        .buttonStyle(.ybRow)
                    }
                }
            }
            let paused = expenses.filter(\.isPaused)
            if !paused.isEmpty {
                YBSectionHeader(title: "Duraklatıldı")
                YBList {
                    ForEach(paused) { payment in
                        row(payment, paidTx: nil)
                    }
                }
            }
        }
        .navigationTitle("Tekrarlayanlar")
        .navigationBarTitleDisplayMode(.inline)
        .toolbar {
            ToolbarItem(placement: .topBarTrailing) {
                Button {
                    addRequest = AddRequest(draft: TransactionDraft())
                } label: {
                    Image(systemName: "plus")
                }
                .accessibilityLabel("Tekrarlayan ekle")
            }
        }
        .sheet(item: $addRequest) { request in
            AddTransactionView(draft: request.draft, startsRecurring: true)
                .environment(store)
                .environment(router)
        }
    }

    // MARK: Özet

    private var summaryCard: some View {
        VStack(alignment: .leading, spacing: 6) {
            Text("Aylık sabit ödemeler")
                .font(.subheadline)
                .foregroundStyle(.ybTextSecondary)
            Text(store.money(store.recurringMonthlyTotal))
                .ybAmountLarge(base: 36)
                .foregroundStyle(.ybText)
            Text(summaryLine)
                .font(.footnote)
                .foregroundStyle(.ybTextSecondary)
        }
        .ybCard(large: true)
        .accessibilityElement(children: .combine)
    }

    /// "Gelirinin %35’i · 7 ödeme"
    private var summaryLine: String {
        let count = "\(active.count) ödeme"
        guard store.monthIncome > 0 else { return count }
        let percent = Int((store.recurringMonthlyTotal / store.monthIncome * 100).doubleValue.rounded())
        return "Gelirinin " + Fmt.percent(Double(percent)) + TxTurkish.accusative(percent) + " · " + count
    }

    // MARK: Zam içgörüsü

    private struct PriceChange {
        let payment: RecurringPayment
        let oldPrice: Decimal
        let newPrice: Decimal
        let headline: String
        var difference: Decimal { newPrice - oldPrice }
    }

    private var priceChange: PriceChange? {
        for payment in active {
            guard let known = Self.previousPrices[TxRecurring.key(payment.title)] else { continue }
            let charged = paidTransaction(payment)?.amount ?? payment.amount
            if charged > known.price {
                return PriceChange(payment: payment, oldPrice: known.price, newPrice: charged, headline: known.headline)
            }
        }
        return nil
    }

    private func insightCard(_ change: PriceChange) -> some View {
        VStack(alignment: .leading, spacing: YBSpace.s3) {
            HStack(spacing: YBSpace.s2) {
                AssistantAvatar()
                Text(change.headline)
                    .font(.headline)
                    .foregroundStyle(.ybText)
                Spacer(minLength: YBSpace.s2)
                YBBadge(text: "Fark ettim", tone: .ai)
            }
            Text("Bu ay \(store.money(change.oldPrice)) yerine \(store.money(change.newPrice)) çekildi. Yıllık farkı \(store.money(change.difference * 12, decimals: false)) ediyor. Bir sonraki çekimden önce hatırlatayım mı?")
                .font(.callout)
                .foregroundStyle(.ybText)
                .fixedSize(horizontal: false, vertical: true)
            HStack(spacing: YBSpace.s2) {
                Button("Hatırlat") { remind(change) }
                    .buttonStyle(.yb(.primary, size: .compact))
                Button("Tamam") { hideInsight() }
                    .buttonStyle(.yb(.text, size: .compact))
            }
        }
        .padding(YBSpace.s4)
        .frame(maxWidth: .infinity, alignment: .leading)
        .background(.ybSurface, in: RoundedRectangle(cornerRadius: YBRadius.xl, style: .continuous))
        .overlay {
            RoundedRectangle(cornerRadius: YBRadius.xl, style: .continuous).strokeBorder(Color.ybBorder, lineWidth: 1)
        }
    }

    private func remind(_ change: PriceChange) {
        let day = AppClock.calendar.date(byAdding: .day, value: -1, to: change.payment.nextDate) ?? change.payment.nextDate
        hideInsight()
        router.showToast("Hatırlatma kuruldu · \(Fmt.dayMonth(day))", systemImage: "bell.fill")
    }

    private func hideInsight() {
        withAnimation(reduceMotion ? nil : .smooth(duration: 0.3)) { insightDismissed = true }
    }

    // MARK: Satır

    private func row(_ payment: RecurringPayment, paidTx: Transaction?) -> some View {
        let increase = paidTx.flatMap { tx -> Decimal? in
            guard let known = Self.previousPrices[TxRecurring.key(payment.title)], tx.amount > known.price else { return nil }
            return tx.amount - known.price
        }
        return YBRow(title: payment.title, titleColor: payment.isPaused ? .ybTextSecondary : .ybText) {
            YBCategoryBadge(category: payment.category)
        } subtitle: {
            HStack(spacing: 6) {
                Text(scheduleText(payment, paidTx: paidTx, showsAccount: increase == nil))
                if let increase {
                    YBBadge(text: store.money(increase, sign: .always), systemImage: "arrow.up.right", tone: .warning)
                }
            }
        } trailing: {
            VStack(alignment: .trailing, spacing: 2) {
                YBAmount(value: payment.amount)
                if paidTx == nil && !payment.isPaused {
                    dueBadge(payment.nextDate)
                }
            }
        }
        .accessibilityElement(children: .combine)
    }

    @ViewBuilder
    private func dueBadge(_ date: Date) -> some View {
        let days = AppClock.daysBetween(AppClock.today, date)
        switch days {
        case ..<0: YBBadge(text: "Gecikti", systemImage: "exclamationmark.circle.fill", tone: .negative)
        case 0: YBBadge(text: "Bugün", systemImage: "calendar", tone: .warning)
        case 1: YBBadge(text: "Yarın", systemImage: "calendar", tone: .warning)
        case 2...7: YBBadge(text: "\(days) gün", systemImage: "calendar", tone: .warning)
        default: YBBadge(text: Fmt.dayMonth(date), systemImage: "calendar", tone: .neutral)
        }
    }

    /// "Her ayın 5’i · Ziraat", "Değişken · 26 Eyl".
    private func scheduleText(_ payment: RecurringPayment, paidTx: Transaction?, showsAccount: Bool) -> String {
        if isVariable(payment), let paidTx {
            return "Değişken · " + Fmt.dayMonth(paidTx.date)
        }
        let schedule: String
        switch payment.frequency {
        case .monthly:
            let day = AppClock.calendar.component(.day, from: payment.nextDate)
            schedule = "Her ayın " + Fmt.day(payment.nextDate) + TxTurkish.accusative(day)
        case .weekly:
            schedule = "Her hafta · " + Fmt.weekday(payment.nextDate)
        case .yearly:
            schedule = "Her yıl · " + Fmt.dayMonth(payment.nextDate)
        }
        if payment.isPaused { return schedule + " · Duraklatıldı" }
        if showsAccount, let label = YBTransactionRow.accountLabel(store.account(payment.accountID)) {
            return schedule + " · " + label
        }
        return schedule
    }

    /// Tutarı her ay değişen faturalar (elektrik, doğalgaz, su).
    private func isVariable(_ payment: RecurringPayment) -> Bool {
        guard payment.category == .bills else { return false }
        let key = TxRecurring.key(payment.title)
        return key.hasPrefix("elektrik") || key.hasPrefix("doğalgaz") || key == "su" || key.hasPrefix("su ")
    }
}

private struct AddRequest: Identifiable {
    let id = UUID()
    var draft: TransactionDraft
}

#Preview {
    NavigationStack { RecurringView() }
        .environment(AppStore(mode: .demo))
        .environment(Router())
}
