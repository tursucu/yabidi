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
            case .transactions: "Hareketler"
            case .statements: "Ekstreler"
            case .installments: "Taksitler"
            case .info: "Bilgiler"
            }
        }
    }

    private struct InfoItem: Identifiable {
        let label: String
        let value: String
        var id: String { label }
    }

    var body: some View {
        Group {
            if let account = store.account(accountID) {
                content(account)
            } else {
                YBEmptyState(systemImage: "questionmark.circle", title: "Borç bulunamadı", message: "Bu kayıt silinmiş olabilir.")
                    .frame(maxWidth: .infinity, maxHeight: .infinity)
                    .background(Color.ybBg.ignoresSafeArea())
            }
        }
        .navigationTitle(store.account(accountID)?.name ?? "Borç")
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
        let plan = store.debtPlan()
        return YBPage {
            if account.connectionBroken {
                YBBanner(tone: .negative,
                         text: "\(account.institution) bağlantısı koptu. Bakiye güncel olmayabilir.",
                         actionTitle: "Yeniden bağlan") {
                    reconnect(account)
                }
            }

            headerCard(account)
            infoTiles(account, plan: plan)
            actionButtons(account)

            Picker("Görünüm", selection: $tab) {
                ForEach(tabs(for: account), id: \.self) { item in
                    Text(item.title).tag(item)
                }
            }
            .pickerStyle(.segmented)
            .labelsHidden()

            switch tab {
            case .transactions: transactionsSection(account)
            case .statements: statementsSection(account)
            case .installments: installmentsSection(account)
            case .info: infoSection(account)
            }

            footnote(account)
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

    private func headerCard(_ account: Account) -> some View {
        let badge = PlanDebtInfo.dueBadge(account)
        return VStack(alignment: .leading, spacing: 10) {
            HStack(spacing: YBSpace.s3) {
                Text(headerCaption(account))
                    .font(.subheadline)
                    .foregroundStyle(.ybTextSecondary)
                    .lineLimit(1)
                Spacer(minLength: 0)
                YBBadge(text: badge.text, systemImage: badge.symbol, tone: badge.tone)
                    .accessibilityLabel(badge.tone == .warning ? "Son ödemeye \(badge.text)" : badge.text)
            }
            YBAmount(value: max(account.balance, 0), style: .large)
            headerProgress(account)
        }
        .ybCard(large: true)
    }

    private func headerCaption(_ account: Account) -> String {
        if let last = account.lastFour { return "Borç · •••• " + last }
        return "Borç · " + account.institution
    }

    @ViewBuilder
    private func headerProgress(_ account: Account) -> some View {
        let owed = max(account.balance, 0)
        if account.kind == .creditCard, let limit = account.cardLimit, limit > 0 {
            let used = min(1, (owed / limit).doubleValue)
            VStack(alignment: .leading, spacing: 6) {
                HStack(alignment: .firstTextBaseline, spacing: YBSpace.s3) {
                    Text("Kullanılan \(Fmt.percent(used * 100))")
                    Spacer(minLength: 0)
                    Text("Kullanılabilir \(store.money(max(limit - owed, 0)))")
                }
                .font(.footnote)
                .monospacedDigit()
                .foregroundStyle(.ybText)
                YBProgressBar(value: used, state: used >= 0.8 ? .warning : .normal)
            }
            .accessibilityElement(children: .combine)
        } else if account.kind == .loan, let paid = account.installmentsPaid, let total = account.installmentsTotal, total > 0 {
            VStack(alignment: .leading, spacing: 6) {
                HStack(alignment: .firstTextBaseline, spacing: YBSpace.s3) {
                    Text("\(paid)/\(total) taksit ödendi")
                    Spacer(minLength: 0)
                    Text("Kalan \(max(total - paid, 0)) taksit")
                }
                .font(.footnote)
                .monospacedDigit()
                .foregroundStyle(.ybText)
                YBProgressBar(value: Double(paid) / Double(total), state: .done)
            }
            .accessibilityElement(children: .combine)
        } else if let original = account.originalBalance, original > 0 {
            let paidRatio = max(0, min(1, ((original - owed) / original).doubleValue))
            VStack(alignment: .leading, spacing: 6) {
                Text("Ödenen \(Fmt.percent(paidRatio * 100)) · başlangıç \(PlanText.money(original, in: store))")
                    .font(.footnote)
                    .foregroundStyle(.ybText)
                YBProgressBar(value: paidRatio, state: .done)
            }
            .accessibilityElement(children: .combine)
        }
    }

    // MARK: Bilgi karoları

    private func infoTiles(_ account: Account, plan: DebtPlanResult) -> some View {
        LazyVGrid(columns: [GridItem(.flexible(), spacing: YBSpace.s3), GridItem(.flexible(), spacing: YBSpace.s3)],
                  spacing: YBSpace.s3) {
            ForEach(tileItems(account, plan: plan)) { item in
                KVItem(label: item.label, value: item.value)
                    .ybCard()
            }
        }
    }

    private func tileItems(_ account: Account, plan: DebtPlanResult) -> [InfoItem] {
        let paidOff = account.balance <= 0
        let planned: String
        if paidOff {
            planned = "—"
        } else if let value = plan.firstMonthPayments[account.id], value > 0 {
            planned = store.money(value)
        } else {
            planned = "Ödeme yok"
        }
        let payoff: String
        if paidOff {
            payoff = "Kapandı"
        } else if let date = plan.payoffDate(account.id) {
            payoff = Fmt.monthYearShort(date)
        } else {
            payoff = "Planda yok"
        }
        let due = account.nextPaymentDate.map(Fmt.dayMonth) ?? "Tarih yok"

        switch account.kind {
        case .loan:
            return [
                InfoItem(label: "Sonraki taksit", value: due),
                InfoItem(label: "Taksit tutarı", value: moneyOrDash(account.nextPaymentAmount ?? account.minimumPayment)),
                InfoItem(label: "Planda bu ay", value: planned),
                InfoItem(label: "Kapanış tahmini", value: payoff),
            ]
        case .person:
            let rate = PlanDebtInfo.rate(account)
            return [
                InfoItem(label: "Son ödeme", value: due),
                InfoItem(label: "Faiz", value: rate > 0 ? "Aylık " + PlanText.rate(rate) : "Faizsiz"),
                InfoItem(label: "Planda bu ay", value: planned),
                InfoItem(label: "Kapanış tahmini", value: payoff),
            ]
        default:
            return [
                InfoItem(label: "Son ödeme", value: due),
                InfoItem(label: "Asgari", value: moneyOrDash(account.minimumPayment)),
                InfoItem(label: "Planda bu ay", value: planned),
                InfoItem(label: "Kapanış tahmini", value: payoff),
            ]
        }
    }

    private func moneyOrDash(_ value: Decimal?) -> String {
        guard let value else { return "—" }
        return store.money(value)
    }

    // MARK: Eylemler

    private func uploadTitle(_ account: Account) -> String {
        account.kind == .loan ? "Döküm yükle" : "Ekstre yükle"
    }

    private func actionButtons(_ account: Account) -> some View {
        YBButtonRow {
            Button {
                router.present(.payment(account.id))
            } label: {
                Text("Ödeme kaydet").frame(maxWidth: .infinity)
            }
            .buttonStyle(.yb(.primary))
            .disabled(account.balance <= 0)

            if account.kind != .person && Capabilities.documentReading {
                Button {
                    router.tab = .assistant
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
            Button("Düzenle", systemImage: "pencil") { showEdit = true }
            Button("Ödeme kaydet") {
                router.present(.payment(account.id))
            }
            .disabled(account.balance <= 0)
            if account.kind != .person && Capabilities.documentReading {
                Button(uploadTitle(account)) {
                    router.tab = .assistant
                }
            }
            Button("Tüm hareketler") {
                var filter = TransactionFilter()
                filter.accountIDs = [account.id]
                router.transactionFilter = filter
                router.tab = .transactions
            }
            Divider()
            if account.isArchived {
                Button("Arşivden çıkar") {
                    store.setArchived(account.id, false)
                    router.showToast("Arşivden çıkarıldı")
                }
            } else {
                Button("Arşivle", role: .destructive) { confirmArchive = true }
            }
        } label: {
            Image(systemName: "ellipsis")
        }
        .accessibilityLabel("Daha fazla")
    }

    private func reconnect(_ account: Account) {
        var updated = account
        updated.connectionBroken = false
        store.updateAccount(updated)
        router.showToast("\(account.institution) yeniden bağlandı")
    }

    // MARK: Hareketler

    @ViewBuilder
    private func transactionsSection(_ account: Account) -> some View {
        let list = store.transactions
            .filter { $0.accountID == account.id || $0.toAccountID == account.id }
            .sorted { $0.date > $1.date }
        if list.isEmpty {
            YBEmptyState(systemImage: "list.bullet.rectangle",
                         title: "Hareket yok",
                         message: account.kind == .person
                            ? "Bu kişiye yaptığın ödemeler burada görünür."
                            : "Bu borca ait harcama ve ödemeler burada görünür.")
        } else {
            let groups = Dictionary(grouping: list) { AppClock.startOfMonth($0.date) }
            ForEach(groups.keys.sorted(by: >), id: \.self) { month in
                YBSectionHeader(title: Fmt.monthYear(month), trailing: statementCaption(account, month: month))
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

    private func statementCaption(_ account: Account, month: Date) -> String? {
        guard account.kind == .creditCard, let day = account.statementDay else { return nil }
        return "Kesim " + Fmt.dayMonth(PlanText.statementDate(day: day, in: month))
    }

    // MARK: Ekstreler (kart)

    private func statementsSection(_ account: Account) -> some View {
        let day = account.statementDay ?? 1
        let current = store.currentMonth
        let cut = PlanText.statementDate(day: day, in: current)
        let isCut = cut < AppClock.today
        let currentSubtitle: String = {
            var text = "Kesim " + Fmt.dayMonth(cut)
            if isCut, let due = account.nextPaymentDate { text += " · son ödeme " + Fmt.dayMonth(due) }
            if !isCut { text += " · açık dönem" }
            return text
        }()

        return VStack(alignment: .leading, spacing: YBSpace.s4) {
            YBList {
                YBRow(title: isCut ? "\(Fmt.monthYear(current)) ekstresi" : "\(Fmt.monthYear(current)) dönemi") {
                    YBIconBadge(systemImage: "doc.text")
                } subtitle: {
                    Text(currentSubtitle)
                } trailing: {
                    YBAmount(value: max(isCut ? (account.nextPaymentAmount ?? account.balance) : account.balance, 0))
                }
                .accessibilityElement(children: .combine)

                ForEach(1...3, id: \.self) { back in
                    let month = AppClock.addMonths(-back, to: current)
                    YBRow(title: "\(Fmt.monthYear(month)) ekstresi") {
                        YBIconBadge(systemImage: "doc.text")
                    } subtitle: {
                        Text("Kesim " + Fmt.dayMonth(PlanText.statementDate(day: day, in: month)))
                    } trailing: {
                        YBBadge(text: "Ödendi", systemImage: "checkmark.circle.fill", tone: .positive)
                    }
                    .accessibilityElement(children: .combine)
                }
            }
            Button {
                router.tab = .assistant
            } label: {
                Label("Yeni ekstre yükle", systemImage: "doc.badge.plus")
            }
            .buttonStyle(.yb(.text))
        }
    }

    // MARK: Taksitler (kredi)

    private func installmentsSection(_ account: Account) -> some View {
        let paid = account.installmentsPaid ?? 0
        let total = account.installmentsTotal ?? 0
        let left = max(total - paid, 0)
        let amount = account.nextPaymentAmount ?? account.minimumPayment ?? 0
        let start = account.nextPaymentDate ?? AppClock.today
        let count = min(6, left)

        return VStack(alignment: .leading, spacing: YBSpace.s4) {
            YBSectionHeader(title: "Sıradaki taksitler", trailing: "Kalan \(left) taksit")
            if count == 0 || account.balance <= 0 {
                YBEmptyState(systemImage: "checkmark.circle", title: "Taksit kalmadı", message: "Bu kredinin tüm taksitleri ödendi.")
            } else {
                YBList {
                    ForEach(0..<count, id: \.self) { k in
                        let date = AppClock.addMonths(k, to: start)
                        let days = AppClock.daysBetween(AppClock.today, date)
                        YBRow(title: "\(paid + 1 + k). taksit", strong: k == 0) {
                            DateTile(date: date, tone: k == 0 && days <= 7 ? .warning : .normal, compact: true)
                        } subtitle: {
                            Text(k == 0 ? dueText(days) : Fmt.dayMonthYear(date))
                        } trailing: {
                            YBAmount(value: amount)
                        }
                        .accessibilityElement(children: .combine)
                    }
                }
            }
        }
    }

    private func dueText(_ days: Int) -> String {
        switch days {
        case ..<0: "Gecikti"
        case 0: "Bugün"
        case 1: "Yarın"
        default: "\(days) gün sonra"
        }
    }

    // MARK: Bilgiler

    private func infoSection(_ account: Account) -> some View {
        YBList(separatorInset: YBSpace.s4) {
            ForEach(infoItems(account)) { item in
                YBValueRow(title: item.label, value: item.value, chevron: false)
                    .accessibilityElement(children: .combine)
            }
        }
    }

    private func infoItems(_ account: Account) -> [InfoItem] {
        let rate = PlanDebtInfo.rate(account)
        let rateText = rate > 0 ? PlanText.rate(rate) : "Faizsiz"
        var items: [InfoItem] = []
        switch account.kind {
        case .creditCard:
            items.append(InfoItem(label: "Kurum", value: account.institution))
            if let last = account.lastFour { items.append(InfoItem(label: "Kart numarası", value: "•••• " + last)) }
            if let limit = account.cardLimit {
                items.append(InfoItem(label: "Kart limiti", value: store.money(limit)))
                items.append(InfoItem(label: "Kullanılabilir", value: store.money(max(limit - max(account.balance, 0), 0))))
            }
            items.append(InfoItem(label: "Aylık faiz", value: rateText))
            if let day = account.statementDay { items.append(InfoItem(label: "Kesim günü", value: "Her ayın " + PlanText.possessive(day))) }
            if let due = account.nextPaymentDate { items.append(InfoItem(label: "Son ödeme", value: Fmt.dayMonthYear(due))) }
            if let minimum = account.minimumPayment { items.append(InfoItem(label: "Asgari ödeme", value: store.money(minimum))) }
        case .loan:
            items.append(InfoItem(label: "Kurum", value: account.institution))
            items.append(InfoItem(label: "Aylık faiz", value: rateText))
            if let amount = account.nextPaymentAmount ?? account.minimumPayment {
                items.append(InfoItem(label: "Taksit tutarı", value: store.money(amount)))
            }
            if let paid = account.installmentsPaid, let total = account.installmentsTotal {
                items.append(InfoItem(label: "Ödenen taksit", value: "\(paid)/\(total)"))
            }
            if let due = account.nextPaymentDate { items.append(InfoItem(label: "Sonraki taksit", value: Fmt.dayMonthYear(due))) }
            items.append(InfoItem(label: "Bağlantı", value: account.connectionBroken ? "Koptu" : "Bağlı"))
        default:
            items.append(InfoItem(label: "Kişi", value: account.name))
            items.append(InfoItem(label: "Faiz", value: rateText))
            items.append(InfoItem(label: "Son ödeme", value: account.nextPaymentDate.map(Fmt.dayMonthYear) ?? "Tarih yok"))
            if let note = account.note { items.append(InfoItem(label: "Not", value: note)) }
        }
        if let original = account.originalBalance {
            items.append(InfoItem(label: "Başlangıç borcu", value: store.money(original)))
        }
        return items
    }

    // MARK: Dipnot

    private func footnote(_ account: Account) -> some View {
        let rate = PlanDebtInfo.rate(account)
        let text: String
        if account.balance <= 0 {
            text = "Bu borç kapandı. Yeni harcama olursa plana yeniden eklenir."
        } else if rate > 0 {
            text = "Aylık faiz \(PlanText.rate(rate)). Bu ay yaklaşık \(store.money(PlanDebtInfo.monthlyInterest(account))) faiz işler."
        } else {
            text = "Faizsiz borç; kalan tutara faiz işlemez."
        }
        return VStack(alignment: .leading, spacing: 2) {
            Text(text)
                .font(.footnote)
                .foregroundStyle(.ybTextSecondary)
            if account.balance > 0 {
                SimulationNote()
            }
        }
        .fixedSize(horizontal: false, vertical: true)
    }
}

#Preview("Kart") {
    NavigationStack { DebtDetailView(accountID: MockData.ID.garanti) }
        .environment(AppStore(mode: .demo))
        .environment(Router())
}

#Preview("Kredi") {
    NavigationStack { DebtDetailView(accountID: MockData.ID.akbank) }
        .environment(AppStore(mode: .demo))
        .environment(Router())
}
