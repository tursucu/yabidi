import SwiftUI
import LocalAuthentication

/// `YbLock`: Face ID kilidi, tutarlar gizli.
struct LockView: View {
    var onUnlock: () -> Void
    @State private var failed = false

    var body: some View {
        ZStack {
            Color.ybBg.ignoresSafeArea()
            VStack(spacing: 14) {
                YBMark(size: 56)
                Text(.lockTitle).font(.ybTitle2).foregroundStyle(.ybText)
                Text(.lockMessage)
                    .font(.subheadline).foregroundStyle(.ybTextSecondary).multilineTextAlignment(.center)
                Image(systemName: "faceid")
                    .font(.system(size: 40, weight: .regular))
                    .foregroundStyle(.ybPrimary)
                    .frame(width: 88, height: 88)
                    .background(.ybPrimarySoft, in: Circle())
                    .padding(.top, 28)
                if failed {
                    Label(.lockFaceIDFailed, systemImage: "exclamationmark.circle.fill")
                        .font(.footnote).foregroundStyle(.ybNegative).multilineTextAlignment(.center)
                }
                Spacer()
            }
            .padding(.top, 96)
            .padding(.horizontal, YBSpace.s4)

            VStack(spacing: 6) {
                Spacer()
                Button(.lockUnlockWithFaceID) { authenticate(.deviceOwnerAuthenticationWithBiometrics) }
                    .buttonStyle(.yb(.primary, size: .block))
                Button(.lockUnlockWithPasscode) { authenticate(.deviceOwnerAuthentication) }
                    .buttonStyle(.yb(.text))
            }
            .padding(.horizontal, YBSpace.s4)
            .padding(.bottom, YBSpace.s2)
        }
        .task { authenticate(.deviceOwnerAuthenticationWithBiometrics) }
    }

    private func authenticate(_ policy: LAPolicy) {
        let context = LAContext()
        var error: NSError?
        guard context.canEvaluatePolicy(policy, error: &error) else {
            // Simülatörde biyometri yoksa doğrudan aç (prototip).
            onUnlock()
            return
        }
        context.evaluatePolicy(policy, localizedReason: String(localized: .lockAuthReason)) { success, _ in
            Task { @MainActor in
                if success { onUnlock() } else { failed = true }
            }
        }
    }
}
