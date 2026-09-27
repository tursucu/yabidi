import Foundation

/// Giriş sağlayıcısı. REST "apple" yazar, GraphQL `APPLE`; ikisi de okunur. `email`: e-postayla kodlu giriş.
nonisolated enum AuthProvider: String, Codable, Sendable {
    case apple, google, email, dev

    init(from decoder: any Decoder) throws {
        let container = try decoder.singleValueContainer()
        let raw = try container.decode(String.self)
        guard let value = AuthProvider(rawValue: raw.lowercased()) else {
            throw DecodingError.dataCorruptedError(in: container, debugDescription: "Bilinmeyen sağlayıcı: \(raw)")
        }
        self = value
    }
}

/// Giriş ve yenileme yanıtındaki kullanıcı özeti.
nonisolated struct AuthUser: Codable, Sendable, Equatable, Identifiable {
    let id: String
    var displayName: String?
    var email: String?
    var provider: AuthProvider

    /// Keychain'e yazılan hâli: yalnızca kimlik ve sağlayıcı. Ad ve e-posta telefonda saklanmaz; bellekte `me`'den gelir
    /// (`ProfileService`).
    var forStorage: AuthUser { AuthUser(id: id, displayName: nil, email: nil, provider: provider) }
}

/// Oturum. Erişim token'ı yalnızca bellekte durur; Keychain'e yenileme token'ı ve kullanıcı özeti yazılır.
nonisolated struct AuthSession: Sendable, Equatable {
    /// Erişim token'ı (15 dk). Açılışta boştur; ilk yetkili istek yeniler.
    var accessToken: String
    /// Gerçek saat (`Date()`). `AppClock` sabit bir güne bağlı olduğu için token süresinde kullanılmaz.
    var accessTokenExpiresAt: Date
    /// Yenileme token'ı (60 gün, her yenilemede değişir). Dev token oturumunda yoktur.
    var refreshToken: String?
    var user: AuthUser

    /// Token yoksa ya da bir dakikadan az kaldıysa yenilenir.
    func needsRefresh(now: Date = Date()) -> Bool {
        accessToken.isEmpty || accessTokenExpiresAt.timeIntervalSince(now) < 60
    }
}

/// `POST /v1/auth/{apple,google,email/verify,refresh}` yanıtı.
nonisolated struct TokenResponse: Decodable, Sendable {
    let accessToken: String
    let refreshToken: String
    let expiresIn: Int
    let user: AuthUser
}

/// `POST /v1/auth/apple` gövdesi.
nonisolated struct AppleSignInBody: Encodable, Sendable {
    struct FullName: Encodable, Sendable {
        var givenName: String
        var familyName: String
    }

    var identityToken: String
    var rawNonce: String
    var authorizationCode: String?
    /// Yalnızca ilk girişte gelir.
    var fullName: FullName?
    /// Yalnızca ilk girişte gelir.
    var email: String?
}

nonisolated struct GoogleSignInBody: Encodable, Sendable {
    var idToken: String
}

/// `POST /v1/auth/refresh` ve `/v1/auth/logout` gövdesi.
nonisolated struct RefreshTokenBody: Encodable, Sendable {
    var refreshToken: String
}

/// Keychain'deki kayıt (tek öğe, atomik yazılır). Kullanıcıdan yalnızca kimlik ve sağlayıcı yazılır (`AuthUser.forStorage`).
nonisolated struct StoredSession: Codable, Sendable {
    var refreshToken: String?
    /// Yalnızca DEBUG: API'nin `DEV_TOKEN`'ı.
    var devToken: String?
    var user: AuthUser
}
