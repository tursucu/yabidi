import SwiftUI

/// `YbOnbNotify`: bildirim izni ön ekranı (`PermissionPrimer`). "Bildirimlere izin ver" sistem iznini ister; gerçek
/// veride izin verilirse cihaz APNs'e ve hesaba kaydedilir (`PushService`), hatırlatmalar sunucudan gelir. Sonra kurulum
/// biter. "Şimdi değil" istemi hiç göstermeden bitirir; izin sonra Ayarlar'dan verilebilir.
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
                Text(.onboardingNotifyTitle)
                    .font(.ybTitle1)
                    .foregroundStyle(.ybText)
                    .accessibilityAddTraits(.isHeader)
                Text(.onboardingNotifyMessage)
                    .font(.body)
                    .foregroundStyle(.ybTextSecondary)
            }
            .multilineTextAlignment(.center)
            .frame(maxWidth: .infinity)

            VStack(alignment: .leading, spacing: YBSpace.s3) {
                YBBenefitRow(systemImage: "calendar", text: Text(.onboardingNotifyBenefitDueDate))
                YBBenefitRow(systemImage: "exclamationmark.triangle", text: Text(.onboardingNotifyBenefitBudget))
                YBBenefitRow(systemImage: "doc.text", text: Text(.onboardingNotifyBenefitStatement))
            }
            .padding(.top, YBSpace.s1)
        } dock: {
            Button(action: requestPermission) {
                HStack(spacing: YBSpace.s2) {
                    if requesting {
                        ProgressView().tint(.ybOnPrimary)
                        Text(.onboardingNotifyWaiting)
                    } else {
                        Text(.onboardingNotifyAllow)
                    }
                }
            }
            .buttonStyle(.yb(.primary, size: .block))
            .allowsHitTesting(!requesting)

            Button(.commonNotNow, action: onFinish)
                .buttonStyle(.yb(.text))
                .disabled(requesting)

            Text(.onboardingNotifyFootnote)
                .font(.footnote)
                .foregroundStyle(.ybTextSecondary)
                .multilineTextAlignment(.center)
        }
    }

    /// Sistem izin penceresi; sonuç ne olursa olsun kurulum biter. İzin verilirse (gerçek veride) cihaz kaydı başlar.
    private func requestPermission() {
        guard !requesting else { return }
        requesting = true
        Task {
            await PushService.shared.requestAuthorization()
            requesting = false
            onFinish()
        }
    }
}

#Preview {
    OnbNotifyStep(onFinish: {})
        .background(Color.ybBg)
}
