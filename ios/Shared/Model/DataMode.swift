import Foundation

/// Uygulamanın hangi veriyle çalıştığı.
/// - `live`: kullanıcının kendi verisi. Telefonda tutulmaz: girişten sonra sunucudan yüklenir, bellekte durur,
///   değişiklikler sunucuya gönderilir (`FinanceSync`, docs/decisions/data-on-server.md). Tarih gerçek gündür.
/// - `demo`: örnek veriler (26 Eylül 2026'ya sabit), yalnızca bellekte; sunucuya bağlanmaz. Tanıtım, tasarım
///   incelemesi ve ekran görüntüsü testleri için. Hangi örnek setin (TR, ABD, Kanada) açılacağını `DemoMarket` seçer.
/// İzolasyonsuzdur: tarih biçimi (`WireFormat`) de örnek modun saat dilimini okur.
nonisolated enum DataMode: String, Codable, Sendable {
    case live, demo

    /// Widget ile ortak ayarların App Group'u.
    static let appGroup = "group.com.yabidi.app"
    /// "Örnek verilerle dene" seçimi (App Group ayarlarında; yalnızca geliştirme derlemesinde okunur).
    static let demoModeKey = "yb.demoMode"

    /// App Group ayarları (yoksa standart ayarlar).
    static var sharedDefaults: UserDefaults { UserDefaults(suiteName: appGroup) ?? .standard }

    /// Açılışta bir kez belirlenir: `-ybDemoData YES` argümanı (ekran görüntüleri ve testler; set `-ybDemoMarket` ile)
    /// ya da geliştirme derlemesinde "Örnek verilerle dene" seçimi. Sürüm derlemesinde bu seçim yok sayılır ve örnek
    /// veri yalnızca argümanla açılır (docs/decisions/launch-v1.md §5).
    static let current: DataMode = {
        #if YB_DEMO_DEFAULT
        return .demo   // Model testleri (ios/Package.swift) örnek verilerle çalışır.
        #else
        if UserDefaults.standard.bool(forKey: "ybDemoData") { return .demo }
        #if DEBUG
        if sharedDefaults.bool(forKey: demoModeKey) { return .demo }
        #endif
        return .live
        #endif
    }()
}

/// "Önce telefonda" sürümünün kalıcı dosyası (`yabidi/data.json`). Finans verisi artık telefonda tutulmaz; eski dosya
/// gerçek modda açılışta silinir (App Group kabı ve Application Support). Silme bir kez tamamlanınca bir daha denenmez.
enum LegacyLocalData {
    private static let erasedKey = "yb.legacyDataErased"

    static func erase() {
        let defaults = UserDefaults.standard
        guard !defaults.bool(forKey: erasedKey) else { return }
        let fm = FileManager.default
        var done = true
        for folder in folders {
            let file = folder.appendingPathComponent("data.json")
            if fm.fileExists(atPath: file.path) {
                do {
                    try fm.removeItem(at: file)
                } catch {
                    done = false
                    continue
                }
            }
            // Boş kalan klasör de gider.
            if let rest = try? fm.contentsOfDirectory(atPath: folder.path), rest.isEmpty { try? fm.removeItem(at: folder) }
        }
        if done { defaults.set(true, forKey: erasedKey) }
    }

    /// Eski dosyanın durabileceği klasörler.
    private static var folders: [URL] {
        let fm = FileManager.default
        let bases = [fm.containerURL(forSecurityApplicationGroupIdentifier: DataMode.appGroup),
                     fm.urls(for: .applicationSupportDirectory, in: .userDomainMask).first]
        return bases.compactMap { $0?.appendingPathComponent("yabidi", isDirectory: true) }
    }
}
