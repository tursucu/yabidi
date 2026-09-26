import Foundation
import Observation
import UIKit
import UserNotifications
import os

/// Anlık bildirimler (docs/decisions/auth-and-notifications.md §3). Hatırlatmaları sunucu hesaplar ve APNs ile gönderir;
/// uygulama izin ister, cihaz token'ını hesaba kaydeder (`registerDevice`), çıkışta siler (`unregisterDevice`),
/// öndeyken bildirimi bant olarak gösterir ve dokununca `link` derin bağlantısını açar.
/// Yalnızca gerçek modda çalışır; örnek veride APNs'e ve sunucuya dokunmaz.
@Observable
final class PushService {
    static let shared = PushService()

    /// Dokunulan bildirimin bağlantısı (`yabidi://…`). RootView uygulama ekranı açık ve kilitsizken açar, sonra boşaltır.
    var pendingLink: URL?

    /// Bu süreçte APNs'ten gelen cihaz token'ı (küçük harf hex). Saklanmaz: yedekten dönen eski token başka bir cihaza
    /// ait olabilir; her açılışta APNs'ten yeniden istenir.
    @ObservationIgnored private(set) var deviceToken: String?
    /// Son başarılı kaydın anahtarı (kullanıcı, token, ortam, dil); aynısı bu süreçte tekrar gönderilmez.
    @ObservationIgnored private var registeredKey: String?
    @ObservationIgnored private var inFlightKey: String?
    /// Oturum kapandıkça artar; önceki oturumun geç biten kaydı sonrakini etkilemez.
    @ObservationIgnored private var epoch = 0
    /// `UNUserNotificationCenter.delegate` zayıf tutulur; temsilci burada yaşar.
    @ObservationIgnored private let delegate = NotificationDelegate()

    private static let log = Logger(subsystem: "com.yabidi.app", category: "push")

    private var isLive: Bool { DataMode.current == .live }

    // MARK: - Açılış ve izin

    /// Açılışta (AppDelegate): bildirim temsilcisi bağlanır. Uygulamayı açan bildirime dokunuş da temsilciye gelir; bu
    /// yüzden açılış bitmeden çağrılır. Örnek veride bağlanmaz.
    func configure() {
        guard isLive else { return }
        UNUserNotificationCenter.current().delegate = delegate
    }

    /// Bildirim izni varsa APNs'ten cihaz token'ı istenir (açılışta ve öne gelişte; token değişebilir, izin Ayarlar'dan
    /// sonradan verilebilir). Token gelince oturum açıksa cihaz kaydedilir.
    func refreshRegistration() {
        guard isLive else { return }
        Task {
            let status = await UNUserNotificationCenter.current().notificationSettings().authorizationStatus
            guard Self.allowsNotifications(status) else { return }
            UIApplication.shared.registerForRemoteNotifications()
        }
    }

    /// Kurulumdaki "Bildirimlere izin ver": sistem izni istenir; verilirse (gerçek modda) APNs kaydı başlar.
    /// İzin daha önce verildiyse ya da reddedildiyse sistem penceresi açılmaz, mevcut karar döner.
    @discardableResult
    func requestAuthorization() async -> Bool {
        let granted = (try? await UNUserNotificationCenter.current().requestAuthorization(options: [.alert, .badge, .sound])) ?? false
        if granted && isLive { UIApplication.shared.registerForRemoteNotifications() }
        return granted
    }

    // MARK: - Cihaz kaydı

    /// APNs token'ı geldi (AppDelegate). Token değiştiyse ya da bu süreçte ilk kez geldiyse cihaz yeniden kaydedilir.
    func didRegister(deviceToken data: Data) {
        deviceToken = data.map { String(format: "%02x", $0) }.joined()
        syncRegistration()
    }

    func didFailToRegister(_ error: any Error) {
        Self.log.error("APNs kaydı başarısız: \(String(describing: error), privacy: .public)")
    }

    /// Oturum açıksa ve token biliniyorsa cihazı hesaba kaydeder (`registerDevice`; telefon doğrulaması gerekmez).
    /// Aynı kullanıcı, token, ortam ve dil bu süreçte bir kez gider; başarısız olursa sonraki öne gelişte yeniden denenir.
    func syncRegistration() {
        guard isLive, let token = deviceToken, let user = AuthService.shared.user else { return }
        let environment = Self.environment, locale = Self.locale
        let key = [user.id, token, environment, locale].joined(separator: "|")
        guard key != registeredKey, key != inFlightKey else { return }
        inFlightKey = key
        let epoch = self.epoch
        Task {
            do {
                let variables: [String: JSONValue] = [
                    "input": ["token": .string(token), "platform": "ios", "environment": .string(environment),
                              "locale": .string(locale)],
                ]
                let registered = try await APIClient.shared.graphQL(query: Self.registerMutation, variables: variables,
                                                                    as: RegisterDeviceData.self).registerDevice
                if registered, epoch == self.epoch { registeredKey = key }
            } catch {
                Self.log.error("cihaz kaydedilemedi: \(String(describing: error), privacy: .public)")
            }
            if inFlightKey == key { inFlightKey = nil }
        }
    }

    /// Çıkışta bu cihazın kaydı silinir (`unregisterDevice`). Yerel oturum o anda kapandığı için biten oturumun erişim
    /// token'ıyla çağrılır (`AuthService.signOut`). Başarısızlık sessizdir; sunucu APNs'in reddettiği token'ı zaten siler.
    func unregisterDevice(bearer: String) async {
        guard isLive, let token = deviceToken else { return }
        let transport = HTTPTransport()
        let body: Data
        do {
            body = try JSONEncoder().encode(GraphQLBody(query: Self.unregisterMutation, variables: ["token": .string(token)]))
        } catch {
            return
        }
        do {
            let (data, response) = try await transport.data(for: transport.request("graphql", json: body, bearer: bearer))
            let reply = try? JSONDecoder().decode(GraphQLReply.self, from: data)
            if !(200..<300).contains(response.statusCode) || reply?.errors?.isEmpty == false {
                Self.log.notice("cihaz kaydı silinemedi (HTTP \(response.statusCode, privacy: .public))")
            }
        } catch {
            Self.log.notice("cihaz kaydı silinemedi: \(String(describing: error), privacy: .public)")
        }
    }

    /// Oturum kapandı (RootView): kayıt bilgisi ve açılmayı bekleyen bağlantı temizlenir.
    func sessionDidEnd() {
        epoch += 1
        registeredKey = nil
        inFlightKey = nil
        pendingLink = nil
    }

    // MARK: - Dokunma

    /// Bildirime dokunuldu. Yalnızca `yabidi://` bağlantıları ve açık oturumda kabul edilir.
    fileprivate func receive(link: String) {
        guard let url = URL(string: link), url.scheme == "yabidi" else {
            Self.log.notice("bildirim bağlantısı yok sayıldı")
            return
        }
        guard AuthService.shared.isSignedIn else { return }
        pendingLink = url
    }

    // MARK: - Ayarlar

    /// APNs ortamı: geliştirme derlemesi sandbox, diğerleri (TestFlight, App Store) production.
    static var environment: String {
        #if DEBUG
        "sandbox"
        #else
        "production"
        #endif
    }

    /// Cihaz dili, BCP 47 ("tr-TR"): uygulamanın gösterdiği dil ve cihazın bölgesi.
    static var locale: String {
        let preferred = Bundle.main.preferredLocalizations.first ?? "tr"
        var language = Locale(identifier: preferred).language.languageCode?.identifier ?? "tr"
        if !(2...3).contains(language.count) || !language.allSatisfy({ $0.isASCII && $0.isLetter }) { language = "tr" }
        guard let region = Locale.current.region?.identifier else { return language }
        return language + "-" + region
    }

    private static func allowsNotifications(_ status: UNAuthorizationStatus) -> Bool {
        switch status {
        case .authorized, .provisional, .ephemeral: true
        case .denied, .notDetermined: false
        @unknown default: false
        }
    }

    // MARK: - GraphQL

    private static let registerMutation = """
    mutation RegisterDevice($input: DeviceInput!) { registerDevice(input: $input) }
    """

    private static let unregisterMutation = """
    mutation UnregisterDevice($token: String!) { unregisterDevice(token: $token) }
    """
}

extension Notification.Name {
    /// Uygulama öndeyken anlık bildirim geldi; sunucunun yazdığı bildirim `finance.notifications`'a düştü.
    static let ybRemoteNotificationReceived = Notification.Name("yb.remoteNotificationReceived")
}

/// `UNUserNotificationCenter` temsilcisi: öndeyken bant, dokununca bağlantı. Sistem bu yöntemleri ana iş parçacığı
/// dışında da çağırabildiği için temsilci izolasyonsuzdur; iş ana aktöre aktarılır.
private nonisolated final class NotificationDelegate: NSObject, UNUserNotificationCenterDelegate {
    func userNotificationCenter(_ center: UNUserNotificationCenter, willPresent notification: UNNotification,
                                withCompletionHandler completionHandler: @escaping (UNNotificationPresentationOptions) -> Void) {
        completionHandler([.banner, .list, .sound])
        Task { @MainActor in NotificationCenter.default.post(name: .ybRemoteNotificationReceived, object: nil) }
    }

    func userNotificationCenter(_ center: UNUserNotificationCenter, didReceive response: UNNotificationResponse,
                                withCompletionHandler completionHandler: @escaping () -> Void) {
        let link = response.actionIdentifier == UNNotificationDefaultActionIdentifier
            ? response.notification.request.content.userInfo["link"] as? String
            : nil
        completionHandler()
        guard let link else { return }
        Task { @MainActor in PushService.shared.receive(link: link) }
    }
}

private nonisolated struct RegisterDeviceData: Decodable {
    let registerDevice: Bool
}

private nonisolated struct GraphQLBody: Encodable {
    let query: String
    let variables: [String: JSONValue]
}

private nonisolated struct GraphQLReply: Decodable {
    struct ErrorItem: Decodable { let message: String }
    let errors: [ErrorItem]?
}
