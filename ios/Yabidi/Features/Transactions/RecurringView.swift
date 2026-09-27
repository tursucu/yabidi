import SwiftUI

/// `YbRecurring`: aylık sabit ödemeler (gelir hariç), zam içgörüsü, yaklaşan ve bu ay ödenenler.
/// "+" ve yaklaşan satırı, "Tekrarlayan" açık başlayan hareket ekleme sheet'ini açar. Aylık toplam, gelire oranı, bu ay
/// ödenenler, vade ve zam sunucudan gelir (`RecurringOverview`).
struct RecurringView: View {
    @Environment(AppStore.self) private var store
    @Environment(Router.self) private var router
    @Environment(\.accessibilityReduceMotion) private var reduceMotion
    @SceneStorage("yb.tx.priceInsightDismissed") private var insightDismissed = false
    @State private var addRequest: AddRequest?

    init() {}

    private var expenses: [RecurringPayment] { store.recurringExpenses }
    private var active: [RecurringPayment] { expenses.filter { !$0.isPaused } }

    /// Bu ay ödemeye karşılık gelen hareket (sunucunun eşleştirmesi).
    private func paidTransaction(_ payment: RecurringPayment) -> Transaction? {
        guard let status = store.recurringStatus(payment.id), status.state == .paid,
              let id = status.paidTransactionID else { return nil }
        return store.transaction(id)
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
                YBEmptyState(systemImage: "repeat", title: .recurringEmptyTitle,
                             message: .recurringEmptyMessage,
                             actionTitle: .recurringAdd) { addRequest = AddRequest(draft: TransactionDraft()) }
            }
            if !upcoming.isEmpty {
                YBSectionHeader(title: .recurringSectionUpcoming)
                YBList {
                    ForEach(upcoming) { payment in
                        Button {
                            addRequest = AddRequest(draft: TransactionDraft(title: payment.title, amount: payment.amount, kind: .expense,
                                                                            category: payment.category, accountID: payment.accountID))
                        } label: {
                            row(payment, paidTx: nil)
                        }
                        .buttonStyle(.ybRow)
                        .accessibilityHint(.recurringUpcomingRecordHint)
                    }
                }
            }
            if !paid.isEmpty {
                YBSectionHeader(title: .recurringSectionPaidThisMonth, trailing: store.money(store.recurringOverview.paidTotal))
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
                YBSectionHeader(title: .recurringSectionPaused)
                YBList {
                    ForEach(paused) { payment in
                        row(payment, paidTx: nil)
                    }
                }
            }
        }
        .navigationTitle(.recurringTitle)
        .navigationBarTitleDisplayMode(.inline)
        .toolbar {
            ToolbarItem(placement: .topBarTrailing) {
                Button {
                    addRequest = AddRequest(draft: TransactionDraft())
                } label: {
                    Image(systemName: "plus")
                }
                .accessibilityLabel(.recurringAdd)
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
            Text(.recurringSummaryLabel)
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
        let overview = store.recurringOverview
        let count = String(localized: .recurringSummaryPaymentCount(activeCount: overview.activeCount))
        guard let percent = overview.incomeSharePercent else { return count }
        // Türkçede yüzde iyelik ekiyle: "Gelirinin %35’i".
        let share = Fmt.percent(Double(percent)) + (L10n.isTurkish ? TxTurkish.accusative(percent) : "")
        return String(localized: .recurringSummaryIncomeShare(incomeShare: share)) + " · " + count
    }

    // MARK: Zam içgörüsü

    private struct PriceInsight {
        let payment: RecurringPayment
        let change: PriceChange
    }

    /// Sunucunun bulduğu ilk zam (bu ay çekilen tutar geçen aydakinden fazla).
    private var priceChange: PriceInsight? {
        for payment in active {
            if let change = store.recurringStatus(payment.id)?.priceChange { return PriceInsight(payment: payment, change: change) }
        }
        return nil
    }

    /// "Netflix went up"; Türkçede "Video aboneliğin zamlandı": iyelikli tamlamada (abonelik-i) ikinci tekil kişi, diğerlerinde
    /// ad olduğu gibi.
    private func headline(_ title: String) -> String {
        guard L10n.isTurkish else { return String(localized: .recurringPriceIncreaseTitle(paymentTitle: title)) }
        let words = title.split(separator: " ")
        let last = words.last.map(String.init) ?? title
        let subject = words.count > 1 && last.last.map { "ıiuü".contains($0) } == true ? title + "n" : title
        return String(localized: .recurringPriceIncreaseTitle(paymentTitle: subject))
    }

    private func insightCard(_ insight: PriceInsight) -> some View {
        let change = insight.change
        return VStack(alignment: .leading, spacing: YBSpace.s3) {
            HStack(spacing: YBSpace.s2) {
                AssistantAvatar()
                Text(headline(insight.payment.title))
                    .font(.headline)
                    .foregroundStyle(.ybText)
                Spacer(minLength: YBSpace.s2)
                YBBadge(text: .recurringPriceIncreaseBadge, tone: .ai)
            }
            let currency = store.currency(ofAccount: insight.payment.accountID)
            Text(.recurringPriceIncreaseMessage(newAmount: store.money(change.newAmount, currency: currency),
                                                previousAmount: store.money(change.previousAmount, currency: currency),
                                                yearlyDifference: store.money(change.yearlyDifference, currency: currency, decimals: false)))
                .font(.callout)
                .foregroundStyle(.ybText)
                .fixedSize(horizontal: false, vertical: true)
            HStack(spacing: YBSpace.s2) {
                Button(.recurringPriceIncreaseRemind) { remind() }
                    .buttonStyle(.yb(.primary, size: .compact))
                Button(.commonOk) { hideInsight() }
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

    /// Hatırlatmayı sunucu gönderir: ödeme hatırlatmaları kapalıysa açılır.
    private func remind() {
        let store = store
        let router = router
        Task {
            if !store.profile.notifyPayments {
                guard await router.perform({ try await store.updateProfile(ProfileChange(notifyPayments: true)) }) else { return }
            }
            hideInsight()
            let days = store.profile.paymentReminderDays
            router.showToast(days > 0 ? String(localized: .recurringToastRemindDaysBefore(days: days)) : String(localized: .recurringToastRemindOnDueDate), systemImage: "bell.fill")
        }
    }

    private func hideInsight() {
        withAnimation(reduceMotion ? nil : .smooth(duration: 0.3)) { insightDismissed = true }
    }

    // MARK: Satır

    private func row(_ payment: RecurringPayment, paidTx: Transaction?) -> some View {
        let status = store.recurringStatus(payment.id)
        let increase = paidTx != nil ? status?.priceChange?.difference : nil
        return YBRow(title: payment.title, titleColor: payment.isPaused ? .ybTextSecondary : .ybText) {
            YBCategoryBadge(category: payment.category)
        } subtitle: {
            HStack(spacing: 6) {
                Text(scheduleText(payment, paidTx: paidTx, showsAccount: increase == nil))
                if let increase {
                    YBBadge(text: store.money(increase, currency: store.currency(ofAccount: payment.accountID), sign: .always),
                            systemImage: "arrow.up.right", tone: .warning)
                }
            }
        } trailing: {
            VStack(alignment: .trailing, spacing: 2) {
                YBAmount(value: payment.amount, currency: store.currency(ofAccount: payment.accountID))
                if paidTx == nil && !payment.isPaused, let status {
                    dueBadge(status, date: payment.nextDate)
                }
            }
        }
        .accessibilityElement(children: .combine)
    }

    /// Vade rozeti: ton ve kalan gün sunucudan (7 gün penceresi); pencere dışında tarih yazılır.
    @ViewBuilder
    private func dueBadge(_ status: RecurringStatus, date: Date) -> some View {
        switch status.dueTone {
        case .negative:
            YBBadge(text: DueRule.text(daysLeft: status.daysLeft), systemImage: DueRule.symbol(daysLeft: status.daysLeft), tone: .negative)
        case .warning:
            YBBadge(text: DueRule.text(daysLeft: status.daysLeft), systemImage: DueRule.symbol(daysLeft: status.daysLeft), tone: .warning)
        case .neutral:
            YBBadge(text: Fmt.dayMonth(date), systemImage: "calendar", tone: .neutral)
        }
    }

    /// "Her ayın 5’i · Ziraat", "Değişken · 26 Eyl".
    private func scheduleText(_ payment: RecurringPayment, paidTx: Transaction?, showsAccount: Bool) -> String {
        if isVariable(payment), let paidTx {
            return String(localized: .recurringRowVariable(paidDate: Fmt.dayMonth(paidTx.date)))
        }
        let schedule: String
        switch payment.frequency {
        case .monthly:
            let day = AppClock.calendar.component(.day, from: payment.nextDate)
            // Türkçede gün iyelik ekiyle: "Her ayın 5’i".
            let dayText = Fmt.day(payment.nextDate) + (L10n.isTurkish ? TxTurkish.accusative(day) : "")
            schedule = String(localized: .recurringRowMonthly(dayOfMonth: dayText))
        case .weekly:
            schedule = String(localized: .recurringRowWeekly(weekday: Fmt.weekday(payment.nextDate)))
        case .biweekly:
            schedule = String(localized: .recurringRowBiweekly(weekday: Fmt.weekday(payment.nextDate)))
        case .semimonthly:
            schedule = String(localized: .recurringRowSemimonthly(date: Fmt.dayMonth(payment.nextDate)))
        case .yearly:
            schedule = String(localized: .recurringRowYearly(date: Fmt.dayMonth(payment.nextDate)))
        }
        if payment.isPaused { return String(localized: .recurringRowPaused(schedule: schedule)) }
        if showsAccount, let label = YBTransactionRow.accountLabel(store.account(payment.accountID)) {
            return schedule + " · " + label
        }
        return schedule
    }

    /// Tutarı her ay değişen faturalar (elektrik, doğalgaz, su). Başlıktan tahmin edilir; ABD ve Kanada adları da tanınır.
    /// Kalıcı çözüm sunucunun ülke profili (i18n/APPLY-TODO.md).
    private func isVariable(_ payment: RecurringPayment) -> Bool {
        guard payment.category == .bills else { return false }
        let key = TxText.key(payment.title)
        let prefixes = ["elektrik", "doğalgaz", "electric", "gas ", "water", "hydro", "électricité", "gaz ", "eau "]
        return key == "su" || key.hasPrefix("su ") || key == "gas" || key == "gaz" || key == "eau"
            || prefixes.contains { key.hasPrefix($0) }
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
