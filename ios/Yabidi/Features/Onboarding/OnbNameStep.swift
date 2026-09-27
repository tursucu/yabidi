import SwiftUI

/// Kurulum · ad (`YbOnbName`, tasarımı bekleniyor: design/open-questions.md 32). Yalnızca sunucuda ad yoksa ilk adım
/// olarak görünür: Apple adı yalnızca uygulamanın ilk yetkilendirmesinde verir, e-postayla girişte ad hiç gelmez. Google ve
/// Apple'ın ilk girişinde ad sunucudan geldiği için sorulmaz. Ad sunucuya gider (`updateMyName`); selamlama ve bildirimler
/// bu adı kullanır. "Atla" adı sormadan geçer; ad sonra Profil'den yazılır.
struct OnbNameStep: View {
    @Binding var given: String
    @Binding var family: String
    var busy: Bool
    /// Kaydedilemediyse adımın altında (kurulumda bant yok).
    var error: String?
    var onContinue: () -> Void

    private var cleanGiven: String { PersonName.clean(given) ?? "" }
    private var cleanFamily: String { PersonName.clean(family) ?? "" }
    private var isValid: Bool {
        !(cleanGiven.isEmpty && cleanFamily.isEmpty) && cleanGiven.count <= PersonName.maxLength
            && cleanFamily.count <= PersonName.maxLength
    }

    var body: some View {
        OnbStepPage {
            OnbTitleBlock(title: Text(.onboardingNameTitle),
                          message: Text(.onboardingNameMessage))
            YBTextField(label: String(localized: .profileGivenName), text: $given, placeholder: String(localized: .profileNameGivenPlaceholder),
                        error: lengthError(cleanGiven))
                .textContentType(.givenName)
                .textInputAutocapitalization(.words)
                .autocorrectionDisabled()
            YBTextField(label: String(localized: .profileFamilyName), text: $family, placeholder: String(localized: .profileNameFamilyPlaceholder),
                        error: lengthError(cleanFamily))
                .textContentType(.familyName)
                .textInputAutocapitalization(.words)
                .autocorrectionDisabled()
                .submitLabel(.done)
                .onSubmit { if isValid { onContinue() } }
            if let error {
                YBBanner(tone: .negative, text: error)
            }
        } dock: {
            Button(action: onContinue) {
                Text(.onboardingNameContinue).ybBusy(busy)
            }
            .buttonStyle(.yb(.primary, size: .block))
            .disabled(!isValid)
        }
    }

    private func lengthError(_ value: String) -> String? {
        value.count > PersonName.maxLength ? String(localized: .profileNameTooLong(maxLength: PersonName.maxLength)) : nil
    }
}

#Preview {
    OnbNameStep(given: .constant(""), family: .constant(""), busy: false, error: nil, onContinue: {})
}
