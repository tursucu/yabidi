import Foundation
import WidgetKit
import os

// Widget'lar özeti sunucudan kendileri okur (docs/decisions/data-on-server.md › Widget'lar): uygulamanın ortak
// Keychain'e yazdığı salt okunur token'la `GET /v1/widget/summary`. Rakamları sunucu hesaplar; widget diske hiçbir şey
// yazmaz, son özet yalnızca bu sürecin belleğinde durur.

/// Widget'ın sunucusu: uygulamayla aynı adres ve kapı anahtarı. Widgets-Info.plist › `YBAPIBaseURL`, `YBAPIClientKey`
/// (derleme ayarları `YB_API_BASE_URL`, `YB_API_CLIENT_KEY`; ios/scripts/testflight.sh xcconfig ile iki hedefe de
/// verir). Kurallar uygulamadaki `APIConfig` ile aynı: ayar boşsa DEBUG'da yerel API, Release'te üretim. DEBUG'da
/// uygulama token'ı başka bir sunucudan aldıysa (`-ybAPIBaseURL`) o sunucu kullanılır.
nonisolated struct WidgetServer: Sendable {
    var baseURL: URL
    /// `X-Yabidi-Key`; boşsa gönderilmez.
    var clientKey: String?

    static func resolve(tokenServer: URL?, bundle: Bundle = .main) -> WidgetServer {
        let key = (bundle.object(forInfoDictionaryKey: "YBAPIClientKey") as? String)?
            .trimmingCharacters(in: .whitespacesAndNewlines)
        let configured = validURL(bundle.object(forInfoDictionaryKey: "YBAPIBaseURL") as? String)
        #if DEBUG
        let url = tokenServer ?? configured ?? URL(string: "http://127.0.0.1:8080")!
        #else
        let url = configured ?? URL(string: "https://api.yabidi.com")!
        #endif
        return WidgetServer(baseURL: url, clientKey: key?.isEmpty == false ? key : nil)
    }

    private static func validURL(_ raw: String?) -> URL? {
        guard let raw = raw?.trimmingCharacters(in: .whitespacesAndNewlines), !raw.isEmpty,
              let url = URL(string: raw), let scheme = url.scheme?.lowercased(),
              scheme == "http" || scheme == "https", url.host() != nil else { return nil }
        return url
    }
}

/// Özet isteği. Her widget türü ve boyutu ayrı zaman çizelgesi ister: aynı süreçteki eşzamanlı çağrılar tek isteği
/// paylaşır. Biten istek yeniden kullanılmaz: uygulama bir değişiklikten sonra yeniden yüklettiğinde özet her zaman
/// sunucudan taze gelir. Son başarılı özet yalnızca ağ hatasında "güncellenemedi" notuyla göstermek için bellekte durur.
actor WidgetSummaryClient {
    enum Outcome: Sendable {
        case summary(WidgetSummary)
        /// Sunucu token'ı reddetti (401): süresi dolmuş, iptal edilmiş ya da döndürülmüş.
        case unauthorized
        /// Ağ ya da sunucu hatası (5xx, 429, çözülemeyen yanıt).
        case failed
    }

    static let shared = WidgetSummaryClient()

    private var inFlight: (token: String, task: Task<Outcome, Never>)?
    private var last: (token: String, summary: WidgetSummary)?

    private static let log = Logger(subsystem: "com.yabidi.app.widgets", category: "summary")
    private static let session: URLSession = {
        let configuration = URLSessionConfiguration.ephemeral
        configuration.timeoutIntervalForRequest = 15
        configuration.timeoutIntervalForResource = 20
        configuration.urlCache = nil
        configuration.waitsForConnectivity = false
        return URLSession(configuration: configuration)
    }()

    func summary(token: String, server: WidgetServer) async -> Outcome {
        if let inFlight, inFlight.token == token { return await inFlight.task.value }
        let task = Task { await Self.fetch(token: token, server: server) }
        inFlight = (token, task)
        let outcome = await task.value
        if inFlight?.token == token { inFlight = nil }
        switch outcome {
        case .summary(let summary): last = (token, summary)
        case .unauthorized: last = nil
        case .failed: break
        }
        return outcome
    }

    /// Bu süreçte bu token'la alınan son özet: ağ hatasında "güncellenemedi" notuyla gösterilir.
    func lastSummary(token: String) -> WidgetSummary? {
        guard let last, last.token == token else { return nil }
        return last.summary
    }

    private static func fetch(token: String, server: WidgetServer) async -> Outcome {
        var request = URLRequest(url: server.baseURL.appending(path: "v1/widget/summary"))
        request.httpMethod = "GET"
        request.setValue("application/json", forHTTPHeaderField: "Accept")
        request.setValue("Bearer " + token, forHTTPHeaderField: "Authorization")
        if let key = server.clientKey { request.setValue(key, forHTTPHeaderField: "X-Yabidi-Key") }
        do {
            let (data, response) = try await session.data(for: request)
            let status = (response as? HTTPURLResponse)?.statusCode ?? 0
            switch status {
            case 200:
                return .summary(try JSONDecoder().decode(WidgetSummary.self, from: data))
            case 401:
                log.notice("widget token'ı reddedildi")
                return .unauthorized
            default:
                log.notice("widget özeti alınamadı: HTTP \(status, privacy: .public)")
                return .failed
            }
        } catch {
            log.notice("widget özeti alınamadı: \(String(describing: error), privacy: .public)")
            return .failed
        }
    }
}

/// Widget'ların zaman çizelgesi.
/// - Örnek veri modu (uygulama örnek verilerle açıldı): uygulamanın pazarındaki örnek görünüm.
/// - Token yok, süresi dolmuş ya da sunucu reddetti: "yabidi’yi aç". Uygulama giriş yapınca widget'ları yeniden yükler.
/// - Özet geldi: şimdi taze rakamlar; yenileme 30 dk sonra, gece yarısı daha yakınsa hemen ardından ("Bugün" sıfırlanır).
///   WidgetKit o zamana kadar yenileyemezse 1 saat sonra (ya da gece yarısında) aynı rakamlar "güncellenemedi" notuyla
///   görünür.
/// - Ağ ya da sunucu hatası: son rakamlar "güncellenemedi" notuyla kalır, 15 dk sonra yeniden denenir. Rakam uydurulmaz.
nonisolated enum WidgetTimeline {
    static let refreshInterval: TimeInterval = 30 * 60
    static let staleAfter: TimeInterval = 60 * 60
    static let retryInterval: TimeInterval = 15 * 60

    enum Source: Sendable {
        case demo(DemoMarket)
        case signedOut
        case live(token: String, server: WidgetServer)
    }

    /// Keychain'deki kimlik (uygulama yazar); widget yalnızca okur.
    static func source(now: Date) -> Source {
        if DataMode.current == .demo { return .demo(DemoMarket.current) }
        switch WidgetCredential.load() {
        case .demo(let market)?:
            return .demo(DemoMarket(rawValue: market) ?? .tr)
        case let .live(token, expiresAt, server)? where expiresAt > now:
            return .live(token: token, server: WidgetServer.resolve(tokenServer: server))
        default:
            return .signedOut
        }
    }

    static func make(now: Date = .now) async -> Timeline<YabidiEntry> {
        switch source(now: now) {
        case .demo(let market):
            return Timeline(entries: [.sample(market: market, at: now)], policy: .never)
        case .signedOut:
            return Timeline(entries: [.openApp(at: now)], policy: .never)
        case .live(let token, let server):
            return await live(token: token, server: server, now: now)
        }
    }

    private static func live(token: String, server: WidgetServer, now: Date) async -> Timeline<YabidiEntry> {
        var used = token
        var outcome = await WidgetSummaryClient.shared.summary(token: token, server: server)
        // Uygulama bu arada token'ı döndürdüyse (her açılışta döner) yenisiyle bir kez daha.
        if case .unauthorized = outcome, case .live(let fresh, let freshServer) = source(now: now), fresh != token {
            used = fresh
            outcome = await WidgetSummaryClient.shared.summary(token: fresh, server: freshServer)
        }
        switch outcome {
        case .summary(let summary):
            let midnight = Calendar.current.date(byAdding: .day, value: 1, to: Calendar.current.startOfDay(for: now))
                ?? now.addingTimeInterval(refreshInterval)
            let staleAt = min(now.addingTimeInterval(staleAfter), midnight)
            let refresh = min(now.addingTimeInterval(refreshInterval), midnight.addingTimeInterval(60))
            return Timeline(entries: [YabidiEntry(date: now, content: .summary(summary)),
                                      YabidiEntry(date: staleAt, content: .summary(summary), isStale: true)],
                            policy: .after(refresh))
        case .unauthorized:
            return Timeline(entries: [.openApp(at: now)], policy: .after(now.addingTimeInterval(staleAfter)))
        case .failed:
            let retry = now.addingTimeInterval(retryInterval)
            if let last = await WidgetSummaryClient.shared.lastSummary(token: used) {
                return Timeline(entries: [YabidiEntry(date: now, content: .summary(last), isStale: true)], policy: .after(retry))
            }
            // Bu süreçte özet yok: boş zaman çizelgesi. WidgetKit ekrandaki son girişi göstermeyi sürdürür (simülatörde
            // denendi); rakam uydurulmaz, 15 dk sonra yeniden denenir.
            return Timeline(entries: [], policy: .after(retry))
        }
    }

    /// Anlık görüntü (galeri dışı): zaman çizelgesinin ilk girişi; hiç özet yoksa "güncellenemedi".
    static func snapshot(now: Date = .now) async -> YabidiEntry {
        await make(now: now).entries.first ?? YabidiEntry(date: now, content: .unavailable)
    }
}
