import SwiftUI
import UIKit
import UniformTypeIdentifiers

/// `YbSettings`: profil ve ayarlar — Premium, görünüm, dil, bildirimler, güvenlik, veri dışa aktarma,
/// çıkış ve hesap silme (ikisi de oturumu kapatıp açılış animasyonunu yeniden oynatır).
struct SettingsView: View {
    @Environment(AppStore.self) private var store
    @Environment(Router.self) private var router
    @Environment(\.openURL) private var openURL

    @AppStorage("yb.appearance") private var appearanceRaw = AppearancePreference.system.rawValue
    @AppStorage("yb.faceID") private var faceIDEnabled = false
    @AppStorage("yb.session") private var sessionRaw = SessionState.active.rawValue
    @AppStorage("yb.home.baseCurrency") private var baseCurrency = "TRY"
    @AppStorage("yb.home.notifyPayments") private var notifyPayments = true
    @AppStorage("yb.home.notifyBudget") private var notifyBudget = true
    @AppStorage("yb.home.notifyWeekly") private var notifyWeekly = false
    @AppStorage("yb.home.iCloudBackup") private var iCloudBackup = false

    @State private var confirmSignOut = false
    @State private var confirmDelete = false
    @State private var deleteFeedback = 0

    private static let profileSurname = "Yılmaz"
    private static let profileEmail = "ad@ornek.com"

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
        .confirmationDialog("Çıkış yapılsın mı?", isPresented: $confirmSignOut, titleVisibility: .visible) {
            Button("Çıkış yap", role: .destructive) { signOut() }
            Button("Vazgeç", role: .cancel) {}
        } message: {
            Text("Verilerin bu cihazda kalır; tekrar giriş yaptığında kaldığın yerden devam edersin.")
        }
        .alert("Hesabın ve verilerin silinsin mi?", isPresented: $confirmDelete) {
            Button("Vazgeç", role: .cancel) {}
            Button("Hesabı sil", role: .destructive) { deleteAccount() }
        } message: {
            Text("Hesapların, hareketlerin, bütçe, hedef ve borç planların kalıcı olarak silinir. Bu işlem geri alınamaz. Premium aboneliğin varsa App Store’dan ayrıca iptal etmen gerekir.")
        }
    }

    // MARK: - Profil ve Premium

    private var profileHeader: some View {
        VStack(spacing: 6) {
            Text(verbatim: String(store.userName.prefix(1)).uppercased(with: Fmt.locale))
                .font(.system(size: 26, weight: .bold, design: .rounded))
                .foregroundStyle(.ybPrimary)
                .frame(width: 64, height: 64)
                .background(.ybPrimarySoft, in: Circle())
                .accessibilityHidden(true)
            Text(verbatim: store.userName + " " + Self.profileSurname)
                .font(.ybTitle3)
                .foregroundStyle(.ybText)
            Text(verbatim: Self.profileEmail)
                .font(.subheadline)
                .foregroundStyle(.ybTextSecondary)
        }
        .frame(maxWidth: .infinity)
        .padding(.top, YBSpace.s2)
        .padding(.bottom, YBSpace.s1)
        .accessibilityElement(children: .combine)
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
                HomeSettingsRow(title: "Dil", systemImage: "globe", value: languageName)
            }
            .buttonStyle(.ybRow)
            .accessibilityHint("iOS Ayarlar’da uygulama dilini değiştirirsin")

            Menu {
                Picker("Ana para birimi", selection: $baseCurrency) {
                    Text("Türk lirası (₺)").tag("TRY")
                    Text("ABD doları ($)").tag("USD")
                    Text("Euro (€)").tag("EUR")
                    Text("İngiliz sterlini (£)").tag("GBP")
                }
            } label: {
                HomeSettingsRow(title: "Ana para birimi", systemImage: "banknote", value: baseCurrency, accessory: .menu)
            }
            .buttonStyle(.ybRow)

            Menu {
                Picker("Görünüm", selection: $appearanceRaw) {
                    ForEach(AppearancePreference.allCases) { option in
                        Text(verbatim: option.title).tag(option.rawValue)
                    }
                }
            } label: {
                HomeSettingsRow(title: "Görünüm", systemImage: "eye", value: appearance.title, accessory: .menu)
            }
            .buttonStyle(.ybRow)

            NavigationLink {
                HomeSettingsCategoriesPage()
            } label: {
                HomeSettingsRow(title: "Kategoriler", systemImage: "tag")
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

    @ViewBuilder
    private var notificationSection: some View {
        YBSectionHeader(title: String(localized: "Bildirimler"))
        YBList {
            HomeSettingsToggleRow(title: "Son ödeme hatırlatmaları", subtitle: "3 gün önce",
                              systemImage: "calendar", isOn: $notifyPayments)
            HomeSettingsToggleRow(title: "Bütçe uyarıları", subtitle: "\(Fmt.percent(80)) ve aşım",
                              systemImage: "exclamationmark.triangle", isOn: $notifyBudget)
            HomeSettingsToggleRow(title: "Haftalık özet", subtitle: "Pazar 19.00",
                              systemImage: "sparkles", isOn: $notifyWeekly)
        }
    }

    // MARK: - Güvenlik ve gizlilik

    @ViewBuilder
    private var securitySection: some View {
        @Bindable var store = store
        YBSectionHeader(title: String(localized: "Güvenlik ve gizlilik"))
        YBList {
            HomeSettingsToggleRow(title: "Face ID ile kilitle", subtitle: "Açılışta ve 5 dakikadan uzun aradan sonra sorar",
                              systemImage: "faceid", isOn: $faceIDEnabled)
            HomeSettingsToggleRow(title: "Tutarları gizle", subtitle: "Tüm tutarlar •••• görünür",
                              systemImage: "eye.slash", isOn: $store.amountsHidden)
            if store.isPremium {
                HomeSettingsToggleRow(title: "iCloud yedekleme", subtitle: "Verilerin iCloud’a yedeklenir",
                                  systemImage: "lock", isOn: $iCloudBackup)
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
                HomeSettingsRow(title: "Verilerimi dışa aktar", subtitle: "CSV · \(store.transactions.count) hareket",
                            systemImage: "doc")
            }
            .buttonStyle(.ybRow)

            Button {
                confirmDelete = true
            } label: {
                HomeSettingsRow(title: "Hesabımı ve verilerimi sil", systemImage: "trash", titleColor: .ybNegative)
            }
            .buttonStyle(.ybRow)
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
                HomeSettingsRow(title: "Yardım ve destek", systemImage: "questionmark.circle")
            }
            .buttonStyle(.ybRow)
            NavigationLink {
                HomeInfoPage(topic: .terms)
            } label: {
                HomeSettingsRow(title: "Kullanım koşulları", systemImage: "doc.text")
            }
            .buttonStyle(.ybRow)
            NavigationLink {
                HomeInfoPage(topic: .privacy)
            } label: {
                HomeSettingsRow(title: "Gizlilik politikası", systemImage: "hand.raised")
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

    /// Oturumu kapatır: RootView açılış animasyonunu yeniden oynatır.
    private func signOut() {
        let router = router
        withAnimation(.smooth(duration: 0.35)) {
            sessionRaw = SessionState.signedOut.rawValue
        }
        // Tekrar giriş yapıldığında Özet kökünden başlansın (sekme görünümü kalktıktan sonra sıfırlanır).
        Task {
            try? await Task.sleep(for: .milliseconds(600))
            router.homePath = NavigationPath()
            router.tab = .home
        }
    }

    /// Hesabı siler (mock): Premium, Face ID ve yedekleme kapanır, oturum kapanır.
    /// Uyarı haptiği ve diyalog kapanışı görünsün diye oturum kısa bir gecikmeyle kapanır.
    private func deleteAccount() {
        deleteFeedback += 1
        let store = store
        Task {
            try? await Task.sleep(for: .milliseconds(300))
            faceIDEnabled = false
            iCloudBackup = false
            store.isPremium = false
            signOut()
        }
    }
}

// MARK: - Satırlar

/// Ayar satırı: 30 pt ikon karosu, başlık (ve alt satır), sağda değer ve ok.
private struct HomeSettingsRow: View {
    enum Accessory { case chevron, menu, none }

    let title: LocalizedStringKey
    var subtitle: LocalizedStringKey?
    let systemImage: String
    var value: String?
    var accessory: Accessory = .chevron
    var titleColor: Color = .ybText

    var body: some View {
        HStack(spacing: YBSpace.s3) {
            IconTile(systemImage: systemImage)
            VStack(alignment: .leading, spacing: 2) {
                Text(title)
                    .font(.body)
                    .foregroundStyle(titleColor)
                if let subtitle {
                    Text(subtitle)
                        .font(.footnote)
                        .foregroundStyle(.ybTextSecondary)
                }
            }
            .frame(maxWidth: .infinity, alignment: .leading)
            if let value {
                Text(verbatim: value)
                    .font(.body)
                    .foregroundStyle(.ybTextSecondary)
                    .lineLimit(1)
            }
            switch accessory {
            case .chevron:
                HomeChevron()
            case .menu:
                Image(systemName: "chevron.up.chevron.down")
                    .font(.footnote.weight(.semibold))
                    .foregroundStyle(.ybTextTertiary)
                    .accessibilityHidden(true)
            case .none:
                EmptyView()
            }
        }
        .padding(.horizontal, YBSpace.s4)
        .padding(.vertical, 10)
        .frame(minHeight: 52)
        .contentShape(Rectangle())
    }
}

/// Anahtarlı ayar satırı (anahtar açıkken `primary`).
private struct HomeSettingsToggleRow: View {
    let title: LocalizedStringKey
    var subtitle: LocalizedStringKey?
    let systemImage: String
    @Binding var isOn: Bool

    var body: some View {
        HStack(spacing: YBSpace.s3) {
            IconTile(systemImage: systemImage)
            Toggle(isOn: $isOn) {
                VStack(alignment: .leading, spacing: 2) {
                    Text(title)
                        .font(.body)
                        .foregroundStyle(.ybText)
                    if let subtitle {
                        Text(subtitle)
                            .font(.footnote)
                            .foregroundStyle(.ybTextSecondary)
                    }
                }
            }
            .tint(.ybPrimary)
        }
        .padding(.horizontal, YBSpace.s4)
        .padding(.vertical, 10)
        .frame(minHeight: 52)
    }
}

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
                        CategoryBadge(category: category)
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
    NavigationStack { SettingsView() }
        .environment(AppStore())
        .environment(Router())
}
