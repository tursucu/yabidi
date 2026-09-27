import Foundation
import StoreKit
import Testing
@testable import Yabidi

/// Abonelik servisinin mantığı, sahte StoreKit ve sahte sunucuyla (her ortamda koşar): satın almada appAccountToken
/// sunucunun token'ı; işlem sunucu onaylayınca biter; sunucuya ulaşılamazsa bitmez ve sonra gönderilir; başka hesap;
/// "Satın Almayı Sor"; iptal ve bitiş; geri yükleme; plan yalnızca sunucunun kararı; oturumsuz ve örnek veride satın
/// alma yok. Gerçek StoreKit'le aynı akış: SubscriptionStoreKitTests.
@MainActor
@Suite(.serialized)
struct SubscriptionServiceTests {
    let backend = FakeSubscriptionBackend()
    let storeKit = FakeStoreKitGateway()
    let store = AppStore(mode: .live)
    let service: SubscriptionService

    init() {
        service = SubscriptionService(backend: backend, gateway: storeKit, isSignedIn: { true })
        service.attach(store)
    }

    @Test func yearlyTrialIsSentWithServerTokenAndFinishedAfterAck() async throws {
        #expect(await service.purchase(productID: SubscriptionService.yearlyID) == .purchased)
        #expect(store.isPremium)
        #expect(service.isPremium)
        #expect(storeKit.purchases.map(\.productID) == [SubscriptionService.yearlyID])
        #expect(storeKit.purchases.first?.token == backend.token)
        let sent = await backend.sent
        #expect(sent.count == 1)
        let tx = try SubscriptionTestSupport.payload(sent[0].transaction)
        #expect((tx["appAccountToken"] as? String) == backend.token.uuidString.lowercased())
        #expect(tx["offerType"] as? Int == 1)
        #expect(sent[0].renewal != nil)
        // Sunucu onayladı: işlem bitti.
        #expect(storeKit.finished == [sent[0].transaction])
        #expect(storeKit.unfinishedTransactions.isEmpty)
        // Kota sunucudan: Premium'da sınır yok.
        #expect(service.entitlement?.aiQuota?.limit == nil)
    }

    @Test func monthlyPurchase() async throws {
        #expect(await service.purchase(productID: SubscriptionService.monthlyID) == .purchased)
        let tx = try SubscriptionTestSupport.payload(try #require(await backend.sent.first).transaction)
        #expect(tx["productId"] as? String == SubscriptionService.monthlyID)
        #expect(tx["offerType"] == nil)
    }

    /// Sunucuya ulaşılamazsa işlem bitmez; sonraki eşitlemede (giriş, öne geliş) gönderilip biter.
    @Test func unacknowledgedTransactionStaysUnfinishedUntilSent() async throws {
        await service.refresh() // token (me.appAccountToken) önceden yüklensin
        await backend.fail(with: URLError(.notConnectedToInternet))
        #expect(await service.purchase(productID: SubscriptionService.yearlyID) == .notVerifiedYet)
        #expect(!store.isPremium)
        #expect(storeKit.finished.isEmpty)
        #expect(storeKit.unfinishedTransactions.count == 1)
        await service.processUnfinished()
        #expect(storeKit.unfinishedTransactions.isEmpty)
        #expect(store.isPremium)
        #expect(await backend.sent.count == 1)
    }

    /// Başka bir yabidi hesabının aboneliği: hak yok, işlem biter (yeniden göndermek değiştirmez).
    @Test func otherAccountIsReportedAndFinished() async throws {
        await backend.fail(with: APIError.server(code: "account_mismatch", status: 403))
        #expect(await service.purchase(productID: SubscriptionService.yearlyID) == .otherAccount)
        #expect(!store.isPremium)
        #expect(storeKit.finished.count == 1)
    }

    /// "Satın Almayı Sor" ve vazgeçme: sunucuya bir şey gitmez; onaylanan işlem sonra Transaction.updates'ten gelir.
    @Test func pendingAndCancelledSendNothing() async throws {
        storeKit.nextPurchase = .pending
        #expect(await service.purchase(productID: SubscriptionService.yearlyID) == .pending)
        storeKit.nextPurchase = .cancelled
        #expect(await service.purchase(productID: SubscriptionService.yearlyID) == .cancelled)
        storeKit.nextPurchase = .purchased(nil) // StoreKit doğrulayamadı
        if case .failed = await service.purchase(productID: SubscriptionService.yearlyID) {} else {
            Issue.record("doğrulanamayan işlem hata olmalı")
        }
        #expect(await backend.sent.isEmpty)
        #expect(!store.isPremium)
        // Onaylanan "Satın Almayı Sor" işlemi dinleyiciden gelir.
        let approved = storeKit.transaction(SubscriptionService.monthlyID, token: backend.token)
        #expect(await service.submit(approved) == .acknowledged)
        #expect(store.isPremium)
        #expect(storeKit.finished == [approved.jws])
    }

    /// Geri yükleme: App Store'la eşitlenir, bitmemişler ve cihazdaki geçerli abonelik gönderilir.
    @Test func restoreSendsCurrentEntitlement() async throws {
        #expect(await service.restore() == .nothingFound)
        #expect(storeKit.syncCount == 1)
        // Başka cihazda alınmış abonelik.
        storeKit.entitlements = [storeKit.transaction(SubscriptionService.monthlyID, token: backend.token)]
        #expect(await service.restore() == .restored)
        #expect(store.isPremium)
        let last = try SubscriptionTestSupport.payload(try #require(await backend.sent.last).transaction)
        #expect(last["productId"] as? String == SubscriptionService.monthlyID)
        // Bu Apple hesabındaki abonelik başka bir yabidi hesabının: sunucu 403 account_mismatch.
        storeKit.entitlements = [storeKit.transaction(SubscriptionService.monthlyID, token: UUID())]
        let mismatch = FakeSubscriptionBackend()
        await mismatch.fail(with: APIError.server(code: "account_mismatch", status: 403))
        let otherUser = SubscriptionService(backend: mismatch, gateway: storeKit, isSignedIn: { true })
        let otherStore = AppStore(mode: .live) // servis depoyu zayıf tutar
        otherUser.attach(otherStore)
        #expect(await otherUser.restore() == .otherAccount)
        #expect(!otherStore.isPremium)
        // Kullanıcı Apple hesabı sorusundan vazgeçti.
        storeKit.syncError = StoreKitErrorForTests.userCancelled
        #expect(await service.restore() == .cancelled)
    }

    /// İptal (yenileme kapalı) ve bitiş: durum güncellemesi gönderilir; plan sunucunun kararıdır.
    @Test func cancelAndExpire() async throws {
        #expect(await service.purchase(productID: SubscriptionService.yearlyID) == .purchased)
        let cancelled = storeKit.transaction(SubscriptionService.yearlyID, token: backend.token, autoRenew: false)
        #expect(await service.submit(cancelled) == .acknowledged)
        let renewal = try SubscriptionTestSupport.payload(try #require(await backend.sent.last?.renewal))
        #expect(renewal["autoRenewStatus"] as? Int == 0)
        #expect(store.isPremium)
        let expired = storeKit.transaction(SubscriptionService.yearlyID, token: backend.token, expires: .now.addingTimeInterval(-60))
        #expect(await service.submit(expired) == .acknowledged)
        #expect(!store.isPremium)
        let refunded = storeKit.transaction(SubscriptionService.monthlyID, token: backend.token, revoked: true)
        #expect(await service.submit(refunded) == .acknowledged)
        #expect(!store.isPremium)
    }

    /// Bizim olmayan ürün bitirilir, sunucuya gitmez; oturum yoksa işlem bitmez.
    @Test func foreignProductsAndSignedOutDeferral() async throws {
        let foreign = storeKit.transaction("com.example.other", token: nil)
        #expect(await service.submit(foreign) == .ignored)
        #expect(storeKit.finished == [foreign.jws])
        let signedOut = SubscriptionService(backend: backend, gateway: storeKit, isSignedIn: { false })
        signedOut.attach(store)
        let tx = storeKit.transaction(SubscriptionService.yearlyID, token: backend.token)
        #expect(await signedOut.submit(tx) == .deferred)
        #expect(storeKit.finished == [foreign.jws])
        #expect(await backend.sent.isEmpty)
    }

    /// Örnek veride ya da oturumsuz satın alma ve geri yükleme yok; StoreKit'e de gidilmez.
    @Test func purchaseNeedsASignedInLiveSession() async throws {
        let demo = SubscriptionService(backend: backend, gateway: storeKit, isSignedIn: { true })
        let demoStore = AppStore(mode: .demo) // servis depoyu zayıf tutar
        demo.attach(demoStore)
        #expect(await demo.purchase(productID: SubscriptionService.yearlyID) == .signInRequired)
        let signedOut = SubscriptionService(backend: backend, gateway: storeKit, isSignedIn: { false })
        signedOut.attach(store)
        #expect(await signedOut.purchase(productID: SubscriptionService.yearlyID) == .signInRequired)
        #expect(await signedOut.restore() == .signInRequired)
        #expect(storeKit.purchases.isEmpty)
        #expect(await backend.sent.isEmpty)
    }

    /// Sunucunun ücretsiz sınırı AppStore'a yazılır (asistan bandı bunu gösterir).
    @Test func freeLimitComesFromServer() async throws {
        store.aiMessagesLimit = 99
        await service.refresh()
        #expect(store.aiMessagesLimit == 10)
        #expect(service.entitlement?.appAccountToken == backend.token)
        #expect(!store.isPremium)
    }
}

/// StoreKitError.userCancelled testte doğrudan üretilebilir.
enum StoreKitErrorForTests {
    static var userCancelled: any Error { StoreKit.StoreKitError.userCancelled }
}
