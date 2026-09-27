import SwiftUI

/// Oturumu açık açılış (gerçek veri): ilk açılıştaki animasyonun başı oynar, üç katman düşüp istiflenir ve işaret
/// logoya dönüşür (1,75 sn); veri bu sırada sunucudan yüklenir. Animasyon bitince `onFinished` çağrılır. Veri o ana
/// kadar geldiyse RootView uygulamaya geçer; gelmediyse logo ortada kalır, bir süre sonra altında gösterge belirir.
/// Girişten hemen sonraki yüklemede (`animated: false`) logo hazır başlar, animasyon yeniden oynamaz.
/// Ekrana dokunmak animasyonu son kareye atlatır.
struct LaunchSplashView: View {
    var animated: Bool
    var onFinished: () -> Void

    @Environment(\.accessibilityReduceMotion) private var reduceMotion
    /// `LaunchLockup` fazı: 1–3 katmanlar, 4 logo.
    @State private var phase: Int
    @State private var finished = false
    @State private var showsProgress = false
    @State private var timers: [Task<Void, Never>] = []

    init(animated: Bool = true, onFinished: @escaping () -> Void = {}) {
        self.animated = animated
        self.onFinished = onFinished
        _phase = State(initialValue: animated ? 0 : 4)
    }

    var body: some View {
        GeometryReader { geo in
            ZStack(alignment: .topLeading) {
                Color.ybBg.ignoresSafeArea()
                LaunchLockup(phase: phase, size: geo.size)
                // Veri animasyondan sonra da gelmediyse logonun altında belirir.
                ProgressView()
                    .tint(.ybTextSecondary)
                    .position(x: geo.size.width / 2, y: geo.size.height / 2 + 72)
                    .opacity(showsProgress ? 1 : 0)
                    .animation(.easeOut(duration: 0.3), value: showsProgress)
            }
            .contentShape(Rectangle())
            .onTapGesture(perform: finish)
        }
        .accessibilityElement(children: .ignore)
        .accessibilityLabel(.appBrandName)
        .accessibilityValue(Text(.launchLoadingAccessibilityLabel))
        .onAppear(perform: play)
        .onDisappear { timers.forEach { $0.cancel() } }
    }

    // MARK: Zaman çizelgesi (LaunchView ile aynı)

    private func play() {
        guard timers.isEmpty else { return }
        guard animated, !reduceMotion else {
            phase = 4
            finish()
            schedule(800) { showsProgress = true }
            return
        }
        schedule(200) { phase = 1 }
        schedule(380) { phase = 2 }
        schedule(560) { phase = 3 }
        schedule(1250) { phase = 4 }
        // Yazı 1250 ms'de belirmeye başlar (0,14 sn gecikme + 0,36 sn): 1750 ms'de logo tamamdır.
        schedule(1750) { finish() }
        schedule(2550) { showsProgress = true }
    }

    private func finish() {
        guard !finished else { return }
        finished = true
        if phase < 4 { withAnimation(.easeOut(duration: 0.2)) { phase = 4 } }
        onFinished()
    }

    private func schedule(_ ms: Int, _ action: @escaping @MainActor () -> Void) {
        let task = Task { @MainActor in
            try? await Task.sleep(for: .milliseconds(ms))
            guard !Task.isCancelled else { return }
            action()
        }
        timers.append(task)
    }
}

#Preview("Açılış") {
    LaunchSplashView()
}

#Preview("Girişten sonra") {
    LaunchSplashView(animated: false)
}
