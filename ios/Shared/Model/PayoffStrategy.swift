import Foundation

/// Borç kapatma yöntemi. Plan sunucuda hesaplanır (`DebtPlan`); burada yalnızca ad ve açıklama var.
enum PayoffStrategy: String, CaseIterable, Identifiable, Hashable, Sendable, Codable {
    /// Çığ: önce en yüksek faizli borç.
    case avalanche
    /// Kartopu: önce en küçük borç.
    case snowball

    var id: String { rawValue }

    var title: String {
        switch self {
        case .avalanche: "Çığ"
        case .snowball: "Kartopu"
        }
    }

    var explanation: String {
        switch self {
        case .avalanche: "Önce en yüksek faizli borca ek ödeme yapılır; toplam faiz en azdır."
        case .snowball: "Önce en küçük borç kapanır; hızlı kazanımlar motive eder."
        }
    }
}

extension DebtPlan {
    /// Borcun planda kapanış ayı (1 = önümüzdeki ay); planda kapanmıyorsa nil.
    func payoffMonth(_ id: UUID) -> Int? { payoffs.first { $0.accountID == id }?.month }

    /// Borcun planda kapandığı tarih.
    func payoffDate(_ id: UUID) -> Date? { payoffs.first { $0.accountID == id }?.date }

    /// Planın ilk ayında bu borca giden ödeme.
    func firstMonthPayment(_ id: UUID) -> Decimal? { firstMonthPayments.first { $0.accountID == id }?.amount }
}
