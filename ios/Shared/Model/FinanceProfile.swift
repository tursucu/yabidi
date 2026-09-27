import Foundation

/// Kullanıcının ayarları ve sayaçları (GraphQL `FinanceProfile`); kullanıcı başına bir kayıt. Değişiklik `updateProfile`
/// ve borç planı işlemleriyle gider; telefon profili bütün olarak yazmaz.
struct FinanceProfile: Codable, Equatable, Sendable {
    var userName = ""
    /// Kurulum tamamlandı mı (yeniden kurulumda ya da başka cihazda kurulum tekrar açılmasın).
    var onboarded = false
    var debtStrategy: PayoffStrategy = .avalanche
    var debtMonthlyBudget: Decimal = 0
    /// Bu ay kullanılan ücretsiz asistan mesajı.
    var aiMessagesUsed = 0
    var amountsHidden = false
    /// Ay sonu net değerleri (sunucu yazar; geçmiş grafiği `FinanceView.history`'den okunur).
    var netWorthSnapshots: [NetWorthSnapshot] = []
    /// Kart son ödeme, kredi taksiti ve tekrarlayan ödeme hatırlatmaları.
    var notifyPayments = true
    /// Ödemeden kaç gün önce hatırlatılsın (0–7; 0 yalnızca son gün).
    var paymentReminderDays = 3
    /// Bütçenin %80'i ve aşımı.
    var notifyBudget = true
    /// Haftalık özet: haftanın son günü 19:00 (Pazar; haftası Pazar başlayan ABD ve Kanada'da Cumartesi; sunucu).
    var notifyWeekly = false
    /// IANA saat dilimi; hatırlatmalar bu saatle hesaplanır. Uygulama açılışta yazar.
    var timeZone = "Europe/Istanbul"
    /// Toplamların ve raporların para birimi.
    var baseCurrency = "TRY"

    init() {}

    enum CodingKeys: String, CodingKey {
        case userName, onboarded, debtStrategy, debtMonthlyBudget, aiMessagesUsed, amountsHidden, netWorthSnapshots
        case notifyPayments, paymentReminderDays, notifyBudget, notifyWeekly, timeZone, baseCurrency
    }

    /// Eksik alan varsayılan değerini alır (eski sunucu ya da eski örnek dosya).
    init(from decoder: any Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        let defaults = FinanceProfile()
        userName = try c.decodeIfPresent(String.self, forKey: .userName) ?? defaults.userName
        onboarded = try c.decodeIfPresent(Bool.self, forKey: .onboarded) ?? defaults.onboarded
        debtStrategy = try c.decodeIfPresent(PayoffStrategy.self, forKey: .debtStrategy) ?? defaults.debtStrategy
        debtMonthlyBudget = try c.decodeIfPresent(Decimal.self, forKey: .debtMonthlyBudget) ?? defaults.debtMonthlyBudget
        aiMessagesUsed = try c.decodeIfPresent(Int.self, forKey: .aiMessagesUsed) ?? defaults.aiMessagesUsed
        amountsHidden = try c.decodeIfPresent(Bool.self, forKey: .amountsHidden) ?? defaults.amountsHidden
        netWorthSnapshots = try c.decodeIfPresent([NetWorthSnapshot].self, forKey: .netWorthSnapshots)
            ?? defaults.netWorthSnapshots
        notifyPayments = try c.decodeIfPresent(Bool.self, forKey: .notifyPayments) ?? defaults.notifyPayments
        paymentReminderDays = try c.decodeIfPresent(Int.self, forKey: .paymentReminderDays) ?? defaults.paymentReminderDays
        notifyBudget = try c.decodeIfPresent(Bool.self, forKey: .notifyBudget) ?? defaults.notifyBudget
        notifyWeekly = try c.decodeIfPresent(Bool.self, forKey: .notifyWeekly) ?? defaults.notifyWeekly
        timeZone = try c.decodeIfPresent(String.self, forKey: .timeZone) ?? defaults.timeZone
        baseCurrency = try c.decodeIfPresent(String.self, forKey: .baseCurrency) ?? defaults.baseCurrency
    }
}

/// Ay sonu net değeri (GraphQL `NetWorthSnapshot`): "2026-08" → tutar.
struct NetWorthSnapshot: Codable, Equatable, Sendable {
    /// "YYYY-MM"
    var month: String
    var value: Decimal
}
