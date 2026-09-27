import Foundation

/// Sunucu işleminin telefonda çözülen hataları. Sunucu, ağ ve oturum hataları uygulamanın ağ katmanındadır (`APIError`).
enum FinanceOperationError: Error, Equatable, Sendable {
    /// Örnek veri modu: hesap sunucuda yapıldığı için değişiklik kaydedilmez, önizleme hesaplanmaz.
    case demoReadOnly
    /// Oturum kapandı ya da işlem yapılacak sunucu bağlantısı yok (örneğin çıkış sırasında).
    case unavailable
    /// Sunucu işlemi ücretsiz planda Premium'a ait saydı (`PREMIUM_REQUIRED`); hiçbir şey yazılmadı. Ekran hata yerine
    /// ödeme ekranını nedeniyle açar (`Router.perform`). Özellik bilinmiyorsa nil.
    case premiumRequired(PremiumFeature?)

    /// Kullanıcıya gösterilen metin.
    var message: String {
        switch self {
        case .demoReadOnly: String(localized: .financeErrorDemoReadOnly)
        case .unavailable: String(localized: .financeErrorUnavailable)
        case .premiumRequired: String(localized: .financeErrorPremiumRequired)
        }
    }
}
