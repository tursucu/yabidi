import Foundation
import StoreKit
import StoreKitTest
import Testing
import UIKit
@testable import Yabidi

// Gerçek sunucuyla uçtan uca abonelik (yalnızca elle; ortam değişkeni verilmezse atlanır). Sunucu dev ortamında
// (APPSTORE_ENVIRONMENTS'ta Xcode) çalışmalı; işlemler Xcode'un yerel sertifikasıyla imzalıdır.
//
//   TEST_RUNNER_YB_E2E_API=http://127.0.0.1:8082 TEST_RUNNER_YB_E2E_TOKEN=<DEV_TOKEN> \
//   xcodebuild test … -only-testing:YabidiTests/SubscriptionLiveTests
//
// YB_E2E_RESET=1 ise önce geliştirici kullanıcısının verisi silinir (deleteMyAccount): yalnızca kendi test
// veritabanında kullan. Ekran görüntüleri için YB_SHOT_DIR (ios/scripts/subscription-e2e.sh izler).

nonisolated private let env = ProcessInfo.processInfo.environment

/// Yerel API: GraphQL `me` ve `POST /v1/billing/transactions`, dev token ile (uygulamanın `APIClient`'ı yerine).
nonisolated private struct LiveBackend: SubscriptionBackend {
    let base: URL
    let token: String

    func entitlement() async throws -> SubscriptionEntitlement {
        struct Envelope: Decodable {
            struct Payload: Decodable { let me: SubscriptionEntitlement }
            let data: Payload
        }
        let query = """
            { me { plan appAccountToken aiQuota { used limit resetsAt } \
            subscription { productId status expiresAt gracePeriodExpiresAt isTrial trialUsed willRenew autoRenewProductId } } }
            """
        return try JSONDecoder().decode(Envelope.self, from: try await post("graphql", ["query": query])).data.me
    }

    func submit(signedTransaction: String, signedRenewalInfo: String?) async throws -> SubscriptionEntitlement {
        var body = ["signedTransaction": signedTransaction]
        body["signedRenewalInfo"] = signedRenewalInfo
        return try JSONDecoder().decode(SubscriptionEntitlement.self, from: try await post("v1/billing/transactions", body))
    }

    func deleteAccount() async throws {
        _ = try await post("graphql", ["query": "mutation { deleteMyAccount }"])
    }

    /// Yapay zeka onayını verir (sohbet onaysız 403 `ai_consent_required`); güncel sürüm sunucudan okunur.
    func grantAIConsent() async throws {
        struct Consent: Decodable { let currentVersion: String }
        var request = URLRequest(url: base.appending(path: "v1/me/ai-consent"))
        request.setValue("Bearer \(token)", forHTTPHeaderField: "Authorization")
        let (data, _) = try await URLSession.shared.data(for: request)
        let version = try JSONDecoder().decode(Consent.self, from: data).currentVersion
        _ = try await post("v1/me/ai-consent", ["version": version])
    }

    /// Bir sohbet mesajı gönderir; HTTP durumu (200 akış, 402 kota doldu). 429'da `Retry-After` kadar bekleyip yeniden dener.
    func chat() async throws -> Int {
        for _ in 0..<10 {
            var request = URLRequest(url: base.appending(path: "v1/chat"))
            request.httpMethod = "POST"
            request.setValue("application/json", forHTTPHeaderField: "Content-Type")
            request.setValue("Bearer \(token)", forHTTPHeaderField: "Authorization")
            request.httpBody = Data(#"{"v":1,"message":{"text":"Bu ay nereye harcadım?"},"locale":"tr-TR"}"#.utf8)
            let (_, response) = try await URLSession.shared.data(for: request)
            let http = response as? HTTPURLResponse
            guard http?.statusCode == 429 else { return http?.statusCode ?? 0 }
            let wait = Double(http?.value(forHTTPHeaderField: "Retry-After") ?? "") ?? 3
            try await Task.sleep(for: .seconds(wait))
        }
        return 429
    }

    /// Ücretsiz kota dolana kadar mesaj gönderir; 402 geldiyse true (en çok `limit + 1` mesaj).
    func exhaustFreeQuota(limit: Int) async throws -> Bool {
        for _ in 0...limit {
            if try await chat() == 402 { return true }
        }
        return false
    }

    private func post(_ path: String, _ body: [String: String]) async throws -> Data {
        var request = URLRequest(url: base.appending(path: path))
        request.httpMethod = "POST"
        request.setValue("application/json", forHTTPHeaderField: "Content-Type")
        request.setValue("Bearer \(token)", forHTTPHeaderField: "Authorization")
        request.httpBody = try JSONEncoder().encode(body)
        let (data, response) = try await URLSession.shared.data(for: request)
        let status = (response as? HTTPURLResponse)?.statusCode ?? 0
        guard (200..<300).contains(status) else { throw HTTPTransport.serverError(status: status, body: data) }
        return data
    }
}

@MainActor
@Suite(.serialized, .enabled(if: env["YB_E2E_API"] != nil && env["YB_E2E_TOKEN"] != nil),
       .enabled("yerel StoreKit testi bu ortamda çalışıyor (FB22237318)") { await SubscriptionTestSupport.storeKitTestingAvailable() })
struct SubscriptionLiveTests {
    let session: SKTestSession
    private let backend: LiveBackend

    init() throws {
        session = try SubscriptionTestSupport.session()
        backend = LiveBackend(base: try #require(URL(string: env["YB_E2E_API"] ?? "")), token: env["YB_E2E_TOKEN"] ?? "")
    }

    /// Yıllık deneme → iptal (yenileme kapalı) → iade → aylık → süre bitimi → geri yükleme; her adımda sunucunun planı.
    @Test func serverEntitlementFollowsStoreKit() async throws {
        if env["YB_E2E_RESET"] == "1" { try await backend.deleteAccount() }
        try await backend.grantAIConsent()
        let store = AppStore(mode: .live)
        let service = SubscriptionService(backend: backend, isSignedIn: { true })
        service.attach(store)
        await service.refresh()
        #expect(service.entitlement?.plan == .free)
        let freeLimit = try #require(service.entitlement?.aiQuota?.limit)
        await service.loadProducts()
        let yearly = try #require(service.yearly), monthly = try #require(service.monthly)

        // Ücretsiz planda kota dolar: sohbet 402.
        #expect(try await backend.exhaustFreeQuota(limit: freeLimit))
        print("E2E ücretsiz: \(freeLimit) mesaj sonra 402")

        // Yıllık, 7 gün deneme: sunucu Premium der, kota kalkar.
        #expect(await service.purchase(yearly) == .purchased)
        var me = try await backend.entitlement()
        #expect(me.plan == .premium)
        #expect(me.subscription?.productID == SubscriptionService.yearlyID)
        #expect(me.subscription?.isTrial == true)
        #expect(me.subscription?.willRenew == true)
        #expect(me.aiQuota?.limit == nil)
        let premiumChat = try await backend.chat()
        #expect(premiumChat == 200)
        print("E2E yıllık deneme: \(me); sohbet HTTP \(premiumChat)")

        // İptal: otomatik yenileme kapandı; dönem sonuna kadar Premium.
        let first = try #require(await current(SubscriptionService.yearlyID))
        try session.disableAutoRenewForTransaction(identifier: UInt(first.id))
        await service.submit(LiveStoreKitGateway.signed(try #require(try await yearly.subscription?.status.first)))
        me = try await backend.entitlement()
        #expect(me.plan == .premium)
        #expect(me.subscription?.willRenew == false)
        print("E2E iptal: \(me)")

        // İade: Premium kalkar.
        try session.refundTransaction(identifier: UInt(first.id))
        let refunded = try #require(await StoreTransaction.latest(for: SubscriptionService.yearlyID))
        #expect(await service.submit(await LiveStoreKitGateway.signed(refunded)) == .acknowledged)
        me = try await backend.entitlement()
        #expect(me.plan == .free)
        #expect(me.subscription?.status == .revoked)
        let refundedChat = try await backend.chat()
        #expect(refundedChat == 402)
        print("E2E iade: \(me); sohbet HTTP \(refundedChat)")

        // Aylık: yeniden Premium.
        #expect(await service.purchase(monthly) == .purchased)
        me = try await backend.entitlement()
        #expect(me.plan == .premium)
        #expect(me.subscription?.productID == SubscriptionService.monthlyID)
        #expect(me.subscription?.isTrial == false)
        print("E2E aylık: \(me)")

        // Süre bitimi: durum güncellemesi gönderilir, sunucu ücretsize döner.
        try session.expireSubscription(productIdentifier: SubscriptionService.monthlyID)
        let expired = try #require(try await monthly.subscription?.status.first)
        #expect(expired.state == .expired)
        await service.submit(LiveStoreKitGateway.signed(expired))
        me = try await backend.entitlement()
        #expect(me.plan == .free)
        print("E2E süre bitimi: \(me)")
        #expect(await service.restore() == .nothingFound)
    }

    private func current(_ productID: String) async -> StoreTransaction? {
        for await result in StoreTransaction.currentEntitlements {
            if case .verified(let tx) = result, tx.productID == productID { return tx }
        }
        return nil
    }
}

/// Uygulamanın kendisiyle (paylaşılan `SubscriptionService`, `APIClient`, ekranlar): giriş, ödeme ekranı (açık ve koyu),
/// yıllık deneme satın alma ve Ayarlar'daki abonelik satırı. Ekran görüntülerini dışarıdaki betik alır
/// (`<ad>.ready` yazılır, betik `<ad>.png` ve `<ad>.done` yazar). Uygulama YB_API_BASE_URL ile yerel API'ye derlenmeli.
@MainActor
@Suite(.serialized, .enabled(if: env["YB_SHOT_DIR"] != nil && env["YB_E2E_TOKEN"] != nil),
       .enabled("yerel StoreKit testi bu ortamda çalışıyor (FB22237318)") { await SubscriptionTestSupport.storeKitTestingAvailable() })
struct SubscriptionScreenshotTests {
    @Test func paywallAndSettingsRow() async throws {
        let session = try SubscriptionTestSupport.session()
        let dir = URL(fileURLWithPath: try #require(env["YB_SHOT_DIR"]))
        let subscriptions = SubscriptionService.shared
        UserDefaults.standard.set("light", forKey: "yb.appearance")
        UserDefaults.standard.set(false, forKey: "yb.faceID")
        _ = try AuthService.shared.useDevToken(env["YB_E2E_TOKEN"])
        try await wait { subscriptions.entitlement?.appAccountToken != nil }
        try await Task.sleep(for: .seconds(4)) // açılış animasyonu ve ilk görünüm

        await open("yabidi://settings")
        try await shoot("settings-free-light", dir)

        // İnceleme görüntüleri (docs/launch/app-review.md §9): yıllık seçili, deneme satırıyla; aylık seçili.
        UserDefaults.standard.removeObject(forKey: "ybPaywallPlan")
        await open("yabidi://paywall")
        try await wait { subscriptions.productsState == .loaded && subscriptions.isEligibleForTrial }
        try await Task.sleep(for: .seconds(1.5))
        try await shoot("paywall-yearly-light", dir)
        UserDefaults.standard.set("dark", forKey: "yb.appearance")
        try await Task.sleep(for: .seconds(1.5))
        try await shoot("paywall-yearly-dark", dir)

        await dismissSheet()
        UserDefaults.standard.set(SubscriptionService.monthlyID, forKey: "ybPaywallPlan")
        await open("yabidi://paywall")
        try await Task.sleep(for: .seconds(1.5))
        try await shoot("paywall-monthly-dark", dir)
        UserDefaults.standard.set("light", forKey: "yb.appearance")
        try await Task.sleep(for: .seconds(1.5))
        try await shoot("paywall-monthly-light", dir)
        UserDefaults.standard.removeObject(forKey: "ybPaywallPlan")
        UserDefaults.standard.set("dark", forKey: "yb.appearance")

        let yearly = try #require(subscriptions.yearly)
        #expect(await subscriptions.purchase(yearly) == .purchased)
        #expect(subscriptions.entitlement?.plan == .premium)
        try await Task.sleep(for: .seconds(2.5)) // sheet kapanır, "Premium açıldı" bandı
        try await shoot("settings-premium-dark", dir)
        UserDefaults.standard.set("light", forKey: "yb.appearance")
        try await Task.sleep(for: .seconds(1.5))
        try await shoot("settings-premium-light", dir)
        UserDefaults.standard.set("system", forKey: "yb.appearance")
        // Sonraki test çalıştırmaları oturumsuz başlasın (dev token Keychain'de kalmasın).
        await AuthService.shared.signOut()
        _ = session
    }

    private func open(_ link: String) async {
        guard let url = URL(string: link) else { return }
        await UIApplication.shared.open(url)
        try? await Task.sleep(for: .seconds(2))
    }

    /// Açık sheet'i kapatır (UIKit üzerinden; `Router.present` ekranda olmayan sheet'i yeniden açar).
    private func dismissSheet() async {
        let window = UIApplication.shared.connectedScenes.compactMap { $0 as? UIWindowScene }
            .flatMap(\.windows).first(where: \.isKeyWindow)
        var top = window?.rootViewController
        while let presented = top?.presentedViewController { top = presented }
        if let top, top !== window?.rootViewController { top.dismiss(animated: true) }
        try? await Task.sleep(for: .seconds(1.5))
    }

    private func wait(_ condition: () -> Bool) async throws {
        for _ in 0..<150 where !condition() {
            try await Task.sleep(for: .milliseconds(200))
        }
        #expect(condition())
    }

    private func shoot(_ name: String, _ dir: URL) async throws {
        try Data().write(to: dir.appending(path: "\(name).ready"))
        let done = dir.appending(path: "\(name).done").path
        for _ in 0..<150 where !FileManager.default.fileExists(atPath: done) {
            try await Task.sleep(for: .milliseconds(200))
        }
        #expect(FileManager.default.fileExists(atPath: done), "ekran görüntüsü alınmadı: \(name)")
    }
}
