import PhotosUI
import SwiftUI
import UIKit

/// Profil bilgileri (Ayarlar › profil başlığı; `yabidi://profile`): fotoğraf, ad, soyadı ve e-posta
/// (docs/decisions/auth-and-notifications.md §1). Veri sunucudadır, burada yalnızca bellekte durur (`ProfileService`).
/// - Fotoğraf galeriden seçilir (PhotosPicker: galeri izni gerekmez, kamera yok); telefonda kare kırpılıp 512 piksele
///   küçültülür, sunucu yeniden kodlar. Kaldırma alttan açılan onay sayfasıyla sorulur.
/// - Ad ve soyadı sheet'te düzenlenir; selamlama ve bildirimler yeni adı kullanır.
/// - E-posta 6 haneli kodla değişir (`EmailChangeView`).
struct ProfileView: View {
    @Environment(Router.self) private var router
    @Environment(FinanceSync.self) private var sync: FinanceSync?
    @Environment(ProfileService.self) private var profileService: ProfileService?

    @State private var pickerItem: PhotosPickerItem?
    @State private var editingName = false
    @State private var changingEmail = false
    @State private var confirmRemove = false
    @State private var photoTick = 0

    private var profile: ProfileService { profileService ?? .preview }
    private var user: UserProfile? { profile.user }

    var body: some View {
        YBPage {
            photoHeader
            YBSectionHeader(title: .profileSectionPersonal)
            // Değer satırı tek satır: uzun ad ya da e-posta ortadan kısalır, satır kırılmaz.
            YBList(separatorInset: YBSpace.s4) {
                Button { editingName = true } label: {
                    YBValueRow(title: .profileGivenName, value: value(user?.givenName), singleLine: true)
                }
                .buttonStyle(.ybRow)
                .accessibilityHint(.profileNameHint)
                Button { editingName = true } label: {
                    YBValueRow(title: .profileFamilyName, value: value(user?.familyName), singleLine: true)
                }
                .buttonStyle(.ybRow)
                .accessibilityHint(.profileNameHint)
                Button { changingEmail = true } label: {
                    YBValueRow(title: .authEmailFieldLabel, value: value(user?.email), singleLine: true)
                }
                .buttonStyle(.ybRow)
                .accessibilityHint(.profileEmailHint)
            }
            footnote
        }
        .navigationTitle(.profileNavTitle)
        .navigationBarTitleDisplayMode(.inline)
        .sheet(isPresented: $editingName) {
            ProfileNameSheet(profile: profile, sync: sync)
                .environment(router)
        }
        .sheet(isPresented: $changingEmail) {
            EmailChangeView(profile: profile)
                .environment(router)
        }
        .ybConfirmDialog(Text(.profilePhotoRemoveConfirmTitle), isPresented: $confirmRemove,
                         message: Text(.profilePhotoRemoveConfirmMessage),
                         confirmTitle: .profilePhotoRemoveConfirmButton, systemImage: "trash") { removePhoto() }
        .onChange(of: pickerItem) { _, item in
            guard let item else { return }
            pickerItem = nil
            upload(item)
        }
        .sensoryFeedback(.success, trigger: photoTick)
    }

    // MARK: - Fotoğraf

    private var photoHeader: some View {
        VStack(spacing: YBSpace.s3) {
            YBAvatar(photo: profile.photo.map { Image(uiImage: $0) }, initials: profile.initials, size: 96)
                .overlay {
                    if profile.isUpdatingPhoto {
                        Circle().fill(.black.opacity(0.35))
                        ProgressView().tint(.white)
                    }
                }
                .accessibilityHidden(true)
            HStack(spacing: YBSpace.s2) {
                PhotosPicker(selection: $pickerItem, matching: .images, photoLibrary: .shared()) {
                    Text(profile.photo == nil ? String(localized: .profilePhotoChoose) : String(localized: .profilePhotoChange))
                }
                .buttonStyle(.yb(.secondary, size: .compact))
                if profile.photo != nil {
                    Button(.profilePhotoRemove) { confirmRemove = true }
                        .buttonStyle(.yb(.destructiveText, size: .compact))
                        .accessibilityLabel(.profilePhotoRemoveA11y)
                }
            }
            .disabled(profile.isUpdatingPhoto)
        }
        .frame(maxWidth: .infinity)
        .padding(.top, YBSpace.s2)
    }

    private func upload(_ item: PhotosPickerItem) {
        let profile = profile
        let router = router
        Task {
            do {
                guard let data = try await item.loadTransferable(type: Data.self) else { throw ProfilePhotoError.unreadable }
                try await profile.setPhoto(from: data)
                photoTick += 1
                router.showToast(.profilePhotoUpdatedToast)
            } catch {
                showError(error, fallback: String(localized: .profilePhotoUploadFailed))
            }
        }
    }

    private func removePhoto() {
        let profile = profile
        let router = router
        Task {
            do {
                try await profile.removePhoto()
                router.showToast(.profilePhotoRemovedToast)
            } catch {
                showError(error, fallback: String(localized: .profilePhotoRemoveFailed))
            }
        }
    }

    private func showError(_ error: any Error, fallback: String) {
        let message: String
        switch error {
        case let error as FinanceOperationError: message = error.message
        case let error as ProfilePhotoError: message = error.errorDescription ?? fallback
        case APIError.server(let code, _) where code == "unsupported_image" || code == "invalid_image":
            message = APIError.server(code: code, status: 400).errorDescription ?? fallback
        default: message = fallback
        }
        router.showToast(message, systemImage: error is FinanceOperationError ? "info.circle.fill" : "exclamationmark.circle.fill")
    }

    // MARK: - Metinler

    private func value(_ text: String?) -> String {
        guard let text = PersonName.clean(text), !text.isEmpty else { return String(localized: .commonAdd) }
        return text
    }

    /// Adın ve e-postanın ne için kullanıldığı; giriş yöntemine göre e-postanın anlamı.
    private var footnote: some View {
        VStack(alignment: .leading, spacing: YBSpace.s2) {
            Text(.profileNameFootnote)
            switch user?.provider {
            case .email:
                Text(.profileEmailFootnoteEmail)
            case .apple:
                Text(.profileEmailFootnoteApple)
                if profile.needsName {
                    Text(.profileNameAppleFootnote)
                }
            case .google:
                Text(.profileEmailFootnoteGoogle)
            case .dev, nil:
                EmptyView()
            }
        }
        .font(.footnote)
        .foregroundStyle(.ybTextSecondary)
        .padding(.horizontal, YBSpace.s1)
        .fixedSize(horizontal: false, vertical: true)
    }
}

// MARK: - Ad ve soyadı

/// Ad ve soyadı düzenleme (sheet). Boşluklar kırpılır; her biri en çok 50 karakter, ikisi birden boş olamaz (sunucu da
/// denetler). Kaydedince finans görünümü yenilenir: selamlama adı sunucuda yeni adı izler.
struct ProfileNameSheet: View {
    let profile: ProfileService
    var sync: FinanceSync?

    @Environment(Router.self) private var router
    @Environment(\.dismiss) private var dismiss

    @State private var given = ""
    @State private var family = ""
    @State private var didLoad = false
    @State private var saving = false
    @State private var askDiscard = false
    @State private var errorText: String?
    @State private var savedTick = 0

    private var cleanGiven: String { PersonName.clean(given) ?? "" }
    private var cleanFamily: String { PersonName.clean(family) ?? "" }
    private var isDirty: Bool {
        cleanGiven != (PersonName.clean(profile.user?.givenName) ?? "") || cleanFamily != (PersonName.clean(profile.user?.familyName) ?? "")
    }
    private var isValid: Bool {
        !(cleanGiven.isEmpty && cleanFamily.isEmpty) && cleanGiven.count <= PersonName.maxLength
            && cleanFamily.count <= PersonName.maxLength
    }

    var body: some View {
        NavigationStack {
            ScrollView {
                VStack(alignment: .leading, spacing: YBSpace.s4) {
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
                    if let errorText {
                        YBBanner(tone: .negative, text: errorText)
                    }
                    Text(.profileNameEditFootnote)
                        .font(.footnote)
                        .foregroundStyle(.ybTextSecondary)
                }
                .padding(YBSpace.s4)
            }
            .scrollDismissesKeyboard(.interactively)
            .background(Color.ybSurface)
            .navigationTitle(.profileNameEditTitle)
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    Button(.commonCancel) {
                        if isDirty { askDiscard = true } else { dismiss() }
                    }
                }
                ToolbarItem(placement: .confirmationAction) {
                    Button(action: save) {
                        Text(.commonSave).ybBusy(saving, tint: .ybPrimary)
                    }
                    .disabled(!isValid || !isDirty || saving)
                }
            }
        }
        .ybSheet(detents: [.medium, .large])
        .ybDiscardGuard(isDirty: isDirty || saving, isAsking: $askDiscard) { dismiss() }
        .sensoryFeedback(.success, trigger: savedTick)
        .onAppear {
            guard !didLoad else { return }
            didLoad = true
            given = profile.user?.givenName ?? ""
            family = profile.user?.familyName ?? ""
        }
        .onChange(of: given) { errorText = nil }
        .onChange(of: family) { errorText = nil }
    }

    private func lengthError(_ value: String) -> String? {
        value.count > PersonName.maxLength ? String(localized: .profileNameTooLong(maxLength: PersonName.maxLength)) : nil
    }

    private func save() {
        guard isValid, isDirty, !saving else { return }
        saving = true
        errorText = nil
        let given = cleanGiven, family = cleanFamily
        Task {
            do {
                try await profile.updateName(given: given, family: family)
                // Selamlama adı (sohbet, bildirimler) sunucuda yeni adı izler; görünüm yenilenir.
                await sync?.refresh()
                savedTick += 1
                router.showToast(.profileNameUpdatedToast)
                saving = false
                dismiss()
            } catch let error as FinanceOperationError {
                saving = false
                errorText = error.message
            } catch {
                saving = false
                errorText = String(localized: .profileNameSaveFailed)
            }
        }
    }
}

#Preview {
    NavigationStack { ProfileView() }
        .environment(AppStore(mode: .demo))
        .environment(Router())
        .environment(ProfileService.preview)
}
