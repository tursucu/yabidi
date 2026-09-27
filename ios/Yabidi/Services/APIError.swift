import Foundation

/// Ağ katmanının hataları. `errorDescription` kullanıcıya gösterilebilir Türkçe metindir.
nonisolated enum APIError: LocalizedError, Sendable, Equatable {
    /// Ayar eksik: Google istemci kimliği boş ya da Apple ile giriş bu yapıda kullanılamıyor.
    case notConfigured
    /// Kullanıcı ya da uygulama iptal etti.
    case cancelled
    /// Sunucuya ulaşılamadı (bağlantı yok, zaman aşımı, bağlantı koptu).
    case network(URLError.Code)
    /// Sunucu hata döndü: `{"error":{"code":"rate_limited",…}}` kodu ve HTTP durumu. GraphQL hatalarında durum 200'dür.
    case server(code: String, status: Int)
    /// Oturum yok ya da yenilenemedi; kullanıcı yeniden giriş yapmalı.
    case signedOut
    /// Yanıt beklenen biçimde değil.
    case invalidResponse
    /// Apple ya da Google girişi tamamlanamadı.
    case signInFailed

    var errorDescription: String? {
        switch self {
        case .notConfigured:
            String(localized: "Bu giriş yöntemi henüz hazır değil.")
        case .cancelled:
            String(localized: "İşlem iptal edildi.")
        case .network(let code):
            switch code {
            case .notConnectedToInternet, .networkConnectionLost, .dataNotAllowed, .internationalRoamingOff:
                String(localized: "İnternet bağlantısı yok. Bağlantını kontrol edip tekrar dene.")
            case .timedOut:
                String(localized: "Sunucu zamanında yanıt vermedi. Tekrar dene.")
            default:
                String(localized: "Sunucuya ulaşılamadı. Biraz sonra tekrar dene.")
            }
        case .server(let code, let status):
            Self.message(forServerCode: code, status: status)
        case .signedOut:
            String(localized: "Oturumun sona erdi. Devam etmek için tekrar giriş yap.")
        case .invalidResponse:
            String(localized: "Sunucudan beklenmeyen bir yanıt geldi. Biraz sonra tekrar dene.")
        case .signInFailed:
            String(localized: "Giriş tamamlanamadı. Tekrar dene.")
        }
    }

    /// `POST /v1/auth/refresh` yenileme token'ını reddetti: oturum kapanır, kullanıcı yeniden giriş yapar.
    var rejectsRefreshToken: Bool {
        guard case .server(let code, let status) = self, status == 401 else { return false }
        return code == "invalid_refresh_token" || code == "refresh_token_reused"
    }

    private static func message(forServerCode code: String, status: Int) -> String {
        switch code {
        case "rate_limited":
            String(localized: "Çok fazla istek gönderildi. Biraz sonra tekrar dene.")
        case "unauthorized", "invalid_refresh_token", "UNAUTHENTICATED":
            String(localized: "Oturumun sona erdi. Devam etmek için tekrar giriş yap.")
        case "refresh_token_reused":
            String(localized: "Oturum güvenlik nedeniyle kapatıldı. Tekrar giriş yap.")
        case "invalid_token":
            String(localized: "Kimliğin doğrulanamadı. Tekrar giriş yapmayı dene.")
        case "conversation_busy":
            String(localized: "Bu sohbette bir cevap sürüyor. Bitince tekrar dene.")
        case "message_too_long":
            String(localized: "Mesajın çok uzun. En çok 4.000 karakter yazabilirsin.")
        case "not_found", "NOT_FOUND":
            String(localized: "Aradığın kayıt bulunamadı.")
        case "ai_unavailable":
            String(localized: "Asistan şu an kullanılamıyor.")
        case "unsupported_image", "invalid_image":
            String(localized: "Bu fotoğraf okunamadı. Başka bir fotoğraf seç.")
        default:
            status >= 400 && status < 500
                ? String(localized: "İstek işlenemedi. Uygulamayı güncelleyip tekrar dene.")
                : String(localized: "Sunucu şu an yanıt veremiyor. Biraz sonra tekrar dene.")
        }
    }
}
