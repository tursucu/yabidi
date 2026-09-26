import SwiftUI
import UserNotifications

/// `YbOnbNotify`: bildirim izni ön ekranı. "Bildirimlere izin ver" sistem iznini ister, sonra kurulum biter;
/// "Şimdi değil" doğrudan bitirir.
struct OnbNotifyStep: View {
    var onFinish: () -> Void

    @State private var requesting = false

    var body: some View {
        OnbStepPage(spacing: YBSpace.s6, topPadding: YBSpace.s6) {
            VStack(spacing: YBSpace.s4) {
                Image(systemName: "bell")
                    .font(.system(size: 36, weight: .semibold))
                    .foregroundStyle(.ybPrimary)
                    .frame(width: 88, height: 88)
                    .background(.ybPrimarySoft, in: Circle())
                    .accessibilityHidden(true)
                Text("Ödemeleri kaçırma")
                    .font(.ybTitle1)
                    .foregroundStyle(.ybText)
                    .accessibilityAddTraits(.isHeader)
                Text("Sadece önemli anlarda haber veririm.")
                    .font(.body)
                    .foregroundStyle(.ybTextSecondary)
            }
            .multilineTextAlignment(.center)
            .frame(maxWidth: .infinity)

            VStack(alignment: .leading, spacing: YBSpace.s3) {
                benefit("calendar", Text("Son ödeme gününden 3 gün önce hatırlatma"))
                benefit("exclamationmark.triangle", Text("Bütçe %80’e gelince kısa bir not"))
                benefit("doc.text", Text("Ekstre kesildiğinde özet"))
            }
            .padding(.top, YBSpace.s1)
        } dock: {
            Button(action: requestPermission) {
                HStack(spacing: YBSpace.s2) {
                    if requesting {
                        ProgressView().tint(.ybOnPrimary)
                        Text("İzin bekleniyor")
                    } else {
                        Text("Bildirimlere izin ver")
                    }
                }
            }
            .buttonStyle(.yb(.primary, size: .block))
            .allowsHitTesting(!requesting)

            Button("Şimdi değil", action: onFinish)
                .buttonStyle(.yb(.text))
                .disabled(requesting)

            Text("Ayarlar’dan istediğin zaman değiştirebilirsin.")
                .font(.footnote)
                .foregroundStyle(.ybTextSecondary)
                .multilineTextAlignment(.center)
        }
    }

    private func benefit(_ symbol: String, _ text: Text) -> some View {
        HStack(alignment: .top, spacing: YBSpace.s3) {
            IconTile(systemImage: symbol, primary: true, size: 32)
            text
                .font(.subheadline)
                .foregroundStyle(.ybText)
                .padding(.top, 6)
                .frame(maxWidth: .infinity, alignment: .leading)
        }
        .accessibilityElement(children: .combine)
    }

    /// Sistem izin penceresi; sonuç ne olursa olsun kurulum biter.
    private func requestPermission() {
        guard !requesting else { return }
        requesting = true
        Task {
            _ = try? await UNUserNotificationCenter.current().requestAuthorization(options: [.alert, .badge, .sound])
            requesting = false
            onFinish()
        }
    }
}

#Preview {
    OnbNotifyStep(onFinish: {})
        .background(Color.ybBg)
}
