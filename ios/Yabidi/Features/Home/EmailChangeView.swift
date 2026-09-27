import SwiftUI
import UIKit

/// E-posta adresini değiştirme (Profil bilgileri › E-posta; docs/decisions/auth-and-notifications.md §1): yeni adres →
/// 6 haneli kod (`CodeEntryView`, e-postayla girişteki kod adımı) → adres güncellenir. Kod kuralları girişteki gibidir.
/// - E-postayla giren kullanıcıda yeni adres giriş adresi olur; adres başka bir yabidi hesabının girişiyse kod
///   doğrulandıktan sonra söylenir.
/// - Apple ve Google kullanıcısında yalnızca bildirim ve e-postaların gittiği adres değişir; giriş değişmez.
struct EmailChangeView: View {
    let profile: ProfileService

    @Environment(Router.self) private var router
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
                OnbTitleBlock(title: Text("Yeni e-posta adresin"), message: message)
                YBTextField(label: String(localized: "Yeni e-posta"), text: $email, placeholder: "ad@ornek.com",
                            error: fieldError, keyboard: .emailAddress)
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
                CodeEntryView(email: step.email, resendAt: step.resendAt) { code in
                    try await profile.verifyEmailChange(email: step.email, code: code)
                    router.showToast(String(localized: "E-posta adresin güncellendi"))
                    dismiss()
                } resend: {
                    try await profile.startEmailChange(step.email)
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

    /// Giriş yöntemine göre adresin anlamı.
    private var message: Text {
        switch profile.user?.provider {
        case .email:
            Text("Adresine 6 haneli bir kod göndereceğiz. Kodu yazınca bu adres giriş adresin olur.")
        case .apple:
            Text("Adresine 6 haneli bir kod göndereceğiz. Bildirimler ve e-postalar bu adrese gider; Apple ile girişin değişmez.")
        case .google:
            Text("Adresine 6 haneli bir kod göndereceğiz. Bildirimler ve e-postalar bu adrese gider; Google ile girişin değişmez.")
        case .dev, nil:
            Text("Adresine 6 haneli bir kod göndereceğiz.")
        }
    }

    // MARK: - Gönderim

    private func sendCode() {
        guard !sending else { return }
        guard let address = EmailSignInView.normalized(email) else {
            fail(field: VerificationError.invalidEmail.errorDescription)
            return
        }
        sending = true
        fieldError = nil
        generalError = nil
        Task {
            do {
                try await profile.startEmailChange(address)
                lastSentTo = address
                codeStep = CodeStep(email: address, resendAt: Date().addingTimeInterval(60))
            } catch VerificationError.tooManyRequests(let seconds) where lastSentTo == address {
                // Bu adrese az önce kod gitti ve hâlâ geçerli: kod adımı kalan bekleme süresiyle açılır.
                codeStep = CodeStep(email: address, resendAt: Date().addingTimeInterval(TimeInterval(seconds ?? 60)))
            } catch let error as VerificationError where error == .invalidEmail || error == .emailUnchanged {
                fail(field: error.errorDescription)
            } catch let error as FinanceOperationError {
                fail(general: error.message)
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
}

#Preview {
    Color.ybBg
        .sheet(isPresented: .constant(true)) { EmailChangeView(profile: .preview) }
        .environment(Router())
}
