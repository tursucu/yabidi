import Foundation

/// Sunucu işleminin telefonda çözülen hataları. Sunucu, ağ ve oturum hataları uygulamanın ağ katmanındadır (`APIError`).
enum FinanceOperationError: Error, Equatable, Sendable {
    /// Örnek veri modu: hesap sunucuda yapıldığı için değişiklik kaydedilmez, önizleme hesaplanmaz.
    case demoReadOnly
    /// Oturum kapandı ya da işlem yapılacak sunucu bağlantısı yok (örneğin çıkış sırasında).
    case unavailable

    /// Kullanıcıya gösterilen metin.
    var message: String {
        switch self {
        case .demoReadOnly: String(localized: "Örnek veride değişiklik kaydedilmez.")
        case .unavailable: String(localized: "Değişiklik kaydedilemedi")
        }
    }
}
