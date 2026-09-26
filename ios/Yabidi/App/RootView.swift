import SwiftUI

enum SessionState: String {
    case signedOut, onboarding, active
}

enum AppearancePreference: String, CaseIterable, Identifiable {
    case system, light, dark

    var id: String { rawValue }

    var title: String {
        switch self {
        case .system: "Sistem"
        case .light: "Açık"
        case .dark: "Koyu"
        }
    }

    var colorScheme: ColorScheme? {
        switch self {
        case .system: nil
        case .light: .light
        case .dark: .dark
        }
    }
}

/// Oturum akışı.
/// - Örnek veri: açılış animasyonu → kurulum → uygulama (`yb.session`); ağ yok.
/// - Gerçek veri: oturum yoksa açılış (Apple/Google ile giriş); oturum varsa sunucudan yükleme → kurulum (profilde
///   yapılmamış ve hiç hesap yoksa) → uygulama. Bağlantı yokken, ilk yükleme başarısızken ya da bekleyen değişiklikler
///   gönderilemezken `ConnectionRequiredView` her şeyin üstünde durur.
/// Face ID açıksa uygulama kilitle açılır.
struct RootView: View {
    @AppStorage("yb.session") private var sessionRaw = SessionState.signedOut.rawValue
    @AppStorage("yb.appearance") private var appearanceRaw = AppearancePreference.system.rawValue
    @AppStorage("yb.faceID") private var faceIDEnabled = false
    @Environment(\.scenePhase) private var scenePhase
    @Environment(AppStore.self) private var store
    @Environment(Router.self) private var router
    @Environment(FinanceSync.self) private var sync
    @Environment(Connectivity.self) private var connectivity
    @State private var locked = false
    @State private var backgroundedAt: Date?

    private enum Screen {
        case launch, loading, onboarding, main
    }

    private var session: SessionState { SessionState(rawValue: sessionRaw) ?? .signedOut }
    private var appearance: AppearancePreference { AppearancePreference(rawValue: appearanceRaw) ?? .system }
    private var isLive: Bool { store.mode == .live }
    /// Gerçek modda oturum açık mı. Örnek veride oturum servisine hiç dokunulmaz.
    private var signedIn: Bool { isLive && sync.isSignedIn }

    private var screen: Screen {
        guard isLive else {
            switch session {
            case .signedOut: return .launch
            case .onboarding: return .onboarding
            case .active: return .main
            }
        }
        guard sync.isSignedIn else { return .launch }
        switch sync.status {
        case .idle, .loading, .loadFailed: return .loading
        case .synced, .syncing, .offline: return sync.needsOnboarding ? .onboarding : .main
        }
    }

    /// Bağlantı ekranı: bağlantı yok, ilk yükleme başarısız ya da bekleyen değişiklikler gönderilemiyor.
    private var needsConnection: Bool {
        guard signedIn else { return false }
        return !connectivity.isOnline || sync.status == .loadFailed || (sync.status == .offline && sync.hasPendingChanges)
    }

    var body: some View {
        ZStack {
            switch screen {
            case .launch:
                LaunchView {
                    withAnimation(.smooth(duration: 0.35)) { sessionRaw = SessionState.onboarding.rawValue }
                }
                .transition(.opacity)
            case .loading:
                LoadingView()
                    .transition(.opacity)
            case .onboarding:
                OnboardingFlow(onFinish: finishOnboarding, onExit: isLive ? { Task { await sync.signOut() } } : nil)
                    .transition(.move(edge: .trailing))
            case .main:
                MainTabView()
                    .transition(.opacity)
                    .onAppear { locked = faceIDEnabled }
            }

            if locked && screen == .main {
                LockView { withAnimation(.easeOut(duration: 0.2)) { locked = false } }
                    .transition(.opacity)
                    .zIndex(2)
            }

            // Arka plana geçince gizlilik örtüsü (uygulama değiştiricide tutarlar görünmez).
            if scenePhase != .active && screen == .main {
                ZStack {
                    Color.ybBg.ignoresSafeArea()
                    YBMark(size: 56)
                }
                .zIndex(3)
            }
        }
        // Gerçek modda ekranlar ağdan gelen durumla değişir; geçiş burada canlandırılır.
        .modifier(ScreenAnimation(enabled: isLive, value: screen))
        .preferredColorScheme(appearance.colorScheme)
        .ybTopWindow(isPresented: needsConnection, colorScheme: appearance.colorScheme) {
            ConnectionRequiredView(sync: sync, connectivity: connectivity)
        }
        .task { await startLive() }
        .onChange(of: signedIn) { _, isSignedIn in
            if isSignedIn {
                Task { await sync.load() }
            } else {
                endLiveSession()
            }
        }
        .onChange(of: sync.rejectionCount) {
            router.showToast(String(localized: "Değişiklik kaydedilemedi"), systemImage: "exclamationmark.circle.fill")
        }
        .onChange(of: scenePhase) { _, phase in
            switch phase {
            case .background:
                // Bekleyen değişiklikler hemen gönderilir; telefonda saklanmadığı için kapanmadan önce denenir.
                if isLive { sync.flushNow() }
                backgroundedAt = Date()
            case .active:
                if faceIDEnabled, let at = backgroundedAt, Date().timeIntervalSince(at) > 300 { locked = true }
                backgroundedAt = nil
            default:
                break
            }
        }
    }

    /// Gerçek mod açılışı: bağlantı izlenir, oturum varsa veri sunucudan yüklenir.
    private func startLive() async {
        guard isLive else { return }
        sync.start()
        if ProcessInfo.processInfo.arguments.contains("-ybResetSession") { await sync.signOut() }
        if sync.isSignedIn && sync.status == .idle { await sync.load() }
    }

    private func finishOnboarding() {
        if isLive {
            sync.finishOnboarding()
        } else {
            withAnimation(.smooth(duration: 0.35)) { sessionRaw = SessionState.active.rawValue }
        }
    }

    /// Oturum kapandı (çıkış, hesap silme ya da yenilenemeyen oturum): bellek boşalır, gezinme başa döner.
    private func endLiveSession() {
        sync.reset()
        store.clearAll()
        locked = false
        let router = router
        // Sekme görünümü kalktıktan sonra; sonraki giriş Özet kökünden, açık sayfa olmadan başlar.
        Task {
            try? await Task.sleep(for: .milliseconds(600))
            router.reset()
        }
    }
}

/// Ekran değişimini yalnızca açıkken canlandırır; örnek veride geçişler eskisi gibi `withAnimation` ile olur.
private struct ScreenAnimation<Value: Equatable>: ViewModifier {
    let enabled: Bool
    let value: Value

    func body(content: Content) -> some View {
        if enabled {
            content.animation(.smooth(duration: 0.35), value: value)
        } else {
            content
        }
    }
}
