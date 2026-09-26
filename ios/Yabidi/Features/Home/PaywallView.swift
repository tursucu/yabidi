import SwiftUI

/// `YbPaywall`: Premium planları (tam sheet). Yıllık / aylık seçim, 7 gün deneme, geri yükleme ve yasal bağlantılar.
/// Satın alma mock: ~1 sn sonra `store.isPremium = true`, sheet kapanır, "Premium açıldı" bandı görünür.
struct PaywallView: View {
    @Environment(AppStore.self) private var store
    @Environment(Router.self) private var router
    @Environment(\.dismiss) private var dismiss

    @State private var plan: HomePaywallPlan = .yearly
    @State private var isPurchasing = false
    @State private var isRestoring = false
    @State private var restoreResult: HomeRestoreResult = .nothingFound
    @State private var isShowingRestoreResult = false
    @State private var purchaseFeedback = 0

    var body: some View {
        NavigationStack {
            ScrollView {
                VStack(alignment: .leading, spacing: 18) {
                    header
                    Text("Belgelerini sınırsız okut, her para biriminde takip et.")
                        .font(.body)
                        .foregroundStyle(.ybTextSecondary)
                        .fixedSize(horizontal: false, vertical: true)
                    benefits
                    VStack(spacing: YBSpace.s4) {
                        planCard(.yearly)
                        planCard(.monthly)
                    }
                    .padding(.top, YBSpace.s2 + 11) // yıllık plan rozeti kartın üst kenarına taşar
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
        .presentationDragIndicator(.visible)
        .presentationCornerRadius(YBRadius.sheet)
        .presentationBackground(Color.ybBg)
        .interactiveDismissDisabled(isPurchasing)
        .sensoryFeedback(.selection, trigger: plan)
        .sensoryFeedback(.success, trigger: purchaseFeedback)
        .alert(restoreResult.title, isPresented: $isShowingRestoreResult) {
            Button("Tamam", role: .cancel) {}
        } message: {
            restoreResult.message
        }
    }

    // MARK: - Başlık ve avantajlar

    private var header: some View {
        HStack(spacing: 10) {
            YBMark(size: 28)
            Text("Premium")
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
            .disabled(isPurchasing)
            .accessibilityLabel("Kapat")
        }
    }

    private var benefits: some View {
        VStack(alignment: .leading, spacing: YBSpace.s3) {
            benefit("doc.text", "Sınırsız fiş, fatura ve ekstre okuma")
            benefit("globe", "Çoklu para birimi ve güncel kur")
            benefit("chart.line.uptrend.xyaxis", "Gelişmiş simülasyon ve raporlar")
            benefit("lock", "iCloud yedekleme")
        }
        .padding(.top, YBSpace.s1)
    }

    private func benefit(_ symbol: String, _ text: LocalizedStringKey) -> some View {
        HStack(alignment: .top, spacing: YBSpace.s3) {
            IconTile(systemImage: symbol, primary: true, size: 32)
            Text(text)
                .font(.subheadline)
                .foregroundStyle(.ybText)
                .padding(.top, 6)
                .fixedSize(horizontal: false, vertical: true)
        }
    }

    // MARK: - Planlar

    private func planCard(_ option: HomePaywallPlan) -> some View {
        let isSelected = plan == option
        return Button {
            plan = option
        } label: {
            HStack(spacing: YBSpace.s3) {
                YBRadio(isOn: isSelected)
                VStack(alignment: .leading, spacing: 2) {
                    Text(option.title)
                        .font(.headline)
                        .foregroundStyle(.ybText)
                    Text(option.subtitle)
                        .font(.footnote)
                        .foregroundStyle(.ybTextSecondary)
                }
                .frame(maxWidth: .infinity, alignment: .leading)
                VStack(alignment: .trailing, spacing: 2) {
                    option.priceText
                        .ybAmountSmall()
                        .foregroundStyle(.ybText)
                    if option == .yearly {
                        Text("ayda \(Fmt.money(HomePaywallPlan.yearlyMonthlyEquivalent))")
                            .font(.footnote)
                            .monospacedDigit()
                            .foregroundStyle(.ybTextSecondary)
                    }
                }
                .multilineTextAlignment(.trailing)
            }
            .padding(.horizontal, YBSpace.s4)
            .padding(.vertical, 14)
            .background(isSelected ? Color.ybPrimarySoft : Color.ybSurface,
                        in: RoundedRectangle(cornerRadius: YBRadius.lg, style: .continuous))
            .overlay {
                RoundedRectangle(cornerRadius: YBRadius.lg, style: .continuous)
                    .strokeBorder(isSelected ? Color.ybPrimary : Color.ybBorder, lineWidth: isSelected ? 2 : 1)
            }
            .overlay(alignment: .topTrailing) {
                if option == .yearly {
                    YBBadge(text: String(localized: "\(Fmt.percent(HomePaywallPlan.yearlyDiscount * 100)) indirim"), tone: .premium)
                        .offset(x: -14, y: -11)
                }
            }
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .allowsHitTesting(!isPurchasing)
        .accessibilityAddTraits(isSelected ? .isSelected : [])
    }

    // MARK: - Alt bölüm

    private var dock: some View {
        VStack(spacing: YBSpace.s2) {
            Button(action: purchase) {
                HStack(spacing: YBSpace.s2) {
                    if isPurchasing {
                        ProgressView()
                            .tint(.ybOnPrimary)
                        Text("Başlatılıyor…")
                    } else if plan == .yearly {
                        Text("7 gün ücretsiz dene")
                    } else {
                        Text("Aylık aboneliği başlat")
                    }
                }
            }
            .buttonStyle(.yb(.primary, size: .block))
            .allowsHitTesting(!isPurchasing)

            Group {
                if plan == .yearly {
                    Text("Deneme bitince yıllık \(Fmt.money(HomePaywallPlan.yearlyPrice)) alınır. App Store’dan istediğin zaman iptal edebilirsin.")
                } else {
                    Text("Her ay \(Fmt.money(HomePaywallPlan.monthlyPrice)) alınır. App Store’dan istediğin zaman iptal edebilirsin.")
                }
            }
            .font(.footnote)
            .foregroundStyle(.ybTextSecondary)
            .multilineTextAlignment(.center)
            .fixedSize(horizontal: false, vertical: true)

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

    private var restoreLink: some View {
        Button(action: restore) {
            if isRestoring {
                Text("Geri yükleniyor…")
            } else {
                Text("Satın alımları geri yükle")
            }
        }
        .buttonStyle(.plain)
        .foregroundStyle(.ybPrimary)
        .frame(minHeight: YBSize.touchMin)
        .allowsHitTesting(!isRestoring && !isPurchasing)
    }

    private var termsLink: some View {
        NavigationLink {
            HomeInfoPage(topic: .terms)
        } label: {
            Text("Koşullar")
        }
        .buttonStyle(.plain)
        .foregroundStyle(.ybPrimary)
        .frame(minHeight: YBSize.touchMin)
    }

    private var privacyLink: some View {
        NavigationLink {
            HomeInfoPage(topic: .privacy)
        } label: {
            Text("Gizlilik")
        }
        .buttonStyle(.plain)
        .foregroundStyle(.ybPrimary)
        .frame(minHeight: YBSize.touchMin)
    }

    private var separatorDot: some View {
        Text(verbatim: "·")
            .foregroundStyle(.ybTextSecondary)
            .accessibilityHidden(true)
    }

    // MARK: - Eylemler

    /// Mock satın alma: butonda spinner, ~1 sn sonra Premium açılır.
    private func purchase() {
        guard !isPurchasing else { return }
        isPurchasing = true
        Task {
            try? await Task.sleep(for: .seconds(1))
            store.isPremium = true
            purchaseFeedback += 1
            isPurchasing = false
            dismiss()
            router.showToast(String(localized: "Premium açıldı"))
        }
    }

    private func restore() {
        guard !isRestoring else { return }
        isRestoring = true
        Task {
            try? await Task.sleep(for: .seconds(1))
            isRestoring = false
            restoreResult = store.isPremium ? .alreadyActive : .nothingFound
            isShowingRestoreResult = true
        }
    }
}

// MARK: - Plan verisi

private enum HomePaywallPlan: Hashable {
    case yearly, monthly

    /// Örnek fiyatlar (gerçekleri App Store Connect'ten gelecek).
    static let yearlyPrice = Decimal(string: "799.99") ?? 0
    static let monthlyPrice = Decimal(string: "99.99") ?? 0

    /// "ayda 66,67 ₺"
    static var yearlyMonthlyEquivalent: Decimal { (yearlyPrice / 12).rounded(2) }

    /// Aylık plana göre yıllık indirim oranı (0,33).
    static var yearlyDiscount: Double {
        let fullYear = monthlyPrice * 12
        return fullYear > 0 ? (1 - yearlyPrice / fullYear).doubleValue : 0
    }

    var title: LocalizedStringKey {
        switch self {
        case .yearly: "Yıllık"
        case .monthly: "Aylık"
        }
    }

    var subtitle: LocalizedStringKey {
        switch self {
        case .yearly: "7 gün ücretsiz"
        case .monthly: "İstediğin zaman iptal"
        }
    }

    /// "799,99 ₺ / yıl"
    var priceText: Text {
        switch self {
        case .yearly: Text("\(Fmt.money(Self.yearlyPrice)) / yıl")
        case .monthly: Text("\(Fmt.money(Self.monthlyPrice)) / ay")
        }
    }
}

private enum HomeRestoreResult {
    case alreadyActive, nothingFound

    var title: Text {
        switch self {
        case .alreadyActive: Text("Premium zaten açık")
        case .nothingFound: Text("Geri yüklenecek satın alım yok")
        }
    }

    var message: Text {
        switch self {
        case .alreadyActive: Text("Bu Apple hesabındaki abonelik bu cihazda etkin.")
        case .nothingFound: Text("Bu Apple hesabıyla yapılmış bir yabidi Premium aboneliği bulunamadı.")
        }
    }
}

#Preview {
    Color.ybBg
        .sheet(isPresented: .constant(true)) {
            PaywallView()
                .environment(AppStore())
                .environment(Router())
        }
}
