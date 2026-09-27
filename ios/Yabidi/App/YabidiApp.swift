import SwiftUI
import UIKit

@main
struct YabidiApp: App {
    @UIApplicationDelegateAdaptor(AppDelegate.self) private var appDelegate
    @State private var store: AppStore
    @State private var router = Router()
    @State private var connectivity: Connectivity
    @State private var sync: FinanceSync
    /// Kişinin profili (ad, e-posta, fotoğraf); yalnızca bellekte, `FinanceSync` yükler.
    @State private var profile: ProfileService

    init() {
        // Büyük başlık: SF Pro Rounded 34 / bold (large-title tokenı).
        let base = UIFont.systemFont(ofSize: 34, weight: .bold)
        if let rounded = base.fontDescriptor.withDesign(.rounded) {
            UINavigationBar.appearance().largeTitleTextAttributes = [.font: UIFont(descriptor: rounded, size: 34)]
        }
        if ProcessInfo.processInfo.arguments.contains("-ybResetSession") {
            UserDefaults.standard.set(SessionState.signedOut.rawValue, forKey: "yb.session")
        }
        let store = AppStore()
        #if DEBUG
        // Ekran görüntüleri ve tasarım incelemesi: örnek veride ücretsiz planın kilitleri (`-ybDemoPlan free`: hedef sınırı
        // dolu, birden çok borcun planı Premium'da). Varsayılan örnek görünüm her özelliği gösterir.
        if store.mode == .demo, UserDefaults.standard.string(forKey: "ybDemoPlan") == "free" {
            store.replaceViewForPreview { $0 = $0.lockedForFreePlan() }
        }
        #endif
        let connectivity = Connectivity()
        let profile = ProfileService(mode: store.mode)
        _store = State(initialValue: store)
        _connectivity = State(initialValue: connectivity)
        _profile = State(initialValue: profile)
        _sync = State(initialValue: FinanceSync(store: store, connectivity: connectivity, profile: profile))
        // Finans verisi telefonda tutulmaz: önceki sürümün dosyası silinir.
        if store.mode == .live { LegacyLocalData.erase() }
        WidgetTokenService.shared.start()
        // Abonelik: App Store işlem dinleyicisi açılışta kurulur (StoreKit bekleyen işlemleri hemen verir).
        SubscriptionService.shared.start(store: store)
    }

    var body: some Scene {
        WindowGroup {
            #if DEBUG
            if WidgetGalleryView.isRequested {
                WidgetGalleryView()
            } else {
                RootView()
                    .environment(store)
                    .environment(router)
                    .environment(sync)
                    .environment(connectivity)
                    .environment(profile)
            }
            #else
            RootView()
                .environment(store)
                .environment(router)
                .environment(sync)
                .environment(connectivity)
                .environment(profile)
            #endif
        }
    }
}

/// SwiftUI yaşam döngüsünde karşılığı olmayan UIKit olayları: bildirim temsilcisi (uygulamayı açan dokunuş dahil,
/// açılış bitmeden bağlanmalı) ve APNs cihaz token'ı. İş `PushService`'tedir; örnek veride hiçbir şey yapılmaz.
final class AppDelegate: NSObject, UIApplicationDelegate {
    func application(_ application: UIApplication,
                     didFinishLaunchingWithOptions launchOptions: [UIApplication.LaunchOptionsKey: Any]? = nil) -> Bool {
        PushService.shared.configure()
        return true
    }

    func application(_ application: UIApplication, didRegisterForRemoteNotificationsWithDeviceToken deviceToken: Data) {
        PushService.shared.didRegister(deviceToken: deviceToken)
    }

    func application(_ application: UIApplication, didFailToRegisterForRemoteNotificationsWithError error: any Error) {
        PushService.shared.didFailToRegister(error)
    }
}
