import SwiftUI
import UIKit

@main
struct YabidiApp: App {
    @State private var store = AppStore()
    @State private var router = Router()

    init() {
        // Büyük başlık: SF Pro Rounded 34 / bold (large-title tokenı).
        let base = UIFont.systemFont(ofSize: 34, weight: .bold)
        if let rounded = base.fontDescriptor.withDesign(.rounded) {
            UINavigationBar.appearance().largeTitleTextAttributes = [.font: UIFont(descriptor: rounded, size: 34)]
        }
        if ProcessInfo.processInfo.arguments.contains("-ybResetSession") {
            UserDefaults.standard.set(SessionState.signedOut.rawValue, forKey: "yb.session")
        }
    }

    var body: some Scene {
        WindowGroup {
            RootView()
                .environment(store)
                .environment(router)
        }
    }
}
