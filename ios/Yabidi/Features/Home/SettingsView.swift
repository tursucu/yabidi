import SwiftUI
import UIKit
import UniformTypeIdentifiers

/// `YbSettings`: profil ve ayarlar — Premium, görünüm, dil, bildirimler, güvenlik, veri dışa aktarma,
/// çıkış ve hesap silme (ikisi de oturumu kapatıp açılış animasyonunu yeniden oynatır). Gerçek veride çıkış token'ları
/// ve belleği siler; hesap silme sunucuda yapılır (`deleteMyAccount`). Profil başlığı (fotoğraf ya da baş harfler, ad
/// soyad, e-posta) profil bilgilerine (`ProfileView`) gider.
struct SettingsView: View {
    @Environment(AppStore.self) private var store
    @Environment(Router.self) private var router
    /// Gerçek veride oturum ve sunucu işlemleri (önizlemelerde yok).
    @Environment(FinanceSync.self) private var sync: FinanceSync?
    /// Kişinin profili (önizlemelerde örnek profil).
    @Environment(ProfileService.self) private var profileService: ProfileService?
    @Environment(\.openURL) private var openURL

    @AppStorage("yb.appearance") private var appearanceRaw = AppearancePreference.system.rawValue
    @AppStorage("yb.faceID") private var faceIDEnabled = false
    @AppStorage("yb.session") private var sessionRaw = SessionState.active.rawValue
    @AppStorage("yb.home.iCloudBackup") private var iCloudBackup = false
    /// Sunucuya giden profil değişikliği sürerken gösterilen değerler (bildirim tercihleri, ana para birimi).
    @State private var pendingProfile = ProfileChange()

    @State private var confirmSignOut = false
    @State private var confirmDelete = false
    @State private var deleteFeedback = 0
    /// Hesap sunucuda siliniyor.
    @State private var deleting = false

    private var profile: ProfileService { profileService ?? .preview }

    var body: some View {
        YBPage {
            profileHeader
            premiumCard
            generalSection
            notificationSection
            securitySection
            dataSection
            supportSection
            signOutButton
            Text("yabidi \(appVersion) · finansal tavsiye vermez.")
                .font(.footnote)
                .foregroundStyle(.ybTextSecondary)
                .multilineTextAlignment(.center)
                .frame(maxWidth: .infinity)
        }
        .navigationTitle("Profil")
        .navigationBarTitleDisplayMode(.inline)
        .sensoryFeedback(.selection, trigger: appearanceRaw)
        .sensoryFeedback(.selection, trigger: baseCurrency)
        .sensoryFeedback(.warning, trigger: deleteFeedback)
        .ybConfirmDialog(Text("Çıkış yapılsın mı?"), isPresented: $confirmSignOut,
                         message: store.mode == .live
                             ? Text("Verilerin hesabında saklı kalır; tekrar giriş yaptığında kaldığın yerden devam edersin.")
                             : Text("Verilerin bu cihazda kalır; tekrar giriş yaptığında kaldığın yerden devam edersin."),
                         confirmTitle: "Çıkış yap", systemImage: "rectangle.portrait.and.arrow.right") { signOut() }
        .ybConfirmDialog(Text("Hesabın ve verilerin silinsin mi?"), isPresented: $confirmDelete,
                         message: Text("Hesapların, hareketlerin, bütçe, hedef ve borç planların kalıcı olarak silinir. Bu işlem geri alınamaz. Premium aboneliğin varsa App Store’dan ayrıca iptal etmen gerekir."),
                         confirmTitle: "Hesabı sil", systemImage: "trash") { deleteAccount() }
    }

    // MARK: - Profil ve Premium

    /// Fotoğraf (yoksa baş harfler), ad soyad ve e-posta; dokununca profil bilgileri açılır. Ad ve fotoğraf sunucudan
    /// (`me`) gelir: Google'dan ve Apple'ın ilk yetkilendirmesinden, ya da kullanıcının Profil'de yazdığı.
    private var profileHeader: some View {
        NavigationLink(value: Route.profile) {
            VStack(spacing: 6) {
                YBAvatar(photo: profile.photo.map { Image(uiImage: $0) }, initials: headerInitials, size: 64)
                Text(verbatim: headerName ?? (profile.state == .loaded ? String(localized: "Adını ekle") : String(localized: "Profil")))
                    .font(.ybTitle3)
                    .foregroundStyle(headerName == nil && profile.state == .loaded ? Color.ybPrimary : Color.ybText)
                    .multilineTextAlignment(.center)
                if let email = profile.email {
                    Text(verbatim: email)
                        .font(.subheadline)
                        .foregroundStyle(.ybTextSecondary)
                        .lineLimit(1)
                        .truncationMode(.middle)
                }
                Text("Profili düzenle")
                    .font(.subheadline.weight(.semibold))
                    .foregroundStyle(.ybPrimary)
                    .padding(.top, 2)
            }
            .frame(maxWidth: .infinity)
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .padding(.top, YBSpace.s2)
        .padding(.bottom, YBSpace.s1)
        .accessibilityElement(children: .combine)
        .accessibilityHint("Profil bilgilerini açar")
    }

    /// Ad soyad; profil henüz gelmediyse (ya da gelemediyse) finans görünümündeki selamlama adı.
    private var headerName: String? {
        if let name = profile.fullName { return name }
        guard profile.state != .loaded else { return nil }
        return store.userName.isEmpty ? nil : store.userName
    }

    private var headerInitials: String? {
        profile.initials ?? (profile.state == .loaded ? nil : PersonName.initials(given: store.userName, family: nil, email: nil))
    }

    @ViewBuilder
    private var premiumCard: some View {
        if store.isPremium {
            HStack(spacing: YBSpace.s3) {
                IconTile(systemImage: "crown.fill", primary: true, size: 32)
                VStack(alignment: .leading, spacing: 2) {
                    Text("yabidi Premium")
                        .font(.headline)
                        .foregroundStyle(.ybText)
                    Text("Tüm özellikler açık")
                        .font(.footnote)
                        .foregroundStyle(.ybTextSecondary)
                }
                .frame(maxWidth: .infinity, alignment: .leading)
                YBBadge(text: String(localized: "Aktif"), systemImage: "checkmark", tone: .positive)
            }
            .padding(.horizontal, YBSpace.s4)
            .padding(.vertical, 14)
            .ybCard(padding: 0)
            .accessibilityElement(children: .combine)
        } else {
            Button {
                router.present(.paywall)
            } label: {
                HStack(spacing: YBSpace.s3) {
                    Image(systemName: "crown")
                        .font(.system(size: 20, weight: .semibold))
                        .accessibilityHidden(true)
                    VStack(alignment: .leading, spacing: 2) {
                        Text("yabidi Premium")
                            .font(.headline)
                        Text("Sınırsız belge okuma, çoklu para birimi")
                            .font(.footnote)
                            .opacity(0.85)
                    }
                    .frame(maxWidth: .infinity, alignment: .leading)
                    Image(systemName: "chevron.right")
                        .font(.footnote.weight(.semibold))
                        .accessibilityHidden(true)
                }
                .foregroundStyle(.ybOnPrimary)
                .padding(.horizontal, YBSpace.s4)
                .padding(.vertical, 14)
                .contentShape(Rectangle())
            }
            .buttonStyle(HomePremiumBannerStyle())
            .accessibilityHint("Premium planlarını gösterir")
        }
    }

    // MARK: - Genel

    @ViewBuilder
    private var generalSection: some View {
        YBSectionHeader(title: String(localized: "Genel"))
        YBList {
            Button {
                if let url = URL(string: UIApplication.openSettingsURLString) { openURL(url) }
            } label: {
                YBSettingsRow("Dil", systemImage: "globe", value: languageName)
            }
            .buttonStyle(.ybRow)
            .accessibilityHint("iOS Ayarlar’da uygulama dilini değiştirirsin")

            Menu {
                Picker("Ana para birimi", selection: baseCurrencyBinding) {
                    Text("Türk lirası (₺)").tag("TRY")
                    Text("ABD doları ($)").tag("USD")
                    Text("Euro (€)").tag("EUR")
                    Text("İngiliz sterlini (£)").tag("GBP")
                }
            } label: {
                YBSettingsRow("Ana para birimi", systemImage: "banknote", value: baseCurrency, accessory: .menu)
            }
            .buttonStyle(.ybRow)

            Menu {
                Picker("Görünüm", selection: $appearanceRaw) {
                    ForEach(AppearancePreference.allCases) { option in
                        Text(verbatim: option.title).tag(option.rawValue)
                    }
                }
            } label: {
                YBSettingsRow("Görünüm", systemImage: "eye", value: appearance.title, accessory: .menu)
            }
            .buttonStyle(.ybRow)

            NavigationLink {
                HomeSettingsCategoriesPage()
            } label: {
                YBSettingsRow("Kategoriler", systemImage: "tag")
            }
            .buttonStyle(.ybRow)
        }
    }

    private var appearance: AppearancePreference {
        AppearancePreference(rawValue: appearanceRaw) ?? .system
    }

    /// Uygulamanın geçerli dili ("Türkçe").
    private var languageName: String {
        let code = Bundle.main.preferredLocalizations.first ?? "tr"
        let locale = Locale(identifier: code)
        return locale.localizedString(forLanguageCode: code)?.capitalized(with: locale) ?? "Türkçe"
    }

    // MARK: - Bildirimler

    /// Hatırlatmaları sunucu gönderir; tercihler profilde tutulur (docs/decisions/auth-and-notifications.md).
    @ViewBuilder
    private var notificationSection: some View {
        let profile = store.profile
        YBSectionHeader(title: String(localized: "Bildirimler"))
        YBList {
            YBSettingsRow(title: Text("Son ödeme hatırlatmaları"), subtitle: Text(reminderText(profile.paymentReminderDays)),
                          systemImage: "calendar",
                          accessory: .toggle(notifyBinding(\.notifyPayments, profile.notifyPayments)))
            YBSettingsRow("Bütçe uyarıları", subtitle: "\(Fmt.percent(80)) ve aşım",
                          systemImage: "exclamationmark.triangle",
                          accessory: .toggle(notifyBinding(\.notifyBudget, profile.notifyBudget)))
            YBSettingsRow("Haftalık özet", subtitle: "Pazar 19.00",
                          systemImage: "sparkles",
                          accessory: .toggle(notifyBinding(\.notifyWeekly, profile.notifyWeekly)))
        }
    }

    /// "3 gün önce", son gün için "Son gün".
    private func reminderText(_ days: Int) -> String {
        days > 0 ? String(localized: "\(days) gün önce") : String(localized: "Son gün")
    }

    /// Ana para birimi (profil).
    private var baseCurrency: String { pendingProfile.baseCurrency ?? store.profile.baseCurrency }

    private var baseCurrencyBinding: Binding<String> {
        Binding(get: { baseCurrency }, set: { value in
            guard value != store.profile.baseCurrency else { return }
            update(ProfileChange(baseCurrency: value)) { $0.baseCurrency = $1.baseCurrency }
        })
    }

    /// Profil anahtarı: değişiklik hemen görünür, sunucuya gider; kaydedilemezse eski değere döner.
    private func profileBinding(_ key: WritableKeyPath<ProfileChange, Bool?>, _ current: Bool) -> Binding<Bool> {
        Binding(get: { pendingProfile[keyPath: key] ?? current }, set: { value in
            var change = ProfileChange()
            change[keyPath: key] = value
            update(change) { pending, change in pending[keyPath: key] = change[keyPath: key] }
        })
    }

    /// Bildirim anahtarı: açılınca (gerçek veride) sistem bildirim izni de istenir. İzin daha önce verildiyse ya da
    /// reddedildiyse pencere açılmaz; hatırlatmaları sunucu gönderir.
    private func notifyBinding(_ key: WritableKeyPath<ProfileChange, Bool?>, _ current: Bool) -> Binding<Bool> {
        let base = profileBinding(key, current)
        let isLive = store.mode == .live
        return Binding(get: { base.wrappedValue }, set: { value in
            base.wrappedValue = value
            guard value, isLive else { return }
            Task { await PushService.shared.requestAuthorization() }
        })
    }

    private func update(_ change: ProfileChange, pending apply: @escaping (inout ProfileChange, ProfileChange) -> Void) {
        apply(&pendingProfile, change)
        let store = store
        Task {
            await router.perform { try await store.updateProfile(change) }
            apply(&pendingProfile, ProfileChange())
        }
    }

    // MARK: - Güvenlik ve gizlilik

    @ViewBuilder
    private var securitySection: some View {
        @Bindable var store = store
        YBSectionHeader(title: String(localized: "Güvenlik ve gizlilik"))
        YBList {
            YBSettingsRow("Face ID ile kilitle", subtitle: "Açılışta ve 5 dakikadan uzun aradan sonra sorar",
                          systemImage: "faceid", accessory: .toggle($faceIDEnabled))
            YBSettingsRow("Tutarları gizle", subtitle: "Tüm tutarlar •••• görünür",
                          systemImage: "eye.slash", accessory: .toggle($store.amountsHidden))
            NavigationLink { AssistantSettingsView() } label: { YBSettingsRow("Asistan ve yapay zeka", subtitle: "Veri paylaşımı, hafıza ve sohbet geçmişi", systemImage: "sparkles") }.buttonStyle(.ybRow)
            if store.isPremium {
                YBSettingsRow("iCloud yedekleme", subtitle: "Verilerin iCloud’a yedeklenir",
                              systemImage: "lock", accessory: .toggle($iCloudBackup))
            } else {
                Button {
                    router.present(.paywall)
                } label: {
                    HStack(spacing: YBSpace.s3) {
                        IconTile(systemImage: "lock")
                        VStack(alignment: .leading, spacing: 2) {
                            Text("iCloud yedekleme")
                                .font(.body)
                                .foregroundStyle(.ybText)
                            Text("Premium ile açılır")
                                .font(.footnote)
                                .foregroundStyle(.ybTextSecondary)
                        }
                        .frame(maxWidth: .infinity, alignment: .leading)
                        Toggle("iCloud yedekleme", isOn: .constant(false))
                            .labelsHidden()
                            .disabled(true)
                            .allowsHitTesting(false)
                    }
                    .padding(.horizontal, YBSpace.s4)
                    .padding(.vertical, 10)
                    .frame(minHeight: 52)
                    .contentShape(Rectangle())
                }
                .buttonStyle(.ybRow)
                .accessibilityLabel("iCloud yedekleme, Premium ile açılır")
                .accessibilityHint("Premium planlarını gösterir")
            }
        }
    }

    // MARK: - Veri

    @ViewBuilder
    private var dataSection: some View {
        YBSectionHeader(title: String(localized: "Veri"))
        YBList {
            ShareLink(item: HomeTransactionsCSV(text: csvText),
                      preview: SharePreview("yabidi-hareketler.csv", image: Image(systemName: "doc.text"))) {
                YBSettingsRow("Verilerimi dışa aktar", subtitle: "CSV · \(store.transactions.count) hareket",
                              systemImage: "doc")
            }
            .buttonStyle(.ybRow)

            Button {
                confirmDelete = true
            } label: {
                YBSettingsRow("Hesabımı ve verilerimi sil", systemImage: "trash", titleColor: .ybNegative,
                              accessory: deleting ? .none : .chevron)
                    .overlay(alignment: .trailing) {
                        if deleting { ProgressView().padding(.trailing, YBSpace.s4) }
                    }
            }
            .buttonStyle(.ybRow)
            .disabled(deleting)
        }
    }

    /// Tüm hareketler, yeniden eskiye; UTF-8 (BOM'lu, Excel uyumlu), makinece okunur tutar ("-642.50").
    private var csvText: String {
        let header = ["Tarih", "Saat", "Başlık", "Tür", "Kategori", "Hesap", "Hedef hesap", "Tutar", "Para birimi", "Kaynak", "Not"]
        let dateStyle = Date.ISO8601FormatStyle(timeZone: AppClock.calendar.timeZone).year().month().day()
        let rows: [[String]] = store.transactions.sorted { $0.date > $1.date }.map { tx in
            let signed: Decimal = switch tx.kind {
            case .expense: -tx.amount
            case .income, .transfer: tx.amount
            }
            let category = switch tx.kind {
            case .expense: tx.category.title
            case .income: Category.income.title
            case .transfer: TransactionKind.transfer.title
            }
            return [
                tx.date.formatted(dateStyle),
                Fmt.time(tx.date),
                tx.title,
                tx.kind.title,
                category,
                store.account(tx.accountID)?.name ?? "",
                store.account(tx.toAccountID)?.name ?? "",
                signed.formatted(.number.precision(.fractionLength(2)).grouping(.never).locale(Locale(identifier: "en_US_POSIX"))),
                tx.currency,
                tx.source.badgeTitle ?? "Elle",
                tx.note ?? "",
            ]
        }
        let lines = ([header] + rows).map { $0.map(Self.csvField).joined(separator: ",") }
        return "\u{FEFF}" + lines.joined(separator: "\r\n") + "\r\n"
    }

    nonisolated private static func csvField(_ value: String) -> String {
        guard value.contains(where: { $0 == "," || $0 == "\"" || $0 == "\n" || $0 == "\r" }) else { return value }
        return "\"" + value.replacingOccurrences(of: "\"", with: "\"\"") + "\""
    }

    // MARK: - Destek ve çıkış

    @ViewBuilder
    private var supportSection: some View {
        YBSectionHeader(title: String(localized: "Destek"))
        YBList {
            NavigationLink {
                HomeInfoPage(topic: .help)
            } label: {
                YBSettingsRow("Yardım ve destek", systemImage: "questionmark.circle")
            }
            .buttonStyle(.ybRow)
            NavigationLink {
                HomeInfoPage(topic: .terms)
            } label: {
                YBSettingsRow("Kullanım koşulları", systemImage: "doc.text")
            }
            .buttonStyle(.ybRow)
            NavigationLink {
                HomeInfoPage(topic: .privacy)
            } label: {
                YBSettingsRow("Gizlilik politikası", systemImage: "hand.raised")
            }
            .buttonStyle(.ybRow)
        }
    }

    private var signOutButton: some View {
        YBList(separatorInset: YBSpace.s4) {
            Button {
                confirmSignOut = true
            } label: {
                Text("Çıkış yap")
                    .font(.body)
                    .foregroundStyle(.ybNegative)
                    .frame(maxWidth: .infinity, minHeight: 52)
                    .contentShape(Rectangle())
            }
            .buttonStyle(.ybRow)
        }
    }

    private var appVersion: String {
        Bundle.main.object(forInfoDictionaryKey: "CFBundleShortVersionString") as? String ?? "1.0"
    }

    // MARK: - Oturum

    /// Oturumu kapatır: RootView açılış animasyonunu yeniden oynatır. Gerçek veride token'lar ve bellekteki veri silinir.
    private func signOut() {
        let router = router
        if store.mode == .live, let sync {
            Task { await sync.signOut() }
        } else {
            withAnimation(.smooth(duration: 0.35)) {
                sessionRaw = SessionState.signedOut.rawValue
            }
        }
        // Tekrar giriş yapıldığında Özet kökünden başlansın (sekme görünümü kalktıktan sonra sıfırlanır).
        Task {
            try? await Task.sleep(for: .milliseconds(600))
            router.homePath = NavigationPath()
            router.tab = .home
        }
    }

    /// Hesabı siler: Premium, Face ID ve yedekleme kapanır, oturum kapanır. Gerçek veride önce sunucuda silinir;
    /// silinemezse oturum açık kalır ve söylenir. Uyarı haptiği hissedilsin diye oturum kısa bir gecikmeyle kapanır.
    private func deleteAccount() {
        deleteFeedback += 1
        let store = store
        if store.mode == .live, let sync {
            deleting = true
            Task {
                do {
                    try await sync.deleteMyAccount()
                } catch {
                    deleting = false
                    router.showToast(String(localized: "Hesap silinemedi, bağlantını kontrol et"),
                                     systemImage: "exclamationmark.circle.fill")
                    return
                }
                faceIDEnabled = false
                iCloudBackup = false
                signOut()
            }
            return
        }
        Task {
            try? await Task.sleep(for: .milliseconds(300))
            faceIDEnabled = false
            iCloudBackup = false
            store.isPremium = false
            signOut()
        }
    }
}

// MARK: - Parçalar

/// Premium bandı: `primary` zemin, basılıyken `primary-pressed`.
private struct HomePremiumBannerStyle: ButtonStyle {
    func makeBody(configuration: Configuration) -> some View {
        configuration.label
            .background(configuration.isPressed ? Color.ybPrimaryPressed : Color.ybPrimary,
                        in: RoundedRectangle(cornerRadius: YBRadius.lg, style: .continuous))
    }
}

/// Kategoriler: sembol, ad ve aylık bütçe (salt okunur; bütçe Planlar'da değişir).
private struct HomeSettingsCategoriesPage: View {
    @Environment(AppStore.self) private var store
    @Environment(Router.self) private var router

    var body: some View {
        YBPage {
            YBList {
                ForEach(Category.expenseCases) { category in
                    YBRow(title: category.title) {
                        YBCategoryBadge(category: category)
                    } subtitle: {
                        budgetText(category)
                    } trailing: {
                        EmptyView()
                    }
                    .accessibilityElement(children: .combine)
                }
            }
            Text("Kategori bütçelerini Planlar > Bütçe’den değiştirebilirsin.")
                .font(.footnote)
                .foregroundStyle(.ybTextSecondary)
                .padding(.horizontal, YBSpace.s1)
            Button("Bütçeyi aç") { router.openPlans(.budget) }
                .buttonStyle(.yb(.secondary, size: .block))
        }
        .navigationTitle("Kategoriler")
        .navigationBarTitleDisplayMode(.inline)
    }

    private func budgetText(_ category: Category) -> Text {
        if let budget = store.budgets.first(where: { $0.category == category }) {
            return Text("Aylık bütçe \(store.money(budget.limit, decimals: false))")
        }
        return Text("Bütçe yok")
    }
}

/// Dışa aktarılan hareket listesi; paylaşım sayfasında "yabidi-hareketler.csv" dosyası olarak görünür.
private nonisolated struct HomeTransactionsCSV: Transferable {
    let text: String

    static var transferRepresentation: some TransferRepresentation {
        DataRepresentation(exportedContentType: .commaSeparatedText) { file in
            Data(file.text.utf8)
        }
        .suggestedFileName("yabidi-hareketler.csv")
    }
}

#Preview {
    NavigationStack { SettingsView().ybRouteDestinations() }
        .environment(AppStore(mode: .demo))
        .environment(Router())
        .environment(ProfileService.preview)
}
