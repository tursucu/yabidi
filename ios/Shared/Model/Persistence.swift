import Foundation

/// Uygulamanın hangi veriyle çalıştığı.
/// - `live`: kullanıcının kendi verisi; boş başlar, telefonda kalıcı saklanır, tarih gerçek gündür.
/// - `demo`: örnek veriler (26 Eylül 2026'ya sabit). Tanıtım, tasarım incelemesi ve ekran görüntüsü testleri için.
enum DataMode: String, Codable, Sendable {
    case live, demo

    /// Açılışta bir kez belirlenir: `-ybDemoData YES` argümanı ya da kullanıcının "Örnek verilerle dene" seçimi.
    static let current: DataMode = {
        #if YB_DEMO_DEFAULT
        return .demo   // Model testleri (ios/Package.swift) örnek verilerle çalışır.
        #else
        if UserDefaults.standard.bool(forKey: "ybDemoData") { return .demo }
        if DataStore.sharedDefaults.bool(forKey: DataStore.demoModeKey) { return .demo }
        return .live
        #endif
    }()
}

/// Kalıcı verinin diskteki hâli. Sürüm alanı ileride biçim değişirse göç için.
struct PersistentState: Codable, Sendable {
    var version = 1
    var userName = ""
    var accounts: [Account] = []
    var transactions: [Transaction] = []
    var budgets: [Budget] = []
    var goals: [Goal] = []
    var recurring: [RecurringPayment] = []
    var notifications: [AppNotification] = []
    var debtStrategy: PayoffStrategy = .avalanche
    var debtMonthlyBudget: Decimal = 0
    var aiMessagesUsed = 0
    var amountsHidden = false
    /// Ay sonlarında kaydedilen net değer (rapor ve net değer grafiği için).
    var netWorthSnapshots: [String: Decimal] = [:]
}

/// Kullanıcı verisini tek bir JSON dosyasında tutar. Yazma atomiktir ve dosya iOS veri korumasıyla şifrelenir.
/// App Group varsa dosya ortak kapta durur; widget aynı veriyi okur.
enum DataStore {
    static let appGroup = "group.com.yabidi.app"
    static let demoModeKey = "yb.demoMode"

    /// App Group ayarları (yoksa standart ayarlar).
    static var sharedDefaults: UserDefaults { UserDefaults(suiteName: appGroup) ?? .standard }

    static var fileURL: URL {
        let fm = FileManager.default
        let base = fm.containerURL(forSecurityApplicationGroupIdentifier: appGroup)
            ?? fm.urls(for: .applicationSupportDirectory, in: .userDomainMask)[0]
        return base.appendingPathComponent("yabidi", isDirectory: true).appendingPathComponent("data.json")
    }

    static func load() -> PersistentState? {
        guard let data = try? Data(contentsOf: fileURL) else { return nil }
        return try? JSONDecoder().decode(PersistentState.self, from: data)
    }

    static func save(_ state: PersistentState) throws {
        let url = fileURL
        try FileManager.default.createDirectory(at: url.deletingLastPathComponent(), withIntermediateDirectories: true)
        let data = try JSONEncoder().encode(state)
        #if os(iOS)
        try data.write(to: url, options: [.atomic, .completeFileProtectionUntilFirstUserAuthentication])
        #else
        try data.write(to: url, options: [.atomic])
        #endif
    }

    /// Tüm kullanıcı verisini siler (hesabı sil / verileri sıfırla).
    static func erase() {
        try? FileManager.default.removeItem(at: fileURL)
    }
}
