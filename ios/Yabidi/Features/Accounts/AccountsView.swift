import SwiftUI
import Charts

/// `YbAccounts`: net değer kartı (grafik, varlık/borç), bağlantı uyarısı ve türlere göre hesap grupları.
struct AccountsView: View {
    @Environment(AppStore.self) private var store
    @Environment(Router.self) private var router
    @Environment(\.accessibilityReduceMotion) private var reduceMotion
    @Environment(FinanceSync.self) private var financeSync: FinanceSync?
    @State private var reconnecting: Set<UUID> = []
    @State private var reconnectedCount = 0

    var body: some View {
        YBPage {
            if store.activeAccounts.isEmpty {
                YBEmptyState(systemImage: "wallet.bifold", title: "Henüz hesap yok",
                             message: "Banka hesabını, kartını ya da nakdini ekle; net değerin burada görünür.",
                             actionTitle: "Hesap ekle") { addAccount() }
            } else {
                netWorthCard
                ForEach(store.activeAccounts.filter(\.connectionBroken)) { account in
                    banner(for: account)
                }
                ForEach(groups) { group in
                    VStack(alignment: .leading, spacing: YBSpace.s4) {
                        YBSectionHeader(title: group.title, trailing: groupTotalText(group))
                        YBList {
                            ForEach(group.accounts) { account in
                                row(for: account)
                            }
                        }
                    }
                }
            }
        }
        .navigationTitle("Hesaplar")
        .navigationBarTitleDisplayMode(.large)
        .toolbar {
            ToolbarItemGroup(placement: .topBarTrailing) {
                YBHideAmountsButton()
            }
            ToolbarSpacer(.fixed, placement: .topBarTrailing)
            ToolbarItem(placement: .topBarTrailing) {
                YBToolbarAddButton("Hesap ekle", action: addAccount)
            }
        }
        .refreshable { await syncAccounts() }
        .sensoryFeedback(.selection, trigger: store.amountsHidden)
        .sensoryFeedback(.success, trigger: reconnectedCount)
    }

    // MARK: Net değer

    private var netWorthCard: some View {
        VStack(alignment: .leading, spacing: 10) {
            Text("Net değer").font(.subheadline).foregroundStyle(.ybTextSecondary)
            VStack(alignment: .leading, spacing: 0) {
                YBAmount(value: store.netWorth, style: .large)
                changeLine
            }
            AcctTrendChart(points: netWorthPoints, summary: chartSummary)
                .padding(.top, YBSpace.s1)
            HStack(alignment: .top, spacing: YBSpace.s3) {
                KVItem(label: "Varlıklar", value: store.money(store.assetsTotal))
                KVItem(label: "Borçlar", value: store.money(store.liabilitiesTotal))
            }
        }
        .ybCard(large: true)
    }

    private var changeLine: some View {
        let change = store.netWorthChangeThisMonth
        return HStack(spacing: YBSpace.s1) {
            Image(systemName: change >= 0 ? "arrow.up.right" : "arrow.down.right")
                .font(.caption.weight(.bold))
            Text(store.money(change, sign: .always) + " bu ay")
                .monospacedDigit()
        }
        .font(.footnote)
        .foregroundStyle(change >= 0 ? Color.ybPositive : Color.ybTextSecondary)
        .accessibilityElement(children: .combine)
    }

    /// Geçmiş ayların net değeri (sunucu) + bu ayın güncel net değeri.
    private var netWorthPoints: [AcctTrendPoint] {
        var items = store.history
            .filter { $0.month < store.currentMonth }
            .map { (month: $0.month, value: $0.netWorth) }
        items.append((month: store.currentMonth, value: store.netWorth))
        return items.enumerated().map { AcctTrendPoint(index: $0.offset, month: $0.element.month, value: $0.element.value) }
    }

    private var chartSummary: String {
        let points = netWorthPoints
        guard let first = points.first, let last = points.last, points.count > 1 else {
            return "Net değer " + Fmt.money(store.netWorth)
        }
        let trend = last.value >= first.value ? "yükseliyor" : "düşüyor"
        return "Net değer, \(Fmt.monthName(first.month)) \(Fmt.money(first.value, decimals: false)) ile "
            + "\(Fmt.monthName(last.month)) \(Fmt.money(last.value)) arasında \(trend)."
    }

    // MARK: Bağlantı uyarısı

    private func banner(for account: Account) -> some View {
        let busy = reconnecting.contains(account.id)
        return YBBanner(tone: .negative,
                        text: busy ? "\(account.institution) bağlantısı yenileniyor…" : "\(account.institution) bağlantısı koptu.",
                        actionTitle: busy ? nil : "Yeniden bağlan",
                        action: busy ? nil : { reconnect(account) })
            .overlay(alignment: .trailing) {
                if busy {
                    ProgressView()
                        .controlSize(.small)
                        .padding(.trailing, YBSpace.s4)
                        .accessibilityLabel("Bağlanıyor")
                }
            }
            .transition(reduceMotion ? .opacity : .opacity.combined(with: .move(edge: .top)))
    }

    /// Yeniden bağlanma sunucu işlemidir; bant, işlem sürerken "yenileniyor" der.
    private func reconnect(_ account: Account) {
        guard !reconnecting.contains(account.id) else { return }
        withAnimation(.easeOut(duration: 0.2)) { _ = reconnecting.insert(account.id) }
        let store = store
        let router = router
        Task {
            let done = await router.perform { try await store.perform(.reconnectAccount(account.id)) }
            withAnimation(reduceMotion ? .easeOut(duration: 0.2) : .smooth(duration: 0.35)) {
                _ = reconnecting.remove(account.id)
            }
            guard done else { return }
            reconnectedCount += 1
            router.showToast("\(account.institution) yeniden bağlandı")
        }
    }

    // MARK: Gruplar

    /// Gruplar, sıraları ve toplamları sunucudan (`accountGroups`).
    private var groups: [AccountGroupModel] {
        store.accountGroups.compactMap { group in
            let list = group.accountIDs.compactMap { store.account($0) }
            guard !list.isEmpty else { return nil }
            return AccountGroupModel(id: group.kind.rawValue, title: group.kind.groupTitle, accounts: list,
                                     total: group.total, isLiability: group.isLiability)
        }
    }

    private func groupTotalText(_ group: AccountGroupModel) -> String {
        group.isLiability ? store.money(group.total) + " borç" : store.money(group.total)
    }

    @ViewBuilder
    private func row(for account: Account) -> some View {
        switch account.kind {
        case .bank, .cash, .investment:
            NavigationLink(value: Route.accountDetail(account.id)) {
                AccountListRow(account: account)
            }
            .buttonStyle(.ybRow)
        case .creditCard, .loan:
            NavigationLink(value: Route.debtDetail(account.id)) {
                AccountListRow(account: account)
            }
            .buttonStyle(.ybRow)
        case .person:
            Button {
                router.openPlans(.debts)
            } label: {
                AccountListRow(account: account)
            }
            .buttonStyle(.ybRow)
        }
    }

    // MARK: Eylemler

    private func addAccount() {
        router.accountsPath.append(Route.addAccount)
    }

    /// Aşağı çekince görünüm sunucudan yenilenir (örnek veride yalnızca bekler).
    private func syncAccounts() async {
        if let financeSync {
            await financeSync.refresh()
        } else {
            try? await Task.sleep(for: .seconds(1.2))
        }
    }
}

private struct AccountGroupModel: Identifiable {
    let id: String
    let title: String
    let accounts: [Account]
    let total: Decimal
    let isLiability: Bool
}

// MARK: - Hesap satırı

private struct AccountListRow: View {
    @Environment(AppStore.self) private var store
    let account: Account

    var body: some View {
        YBRow(title: account.name) {
            YBAccountBadge(kind: account.kind)
        } subtitle: {
            subtitle
        } trailing: {
            VStack(alignment: .trailing, spacing: 2) {
                YBAmount(value: account.balance, currency: account.currency)
                if account.isLiability {
                    Text("borç").font(.footnote).foregroundStyle(.ybTextSecondary)
                } else if account.kind == .investment, let pct = account.monthChangePercent {
                    Text(changeText(pct))
                        .font(.footnote)
                        .monospacedDigit()
                        .foregroundStyle(pct >= 0 ? Color.ybPositive : Color.ybTextSecondary)
                }
            }
        }
        .accessibilityElement(children: .combine)
    }

    @ViewBuilder
    private var subtitle: some View {
        if account.connectionBroken {
            HStack(spacing: 6) {
                Text(account.institution)
                YBBadge(text: "Bağlantı koptu", systemImage: "xmark.circle", tone: .negative)
            }
        } else {
            switch account.kind {
            case .bank:
                Text(account.subtitle)
            case .cash:
                Text(account.note ?? "Elle güncelleniyor")
            case .investment:
                // Değerleme saati yalnızca örnek veride (gerçek modda değer elle girilir, saat tutulmaz).
                Text((account.note ?? account.institution) + (acctSyncTime(store).map { " · değer " + Fmt.time($0) } ?? ""))
            case .creditCard:
                dueLine(prefix: nil, label: "Son ödeme")
            case .loan:
                dueLine(prefix: account.institution, label: "Taksit")
            case .person:
                Text(account.note ?? account.institution)
            }
        }
    }

    /// Son ödeme: sunucunun tonuna göre 30 gün içindeyse `warning` rozet, geçtiyse `negative`, daha uzaksa düz metin;
    /// borç kapandıysa (ton yok) hesabın alt yazısı.
    @ViewBuilder
    private func dueLine(prefix: String?, label: String) -> some View {
        if let date = account.nextPaymentDate, let tone = store.accountStat(account.id)?.dueTone {
            switch tone {
            case .negative:
                HStack(spacing: 6) {
                    if let prefix { Text(prefix) }
                    YBBadge(text: Fmt.dayMonth(date), systemImage: "exclamationmark.circle.fill", tone: .negative)
                    Text("Gecikti")
                }
            case .warning:
                HStack(spacing: 6) {
                    if let prefix { Text(prefix) }
                    YBBadge(text: Fmt.dayMonth(date), systemImage: "calendar", tone: .warning)
                    Text(label)
                }
            case .neutral:
                Text([prefix, label + " " + Fmt.dayMonth(date)].compactMap { $0 }.joined(separator: " · "))
            }
        } else {
            Text(account.subtitle)
        }
    }

    private func changeText(_ pct: Double) -> String {
        let sign = pct > 0 ? "+" : (pct < 0 ? Fmt.minus : "")
        return sign + Fmt.percent(abs(pct), fraction: 1) + " bu ay"
    }
}

#Preview {
    NavigationStack {
        AccountsView()
            .ybRoutePreviewDestinations()
    }
    .environment(AppStore(mode: .demo))
    .environment(Router())
}

private extension View {
    /// Önizlemede push hedefleri (App/RouteDestinations önizleme derlemesinde de vardır; burada yalnızca hesap ekranları).
    func ybRoutePreviewDestinations() -> some View {
        navigationDestination(for: Route.self) { route in
            switch route {
            case .accountDetail(let id): AccountDetailView(accountID: id)
            case .addAccount: AddAccountView()
            default: Text("—")
            }
        }
    }
}
