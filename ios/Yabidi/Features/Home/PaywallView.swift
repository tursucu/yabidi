import StoreKit
import SwiftUI

/// `YbPaywall`: yabidi Premium (tam sheet). Her yerden `router.present(.paywall)` ya da `yabidi://paywall` ile açılır.
/// Yalnızca var olan özellik satılır: asistanla sınırsız yazışma ve sesli sohbet. App Review 3.1.2:
/// - fiyat ve dönem App Store'dan gelir (`Product.displayPrice`, abonelik dönemi); koda fiyat yazılmaz;
/// - otomatik yenileme, ücretin alınması ve iptal açıkça yazılır;
/// - deneme koşulları yalnızca yıllıkta ve App Store uygun derse (`isEligibleForIntroOffer`) görünür;
/// - "Satın alımları geri yükle", Kullanım Koşulları ve Gizlilik Politikası bağlantıları vardır.
/// Satın alma StoreKit 2 ile yapılır; hakkı sunucu verir (`SubscriptionService`). Premium açılınca sheet kapanır.
struct PaywallView: View {
    @Environment(AppStore.self) private var store
    @Environment(Router.self) private var router
    @Environment(\.dismiss) private var dismiss

    @State private var selectedID = Self.initialProductID
    @State private var notice: PaywallNotice?
    @State private var isShowingNotice = false
    @State private var purchaseFeedback = 0
    /// Ekran açıkken Premium açılırsa (satın alma, geri yükleme, onaylanan "Satın Almayı Sor") gösterilecek bant.
    @State private var successMessage = String(localized: "Premium açıldı")

    static let termsURL = URL(string: "https://yabidi.com/terms")!
    static let privacyURL = URL(string: "https://yabidi.com/privacy")!

    /// Açılışta seçili plan: yıllık. DEBUG'da inceleme ekran görüntüsü için `ybPaywallPlan` (ürün kimliği) ile seçilir.
    private static var initialProductID: String {
        #if DEBUG
        if let id = UserDefaults.standard.string(forKey: "ybPaywallPlan"), SubscriptionService.productIDs.contains(id) { return id }
        #endif
        return SubscriptionService.yearlyID
    }

    private var subscriptions: SubscriptionService { .shared }
    private var busy: Bool { subscriptions.isPurchasing || subscriptions.isRestoring }
    private var selected: Product? { subscriptions.products.first { $0.id == selectedID } ?? subscriptions.products.first }
    /// Premium zaten açık (sunucunun kararı).
    private var isPremium: Bool { store.isPremium }

    var body: some View {
        NavigationStack {
            ScrollView {
                VStack(alignment: .leading, spacing: 18) {
                    header
                    Text("Yapay zekâ asistanında aylık mesaj sınırı yok: yazarak ya da sesle.")
                        .font(.body)
                        .foregroundStyle(.ybTextSecondary)
                        .fixedSize(horizontal: false, vertical: true)
                    benefits
                    if isPremium {
                        activeCard
                    } else {
                        plans
                    }
                }
                .padding(.horizontal, YBSpace.s4)
                .padding(.top, YBSpace.s5)
                .padding(.bottom, YBSpace.s4)
            }
            .scrollBounceBehavior(.basedOnSize)
            .background(Color.ybBg.ignoresSafeArea())
            .safeAreaInset(edge: .bottom, spacing: 0) { dock }
            .toolbar(.hidden, for: .navigationBar)
        }
        .ybSheet(background: .ybBg)
        .interactiveDismissDisabled(busy)
        .sensoryFeedback(.selection, trigger: selectedID)
        .sensoryFeedback(.success, trigger: purchaseFeedback)
        .task {
            await subscriptions.loadProducts()
            await subscriptions.refresh()
        }
        .onChange(of: isPremium) { was, now in
            guard now, !was else { return }
            purchaseFeedback += 1
            dismiss()
            router.showToast(successMessage)
        }
        .alert(notice?.title ?? Text(verbatim: ""), isPresented: $isShowingNotice, presenting: notice) { _ in
            Button("Tamam", role: .cancel) {}
        } message: { notice in
            notice.message
        }
    }

    // MARK: - Başlık ve avantajlar

    private var header: some View {
        HStack(spacing: 10) {
            YBMark(size: 28)
            Text(verbatim: "yabidi Premium")
                .font(.ybTitle1)
                .foregroundStyle(.ybText)
                .accessibilityAddTraits(.isHeader)
                .frame(maxWidth: .infinity, alignment: .leading)
            Button {
                dismiss()
            } label: {
                Image(systemName: "xmark")
                    .font(.system(size: 14, weight: .semibold))
                    .foregroundStyle(.ybText)
                    .frame(width: 36, height: 36)
                    .background(.ybSurface2, in: Circle())
                    .frame(width: YBSize.touchMin, height: YBSize.touchMin)
                    .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .disabled(busy)
            .accessibilityLabel("Kapat")
        }
    }

    /// Yalnızca uygulamada var olan özellik satılır (App Review 2.3 ve 3.1.2): asistanda aylık sınır yok, yazılı ve
    /// sesli. Ücretsizde kalanlar da söylenir (docs/launch/app-review.md §9).
    private var benefits: some View {
        VStack(alignment: .leading, spacing: YBSpace.s3) {
            YBBenefitRow(systemImage: "text.bubble", text: Text("Asistana istediğin kadar yaz"))
            YBBenefitRow(systemImage: "waveform", text: Text("Asistanla istediğin kadar sesli konuş"))
            Text("Diğer her şey ücretsiz kalır: bütçeler, hedefler, borç planı, hatırlatmalar. Ücretsiz planda asistan ayda \(freeLimit) mesaj.")
                .font(.footnote)
                .foregroundStyle(.ybTextSecondary)
                .fixedSize(horizontal: false, vertical: true)
        }
        .padding(.top, YBSpace.s1)
    }

    /// Ücretsiz planın aylık mesaj sınırı: sunucunun değeri (`me.aiQuota.limit`).
    private var freeLimit: Int { subscriptions.entitlement?.aiQuota?.limit ?? store.aiMessagesLimit }

    // MARK: - Planlar

    @ViewBuilder
    private var plans: some View {
        switch subscriptions.productsState {
        case .loaded where !subscriptions.products.isEmpty:
            VStack(spacing: YBSpace.s4) {
                ForEach(subscriptions.products, id: \.id) { product in
                    planCard(product)
                }
            }
            .padding(.top, YBSpace.s2 + 11) // yıllık plan rozeti kartın üst kenarına taşar
        case .failed, .loaded:
            VStack(alignment: .leading, spacing: YBSpace.s3) {
                Text("Planlar yüklenemedi")
                    .font(.headline)
                    .foregroundStyle(.ybText)
                Text("App Store'a ulaşılamadı. Bağlantını kontrol edip tekrar dene.")
                    .font(.subheadline)
                    .foregroundStyle(.ybTextSecondary)
                    .fixedSize(horizontal: false, vertical: true)
                Button("Tekrar dene") { Task { await subscriptions.loadProducts() } }
                    .buttonStyle(.yb(.secondary, size: .block))
            }
            .padding(YBSpace.s4)
            .ybCard(padding: 0)
        case .idle, .loading:
            HStack {
                Spacer()
                ProgressView()
                    .accessibilityLabel("Planlar yükleniyor")
                Spacer()
            }
            .frame(minHeight: 150)
        }
    }

    private func planCard(_ product: Product) -> some View {
        let isSelected = selected?.id == product.id
        let isYearly = product.id == SubscriptionService.yearlyID
        return Button {
            selectedID = product.id
        } label: {
            HStack(spacing: YBSpace.s3) {
                YBRadio(isOn: isSelected)
                VStack(alignment: .leading, spacing: 2) {
                    Text(isYearly ? "Yıllık" : "Aylık")
                        .font(.headline)
                        .foregroundStyle(.ybText)
                    planSubtitle(product)
                        .font(.footnote)
                        .foregroundStyle(.ybTextSecondary)
                }
                .frame(maxWidth: .infinity, alignment: .leading)
                VStack(alignment: .trailing, spacing: 2) {
                    Text(verbatim: product.displayPrice)
                        .ybAmountSmall()
                        .foregroundStyle(.ybText)
                    Text(verbatim: "/ " + Self.unitName(product))
                        .font(.footnote)
                        .foregroundStyle(.ybTextSecondary)
                }
                .multilineTextAlignment(.trailing)
            }
            .padding(.horizontal, YBSpace.s4)
            .padding(.vertical, 14)
            .ybSelectable(isSelected: isSelected)
            .overlay(alignment: .topTrailing) {
                if isYearly {
                    YBBadge(text: String(localized: "En avantajlı"), tone: .premium)
                        .offset(x: -14, y: -11)
                }
            }
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .allowsHitTesting(!busy)
        .accessibilityElement(children: .combine)
        .accessibilityAddTraits(isSelected ? .isSelected : [])
    }

    /// "7 gün ücretsiz, sonra her yıl yenilenir" / "Her ay yenilenir".
    private func planSubtitle(_ product: Product) -> Text {
        let renews = product.id == SubscriptionService.yearlyID ? Text("Her yıl yenilenir") : Text("Her ay yenilenir")
        if subscriptions.showsTrial(for: product), let trial = SubscriptionService.freeTrial(of: product) {
            return Text("\(Self.durationText(trial)) ücretsiz, sonra her yıl yenilenir")
        }
        return renews
    }

    /// Premium açıkken planların yerine: durum ve App Store'daki abonelik yönetimi (iptal, plan değişikliği).
    private var activeCard: some View {
        HStack(spacing: YBSpace.s3) {
            IconTile(systemImage: "crown.fill", primary: true, size: 32)
            VStack(alignment: .leading, spacing: 2) {
                Text("Premium açık")
                    .font(.headline)
                    .foregroundStyle(.ybText)
                Text("Aboneliğini App Store'dan yönetebilir ya da planını değiştirebilirsin.")
                    .font(.footnote)
                    .foregroundStyle(.ybTextSecondary)
                    .fixedSize(horizontal: false, vertical: true)
            }
            .frame(maxWidth: .infinity, alignment: .leading)
        }
        .padding(.horizontal, YBSpace.s4)
        .padding(.vertical, 14)
        .ybCard(padding: 0)
        .accessibilityElement(children: .combine)
    }

    // MARK: - Alt bölüm

    private var dock: some View {
        VStack(spacing: YBSpace.s2) {
            Button(action: primaryAction) {
                HStack(spacing: YBSpace.s2) {
                    if subscriptions.isPurchasing {
                        ProgressView()
                            .tint(.ybOnPrimary)
                        Text("Başlatılıyor…")
                    } else {
                        primaryTitle
                    }
                }
            }
            .buttonStyle(.yb(.primary, size: .block))
            .disabled(!isPremium && selected == nil)
            .allowsHitTesting(!busy)

            if !isPremium, let product = selected {
                disclosure(product)
                    .font(.footnote)
                    .foregroundStyle(.ybTextSecondary)
                    .multilineTextAlignment(.center)
                    .fixedSize(horizontal: false, vertical: true)
            }

            ViewThatFits(in: .horizontal) {
                HStack(spacing: 6) {
                    restoreLink
                    separatorDot
                    termsLink
                    separatorDot
                    privacyLink
                }
                VStack(spacing: 0) {
                    restoreLink
                    HStack(spacing: 6) {
                        termsLink
                        separatorDot
                        privacyLink
                    }
                }
            }
            .font(.footnote.weight(.semibold))
        }
        .padding(.horizontal, YBSpace.s4)
        .padding(.top, YBSpace.s2)
        .background(Color.ybBg)
    }

    private var primaryTitle: Text {
        if isPremium { return Text("Aboneliği yönet") }
        guard let product = selected else { return Text("Premium'a geç") }
        if subscriptions.showsTrial(for: product), let trial = SubscriptionService.freeTrial(of: product) {
            return Text("\(Self.durationText(trial)) ücretsiz dene")
        }
        return product.id == SubscriptionService.yearlyID ? Text("Yıllık aboneliği başlat") : Text("Aylık aboneliği başlat")
    }

    /// Fiyat, dönem, otomatik yenileme ve iptal (App Review 3.1.2, docs/launch/app-review.md §9). Fiyat yalnızca
    /// App Store'dan (`displayPrice`).
    private func disclosure(_ product: Product) -> Text {
        let price = product.displayPrice
        let charge: Text
        if subscriptions.showsTrial(for: product), let trial = SubscriptionService.freeTrial(of: product) {
            charge = Text("\(Self.durationText(trial)) ücretsiz deneme bitince yıllık \(price) Apple hesabından alınır. Denemenin bitmesinden en az 24 saat önce iptal edersen ücret alınmaz.")
        } else if product.id == SubscriptionService.yearlyID {
            charge = Text("Onayladığında yıllık \(price) Apple hesabından alınır.")
        } else {
            charge = Text("Onayladığında aylık \(price) Apple hesabından alınır.")
        }
        let cycle = product.id == SubscriptionService.yearlyID ? Text("her yıl") : Text("her ay")
        return Text("\(charge) Dönem bitmeden en az 24 saat önce iptal etmezsen abonelik \(cycle) aynı fiyatla otomatik yenilenir. Ayarlar › adın › Abonelikler bölümünden yönetebilir ya da iptal edebilirsin.")
    }

    private var restoreLink: some View {
        Button(action: restore) {
            if subscriptions.isRestoring {
                Text("Geri yükleniyor…")
            } else {
                Text("Satın alımları geri yükle")
            }
        }
        .buttonStyle(.plain)
        .foregroundStyle(.ybPrimary)
        .frame(minHeight: YBSize.touchMin)
        .allowsHitTesting(!busy)
    }

    private var termsLink: some View {
        Link(destination: Self.termsURL) {
            Text("Kullanım Koşulları")
        }
        .foregroundStyle(.ybPrimary)
        .frame(minHeight: YBSize.touchMin)
    }

    private var privacyLink: some View {
        Link(destination: Self.privacyURL) {
            Text("Gizlilik Politikası")
        }
        .foregroundStyle(.ybPrimary)
        .frame(minHeight: YBSize.touchMin)
    }

    private var separatorDot: some View {
        Text(verbatim: "·")
            .foregroundStyle(.ybTextSecondary)
            .accessibilityHidden(true)
    }

    // MARK: - Eylemler

    private func primaryAction() {
        guard !busy else { return }
        if isPremium {
            Task { await subscriptions.showManageSubscriptions() }
            return
        }
        guard let product = selected else { return }
        successMessage = String(localized: "Premium açıldı")
        Task {
            switch await subscriptions.purchase(product) {
            case .purchased, .cancelled:
                break // Premium açılınca sheet kendiliğinden kapanır (onChange).
            case .pending:
                show(.pending)
            case .signInRequired:
                show(.signInRequired)
            case .otherAccount:
                show(.otherAccount)
            case .notVerifiedYet:
                show(.notVerifiedYet)
            case .failed(let message):
                show(.failed(message))
            }
        }
    }

    private func restore() {
        guard !busy else { return }
        successMessage = String(localized: "Premium geri yüklendi")
        Task {
            switch await subscriptions.restore() {
            case .restored, .cancelled:
                break
            case .nothingFound:
                show(.nothingFound)
            case .otherAccount:
                show(.otherAccount)
            case .signInRequired:
                show(.signInRequired)
            case .failed(let message):
                show(.failed(message))
            }
        }
    }

    private func show(_ notice: PaywallNotice) {
        self.notice = notice
        isShowingNotice = true
    }

    // MARK: - Dönem metinleri

    /// Dönem birimi: "yıl", "ay"; birden çoksa "3 ay".
    static func unitName(_ product: Product) -> String {
        guard let period = product.subscription?.subscriptionPeriod else { return "" }
        let unit = switch period.unit {
        case .day: String(localized: "gün")
        case .week: String(localized: "hafta")
        case .month: String(localized: "ay")
        case .year: String(localized: "yıl")
        @unknown default: ""
        }
        return period.value == 1 ? unit : "\(period.value) \(unit)"
    }

    /// Deneme süresi: haftalar gün olarak ("7 gün"), diğerleri birimiyle ("1 ay").
    static func durationText(_ period: Product.SubscriptionPeriod) -> String {
        switch period.unit {
        case .day: String(localized: "\(period.value) gün")
        case .week: String(localized: "\(period.value * 7) gün")
        case .month: String(localized: "\(period.value) ay")
        case .year: String(localized: "\(period.value) yıl")
        @unknown default: String(localized: "\(period.value) gün")
        }
    }
}

// MARK: - Bilgi pencereleri

private enum PaywallNotice {
    case pending, signInRequired, otherAccount, notVerifiedYet, nothingFound
    case failed(String)

    var title: Text {
        switch self {
        case .pending: Text("Onay bekleniyor")
        case .signInRequired: Text("Önce giriş yap")
        case .otherAccount: Text("Abonelik başka bir hesapta")
        case .notVerifiedYet: Text("Satın alma doğrulanıyor")
        case .nothingFound: Text("Geri yüklenecek satın alım yok")
        case .failed: Text("İşlem tamamlanamadı")
        }
    }

    var message: Text {
        switch self {
        case .pending:
            Text("Satın alma onaylanınca Premium kendiliğinden açılır.")
        case .signInRequired:
            Text("Premium hesabına bağlanır. Satın almak için yabidi hesabınla giriş yap.")
        case .otherAccount:
            Text("Bu Apple hesabındaki yabidi Premium başka bir yabidi hesabına bağlı. O hesapla giriş yaparak kullanabilirsin.")
        case .notVerifiedYet:
            Text("App Store satın almayı tamamladı. Sunucuya ulaşınca Premium açılır; tekrar ödeme yapma.")
        case .nothingFound:
            Text("Bu Apple hesabıyla yapılmış etkin bir yabidi Premium aboneliği bulunamadı.")
        case .failed(let message):
            Text(verbatim: message)
        }
    }
}

#Preview {
    Color.ybBg
        .sheet(isPresented: .constant(true)) {
            PaywallView()
                .environment(AppStore(mode: .demo))
                .environment(Router())
        }
}
