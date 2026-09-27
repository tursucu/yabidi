import Foundation
import Observation
import StoreKit
import UIKit
import os

/// StoreKit'in işlemi; uygulamanın kendi `Transaction`'ı (hareket) ve `AppStore`'u (veri) ile karışmasın diye.
typealias StoreTransaction = StoreKit.Transaction

/// yabidi Premium aboneliği: StoreKit 2 + kendi sunucumuz (RevenueCat yok; docs/decisions/pricing-and-subscriptions.md).
/// Hak kararını sunucu verir (`me.plan`); uygulama yalnızca gösterir ve `AppStore.isPremium`'a yazar.
/// - Ürünler ve fiyatlar App Store'dan gelir (`Product.displayPrice`); fiyat koda yazılmaz.
/// - Satın almada `appAccountToken` sunucunun verdiği token'dır (`me.appAccountToken`, kullanıcı kimliğinden türer).
/// - Her doğrulanmış işlem sunucuya gider (`POST /v1/billing/transactions`) ve sunucu onaylayınca `finish()` edilir.
///   Oturum yoksa ya da sunucuya ulaşılamazsa işlem bitmemiş kalır; girişte ve öne gelişte yeniden gönderilir.
/// - `Transaction.updates` (yenileme, iade, "Satın Almayı Sor" onayı, başka cihazdaki satın alma) ve abonelik durumu
///   değişiklikleri (App Store'dan iptal, ödeme sorunu) açılıştan itibaren dinlenir.
/// - Örnek veride sunucu yoktur: ürünler görünür, satın alma giriş ister.
/// İşlem tarafı `StoreKitGateway` üzerindendir (testlerde sahte).
@Observable
final class SubscriptionService {
    static let shared = SubscriptionService()

    static let yearlyID = "com.yabidi.app.premium.yearly"
    static let monthlyID = "com.yabidi.app.premium.monthly"
    /// Ödeme ekranındaki sıra: yıllık önce.
    static let productIDs = [yearlyID, monthlyID]

    enum ProductsState: Equatable {
        case idle, loading, loaded, failed
    }

    enum PurchaseOutcome: Equatable {
        /// Sunucu onayladı; Premium açık.
        case purchased
        /// Onay bekliyor ("Satın Almayı Sor", ek doğrulama); onaylanınca kendiliğinden açılır.
        case pending
        case cancelled
        /// Oturum yok ya da örnek veri.
        case signInRequired
        /// Bu Apple hesabındaki abonelik başka bir yabidi hesabına bağlı.
        case otherAccount
        /// App Store satın almayı tamamladı ama sunucu henüz doğrulayamadı; işlem yeniden gönderilir.
        case notVerifiedYet
        case failed(String)
    }

    enum RestoreOutcome: Equatable {
        case restored
        case nothingFound
        case otherAccount
        case signInRequired
        case cancelled
        case failed(String)
    }

    /// Tek işlemin sunucudaki sonucu.
    enum SubmitOutcome: Equatable {
        case acknowledged
        case otherAccount
        /// Oturum yok: işlem bitmemiş kalır.
        case deferred
        /// StoreKit doğrulayamadı: gönderilmez.
        case unverified
        /// Bizim ürünümüz değil.
        case ignored
        case failed
    }

    /// Yıllık önce.
    private(set) var products: [Product] = []
    private(set) var productsState: ProductsState = .idle
    /// Yıllık ücretsiz denemeye uygun mu: App Store karar verir (`isEligibleForIntroOffer`).
    private(set) var isEligibleForTrial = false
    /// Sunucunun kararı; henüz yüklenmediyse nil.
    private(set) var entitlement: SubscriptionEntitlement?
    private(set) var isPurchasing = false
    private(set) var isRestoring = false

    @ObservationIgnored private weak var store: AppStore?
    @ObservationIgnored private let backend: any SubscriptionBackend
    @ObservationIgnored private let gateway: any StoreKitGateway
    @ObservationIgnored private let isSignedIn: () -> Bool
    @ObservationIgnored private var tasks: [Task<Void, Never>] = []
    @ObservationIgnored private var started = false
    @ObservationIgnored private var signedIn = false
    /// Oturum kuşağı: çıkışta artar; eski isteklerin sonucu yok sayılır.
    @ObservationIgnored private var generation = 0

    private static let log = Logger(subsystem: "com.yabidi.app", category: "subscription")

    /// Uygulamada `shared` (sunucu `APIClient`, StoreKit, oturum `AuthService`); testler sahtelerini verir.
    init(backend: (any SubscriptionBackend)? = nil, gateway: (any StoreKitGateway)? = nil, isSignedIn: (() -> Bool)? = nil) {
        self.backend = backend ?? APIClient.shared
        self.gateway = gateway ?? LiveStoreKitGateway()
        self.isSignedIn = isSignedIn ?? { AuthService.shared.isSignedIn }
    }

    var yearly: Product? { products.first { $0.id == Self.yearlyID } }
    var monthly: Product? { products.first { $0.id == Self.monthlyID } }
    var isPremium: Bool { entitlement?.isPremium ?? false }

    /// Sunucuya işlem gönderilebilir mi: gerçek veri ve açık oturum.
    private var canReachServer: Bool { store?.mode == .live && isSignedIn() }

    // MARK: - Açılış ve oturum

    /// Açılışta bir kez (`YabidiApp`): işlem dinleyicileri kurulur; oturum açıldıkça bitmemiş işlemler ve cihazdaki geçerli
    /// abonelik gönderilir, hak yüklenir. Örnek veride dinleyici kurulmaz.
    func start(store: AppStore) {
        attach(store)
        guard !started, store.mode == .live else { return }
        started = true
        tasks.append(Task { [weak self] in
            for await result in StoreTransaction.updates {
                await self?.submit(await LiveStoreKitGateway.signed(result))
            }
        })
        tasks.append(Task { [weak self] in
            for await status in Product.SubscriptionInfo.Status.updates {
                await self?.submit(LiveStoreKitGateway.signed(status))
            }
        })
        tasks.append(Task { [weak self] in
            for await _ in NotificationCenter.default.notifications(named: UIApplication.willEnterForegroundNotification) {
                await self?.syncInForeground()
            }
        })
        observeSession()
    }

    /// Kararın yazılacağı veri deposu (dinleyicisiz; testler de kullanır).
    func attach(_ store: AppStore) {
        self.store = store
    }

    /// Oturum açılınca ve kapanınca (`AuthService.isSignedIn`).
    private func observeSession() {
        withObservationTracking {
            _ = isSignedIn()
        } onChange: {
            Task { @MainActor [weak self] in self?.observeSession() }
        }
        sessionChanged()
    }

    private func sessionChanged() {
        let now = isSignedIn()
        guard now != signedIn else { return }
        signedIn = now
        generation += 1
        if now {
            Task { await syncAfterSignIn() }
        } else {
            // Çıkış: `AppStore.clearAll` Premium'u kapatır; bellekteki karar da gider.
            entitlement = nil
        }
    }

    /// Girişte: bitmemiş işlemler, sonra cihazdaki geçerli abonelik gönderilir (bildirim kaçtıysa ya da yerel testte
    /// bildirim yoksa hak yine güncel olur), en son hak okunur.
    func syncAfterSignIn() async {
        await processUnfinished()
        _ = await submitCurrentEntitlements()
        await refresh()
    }

    /// Öne gelişte: bitmemiş işlemler ve hak (yenileme, bitiş, iade arka planda olmuş olabilir).
    private func syncInForeground() async {
        guard canReachServer else { return }
        await processUnfinished()
        await refresh()
    }

    // MARK: - Hak (sunucu)

    /// Sunucudaki hakkı okur (`me`). Hata sessizdir: bellekteki karar kalır.
    func refresh() async {
        guard canReachServer else { return }
        let generation = self.generation
        do {
            apply(try await backend.entitlement(), generation: generation)
        } catch {
            Self.log.notice("abonelik hakkı okunamadı: \(String(describing: error), privacy: .public)")
        }
    }

    /// Sunucunun kararını belleğe ve `AppStore`'a yazar; istek sürerken oturum değiştiyse yok sayar. İşlem yanıtında
    /// kota ve token yoktur; bellekteki kalır (Premium'a geçişte eski sınır düşer), sonraki `refresh` yeniler.
    private func apply(_ fresh: SubscriptionEntitlement, generation: Int) {
        guard generation == self.generation else { return }
        var merged = fresh
        if merged.appAccountToken == nil { merged.appAccountToken = entitlement?.appAccountToken }
        if merged.aiQuota == nil, let quota = entitlement?.aiQuota, quota.limit == nil || !merged.isPremium {
            merged.aiQuota = quota
        }
        entitlement = merged
        let planChanged = store.map { $0.isPremium != merged.isPremium } ?? false
        store?.isPremium = merged.isPremium
        if let limit = merged.aiQuota?.limit { store?.aiMessagesLimit = limit }
        // Asistan sınırsız: Premium ya da sunucunun kotasında sınır yok (ücretsiz planda kotadan muaf inceleme hesabı).
        // İşlem yanıtında kota yoktur: Premium bittiyse sınır sonraki `refresh`'e kadar geri gelir.
        if merged.isPremium {
            store?.aiMessagesUnlimited = true
        } else if let quota = fresh.aiQuota {
            store?.aiMessagesUnlimited = quota.limit == nil
        } else if planChanged {
            store?.aiMessagesUnlimited = false
        }
        // Ücretsiz planın kilitleri (hedef sınırı, borç planı) finans görünümündedir: plan değişince yenilenir.
        if planChanged { NotificationCenter.default.post(name: FinanceSync.planChanged, object: self) }
    }

    // MARK: - Ürünler

    /// Ürünleri App Store'dan yükler (fiyatlar mağazanın para birimiyle) ve deneme uygunluğunu sorar.
    func loadProducts() async {
        guard productsState != .loading else { return }
        if productsState != .loaded { productsState = .loading }
        do {
            let loaded = try await Product.products(for: Self.productIDs)
            products = Self.productIDs.compactMap { id in loaded.first { $0.id == id } }
            productsState = products.isEmpty ? .failed : .loaded
        } catch {
            Self.log.error("ürünler yüklenemedi: \(String(describing: error), privacy: .public)")
            if products.isEmpty { productsState = .failed }
        }
        await refreshTrialEligibility()
    }

    private func refreshTrialEligibility() async {
        guard let yearly, Self.freeTrial(of: yearly) != nil, let info = yearly.subscription else {
            isEligibleForTrial = false
            return
        }
        isEligibleForTrial = await info.isEligibleForIntroOffer
    }

    /// Ürünün ücretsiz deneme süresi (tanıtım teklifi ücretsizse); yoksa nil.
    static func freeTrial(of product: Product) -> Product.SubscriptionPeriod? {
        guard let offer = product.subscription?.introductoryOffer, offer.paymentMode == .freeTrial else { return nil }
        return offer.period
    }

    /// Deneme gösterilir mi: yalnızca yıllıkta ve App Store uygun derse.
    func showsTrial(for product: Product) -> Bool {
        product.id == Self.yearlyID && isEligibleForTrial && Self.freeTrial(of: product) != nil
    }

    // MARK: - Satın alma

    /// Satın alır (ödeme ekranı).
    func purchase(_ product: Product) async -> PurchaseOutcome {
        await purchase(productID: product.id)
    }

    /// Satın alır: `appAccountToken` sunucunun token'ıdır; işlem sunucuya gider, onaylanınca biter.
    func purchase(productID: String) async -> PurchaseOutcome {
        guard canReachServer else { return .signInRequired }
        guard !isPurchasing else { return .cancelled }
        isPurchasing = true
        defer { isPurchasing = false }
        if entitlement?.appAccountToken == nil { await refresh() }
        guard let token = entitlement?.appAccountToken else {
            return .failed(String(localized: .subscriptionErrorServerUnreachable))
        }
        let result: StoreKitPurchase
        do {
            result = try await gateway.purchase(productID: productID, appAccountToken: token)
        } catch {
            if case StoreKitError.userCancelled = error { return .cancelled }
            Self.log.error("satın alma başarısız: \(String(describing: error), privacy: .public)")
            return .failed(Self.message(for: error))
        }
        switch result {
        case .purchased(let signed):
            switch await submit(signed) {
            case .acknowledged:
                await refresh()
                return isPremium ? .purchased
                    : .failed(String(localized: .subscriptionErrorNotActiveAfterPurchase))
            case .otherAccount:
                return .otherAccount
            case .unverified:
                return .failed(String(localized: .subscriptionErrorUnverified))
            case .deferred, .failed, .ignored:
                return .notVerifiedYet
            }
        case .pending:
            return .pending
        case .cancelled:
            return .cancelled
        }
    }

    /// Satın alımları geri yükler: App Store'la eşitler (Apple hesabı sorulabilir), cihazdaki geçerli aboneliği gönderir.
    func restore() async -> RestoreOutcome {
        guard canReachServer else { return .signInRequired }
        guard !isRestoring else { return .cancelled }
        isRestoring = true
        defer { isRestoring = false }
        do {
            try await gateway.sync()
        } catch {
            if case StoreKitError.userCancelled = error { return .cancelled }
            Self.log.error("geri yükleme: eşitlenemedi: \(String(describing: error), privacy: .public)")
            return .failed(Self.message(for: error))
        }
        await processUnfinished()
        let result = await submitCurrentEntitlements()
        await refresh()
        if isPremium { return .restored }
        return result.otherAccount ? .otherAccount : .nothingFound
    }

    /// App Store'un abonelik yönetimi (iptal, plan değişikliği); kapanınca hak yenilenir.
    func showManageSubscriptions() async {
        let scenes = UIApplication.shared.connectedScenes.compactMap { $0 as? UIWindowScene }
        guard let scene = scenes.first(where: { $0.activationState == .foregroundActive }) ?? scenes.first else { return }
        do {
            try await StoreKit.AppStore.showManageSubscriptions(in: scene)
        } catch {
            Self.log.error("abonelik yönetimi açılamadı: \(String(describing: error), privacy: .public)")
        }
        await processUnfinished()
        await refresh()
    }

    // MARK: - İşlemler (sunucuya)

    /// Bitmemiş işlemleri gönderir (oturum yokken, bağlantı yokken ya da uygulama kapanırken kalanlar).
    func processUnfinished() async {
        guard canReachServer else { return }
        for signed in await gateway.unfinished() {
            await submit(signed)
        }
    }

    /// Cihazdaki geçerli aboneliği (bitmiş olsa da) gönderir.
    private func submitCurrentEntitlements() async -> (found: Bool, otherAccount: Bool) {
        guard canReachServer else { return (false, false) }
        let generation = self.generation
        var found = false, otherAccount = false
        for signed in await gateway.currentEntitlements() where Self.productIDs.contains(signed.productID) {
            found = true
            do {
                apply(try await backend.submit(signedTransaction: signed.jws, signedRenewalInfo: signed.renewalJWS),
                      generation: generation)
            } catch where Self.isAccountMismatch(error) {
                otherAccount = true
            } catch {
                Self.log.error("abonelik gönderilemedi: \(String(describing: error), privacy: .public)")
            }
        }
        return (found, otherAccount)
    }

    /// Tek işlem: doğrulanmışsa sunucuya gider; sunucu onaylayınca (ya da işlem başka hesabınsa) biter. Oturum yoksa,
    /// sunucuya ulaşılamazsa ya da sunucu reddederse bitmez: sonraki eşitlemede yeniden gönderilir.
    @discardableResult
    func submit(_ signed: SignedStoreTransaction?) async -> SubmitOutcome {
        guard let signed else {
            Self.log.error("StoreKit doğrulayamadığı bir işlem verdi; gönderilmedi")
            return .unverified
        }
        guard Self.productIDs.contains(signed.productID) else {
            await signed.finish()
            return .ignored
        }
        guard canReachServer else { return .deferred }
        let generation = self.generation
        do {
            apply(try await backend.submit(signedTransaction: signed.jws, signedRenewalInfo: signed.renewalJWS),
                  generation: generation)
            await signed.finish()
            return .acknowledged
        } catch where Self.isAccountMismatch(error) {
            // Başka bir yabidi hesabının aboneliği: bu hesapta hak vermez, yeniden göndermek de değiştirmez.
            await signed.finish()
            return .otherAccount
        } catch {
            Self.log.error("işlem sunucuya gönderilemedi: \(String(describing: error), privacy: .public)")
            return .failed
        }
    }

    private static func isAccountMismatch(_ error: any Error) -> Bool {
        if case APIError.server(let code, _) = error { return code == "account_mismatch" }
        return false
    }

    /// StoreKit ve ağ hatalarının kullanıcı metni.
    static func message(for error: any Error) -> String {
        switch error {
        case let error as APIError:
            return error.localizedDescription
        case StoreKitError.networkError:
            return String(localized: .errorNetworkOffline)
        case StoreKitError.notAvailableInStorefront:
            return String(localized: .subscriptionErrorNotInStorefront)
        case Product.PurchaseError.purchaseNotAllowed:
            return String(localized: .subscriptionErrorPurchaseNotAllowed)
        case Product.PurchaseError.productUnavailable:
            return String(localized: .subscriptionErrorProductUnavailable)
        default:
            return String(localized: .subscriptionErrorGeneric)
        }
    }
}
