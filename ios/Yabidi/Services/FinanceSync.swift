import Foundation
import Observation
import UIKit
import os

/// Veri ve bütün hesaplar sunucuda (docs/decisions/data-on-server.md, server-calculations.md). Telefon yalnızca gösterir:
/// girişten sonra `financeView` yüklenir; her kullanıcı eylemi tek bir işlem mutasyonudur ve sunucunun yeniden hesapladığı
/// görünümü döndürür (`AppStore.apply`). Telefonda bakiye, toplam ya da plan hesaplanmaz.
/// - İşlemler sırayla gider (aynı anda tek istek); uygulama öne gelince görünüm sessizce yenilenir.
/// - Ağ ya da geçici sunucu hatası: işlem bellekte bekler, 1, 2, 5, 10 sn arayla ve bağlantı gelince hemen yeniden denenir;
///   bu sırada bağlantı ekranı görünür. Oluşturma işlemleri istemci kimliği taşıdığı için tekrar göndermek güvenlidir.
/// - Sunucu reddi (INVALID_INPUT, NOT_FOUND…): işlem düşer, ekranda "Değişiklik kaydedilemedi", görünüm yenilenir.
/// - Oturum yenilenemezse çıkış yapılır; RootView açılış ekranına döner.
/// - Kişinin profili (`me`: ad, e-posta, fotoğraf; `ProfileService`) görünümle birlikte yüklenir ve yenilenir. İlk görünüm
///   profil gelmeden açılmaz: kurulum adı yoksa sorar.
@Observable
final class FinanceSync: FinanceBackend {
    enum Status: Equatable {
        /// Oturum yok ya da yükleme başlamadı.
        case idle
        /// İlk yükleme sürüyor (yükleniyor ekranı).
        case loading
        /// İlk yükleme başarısız; bağlantı ekranı görünür, yeniden denenir.
        case loadFailed
        /// Bellekteki görünüm sunucudakiyle aynı.
        case synced
        /// Bir işlem gönderiliyor.
        case syncing
        /// Bekleyen işlem gönderilemiyor; yeniden denenir.
        case offline
    }

    /// Son bağlantı hatasının türü (bağlantı ekranının başlığı).
    enum Problem: Equatable {
        case noInternet
        case serverUnreachable
    }

    /// Uygulama öndeyken bildirim geldi (PushService gönderir); görünüm sessizce yenilenir.
    static let remoteNotificationReceived = Notification.Name.ybRemoteNotificationReceived
    /// Sunucunun planı değişti (SubscriptionService gönderir): Premium kilitleri için görünüm sessizce yenilenir.
    static let planChanged = Notification.Name("yb.planChanged")

    private(set) var status: Status = .idle
    /// Sunucuya henüz ulaşmamış işlem var (gönderiliyor ya da yeniden denenecek).
    private(set) var hasPendingChanges = false
    private(set) var problem: Problem = .serverUnreachable
    /// Kullanıcının "Tekrar dene"si sürüyor.
    private(set) var isRetrying = false
    /// Yüklenen profilde kurulum yapılmamış ve hiç hesap yok: kurulum açılır. Kurulum bitince kapanır.
    private(set) var needsOnboarding = false
    /// Sunucu bir işlemi reddettikçe artar; ekran "Değişiklik kaydedilemedi" bandını gösterir.
    private(set) var rejectionCount = 0

    @ObservationIgnored let store: AppStore
    @ObservationIgnored let connectivity: Connectivity
    /// Kişinin profili (bellekte); görünümle birlikte yüklenir, çıkışta boşalır.
    @ObservationIgnored let profile: ProfileService
    /// Süren profil yüklemesi; ilk görünüm bunu da bekler.
    @ObservationIgnored private var profileLoad: Task<Void, Never>?

    /// Görünüm en az bir kez yüklendi.
    @ObservationIgnored private var loaded = false
    /// Oturum kuşağı: yükleme ve çıkışta artar; eski isteklerin sonucu yok sayılır.
    @ObservationIgnored private var generation = 0
    @ObservationIgnored private var started = false
    @ObservationIgnored private var fetchTask: Task<Void, Never>?
    @ObservationIgnored private var retryTask: Task<Void, Never>?
    @ObservationIgnored private var retryAttempt = 0
    /// Yeniden denemeyi bekleyen işlem (süre dolunca, bağlantı gelince ya da "Tekrar dene"de uyanır).
    @ObservationIgnored private var retryWaiter: CheckedContinuation<Void, Never>?
    /// İşlem sırası: aynı anda tek istek (işlem ya da yenileme).
    @ObservationIgnored private var laneBusy = false
    @ObservationIgnored private var laneWaiters: [CheckedContinuation<Void, Never>] = []
    /// Sırada ya da uçuşta olan işlem sayısı.
    @ObservationIgnored private var pendingOperations = 0
    @ObservationIgnored private var foregroundTask: Task<Void, Never>?
    @ObservationIgnored private var pushTask: Task<Void, Never>?
    @ObservationIgnored private var planTask: Task<Void, Never>?

    private static let backoff: [Duration] = [.seconds(1), .seconds(2), .seconds(5), .seconds(10)]
    private static let log = Logger(subsystem: "com.yabidi.app", category: "sync")

    init(store: AppStore, connectivity: Connectivity, profile: ProfileService? = nil) {
        self.store = store
        self.connectivity = connectivity
        self.profile = profile ?? ProfileService(mode: store.mode)
        if store.mode == .live { store.backend = self }
    }

    private var api: FinanceAPI { FinanceAPI(client: .shared) }
    private var auth: AuthService { .shared }

    /// Oturum açık mı (Keychain'deki oturum). Yalnızca gerçek modda sorulur.
    var isSignedIn: Bool { auth.isSignedIn }

    // MARK: - Açılış ve yükleme

    /// Gerçek mod açılışı: bağlantı izlenir; bağlantı gelince bekleyen iş hemen yeniden denenir. Uygulama öne gelince
    /// görünüm sessizce yenilenir (sunucunun yazdığı hatırlatmalar ve yeni ay burada gelir).
    func start() {
        guard store.mode == .live, !started else { return }
        started = true
        connectivity.start()
        observeConnectivity()
        foregroundTask = Task { [weak self] in
            for await _ in NotificationCenter.default.notifications(named: UIApplication.willEnterForegroundNotification) {
                self?.refreshInForeground()
            }
        }
        // Uygulama açıkken gelen bildirim: sunucu hatırlatmayı `notifications`'a yazmıştır (PushService gönderir).
        pushTask = Task { [weak self] in
            for await _ in NotificationCenter.default.notifications(named: Self.remoteNotificationReceived) {
                self?.refreshInForeground()
            }
        }
        // Plan değişti (satın alma, geri yükleme, bitiş): ücretsiz planın kilitleri (hedef sınırı, borç planı) sunucunun
        // görünümündedir, yenilenir (SubscriptionService).
        planTask = Task { [weak self] in
            for await _ in NotificationCenter.default.notifications(named: Self.planChanged) {
                self?.refreshInForeground()
            }
        }
    }

    /// Girişten ya da açılıştan sonra sunucudaki görünümü ve kişinin profilini yükler; bitene kadar yükleniyor ekranı
    /// görünür. İkisi aynı anda istenir; ilk görünüm profil de gelince açılır (kurulum adı yoksa sorar).
    func load() async {
        guard store.mode == .live, auth.isSignedIn else { return }
        stopWork()
        generation += 1
        loaded = false
        hasPendingChanges = false
        needsOnboarding = false
        status = .loading
        let profile = profile
        profileLoad = Task { await profile.load() }
        await startFetch()?.value
    }

    /// Aşağı çekme: görünüm ve profil sunucudan yenilenir (yükleniyor ekranı yok); bitene kadar bekler.
    func refresh() async {
        guard store.mode == .live, auth.isSignedIn, loaded else { return }
        async let profileRefresh: Void = profile.load()
        await startFetch()?.value
        await profileRefresh
    }

    /// Kurulum bitti: profilde işaretlenir (sunucuya gider), uygulama açılır.
    func finishOnboarding() {
        needsOnboarding = false
        let store = store
        Task { try? await store.finishOnboarding() }
    }

    /// "Tekrar dene": bekleyen işi (yükleme, işlem ya da bağlantı yoklaması) hemen dener.
    func retry() {
        retryNow(userInitiated: true)
    }

    /// Uygulama arka plana geçerken: uçan işlem varsa bitene kadar iOS'tan kısa süre istenir.
    func flushNow() {
        guard pendingOperations > 0 else { return }
        let assertion = BackgroundAssertion(name: "yabidi.sync")
        Task {
            await acquireLane()
            releaseLane()
            assertion.end()
        }
    }

    // MARK: - Oturum

    /// Oturum kapandı: işler durur, durum sıfırlanır (bellek `AppStore.clearAll` ile boşalır; profil burada boşalır).
    func reset() {
        stopWork()
        generation += 1
        loaded = false
        status = .idle
        hasPendingChanges = false
        needsOnboarding = false
        profileLoad?.cancel()
        profileLoad = nil
        profile.clear()
    }

    /// Çıkış: işler durur, bellek boşalır, token'lar silinir ve sunucudaki oturum kapatılır. RootView açılış ekranına
    /// döner. Gönderilemeyen işlem varsa kaybolur (telefonda kopya tutulmaz).
    func signOut() async {
        reset()
        store.clearAll()
        await auth.signOut()
    }

    /// Hesabı sunucuda siler. Önce sıradaki işlemlerin bitmesi beklenir. Başarısızlıkta hiçbir şey silinmemiş sayılır ve
    /// hata fırlatılır. Başarıdan sonra çağıran `signOut()` yapar.
    func deleteMyAccount() async throws {
        await acquireLane()
        defer { releaseLane() }
        do {
            guard try await api.deleteMyAccount() else { throw APIError.invalidResponse }
        } catch {
            Self.log.error("hesap silinemedi: \(String(describing: error), privacy: .public)")
            throw error
        }
    }

    // MARK: - İşlemler (FinanceBackend)

    /// Bir kullanıcı eylemini sunucuda yapar ve yeniden hesaplanan görünümü döndürür (çağıran `AppStore` belleğe yazar).
    /// Geçici hatada bağlantı gelene kadar bekler; sunucu reddinde ya da oturum kapanınca hata fırlatır.
    func perform(_ operation: FinanceOperation) async throws -> FinanceView {
        guard store.mode == .live, auth.isSignedIn, loaded else { throw FinanceOperationError.unavailable }
        let generation = self.generation
        pendingOperations += 1
        hasPendingChanges = true
        defer { finishOperation() }
        await acquireLane()
        defer { releaseLane() }
        if status == .synced { status = .syncing }
        while true {
            guard generation == self.generation else { throw FinanceOperationError.unavailable }
            do {
                let view = try await api.perform(operation)
                guard generation == self.generation else { throw FinanceOperationError.unavailable }
                connectivity.markReachable()
                WidgetTokenService.shared.dataDidChange()
                retryAttempt = 0
                isRetrying = false
                if status == .offline { status = .syncing }
                return view
            } catch let error as FinanceOperationError {
                // Premium'a ait işlem (PREMIUM_REQUIRED): reddedilen değişiklik bandı yok, ekran ödeme sayfasını açar.
                // Görünüm yenilenir: kilit başka cihazda ya da plan değişince değişmiş olabilir.
                if case .premiumRequired = error { scheduleRefresh() }
                throw error
            } catch {
                guard generation == self.generation else { throw FinanceOperationError.unavailable }
                isRetrying = false
                // Yanıt çözülemedi: işlem sunucuda yapılmış olabilir; tekrar göndermek yerine görünüm yenilenir.
                let failure: Failure = (error as? APIError) == .invalidResponse ? .rejected : Self.classify(error)
                switch failure {
                case .transient(let problem):
                    Self.log.notice("işlem gönderilemedi, yeniden denenecek: \(String(describing: error), privacy: .public)")
                    self.problem = problem
                    status = .offline
                    await waitForRetry()
                case .rejected:
                    Self.log.error("sunucu işlemi reddetti (\(operation.name, privacy: .public)): \(String(describing: error), privacy: .public)")
                    rejectionCount += 1
                    scheduleRefresh()
                    throw error
                case .signedOut:
                    Task { await signOut() }
                    throw error
                }
            }
        }
    }

    /// Borç planı simülasyonu (strateji, aylık bütçe ve ek ödeme ile); görünümü değiştirmez.
    func debtPlan(_ request: DebtPlanRequest) async throws -> DebtPlan {
        try await query { try await $0.debtPlan(request) }
    }

    /// Form önizlemeleri ve süzülmüş liste toplamları: bağlantı yoksa beklemez, hata fırlatır.
    func preview(_ request: FinancePreviewRequest) async throws -> FinancePreview {
        try await query { try await $0.preview(request) }
    }

    private func query<T>(_ work: (FinanceAPI) async throws -> T) async throws -> T {
        guard store.mode == .live, auth.isSignedIn else { throw FinanceOperationError.unavailable }
        do {
            let value = try await work(api)
            connectivity.markReachable()
            return value
        } catch {
            if case .signedOut = Self.classify(error) { Task { await signOut() } }
            throw error
        }
    }

    private func finishOperation() {
        pendingOperations -= 1
        guard pendingOperations == 0 else { return }
        hasPendingChanges = false
        if status == .syncing || status == .offline, loaded { status = .synced }
    }

    // MARK: - Sıra

    /// İşlem ve yenilemeler sırayla çalışır: sonra başlayan istek, öncekinin görünümünü ezmez.
    private func acquireLane() async {
        guard laneBusy else {
            laneBusy = true
            return
        }
        await withCheckedContinuation { laneWaiters.append($0) }
    }

    private func releaseLane() {
        if laneWaiters.isEmpty {
            laneBusy = false
        } else {
            laneWaiters.removeFirst().resume()
        }
    }

    // MARK: - Yükleme ve yenileme

    /// `financeView`'ı çeker; aynı anda tek yükleme olur.
    @discardableResult
    private func startFetch() -> Task<Void, Never>? {
        if let fetchTask { return fetchTask }
        let generation = self.generation
        let task = Task {
            await acquireLane()
            let result: Result<FinanceView, any Error>
            do {
                result = .success(try await api.financeView())
            } catch {
                result = .failure(error)
            }
            releaseLane()
            // İlk görünüm profil gelmeden açılmaz (kurulum adı yoksa sorar); profil hatası beklemeyi uzatmaz.
            if !loaded, case .success = result, let profileLoad { await profileLoad.value }
            finishFetch(result, generation: generation)
        }
        fetchTask = task
        return task
    }

    private func finishFetch(_ result: Result<FinanceView, any Error>, generation: Int) {
        guard generation == self.generation else { return }
        fetchTask = nil
        isRetrying = false
        switch result {
        case .success(let view):
            connectivity.markReachable()
            let firstLoad = !loaded
            store.apply(view)
            loaded = true
            retryAttempt = 0
            retryTask?.cancel()
            retryTask = nil
            if firstLoad {
                needsOnboarding = !view.profile.onboarded && view.accounts.isEmpty
                syncDeviceProfile()
            }
            if pendingOperations == 0 { status = .synced; hasPendingChanges = false }
        case .failure(let error):
            Self.log.error("finans görünümü yüklenemedi: \(String(describing: error), privacy: .public)")
            switch Self.classify(error) {
            case .signedOut:
                Task { await signOut() }
                return
            case .transient(let problem):
                self.problem = problem
            case .rejected:
                problem = .serverUnreachable
            }
            if !loaded {
                status = .loadFailed
                scheduleRetry()
            }
            // Yüklenmiş görünümün yenilenmesi başarısızsa sessiz kalınır; sonraki öne gelişte yeniden denenir.
        }
    }

    /// Sunucu bir işlemi reddettiğinde: bellek sunucudaki hâle döner.
    private func scheduleRefresh() {
        guard loaded else { return }
        startFetch()
    }

    /// Uygulama öne geldi: görünüm ve profil sessizce yenilenir (yükleniyor ekranı yok). Başka cihazda değişen ad ya da
    /// fotoğraf böyle gelir.
    private func refreshInForeground() {
        guard store.mode == .live, auth.isSignedIn, loaded, pendingOperations == 0 else { return }
        startFetch()
        let profile = profile
        Task { await profile.load() }
    }

    /// Cihazın saat dilimi ve dili profildekinden farklıysa yazılır (hatırlatmalar bu saatle ve bu dille gönderilir);
    /// ülke profilde yoksa App Store ülkesinden yazılır (sunucu varsayılan para birimini ülkeden seçer).
    private func syncDeviceProfile() {
        var change = ProfileChange()
        let zone = TimeZone.current.identifier
        if store.profile.timeZone != zone { change.timeZone = zone }
        if store.profile.locale != L10n.bcp47 { change.locale = L10n.bcp47 }
        let needsCountry = store.profile.country.isEmpty
        guard needsCountry || change != ProfileChange() else { return }
        let store = store
        Task {
            var change = change
            if needsCountry { change.country = await AppCountry.detect() }
            try? await store.updateProfile(change)
        }
    }

    // MARK: - Yeniden deneme

    /// Bekleyen işlemi uyutur; süre dolunca, bağlantı gelince ya da "Tekrar dene"de uyanır.
    private func waitForRetry() async {
        let delay = Self.backoff[min(retryAttempt, Self.backoff.count - 1)]
        retryAttempt += 1
        await withCheckedContinuation { continuation in
            retryWaiter = continuation
            retryTask?.cancel()
            retryTask = Task { [weak self] in
                try? await Task.sleep(for: delay)
                guard !Task.isCancelled else { return }
                self?.wakeRetryWaiter()
            }
        }
    }

    private func wakeRetryWaiter() {
        guard let waiter = retryWaiter else { return }
        retryWaiter = nil
        retryTask?.cancel()
        retryTask = nil
        waiter.resume()
    }

    /// İlk yükleme başarısız: artan aralıklarla yeniden yüklenir.
    private func scheduleRetry() {
        retryTask?.cancel()
        let delay = Self.backoff[min(retryAttempt, Self.backoff.count - 1)]
        retryAttempt += 1
        retryTask = Task { [weak self] in
            try? await Task.sleep(for: delay)
            guard !Task.isCancelled else { return }
            self?.retryNow(userInitiated: false)
        }
    }

    private func retryNow(userInitiated: Bool) {
        guard store.mode == .live, auth.isSignedIn, status != .idle else { return }
        if retryWaiter != nil {
            if userInitiated { isRetrying = true }
            wakeRetryWaiter()
        } else if !loaded {
            retryTask?.cancel()
            retryTask = nil
            guard fetchTask == nil, status != .loading else { return }
            if userInitiated { isRetrying = true }
            startFetch()
        } else if userInitiated, !connectivity.isOnline {
            probe()
        }
    }

    /// Yol bilgisi "bağlantı yok" derken sunucuya kısa bir istek; yanıt gelirse bağlı sayılır.
    private func probe() {
        guard !isRetrying else { return }
        isRetrying = true
        Task {
            do {
                try await api.ping()
                connectivity.markReachable()
            } catch {
                Self.log.notice("sunucu yoklaması başarısız: \(String(describing: error), privacy: .public)")
            }
            isRetrying = false
        }
    }

    private func observeConnectivity() {
        withObservationTracking {
            _ = connectivity.isOnline
        } onChange: { [weak self] in
            Task { @MainActor [weak self] in
                guard let self else { return }
                if self.connectivity.isOnline, self.status == .loadFailed || self.status == .offline {
                    self.retryAttempt = 0
                    self.retryNow(userInitiated: false)
                }
                self.observeConnectivity()
            }
        }
    }

    /// Bekleyen işleri durdurur; uçan isteklerin sonucu kuşak değiştiği için yok sayılır, bekleyen işlem hata verir.
    private func stopWork() {
        retryTask?.cancel()
        retryTask = nil
        fetchTask?.cancel()
        fetchTask = nil
        retryAttempt = 0
        isRetrying = false
        wakeRetryWaiter()
    }

    // MARK: - Hata türleri

    private enum Failure {
        /// Ağ ya da geçici sunucu hatası (5xx, 429, INTERNAL): aynı iş yeniden denenir.
        case transient(Problem)
        /// Sunucu isteği reddetti ve hiçbir şey yazmadı: INVALID_INPUT, NOT_FOUND, GRAPHQL_VALIDATION_FAILED
        /// (eksik alan, yanlış tür, bilinmeyen enum) ya da başka bir 4xx.
        case rejected
        /// Oturum yenilenemedi.
        case signedOut
    }

    private static func classify(_ error: any Error) -> Failure {
        guard let error = error as? APIError else { return .transient(.serverUnreachable) }
        switch error {
        case .network(let code):
            switch code {
            case .notConnectedToInternet, .networkConnectionLost, .dataNotAllowed, .internationalRoamingOff:
                return .transient(.noInternet)
            default:
                return .transient(.serverUnreachable)
            }
        case .signedOut:
            return .signedOut
        case .server(let code, let status):
            if status == 401 || code == "UNAUTHENTICATED" { return .signedOut }
            if status == 408 || status == 429 || status >= 500 || code == "INTERNAL" { return .transient(.serverUnreachable) }
            return .rejected
        case .cancelled, .invalidResponse, .notConfigured, .signInFailed:
            return .transient(.serverUnreachable)
        }
    }
}

/// iOS'tan arka planda kısa çalışma süresi; iş bitince ya da süre dolunca kapanır.
private final class BackgroundAssertion {
    private var id: UIBackgroundTaskIdentifier = .invalid

    init(name: String) {
        id = UIApplication.shared.beginBackgroundTask(withName: name) { [weak self] in self?.end() }
    }

    func end() {
        guard id != .invalid else { return }
        UIApplication.shared.endBackgroundTask(id)
        id = .invalid
    }
}
