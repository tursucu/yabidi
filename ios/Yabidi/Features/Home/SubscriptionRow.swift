import SwiftUI

/// Ayarlar › abonelik: planı ve yenileme tarihini gösterir. Plan sunucunun kararıdır (`me.plan`, `SubscriptionService`);
/// telefon hesaplamaz. Premium'da "Aboneliği yönet" App Store'un abonelik sayfasını açar (`showManageSubscriptions`:
/// iptal, aylık ↔ yıllık); ücretsizde bant ödeme ekranını açar (`router.present(.paywall())`).
struct SubscriptionRow: View {
    @Environment(AppStore.self) private var store
    @Environment(Router.self) private var router

    private var subscriptions: SubscriptionService { .shared }

    var body: some View {
        Group {
            if store.isPremium {
                premium
            } else {
                free
            }
        }
        .task { await subscriptions.refresh() }
    }

    // MARK: - Premium

    private var premium: some View {
        YBList {
            HStack(spacing: YBSpace.s3) {
                IconTile(systemImage: "crown.fill", primary: true, size: 32)
                VStack(alignment: .leading, spacing: 2) {
                    Text(verbatim: "yabidi Premium")
                        .font(.headline)
                        .foregroundStyle(.ybText)
                    if let detail {
                        detail
                            .font(.footnote)
                            .foregroundStyle(.ybTextSecondary)
                            .fixedSize(horizontal: false, vertical: true)
                    }
                }
                .frame(maxWidth: .infinity, alignment: .leading)
                badge
            }
            .padding(.horizontal, YBSpace.s4)
            .padding(.vertical, 14)
            .accessibilityElement(children: .combine)

            Button {
                Task { await subscriptions.showManageSubscriptions() }
            } label: {
                YBSettingsRow(.paywallCtaManage, systemImage: "creditcard")
            }
            .buttonStyle(.ybRow)
            .accessibilityHint(.subscriptionManageHint)
        }
    }

    private var subscription: SubscriptionEntitlement.Subscription? { subscriptions.entitlement?.subscription }

    /// "Yıllık · Yenileme: 27 Eyl 2027", "Deneme · Yıllık plan başlangıcı: 4 Eki 2026", "Aylık · Bitiş: …".
    private var detail: Text? {
        guard let sub = subscription else { return nil }
        let plan = sub.productID == SubscriptionService.yearlyID
            ? String(localized: .paywallPlanYearlyTitle) : String(localized: .paywallPlanMonthlyTitle)
        let date = Fmt.dayMonthYear(sub.expiresAt)
        switch sub.status {
        case .gracePeriod:
            let until = Fmt.dayMonthYear(sub.gracePeriodExpiresAt ?? sub.expiresAt)
            return Text(.subscriptionDetailGracePeriod(date: until))
        case .active where sub.isTrial && sub.willRenew:
            return Text(.subscriptionDetailTrialRenews(date: date))
        case .active where sub.isTrial:
            return Text(.subscriptionDetailTrialEnds(date: date))
        case .active where sub.willRenew:
            return Text(.subscriptionDetailRenews(plan: plan, date: date))
        default:
            return Text(.subscriptionDetailEnds(plan: plan, date: date))
        }
    }

    @ViewBuilder
    private var badge: some View {
        switch subscription?.status {
        case .gracePeriod?:
            YBBadge(text: .subscriptionBadgePaymentIssue, systemImage: "exclamationmark", tone: .warning)
        case .active? where subscription?.isTrial == true:
            YBBadge(text: .subscriptionBadgeTrial, tone: .ai)
        default:
            YBBadge(text: .settingsPremiumActiveBadge, systemImage: "checkmark", tone: .positive)
        }
    }

    // MARK: - Ücretsiz

    private var free: some View {
        Button {
            router.present(.paywall())
        } label: {
            HStack(spacing: YBSpace.s3) {
                Image(systemName: "crown")
                    .font(.system(size: 20, weight: .semibold))
                    .accessibilityHidden(true)
                VStack(alignment: .leading, spacing: 2) {
                    Text(verbatim: "yabidi Premium")
                        .font(.headline)
                    Text(.subscriptionFreeBenefits)
                        .font(.footnote)
                        .opacity(0.85)
                    // Kotadan muaf hesapta (App Review inceleme hesabı, ücretsiz plan) sayaç yerine "sınır yok".
                    Group {
                        if store.aiMessagesUnlimited {
                            Text(.subscriptionFreeUnlimitedMessages)
                        } else {
                            Text(.subscriptionFreeQuota(used: quotaUsed, limit: quotaLimit))
                        }
                    }
                    .font(.footnote)
                    .monospacedDigit()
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
        .buttonStyle(SubscriptionBannerStyle())
        .accessibilityHint(.settingsPremiumHint)
    }

    /// Bu ayki mesaj sayısı ve sınır: sunucunun değeri (`me.aiQuota`); yüklenmediyse finans görünümündeki sayaç.
    private var quotaUsed: Int { subscriptions.entitlement?.aiQuota?.used ?? store.aiMessagesUsed }
    private var quotaLimit: Int { subscriptions.entitlement?.aiQuota?.limit ?? store.aiMessagesLimit }
}

/// Premium bandı: `primary` zemin, basılıyken `primary-pressed`.
private struct SubscriptionBannerStyle: ButtonStyle {
    func makeBody(configuration: Configuration) -> some View {
        configuration.label
            .background(configuration.isPressed ? Color.ybPrimaryPressed : Color.ybPrimary,
                        in: RoundedRectangle(cornerRadius: YBRadius.lg, style: .continuous))
    }
}

#Preview {
    YBPage { SubscriptionRow() }
        .environment(AppStore(mode: .demo))
        .environment(Router())
}
