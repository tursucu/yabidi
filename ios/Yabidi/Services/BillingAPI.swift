import Foundation

// Abonelik uçları (docs/decisions/pricing-and-subscriptions.md, api/README.md "Abonelik"). Hak kararı sunucudadır:
// uygulama App Store'un imzalı işlemini gönderir, planı `me.plan`'dan okur ve yalnızca gösterir.

/// Sunucunun hakkı: plan, (varsa) App Store aboneliği, bu ayki asistan kotası ve satın almada verilecek token.
/// `POST /v1/billing/transactions` yanıtında yalnızca `plan` ve `subscription` gelir.
nonisolated struct SubscriptionEntitlement: Decodable, Sendable, Equatable {
    enum Plan: String, Sendable, Equatable {
        case free = "FREE"
        case premium = "PREMIUM"
    }

    /// App Store aboneliğinin en yeni dönemi (`AppStoreSubscription`).
    struct Subscription: Decodable, Sendable, Equatable {
        enum Status: String, Sendable, Equatable {
            /// Ödenmiş ya da deneme dönemi sürüyor.
            case active = "ACTIVE"
            /// Yenileme ödemesi alınamadı; Apple'ın ek süresinde Premium sürer.
            case gracePeriod = "GRACE_PERIOD"
            /// Yenileme ödemesi alınamadı; Premium yok, Apple yeniden deniyor.
            case billingRetry = "BILLING_RETRY"
            case expired = "EXPIRED"
            /// İade edildi ya da Apple geri aldı.
            case revoked = "REVOKED"
        }

        let productID: String
        let status: Status
        /// Geçerli dönemin sonu: yenilenecekse yenileme anı.
        let expiresAt: Date
        let gracePeriodExpiresAt: Date?
        let isTrial: Bool
        let trialUsed: Bool
        let willRenew: Bool
        /// Yenilemede geçilecek ürün (aylık ↔ yıllık).
        let autoRenewProductID: String?

        enum CodingKeys: String, CodingKey {
            case productID = "productId", status, expiresAt, gracePeriodExpiresAt, isTrial, trialUsed, willRenew
            case autoRenewProductID = "autoRenewProductId"
        }

        init(productID: String, status: Status, expiresAt: Date, gracePeriodExpiresAt: Date? = nil, isTrial: Bool = false,
             trialUsed: Bool = false, willRenew: Bool = true, autoRenewProductID: String? = nil) {
            self.productID = productID
            self.status = status
            self.expiresAt = expiresAt
            self.gracePeriodExpiresAt = gracePeriodExpiresAt
            self.isTrial = isTrial
            self.trialUsed = trialUsed
            self.willRenew = willRenew
            self.autoRenewProductID = autoRenewProductID
        }

        init(from decoder: any Decoder) throws {
            let c = try decoder.container(keyedBy: CodingKeys.self)
            productID = try c.decode(String.self, forKey: .productID)
            // Bilinmeyen yeni durum Premium'suz sayılır (karar yine sunucunun planıdır).
            status = Status(rawValue: try c.decode(String.self, forKey: .status)) ?? .expired
            guard let expires = APIDate.timestamp(try c.decode(String.self, forKey: .expiresAt)) else {
                throw DecodingError.dataCorruptedError(forKey: .expiresAt, in: c, debugDescription: "RFC 3339 bekleniyordu")
            }
            expiresAt = expires
            gracePeriodExpiresAt = try c.decodeIfPresent(String.self, forKey: .gracePeriodExpiresAt).flatMap(APIDate.timestamp)
            isTrial = try c.decode(Bool.self, forKey: .isTrial)
            trialUsed = try c.decode(Bool.self, forKey: .trialUsed)
            willRenew = try c.decode(Bool.self, forKey: .willRenew)
            autoRenewProductID = try c.decodeIfPresent(String.self, forKey: .autoRenewProductID)
        }
    }

    /// Bu ayki asistan kotası (kullanıcının saat dilimindeki ay).
    struct Quota: Decodable, Sendable, Equatable {
        let used: Int
        /// Aylık sınır; Premium'da ve kotadan muaf inceleme hesabında (ücretsiz plan) nil: sınırsız.
        let limit: Int?
        let resetsAt: Date?

        enum CodingKeys: String, CodingKey { case used, limit, resetsAt }

        init(used: Int, limit: Int?, resetsAt: Date? = nil) {
            self.used = used
            self.limit = limit
            self.resetsAt = resetsAt
        }

        init(from decoder: any Decoder) throws {
            let c = try decoder.container(keyedBy: CodingKeys.self)
            used = try c.decode(Int.self, forKey: .used)
            limit = try c.decodeIfPresent(Int.self, forKey: .limit)
            resetsAt = try c.decodeIfPresent(String.self, forKey: .resetsAt).flatMap(APIDate.timestamp)
        }
    }

    var plan: Plan
    var subscription: Subscription?
    var aiQuota: Quota?
    /// Satın almada `appAccountToken` olarak verilir; sunucu işlemdeki token'ın oturumdaki kullanıcınınkiyle aynı
    /// olduğunu denetler.
    var appAccountToken: UUID?

    enum CodingKeys: String, CodingKey { case plan, subscription, aiQuota, appAccountToken }

    init(plan: Plan, subscription: Subscription? = nil, aiQuota: Quota? = nil, appAccountToken: UUID? = nil) {
        self.plan = plan
        self.subscription = subscription
        self.aiQuota = aiQuota
        self.appAccountToken = appAccountToken
    }

    init(from decoder: any Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        plan = Plan(rawValue: try c.decode(String.self, forKey: .plan)) ?? .free
        subscription = try c.decodeIfPresent(Subscription.self, forKey: .subscription)
        aiQuota = try c.decodeIfPresent(Quota.self, forKey: .aiQuota)
        appAccountToken = try c.decodeIfPresent(String.self, forKey: .appAccountToken).flatMap(UUID.init(uuidString:))
    }

    var isPremium: Bool { plan == .premium }
}

/// Aboneliğin sunucu tarafı: `SubscriptionService` bunu kullanır; testler sahtesini verir.
nonisolated protocol SubscriptionBackend: Sendable {
    /// `me { plan appAccountToken subscription aiQuota }`.
    func entitlement() async throws -> SubscriptionEntitlement
    /// `POST /v1/billing/transactions`: imzalı işlem (ve varsa yenileme bilgisi); sunucunun yeni kararını döndürür.
    /// Başka hesabın aboneliğiyse `APIError.server(code: "account_mismatch", status: 403)`.
    func submit(signedTransaction: String, signedRenewalInfo: String?) async throws -> SubscriptionEntitlement
}

extension APIClient: SubscriptionBackend {
    private static let entitlementQuery = """
        query Entitlement { me { plan appAccountToken aiQuota { used limit resetsAt } \
        subscription { productId status expiresAt gracePeriodExpiresAt isTrial trialUsed willRenew autoRenewProductId } } }
        """

    func entitlement() async throws -> SubscriptionEntitlement {
        try await graphQL(query: Self.entitlementQuery, as: EntitlementData.self).me
    }

    func submit(signedTransaction: String, signedRenewalInfo: String?) async throws -> SubscriptionEntitlement {
        let body: Data
        do {
            body = try JSONEncoder().encode(TransactionBody(signedTransaction: signedTransaction, signedRenewalInfo: signedRenewalInfo))
        } catch {
            throw APIError.invalidResponse
        }
        let data = try await send("v1/billing/transactions", json: body)
        do { return try JSONDecoder().decode(SubscriptionEntitlement.self, from: data) } catch { throw APIError.invalidResponse }
    }
}

nonisolated private struct EntitlementData: Decodable { let me: SubscriptionEntitlement }

nonisolated private struct TransactionBody: Encodable {
    let signedTransaction: String
    let signedRenewalInfo: String?
}
