import SwiftUI

/// `YbOnbGoals`: çoklu seçimli hedef kartları. Başlangıçta 1., 2. ve 4. seçili (tasarım betiği).
struct OnbGoalsStep: View {
    @Binding var selection: Set<Int>
    var onContinue: () -> Void

    var body: some View {
        OnbStepPage {
            OnbTitleBlock(title: Text(.onboardingGoalsTitle),
                          message: Text(.onboardingGoalsMessage))
            VStack(spacing: 10) {
                ForEach(Self.goals.indices, id: \.self) { i in
                    card(i)
                }
            }
        } dock: {
            Button(action: onContinue) {
                if selection.isEmpty {
                    Text(.onboardingGoalsContinueNone)
                } else {
                    Text(.onboardingGoalsContinueCount(selectedCount: selection.count))
                }
            }
            .buttonStyle(.yb(.primary, size: .block))
        }
        .sensoryFeedback(.selection, trigger: selection)
    }

    private func card(_ i: Int) -> some View {
        let goal = Self.goals[i]
        let isOn = selection.contains(i)
        return Button {
            if isOn { selection.remove(i) } else { selection.insert(i) }
        } label: {
            HStack(spacing: YBSpace.s3) {
                Image(systemName: goal.symbol)
                    .font(.system(size: 18, weight: .semibold))
                    .foregroundStyle(.ybPrimary)
                    .frame(width: 40, height: 40)
                    .background(.ybPrimarySoft, in: RoundedRectangle(cornerRadius: YBRadius.md, style: .continuous))
                    .accessibilityHidden(true)
                VStack(alignment: .leading, spacing: 2) {
                    Text(goal.title).font(.headline).foregroundStyle(.ybText)
                    Text(goal.subtitle).font(.footnote).foregroundStyle(.ybTextSecondary)
                }
                .frame(maxWidth: .infinity, alignment: .leading)
                .multilineTextAlignment(.leading)
                YBCheckbox(isOn: isOn)
            }
            .padding(.vertical, YBSpace.s3)
            .padding(.horizontal, 14)
            .ybSelectable(isSelected: isOn)
        }
        .buttonStyle(OnbPressStyle())
        .accessibilityElement(children: .combine)
        .accessibilityAddTraits(isOn ? [.isToggle, .isSelected] : [.isToggle])
    }

    private struct Goal {
        let symbol: String
        let title: LocalizedStringResource
        let subtitle: LocalizedStringResource
    }

    private static let goals: [Goal] = [
        Goal(symbol: "list.bullet.rectangle", title: .onboardingGoalsTrackSpendingTitle, subtitle: .onboardingGoalsTrackSpendingSubtitle),
        Goal(symbol: "chart.pie", title: .onboardingGoalsBudgetTitle, subtitle: .onboardingGoalsBudgetSubtitle),
        Goal(symbol: "banknote", title: .onboardingGoalsSaveTitle, subtitle: .onboardingGoalsSaveSubtitle),
        Goal(symbol: "creditcard", title: .onboardingGoalsPayOffDebtTitle, subtitle: .onboardingGoalsPayOffDebtSubtitle),
        Goal(symbol: "chart.line.uptrend.xyaxis", title: .onboardingGoalsInvestmentsTitle, subtitle: .onboardingGoalsInvestmentsSubtitle),
    ]
}

#Preview {
    @Previewable @State var selection: Set<Int> = [0, 1, 3]
    OnbGoalsStep(selection: $selection, onContinue: {})
        .background(Color.ybBg)
        .environment(AppStore(mode: .demo))
        .environment(Router())
}
