import Foundation
import StoreKit
import StoreKitTest
import Testing
@testable import Yabidi

// Abonelik testlerinin ortakları:
// - Sahte StoreKit (FakeStoreKitGateway) ve sahte sunucu (FakeSubscriptionBackend): servis mantığı StoreKit'siz denenir.
// - Yerel StoreKit yapılandırması (YabidiTests/Yabidi.storekit; Debug şemasının Run ayarındakiyle aynı dosya, test
//   paketine kaynak olarak kopyalanır). SKTestSession iOS 26.3/26.4 simülatöründe xcodebuild test'te yapılandırmayı
//   kaydedemiyor (SKInternalErrorDomain 3, FB22237318); o ortamda StoreKit'li takımlar atlanır, Xcode'da (Cmd+U) koşar.

private final class TestBundleToken {}

nonisolated enum SubscriptionTestSupport {
    /// Test paketindeki yapılandırma; yoksa kaynak ağacındaki.
    static var configurationURL: URL {
        Bundle(for: TestBundleToken.self).url(forResource: "Yabidi", withExtension: "storekit")
            ?? URL(fileURLWithPath: #filePath).deletingLastPathComponent().appending(path: "Yabidi.storekit")
    }

    /// Temiz oturum: işlem geçmişi boş, onay pencereleri kapalı, ABD mağazası.
    static func session() throws -> SKTestSession {
        let session = try SKTestSession(contentsOf: configurationURL)
        session.resetToDefaultState()
        session.disableDialogs = true
        session.askToBuyEnabled = false
        session.clearTransactions()
        return session
    }

    /// Yerel StoreKit testi bu ortamda çalışıyor mu: oturum kurulup ürünler yükleniyor mu.
    static func storeKitTestingAvailable() async -> Bool {
        guard let session = try? session() else { return false }
        let products = (try? await Product.products(for: SubscriptionService.productIDs)) ?? []
        _ = session
        return !products.isEmpty
    }

    /// JWS'nin yükü (imza denetlenmez; imzayı sunucu denetler).
    static func payload(_ jws: String) throws -> [String: Any] {
        let parts = jws.split(separator: ".")
        #expect(parts.count == 3)
        var base64 = String(parts[1]).replacingOccurrences(of: "-", with: "+").replacingOccurrences(of: "_", with: "/")
        base64 += String(repeating: "=", count: (4 - base64.count % 4) % 4)
        let data = try #require(Data(base64Encoded: base64))
        return try #require(try JSONSerialization.jsonObject(with: data) as? [String: Any])
    }

    /// Sahte JWS: gerçek yük biçimi (App Store işlemi ya da yenileme bilgisi), imzasız. Sahte sunucu yükü okur.
    static func jws(_ payload: [String: Any]) -> String {
        func b64(_ data: Data) -> String {
            data.base64EncodedString().replacingOccurrences(of: "+", with: "-").replacingOccurrences(of: "/", with: "_")
                .replacingOccurrences(of: "=", with: "")
        }
        let header = b64(Data(#"{"alg":"ES256","kid":"Apple_Xcode_Key"}"#.utf8))
        let body = b64((try? JSONSerialization.data(withJSONObject: payload)) ?? Data())
        return "\(header).\(body).c2ln"
    }

    /// Bitmemiş işlem sayısı (gerçek StoreKit).
    static func unfinishedCount() async -> Int {
        var count = 0
        for await _ in StoreTransaction.unfinished { count += 1 }
        return count
    }
}

/// Sunucu sahtesi: gönderilen imzalı işlemleri kaydeder ve kararı yükten verir (iade ya da süresi geçmişse ücretsiz).
actor FakeSubscriptionBackend: SubscriptionBackend {
    nonisolated let token = UUID()
    /// Gönderilen imzalı işlemler ve yenileme bilgileri (JWS).
    private(set) var sent: [(transaction: String, renewal: String?)] = []
    private var plan: SubscriptionEntitlement.Plan = .free
    /// Sonraki gönderim bu hatayla düşer (ağ yok, başka hesap).
    private var failure: (any Error)?

    func fail(with error: (any Error)?) { failure = error }

    func entitlement() async throws -> SubscriptionEntitlement {
        SubscriptionEntitlement(plan: plan, aiQuota: .init(used: 3, limit: plan == .premium ? nil : 10), appAccountToken: token)
    }

    func submit(signedTransaction: String, signedRenewalInfo: String?) async throws -> SubscriptionEntitlement {
        if let failure {
            self.failure = nil
            throw failure
        }
        let tx = try SubscriptionTestSupport.payload(signedTransaction)
        sent.append((signedTransaction, signedRenewalInfo))
        let expires = (tx["expiresDate"] as? Double).map { Date(timeIntervalSince1970: $0 / 1000) } ?? .distantPast
        plan = tx["revocationDate"] == nil && expires > Date() ? .premium : .free
        return SubscriptionEntitlement(plan: plan)
    }
}

/// StoreKit sahtesi: satın alma, bitmemiş ve geçerli işlemler. Bitirilen işlemler kaydedilir.
final class FakeStoreKitGateway: StoreKitGateway {
    /// Sıradaki satın almanın sonucu (nil: satın alınan ürünün işlemi üretilir).
    var nextPurchase: StoreKitPurchase?
    var purchaseError: (any Error)?
    var syncError: (any Error)?
    /// Cihazdaki bitmemiş ve geçerli işlemler (kimlik → işlem).
    var unfinishedTransactions: [SignedStoreTransaction] = []
    var entitlements: [SignedStoreTransaction] = []
    private(set) var purchases: [(productID: String, token: UUID)] = []
    private(set) var finished: [String] = []
    private(set) var syncCount = 0
    private var counter = 0

    /// Xcode'un yerel StoreKit testiyle aynı biçimde işlem (imzasız); `finish` bitmemişlerden çıkarır.
    func transaction(_ productID: String, token: UUID?, trial: Bool = false, expires: Date = .now.addingTimeInterval(86_400),
                     revoked: Bool = false, autoRenew: Bool = true) -> SignedStoreTransaction {
        counter += 1
        let id = String(counter)
        var tx: [String: Any] = [
            "transactionId": id, "originalTransactionId": "1", "productId": productID, "bundleId": "com.yabidi.app",
            "environment": "Xcode", "type": "Auto-Renewable Subscription",
            "purchaseDate": Date.now.timeIntervalSince1970 * 1000, "expiresDate": expires.timeIntervalSince1970 * 1000,
        ]
        if let token { tx["appAccountToken"] = token.uuidString.lowercased() }
        if trial { tx["offerType"] = 1 }
        if revoked { tx["revocationDate"] = Date.now.timeIntervalSince1970 * 1000 }
        let renewal = SubscriptionTestSupport.jws(["originalTransactionId": "1", "autoRenewStatus": autoRenew ? 1 : 0,
                                                   "autoRenewProductId": productID, "environment": "Xcode"])
        let jws = SubscriptionTestSupport.jws(tx)
        return SignedStoreTransaction(productID: productID, jws: jws, renewalJWS: renewal, finish: { [weak self] in
            self?.finished.append(jws)
            self?.unfinishedTransactions.removeAll { $0.jws == jws }
        })
    }

    func purchase(productID: String, appAccountToken: UUID) async throws -> StoreKitPurchase {
        purchases.append((productID, appAccountToken))
        if let purchaseError { throw purchaseError }
        if let nextPurchase {
            self.nextPurchase = nil
            return nextPurchase
        }
        let tx = transaction(productID, token: appAccountToken, trial: productID == SubscriptionService.yearlyID)
        // StoreKit: satın alınan işlem bitirilene kadar bitmemişlerdedir ve geçerli abonelik olur.
        unfinishedTransactions.append(tx)
        entitlements = [tx]
        return .purchased(tx)
    }

    func unfinished() async -> [SignedStoreTransaction] { unfinishedTransactions }
    func currentEntitlements() async -> [SignedStoreTransaction] { entitlements }

    func sync() async throws {
        syncCount += 1
        if let syncError { throw syncError }
    }
}
