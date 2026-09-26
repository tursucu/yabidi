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

    static let current = APIConfig(bundle: .main, defaults: .standard)

    static let productionBaseURL = URL(string: "https://api.yabidi.com")!
    /// Yerel Docker API'si (`api/docker-compose.yml`).
    static let localBaseURL = URL(string: "http://127.0.0.1:8080")!

    init(baseURL: URL, googleClientID: String?, appleBundleID: String, appVersion: String) {
        self.baseURL = baseURL
        self.googleClientID = googleClientID
        self.appleBundleID = appleBundleID
        self.appVersion = appVersion
    }

    init(bundle: Bundle, defaults: UserDefaults) {
        let clientID = (bundle.object(forInfoDictionaryKey: "YBGoogleClientID") as? String)?
            .trimmingCharacters(in: .whitespacesAndNewlines)
        let version = bundle.object(forInfoDictionaryKey: "CFBundleShortVersionString") as? String ?? "0"
        let build = bundle.object(forInfoDictionaryKey: "CFBundleVersion") as? String ?? "0"
        self.init(baseURL: Self.resolveBaseURL(defaults),
                  googleClientID: clientID?.isEmpty == false ? clientID : nil,
                  appleBundleID: bundle.bundleIdentifier ?? "com.yabidi.app",
                  appVersion: "\(version) (\(build))")
    }

    /// DEBUG'da varsayılan yerel API; `-ybAPIBaseURL http://192.168.1.20:8080` ile değişir. Release'te hep üretim adresi.
    private static func resolveBaseURL(_ defaults: UserDefaults) -> URL {
        #if DEBUG
        if let raw = defaults.string(forKey: "ybAPIBaseURL")?.trimmingCharacters(in: .whitespacesAndNewlines),
           let url = URL(string: raw), let scheme = url.scheme?.lowercased(),
           scheme == "http" || scheme == "https", url.host() != nil {
            return url
        }
        return localBaseURL
        #else
        return productionBaseURL
        #endif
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
