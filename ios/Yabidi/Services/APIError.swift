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
            String(localized: .errorAuthMethodNotConfigured)
        case .cancelled:
            String(localized: .errorRequestCancelled)
        case .network(let code):
            switch code {
            case .notConnectedToInternet, .networkConnectionLost, .dataNotAllowed, .internationalRoamingOff:
                String(localized: .errorNetworkOffline)
            case .timedOut:
                String(localized: .errorNetworkTimedOut)
            default:
                String(localized: .errorNetworkUnreachable)
            }
        case .server(let code, let status):
            Self.message(forServerCode: code, status: status)
        case .signedOut:
            String(localized: .errorAuthSessionExpired)
        case .invalidResponse:
            String(localized: .errorServerInvalidResponse)
        case .signInFailed:
            String(localized: .errorAuthSignInFailed)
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
            String(localized: .errorServerRateLimited)
        case "unauthorized", "invalid_refresh_token", "UNAUTHENTICATED":
            String(localized: .errorAuthSessionExpired)
        case "refresh_token_reused":
            String(localized: .errorAuthSignedOutForSecurity)
        case "invalid_token":
            String(localized: .errorAuthIdentityNotVerified)
        case "conversation_busy":
            String(localized: .errorAssistantConversationBusy)
        case "message_too_long":
            String(localized: .errorAssistantMessageTooLong)
        case "attachment_too_large":
            String(localized: .errorAssistantAttachmentTooLarge)
        case "not_found", "NOT_FOUND":
            String(localized: .errorServerNotFound)
        case "ai_unavailable":
            String(localized: .errorAssistantUnavailable)
        case "unsupported_image", "invalid_image":
            String(localized: .errorPhotoUnreadable)
        default:
            status >= 400 && status < 500
                ? String(localized: .errorServerRequestRejected)
                : String(localized: .errorServerUnavailable)
        }
    }
}
