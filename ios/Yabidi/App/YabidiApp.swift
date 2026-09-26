import SwiftUI
import UIKit

@main
struct YabidiApp: App {
    @State private var store: AppStore
    @State private var router = Router()
    @State private var connectivity: Connectivity
    @State private var sync: FinanceSync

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
        let connectivity = Connectivity()
        _store = State(initialValue: store)
        _connectivity = State(initialValue: connectivity)
        _sync = State(initialValue: FinanceSync(store: store, connectivity: connectivity))
        // Finans verisi telefonda tutulmaz: önceki sürümün dosyası silinir.
        if store.mode == .live { LegacyLocalData.erase() }
    }

    var body: some Scene {
        WindowGroup {
            RootView()
                .environment(store)
                .environment(router)
                .environment(sync)
                .environment(connectivity)
        }
    }
}
