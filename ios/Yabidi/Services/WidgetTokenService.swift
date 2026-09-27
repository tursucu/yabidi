import Foundation
import Observation
import UIKit
import WidgetKit
import os

/// Widget'ların özeti sunucudan kendilerinin okuması için salt okunur token (docs/decisions/data-on-server.md
/// › Widget'lar). Oturumu `AuthService`'i gözleyerek izler:
/// - Oturum açılınca ve her açılışta `POST /v1/auth/widget-token` ile yeni token alınır (sunucu ailenin eskisini
///   siler), ortak Keychain grubuna yazılır (`WidgetCredential`) ve widget'lar yeniden yüklenir. Uygulama uzun süre
///   açık kalırsa öne gelişte günde bir yenilenir.
/// - Oturum kapanınca (çıkış, hesap silme, yenilenemeyen oturum) token silinir ve widget'lar "yabidi’yi aç"a döner.
///   Sunucu da çıkışta ve hesap silmede token'ı iptal eder.
/// - Başarılı her işlem mutasyonundan sonra (`FinanceSync`) widget'lar yeniden yüklenir; en çok 20 sn'de bir.
/// - Örnek veri modunda token alınmaz; Keychain'e yalnızca örnek işareti yazılır, widget örnek görünümü gösterir.
/// Widget için telefonda tutulan tek şey bu token'dır; özet her seferinde sunucudan gelir.
final class WidgetTokenService {
    static let shared = WidgetTokenService()

    private var started = false
    /// Token'ın alındığı (ya da alınmakta olduğu) kullanıcı; oturum yoksa nil.
    private var userID: String?
    private var issuedAt: Date?
    private var issueTask: Task<Void, Never>?
    private var lastReload: Date?
    private var pendingReload: Task<Void, Never>?
    private var foregroundTask: Task<Void, Never>?
    private var backgroundTask: Task<Void, Never>?

    /// Veri değişince widget yenilemeleri arasındaki en kısa süre.
    private static let reloadInterval: TimeInterval = 20
    /// Uygulama açık kaldıkça token bu kadar eskiyince öne gelişte yenilenir (token 30 gün geçerli).
    private static let reissueAfter: TimeInterval = 24 * 60 * 60
    private static let log = Logger(subsystem: "com.yabidi.app", category: "widget")

    private var auth: AuthService { .shared }

    /// Açılışta bir kez (`YabidiApp`).
    func start() {
        guard !started else { return }
        started = true
        guard DataMode.current == .live else {
            do {
                try WidgetCredential.save(.demo(market: DemoMarket.current.rawValue))
            } catch {
                Self.log.error("widget örnek işareti yazılamadı: \(String(describing: error), privacy: .public)")
            }
            reloadNow()
            return
        }
        // Önceki açılış örnek moddaydı: token alınamasa da widget örnek rakamları gerçekmiş gibi göstermesin.
        if case .demo? = WidgetCredential.load() { try? WidgetCredential.delete() }
        userChanged(to: auth.user?.id)
        observeSession()
        foregroundTask = Task { [weak self] in
            for await _ in NotificationCenter.default.notifications(named: UIApplication.willEnterForegroundNotification) {
                self?.refreshIfOld()
            }
        }
        // Arka plana geçerken bekleyen yenileme hemen yapılır: askıya alınan uygulamada zamanlayıcı çalışmaz.
        backgroundTask = Task { [weak self] in
            for await _ in NotificationCenter.default.notifications(named: UIApplication.didEnterBackgroundNotification) {
                guard let self, self.pendingReload != nil else { continue }
                self.reloadNow()
            }
        }
    }

    /// Başarılı bir işlem mutasyonundan sonra (`FinanceSync.perform`): sunucudaki veri değişti, widget'lar özeti
    /// yeniden okur. Aradaki değişiklikler sona bırakılır; uygulama öndeyken değilse hemen.
    func dataDidChange() {
        guard started, DataMode.current == .live, userID != nil, pendingReload == nil else { return }
        let wait = lastReload.map { Self.reloadInterval - Date().timeIntervalSince($0) } ?? 0
        guard wait > 0, UIApplication.shared.applicationState == .active else { return reloadNow() }
        pendingReload = Task { [weak self] in
            try? await Task.sleep(for: .seconds(wait))
            guard !Task.isCancelled else { return }
            self?.reloadNow()
        }
    }

    // MARK: - Oturum

    private func observeSession() {
        withObservationTracking {
            _ = auth.session
        } onChange: { [weak self] in
            Task { @MainActor [weak self] in
                guard let self else { return }
                // Aynı kullanıcının yenilenen erişim token'ı bir şey değiştirmez.
                let current = self.auth.user?.id
                if current != self.userID { self.userChanged(to: current) }
                self.observeSession()
            }
        }
    }

    /// Oturum açıldıysa token alınır, kapandıysa (açılışta da) eldeki token ya da örnek işareti silinir.
    private func userChanged(to user: String?) {
        userID = user
        issuedAt = nil
        issueTask?.cancel()
        issueTask = nil
        guard user != nil else {
            do {
                try WidgetCredential.delete()
            } catch {
                Self.log.error("widget token'ı silinemedi: \(String(describing: error), privacy: .public)")
            }
            return reloadNow()
        }
        issue()
    }

    private func refreshIfOld() {
        guard userID != nil, issueTask == nil else { return }
        if let issuedAt, Date().timeIntervalSince(issuedAt) < Self.reissueAfter { return }
        issue()
    }

    /// Token alır ve ortak gruba yazar; sonunda widget'lar yeniden yüklenir (alınamazsa da: widget eldeki token'la
    /// dener, o da geçmezse "yabidi’yi aç" der).
    private func issue() {
        let user = userID
        issueTask = Task { [weak self] in
            let result: Result<WidgetTokenResponse, any Error>
            do {
                let data = try await APIClient.shared.send("v1/auth/widget-token")
                result = .success(try JSONDecoder().decode(WidgetTokenResponse.self, from: data))
            } catch {
                result = .failure(error)
            }
            guard let self, !Task.isCancelled, self.userID == user, self.auth.user?.id == user else { return }
            self.issueTask = nil
            switch result {
            case .success(let response):
                #if DEBUG
                let server: URL? = APIClient.shared.transport.config.baseURL
                #else
                let server: URL? = nil
                #endif
                let expiresAt = Date().addingTimeInterval(TimeInterval(response.expiresIn))
                do {
                    try WidgetCredential.save(.live(token: response.widgetToken, expiresAt: expiresAt, server: server))
                    self.issuedAt = Date()
                } catch {
                    Self.log.error("widget token'ı Keychain'e yazılamadı: \(String(describing: error), privacy: .public)")
                }
            case .failure(let error):
                Self.log.notice("widget token'ı alınamadı: \(String(describing: error), privacy: .public)")
            }
            self.reloadNow()
        }
    }

    // MARK: - Yeniden yükleme

    private func reloadNow() {
        pendingReload?.cancel()
        pendingReload = nil
        lastReload = Date()
        WidgetCenter.shared.reloadAllTimelines()
    }
}

/// `POST /v1/auth/widget-token` yanıtı.
private nonisolated struct WidgetTokenResponse: Decodable, Sendable {
    let widgetToken: String
    let expiresIn: Int
    let scope: String
}
