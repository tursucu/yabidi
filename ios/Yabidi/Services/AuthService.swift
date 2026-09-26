import AuthenticationServices
import Foundation
import Observation
import os

/// Oturumu yönetir: Apple, Google ve e-postayla (kodlu) giriş, zorunlu telefon doğrulaması, token yenileme, çıkış.
/// Uygulamada tek örnek kullanılır (`shared`); iki örnek aynı yenileme token'ını ayrı ayrı yenilerse sunucu bunu tekrar
/// kullanım sayar ve oturum ailesini kapatır.
///
/// Erişim token'ı yalnızca bellekte durur. Keychain'de (`com.yabidi.app.auth`) yenileme token'ı ve kullanıcı özeti durur.
/// Ekran durumu (`yb.session`) kurulum akışınındır; servis yalnızca çıkışta ve oturum düştüğünde onu `signedOut` yapar.
@Observable
final class AuthService {
    static let shared = AuthService()

    /// Telefon doğrulaması (docs/decisions/auth-and-notifications.md §2). Her oturum `unknown` başlar; RootView `me`
    /// ile öğrenir. `required` iken telefon ekranı açılır ve finans verisi yüklenmez (sunucu zaten reddeder).
    enum PhoneStatus: Equatable {
        case unknown, required, verified
    }

    /// nil ise çıkış yapılmış.
    private(set) var session: AuthSession?
    private(set) var phoneStatus: PhoneStatus = .unknown

    var user: AuthUser? { session?.user }
    var isSignedIn: Bool { session != nil }

    @ObservationIgnored let config: APIConfig
    @ObservationIgnored private let keychain: KeychainStore
    @ObservationIgnored private let transport: HTTPTransport
    /// Süren yenileme; aynı anda çağıranlar bunu bekler.
    @ObservationIgnored private var refreshTask: Task<AuthSession, any Error>?
    /// Giriş ve çıkışta artar; önceki oturuma ait geç gelen yanıtlar (`me`, telefon doğrulaması) yok sayılır.
    @ObservationIgnored private var sessionEpoch = 0

    private static let sessionAccount = "session"
    private static let installedKey = "yb.auth.installed"
    private static let log = Logger(subsystem: "com.yabidi.app", category: "auth")

    init(config: APIConfig = .current, keychain: KeychainStore = KeychainStore(), transport: HTTPTransport? = nil) {
        self.config = config
        self.keychain = keychain
        self.transport = transport ?? HTTPTransport(config: config)
        restore()
    }

    // MARK: - Giriş

    /// Apple ile giriş: rastgele ham nonce üretir, isteğe SHA-256 özetini koyar; sunucu ham nonce ile doğrular.
    @discardableResult
    func signInWithApple() async throws -> AuthUser {
        guard let anchor = PresentationAnchor.current() else { throw APIError.signInFailed }
        let rawNonce = try AuthCrypto.randomToken()
        let credential = try await AppleSignInFlow(anchor: anchor).run(nonce: AuthCrypto.sha256Hex(rawNonce))
        guard let tokenData = credential.identityToken, let identityToken = String(data: tokenData, encoding: .utf8) else {
            throw APIError.signInFailed
        }
        var fullName: AppleSignInBody.FullName?
        let given = credential.fullName?.givenName ?? "", family = credential.fullName?.familyName ?? ""
        if !given.isEmpty || !family.isEmpty { fullName = .init(givenName: given, familyName: family) }
        let body = AppleSignInBody(identityToken: identityToken, rawNonce: rawNonce,
                                   authorizationCode: credential.authorizationCode.flatMap { String(data: $0, encoding: .utf8) },
                                   fullName: fullName, email: credential.email)
        let response = try await transport.post("v1/auth/apple", body: body, decoding: TokenResponse.self)
        return beginSession(response).user
    }

    /// Google ile giriş: `ASWebAuthenticationSession` + PKCE (S256), kod Google'da ID token'a çevrilir, sonra
    /// `POST /v1/auth/google`. `YBGoogleClientID` boşsa hemen `notConfigured` fırlatır.
    @discardableResult
    func signInWithGoogle() async throws -> AuthUser {
        guard let clientID = config.googleClientID, let scheme = config.googleRedirectScheme else { throw APIError.notConfigured }
        guard let anchor = PresentationAnchor.current() else { throw APIError.signInFailed }
        let verifier = try AuthCrypto.randomToken()
        let state = try AuthCrypto.randomToken(byteCount: 16)
        let redirectURI = scheme + ":/oauth2redirect"
        let url = GoogleOAuth.authorizationURL(clientID: clientID, redirectURI: redirectURI,
                                               challenge: AuthCrypto.pkceChallenge(for: verifier), state: state)
        let callback = try await GoogleSignInFlow(anchor: anchor).authorize(url: url, callbackScheme: scheme)
        let code = try GoogleOAuth.code(from: callback, expectedState: state)
        let idToken = try await GoogleOAuth.exchange(code: code, clientID: clientID, redirectURI: redirectURI,
                                                     verifier: verifier, transport: transport)
        let response = try await transport.post("v1/auth/google", body: GoogleSignInBody(idToken: idToken), decoding: TokenResponse.self)
        return beginSession(response).user
    }

    // MARK: - E-postayla giriş (şifresiz, kodlu)

    /// Adrese 6 haneli giriş kodu gönderir (`POST /v1/auth/email/start` → 204). Kayıt ve giriş aynı akıştır; adres
    /// kayıtlı olsun olmasın yanıt aynıdır. Hatalar `VerificationError` (geçersiz adres, bekleme süresi, gönderilemiyor)
    /// ya da `APIError` (ağ) olarak gelir.
    func startEmailSignIn(email: String) async throws {
        _ = try await codeRequest("v1/auth/email/start", body: EmailStartBody(email: email), authorized: false)
    }

    /// Kodu doğrular; oturum Apple ve Google girişindeki gibi açılır (`POST /v1/auth/email/verify` → `TokenResponse`).
    /// Yanlış ya da süresi dolmuş kod 400 `code_invalid`'dir (401 değil; yenileme tetiklenmez).
    @discardableResult
    func verifyEmailCode(email: String, code: String) async throws -> AuthUser {
        let data = try await codeRequest("v1/auth/email/verify", body: EmailVerifyBody(email: email, code: code),
                                         authorized: false)
        let response: TokenResponse
        do { response = try JSONDecoder().decode(TokenResponse.self, from: data) } catch { throw APIError.invalidResponse }
        return beginSession(response).user
    }

    // MARK: - Telefon doğrulaması

    /// v1'de telefon isteğe bağlı (kurucu, 26 Eylül): ekran girişte açılmaz, yalnızca sunucu PHONE_VERIFICATION_REQUIRED
    /// döndürürse açılır (`markPhoneVerificationRequired`).
    static let phoneRequiredUpfront = false

    /// `me` ile telefonun doğrulanıp doğrulanmadığını öğrenir (girişten sonra ve açılışta). Sunucuya ulaşılamazsa durum
    /// değişmez; sunucu zorunluluğu kendisi uyguladığı için finans yüklemesi PHONE_VERIFICATION_REQUIRED ile yine
    /// telefon ekranına döner.
    @discardableResult
    func refreshPhoneStatus() async -> PhoneStatus {
        guard isSignedIn else { return .unknown }
        let epoch = sessionEpoch
        do {
            let profile = try await APIClient(auth: self, transport: transport).me()
            if epoch == sessionEpoch {
                phoneStatus = profile.phoneVerified || !Self.phoneRequiredUpfront ? .verified : .required
            }
        } catch {
            Self.log.notice("telefon durumu okunamadı: \(String(describing: error), privacy: .public)")
        }
        return phoneStatus
    }

    /// Sunucu PHONE_VERIFICATION_REQUIRED döndürdü: telefon ekranı açılır.
    func markPhoneVerificationRequired() {
        guard isSignedIn else { return }
        phoneStatus = .required
    }

    /// Numaraya SMS ile 6 haneli kod gönderir (`POST /v1/phone/start` → 204). Numara E.164 ("+905321234567").
    /// Numaranın başka hesapta olup olmadığı burada söylenmez; doğrulamada ortaya çıkar.
    func startPhoneVerification(phone: String) async throws {
        _ = try await codeRequest("v1/phone/start", body: PhoneStartBody(phone: phone), authorized: true)
    }

    /// SMS kodunu doğrular; numara hesaba yazılır ve telefon ekranı kapanır (`POST /v1/phone/verify`). Numara başka
    /// hesapta doğrulanmışsa `VerificationError.phoneInUse` (kod tüketilmiştir; yeni numarayla baştan başlanır).
    func verifyPhone(phone: String, code: String) async throws {
        let epoch = sessionEpoch
        _ = try await codeRequest("v1/phone/verify", body: PhoneVerifyBody(phone: phone, code: code), authorized: true)
        if epoch == sessionEpoch { phoneStatus = .verified }
    }

    /// Kod uçları (e-posta, telefon): JSON POST, 2xx dışı yanıt `VerificationError` ya da `APIError` olur; 429'da
    /// `Retry-After` okunur. Oturumlu uçta 401 gelirse token yenilenip bir kez tekrar denenir.
    private func codeRequest(_ path: String, body: some Encodable, authorized: Bool) async throws -> Data {
        let payload: Data
        do { payload = try JSONEncoder().encode(body) } catch { throw APIError.invalidResponse }
        var bearer: String?
        if authorized { bearer = try await refreshIfNeeded() }
        var (data, response) = try await transport.data(for: transport.request(path, json: payload, bearer: bearer))
        if response.statusCode == 401, let bearer {
            let fresh = try await accessTokenAfterUnauthorized(bearer)
            (data, response) = try await transport.data(for: transport.request(path, json: payload, bearer: fresh))
        }
        guard (200..<300).contains(response.statusCode) else {
            throw VerificationError.from(status: response.statusCode, body: data,
                                         retryAfter: response.value(forHTTPHeaderField: "Retry-After"))
        }
        return data
    }

    #if DEBUG
    /// Bu süreçte dev token kullanıldı ya da çıkış yapıldı: açılış ekranı `-ybDevToken` ile kendiliğinden giriş yapmaz
    /// (açık çıkış geçerli kalsın, reddedilen token döngüye girmesin).
    @ObservationIgnored private(set) var devTokenConsumed = false

    /// Açılış ekranı için: `-ybDevToken` verildiyse ve bu süreçte henüz kullanılmadıysa onunla giriş yapar.
    func signInWithLaunchDevTokenIfNeeded() {
        let token = UserDefaults.standard.string(forKey: "ybDevToken")?.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !isSignedIn, !devTokenConsumed, let token, !token.isEmpty else { return }
        _ = try? useDevToken(token)
    }

    /// Yerel test: API'nin `DEV_TOKEN`'ını Bearer olarak kullanır ve Keychain'e yazar (mevcut oturumun yerine geçer).
    /// Token verilmezse `ybDevToken` okunur: `-ybDevToken <token>` açılış argümanı.
    @discardableResult
    func useDevToken(_ token: String? = nil) throws -> AuthUser {
        let raw = token ?? UserDefaults.standard.string(forKey: "ybDevToken") ?? ""
        let value = raw.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !value.isEmpty else { throw APIError.notConfigured }
        devTokenConsumed = true
        let user = AuthUser(id: "dev", displayName: "Geliştirici", email: nil, provider: .dev)
        refreshTask = nil
        sessionEpoch += 1
        phoneStatus = .unknown
        session = AuthSession(accessToken: value, accessTokenExpiresAt: .distantFuture, refreshToken: nil, user: user)
        persist(StoredSession(refreshToken: nil, devToken: value, user: user))
        return user
    }
    #endif

    // MARK: - Token

    /// Geçerli erişim token'ı. Token yoksa ya da bir dakikadan az kaldıysa `POST /v1/auth/refresh` ile yeniler;
    /// aynı anda çağıranlar tek yenilemeyi paylaşır.
    @discardableResult
    func refreshIfNeeded() async throws -> String {
        guard let current = session else { throw APIError.signedOut }
        if refreshTask == nil, !current.needsRefresh() { return current.accessToken }
        if current.refreshToken == nil { return current.accessToken }
        return try await rotate().accessToken
    }

    /// 401 alan istek için: token bu arada yenilendiyse yenisini verir, yoksa yeniler. Dev token reddedilirse oturum kapanır.
    func accessTokenAfterUnauthorized(_ rejected: String) async throws -> String {
        guard let current = session else { throw APIError.signedOut }
        if refreshTask == nil, current.accessToken != rejected, !current.needsRefresh() { return current.accessToken }
        guard current.refreshToken != nil else {
            endSession()
            throw APIError.signedOut
        }
        return try await rotate().accessToken
    }

    /// Tek uçuşlu yenileme. Sonuç, istek sürerken oturum değişmediyse (çıkış, yeni giriş) kabul edilir.
    private func rotate() async throws -> AuthSession {
        if let refreshTask { return try await refreshTask.value }
        guard let refreshToken = session?.refreshToken else { throw APIError.signedOut }
        let task = Task { () async throws -> AuthSession in
            do {
                let response = try await self.transport.post("v1/auth/refresh", body: RefreshTokenBody(refreshToken: refreshToken),
                                                              decoding: TokenResponse.self)
                guard self.session?.refreshToken == refreshToken else { throw APIError.signedOut }
                return self.adopt(response)
            } catch let error as APIError where error.rejectsRefreshToken {
                Self.log.notice("yenileme token'ı reddedildi, oturum kapanıyor")
                if self.session?.refreshToken == refreshToken { self.endSession() }
                throw APIError.signedOut
            }
        }
        refreshTask = task
        let result = await task.result
        if refreshTask == task { refreshTask = nil }
        return try result.get()
    }

    // MARK: - Çıkış

    /// Yerel oturumu hemen kapatır ve Keychain'i temizler. Sonra biten oturumun token'ıyla bu cihazın bildirim kaydı
    /// silinir (`unregisterDevice`) ve sunucuda oturum ailesi kapatılır (`POST /v1/auth/logout`). Sunucuya
    /// ulaşılamasa da yerel çıkış tamamdır.
    func signOut() async {
        let ending = session
        #if DEBUG
        devTokenConsumed = true
        #endif
        endSession()
        guard let ending else { return }
        var refreshToken = ending.refreshToken
        if PushService.shared.deviceToken != nil {
            // Erişim token'ının süresi dolmuşsa bir kez yenilenir (yeni oturum açılmaz; çıkış yeni yenileme token'ıyla yapılır).
            var bearer: String? = ending.needsRefresh() ? nil : ending.accessToken
            if bearer == nil, let token = refreshToken,
               let fresh = try? await transport.post("v1/auth/refresh", body: RefreshTokenBody(refreshToken: token),
                                                     decoding: TokenResponse.self) {
                bearer = fresh.accessToken
                refreshToken = fresh.refreshToken
            }
            if let bearer { await PushService.shared.unregisterDevice(bearer: bearer) }
        }
        guard let refreshToken else { return }
        do {
            try await transport.post("v1/auth/logout", body: RefreshTokenBody(refreshToken: refreshToken))
        } catch {
            Self.log.notice("çıkış sunucuya iletilemedi: \(String(describing: error), privacy: .public)")
        }
    }

    // MARK: - Oturum kaydı

    private func restore() {
        // Uygulama silinip yeniden kurulunca Keychain öğeleri kalır; ilk açılışta eski oturumu sil.
        let defaults = UserDefaults.standard
        if !defaults.bool(forKey: Self.installedKey) {
            try? keychain.delete(account: Self.sessionAccount)
            defaults.set(true, forKey: Self.installedKey)
        }
        var stored: StoredSession?
        do {
            if let data = try keychain.read(account: Self.sessionAccount) {
                stored = try JSONDecoder().decode(StoredSession.self, from: data)
            }
        } catch {
            Self.log.error("Keychain oturumu okunamadı: \(String(describing: error), privacy: .public)")
        }
        if let stored, let refreshToken = stored.refreshToken, !refreshToken.isEmpty {
            session = AuthSession(accessToken: "", accessTokenExpiresAt: .distantPast, refreshToken: refreshToken, user: stored.user)
            return
        }
        #if DEBUG
        let launchToken = defaults.string(forKey: "ybDevToken")?.trimmingCharacters(in: .whitespacesAndNewlines)
        if let token = launchToken?.isEmpty == false ? launchToken : stored?.devToken {
            _ = try? useDevToken(token)
        }
        #endif
    }

    /// Yeni giriş (Apple, Google, e-posta): oturum kaydedilir, oturuma bağlı durum (telefon) sıfırlanır.
    private func beginSession(_ response: TokenResponse) -> AuthSession {
        sessionEpoch += 1
        phoneStatus = .unknown
        return adopt(response)
    }

    @discardableResult
    private func adopt(_ response: TokenResponse) -> AuthSession {
        let adopted = AuthSession(accessToken: response.accessToken,
                                  accessTokenExpiresAt: Date().addingTimeInterval(TimeInterval(max(0, response.expiresIn))),
                                  refreshToken: response.refreshToken, user: response.user)
        persist(StoredSession(refreshToken: response.refreshToken, devToken: nil, user: response.user))
        // Yeni oturum: eski oturumun süren yenilemesine yeni çağrılar bağlanmasın.
        refreshTask = nil
        session = adopted
        return adopted
    }

    private func persist(_ stored: StoredSession) {
        do {
            try keychain.save(JSONEncoder().encode(stored), account: Self.sessionAccount)
        } catch {
            Self.log.error("oturum Keychain'e yazılamadı: \(String(describing: error), privacy: .public)")
        }
    }

    /// Oturumu kapatır ve kurulum akışını başa döndürür (`RootView` › `yb.session`).
    private func endSession() {
        refreshTask = nil
        sessionEpoch += 1
        phoneStatus = .unknown
        session = nil
        do {
            try keychain.delete(account: Self.sessionAccount)
        } catch {
            Self.log.error("Keychain oturumu silinemedi: \(String(describing: error), privacy: .public)")
        }
        UserDefaults.standard.set(SessionState.signedOut.rawValue, forKey: "yb.session")
    }
}

extension Notification.Name {
    /// Sunucu PHONE_VERIFICATION_REQUIRED döndürdü (FinanceSync yayınlar); RootView telefon ekranını açar.
    static let ybPhoneVerificationRequired = Notification.Name("yb.phoneVerificationRequired")
}

// MARK: - Kodlu doğrulama

/// E-posta ve telefon kodu uçlarının hataları (docs/decisions/auth-and-notifications.md). `errorDescription`
/// kullanıcıya gösterilebilir Türkçe metindir; bunların dışındaki hatalar `APIError` olarak gelir.
nonisolated enum VerificationError: LocalizedError, Sendable, Equatable {
    /// `invalid_email` (400).
    case invalidEmail
    /// `invalid_phone` (400): numara E.164 değil.
    case invalidPhone
    /// `code_invalid` (400): kod yanlış, süresi dolmuş ya da kullanılmış.
    case codeInvalid
    /// `code_attempts_exceeded` (400): beşinci yanlış denemeden sonra; yeni kod istenmeli.
    case attemptsExceeded
    /// `too_many_requests` (429): `Retry-After` saniye sonra yeniden denenebilir (başlık yoksa nil).
    case tooManyRequests(retryAfter: Int?)
    /// `phone_in_use` (409): numara başka bir hesapta doğrulanmış; kod tüketildi.
    case phoneInUse
    /// `unavailable` (503): e-posta ya da SMS şu an gönderilemiyor.
    case unavailable

    var errorDescription: String? {
        switch self {
        case .invalidEmail:
            String(localized: "Geçerli bir e-posta adresi yaz. Örn. ad@ornek.com")
        case .invalidPhone:
            String(localized: "Bu numara geçerli görünmüyor. Ülke kodunu ve numarayı kontrol et.")
        case .codeInvalid:
            String(localized: "Kod yanlış ya da süresi dolmuş. Tekrar dene ya da yeni kod iste.")
        case .attemptsExceeded:
            String(localized: "Çok fazla yanlış deneme yapıldı. Yeni kod iste.")
        case .tooManyRequests(let seconds):
            if let seconds {
                String(localized: "Çok fazla deneme yapıldı. \(Self.waitText(seconds)) sonra tekrar dene.")
            } else {
                String(localized: "Çok fazla deneme yapıldı. Biraz sonra tekrar dene.")
            }
        case .phoneInUse:
            String(localized: "Bu numara başka bir hesapta doğrulanmış. Başka bir numara dene.")
        case .unavailable:
            String(localized: "Kod şu an gönderilemiyor. Biraz sonra tekrar dene.")
        }
    }

    /// Bekleme süresi: "45 saniye", "3 dakika", "1 saat" (yukarı yuvarlanır).
    static func waitText(_ seconds: Int) -> String {
        let seconds = max(1, seconds)
        if seconds < 60 { return String(localized: "\(seconds) saniye") }
        let minutes = (seconds + 59) / 60
        if minutes < 60 { return String(localized: "\(minutes) dakika") }
        return String(localized: "\((minutes + 59) / 60) saat")
    }

    /// 2xx dışı yanıttan hata: bilinen kodlar `VerificationError`, diğerleri `APIError` (`HTTPTransport.serverError`).
    static func from(status: Int, body: Data, retryAfter: String?) -> any Error {
        let error = HTTPTransport.serverError(status: status, body: body)
        guard case .server(let code, _) = error else { return error }
        switch code {
        case "invalid_email": return VerificationError.invalidEmail
        case "invalid_phone": return VerificationError.invalidPhone
        case "code_invalid": return VerificationError.codeInvalid
        case "code_attempts_exceeded": return VerificationError.attemptsExceeded
        case "too_many_requests", "rate_limited":
            let seconds = retryAfter.flatMap { Int($0.trimmingCharacters(in: .whitespaces)) }.flatMap { $0 > 0 ? $0 : nil }
            return VerificationError.tooManyRequests(retryAfter: seconds)
        case "phone_in_use": return VerificationError.phoneInUse
        case "unavailable": return VerificationError.unavailable
        default: return error
        }
    }
}

/// `POST /v1/auth/email/start` gövdesi.
private nonisolated struct EmailStartBody: Encodable, Sendable {
    var email: String
}

/// `POST /v1/auth/email/verify` gövdesi.
private nonisolated struct EmailVerifyBody: Encodable, Sendable {
    var email: String
    var code: String
}

/// `POST /v1/phone/start` gövdesi.
private nonisolated struct PhoneStartBody: Encodable, Sendable {
    var phone: String
}

/// `POST /v1/phone/verify` gövdesi. Yanıt `{phone, phoneVerifiedAt}`; telefon durumu yanıttan değil başarıdan okunur.
private nonisolated struct PhoneVerifyBody: Encodable, Sendable {
    var phone: String
    var code: String
}
