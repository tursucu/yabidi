import SwiftUI

/// Henüz yazılmamış ekranlar için geçici yer tutucu.
struct PlaceholderScreen: View {
    let title: String
    var body: some View {
        YBEmptyState(systemImage: "hammer", title: title, message: "Bu ekran hazırlanıyor.")
            .frame(maxWidth: .infinity, maxHeight: .infinity)
            .background(Color.ybBg.ignoresSafeArea())
            .navigationTitle(title)
    }
}
