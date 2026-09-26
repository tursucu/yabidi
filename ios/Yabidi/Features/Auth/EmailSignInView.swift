import SwiftUI
import UIKit

/// E-postayla giriş (gerçek veri; docs/decisions/auth-and-notifications.md §1): adres → 6 haneli kod → oturum.
/// Şifre yoktur; aynı akış hem kayıt hem giriştir. Açılış ekranından sheet olarak açılır. Kod doğrulanınca oturum
/// Apple ve Google'daki gibi açılır; RootView açılış ekranını (ve bu sheet'i) kaldırıp telefon ya da yükleme adımına geçer.
struct EmailSignInView: View {
    @Environment(\.dismiss) private var dismiss

    @State private var email = ""
    @State private var sending = false
    @State private var fieldError: String?
    @State private var generalError: String?
    /// Bu sheet'te en son kod gönderilen adres; aynı adrese bekleme süresi dolmadan yeniden istenirse kod adımı açılır.
    @State private var lastSentTo: String?
    @State private var codeStep: CodeStep?
    @State private var failTick = 0

    /// Kod adımı: adres ve yeni kodun istenebileceği an.
    struct CodeStep: Hashable {
        let email: String
        let resendAt: Date
    }

    var body: some View {
        NavigationStack {
            OnbStepPage(spacing: YBSpace.s5, topPadding: YBSpace.s2) {
                OnbTitleBlock(title: Text("E-postanı yaz"),
                              message: Text("Adresine 6 haneli bir kod göndereceğiz. Şifre gerekmez; hesabın yoksa bu adresle açılır."))
                YBTextField(label: String(localized: "E-posta"), text: $email, placeholder: "ad@ornek.com", error: fieldError,
                            keyboard: .emailAddress)
                    .textContentType(.emailAddress)
                    .textInputAutocapitalization(.never)
                    .autocorrectionDisabled()
                    .submitLabel(.send)
                    .onSubmit(sendCode)
                if let generalError {
                    YBBanner(tone: .negative, text: generalError)
                }
            } dock: {
                Button(action: sendCode) {
                    Text("Kod gönder")
                        .opacity(sending ? 0 : 1)
                        .overlay {
                            if sending { ProgressView().tint(.ybOnPrimary) }
                        }
                }
                .buttonStyle(.yb(.primary, size: .block))
                .disabled(email.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty)
                .allowsHitTesting(!sending)
                .accessibilityLabel(sending ? Text("Kod gönderiliyor") : Text("Kod gönder"))
            }
            .background(Color.ybSurface.ignoresSafeArea())
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    Button("Vazgeç") { dismiss() }
                }
            }
            .navigationDestination(item: $codeStep) { step in
                CodeEntryView(channel: .email, destination: step.email, resendAt: step.resendAt) { code in
                    try await AuthService.shared.verifyEmailCode(email: step.email, code: code)
                } resend: {
                    try await AuthService.shared.startEmailSignIn(email: step.email)
                    lastSentTo = step.email
                }
                .background(Color.ybSurface.ignoresSafeArea())
            }
        }
        .tint(.ybPrimary)
        .ybSheet()
        .sensoryFeedback(.error, trigger: failTick)
        .onChange(of: email) {
            fieldError = nil
            generalError = nil
        }
    }

    // MARK: - Gönderim

    private func sendCode() {
        guard !sending else { return }
        guard let address = Self.normalized(email) else {
            fail(field: VerificationError.invalidEmail.errorDescription)
            return
        }
        sending = true
        fieldError = nil
        generalError = nil
        Task {
            do {
                try await AuthService.shared.startEmailSignIn(email: address)
                lastSentTo = address
                codeStep = CodeStep(email: address, resendAt: Date().addingTimeInterval(60))
            } catch VerificationError.tooManyRequests(let seconds) where lastSentTo == address {
                // Bu adrese az önce kod gitti ve hâlâ geçerli: kod adımı kalan bekleme süresiyle açılır.
                codeStep = CodeStep(email: address, resendAt: Date().addingTimeInterval(TimeInterval(seconds ?? 60)))
            } catch VerificationError.invalidEmail {
                fail(field: VerificationError.invalidEmail.errorDescription)
            } catch APIError.cancelled {
                // Vazgeçildi.
            } catch {
                fail(general: (error as? LocalizedError)?.errorDescription
                    ?? String(localized: "Kod gönderilemedi. Tekrar dene."))
            }
            sending = false
        }
    }

    private func fail(field: String? = nil, general: String? = nil) {
        fieldError = field
        generalError = general
        failTick += 1
        if let text = field ?? general { UIAccessibility.post(notification: .announcement, argument: text) }
    }

    /// Kırpılmış, küçük harfli adres; biçim açıkça yanlışsa nil. Son denetim sunucudadır (`invalid_email`).
    static func normalized(_ raw: String) -> String? {
        let address = raw.trimmingCharacters(in: .whitespacesAndNewlines).lowercased()
        let parts = address.split(separator: "@", omittingEmptySubsequences: false)
        guard address.count <= 254, parts.count == 2, !parts[0].isEmpty, parts[0].count <= 64,
              !address.contains(where: \.isWhitespace) else { return nil }
        let labels = parts[1].split(separator: ".", omittingEmptySubsequences: false)
        guard labels.count >= 2, labels.allSatisfy({ !$0.isEmpty }), let tld = labels.last, tld.count >= 2 else { return nil }
        return address
    }
}

#Preview {
    Color.ybBg
        .sheet(isPresented: .constant(true)) { EmailSignInView() }
}
