import SwiftUI

/// `YbPaidOff` kalıbı: genişleyen iki halka (konfeti yok), `title-1` başlık, kısa açıklama, özet kartı ve altta
/// birincil + metin buton. Açılışta bir kez `.success` haptiği; başlık VoiceOver'a duyurulur.
struct PlanCelebrationScaffold<Stats: View>: View {
    let symbol: String
    let title: String
    let message: String
    let primaryTitle: LocalizedStringResource
    let primaryAction: () -> Void
    let secondaryTitle: LocalizedStringResource
    let secondaryAction: () -> Void
    @ViewBuilder var stats: Stats

    @State private var appeared = false

    var body: some View {
        ScrollView {
            VStack(spacing: YBSpace.s4) {
                VStack(spacing: YBSpace.s3) {
                    CelebrationBurst(systemImage: symbol)
                        .scaleEffect(1.25)
                        .frame(width: 140, height: 140)
                    Text(title)
                        .font(.ybTitle1)
                        .foregroundStyle(.ybText)
                        .multilineTextAlignment(.center)
                        .accessibilityAddTraits(.isHeader)
                    Text(message)
                        .font(.body)
                        .foregroundStyle(.ybTextSecondary)
                        .multilineTextAlignment(.center)
                        .fixedSize(horizontal: false, vertical: true)
                }
                .frame(maxWidth: .infinity)
                .padding(.top, YBSpace.s8)
                .padding(.horizontal, YBSpace.s4)
                .padding(.bottom, YBSpace.s4)

                stats
            }
            .padding(.horizontal, YBSpace.s4)
            .padding(.top, YBSpace.s10)
            .padding(.bottom, YBSpace.s4)
        }
        .scrollBounceBehavior(.basedOnSize)
        .background(Color.ybBg.ignoresSafeArea())
        .safeAreaInset(edge: .bottom) {
            VStack(spacing: 6) {
                Button(primaryTitle, action: primaryAction)
                    .buttonStyle(.yb(.primary, size: .block))
                Button(secondaryTitle, action: secondaryAction)
                    .buttonStyle(.yb(.text))
            }
            .padding(.horizontal, YBSpace.s4)
            .padding(.top, YBSpace.s2)
            .padding(.bottom, YBSpace.s2)
            .background(Color.ybBg)
        }
        .sensoryFeedback(.success, trigger: appeared)
        .onAppear {
            guard !appeared else { return }
            appeared = true
            UIAccessibility.post(notification: .announcement, argument: title)
        }
    }
}

/// Kapanan / toplam göstergesi: eşit parçalı 6 pt çubuk (`positive` dolu, `surface-2` boş).
struct PlanProgressSegments: View {
    let done: Int
    let total: Int

    var body: some View {
        HStack(spacing: YBSpace.s1) {
            ForEach(0..<max(total, 1), id: \.self) { index in
                Capsule()
                    .fill(index < done ? Color.ybPositive : Color.ybSurface2)
                    .frame(height: 6)
            }
        }
        .accessibilityHidden(true)
    }
}
