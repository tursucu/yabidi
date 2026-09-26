import SwiftUI

/// Girişten sonra veri sunucudan yüklenirken: işaret ve dönen gösterge (gerçek mod).
struct LoadingView: View {
    var body: some View {
        ZStack {
            Color.ybBg.ignoresSafeArea()
            VStack(spacing: YBSpace.s6) {
                YBMark(size: 56)
                ProgressView()
                    .tint(.ybTextSecondary)
            }
        }
        .accessibilityElement(children: .ignore)
        .accessibilityLabel("Verilerin yükleniyor")
    }
}

#Preview {
    LoadingView()
}
