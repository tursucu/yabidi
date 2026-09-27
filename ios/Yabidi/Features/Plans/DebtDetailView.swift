import SwiftUI

/// `YbDebtDetail`: borç detayı (push, satır içi başlık = hesap adı). Başlık kartında son ödeme rozeti, kalan borç ve
/// kart kullanımı / taksit ilerlemesi; dört bilgi karosu (plan rakamları `DebtPlanner`'dan); "Ödeme kaydet" ve
/// "Ekstre yükle"; Hareketler · Ekstreler (kredide Taksitler) · Bilgiler.
struct DebtDetailView: View {
    let accountID: UUID

    @Environment(AppStore.self) private var store
    @Environment(Router.self) private var router
    @Environment(\.dismiss) private var dismiss
    @State private var tab: DetailTab = .transactions
    @State private var showEdit = false
    @State private var confirmArchive = false

    private enum DetailTab: Hashable {
        case transactions, statements, installments, info

        var title: String {
            switch self {
            case .transactions: String(localized: .debtsDetailTabTransactions)
            case .statements: String(localized: .debtsDetailTabStatements)
            case .installments: String(localized: .debtsDetailTabSchedule)
            case .info: String(localized: .debtsDetailTabDetails)
            }
        }
    }

    private struct InfoItem: Identifiable {
        let label: LocalizedStringResource
        let value: String
        var id: String { label.key }
    }

    var body: some View {
        Group {
            if let account = store.account(accountID) {
                content(account)
            } else {
                YBEmptyState(systemImage: "questionmark.circle", title: .debtsDetailNotFoundTitle, message: .debtsDetailNotFoundMessage)
                    .frame(maxWidth: .infinity, maxHeight: .infinity)
                    .background(Color.ybBg.ignoresSafeArea())
            }
        }
        .navigationTitle(store.account(accountID)?.name ?? String(localized: .debtsDetailFallbackTitle))
        .navigationBarTitleDisplayMode(.inline)
        .toolbar {
            if let account = store.account(accountID) {
                ToolbarItem(placement: .topBarTrailing) { moreMenu(account) }
            }
        }
        .sheet(isPresented: $showEdit) {
            if let account = store.account(accountID) {
                AcctEditAccountSheet(account: account)
                    .environment(store)
                    .environment(router)
            }
        }
        .modifier(ArchiveDialog(accountID: accountID, isPresented: $confirmArchive) { dismiss() })
    }

    /// Onay yalnızca hesap varken bağlanır.
    private struct ArchiveDialog: ViewModifier {
        let accountID: UUID
        @Binding var isPresented: Bool
        let onArchived: () -> Void
        @Environment(AppStore.self) private var store
        @Environment(Router.self) private var router

        func body(content: Content) -> some View {
            if let account = store.account(accountID) {
                content.acctArchiveDialog(account, isPresented: $isPresented, store: store, router: router, onArchived: onArchived)
            } else {
                content
            }
        }
    }

    private func content(_ account: Account) -> some View {
        let status = store.debtStatus(account.id)
        return YBPage {
            if account.connectionBroken {
                YBBanner(tone: .negative,
                         text: .debtsDetailConnectionLost(institution: account.institution),
                         actionTitle: .debtsDetailReconnect) {
                    reconnect(account)
                }
            }

            headerCard(account, status: status)
            infoTiles(account, status: status)
            // Ücretsiz planda birden çok borç: bu borcun plan rakamları (bu ay ödenecek, kapanış) Premium'da.
            if store.isDebtPlanLocked && !(status?.isClosed ?? (account.balance <= 0)) {
                YBBanner(tone: .info, text: .debtsDetailPlanPremium, actionTitle: .debtsPremiumAction) {
                    router.present(.paywall(.debtPlan))
                }
            }
            actionButtons(account)

            Picker(.debtsDetailViewPickerAccessibilityLabel, selection: $tab) {
                ForEach(tabs(for: account), id: \.self) { item in
                    Text(item.title).tag(item)
                }
            }
            .pickerStyle(.segmented)
            .labelsHidden()

            switch tab {
            case .transactions: transactionsSection(account, status: status)
            case .statements: statementsSection(account, status: status)
            case .installments: installmentsSection(account, status: status)
            case .info: infoSection(account, status: status)
            }

            footnote(account, status: status)
        }
        .sensoryFeedback(.selection, trigger: tab)
    }

    private func tabs(for account: Account) -> [DetailTab] {
        switch account.kind {
        case .creditCard: [.transactions, .statements, .info]
        case .loan: [.transactions, .installments, .info]
        default: [.transactions, .info]
        }
    }

    // MARK: Başlık kartı

    private func headerCard(_ account: Account, status: DebtStatus?) -> some View {
        let badge = PlanDebtInfo.dueBadge(account, status: status)
        return VStack(alignment: .leading, spacing: 10) {
            HStack(spacing: YBSpace.s3) {
                Text(headerCaption(account))
                    .font(.subheadline)
                    .foregroundStyle(.ybTextSecondary)
                    .lineLimit(1)
                Spacer(minLength: 0)
                YBBadge(text: badge.text, systemImage: badge.symbol, tone: badge.tone)
                    .accessibilityLabel(badge.tone == .warning ? String(localized: .debtsDetailDueBadgeAccessibilityLabel(dueText: badge.text)) : badge.text)
            }
            YBAmount(value: status?.owed ?? account.balance, currency: account.currency, style: .large)
            headerProgress(account, status: status)
        }
        .ybCard(large: true)
    }

    private func headerCaption(_ account: Account) -> String {
        if let last = account.lastFour { return String(localized: .debtsDetailCaptionCardNumber(lastFour: last)) }
        return String(localized: .debtsDetailCaptionInstitution(institution: account.displayInstitution))
    }

    /// Kart kullanımı ve kullanılabilir limit, kalan taksit ve ödenen oran sunucudan (`DebtStatus`).
    @ViewBuilder
    private func headerProgress(_ account: Account, status: DebtStatus?) -> some View {
        if account.kind == .creditCard, let used = status?.cardUtilization, let available = status?.cardAvailable {
            VStack(alignment: .leading, spacing: 6) {
                HStack(alignment: .firstTextBaseline, spacing: YBSpace.s3) {
                    Text(.debtsDetailCardUsed(utilization: Fmt.percent(used * 100)))
                    Spacer(minLength: 0)
                    Text(.debtsDetailCardAvailable(availableCredit: store.money(available, currency: account.currency)))
                }
                .font(.footnote)
                .monospacedDigit()
                .foregroundStyle(.ybText)
                YBProgressBar(value: used, state: used >= 0.8 ? .warning : .normal)
            }
            .accessibilityElement(children: .combine)
        } else if account.kind == .loan, let paid = account.installmentsPaid, let total = account.installmentsTotal, total > 0,
                  let left = status?.installmentsLeft {
            VStack(alignment: .leading, spacing: 6) {
                HStack(alignment: .firstTextBaseline, spacing: YBSpace.s3) {
                    Text(.debtsDetailLoanPaymentsMade(paymentsMade: paid, totalPayments: total))
                    Spacer(minLength: 0)
                    Text(.debtsDetailLoanPaymentsLeft(paymentsLeft: left))
                }
                .font(.footnote)
                .monospacedDigit()
                .foregroundStyle(.ybText)
                YBProgressBar(value: Double(paid) / Double(total), state: .done)
            }
            .accessibilityElement(children: .combine)
        } else if let original = account.originalBalance, original > 0, let paidRatio = status?.paidRatio {
            VStack(alignment: .leading, spacing: 6) {
                Text(.debtsPaidOfOriginal(paidPercent: Fmt.percent(paidRatio * 100),
                                          originalBalance: PlanText.money(original, in: store, currency: account.currency)))
                    .font(.footnote)
                    .foregroundStyle(.ybText)
                YBProgressBar(value: paidRatio, state: .done)
            }
            .accessibilityElement(children: .combine)
        }
    }

    // MARK: Bilgi karoları

    private func infoTiles(_ account: Account, status: DebtStatus?) -> some View {
        LazyVGrid(columns: [GridItem(.flexible(), spacing: YBSpace.s3), GridItem(.flexible(), spacing: YBSpace.s3)],
                  spacing: YBSpace.s3) {
            ForEach(tileItems(account, status: status)) { item in
                KVItem(label: item.label, value: item.value)
                    .ybCard()
            }
        }
    }

    /// "Planda bu ay" ve "Kapanış tahmini" sunucunun kayıtlı planından; plan Premium kapısındaysa (ücretsiz plan, birden
    /// çok borç) bu iki karo yok, yerinde Premium bandı durur.
    private func tileItems(_ account: Account, status: DebtStatus?) -> [InfoItem] {
        let items = allTileItems(account, status: status)
        return store.isDebtPlanLocked ? Array(items.prefix(2)) : items
    }

    private func allTileItems(_ account: Account, status: DebtStatus?) -> [InfoItem] {
        let paidOff = status?.isClosed ?? (account.balance <= 0)
        let planned: String
        if paidOff {
            planned = "—"
        } else if let value = status?.plannedThisMonth, value > 0 {
            planned = store.money(value)
        } else {
            planned = String(localized: .debtsDetailTileNoPayment)
        }
        let payoff: String
        if paidOff {
            payoff = String(localized: .debtsStatusPaidOff)
        } else if let date = status?.payoffDate {
            payoff = Fmt.monthYearShort(date)
        } else {
            payoff = String(localized: .debtsDetailTileNotInPlan)
        }
        let due = account.nextPaymentDate.map { Fmt.dayMonth($0) } ?? String(localized: .debtsValueNotSet)

        switch account.kind {
        case .loan:
            return [
                InfoItem(label: .debtsDetailNextPayment, value: due),
                InfoItem(label: .debtsDetailMonthlyPayment, value: moneyOrDash(account.nextPaymentAmount ?? account.minimumPayment, account)),
                InfoItem(label: .debtsDetailPlannedThisMonth, value: planned),
                InfoItem(label: .debtsDetailPayoffEstimate, value: payoff),
            ]
        case .person:
            let rate = PlanDebtInfo.rate(account)
            return [
                InfoItem(label: .debtsDetailDueDate, value: due),
                InfoItem(label: .debtsDetailInterest, value: rate > 0 ? String(localized: .debtsDetailMonthlyRateValue(monthlyRate: PlanText.rate(rate))) : String(localized: .debtsNoInterest)),
                InfoItem(label: .debtsDetailPlannedThisMonth, value: planned),
                InfoItem(label: .debtsDetailPayoffEstimate, value: payoff),
            ]
        default:
            return [
                InfoItem(label: .debtsDetailDueDate, value: due),
                InfoItem(label: .debtsDetailTileMinimum, value: moneyOrDash(account.minimumPayment, account)),
                InfoItem(label: .debtsDetailPlannedThisMonth, value: planned),
                InfoItem(label: .debtsDetailPayoffEstimate, value: payoff),
            ]
        }
    }

    private func moneyOrDash(_ value: Decimal?, _ account: Account) -> String {
        guard let value else { return "—" }
        return store.money(value, currency: account.currency)
    }

    // MARK: Eylemler

    private func uploadTitle(_ account: Account) -> String {
        account.kind == .loan ? String(localized: .debtsDetailUploadLoanStatement) : String(localized: .debtsDetailUploadStatement)
    }

    private func actionButtons(_ account: Account) -> some View {
        YBButtonRow {
            Button {
                router.present(.payment(account.id))
            } label: {
                Text(.debtsDetailRecordPayment).frame(maxWidth: .infinity)
            }
            .buttonStyle(.yb(.primary))
            .disabled(account.balance <= 0)

            if account.kind != .person && Capabilities.documentReading {
                Button {
                    router.requestAttachment(.file)
                } label: {
                    Text(uploadTitle(account)).frame(maxWidth: .infinity)
                }
                .buttonStyle(.yb(.secondary))
            }
        }
    }

    /// Menüde ikon yalnızca ana eylemde (Düzenle) durur (iOS 27 kuralı, tasarım README).
    private func moreMenu(_ account: Account) -> some View {
        Menu {
            Button(.commonEdit, systemImage: "pencil") { showEdit = true }
            Button(.debtsDetailRecordPayment) {
                router.present(.payment(account.id))
            }
            .disabled(account.balance <= 0)
            if account.kind != .person && Capabilities.documentReading {
                Button(uploadTitle(account)) {
                    router.requestAttachment(.file)
                }
            }
            Button(.debtsDetailViewAllTransactions) {
                var filter = TransactionFilter()
                filter.accountIDs = [account.id]
                router.transactionFilter = filter
                router.tab = .transactions
            }
            Divider()
            if account.isArchived {
                Button(.debtsDetailUnarchive) {
                    let store = store
                    Task {
                        guard await router.perform({ try await store.perform(.setAccountArchived(id: account.id, archived: false)) })
                        else { return }
                        router.showToast(.debtsDetailUnarchivedToast)
                    }
                }
            } else {
                Button(.debtsDetailArchive, role: .destructive) { confirmArchive = true }
            }
        } label: {
            Image(systemName: "ellipsis")
        }
        .accessibilityLabel(.debtsDetailMoreAccessibilityLabel)
    }

    private func reconnect(_ account: Account) {
        let store = store
        Task {
            guard await router.perform({ try await store.perform(.reconnectAccount(account.id)) }) else { return }
            router.showToast(.debtsDetailReconnectedToast(institution: account.institution))
        }
    }

    // MARK: Hareketler

    @ViewBuilder
    private func transactionsSection(_ account: Account, status: DebtStatus?) -> some View {
        let list = store.transactions
            .filter { $0.accountID == account.id || $0.toAccountID == account.id }
            .sorted { $0.date > $1.date }
        if list.isEmpty {
            YBEmptyState(systemImage: "list.bullet.rectangle",
                         title: .debtsDetailNoTransactionsTitle,
                         message: account.kind == .person
                            ? LocalizedStringResource.debtsDetailNoTransactionsPersonMessage
                            : .debtsDetailNoTransactionsDebtMessage)
        } else {
            let groups = Dictionary(grouping: list) { AppClock.startOfMonth($0.date) }
            ForEach(groups.keys.sorted(by: >), id: \.self) { month in
                YBSectionHeader(title: Fmt.monthYear(month), trailing: statementCaption(status, month: month))
                YBList {
                    ForEach(groups[month] ?? []) { tx in
                        NavigationLink(value: Route.transactionDetail(tx.id)) {
                            YBTransactionRow(transaction: tx, showDate: true, perspectiveAccountID: account.id)
                        }
                        .buttonStyle(.ybRow)
                    }
                }
            }
        }
    }

    /// Bu ayın grubunda kartın kesim tarihi ("Kesim 30 Eyl", sunucu).
    private func statementCaption(_ status: DebtStatus?, month: Date) -> String? {
        guard let cut = status?.statement?.cutDate, AppClock.calendar.isDate(cut, equalTo: month, toGranularity: .month) else {
            return nil
        }
        return String(localized: .debtsDetailStatementDateCaption(statementDate: Fmt.dayMonth(cut)))
    }

    // MARK: Ekstreler (kart)

    /// Bu ayın ekstresi sunucudan (kesim tarihi, kesildi mi, tutar). Geçmiş ekstreler henüz tutulmadığı için gösterilmez.
    @ViewBuilder
    private func statementsSection(_ account: Account, status: DebtStatus?) -> some View {
        VStack(alignment: .leading, spacing: YBSpace.s4) {
            if let statement = status?.statement {
                let current = store.currentMonth
                let subtitle: String = {
                    let cut = Fmt.dayMonth(statement.cutDate)
                    if !statement.isCut { return String(localized: .debtsDetailStatementOpenCycle(statementDate: cut)) }
                    if let due = account.nextPaymentDate {
                        return String(localized: .debtsDetailStatementClosedWithDue(statementDate: cut, dueDate: Fmt.dayMonth(due)))
                    }
                    return String(localized: .debtsDetailStatementClosed(statementDate: cut))
                }()
                YBList {
                    YBRow(title: statement.isCut ? String(localized: .debtsDetailStatementTitle(month: Fmt.monthYear(current))) : String(localized: .debtsDetailStatementCycleTitle(month: Fmt.monthYear(current)))) {
                        YBIconBadge(systemImage: "doc.text")
                    } subtitle: {
                        Text(subtitle)
                    } trailing: {
                        YBAmount(value: statement.amount, currency: account.currency)
                    }
                    .accessibilityElement(children: .combine)
                }
            } else {
                Text(.debtsDetailStatementNoStatementDate)
                    .font(.subheadline)
                    .foregroundStyle(.ybTextSecondary)
            }
            // Ekstre asistanda okunur (hareketler onay kartıyla); belge okuma kapalıyken düğme yok.
            if Capabilities.documentReading {
                Button {
                    router.requestAttachment(.file)
                } label: {
                    Label(.debtsDetailUploadNewStatement, systemImage: "doc.badge.plus")
                }
                .buttonStyle(.yb(.text))
            }
        }
    }

    // MARK: Taksitler (kredi)

    /// Sıradaki taksitler sunucudan (numara, tarih, tutar, kalan gün).
    private func installmentsSection(_ account: Account, status: DebtStatus?) -> some View {
        let installments = status?.nextInstallments ?? []
        let left = status?.installmentsLeft ?? 0
        // İlk taksit, Özet'teki yaklaşan ödemelerde "yakın" (7 gün) sayılıyorsa uyarı tonunda.
        let isSoon = store.upcomingPayments.first { $0.accountID == account.id }?.isSoon ?? false

        return VStack(alignment: .leading, spacing: YBSpace.s4) {
            YBSectionHeader(title: .debtsDetailUpcomingPayments, trailing: String(localized: .debtsDetailLoanPaymentsLeft(paymentsLeft: left)))
            if installments.isEmpty {
                YBEmptyState(systemImage: "checkmark.circle", title: .debtsDetailNoPaymentsLeftTitle, message: .debtsDetailNoPaymentsLeftMessage)
            } else {
                YBList {
                    ForEach(Array(installments.enumerated()), id: \.offset) { k, installment in
                        YBRow(title: .debtsDetailPaymentNumber(paymentNumber: installment.number), strong: k == 0) {
                            DateTile(date: installment.date, tone: k == 0 && isSoon ? .warning : .normal, compact: true)
                        } subtitle: {
                            Text(k == 0 ? dueText(installment.daysLeft) : Fmt.dayMonthYear(installment.date))
                        } trailing: {
                            YBAmount(value: installment.amount, currency: account.currency)
                        }
                        .accessibilityElement(children: .combine)
                    }
                }
            }
        }
    }

    private func dueText(_ days: Int) -> String {
        switch days {
        case ..<0: String(localized: .debtsDetailOverdue)
        case 0: String(localized: .commonToday)
        case 1: String(localized: .commonTomorrow)
        default: String(localized: .debtsDetailDueInDays(days: days))
        }
    }

    // MARK: Bilgiler

    private func infoSection(_ account: Account, status: DebtStatus?) -> some View {
        YBList(separatorInset: YBSpace.s4) {
            ForEach(infoItems(account, status: status)) { item in
                YBValueRow(title: item.label, value: item.value, chevron: false)
                    .accessibilityElement(children: .combine)
            }
        }
    }

    private func infoItems(_ account: Account, status: DebtStatus?) -> [InfoItem] {
        let rate = PlanDebtInfo.rate(account)
        let rateText = rate > 0 ? PlanText.rate(rate) : String(localized: .debtsNoInterest)
        var items: [InfoItem] = []
        switch account.kind {
        case .creditCard:
            items.append(InfoItem(label: .debtsDetailInfoIssuer, value: account.institution))
            if let last = account.lastFour { items.append(InfoItem(label: .debtsDetailInfoCardNumber, value: "•••• " + last)) }
            if let limit = account.cardLimit {
                items.append(InfoItem(label: .debtsDetailInfoCreditLimit, value: store.money(limit, currency: account.currency)))
                if let available = status?.cardAvailable {
                    items.append(InfoItem(label: .debtsDetailInfoAvailableCredit, value: store.money(available, currency: account.currency)))
                }
            }
            items.append(InfoItem(label: .debtsDetailInfoMonthlyInterestRate, value: rateText))
            if let day = account.statementDay { items.append(InfoItem(label: .debtsDetailInfoStatementDate, value: String(localized: .debtsDetailInfoStatementDayValue(dayOfMonth: PlanText.possessive(day))))) }
            if let due = account.nextPaymentDate { items.append(InfoItem(label: .debtsDetailDueDate, value: Fmt.dayMonthYear(due))) }
            if let minimum = account.minimumPayment {
                items.append(InfoItem(label: .debtsDetailInfoMinimumPayment, value: store.money(minimum, currency: account.currency)))
            }
        case .loan:
            items.append(InfoItem(label: .debtsDetailInfoLender, value: account.institution))
            items.append(InfoItem(label: .debtsDetailInfoMonthlyInterestRate, value: rateText))
            if let amount = account.nextPaymentAmount ?? account.minimumPayment {
                items.append(InfoItem(label: .debtsDetailMonthlyPayment, value: store.money(amount, currency: account.currency)))
            }
            if let paid = account.installmentsPaid, let total = account.installmentsTotal {
                items.append(InfoItem(label: .debtsDetailInfoPaymentsMade, value: "\(paid)/\(total)"))
            }
            if let due = account.nextPaymentDate { items.append(InfoItem(label: .debtsDetailNextPayment, value: Fmt.dayMonthYear(due))) }
            items.append(InfoItem(label: .debtsDetailInfoConnection, value: account.connectionBroken ? String(localized: .debtsDetailInfoDisconnected) : String(localized: .debtsDetailInfoConnected)))
        default:
            items.append(InfoItem(label: .debtsDetailInfoOwedTo, value: account.name))
            items.append(InfoItem(label: .debtsDetailInterest, value: rateText))
            items.append(InfoItem(label: .debtsDetailDueDate, value: account.nextPaymentDate.map { Fmt.dayMonthYear($0) } ?? String(localized: .debtsValueNotSet)))
            if let note = account.note { items.append(InfoItem(label: .debtsDetailInfoNote, value: note)) }
        }
        if let original = account.originalBalance {
            items.append(InfoItem(label: .debtsDetailInfoOriginalBalance, value: store.money(original, currency: account.currency)))
        }
        return items
    }

    // MARK: Dipnot

    private func footnote(_ account: Account, status: DebtStatus?) -> some View {
        let rate = PlanDebtInfo.rate(account)
        let closed = status?.isClosed ?? (account.balance <= 0)
        let text: String
        if closed {
            text = String(localized: .debtsDetailFootnotePaidOff)
        } else if rate > 0, let interest = status?.monthlyInterest {
            text = String(localized: .debtsDetailFootnoteInterest(monthlyRate: PlanText.rate(rate),
                                                                  interestThisMonth: store.money(interest, currency: account.currency)))
        } else {
            text = String(localized: .debtsDetailFootnoteNoInterest)
        }
        return VStack(alignment: .leading, spacing: 2) {
            Text(text)
                .font(.footnote)
                .foregroundStyle(.ybTextSecondary)
            if !closed {
                SimulationNote()
            }
        }
        .fixedSize(horizontal: false, vertical: true)
    }
}

#Preview(String(localized: .assistantStatementCardFallbackName)) {
    NavigationStack { DebtDetailView(accountID: MockData.ID.garanti) }
        .environment(AppStore(mode: .demo))
        .environment(Router())
}

#Preview(String(localized: .addAccountTypeLoanTitle)) {
    NavigationStack { DebtDetailView(accountID: MockData.ID.akbank) }
        .environment(AppStore(mode: .demo))
        .environment(Router())
}
