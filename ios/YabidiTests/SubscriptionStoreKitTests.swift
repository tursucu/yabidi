import Foundation
import StoreKit
import StoreKitTest
import Testing
@testable import Yabidi

/// Gerçek StoreKit 2 (yerel StoreKit testi, Xcode imzalı gerçek JWS) ve sahte sunucu: ürünler ve fiyatlar mağazadan,
/// yıllıkta 7 gün deneme, satın almada appAccountToken, sunucu onaylayınca finish, iptal, süre bitimi, iade, geri
/// yükleme. SKTestSession iOS 26.3/26.4 simülatöründe yalnızca Xcode'un oturumunda çalışır (FB22237318): komut
/// satırında takım atlanır; Xcode'da bir kez Cmd+R, sonra Cmd+U ile koşar.
@MainActor
@Suite(.serialized, .enabled("yerel StoreKit testi bu ortamda çalışıyor (FB22237318)") {
    await SubscriptionTestSupport.storeKitTestingAvailable()
})
struct SubscriptionStoreKitTests {
    let session: SKTestSession
    let backend = FakeSubscriptionBackend()
    let store = AppStore(mode: .live)
    let service: SubscriptionService

    init() throws {
        session = try SubscriptionTestSupport.session()
        service = SubscriptionService(backend: backend, isSignedIn: { true })
        service.attach(store)
    }

    private func loaded() async throws -> (yearly: Product, monthly: Product) {
        await service.loadProducts()
        return (try #require(service.yearly), try #require(service.monthly))
    }

    @Test func productsComeFromTheStoreWithTrialOnlyOnYearly() async throws {
        let (yearly, monthly) = try await loaded()
        #expect(service.products.map(\.id) == SubscriptionService.productIDs)
        // Fiyat mağazadan (ABD mağazası, yapılandırmadaki fiyatlar); koda yazılmaz.
        #expect(yearly.displayPrice == "$79.99")
        #expect(monthly.displayPrice == "$9.99")
        #expect(yearly.subscription?.subscriptionPeriod.unit == .year)
        #expect(monthly.subscription?.subscriptionPeriod.unit == .month)
        let trial = try #require(SubscriptionService.freeTrial(of: yearly))
        // Biçimleyici sayıyla birimin arasına dar bölünmez boşluk (U+202F) koyabilir; boşluk türü karşılaştırılmaz.
        let duration = PaywallView.durationText(trial).replacingOccurrences(of: "\u{202F}", with: " ")
            .replacingOccurrences(of: "\u{00A0}", with: " ")
        #expect(duration == "7 gün")
        #expect(SubscriptionService.freeTrial(of: monthly) == nil)
        #expect(service.isEligibleForTrial)
        #expect(service.showsTrial(for: yearly))
        #expect(!service.showsTrial(for: monthly))
    }

    @Test func yearlyTrialPurchaseIsSentWithAccountTokenAndFinishedAfterAck() async throws {
        let (yearly, _) = try await loaded()
        #expect(await service.purchase(yearly) == .purchased)
        #expect(store.isPremium)
        let sent = await backend.sent
        #expect(sent.count == 1)
        let tx = try SubscriptionTestSupport.payload(sent[0].transaction)
        #expect((tx["appAccountToken"] as? String)?.lowercased() == backend.token.uuidString.lowercased())
        #expect(tx["productId"] as? String == SubscriptionService.yearlyID)
        #expect(tx["offerType"] as? Int == 1)
        #expect(tx["environment"] as? String == "Xcode")
        let renewal = try SubscriptionTestSupport.payload(try #require(sent[0].renewal))
        #expect(renewal["autoRenewStatus"] as? Int == 1)
        #expect(await SubscriptionTestSupport.unfinishedCount() == 0)
        await service.loadProducts()
        #expect(!service.showsTrial(for: yearly)) // deneme kullanıldı
    }

    @Test func monthlyRestoreCancelExpireRefund() async throws {
        let (yearly, monthly) = try await loaded()
        #expect(await service.purchase(monthly) == .purchased)
        #expect(await service.restore() == .restored)
        let tx = try #require(await current(SubscriptionService.monthlyID))
        try session.disableAutoRenewForTransaction(identifier: UInt(tx.id))
        await service.submit(LiveStoreKitGateway.signed(try #require(try await monthly.subscription?.status.first)))
        let renewal = try SubscriptionTestSupport.payload(try #require(await backend.sent.last?.renewal))
        #expect(renewal["autoRenewStatus"] as? Int == 0)
        try session.refundTransaction(identifier: UInt(tx.id))
        let refunded = try #require(await StoreTransaction.latest(for: SubscriptionService.monthlyID))
        #expect(await service.submit(await LiveStoreKitGateway.signed(refunded)) == .acknowledged)
        #expect(!store.isPremium)
        #expect(await service.purchase(yearly) == .purchased)
        try session.expireSubscription(productIdentifier: SubscriptionService.yearlyID)
        await service.submit(LiveStoreKitGateway.signed(try #require(try await yearly.subscription?.status.first)))
        #expect(!store.isPremium)
        #expect(await service.restore() == .nothingFound)
    }

    private func current(_ productID: String) async -> StoreTransaction? {
        for await result in StoreTransaction.currentEntitlements {
            if case .verified(let tx) = result, tx.productID == productID { return tx }
        }
        return nil
    }
}
