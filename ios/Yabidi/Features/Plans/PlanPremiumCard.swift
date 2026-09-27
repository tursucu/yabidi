import SwiftUI

/// Birden çok borcun planı Premium'dayken (ücretsiz plan, 2+ açık borç; sunucunun `debts.planLocked`) planın yerinde duran
/// kart: başlık, Premium'un borç planına kattıkları ve ödeme ekranını açan düğme. Borç listesi, ödemeler ve hatırlatmalar
/// ücretsiz kalır; kart bunu da söyler. Tasarım dilindeki parçalardan kurulur (`IconTile`, `YBBenefitRow`, `.yb(.primary)`).
struct PlanPremiumCard: View {
    @Environment(Router.self) private var router

    var body: some View {
        VStack(alignment: .leading, spacing: YBSpace.s3) {
            HStack(alignment: .top, spacing: YBSpace.s3) {
                IconTile(systemImage: "crown.fill", primary: true, size: 32)
                VStack(alignment: .leading, spacing: 2) {
                    Text(.debtsPremiumTitle)
                        .font(.headline)
                        .foregroundStyle(.ybText)
                        .accessibilityAddTraits(.isHeader)
                    Text(.debtsPremiumMessage)
                        .font(.subheadline)
                        .foregroundStyle(.ybTextSecondary)
                }
                .frame(maxWidth: .infinity, alignment: .leading)
                .fixedSize(horizontal: false, vertical: true)
            }
            YBBenefitRow(systemImage: "list.number", text: Text(.debtsPremiumBenefitOrder))
            YBBenefitRow(systemImage: "calendar", text: Text(.debtsPremiumBenefitTimeline))
            YBBenefitRow(systemImage: "chart.line.downtrend.xyaxis", text: Text(.debtsPremiumBenefitSimulation))
            Button {
                router.present(.paywall(.debtPlan))
            } label: {
                Text(.debtsPremiumAction)
            }
            .buttonStyle(.yb(.primary, size: .block))
            .padding(.top, YBSpace.s1)
            Text(.debtsPremiumFreeNote)
                .font(.footnote)
                .foregroundStyle(.ybTextSecondary)
                .fixedSize(horizontal: false, vertical: true)
        }
        .ybCard(large: true)
    }
}

#Preview {
    YBPage { PlanPremiumCard() }
        .environment(Router())
}
