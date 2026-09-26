import Foundation

// Sunucudaki finans verisinin kablo biçimi (api/graph/schema/finance.graphqls). Alan adları GraphQL alanlarıyla,
// kodlama spec/mock-data.json ile aynıdır: tutar ondalık metin, tarih ISO 8601, kimlik UUID. Telefonda diske yazılmaz;
// yalnızca bellekte ve ağda kullanılır (docs/decisions/data-on-server.md).

/// Kullanıcının tüm finans verisi (GraphQL `FinanceState`). `finance` sorgusu bunu döndürür; eşitleme tabanı ve
/// bellekteki hâl de bu biçimde karşılaştırılır (`FinanceDiff`).
struct FinanceState: Codable, Equatable, Sendable {
    var profile = FinanceProfile()
    /// Arşivdekiler dahil.
    var accounts: [Account] = []
    var transactions: [Transaction] = []
    var budgets: [Budget] = []
    var goals: [Goal] = []
    var recurring: [RecurringPayment] = []
    var notifications: [AppNotification] = []
    /// Sunucunun saati; yalnızca sunucudan gelen hâlde dolu. Karşılaştırmada kullanılmaz.
    var serverTime: Date?
}

/// Ayarlar ve sayaçlar (GraphQL `FinanceProfile`); kullanıcı başına bir kayıt. Eşitlemede tamamı gönderilir.
struct FinanceProfile: Codable, Equatable, Sendable {
    var userName = ""
    /// Kurulum tamamlandı mı (yeniden kurulumda ya da başka cihazda kurulum tekrar açılmasın).
    var onboarded = false
    var debtStrategy: PayoffStrategy = .avalanche
    var debtMonthlyBudget: Decimal = 0
    /// Bu ay kullanılan ücretsiz asistan mesajı.
    var aiMessagesUsed = 0
    var amountsHidden = false
    /// Ay sonu net değerleri (sunucu sınırı 120 kayıt).
    var netWorthSnapshots: [NetWorthSnapshot] = []

    /// Karşılaştırma ve gönderim biçimi: net değer kayıtları aya göre sıralı, her ay bir kez (sonuncusu geçerli).
    var normalized: FinanceProfile {
        var byMonth: [String: Decimal] = [:]
        for snapshot in netWorthSnapshots { byMonth[snapshot.month] = snapshot.value }
        var copy = self
        copy.netWorthSnapshots = byMonth.sorted { $0.key < $1.key }.map { NetWorthSnapshot(month: $0.key, value: $0.value) }
        return copy
    }
}

/// Ay sonu net değeri (GraphQL `NetWorthSnapshot`): "2026-08" → tutar.
struct NetWorthSnapshot: Codable, Equatable, Sendable {
    /// "YYYY-MM"
    var month: String
    var value: Decimal
}

/// Bir eşitleme partisi (GraphQL `FinanceChanges`). `upsert…` kimliğe göre ekler ya da tamamen değiştirir, `delete…`
/// kimlikle siler. Boş liste gönderilmez (nil); profil gönderilirse tamamı gider.
struct FinanceChanges: Codable, Equatable, Sendable {
    var profile: FinanceProfile?
    var upsertAccounts: [Account]?
    var deleteAccounts: [UUID]?
    var upsertTransactions: [Transaction]?
    var deleteTransactions: [UUID]?
    var upsertBudgets: [Budget]?
    var deleteBudgets: [UUID]?
    var upsertGoals: [Goal]?
    var deleteGoals: [UUID]?
    var upsertRecurring: [RecurringPayment]?
    var deleteRecurring: [UUID]?
    var upsertNotifications: [AppNotification]?
    var deleteNotifications: [UUID]?

    /// Kayıt sayısı (upsert + delete); profil sayılmaz. Sunucu partide en çok 500 kabul eder.
    var entityCount: Int {
        let upserts = (upsertAccounts?.count ?? 0) + (upsertTransactions?.count ?? 0) + (upsertBudgets?.count ?? 0)
            + (upsertGoals?.count ?? 0) + (upsertRecurring?.count ?? 0) + (upsertNotifications?.count ?? 0)
        let deletes = (deleteAccounts?.count ?? 0) + (deleteTransactions?.count ?? 0) + (deleteBudgets?.count ?? 0)
            + (deleteGoals?.count ?? 0) + (deleteRecurring?.count ?? 0) + (deleteNotifications?.count ?? 0)
        return upserts + deletes
    }

    var isEmpty: Bool { profile == nil && entityCount == 0 }
}
