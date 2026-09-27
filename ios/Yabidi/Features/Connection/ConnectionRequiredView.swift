import SwiftUI
import UIKit

/// Bağlantı gerekli: internet yokken, ilk yükleme başarısızken ya da bekleyen değişiklikler gönderilemezken uygulamanın
/// tamamını kapatır. Veri yalnızca sunucuda olduğu için bağlantısız kullanım yoktur; bekleyen değişiklikler bellekte
/// korunur ve bağlantı gelince kendiliğinden gönderilir. Kilit ekranı kalıbı: üstte ileti, altta tam genişlik düğme.
struct ConnectionRequiredView: View {
    let sync: FinanceSync
    let connectivity: Connectivity

    private var noInternet: Bool { !connectivity.isOnline || sync.problem == .noInternet }

    var body: some View {
        ZStack {
            Color.ybBg.ignoresSafeArea()
            VStack(spacing: 14) {
                Image(systemName: "wifi.slash")
                    .font(.system(size: 26, weight: .semibold))
                    .foregroundStyle(.ybTextSecondary)
                    .frame(width: 64, height: 64)
                    .background(.ybSurface2, in: Circle())
                    .accessibilityHidden(true)
                Text(noInternet ? String(localized: .connectionNoInternetTitle) : String(localized: .connectionServerUnreachableTitle))
                    .font(.ybTitle2)
                    .foregroundStyle(.ybText)
                    .multilineTextAlignment(.center)
                    .accessibilityAddTraits(.isHeader)
                Text(.connectionMessage)
                    .font(.subheadline)
                    .foregroundStyle(.ybTextSecondary)
                    .multilineTextAlignment(.center)
                Spacer()
            }
            .padding(.top, 96)
            .padding(.horizontal, YBSpace.s4)

            VStack {
                Spacer()
                Button(action: sync.retry) {
                    Text(.commonRetry)
                        .opacity(sync.isRetrying ? 0 : 1)
                        .overlay {
                            if sync.isRetrying { ProgressView().tint(.ybOnPrimary) }
                        }
                }
                .buttonStyle(.yb(.primary, size: .block))
                .allowsHitTesting(!sync.isRetrying)
                .accessibilityLabel(sync.isRetrying ? Text(.connectionRetrying) : Text(.commonRetry))
            }
            .padding(.horizontal, YBSpace.s4)
            .padding(.bottom, YBSpace.s2)
        }
        .contentShape(Rectangle())
        .accessibilityAddTraits(.isModal)
    }
}

extension View {
    /// `overlay`'i her şeyin (sayfalar, tam ekranlar, onay sayfaları) üstünde ayrı bir pencerede gösterir. Alttaki
    /// ekranlara dokunulamaz ve klavye kapanır; ekranlar ve yarım kalan girişler olduğu gibi korunur.
    func ybTopWindow<Overlay: View>(isPresented: Bool, colorScheme: ColorScheme?,
                                    @ViewBuilder overlay: () -> Overlay) -> some View {
        background {
            TopWindowAnchor(overlay: isPresented ? AnyView(overlay()) : nil, colorScheme: colorScheme)
                .frame(width: 0, height: 0)
                .accessibilityHidden(true)
        }
    }
}

/// Üst pencereyi bağlı olduğu sahnede açıp kapatan görünmez UIKit görünümü.
private struct TopWindowAnchor: UIViewRepresentable {
    let overlay: AnyView?
    let colorScheme: ColorScheme?

    func makeUIView(context: Context) -> TopWindowAnchorView { TopWindowAnchorView() }

    func updateUIView(_ view: TopWindowAnchorView, context: Context) {
        view.update(overlay: overlay, style: colorScheme.map { UIUserInterfaceStyle($0) } ?? .unspecified)
    }

    static func dismantleUIView(_ view: TopWindowAnchorView, coordinator: ()) {
        view.update(overlay: nil, style: .unspecified)
    }
}

private final class TopWindowAnchorView: UIView {
    private var overlayWindow: UIWindow?
    private var host: UIHostingController<AnyView>?
    private var overlay: AnyView?
    private var style: UIUserInterfaceStyle = .unspecified

    func update(overlay: AnyView?, style: UIUserInterfaceStyle) {
        self.overlay = overlay
        self.style = style
        apply()
    }

    override func didMoveToWindow() {
        super.didMoveToWindow()
        apply()
    }

    private func apply() {
        guard let overlay else { return hide() }
        if let overlayWindow, let host {
            host.rootView = overlay
            overlayWindow.overrideUserInterfaceStyle = style
            return
        }
        // Görünüm henüz bir pencerede değilse `didMoveToWindow`'da yeniden denenir.
        guard let mainWindow = window, let scene = mainWindow.windowScene else { return }
        // Açık klavye kapanır; alttaki alanlara yazılamaz.
        mainWindow.endEditing(true)
        let host = UIHostingController(rootView: overlay)
        host.view.backgroundColor = .clear
        host.view.accessibilityViewIsModal = true
        let overlayWindow = UIWindow(windowScene: scene)
        overlayWindow.windowLevel = .alert + 1
        overlayWindow.overrideUserInterfaceStyle = style
        overlayWindow.rootViewController = host
        overlayWindow.alpha = 0
        overlayWindow.makeKeyAndVisible()
        UIView.animate(withDuration: 0.2) { overlayWindow.alpha = 1 }
        UIAccessibility.post(notification: .screenChanged, argument: host.view)
        self.host = host
        self.overlayWindow = overlayWindow
    }

    private func hide() {
        guard let overlayWindow else { return }
        self.overlayWindow = nil
        host = nil
        let mainWindow = window
        UIView.animate(withDuration: 0.2) {
            overlayWindow.alpha = 0
        } completion: { _ in
            overlayWindow.isHidden = true
            mainWindow?.makeKey()
        }
    }
}

#Preview {
    let store = AppStore(mode: .demo)
    let connectivity = Connectivity()
    ConnectionRequiredView(sync: FinanceSync(store: store, connectivity: connectivity), connectivity: connectivity)
}
