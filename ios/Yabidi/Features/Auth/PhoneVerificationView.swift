import SwiftUI
import UIKit

/// Zorunlu telefon doğrulaması (docs/decisions/auth-and-notifications.md §2): numara → SMS kodu → doğrulandı.
/// Girişten sonra, finans verisi yüklenmeden önce açılır (RootView). Numaranın neden istendiği ekranda yazar
/// (App Store 5.1.1): hesap güvenliği, hesap kurtarma, hatırlatmalar. Bu adımda da çıkış yapılabilir ve hesap silinebilir.
struct PhoneVerificationView: View {
    var onSignOut: () -> Void
    /// Hesabı sunucuda siler ve çıkış yapar; başarısızsa fırlatır (hiçbir şey silinmemiş sayılır).
    var onDeleteAccount: () async throws -> Void

    @Environment(\.dynamicTypeSize) private var typeSize

    @State private var country = PhoneCountry.turkey
    @State private var number = ""
    @State private var sending = false
    @State private var fieldError: String?
    @State private var generalError: String?
    /// En son kod gönderilen numara (E.164); bekleme süresi dolmadan aynı numaraya yeniden istenirse kod adımı açılır.
    @State private var lastSentTo: String?
    @State private var codeStep: CodeStep?
    @State private var pickingCountry = false
    @State private var confirmSignOut = false
    @State private var confirmDelete = false
    @State private var deleting = false
    @State private var failTick = 0

    /// Kod adımı: numara (E.164) ve yeni kodun istenebileceği an.
    struct CodeStep: Hashable {
        let phone: String
        let resendAt: Date
    }

    var body: some View {
        NavigationStack {
            OnbStepPage(spacing: YBSpace.s5, topPadding: YBSpace.s2) {
                OnbTitleBlock(title: Text("Telefon numaranı doğrula"),
                              message: Text("Hesabını korumak için numaranı bir kez SMS koduyla doğruluyoruz."))
                VStack(alignment: .leading, spacing: YBSpace.s3) {
                    YBBenefitRow(systemImage: "lock", text: Text("**Hesap güvenliği:** hesabın yalnızca sana ait kalır."))
                    YBBenefitRow(systemImage: "lifepreserver",
                                 text: Text("**Hesap kurtarma:** girişine erişemezsen hesabına geri dönmeni sağlar."))
                    YBBenefitRow(systemImage: "bell", text: Text("**Hatırlatmalar:** önemli ödemelerini kaçırmaman için."))
                }
                numberFields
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
                .disabled(PhoneNumber.asciiDigits(number).isEmpty || deleting)
                .allowsHitTesting(!sending)
                .accessibilityLabel(sending ? Text("Kod gönderiliyor") : Text("Kod gönder"))

                Text("Numaranı yalnızca bu amaçlarla kullanırız.")
                    .font(.footnote)
                    .foregroundStyle(.ybTextSecondary)
                    .multilineTextAlignment(.center)
            }
            .background(Color.ybBg.ignoresSafeArea())
            .toolbar {
                ToolbarItem(placement: .topBarTrailing) { accountMenu }
            }
            .navigationDestination(item: $codeStep) { step in
                CodeEntryView(channel: .sms, destination: PhoneNumber.display(step.phone), resendAt: step.resendAt) { code in
                    try await AuthService.shared.verifyPhone(phone: step.phone, code: code)
                } resend: {
                    try await AuthService.shared.startPhoneVerification(phone: step.phone)
                    lastSentTo = step.phone
                } onRestart: { message in
                    // Numara başka hesapta doğrulanmış; kod tüketildi. Numara adımına hatayla dönülür.
                    lastSentTo = nil
                    codeStep = nil
                    fieldError = message
                    failTick += 1
                }
                .background(Color.ybBg.ignoresSafeArea())
            }
        }
        .tint(.ybPrimary)
        .sheet(isPresented: $pickingCountry) {
            CountryPickerSheet(selection: $country)
        }
        .sensoryFeedback(.error, trigger: failTick)
        .sensoryFeedback(.selection, trigger: country)
        .onChange(of: number) {
            fieldError = nil
            generalError = nil
        }
        .onChange(of: country) {
            fieldError = nil
            generalError = nil
        }
        .ybConfirmDialog(Text("Çıkış yapılsın mı?"), isPresented: $confirmSignOut,
                         message: Text("Tekrar giriş yaptığında telefon doğrulamasından devam edersin."),
                         confirmTitle: "Çıkış yap", systemImage: "rectangle.portrait.and.arrow.right", action: onSignOut)
        .ybConfirmDialog(Text("Hesabın silinsin mi?"), isPresented: $confirmDelete,
                         message: Text("Hesabın ve hesabına bağlı bütün bilgiler kalıcı olarak silinir. Bu işlem geri alınamaz."),
                         confirmTitle: "Hesabı sil", systemImage: "trash", action: deleteAccount)
    }

    // MARK: - Alanlar

    /// Ülke kodu ve numara yan yana; erişilebilirlik boyutlarında alt alta.
    private var numberFields: some View {
        let layout = typeSize.isAccessibilitySize
            ? AnyLayout(VStackLayout(alignment: .leading, spacing: YBSpace.s4))
            : AnyLayout(HStackLayout(alignment: .top, spacing: YBSpace.s3))
        return layout {
            Button { pickingCountry = true } label: {
                YBFieldBox(label: String(localized: "Ülke")) {
                    Text(verbatim: country.flag + " " + country.prefix)
                        .font(.body)
                        .monospacedDigit()
                        .foregroundStyle(.ybText)
                        .lineLimit(1)
                        .fixedSize()
                    Spacer(minLength: 0)
                    YBChevron(.menu)
                }
                .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .frame(width: typeSize.isAccessibilitySize ? nil : 128)
            .accessibilityElement(children: .ignore)
            .accessibilityLabel("Ülke kodu")
            .accessibilityValue(Text(verbatim: country.name + ", " + country.prefix))
            .accessibilityHint("Ülke seçmek için dokun")
            .accessibilityAddTraits(.isButton)

            YBTextField(label: String(localized: "Telefon numarası"), text: $number, placeholder: country.placeholder,
                        error: fieldError, keyboard: .phonePad)
                .textContentType(.telephoneNumber)
        }
    }

    private var accountMenu: some View {
        Menu {
            Button("Çıkış yap", systemImage: "rectangle.portrait.and.arrow.right") { confirmSignOut = true }
            Button("Hesabımı sil", systemImage: "trash", role: .destructive) { confirmDelete = true }
        } label: {
            Image(systemName: "ellipsis")
        }
        .disabled(deleting)
        .accessibilityLabel("Hesap seçenekleri")
    }

    // MARK: - İşlemler

    private func sendCode() {
        guard !sending else { return }
        guard let phone = PhoneNumber.e164(number, country: country) else {
            fail(field: PhoneNumber.invalidMessage(for: country))
            return
        }
        sending = true
        fieldError = nil
        generalError = nil
        Task {
            do {
                try await AuthService.shared.startPhoneVerification(phone: phone)
                lastSentTo = phone
                codeStep = CodeStep(phone: phone, resendAt: Date().addingTimeInterval(60))
            } catch VerificationError.tooManyRequests(let seconds) where lastSentTo == phone {
                // Bu numaraya az önce kod gitti ve hâlâ geçerli: kod adımı kalan bekleme süresiyle açılır.
                codeStep = CodeStep(phone: phone, resendAt: Date().addingTimeInterval(TimeInterval(seconds ?? 60)))
            } catch VerificationError.invalidPhone {
                fail(field: PhoneNumber.invalidMessage(for: country))
            } catch APIError.cancelled {
                // Vazgeçildi.
            } catch {
                fail(general: (error as? LocalizedError)?.errorDescription
                    ?? String(localized: "Kod gönderilemedi. Tekrar dene."))
            }
            sending = false
        }
    }

    private func deleteAccount() {
        guard !deleting else { return }
        deleting = true
        generalError = nil
        Task {
            do {
                try await onDeleteAccount()
            } catch {
                deleting = false
                fail(general: String(localized: "Hesap silinemedi, bağlantını kontrol et."))
            }
        }
    }

    private func fail(field: String? = nil, general: String? = nil) {
        fieldError = field
        generalError = general
        failTick += 1
        if let text = field ?? general { UIAccessibility.post(notification: .announcement, argument: text) }
    }
}

// MARK: - Ülke seçici

/// Ülke kodu seçici (sheet): arama (ad, "+49" ya da "DE"), Türkiye başta, seçili ülke işaretli.
struct CountryPickerSheet: View {
    @Binding var selection: PhoneCountry
    @Environment(\.dismiss) private var dismiss
    @State private var query = ""

    private var countries: [PhoneCountry] { PhoneCountry.all.filter { $0.matches(query) } }

    var body: some View {
        NavigationStack {
            List {
                ForEach(countries) { country in
                    Button {
                        selection = country
                        dismiss()
                    } label: {
                        row(country)
                    }
                    .buttonStyle(.ybRow)
                    .listRowInsets(EdgeInsets())
                    .listRowBackground(Color.ybSurface)
                    .listRowSeparatorTint(.ybBorder)
                    .accessibilityAddTraits(country == selection ? .isSelected : [])
                }
            }
            .listStyle(.plain)
            .scrollContentBackground(.hidden)
            .background(Color.ybSurface)
            .overlay {
                if countries.isEmpty {
                    YBEmptyState(systemImage: "magnifyingglass", title: String(localized: "Sonuç yok"),
                                 message: String(localized: "Ülke adını ya da kodunu (ör. +49) yazabilirsin."))
                }
            }
            .searchable(text: $query, placement: .navigationBarDrawer(displayMode: .always), prompt: Text("Ülke ya da kod ara"))
            .navigationTitle("Ülke seç")
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    Button("Vazgeç") { dismiss() }
                }
            }
        }
        .tint(.ybPrimary)
        .ybSheet()
    }

    private func row(_ country: PhoneCountry) -> some View {
        YBRow(title: country.name) {
            Text(verbatim: country.flag)
                .font(.title3)
                .accessibilityHidden(true)
        } subtitle: {
            EmptyView()
        } trailing: {
            Text(verbatim: country.prefix)
                .font(.body)
                .monospacedDigit()
                .foregroundStyle(.ybTextSecondary)
            if country == selection {
                Image(systemName: "checkmark")
                    .font(.body.weight(.semibold))
                    .foregroundStyle(.ybPrimary)
                    .accessibilityHidden(true)
            }
        }
    }
}

#Preview {
    PhoneVerificationView(onSignOut: {}, onDeleteAccount: {})
}
