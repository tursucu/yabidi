import Foundation
import Observation
import UIKit
import os

/// Veri yalnızca sunucuda (docs/decisions/data-on-server.md). Girişten sonra `finance` yüklenir ve eşitlemenin tabanı olur.
/// AppStore'daki her değişiklikten ~300 ms sonra bellek tabanla karşılaştırılır (`FinanceDiff`) ve en çok 200 kayıtlık
/// partiler sırayla `syncFinance`'e gider. Aynı anda tek parti uçar; başarılı parti tabana yalnızca gönderileni yazar,
/// uçuş sırasında gelen değişiklikler sonraki karşılaştırmada çıkar.
/// - Ağ ya da geçici sunucu hatası: bekleyen değişiklikler bellekte kalır; 1, 2, 5, 10 sn arayla ve bağlantı gelince
///   hemen yeniden denenir. Mutasyon idempotent olduğu için aynı değişiklikler tekrar gidebilir.
/// - Sunucu reddi (INVALID_INPUT, TOO_MANY_CHANGES…): bellek sunucudaki hâle döner, ekranda "Değişiklik kaydedilemedi".
/// - Oturum yenilenemezse çıkış yapılır; RootView açılış ekranına döner.
@Observable
final class FinanceSync {
    enum Status: Equatable {
        /// Oturum yok ya da yükleme başlamadı.
        case idle
        /// İlk yükleme sürüyor (yükleniyor ekranı).
        case loading
        /// İlk yükleme başarısız; bağlantı ekranı görünür, yeniden denenir.
        case loadFailed
        /// Bellek sunucuyla aynı.
        case synced
        /// Değişiklikler gönderiliyor.
        case syncing
        /// Bekleyen değişiklikler gönderilemiyor; yeniden denenir.
        case offline
    }

    /// Son bağlantı hatasının türü (bağlantı ekranının başlığı).
    enum Problem: Equatable {
        case noInternet
        case serverUnreachable
    }

    private(set) var status: Status = .idle
    /// Bellekte sunucuya henüz ulaşmamış değişiklik var.
    private(set) var hasPendingChanges = false
    private(set) var problem: Problem = .serverUnreachable
    /// Kullanıcının "Tekrar dene"si sürüyor.
    private(set) var isRetrying = false
    /// Yüklenen profilde kurulum yapılmamış ve hiç hesap yok: kurulum açılır. Kurulum bitince kapanır.
    private(set) var needsOnboarding = false
    /// Sunucu bir değişikliği reddettikçe artar; ekran "Değişiklik kaydedilemedi" bandını gösterir.
    private(set) var rejectionCount = 0

    @ObservationIgnored let store: AppStore
    @ObservationIgnored let connectivity: Connectivity

    /// Sunucuya en son ulaşan hâl; nil ise yüklenmedi.
    @ObservationIgnored private var baseline: FinanceState?
    /// Oturum kuşağı: yükleme ve çıkışta artar; eski isteklerin sonucu yok sayılır.
    @ObservationIgnored private var generation = 0
    @ObservationIgnored private var observationToken = 0
    @ObservationIgnored private var started = false
    @ObservationIgnored private var debounceTask: Task<Void, Never>?
    @ObservationIgnored private var flightTask: Task<Void, Never>?
    @ObservationIgnored private var fetchTask: Task<Void, Never>?
    @ObservationIgnored private var retryTask: Task<Void, Never>?
    @ObservationIgnored private var retryAttempt = 0
    /// Sunucu reddetti: eşitleme durur, bellek sunucudan yeniden yüklenir.
    @ObservationIgnored private var needsReload = false
    /// Hesap silinirken eşitleme durur (silinen hesaba yazılmasın).
    @ObservationIgnored private var paused = false

    private static let debounce: Duration = .milliseconds(300)
    private static let backoff: [Duration] = [.seconds(1), .seconds(2), .seconds(5), .seconds(10)]
    private static let log = Logger(subsystem: "com.yabidi.app", category: "sync")

    init(store: AppStore, connectivity: Connectivity) {
        self.store = store
        self.connectivity = connectivity
    }

    private var api: FinanceAPI { FinanceAPI(client: .shared) }
    private var auth: AuthService { .shared }

    /// Oturum açık mı (Keychain'deki oturum). Yalnızca gerçek modda sorulur.
    var isSignedIn: Bool { auth.isSignedIn }

    // MARK: - Açılış ve yükleme

    /// Gerçek mod açılışı: bağlantı izlenir; bağlantı gelince bekleyen iş hemen yeniden denenir.
    func start() {
        guard store.mode == .live, !started else { return }
        started = true
        connectivity.start()
        observeConnectivity()
    }

    /// Girişten ya da açılıştan sonra sunucudaki hâli yükler; bitene kadar yükleniyor ekranı görünür.
    func load() async {
        guard store.mode == .live, auth.isSignedIn else { return }
        stopWork()
        generation += 1
        baseline = nil
        needsReload = false
        paused = false
        hasPendingChanges = false
        needsOnboarding = false
        status = .loading
        await startFetch()?.value
    }

    /// Kurulum bitti: profilde işaretlenir (sunucuya gider), uygulama açılır.
    func finishOnboarding() {
        store.onboarded = true
        needsOnboarding = false
    }

    /// "Tekrar dene": bekleyen işi (yükleme, parti ya da bağlantı yoklaması) hemen dener.
    func retry() {
        retryNow(userInitiated: true)
    }

    /// Uygulama arka plana geçerken: bekleme süresi atlanır, bekleyen partiler hemen gönderilir; iOS'tan kısa süre istenir.
    func flushNow() {
        guard baseline != nil else { return }
        debounceTask?.cancel()
        debounceTask = nil
        pump()
        guard flightTask != nil else { return }
        let assertion = BackgroundAssertion(name: "yabidi.sync")
        Task {
            while let flight = flightTask { await flight.value }
            assertion.end()
        }
    }

    // MARK: - Oturum

    /// Oturum kapandı: eşitleme durur, taban ve durum sıfırlanır (bellek `AppStore.clearAll` ile boşalır).
    func reset() {
        stopWork()
        generation += 1
        baseline = nil
        needsReload = false
        paused = false
        status = .idle
        hasPendingChanges = false
        needsOnboarding = false
    }

    /// Çıkış: eşitleme durur, bellek boşalır, token'lar silinir ve sunucudaki oturum kapatılır. RootView açılış ekranına
    /// döner. Telefonda başka kopya olmadığı için gönderilemeyen değişiklik kalırsa kaybolur.
    func signOut() async {
        reset()
        store.clearAll()
        await auth.signOut()
    }

    /// Hesabı sunucuda siler. Önce eşitleme durur ve uçan parti beklenir. Başarısızlıkta hiçbir şey silinmemiş sayılır,
    /// eşitleme sürer ve hata fırlatılır. Başarıdan sonra çağıran `signOut()` yapar.
    func deleteMyAccount() async throws {
        paused = true
        debounceTask?.cancel()
        debounceTask = nil
        retryTask?.cancel()
        retryTask = nil
        while let flight = flightTask { await flight.value }
        do {
            guard try await api.deleteMyAccount() else { throw APIError.invalidResponse }
        } catch {
            Self.log.error("hesap silinemedi: \(String(describing: error), privacy: .public)")
            paused = false
            scheduleSync()
            throw error
        }
    }

    // MARK: - Yükleme

    /// `finance`'i çeker; aynı anda tek yükleme olur.
    @discardableResult
    private func startFetch() -> Task<Void, Never>? {
        if let fetchTask { return fetchTask }
        let generation = self.generation
        let task = Task {
            let result: Result<FinanceState, any Error>
            do {
                result = .success(try await api.finance())
            } catch {
                result = .failure(error)
            }
            finishFetch(result, generation: generation)
        }
        fetchTask = task
        return task
    }

    private func finishFetch(_ result: Result<FinanceState, any Error>, generation: Int) {
        guard generation == self.generation else { return }
        fetchTask = nil
        isRetrying = false
        let firstLoad = baseline == nil
        switch result {
        case .success(let state):
            connectivity.markReachable()
            store.apply(state)
            baseline = state
            needsReload = false
            retryAttempt = 0
            retryTask?.cancel()
            retryTask = nil
            if firstLoad { needsOnboarding = !store.onboarded && store.accounts.isEmpty }
            status = .synced
            hasPendingChanges = false
            startObserving()
            // Yükleme sonrası farklar (bu ayın net değeri) da gider.
            scheduleSync()
        case .failure(let error):
            Self.log.error("finans verisi yüklenemedi: \(String(describing: error), privacy: .public)")
            switch Self.classify(error) {
            case .signedOut:
                Task { await signOut() }
                return
            case .transient(let problem):
                self.problem = problem
            case .rejected:
                problem = .serverUnreachable
            }
            if firstLoad {
                status = .loadFailed
            } else {
                // Sunucu reddinden sonraki yeniden yükleme: bellek hâlâ sunucudan farklı.
                status = .offline
                hasPendingChanges = true
            }
            scheduleRetry()
        }
    }

    // MARK: - Eşitleme

    private func startObserving() {
        observationToken += 1
        observeStore(token: observationToken)
    }

    /// Sunucuya giden alanlardan biri değişince eşitleme planlanır; gözlem her değişiklikten sonra yeniden kurulur.
    private func observeStore(token: Int) {
        withObservationTracking {
            store.accessSyncedFields()
        } onChange: { [weak self] in
            Task { @MainActor [weak self] in
                guard let self, token == self.observationToken else { return }
                self.scheduleSync()
                self.observeStore(token: token)
            }
        }
    }

    private func scheduleSync() {
        debounceTask?.cancel()
        debounceTask = Task { [weak self] in
            try? await Task.sleep(for: Self.debounce)
            guard !Task.isCancelled else { return }
            self?.pump()
        }
    }

    /// Sıradaki partiyi gönderir. Parti uçuyorsa, yükleme sürüyorsa ya da eşitleme durduysa bir şey yapmaz; uçan parti
    /// bitince yeniden çağrılır.
    private func pump() {
        guard let baseline, flightTask == nil, fetchTask == nil, !needsReload, !paused else { return }
        guard let batch = FinanceDiff.batches(from: baseline, to: store.financeState).first else {
            hasPendingChanges = false
            status = .synced
            retryTask?.cancel()
            retryTask = nil
            retryAttempt = 0
            return
        }
        hasPendingChanges = true
        if status != .offline { status = .syncing }
        let generation = self.generation
        flightTask = Task {
            let result: Result<Void, any Error>
            do {
                try await api.sync(batch)
                result = .success(())
            } catch {
                result = .failure(error)
            }
            finishFlight(batch, result: result, generation: generation)
        }
    }

    private func finishFlight(_ batch: FinanceChanges, result: Result<Void, any Error>, generation: Int) {
        guard generation == self.generation else { return }
        flightTask = nil
        isRetrying = false
        switch result {
        case .success:
            connectivity.markReachable()
            baseline = baseline?.applying(batch)
            retryAttempt = 0
            retryTask?.cancel()
            retryTask = nil
            if status == .offline { status = .syncing }
            pump()
        case .failure(let error):
            switch Self.classify(error) {
            case .transient(let problem):
                Self.log.notice("parti gönderilemedi, yeniden denenecek: \(String(describing: error), privacy: .public)")
                self.problem = problem
                status = .offline
                scheduleRetry()
            case .rejected:
                Self.log.error("sunucu partiyi reddetti (\(batch.entityCount) kayıt): \(String(describing: error), privacy: .public)")
                rejectionCount += 1
                needsReload = true
                startFetch()
            case .signedOut:
                Task { await signOut() }
            }
        }
    }

    // MARK: - Yeniden deneme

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
        retryTask?.cancel()
        retryTask = nil
        guard store.mode == .live, auth.isSignedIn, status != .idle else { return }
        if baseline == nil || needsReload {
            guard fetchTask == nil, status != .loading else { return }
            if userInitiated { isRetrying = true }
            startFetch()
        } else if status == .offline || hasPendingChanges {
            guard flightTask == nil else { return }
            if userInitiated { isRetrying = true }
            pump()
            if flightTask == nil { isRetrying = false }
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

    /// Bekleyen işleri durdurur; uçan isteklerin sonucu kuşak değiştiği için yok sayılır.
    private func stopWork() {
        observationToken += 1
        debounceTask?.cancel()
        debounceTask = nil
        retryTask?.cancel()
        retryTask = nil
        flightTask?.cancel()
        flightTask = nil
        fetchTask?.cancel()
        fetchTask = nil
        retryAttempt = 0
        isRetrying = false
    }

    // MARK: - Hata türleri

    private enum Failure {
        /// Ağ ya da geçici sunucu hatası (5xx, 429, INTERNAL): aynı iş yeniden denenir.
        case transient(Problem)
        /// Sunucu isteği reddetti ve hiçbir şey yazmadı: INVALID_INPUT, TOO_MANY_CHANGES, GRAPHQL_VALIDATION_FAILED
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
