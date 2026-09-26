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

/// Oturum akışı: açılış animasyonu → kurulum → uygulama (Face ID açıksa kilit).
struct RootView: View {
    @AppStorage("yb.session") private var sessionRaw = SessionState.signedOut.rawValue
    @AppStorage("yb.appearance") private var appearanceRaw = AppearancePreference.system.rawValue
    @AppStorage("yb.faceID") private var faceIDEnabled = false
    @Environment(\.scenePhase) private var scenePhase
    @Environment(AppStore.self) private var store
    @State private var locked = false
    @State private var backgroundedAt: Date?

    private var session: SessionState { SessionState(rawValue: sessionRaw) ?? .signedOut }
    private var appearance: AppearancePreference { AppearancePreference(rawValue: appearanceRaw) ?? .system }

    var body: some View {
        ZStack {
            switch session {
            case .signedOut:
                LaunchView {
                    withAnimation(.smooth(duration: 0.35)) { sessionRaw = SessionState.onboarding.rawValue }
                }
                .transition(.opacity)
            case .onboarding:
                OnboardingFlow {
                    withAnimation(.smooth(duration: 0.35)) { sessionRaw = SessionState.active.rawValue }
                }
                .transition(.move(edge: .trailing))
            case .active:
                MainTabView()
                    .transition(.opacity)
                    .onAppear { locked = faceIDEnabled }
            }

            if locked && session == .active {
                LockView { withAnimation(.easeOut(duration: 0.2)) { locked = false } }
                    .transition(.opacity)
                    .zIndex(2)
            }

            // Arka plana geçince gizlilik örtüsü (uygulama değiştiricide tutarlar görünmez).
            if scenePhase != .active && session == .active {
                ZStack {
                    Color.ybBg.ignoresSafeArea()
                    YBMark(size: 56)
                }
                .zIndex(3)
            }
        }
        .preferredColorScheme(appearance.colorScheme)
        // Gerçek modda veriler telefonda kalıcıdır: her değişiklikten kısa süre sonra, arka plana geçerken hemen yazılır.
        .task { store.startAutosave() }
        .onChange(of: scenePhase) { _, phase in
            switch phase {
            case .background:
                store.saveNow()
                backgroundedAt = Date()
            case .active:
                if faceIDEnabled, let at = backgroundedAt, Date().timeIntervalSince(at) > 300 { locked = true }
                backgroundedAt = nil
            default:
                break
            }
        }
    }
}
