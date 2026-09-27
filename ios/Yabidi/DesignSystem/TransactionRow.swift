import SwiftUI

/// Hareket satırı: kategori rozeti, başlık, "Kategori · Hesap" ya da rozet, sağda tutar (ve isteğe bağlı saat).
/// Gelir "+" ve `positive`; gider "−" ve `text-primary`.
struct YBTransactionRow: View {
    @Environment(AppStore.self) private var store
    let transaction: Transaction
    var showTime = false
    /// Alt satırda kategori yerine tarih göster ("26 Eyl") — hesap/borç detayında.
    var showDate = false
    /// Transferin hangi hesaptan bakıldığı (hedef hesapsa "+").
    var perspectiveAccountID: UUID?

    var body: some View {
        YBRow(title: transaction.title) {
            leading
        } subtitle: {
            HStack(spacing: 6) {
                Text(subtitleText)
                badge
            }
        } trailing: {
            VStack(alignment: .trailing, spacing: 2) {
                YBAmount(value: displayValue, currency: transaction.currency, sign: .auto, colorPositive: true)
                // Döviz hareketinin temel para birimindeki karşılığı (sunucu yalnızca temel para birimi TRY iken yazar).
                if transaction.currency != store.baseCurrency, let approx = transaction.approxTRY {
                    Text("≈ " + store.money(transaction.kind == .income ? approx : -approx))
                        .font(.footnote).monospacedDigit().foregroundStyle(.ybTextSecondary)
                }
                if showTime {
                    Text(Fmt.time(transaction.date)).font(.footnote).foregroundStyle(.ybTextSecondary)
                }
            }
        }
        .background(store.highlightedTransactionID == transaction.id ? Color.ybPrimarySoft : Color.clear)
        .animation(.easeOut(duration: 0.35), value: store.highlightedTransactionID)
        .accessibilityElement(children: .ignore)
        .accessibilityLabel(accessibilityText)
    }

    @ViewBuilder
    private var leading: some View {
        switch transaction.kind {
        case .income:
            YBIconBadge(systemImage: "arrow.down.left", fg: .ybPositive, bg: .ybPositiveSoft)
        case .transfer:
            YBIconBadge(systemImage: "arrow.right")
        case .expense:
            YBCategoryBadge(category: transaction.category)
        }
    }

    private var displayValue: Decimal {
        switch transaction.kind {
        case .income: return transaction.amount
        case .expense: return -transaction.amount
        case .transfer:
            if let p = perspectiveAccountID, p == transaction.toAccountID { return transaction.amount }
            return -transaction.amount
        }
    }

    /// Hesap etiketi: bankada kurum ("Ziraat"), nakitte "Cash" ("Nakit"), kartta kart adı.
    static func accountLabel(_ account: Account?) -> String? {
        guard let account else { return nil }
        switch account.kind {
        case .bank: return account.institution
        case .cash: return String(localized: .dsTransactionRowCashAccount)
        default: return account.name
        }
    }

    private var badgeInfo: (text: String, symbol: String?, tone: YBBadgeTone)? {
        if transaction.receiptMatched && showDate {
            return (String(localized: .dsTransactionRowBadgeReceiptMatched), "checkmark.circle.fill", .positive)
        }
        if transaction.source == .ai { return (String(localized: .dsTransactionRowBadgeAddedByAI), "sparkles", .ai) }
        if transaction.source == .statement {
            return (String(localized: .dsTransactionRowBadgeFromStatement), "doc.text", .neutral)
        }
        if transaction.needsReview {
            return (String(localized: .commonNeedsReview), "exclamationmark.circle.fill", .warning)
        }
        if let inst = transaction.installmentText { return (inst, nil, .neutral) }
        if transaction.isRecurring { return (String(localized: .dsTransactionRowBadgeRecurring), "repeat", .neutral) }
        return nil
    }

    @ViewBuilder
    private var badge: some View {
        if let b = badgeInfo {
            YBBadge(text: b.text, systemImage: b.symbol, tone: b.tone)
        }
    }

    private var subtitleText: String {
        if showDate {
            if transaction.kind == .transfer {
                return String(localized: .dsTransactionRowTransferWithDate(date: Fmt.dayMonth(transaction.date)))
            }
            return Fmt.dayMonth(transaction.date)
        }
        let categoryText: String
        switch transaction.kind {
        case .income: categoryText = String(localized: .commonIncome)
        case .transfer: categoryText = String(localized: .commonTransfer)
        case .expense: categoryText = transaction.category.title
        }
        if badgeInfo != nil { return categoryText }
        if let label = Self.accountLabel(store.account(transaction.accountID)) {
            return categoryText + " · " + label
        }
        return categoryText
    }

    private var accessibilityText: String {
        let amount = store.amountsHidden ? String(localized: .commonHiddenAmount)
            : Fmt.money(displayValue, currency: transaction.currency, sign: .always)
        var parts = [transaction.title, amount, subtitleText]
        if showTime { parts.append(Fmt.time(transaction.date)) }
        return parts.joined(separator: ", ")
    }
}
