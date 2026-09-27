import SwiftUI
import Charts

// MARK: - Kart yönlendirici

/// AI kartları (`yb-ai`): onay (tekli/çoklu), öneri, simülasyon, özet, okunuyor, okunamadı.
struct AsstCardView: View {
    let card: AsstCard
    let messageID: UUID

    var body: some View {
        switch card.kind {
        case .monthOverview:
            AsstMonthOverviewCard()
        case .spendingSummary:
            AsstSpendingSummaryCard()
        case .reading(let reading):
            AsstReadingCard(reading: reading)
        case .receiptError:
            AsstReceiptErrorCard()
        case .confirm(let confirm):
            if card.status == .pending {
                AsstConfirmCard(confirm: confirm, messageID: messageID)
            } else {
                AsstConfirmResult(confirm: confirm, status: card.status)
            }
        case .simulation(let simulation):
            AsstSimulationCard(simulation: simulation, status: card.status, messageID: messageID)
        case .suggestion(let suggestion):
            if card.status == .pending {
                AsstSuggestionCard(suggestion: suggestion, messageID: messageID)
            } else {
                AsstSuggestionResult(suggestion: suggestion, status: card.status)
            }
        case .goalDeposit(let deposit):
            AsstGoalDepositCard(deposit: deposit, status: card.status, messageID: messageID)
        case .debtPayment(let payment):
            AsstDebtPaymentCard(payment: payment, status: card.status, messageID: messageID)
        case .accountUpdate(let update):
            AsstAccountUpdateCard(update: update, status: card.status, messageID: messageID)
        case .budgetOverview(let category):
            AsstBudgetOverviewCard(focus: category)
        case .debtsOverview:
            AsstDebtsOverviewCard()
        case .goalsOverview(let focus):
            AsstGoalsOverviewCard(focus: focus)
        case .portfolio:
            AsstPortfolioCard()
        case .support(let kind):
            AsstSupportCard(kind: kind)
        }
    }
}

// MARK: - Ortak parçalar

/// `yb-ai`: `surface`, 1 pt `border`, köşe 24, iç boşluk 16, öğeler arası 12.
struct AsstCardBox<Content: View>: View {
    @ViewBuilder var content: Content

    var body: some View {
        VStack(alignment: .leading, spacing: YBSpace.s3) { content }
            .ybCard(large: true, padding: YBSpace.s4)
            .accessibilityElement(children: .contain)
    }
}

/// `yb-ai-head`: avatar + başlık + sağda rozet ya da meta.
struct AsstCardHead<Trailing: View>: View {
    let title: Text
    @ViewBuilder var trailing: Trailing

    var body: some View {
        HStack(spacing: YBSpace.s2) {
            AssistantAvatar()
            title
                .font(.headline)
                .foregroundStyle(.ybText)
                .fixedSize(horizontal: false, vertical: true)
                .accessibilityAddTraits(.isHeader)
            Spacer(minLength: YBSpace.s2)
            trailing
        }
    }
}

extension AsstCardHead where Trailing == EmptyView {
    init(title: Text) {
        self.init(title: title) { EmptyView() }
    }
}

/// `yb-ai-inner .yb-row`: en az 48 pt, dikey 8 pt.
struct AsstInnerRow<Leading: View, Subtitle: View, Trailing: View>: View {
    let title: String
    @ViewBuilder var leading: Leading
    @ViewBuilder var subtitle: Subtitle
    @ViewBuilder var trailing: Trailing

    var body: some View {
        HStack(spacing: YBSpace.s3) {
            leading
            VStack(alignment: .leading, spacing: 2) {
                Text(title).font(.body).foregroundStyle(.ybText).lineLimit(2)
                subtitle.font(.footnote).foregroundStyle(.ybTextSecondary)
            }
            .frame(maxWidth: .infinity, alignment: .leading)
            trailing
        }
        .padding(.horizontal, YBSpace.s4)
        .padding(.vertical, YBSpace.s2)
        .frame(minHeight: 48)
        .contentShape(Rectangle())
    }
}

/// İki sütun (büyük yazı boyutlarında alt alta).
struct AsstAdaptiveGrid<Content: View>: View {
    @ViewBuilder var content: Content
    @Environment(\.dynamicTypeSize) private var typeSize

    var body: some View {
        if typeSize.isAccessibilitySize {
            VStack(alignment: .leading, spacing: YBSpace.s3) { content }
        } else {
            LazyVGrid(columns: [GridItem(.flexible(), spacing: YBSpace.s3, alignment: .topLeading),
                                GridItem(.flexible(), spacing: YBSpace.s3, alignment: .topLeading)],
                      alignment: .leading, spacing: YBSpace.s3) { content }
        }
    }
}

struct AsstBullet: Hashable {
    let symbol: String
    let text: String
}

/// `yb-benefits`: nötr 32 pt ikon karolu madde listesi.
struct AsstBulletList: View {
    let items: [AsstBullet]

    var body: some View {
        VStack(alignment: .leading, spacing: YBSpace.s2) {
            ForEach(items, id: \.self) { item in
                YBBenefitRow(systemImage: item.symbol, text: Text(item.text), primary: false)
            }
        }
        .padding(.top, YBSpace.s1)
    }
}

/// `yb-link` "Raporu aç" (dokunma alanı 44 pt, yerleşimi büyütmeden).
struct AsstReportLink: View {
    @Environment(Router.self) private var router

    var body: some View {
        Button(.assistantCardOpenReport) { router.open(.report, in: .home) }
            .font(.subheadline.weight(.semibold))
            .foregroundStyle(.ybPrimary)
            .padding(.vertical, 12)
            .contentShape(Rectangle())
            .padding(.vertical, -12)
    }
}

/// Özet kartlarındaki içgörü cümleleri (rakamlar mağazadan).
enum AsstInsights {
    /// "Yeme-içme %82, Eğlence 220 ₺ aşıldı"
    static func budgetAlert(_ store: AppStore) -> String? {
        let alert = store.topBudgetAlert
        let over = alert.over.map {
            // Aşım: sunucunun kalan tutarı (eksi) işaretsiz.
            String(localized: .assistantInsightBudgetOver(categoryName: $0.category.title,
                                                          overAmount: store.money($0.remaining, sign: .never, decimals: false)))
        }
        guard let warning = alert.warning else { return over }
        let percent = Fmt.percent(warning.progress * 100)
        guard let over else {
            return String(localized: .assistantInsightBudgetWarningOnly(categoryName: warning.category.title, percentUsed: percent))
        }
        return String(localized: .assistantInsightBudgetWarningPart(categoryName: warning.category.title, percentUsed: percent))
            + ", " + over
    }

    /// "Garanti Bonus planda, 12 Eki’de 2.190 ₺"
    static func upcomingPayment(_ store: AppStore) -> String? {
        let payments = store.upcomingPayments
        guard let payment = payments.first(where: { store.account($0.accountID)?.kind == .creditCard }) ?? payments.first else {
            return nil
        }
        // Türkçede bulunma ekiyle ("12 Eki’de"); diğer dillerde tarih.
        let day = Fmt.dayMonth(payment.date) + (L10n.isTurkish ? "’" + AsstTurkish.locativeSuffix(month: payment.date) : "")
        let amount = store.money(payment.amount, currency: store.currency(ofAccount: payment.accountID), decimals: false)
        return String(localized: .assistantInsightUpcomingPayment(accountName: payment.title, amount: amount, dueDate: day))
    }

    /// "Geçen aya göre %7 daha az harcadın"
    static func trend(_ store: AppStore) -> AsstBullet? {
        guard store.history.last != nil else { return nil }
        let change = store.expenseChangeVsLastMonth * 100
        let percent = Fmt.percent(abs(change))
        if abs(change) < 0.5 {
            return AsstBullet(symbol: "equal", text: String(localized: .assistantInsightTrendSame))
        }
        return change < 0
            ? AsstBullet(symbol: "chart.line.downtrend.xyaxis", text: String(localized: .assistantInsightTrendDown(percentChange: percent)))
            : AsstBullet(symbol: "chart.line.uptrend.xyaxis", text: String(localized: .assistantInsightTrendUp(percentChange: percent)))
    }
}

// MARK: - Özet kartları

/// Açılıştaki "Eylül özeti".
private struct AsstMonthOverviewCard: View {
    @Environment(AppStore.self) private var store

    var body: some View {
        AsstCardBox {
            AsstCardHead(title: Text(.assistantCardMonthOverviewTitle(monthName: Fmt.monthName(store.currentMonth)))) {
                Text(verbatim: "1–" + Fmt.dayMonth(AppClock.today))
                    .font(.footnote)
                    .foregroundStyle(.ybTextSecondary)
            }
            AsstAdaptiveGrid {
                KVItem(label: String(localized: .commonIncome), value: store.money(store.monthIncome, sign: .always), valueColor: .ybPositive)
                KVItem(label: String(localized: .commonExpense), value: store.money(-store.monthExpense, sign: .always))
            }
            let bullets = [
                AsstInsights.budgetAlert(store).map { AsstBullet(symbol: "exclamationmark.triangle", text: $0) },
                AsstInsights.upcomingPayment(store).map { AsstBullet(symbol: "creditcard", text: $0) },
            ].compactMap { $0 }
            if !bullets.isEmpty {
                AsstBulletList(items: bullets)
            }
            AsstReportLink()
        }
    }
}

/// "Bu ay nereye harcadım?": dört rakam, en büyük üç kategori, en fazla üç madde.
private struct AsstSpendingSummaryCard: View {
    @Environment(AppStore.self) private var store

    private var topCategories: [(category: Category, spent: Decimal)] {
        Category.expenseCases
            .map { (category: $0, spent: store.spent($0)) }
            .filter { $0.spent > 0 }
            .sorted { $0.spent > $1.spent }
            .prefix(3)
            .map { $0 }
    }

    var body: some View {
        AsstCardBox {
            AsstCardHead(title: Text(.assistantCardSpendingSummaryTitle(monthName: Fmt.monthName(store.currentMonth)))) {
                Text(verbatim: "1–" + Fmt.dayMonth(AppClock.today))
                    .font(.footnote)
                    .foregroundStyle(.ybTextSecondary)
            }
            AsstAdaptiveGrid {
                KVItem(label: String(localized: .commonIncome), value: store.money(store.monthIncome, sign: .always), valueColor: .ybPositive)
                KVItem(label: String(localized: .commonExpense), value: store.money(-store.monthExpense, sign: .always))
                KVItem(label: String(localized: .assistantCardSpendingSummaryNet), value: store.money(store.monthNet, sign: .always),
                       valueColor: store.monthNet > 0 ? .ybPositive : .ybText)
                KVItem(label: String(localized: .assistantCardSpendingSummaryBudgetLeft), value: store.money(store.budgetRemaining))
            }
            if !topCategories.isEmpty {
                YBList(style: .inset, radius: YBRadius.md, verticalPadding: YBSpace.s1) {
                    ForEach(topCategories, id: \.category) { entry in
                        AsstInnerRow(title: entry.category.title) {
                            YBCategoryBadge(category: entry.category)
                        } subtitle: {
                            Text(shareText(entry.category))
                        } trailing: {
                            YBAmount(value: entry.spent, sign: .never)
                        }
                        .accessibilityElement(children: .combine)
                    }
                }
            }
            let bullets = [
                AsstInsights.trend(store),
                AsstInsights.budgetAlert(store).map { AsstBullet(symbol: "exclamationmark.triangle", text: $0) },
            ].compactMap { $0 }
            if !bullets.isEmpty {
                AsstBulletList(items: bullets)
            }
            AsstReportLink()
        }
    }

    /// "Giderin %39’u": kategorinin ayın giderindeki payı sunucudan.
    private func shareText(_ category: Category) -> String {
        guard let share = store.categorySpend(category)?.share, store.monthExpense > 0 else { return "" }
        let percent = share * 100
        // Türkçede iyelik ekiyle: "Giderin %39’u".
        let text = L10n.isTurkish ? Fmt.percent(percent) + "’" + AsstTurkish.possessiveSuffix(Int(percent.rounded()))
                                  : Fmt.percent(percent)
        return String(localized: .assistantCardSpendingSummaryCategoryShare(share: text))
    }
}

// MARK: - Belge okuma

/// İskeletli "Fiş okunuyor" / "Ekstre okunuyor".
private struct AsstReadingCard: View {
    let reading: AsstReading

    var body: some View {
        AsstCardBox {
            AsstCardHead(title: reading == .receipt ? Text(.assistantCardReadingReceipt) : Text(.assistantCardReadingStatement)) {
                ProgressView().controlSize(.small)
            }
            YBList(style: .inset, radius: YBRadius.md, verticalPadding: YBSpace.s1) {
                ForEach(0..<(reading == .receipt ? 1 : 3), id: \.self) { index in
                    HStack(spacing: YBSpace.s3) {
                        AsstSkeleton(width: 32, height: 32, radius: YBRadius.sm)
                        VStack(alignment: .leading, spacing: 6) {
                            AsstSkeleton(width: index == 1 ? 96 : 128, height: 12)
                            AsstSkeleton(width: 84, height: 10)
                        }
                        Spacer(minLength: YBSpace.s2)
                        AsstSkeleton(width: 64, height: 14)
                    }
                    .padding(.horizontal, YBSpace.s4)
                    .padding(.vertical, YBSpace.s2)
                    .frame(minHeight: 48)
                }
            }
            HStack(spacing: YBSpace.s2) {
                AsstSkeleton(width: 84, height: 32, radius: YBRadius.md, fill: .ybSurface2)
                AsstSkeleton(width: 76, height: 32, radius: YBRadius.md, fill: .ybSurface2)
            }
        }
        .accessibilityElement(children: .ignore)
        .accessibilityLabel(reading == .receipt ? Text(.assistantCardReadingReceipt) : Text(.assistantCardReadingStatement))
        .accessibilityAddTraits(.updatesFrequently)
    }
}

/// `YbReceiptError`: neden + üç ipucu + "Tekrar çek" / "Elle gir".
private struct AsstReceiptErrorCard: View {
    @Environment(AppStore.self) private var store
    @Environment(Router.self) private var router
    @Environment(AssistantModel.self) private var model

    var body: some View {
        AsstCardBox {
            AsstCardHead(title: Text(.assistantCardReceiptErrorTitle))
            Text(.assistantCardReceiptErrorMessage)
                .font(.callout)
                .foregroundStyle(.ybText)
                .fixedSize(horizontal: false, vertical: true)
            AsstBulletList(items: [
                AsstBullet(symbol: "checkmark", text: String(localized: .assistantCardReceiptErrorTipFlat)),
                AsstBullet(symbol: "bolt", text: String(localized: .assistantCardReceiptErrorTipLight)),
                AsstBullet(symbol: "doc", text: String(localized: .assistantCardReceiptErrorTipFrame)),
            ])
            YBFlowLayout {
                Button {
                    router.presentFullScreen(.camera)
                } label: {
                    Label(.assistantCardReceiptErrorRetake, systemImage: "camera")
                }
                .buttonStyle(.yb(.primary, size: .compact))
                .disabled(!model.canSend(store))
                Button(.assistantActionEnterManually) { router.present(.addTransaction()) }
                    .buttonStyle(.yb(.text, size: .compact))
            }
        }
    }
}

// MARK: - Onay kartı

/// Onay (tekli): satır önizlemesi + kaynak rozeti; Onay (çoklu): onay kutulu satırlar, "3 hareketten 2’si seçili".
private struct AsstConfirmCard: View {
    let confirm: AsstConfirm
    let messageID: UUID
    @Environment(AppStore.self) private var store
    @Environment(Router.self) private var router
    @Environment(AssistantModel.self) private var model

    private var isMatched: Bool {
        confirm.matchedTransactionID.map { store.transaction($0) != nil } ?? false
    }

    var body: some View {
        AsstCardBox {
            AsstCardHead(title: title) { badge }
            if confirm.isMulti {
                // Türkçede iyelik ekiyle: "3 hareketten 2’si seçili".
                Text(.assistantConfirmSelectedCount(selectedCount: L10n.isTurkish ? AsstTurkish.possessive(confirm.selected.count)
                                                                                  : Fmt.number(Decimal(confirm.selected.count), fraction: 0),
                                                    totalCount: confirm.items.count))
                    .font(.footnote)
                    .foregroundStyle(.ybTextSecondary)
            }
            YBList(style: .inset, radius: YBRadius.md, verticalPadding: YBSpace.s1) {
                ForEach(confirm.items) { item in
                    if confirm.isMulti {
                        let isOn = confirm.selected.contains(item.id)
                        Button {
                            model.toggle(item.id, in: messageID)
                        } label: {
                            AsstItemRow(item: item, style: .checkbox(isOn: isOn))
                        }
                        .buttonStyle(.ybRow)
                        .accessibilityAddTraits(isOn ? [.isSelected] : [])
                        .accessibilityValue(isOn ? Text(.assistantConfirmItemSelectedA11yValue) : Text(.assistantConfirmItemNotSelectedA11yValue))
                        .accessibilityHint(Text(.assistantConfirmItemA11yHint))
                    } else {
                        AsstItemRow(item: item, style: .detail)
                    }
                }
            }
            if isMatched {
                Label(.assistantConfirmMatchedNote, systemImage: "link")
                    .font(.footnote)
                    .foregroundStyle(.ybTextSecondary)
            }
            if let note = confirm.reviewNote,
               confirm.items.contains(where: { $0.needsReview && !confirm.selected.contains($0.id) }) {
                Text(note)
                    .font(.footnote)
                    .foregroundStyle(.ybTextSecondary)
                    .fixedSize(horizontal: false, vertical: true)
            }
            YBFlowLayout {
                Button {
                    model.confirm(messageID, store: store, router: router)
                } label: {
                    primaryLabel.ybBusy(model.isBusy(messageID))
                }
                .buttonStyle(.yb(.primary, size: .compact))
                .disabled(confirm.selected.isEmpty || model.isBusy(messageID))
                Button(.commonEdit) { model.edit(messageID, store: store, router: router) }
                    .buttonStyle(.yb(.secondary, size: .compact))
                    .disabled(confirm.items.isEmpty)
                Button(.commonCancel) { model.cancel(messageID) }
                    .buttonStyle(.yb(.text, size: .compact))
            }
        }
        .sensoryFeedback(.selection, trigger: confirm.selected)
    }

    private var title: Text {
        if confirm.isMulti { return Text(.assistantConfirmTitleMulti(count: confirm.items.count)) }
        if isMatched { return Text(.assistantConfirmTitleMatched) }
        return Text(.assistantConfirmTitleSingle)
    }

    @ViewBuilder
    private var badge: some View {
        switch confirm.origin {
        case .receipt:
            if isMatched {
                YBBadge(text: String(localized: .assistantConfirmBadgeReceiptMatched), systemImage: "checkmark.circle.fill", tone: .positive)
            } else {
                YBBadge(text: String(localized: .assistantConfirmBadgeFromReceipt), systemImage: "sparkles", tone: .ai)
            }
        case .statement:
            YBBadge(text: String(localized: .assistantConfirmBadgeFromStatement), systemImage: "doc.text", tone: .neutral)
        case .typed:
            YBBadge(text: .assistantConfirmBadgeAi, systemImage: "sparkles", tone: .ai)
        }
    }

    private var primaryLabel: Text {
        guard confirm.isMulti else { return Text(.commonConfirm) }
        let count = confirm.selected.count
        return count > 0 ? Text(.assistantConfirmSaveCount(selectedCount: count)) : Text(.commonSave)
    }
}

/// Önerilen hareket satırı.
private struct AsstItemRow: View {
    enum Style {
        case detail
        case checkbox(isOn: Bool)
    }

    let item: AsstItem
    let style: Style
    @Environment(AppStore.self) private var store

    var body: some View {
        AsstInnerRow(title: item.title) {
            switch style {
            case .detail:
                if item.kind == .income {
                    YBIconBadge(systemImage: "arrow.down.left", fg: .ybPositive, bg: .ybPositiveSoft)
                } else {
                    YBCategoryBadge(category: item.category)
                }
            case .checkbox(let isOn):
                YBCheckbox(isOn: isOn)
            }
        } subtitle: {
            switch style {
            case .detail:
                Text(detailText)
            case .checkbox:
                HStack(spacing: 6) {
                    Text(Fmt.dayMonth(item.date))
                    Text(verbatim: "·")
                    if item.needsReview {
                        YBBadge(text: String(localized: .commonNeedsReview), systemImage: "exclamationmark.circle.fill", tone: .warning)
                    } else if let installment = item.installmentText {
                        YBBadge(text: installment)
                    } else {
                        Text(item.kind == .income ? String(localized: .commonIncome) : item.category.title)
                    }
                }
            }
        } trailing: {
            YBAmount(value: item.signedAmount, currency: item.currency, sign: .always, colorPositive: true)
        }
        .accessibilityElement(children: .ignore)
        .accessibilityLabel(accessibilityText)
    }

    /// "Market · Garanti Bonus · bugün 14:32" (taksitli öneride "· 6 taksit").
    private var detailText: String {
        let category = item.kind == .income ? String(localized: .commonIncome) : item.category.title
        var parts = [category, store.accountName(item.accountID),
                     String(localized: .assistantItemDayTime(dayWord: Self.dayWord(item.date), time: Fmt.time(item.date)))]
        if let installments = item.installments { parts.append(String(localized: .txAddInstallmentCountA11y(installments: installments))) }
        return parts.joined(separator: " · ")
    }

    private var accessibilityText: String {
        let amount = store.amountsHidden ? String(localized: .commonHiddenAmount)
            : Fmt.money(item.signedAmount, currency: item.currency, sign: .always)
        var parts = [item.title, amount]
        switch style {
        case .detail:
            parts.append(detailText)
        case .checkbox:
            parts.append(Fmt.dayMonth(item.date))
            if item.needsReview { parts.append(String(localized: .commonNeedsReview)) }
            if let installment = item.installmentText { parts.append(installment) } else { parts.append(item.category.title) }
        }
        return parts.joined(separator: ", ")
    }

    /// "bugün", "dün" ya da "24 Eyl".
    static func dayWord(_ date: Date) -> String {
        let cal = AppClock.calendar
        if cal.isDate(date, inSameDayAs: AppClock.today) { return String(localized: .assistantItemDayWordToday) }
        if let yesterday = cal.date(byAdding: .day, value: -1, to: AppClock.today), cal.isDate(date, inSameDayAs: yesterday) {
            return String(localized: .assistantItemDayWordYesterday)
        }
        return Fmt.dayMonth(date)
    }
}

// MARK: - Onaydan sonra (tek satır)

/// Onaylanan kart tek satıra küçülür ve "Kaydedildi" rozeti alır. Birden çok hareketin net toplamı sunucudan.
private struct AsstConfirmResult: View {
    let confirm: AsstConfirm
    let status: AsstCardStatus
    @Environment(AppStore.self) private var store
    @State private var totals: (ids: [UUID], total: Decimal)?

    var body: some View {
        switch status {
        case .saved(let ids):
            let saved = ids.compactMap { store.transaction($0) }
            if saved.count == 1, let tx = saved.first {
                AsstCollapsedLine(title: tx.title, amount: TxCopy.signedText(tx, store: store),
                                  amountColor: tx.kind == .income ? .ybPositive : .ybText,
                                  badge: YBBadge(text: String(localized: .commonSaved), systemImage: "checkmark.circle.fill", tone: .positive),
                                  transactionID: tx.id)
            } else {
                let total = totals?.ids == ids ? totals?.total : nil
                AsstCollapsedLine(title: String(localized: .assistantConfirmCollapsedCount(count: max(saved.count, ids.count))),
                                  amount: saved.isEmpty ? nil : total.map { store.money($0, sign: .always) },
                                  amountColor: amountColor(total ?? 0),
                                  badge: YBBadge(text: String(localized: .commonSaved), systemImage: "checkmark.circle.fill", tone: .positive))
                    .task(id: ids) { await loadTotal(ids) }
            }
        case .matched(let id):
            let tx = store.transaction(id)
            AsstCollapsedLine(title: tx?.title ?? confirm.items.first?.title ?? "",
                              amount: tx.map { TxCopy.signedText($0, store: store) }, amountColor: .ybText,
                              badge: YBBadge(text: String(localized: .assistantConfirmBadgeReceiptMatched), systemImage: "checkmark.circle.fill", tone: .positive),
                              transactionID: tx?.id)
        default:
            if confirm.isMulti {
                AsstCollapsedLine(title: String(localized: .assistantConfirmCollapsedCount(count: confirm.items.count)),
                                  badge: YBBadge(text: String(localized: .assistantConfirmBadgeCanceled), tone: .neutral), muted: true)
            } else if let item = confirm.items.first {
                AsstCollapsedLine(title: item.title, amount: store.money(item.signedAmount, sign: .always), amountColor: .ybTextSecondary,
                                  badge: YBBadge(text: String(localized: .assistantConfirmBadgeCanceled), tone: .neutral), muted: true)
            }
        }
    }

    private func amountColor(_ value: Decimal) -> Color { value > 0 ? .ybPositive : .ybText }

    private func loadTotal(_ ids: [UUID]) async {
        guard case .transactionTotals(let result)? = try? await store.preview(.transactionTotals(ids: ids)) else { return }
        totals = (ids, result.total)
    }
}

/// Tek satırlık sonuç (dokunulunca hareket detayına gider).
struct AsstCollapsedLine: View {
    let title: String
    var amount: String?
    var amountColor: Color = .ybText
    let badge: YBBadge
    var transactionID: UUID?
    var muted = false
    @Environment(AppStore.self) private var store
    @Environment(\.dynamicTypeSize) private var typeSize

    var body: some View {
        if let transactionID, store.transaction(transactionID) != nil {
            NavigationLink(value: Route.transactionDetail(transactionID)) {
                row(chevron: true)
            }
            .buttonStyle(AsstCollapsedStyle())
            .accessibilityHint(Text(.assistantConfirmCollapsedA11yHint))
        } else {
            row(chevron: false).background(.ybSurface, in: RoundedRectangle(cornerRadius: YBRadius.xl, style: .continuous))
        }
    }

    private func row(chevron: Bool) -> some View {
        Group {
            if typeSize.isAccessibilitySize {
                // Büyük yazı boyutlarında tutar ve rozet alt satıra iner.
                VStack(alignment: .leading, spacing: YBSpace.s1) {
                    HStack(spacing: YBSpace.s2) {
                        AssistantAvatar()
                        titleText
                        Spacer(minLength: YBSpace.s2)
                        chevronImage(chevron)
                    }
                    HStack(spacing: YBSpace.s2) {
                        amountText
                        badge
                    }
                    .padding(.leading, AsstMetrics.indent)
                }
            } else {
                HStack(spacing: YBSpace.s2) {
                    AssistantAvatar()
                    titleText
                    amountText
                    Spacer(minLength: YBSpace.s2)
                    badge
                    chevronImage(chevron)
                }
            }
        }
        .padding(.horizontal, YBSpace.s3)
        .padding(.vertical, 10)
        .frame(maxWidth: .infinity, alignment: .leading)
        .overlay {
            RoundedRectangle(cornerRadius: YBRadius.xl, style: .continuous).strokeBorder(.ybBorder, lineWidth: 1)
        }
        .contentShape(RoundedRectangle(cornerRadius: YBRadius.xl, style: .continuous))
        .accessibilityElement(children: .combine)
    }

    private var titleText: some View {
        Text(title)
            .font(.subheadline)
            .foregroundStyle(muted ? Color.ybTextSecondary : Color.ybText)
            .lineLimit(1)
    }

    @ViewBuilder
    private var amountText: some View {
        if let amount {
            Text(amount)
                .font(.subheadline.weight(.semibold))
                .monospacedDigit()
                .foregroundStyle(amountColor)
                .lineLimit(1)
                .fixedSize()
        }
    }

    @ViewBuilder
    private func chevronImage(_ visible: Bool) -> some View {
        if visible {
            YBChevron()
        }
    }
}

struct AsstCollapsedStyle: ButtonStyle {
    func makeBody(configuration: Configuration) -> some View {
        configuration.label
            .background(configuration.isPressed ? Color.ybSurfacePressed : Color.ybSurface,
                        in: RoundedRectangle(cornerRadius: YBRadius.xl, style: .continuous))
    }
}

// MARK: - Simülasyon

/// "Ayda 1.000 ₺ fazla ödersen": mini grafik, iki rakam (yeni büyük, eski üstü çizili), not, eylemler.
private struct AsstSimulationCard: View {
    let simulation: AsstSimulation
    let status: AsstCardStatus
    let messageID: UUID
    @Environment(AppStore.self) private var store
    @Environment(Router.self) private var router
    @Environment(AssistantModel.self) private var model

    private var current: DebtPlan { simulation.current }
    private var proposed: DebtPlan { simulation.proposed }
    private var newDate: Date { proposed.debtFreeDate }
    private var oldDate: Date { current.debtFreeDate }

    var body: some View {
        AsstCardBox {
            AsstCardHead(title: Text(.assistantSimTitle(extraAmount: store.money(simulation.extra, decimals: false))))
            YBFlowLayout(spacing: 14, lineSpacing: 6) {
                legendItem(dashed: false, text: String(localized: .assistantSimLegendProposed(monthlyPayment: store.money(proposed.monthlyBudget, decimals: false))))
                legendItem(dashed: true, text: String(localized: .assistantSimLegendCurrent(monthlyPayment: store.money(current.monthlyBudget, decimals: false))))
            }
            .accessibilityHidden(true)
            chart
            AsstFigures(new: (String(localized: .assistantSimFigureDebtFree), Fmt.monthYear(newDate), Fmt.monthYear(oldDate)),
                        interest: (String(localized: .assistantSimFigureTotalInterest),
                                   "≈ " + store.money(proposed.totalInterest.rounded(0), decimals: false),
                                   "≈ " + store.money(current.totalInterest.rounded(0), decimals: false)))
            AsstNoteLine()
            if status == .applied {
                HStack(spacing: YBSpace.s2) {
                    YBBadge(text: String(localized: .assistantSimPlanUpdated), systemImage: "checkmark.circle.fill", tone: .positive)
                    Spacer(minLength: YBSpace.s2)
                    Button(.assistantActionOpenPayoffPlan) { router.openPlans(.debts) }
                        .font(.subheadline.weight(.semibold))
                        .foregroundStyle(.ybPrimary)
                        .frame(minHeight: YBSize.touchMin)
                }
            } else {
                YBFlowLayout {
                    Button {
                        model.applyPlan(messageID, store: store, router: router)
                    } label: {
                        Text(.assistantSimUpdatePlan).ybBusy(model.isBusy(messageID), tint: .ybPrimary)
                    }
                    .buttonStyle(.yb(.secondary, size: .compact))
                    .disabled(model.isBusy(messageID))
                    Button(.assistantSimTryOtherAmount) { model.tryOtherAmount(messageID) }
                        .buttonStyle(.yb(.text, size: .compact))
                        .disabled(simulation.askedOther)
                }
            }
        }
    }

    private func legendItem(dashed: Bool, text: String) -> some View {
        HStack(spacing: 6) {
            Path { path in
                path.move(to: CGPoint(x: 0, y: 1))
                path.addLine(to: CGPoint(x: 14, y: 1))
            }
            .stroke(dashed ? Color.ybChartNeutral : Color.ybPrimary, style: StrokeStyle(lineWidth: 2, dash: dashed ? [3, 2] : []))
            .frame(width: 14, height: 2)
            Text(text)
                .font(.footnote)
                .monospacedDigit()
                .foregroundStyle(.ybTextSecondary)
        }
    }

    private var chart: some View {
        let oldMonths = current.months
        let newMonths = proposed.months
        let maxX = max(oldMonths, newMonths, 1)
        let maxY = max((current.totalBalance.first?.value ?? 0).doubleValue, 1)
        let currentPoints = Array(current.totalBalance.enumerated())
        let proposedPoints = Array(proposed.totalBalance.enumerated())
        return Chart {
            ForEach(currentPoints, id: \.offset) { point in
                LineMark(x: .value(String(localized: .assistantSimChartMonth), point.offset), y: .value(String(localized: .assistantSimChartRemainingDebt), point.element.value.doubleValue),
                         series: .value(String(localized: .assistantSimChartSeries), "current"))
                    .foregroundStyle(Color.ybChartNeutral)
                    .lineStyle(StrokeStyle(lineWidth: 2, lineCap: .round, dash: [4, 4]))
            }
            ForEach(proposedPoints, id: \.offset) { point in
                LineMark(x: .value(String(localized: .assistantSimChartMonth), point.offset), y: .value(String(localized: .assistantSimChartRemainingDebt), point.element.value.doubleValue),
                         series: .value(String(localized: .assistantSimChartSeries), "proposed"))
                    .foregroundStyle(Color.ybPrimary)
                    .lineStyle(StrokeStyle(lineWidth: 2, lineCap: .round, lineJoin: .round))
            }
            RuleMark(y: .value(String(localized: .assistantSimChartZero), 0))
                .foregroundStyle(Color.ybBorderStrong)
                .lineStyle(StrokeStyle(lineWidth: 1))
            PointMark(x: .value(String(localized: .assistantSimChartMonth), oldMonths), y: .value(String(localized: .assistantSimChartRemainingDebt), 0))
                .symbol {
                    Circle().fill(Color.ybChartNeutral).frame(width: 8, height: 8)
                        .overlay { Circle().stroke(Color.ybSurface, lineWidth: 2) }
                }
            PointMark(x: .value(String(localized: .assistantSimChartMonth), newMonths), y: .value(String(localized: .assistantSimChartRemainingDebt), 0))
                .symbol {
                    Circle().fill(Color.ybPrimary).frame(width: 9, height: 9)
                        .overlay { Circle().stroke(Color.ybSurface, lineWidth: 2) }
                }
        }
        .chartXScale(domain: 0...maxX, range: .plotDimension(startPadding: 4, endPadding: 6))
        .chartYScale(domain: 0...(maxY * 1.04))
        .chartYAxis(.hidden)
        .chartLegend(.hidden)
        .chartXAxis {
            AxisMarks(values: [0]) { _ in
                AxisValueLabel(anchor: .topLeading) {
                    Text(.assistantSimChartNow).font(.caption2).foregroundStyle(Color.ybTextSecondary)
                }
            }
            AxisMarks(values: [newMonths]) { _ in
                AxisValueLabel(anchor: newMonths >= maxX ? .topTrailing : .top) {
                    Text(Fmt.monthShort(newDate)).font(.caption2.weight(.semibold)).foregroundStyle(Color.ybText)
                }
            }
            AxisMarks(values: oldMonths != newMonths ? [oldMonths] : [Int]()) { _ in
                AxisValueLabel(anchor: .topTrailing) {
                    Text(Fmt.monthShort(oldDate)).font(.caption2).foregroundStyle(Color.ybTextSecondary)
                }
            }
        }
        .frame(height: 104)
        .accessibilityLabel(Text(.assistantSimChartA11yLabel(currentDebtFreeDate: Fmt.monthYear(oldDate), newDebtFreeDate: Fmt.monthYear(newDate), extraAmount: store.amountsHidden ? String(localized: .commonHiddenAmount) : Fmt.money(simulation.extra, currency: store.assistantCurrency, decimals: false))))
    }
}

/// `yb-sim-figs`: iki kutu; yeni değer büyük, eski üstü çizili.
private struct AsstFigures: View {
    let new: (label: String, value: String, previous: String)
    let interest: (label: String, value: String, previous: String)
    @Environment(\.dynamicTypeSize) private var typeSize

    var body: some View {
        let layout = typeSize.isAccessibilitySize ? AnyLayout(VStackLayout(spacing: YBSpace.s2)) : AnyLayout(HStackLayout(alignment: .top, spacing: YBSpace.s2))
        layout {
            figure(new)
            figure(interest)
        }
    }

    private func figure(_ item: (label: String, value: String, previous: String)) -> some View {
        VStack(alignment: .leading, spacing: 2) {
            Text(item.label).font(.footnote).foregroundStyle(.ybTextSecondary)
            Text(item.value)
                .font(.system(.body, design: .rounded, weight: .semibold))
                .monospacedDigit()
                .foregroundStyle(.ybText)
                .lineLimit(1)
                .minimumScaleFactor(0.8)
            Text(item.previous)
                .font(.footnote)
                .monospacedDigit()
                .strikethrough()
                .foregroundStyle(.ybTextSecondary)
                .lineLimit(1)
                .minimumScaleFactor(0.8)
        }
        .padding(.vertical, 10)
        .padding(.horizontal, YBSpace.s3)
        .frame(maxWidth: .infinity, alignment: .leading)
        .background(.ybSurface2, in: RoundedRectangle(cornerRadius: YBRadius.md, style: .continuous))
        .accessibilityElement(children: .ignore)
        .accessibilityLabel(Text(.assistantSimFigureA11yLabel(label: item.label, value: item.value, previous: item.previous)))
    }
}

// MARK: - Öneri

/// Öneri kartı: önce veri, sonra tek soru; "Uygula" · "Şimdi değil".
private struct AsstSuggestionCard: View {
    let suggestion: AsstSuggestion
    let messageID: UUID
    @Environment(AppStore.self) private var store
    @Environment(Router.self) private var router
    @Environment(AssistantModel.self) private var model

    /// Harcama oranı ve durum sunucudan (öneri kartı açılırken).
    private var progress: Double { suggestion.progress }
    private var state: BudgetState { suggestion.state }

    var body: some View {
        AsstCardBox {
            AsstCardHead(title: suggestion.reason == .over
                         ? Text(.assistantSuggestionTitleOver(categoryName: suggestion.category.title))
                         : Text(.assistantSuggestionBudgetTitle(categoryName: suggestion.category.title))) {
                YBCategoryBadge(category: suggestion.category)
            }
            VStack(alignment: .leading, spacing: 6) {
                HStack(alignment: .firstTextBaseline) {
                    Text(.assistantSuggestionSpentThisMonth).font(.footnote).foregroundStyle(.ybTextSecondary)
                    Spacer(minLength: YBSpace.s2)
                    Text(verbatim: suggestion.limit > 0
                         ? store.money(suggestion.spent, decimals: false) + " / " + store.money(suggestion.limit, decimals: false)
                         : store.money(suggestion.spent, decimals: false))
                        .font(.footnote.weight(.semibold))
                        .monospacedDigit()
                        .foregroundStyle(state == .over ? Color.ybNegative : Color.ybText)
                }
                if suggestion.limit > 0 {
                    YBProgressBar(value: progress, state: state)
                }
            }
            .accessibilityElement(children: .combine)
            AsstRichText(source: question, font: .callout)
            YBFlowLayout {
                Button {
                    model.applySuggestion(messageID, store: store, router: router)
                } label: {
                    Text(.assistantSuggestionApply).ybBusy(model.isBusy(messageID))
                }
                .buttonStyle(.yb(.primary, size: .compact))
                .disabled(model.isBusy(messageID))
                Button(.commonNotNow) { model.dismissSuggestion(messageID) }
                    .buttonStyle(.yb(.text, size: .compact))
            }
        }
    }

    private var question: String {
        let limit = AsstText.money(suggestion.newLimit, decimals: false)
        let category = suggestion.category.title.lowercased(with: Fmt.locale)
        switch suggestion.reason {
        case .over:
            return String(localized: .assistantSuggestionQuestionOver(categoryNameLowercased: category, monthName: Fmt.monthName(store.currentMonth), newLimit: limit))
        case .requested:
            return String(localized: .assistantSuggestionQuestionRequested(categoryName: suggestion.category.title, newLimit: limit))
        }
    }
}

private struct AsstSuggestionResult: View {
    let suggestion: AsstSuggestion
    let status: AsstCardStatus
    @Environment(AppStore.self) private var store

    var body: some View {
        if status == .applied {
            AsstCollapsedLine(title: String(localized: .assistantSuggestionBudgetTitle(categoryName: suggestion.category.title)),
                              amount: store.money(suggestion.newLimit, decimals: false),
                              badge: YBBadge(text: String(localized: .assistantSuggestionBadgeApplied), systemImage: "checkmark.circle.fill", tone: .positive))
        } else {
            AsstCollapsedLine(title: String(localized: .assistantSuggestionBudgetTitle(categoryName: suggestion.category.title)),
                              badge: YBBadge(text: String(localized: .commonNotNow), tone: .neutral), muted: true)
        }
    }
}
