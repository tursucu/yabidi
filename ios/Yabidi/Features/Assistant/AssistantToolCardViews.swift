import SwiftUI

// Sunucudaki asistanın araçlarıyla gelen kartlar (`AsstToolCards`): hedefe para, borç ödemesi ve hesap bilgisi onayı;
// bütçe, borç, hedef ve varlık özetleri; kriz anında destek kaynakları. Hepsi var olan AI kartı parçalarıyla
// (`AsstCardBox`, `AsstCardHead`, `AsstInnerRow`, `AsstCollapsedLine`) ve sunucunun görünümündeki rakamlarla çizilir.

// MARK: - Hedefe para ekleme

struct AsstGoalDepositCard: View {
    let deposit: AsstGoalDeposit
    let status: AsstCardStatus
    let messageID: UUID
    @Environment(AppStore.self) private var store
    @Environment(Router.self) private var router
    @Environment(AssistantModel.self) private var model

    var body: some View {
        let goal = store.goal(deposit.goalID)
        let name = goal?.name ?? String(localized: "Hedef")
        switch status {
        case .pending:
            AsstCardBox {
                AsstCardHead(title: Text("Hedefe para ekleyeyim mi?")) {
                    YBBadge(text: "AI", systemImage: "sparkles", tone: .ai)
                }
                YBList(style: .inset, radius: YBRadius.md, verticalPadding: YBSpace.s1) {
                    AsstInnerRow(title: name) {
                        YBIconBadge(systemImage: goal?.symbol ?? "target", fg: .ybPrimary, bg: .ybPrimarySoft)
                    } subtitle: {
                        if let goal {
                            Text(verbatim: store.money(goal.saved, decimals: false) + " / " + store.money(goal.target, decimals: false))
                        }
                    } trailing: {
                        YBAmount(value: deposit.amount, sign: .always, colorPositive: true)
                    }
                    .accessibilityElement(children: .combine)
                }
                YBFlowLayout {
                    Button {
                        model.confirmGoalDeposit(messageID, store: store, router: router)
                    } label: {
                        Text("Onayla").ybBusy(model.isBusy(messageID))
                    }
                    .buttonStyle(.yb(.primary, size: .compact))
                    .disabled(goal == nil || model.isBusy(messageID))
                    Button("Vazgeç") { model.dismissProposal(messageID) }
                        .buttonStyle(.yb(.text, size: .compact))
                }
            }
        case .applied:
            AsstCollapsedLine(title: name, amount: store.money(deposit.amount, sign: .always), amountColor: .ybPositive,
                              badge: YBBadge(text: String(localized: "Eklendi"), systemImage: "checkmark.circle.fill", tone: .positive))
        default:
            AsstCollapsedLine(title: name, amount: store.money(deposit.amount, sign: .always), amountColor: .ybTextSecondary,
                              badge: YBBadge(text: String(localized: "Vazgeçildi"), tone: .neutral), muted: true)
        }
    }
}

// MARK: - Borç ödemesi

struct AsstDebtPaymentCard: View {
    let payment: AsstDebtPayment
    let status: AsstCardStatus
    let messageID: UUID
    @Environment(AppStore.self) private var store
    @Environment(Router.self) private var router
    @Environment(AssistantModel.self) private var model

    var body: some View {
        let debt = store.account(payment.debtID)
        let name = debt?.name ?? String(localized: "Borç")
        switch status {
        case .pending:
            AsstCardBox {
                AsstCardHead(title: Text("Ödemeyi kaydedeyim mi?")) {
                    YBBadge(text: "AI", systemImage: "sparkles", tone: .ai)
                }
                YBList(style: .inset, radius: YBRadius.md, verticalPadding: YBSpace.s1) {
                    AsstInnerRow(title: name) {
                        YBAccountBadge(kind: debt?.kind ?? .creditCard)
                    } subtitle: {
                        Text(subtitle)
                    } trailing: {
                        if let amount = payment.amount {
                            YBAmount(value: amount, sign: .never)
                        }
                    }
                    .accessibilityElement(children: .combine)
                }
                YBFlowLayout {
                    Button {
                        model.confirmDebtPayment(messageID, store: store, router: router)
                    } label: {
                        (payment.amount == nil ? Text("Ödeme ekranını aç") : Text("Onayla")).ybBusy(model.isBusy(messageID))
                    }
                    .buttonStyle(.yb(.primary, size: .compact))
                    .disabled(debt == nil || model.isBusy(messageID))
                    Button("Vazgeç") { model.dismissProposal(messageID) }
                        .buttonStyle(.yb(.text, size: .compact))
                }
            }
        case .applied:
            AsstCollapsedLine(title: name, amount: payment.amount.map { store.money($0, sign: .never) },
                              badge: YBBadge(text: String(localized: "Kaydedildi"), systemImage: "checkmark.circle.fill", tone: .positive))
        default:
            AsstCollapsedLine(title: name, amount: payment.amount.map { store.money($0, sign: .never) }, amountColor: .ybTextSecondary,
                              badge: YBBadge(text: String(localized: "Vazgeçildi"), tone: .neutral), muted: true)
        }
    }

    /// "Maaş hesabından · bugün" ya da tutar yoksa ödeme ekranında seçileceği.
    private var subtitle: String {
        guard payment.amount != nil else { return String(localized: "Tutarı ödeme ekranında seçersin") }
        let source = AssistantModel.paymentSource(store).map { PlanText.ablative($0.name) }
        return [source, String(localized: "bugün")].compactMap { $0 }.joined(separator: " · ")
    }
}

// MARK: - Hesap bilgisi

struct AsstAccountUpdateCard: View {
    let update: AsstAccountUpdate
    let status: AsstCardStatus
    let messageID: UUID
    @Environment(AppStore.self) private var store
    @Environment(Router.self) private var router
    @Environment(AssistantModel.self) private var model

    var body: some View {
        let account = store.account(update.accountID)
        let name = account?.name ?? String(localized: "Hesap")
        switch status {
        case .pending:
            AsstCardBox {
                AsstCardHead(title: Text("Hesap bilgisini güncelleyeyim mi?")) {
                    YBBadge(text: "AI", systemImage: "sparkles", tone: .ai)
                }
                YBList(style: .inset, radius: YBRadius.md, verticalPadding: YBSpace.s1) {
                    AsstInnerRow(title: name) {
                        YBAccountBadge(kind: account?.kind ?? .creditCard)
                    } subtitle: {
                        Text(account?.subtitle ?? "")
                    } trailing: {
                        EmptyView()
                    }
                    .accessibilityElement(children: .combine)
                    ForEach(changes, id: \.label) { change in
                        YBValueRow(title: change.label, value: change.value, chevron: false)
                    }
                }
                YBFlowLayout {
                    Button {
                        model.confirmAccountUpdate(messageID, store: store, router: router)
                    } label: {
                        Text("Onayla").ybBusy(model.isBusy(messageID))
                    }
                    .buttonStyle(.yb(.primary, size: .compact))
                    .disabled(account == nil || model.isBusy(messageID))
                    Button("Vazgeç") { model.dismissProposal(messageID) }
                        .buttonStyle(.yb(.text, size: .compact))
                }
            }
        case .applied:
            AsstCollapsedLine(title: name,
                              badge: YBBadge(text: String(localized: "Güncellendi"), systemImage: "checkmark.circle.fill", tone: .positive))
        default:
            AsstCollapsedLine(title: name, badge: YBBadge(text: String(localized: "Vazgeçildi"), tone: .neutral), muted: true)
        }
    }

    private var changes: [(label: String, value: String)] {
        var rows: [(label: String, value: String)] = []
        if let lastFour = update.lastFour { rows.append((String(localized: "Son dört hane"), "•••• " + lastFour)) }
        if let limit = update.cardLimit { rows.append((String(localized: "Kart limiti"), store.money(limit, decimals: false))) }
        if let percent = update.minimumPaymentPercent {
            rows.append((String(localized: "Asgari ödeme oranı"), Fmt.percent(percent.doubleValue, fraction: percent == percent.rounded(0) ? 0 : 2)))
        }
        return rows
    }
}

// MARK: - Bütçe

/// `show_budget`: bu ayın bütçesi ya da tek kategori. Değerler sunucunun bütçe durumundan.
struct AsstBudgetOverviewCard: View {
    let focus: Category?
    @Environment(AppStore.self) private var store
    @Environment(Router.self) private var router

    var body: some View {
        AsstCardBox {
            if let focus, let status = store.budgetStatuses.first(where: { $0.category == focus }) {
                AsstCardHead(title: Text("\(focus.title) bütçesi")) { YBCategoryBadge(category: focus) }
                statusBlock(spent: status.spent, limit: status.limit, remaining: status.remaining,
                            progress: status.progress, state: status.state)
            } else if store.budgetLimitTotal > 0 {
                AsstCardHead(title: Text("\(Fmt.monthName(store.currentMonth)) bütçesi"))
                statusBlock(spent: store.budgetSpentTotal, limit: store.budgetLimitTotal, remaining: store.budgetRemaining,
                            progress: store.budgetProgress, state: store.budgetState)
                let lines = store.budgetStatuses.filter { $0.state == .over || $0.state == .warning }
                    .sorted { $0.progress > $1.progress }
                    .prefix(3)
                if !lines.isEmpty {
                    YBList(style: .inset, radius: YBRadius.md, verticalPadding: YBSpace.s1) {
                        ForEach(Array(lines)) { line in
                            AsstInnerRow(title: line.category.title) {
                                YBCategoryBadge(category: line.category)
                            } subtitle: {
                                Text(Fmt.percent(line.progress * 100))
                                    .foregroundStyle(line.state == .over ? Color.ybNegative : Color.ybTextSecondary)
                            } trailing: {
                                Text(line.state == .over
                                     ? String(localized: "\(store.money(line.remaining, sign: .never, decimals: false)) aştı")
                                     : String(localized: "\(store.money(line.remaining, decimals: false)) kaldı"))
                                    .font(.footnote.weight(.semibold))
                                    .monospacedDigit()
                                    .foregroundStyle(line.state == .over ? Color.ybNegative : Color.ybText)
                            }
                            .accessibilityElement(children: .combine)
                        }
                    }
                }
            } else {
                AsstCardHead(title: Text("Bütçe"))
                Text("Henüz bir bütçe yok. Planlar’dan aylık bütçe kurabilirsin.")
                    .font(.callout)
                    .foregroundStyle(.ybText)
                    .fixedSize(horizontal: false, vertical: true)
            }
            AsstCardLink(title: String(localized: "Bütçeyi aç")) { router.openPlans(.budget) }
        }
    }

    private func statusBlock(spent: Decimal, limit: Decimal, remaining: Decimal, progress: Double, state: BudgetState) -> some View {
        VStack(alignment: .leading, spacing: 6) {
            HStack(alignment: .firstTextBaseline) {
                Text("Bu ay harcanan").font(.footnote).foregroundStyle(.ybTextSecondary)
                Spacer(minLength: YBSpace.s2)
                Text(verbatim: store.money(spent, decimals: false) + " / " + store.money(limit, decimals: false))
                    .font(.footnote.weight(.semibold))
                    .monospacedDigit()
                    .foregroundStyle(state == .over ? Color.ybNegative : Color.ybText)
            }
            YBProgressBar(value: progress, state: state)
            Text(remaining < 0
                 ? String(localized: "\(store.money(remaining, sign: .never, decimals: false)) aşıldı")
                 : String(localized: "\(store.money(remaining, decimals: false)) kaldı"))
                .font(.footnote)
                .foregroundStyle(remaining < 0 ? Color.ybNegative : Color.ybTextSecondary)
        }
        .accessibilityElement(children: .combine)
    }
}

// MARK: - Borçlar

/// `show_debts`: toplam borç, sıradaki ödeme ve kayıtlı planla borçsuz olma tarihi (hepsi sunucudan).
struct AsstDebtsOverviewCard: View {
    @Environment(AppStore.self) private var store
    @Environment(Router.self) private var router

    var body: some View {
        AsstCardBox {
            AsstCardHead(title: Text("Borçların"))
            if store.liabilitiesTotal > 0 {
                AsstAdaptiveGrid {
                    KVItem(label: String(localized: "Toplam borç"), value: store.money(store.liabilitiesTotal))
                    if let plan = store.debtPlan, plan.isFeasible {
                        KVItem(label: String(localized: "Borçsuz"), value: Fmt.monthYear(plan.debtFreeDate))
                    }
                }
                if let next = store.upcomingPayments.first {
                    YBList(style: .inset, radius: YBRadius.md, verticalPadding: YBSpace.s1) {
                        AsstInnerRow(title: next.title) {
                            YBAccountBadge(kind: next.kind)
                        } subtitle: {
                            Text("Sıradaki ödeme · \(Fmt.dayMonth(next.date))")
                        } trailing: {
                            YBAmount(value: next.amount, sign: .never)
                        }
                        .accessibilityElement(children: .combine)
                    }
                }
                if store.debtPlan != nil { AsstNoteLine() }
            } else {
                Text("Kayıtlı bir borcun görünmüyor.")
                    .font(.callout)
                    .foregroundStyle(.ybText)
            }
            AsstCardLink(title: String(localized: "Borç planını aç")) { router.openPlans(.debts) }
        }
    }
}

// MARK: - Hedefler

/// `show_goals`: aktif hedefler ve ilerlemesi (sunucunun hedef durumu); istenen hedef öne çıkar.
struct AsstGoalsOverviewCard: View {
    let focus: UUID?
    @Environment(AppStore.self) private var store
    @Environment(Router.self) private var router

    private var goals: [Goal] {
        var list = store.activeGoals
        if let focus, let index = list.firstIndex(where: { $0.id == focus }) {
            list.insert(list.remove(at: index), at: 0)
        } else if let focus, let goal = store.goal(focus) {
            list.insert(goal, at: 0)
        }
        return Array(list.prefix(3))
    }

    var body: some View {
        AsstCardBox {
            AsstCardHead(title: Text("Hedeflerin"))
            if goals.isEmpty {
                Text("Aktif bir hedefin yok.")
                    .font(.callout)
                    .foregroundStyle(.ybText)
            } else {
                YBList(style: .inset, radius: YBRadius.md, verticalPadding: YBSpace.s1) {
                    ForEach(goals) { goal in
                        let status = store.goalStatus(goal.id)
                        AsstInnerRow(title: goal.name) {
                            YBIconBadge(systemImage: goal.symbol, fg: .ybPrimary, bg: .ybPrimarySoft)
                        } subtitle: {
                            Text(verbatim: store.money(goal.saved, decimals: false) + " / " + store.money(goal.target, decimals: false))
                        } trailing: {
                            Text(Fmt.percent((status?.progress ?? 0) * 100))
                                .font(.footnote.weight(.semibold))
                                .monospacedDigit()
                                .foregroundStyle(status?.isCompleted == true ? Color.ybPositive : Color.ybText)
                        }
                        .accessibilityElement(children: .combine)
                    }
                }
            }
            AsstCardLink(title: String(localized: "Hedeflere git")) { router.openPlans(.goals) }
        }
    }
}

// MARK: - Varlıklar

/// `show_portfolio`: varlık hesapları ve toplamdaki payı (sunucu). Ürün önerisi yok.
struct AsstPortfolioCard: View {
    @Environment(AppStore.self) private var store
    @Environment(Router.self) private var router

    var body: some View {
        let assets = store.assetAccounts.filter { $0.balance > 0 }.sorted { $0.balance > $1.balance }
        AsstCardBox {
            AsstCardHead(title: Text("Varlıkların"))
            AsstAdaptiveGrid {
                KVItem(label: String(localized: "Toplam"), value: store.money(store.assetsTotal))
            }
            if !assets.isEmpty {
                YBList(style: .inset, radius: YBRadius.md, verticalPadding: YBSpace.s1) {
                    ForEach(assets.prefix(4)) { account in
                        AsstInnerRow(title: account.name) {
                            YBAccountBadge(kind: account.kind)
                        } subtitle: {
                            Text(Fmt.percent((store.accountStat(account.id)?.assetShare ?? 0) * 100))
                        } trailing: {
                            YBAmount(value: account.balance, currency: account.currency, sign: .never, decimals: false)
                        }
                        .accessibilityElement(children: .combine)
                    }
                }
            }
            AsstCardLink(title: String(localized: "Hesaplarım")) { router.tab = .accounts }
        }
    }
}

// MARK: - Destek kaynakları

/// Kriz anındaki destek metni. Model numara yazmaz; numaralar ve kurumlar burada, ülkeye göre durur. Kurucunun
/// onaylayacağı metin ve yayından önce yeniden doğrulanacak numaralar: design/open-questions.md (Sohbet ve ses).
enum AsstSupportResources {
    struct Line {
        let text: String
        /// Aranacak numara (yalnızca doğrulanmış acil ve kriz hatları).
        var phone: String?
        var phoneTitle: String?
    }

    static func title(_ kind: AsstSupportKind) -> String {
        switch kind {
        case .selfharm: String(localized: "Yalnız değilsin")
        case .gambling: String(localized: "Destek istemek güç ister")
        case .debt: String(localized: "Bu yükü tek başına taşımak zorunda değilsin")
        }
    }

    static func message(_ kind: AsstSupportKind) -> String {
        switch kind {
        case .selfharm:
            String(localized: "Kendine zarar verme düşüncelerin varsa şimdi güvendiğin biriyle konuş. Acil bir durumda hemen yardım iste.")
        case .gambling:
            String(localized: "Kumar kontrolden çıktığında ücretsiz ve gizli profesyonel destek alabilirsin. Güvendiğin biriyle konuşmak da iyi bir ilk adım.")
        case .debt:
            String(localized: "Bankanla ödeme seçeneklerini konuşabilir ya da bağımsız bir borç danışmanından destek alabilirsin.")
        }
    }

    /// Bölgeye göre ek satır: kriz hattı ya da borç danışma kurumu (docs/decisions/markets-and-localization.md).
    static func line(_ kind: AsstSupportKind, region: String? = Locale.current.region?.identifier) -> Line? {
        switch kind {
        case .selfharm:
            switch region {
            case "US", "CA": return Line(text: String(localized: "Kriz hattı: 988 (arama ya da mesaj)"), phone: "988",
                                         phoneTitle: String(localized: "988’i ara"))
            case "GB": return Line(text: String(localized: "Samaritans: 116 123"), phone: "116123",
                                   phoneTitle: String(localized: "Samaritans’ı ara"))
            case "DE": return Line(text: String(localized: "TelefonSeelsorge: 0800 111 0 111"), phone: "08001110111",
                                   phoneTitle: String(localized: "TelefonSeelsorge’u ara"))
            default: return Line(text: String(localized: "Acil durumda: 112"), phone: "112",
                                 phoneTitle: String(localized: "112’yi ara"))
            }
        case .debt:
            switch region {
            case "US": return Line(text: String(localized: "Kâr amacı gütmeyen borç danışmanlığı: NFCC"))
            case "CA": return Line(text: String(localized: "Kâr amacı gütmeyen borç danışmanlığı: Credit Counselling Canada"))
            case "GB": return Line(text: String(localized: "Ücretsiz borç danışmanlığı: StepChange"))
            case "DE": return Line(text: String(localized: "Ücretsiz borç danışmanlığı: Schuldnerberatung"))
            default: return nil
            }
        case .gambling:
            return nil
        }
    }

    /// Sesli sohbette söylenen hâli.
    static func spoken(_ kind: AsstSupportKind) -> String {
        var parts = [title(kind), message(kind)]
        if let line = line(kind) { parts.append(line.text) }
        return AsstText.sentences(parts)
    }
}

struct AsstSupportCard: View {
    let kind: AsstSupportKind

    var body: some View {
        let line = AsstSupportResources.line(kind)
        AsstCardBox {
            HStack(alignment: .top, spacing: YBSpace.s3) {
                InsightIcon(systemImage: kind == .selfharm ? "heart" : "hand.raised")
                VStack(alignment: .leading, spacing: YBSpace.s1) {
                    Text(AsstSupportResources.title(kind))
                        .font(.headline)
                        .foregroundStyle(.ybText)
                        .accessibilityAddTraits(.isHeader)
                    Text(AsstSupportResources.message(kind))
                        .font(.subheadline)
                        .foregroundStyle(.ybTextSecondary)
                    if let line {
                        Text(line.text)
                            .font(.subheadline.weight(.semibold))
                            .foregroundStyle(.ybText)
                    }
                }
                .fixedSize(horizontal: false, vertical: true)
            }
            if let line, let phone = line.phone, let url = URL(string: "tel:" + phone) {
                Link(destination: url) {
                    Label(line.phoneTitle ?? phone, systemImage: "phone")
                }
                .buttonStyle(.yb(.secondary, size: .compact))
            }
        }
    }
}

// MARK: - Kart bağlantısı

/// Kartın altındaki `yb-link` (ör. "Bütçeyi aç"); dokunma alanı 44 pt, yerleşimi büyütmeden.
struct AsstCardLink: View {
    let title: String
    let action: () -> Void

    var body: some View {
        Button(title, action: action)
            .font(.subheadline.weight(.semibold))
            .foregroundStyle(.ybPrimary)
            .padding(.vertical, 12)
            .contentShape(Rectangle())
            .padding(.vertical, -12)
    }
}
