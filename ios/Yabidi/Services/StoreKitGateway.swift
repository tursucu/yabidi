import Foundation
import StoreKit

/// StoreKit'in işlem tarafı (satın alma, bitmemiş ve geçerli işlemler, App Store eşitleme). `SubscriptionService` bunun
/// üzerinden çalışır; birim testleri sahtesini verir. Yerel StoreKit testi (SKTestSession) iOS 26.3 ve 26.4
/// simülatörlerinde Xcode'un hata ayıklama oturumu dışında (xcodebuild test) çalışmıyor: FB22237318.
protocol StoreKitGateway {
    /// Satın alır; `appAccountToken` sunucunun token'ıdır.
    func purchase(productID: String, appAccountToken: UUID) async throws -> StoreKitPurchase
    /// Bitmemiş işlemler (sunucu onaylamadan kalanlar).
    func unfinished() async -> [SignedStoreTransaction]
    /// Cihazdaki geçerli abonelikler.
    func currentEntitlements() async -> [SignedStoreTransaction]
    /// App Store'la eşitler (geri yükleme; Apple hesabı sorulabilir).
    func sync() async throws
}

/// Satın almanın sonucu.
enum StoreKitPurchase {
    /// Satın alındı; StoreKit doğrulayamadıysa nil.
    case purchased(SignedStoreTransaction?)
    /// Onay bekliyor ("Satın Almayı Sor", ek doğrulama).
    case pending
    case cancelled
}

/// Doğrulanmış tek işlem: imzalı işlem, aynı aboneliğin imzalı yenileme bilgisi ve bitirme.
struct SignedStoreTransaction {
    let productID: String
    /// `Transaction.jwsRepresentation`.
    let jws: String
    /// `Product.SubscriptionInfo.RenewalInfo.jwsRepresentation`; yoksa nil.
    let renewalJWS: String?
    /// `Transaction.finish()`; sunucu onayladıktan sonra çağrılır.
    let finish: () async -> Void
}

/// Gerçek StoreKit 2.
struct LiveStoreKitGateway: StoreKitGateway {
    func purchase(productID: String, appAccountToken: UUID) async throws -> StoreKitPurchase {
        guard let product = try await Product.products(for: [productID]).first else {
            throw Product.PurchaseError.productUnavailable
        }
        switch try await product.purchase(options: [.appAccountToken(appAccountToken)]) {
        case .success(let verification):
            return .purchased(await Self.signed(verification))
        case .pending:
            return .pending
        case .userCancelled:
            return .cancelled
        @unknown default:
            return .cancelled
        }
    }

    func unfinished() async -> [SignedStoreTransaction] {
        await collect(StoreTransaction.unfinished)
    }

    func currentEntitlements() async -> [SignedStoreTransaction] {
        await collect(StoreTransaction.currentEntitlements)
    }

    func sync() async throws {
        try await StoreKit.AppStore.sync()
    }

    private func collect(_ sequence: StoreTransaction.Transactions) async -> [SignedStoreTransaction] {
        var out: [SignedStoreTransaction] = []
        for await result in sequence {
            if let signed = await Self.signed(result) { out.append(signed) }
        }
        return out
    }

    /// Doğrulanmış işlem; StoreKit doğrulayamadıysa nil (gönderilmez).
    static func signed(_ result: VerificationResult<StoreTransaction>) async -> SignedStoreTransaction? {
        guard case .verified(let transaction) = result else { return nil }
        var renewal: String?
        if let status = await transaction.subscriptionStatus, case .verified(let info) = status.renewalInfo,
           info.originalTransactionID == transaction.originalID {
            renewal = status.renewalInfo.jwsRepresentation
        }
        return SignedStoreTransaction(productID: transaction.productID, jws: result.jwsRepresentation, renewalJWS: renewal,
                                      finish: { await transaction.finish() })
    }

    /// Abonelik durumu değişikliği (App Store'dan iptal, ödeme sorunu): son işlem ve yenileme bilgisi. Durum
    /// güncellemesi bitmemiş bir işlem değildir; bitirilecek bir şey yoktur.
    static func signed(_ status: Product.SubscriptionInfo.Status) -> SignedStoreTransaction? {
        guard case .verified(let transaction) = status.transaction else { return nil }
        var renewal: String?
        if case .verified(let info) = status.renewalInfo, info.originalTransactionID == transaction.originalID {
            renewal = status.renewalInfo.jwsRepresentation
        }
        return SignedStoreTransaction(productID: transaction.productID, jws: status.transaction.jwsRepresentation,
                                      renewalJWS: renewal, finish: {})
    }
}
