import Foundation

/// API adresi ve giriş ayarları. Açılışta bir kez okunur; her iş parçacığından kullanılabilir.
nonisolated struct APIConfig: Sendable {
    /// Sunucu kökü; `v1/...` ve `graphql` buna eklenir.
    var baseURL: URL
    /// Google iOS istemci kimliği (`Info.plist` › `YBGoogleClientID`). Boşsa Google ile giriş kapalıdır.
    var googleClientID: String?
    /// Apple kimlik token'ının `aud` değeri; sunucudaki `APPLE_BUNDLE_ID` ile aynı olmalı.
    var appleBundleID: String
    /// Sohbet isteğindeki `appVersion`: "1.0 (42)".
    var appVersion: String
    /// Test sunucusunun kapı anahtarı (`X-Yabidi-Key`); tarayıcı ve botlar anahtarsız 404 alır. Boşsa başlık gönderilmez.
    var clientKey: String? = nil

    static let current = APIConfig(bundle: .main, defaults: .standard)

    static let productionBaseURL = URL(string: "https://api.yabidi.com")!
    /// Yerel Docker API'si (`api/docker-compose.yml`).
    static let localBaseURL = URL(string: "http://127.0.0.1:8080")!

    init(baseURL: URL, googleClientID: String?, appleBundleID: String, appVersion: String, clientKey: String? = nil) {
        self.baseURL = baseURL
        self.googleClientID = googleClientID
        self.appleBundleID = appleBundleID
        self.appVersion = appVersion
        self.clientKey = clientKey
    }

    init(bundle: Bundle, defaults: UserDefaults) {
        let clientID = (bundle.object(forInfoDictionaryKey: "YBGoogleClientID") as? String)?
            .trimmingCharacters(in: .whitespacesAndNewlines)
        let version = bundle.object(forInfoDictionaryKey: "CFBundleShortVersionString") as? String ?? "0"
        let build = bundle.object(forInfoDictionaryKey: "CFBundleVersion") as? String ?? "0"
        let key = (bundle.object(forInfoDictionaryKey: "YBAPIClientKey") as? String)?
            .trimmingCharacters(in: .whitespacesAndNewlines)
        self.init(baseURL: Self.resolveBaseURL(bundle, defaults),
                  googleClientID: clientID?.isEmpty == false ? clientID : nil,
                  appleBundleID: bundle.bundleIdentifier ?? "com.yabidi.app",
                  appVersion: "\(version) (\(build))",
                  clientKey: key?.isEmpty == false ? key : nil)
    }

    /// Sıra: DEBUG'da `-ybAPIBaseURL http://192.168.1.20:8080` açılış argümanı; sonra derleme ayarı
    /// (`YB_API_BASE_URL` → Info.plist `YBAPIBaseURL`, ör. test sunucusu); yoksa DEBUG'da yerel API, Release'te üretim.
    private static func resolveBaseURL(_ bundle: Bundle, _ defaults: UserDefaults) -> URL {
        #if DEBUG
        if let url = validURL(defaults.string(forKey: "ybAPIBaseURL")) { return url }
        #endif
        if let url = validURL(bundle.object(forInfoDictionaryKey: "YBAPIBaseURL") as? String) { return url }
        #if DEBUG
        return localBaseURL
        #else
        return productionBaseURL
        #endif
    }

    private static func validURL(_ raw: String?) -> URL? {
        guard let raw = raw?.trimmingCharacters(in: .whitespacesAndNewlines), !raw.isEmpty,
              let url = URL(string: raw), let scheme = url.scheme?.lowercased(),
              scheme == "http" || scheme == "https", url.host() != nil else { return nil }
        return url
    }

    /// `path` baştaki "/" olsun olmasın köke eklenir: "v1/chat" → "http://127.0.0.1:8080/v1/chat".
    func url(_ path: String) -> URL {
        baseURL.appending(path: path.hasPrefix("/") ? String(path.dropFirst()) : path)
    }

    /// Google yönlendirme şeması: istemci kimliğinin ters çevrilmişi.
    /// "123-abc.apps.googleusercontent.com" → "com.googleusercontent.apps.123-abc"
    var googleRedirectScheme: String? {
        guard let googleClientID else { return nil }
        return googleClientID.split(separator: ".").reversed().joined(separator: ".")
    }
}
