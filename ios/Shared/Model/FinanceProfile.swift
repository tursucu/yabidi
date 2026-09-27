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
    /// IANA saat dilimi; hatırlatmalar bu saatle hesaplanır. Uygulama açılışta yazar. Varsayılan yalnızca örnek verinin
    /// (Türk örnek veri, MockData) ve alan gelmezse çözümün değeridir; sunucu her zaman gönderir.
    var timeZone = "Europe/Istanbul"
    /// Toplamların ve raporların para birimi (ISO 4217). Kullanıcı seçmediyse sunucu ülkeden verir (ABD USD, Kanada CAD,
    /// Türkiye TRY); sunucu her zaman gönderir. Varsayılan `Fmt.defaultCurrency`: profil gelene kadar cihazın bölgesinin
    /// para birimi, örnek veride setin birimi (Türk örnek veride TRY).
    var baseCurrency = Fmt.defaultCurrency
    /// Kullanıcının ülkesi (ISO 3166-1 alfa-2, ör. "US"); bilinmiyorsa boş. Uygulama ilk açılışta App Store ülkesinden
    /// yazar, kullanıcı Ayarlar'dan değiştirir. Bankalar, para birimi ve kategori önerileri buna göre gelir.
    var country = ""
    /// Bildirim, e-posta ve sohbet dili (BCP 47, ör. "en-US"); bilinmiyorsa boş. Uygulama açılışta yazar.
    var locale = ""

    init() {}

    enum CodingKeys: String, CodingKey {
        case userName, onboarded, debtStrategy, debtMonthlyBudget, aiMessagesUsed, amountsHidden, netWorthSnapshots
        case notifyPayments, paymentReminderDays, notifyBudget, notifyWeekly, timeZone, baseCurrency, country, locale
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
        country = try c.decodeIfPresent(String.self, forKey: .country) ?? defaults.country
        locale = try c.decodeIfPresent(String.self, forKey: .locale) ?? defaults.locale
    }

    /// Ülke ve dil boşsa yazılmaz (örnek verinin dışa aktarımı, spec/mock-data.json, bu alanlar gelmeden önceki
    /// biçimiyle aynı kalır).
    func encode(to encoder: any Encoder) throws {
        var c = encoder.container(keyedBy: CodingKeys.self)
        try c.encode(userName, forKey: .userName)
        try c.encode(onboarded, forKey: .onboarded)
        try c.encode(debtStrategy, forKey: .debtStrategy)
        try c.encode(debtMonthlyBudget, forKey: .debtMonthlyBudget)
        try c.encode(aiMessagesUsed, forKey: .aiMessagesUsed)
        try c.encode(amountsHidden, forKey: .amountsHidden)
        try c.encode(netWorthSnapshots, forKey: .netWorthSnapshots)
        try c.encode(notifyPayments, forKey: .notifyPayments)
        try c.encode(paymentReminderDays, forKey: .paymentReminderDays)
        try c.encode(notifyBudget, forKey: .notifyBudget)
        try c.encode(notifyWeekly, forKey: .notifyWeekly)
        try c.encode(timeZone, forKey: .timeZone)
        try c.encode(baseCurrency, forKey: .baseCurrency)
        if !country.isEmpty { try c.encode(country, forKey: .country) }
        if !locale.isEmpty { try c.encode(locale, forKey: .locale) }
    }
}

/// Ay sonu net değeri (GraphQL `NetWorthSnapshot`): "2026-08" → tutar.
struct NetWorthSnapshot: Codable, Equatable, Sendable {
    /// "YYYY-MM"
    var month: String
    var value: Decimal
}
