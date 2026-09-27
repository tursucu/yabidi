import StoreKit
import SwiftUI

/// `YbPaywall`: yabidi Premium (tam sheet). Her yerden `router.present(.paywall())` ya da `yabidi://paywall` ile açılır;
/// Premium'a ait bir özellikten açılınca (`.paywall(.goals)`, `.paywall(.debtPlan)`) nedeni üstte yazar.
/// Yalnızca var olan özellik satılır (kurucu kararı, 27 Eylül 2026): asistanla sınırsız yazışma ve sesli sohbet, sınırsız
/// hedef, birden çok borcun birlikte planı; altta ücretsiz planın tam özeti. App Review 3.1.2:
/// - fiyat ve dönem App Store'dan gelir (`Product.displayPrice`, abonelik dönemi); koda fiyat yazılmaz;
/// - otomatik yenileme, ücretin alınması ve iptal açıkça yazılır;
/// - deneme koşulları yalnızca yıllıkta ve App Store uygun derse (`isEligibleForIntroOffer`) görünür;
/// - "Satın alımları geri yükle", Kullanım Koşulları ve Gizlilik Politikası bağlantıları vardır.
/// Satın alma StoreKit 2 ile yapılır; hakkı sunucu verir (`SubscriptionService`). Premium açılınca sheet kapanır.
struct PaywallView: View {
    /// Ödeme ekranını açan Premium özelliği (hedef sınırı, birden çok borcun planı); genel girişte nil.
    var feature: PremiumFeature? = nil

    @Environment(AppStore.self) private var store
    @Environment(Router.self) private var router
    @Environment(\.dismiss) private var dismiss

    @State private var selectedID = Self.initialProductID
    @State private var notice: PaywallNotice?
    @State private var isShowingNotice = false
    @State private var purchaseFeedback = 0
    /// Ekran açıkken Premium açılırsa (satın alma, geri yükleme, onaylanan "Satın Almayı Sor") gösterilecek bant.
    @State private var successMessage = String(localized: .paywallToastActivated)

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
                    // Premium'a ait bir özellikten açıldıysa ve Premium kapalıysa nedeni: "Birden fazla açık hedef Premium'da."
                    if let feature, !isPremium {
                        YBBanner(tone: .info, text: feature.paywallReason)
                    }
                    Text(.paywallIntroLimits)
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
            Button(.commonOk, role: .cancel) {}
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
            .accessibilityLabel(.commonClose)
        }
    }

    /// Yalnızca uygulamada var olan özellik satılır (App Review 2.3 ve 3.1.2): asistanda aylık sınır yok (yazılı ve
    /// sesli), sınırsız hedef, birden çok borcun birlikte planı. Ücretsiz planın tam özeti altta (docs/launch/app-review.md §9).
    private var benefits: some View {
        VStack(alignment: .leading, spacing: YBSpace.s3) {
            YBBenefitRow(systemImage: "text.bubble", text: Text(.paywallBenefitAssistant))
            YBBenefitRow(systemImage: "target", text: Text(.paywallBenefitGoals))
            YBBenefitRow(systemImage: "creditcard", text: Text(.paywallBenefitDebtPlan))
            Text(.paywallFreePlanSummary(freeLimit: freeLimit))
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
                Text(.paywallPlansLoadFailedTitle)
                    .font(.headline)
                    .foregroundStyle(.ybText)
                Text(.paywallPlansLoadFailedMessage)
                    .font(.subheadline)
                    .foregroundStyle(.ybTextSecondary)
                    .fixedSize(horizontal: false, vertical: true)
                Button(.commonRetry) { Task { await subscriptions.loadProducts() } }
                    .buttonStyle(.yb(.secondary, size: .block))
            }
            .padding(YBSpace.s4)
            .ybCard(padding: 0)
        case .idle, .loading:
            HStack {
                Spacer()
                ProgressView()
                    .accessibilityLabel(.paywallPlansLoading)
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
                    Text(isYearly ? LocalizedStringResource.paywallPlanYearlyTitle : .paywallPlanMonthlyTitle)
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
                    YBBadge(text: .paywallPlanBestValueBadge, tone: .premium)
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
        if subscriptions.showsTrial(for: product), let trial = SubscriptionService.freeTrial(of: product) {
            return Text(.paywallPlanTrialThenYearly(duration: Self.durationText(trial)))
        }
        return product.id == SubscriptionService.yearlyID ? Text(.paywallPlanRenewsYearly) : Text(.paywallPlanRenewsMonthly)
    }

    /// Premium açıkken planların yerine: durum ve App Store'daki abonelik yönetimi (iptal, plan değişikliği).
    private var activeCard: some View {
        HStack(spacing: YBSpace.s3) {
            IconTile(systemImage: "crown.fill", primary: true, size: 32)
            VStack(alignment: .leading, spacing: 2) {
                Text(.paywallActiveTitle)
                    .font(.headline)
                    .foregroundStyle(.ybText)
                Text(.paywallActiveMessage)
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
                        Text(.paywallCtaStarting)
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
        if isPremium { return Text(.paywallCtaManage) }
        guard let product = selected else { return Text(.paywallCtaGoPremium) }
        if subscriptions.showsTrial(for: product), let trial = SubscriptionService.freeTrial(of: product) {
            return Text(.paywallCtaTryFree(duration: Self.durationText(trial)))
        }
        return product.id == SubscriptionService.yearlyID ? Text(.paywallCtaSubscribeYearly) : Text(.paywallCtaSubscribeMonthly)
    }

    /// Fiyat, dönem, otomatik yenileme ve iptal (App Review 3.1.2, docs/launch/app-review.md §9). Fiyat yalnızca
    /// App Store'dan (`displayPrice`).
    /// Ücret cümlesi ve yenileme cümlesi ayrı metinlerdir (her dilde tam cümle); aralarında bir boşluk.
    private func disclosure(_ product: Product) -> Text {
        let price = product.displayPrice
        let yearly = product.id == SubscriptionService.yearlyID
        let charge: String
        if subscriptions.showsTrial(for: product), let trial = SubscriptionService.freeTrial(of: product) {
            charge = String(localized: .paywallDisclosureTrial(duration: Self.durationText(trial), price: price))
        } else if yearly {
            charge = String(localized: .paywallDisclosureYearly(price: price))
        } else {
            charge = String(localized: .paywallDisclosureMonthly(price: price))
        }
        let renew = yearly ? String(localized: .paywallDisclosureRenewYearly) : String(localized: .paywallDisclosureRenewMonthly)
        return Text(verbatim: charge + " " + renew)
    }

    private var restoreLink: some View {
        Button(action: restore) {
            if subscriptions.isRestoring {
                Text(.paywallRestoreInProgress)
            } else {
                Text(.paywallRestoreButton)
            }
        }
        .buttonStyle(.plain)
        .foregroundStyle(.ybPrimary)
        .frame(minHeight: YBSize.touchMin)
        .allowsHitTesting(!busy)
    }

    private var termsLink: some View {
        Link(destination: Self.termsURL) {
            Text(.paywallLinkTerms)
        }
        .foregroundStyle(.ybPrimary)
        .frame(minHeight: YBSize.touchMin)
    }

    private var privacyLink: some View {
        Link(destination: Self.privacyURL) {
            Text(.paywallLinkPrivacy)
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
        successMessage = String(localized: .paywallToastActivated)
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
        successMessage = String(localized: .paywallToastRestored)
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

    /// Dönem birimi: "yıl", "ay" ("year", "month"); birden çoksa süre ("3 ay", "3 months").
    static func unitName(_ product: Product) -> String {
        guard let period = product.subscription?.subscriptionPeriod else { return "" }
        guard period.value == 1 else { return durationText(period) }
        return switch period.unit {
        case .day: String(localized: .paywallUnitDay)
        case .week: String(localized: .paywallUnitWeek)
        case .month: String(localized: .paywallUnitMonth)
        case .year: String(localized: .paywallUnitYear)
        @unknown default: ""
        }
    }

    /// Deneme süresi yerel ayarın süre biçimiyle: haftalar gün olarak ("7 gün", "7 days"), diğerleri birimiyle ("1 ay",
    /// "1 month").
    static func durationText(_ period: Product.SubscriptionPeriod) -> String {
        var components = DateComponents()
        switch period.unit {
        case .day: components.day = period.value
        case .week: components.day = period.value * 7
        case .month: components.month = period.value
        case .year: components.year = period.value
        @unknown default: components.day = period.value
        }
        let formatter = DateComponentsFormatter()
        var calendar = Calendar(identifier: .gregorian)
        calendar.locale = L10n.locale
        formatter.calendar = calendar
        formatter.unitsStyle = .full
        formatter.allowedUnits = [.day, .month, .year]
        return formatter.string(from: components) ?? ""
    }
}

// MARK: - Bilgi pencereleri

private enum PaywallNotice {
    case pending, signInRequired, otherAccount, notVerifiedYet, nothingFound
    case failed(String)

    var title: Text {
        switch self {
        case .pending: Text(.paywallNoticePendingTitle)
        case .signInRequired: Text(.paywallNoticeSignInTitle)
        case .otherAccount: Text(.paywallNoticeOtherAccountTitle)
        case .notVerifiedYet: Text(.paywallNoticeVerifyingTitle)
        case .nothingFound: Text(.paywallRestoreNothingFoundTitle)
        case .failed: Text(.paywallNoticeFailedTitle)
        }
    }

    var message: Text {
        switch self {
        case .pending:
            Text(.paywallNoticePendingMessage)
        case .signInRequired:
            Text(.paywallNoticeSignInMessage)
        case .otherAccount:
            Text(.paywallNoticeOtherAccountMessage)
        case .notVerifiedYet:
            Text(.paywallNoticeVerifyingMessage)
        case .nothingFound:
            Text(.paywallRestoreNothingFoundMessage)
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

#Preview("Hedef sınırı") {
    Color.ybBg
        .sheet(isPresented: .constant(true)) {
            PaywallView(feature: .goals)
                .environment(AppStore(mode: .demo))
                .environment(Router())
        }
}
