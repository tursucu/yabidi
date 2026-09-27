import SwiftUI

/// `YbGoals` · Hedefler: toplam birikim, hedef kartları (halka, aylık gereken tutar, "Para ekle"), tamamlanan hedef ve "Yeni hedef".
/// Ücretsiz planda en çok 1 açık hedef (sunucunun `goalsOverview.canAddGoal`): sınır doluyken "Yeni hedef" ödeme ekranını
/// açar, altında kilit notu durur. Var olan hedefler (sınırı aşsa da) düzenlenir, para eklenir.
struct PlanGoalsSection: View {
    @Environment(AppStore.self) private var store
    @Environment(Router.self) private var router

    var body: some View {
        VStack(alignment: .leading, spacing: YBSpace.s4) {
            if store.goals.isEmpty {
                YBEmptyState(systemImage: "target",
                             title: .goalsEmptyTitle,
                             message: .goalsEmptyMessage,
                             actionTitle: .goalsEmptyAction) {
                    router.presentNewGoal(store)
                }
                .ybCard()
            } else {
                totalCard
                ForEach(store.activeGoals) { goal in
                    PlanGoalCard(goal: goal)
                }
                ForEach(store.completedGoals) { goal in
                    PlanGoalCard(goal: goal)
                }
                Button {
                    router.presentNewGoal(store)
                } label: {
                    Label(.goalsNewGoalAction, systemImage: "plus")
                }
                .buttonStyle(.yb(.secondary, size: .block))
                // Ücretsiz planda hedef sınırı dolu (sunucu): dokununca ödeme ekranı açılır; önceden söylenir.
                if !store.canAddGoal {
                    YBStatusLine(symbol: "lock", text: Text(.goalsLimitNote))
                        .fixedSize(horizontal: false, vertical: true)
                        .frame(maxWidth: .infinity)
                        .multilineTextAlignment(.center)
                }
            }
        }
    }

    private var totalCard: some View {
        VStack(alignment: .leading, spacing: 6) {
            Text(.goalsTotalSaved)
                .font(.subheadline)
                .foregroundStyle(.ybTextSecondary)
            Text(store.money(store.totalSaved))
                .ybAmountLarge(base: 36)
                .foregroundStyle(.ybText)
                .accessibilityLabel(store.amountsHidden ? String(localized: .commonHiddenAmount) : Fmt.money(store.totalSaved))
            if store.savedThisMonth > 0 {
                YBStatusLine(symbol: "arrow.up.right",
                             text: String(localized: .goalsSavedThisMonth(amountThisMonth: PlanText.money(store.savedThisMonth, in: store, sign: .always))),
                             color: .ybPositive)
            } else {
                Text(.goalsTotalCardNothingAddedThisMonth)
                    .font(.footnote)
                    .foregroundStyle(.ybTextSecondary)
            }
        }
        .ybCard(large: true)
        .accessibilityElement(children: .combine)
    }
}

// MARK: - Hedef kartı

private struct PlanGoalCard: View {
    @Environment(AppStore.self) private var store
    @Environment(Router.self) private var router
    let goal: Goal

    /// Sunucunun hesapladığı ilerleme, kalan, aylık gereken ve tamamlanma.
    private var status: GoalStatus? { store.goalStatus(goal.id) }
    private var isCompleted: Bool { status?.isCompleted ?? false }

    var body: some View {
        VStack(alignment: .leading, spacing: YBSpace.s3) {
            HStack(spacing: YBSpace.s4) {
                ring
                VStack(alignment: .leading, spacing: 2) {
                    Text(goal.name)
                        .font(.headline)
                        .foregroundStyle(.ybText)
                        .lineLimit(2)
                    Text(amountLine)
                        .ybAmountSmall()
                        .foregroundStyle(.ybText)
                        .lineLimit(1)
                        .minimumScaleFactor(0.8)
                    Text(detailLine)
                        .font(.footnote)
                        .foregroundStyle(.ybTextSecondary)
                }
                .frame(maxWidth: .infinity, alignment: .leading)
            }
            .accessibilityElement(children: .combine)

            if isCompleted {
                YBBadge(text: .goalsCompleted, systemImage: "checkmark.circle.fill", tone: .positive)
            } else {
                YBDivider()
                HStack(spacing: YBSpace.s3) {
                    let savedThisMonth = status?.savedThisMonth ?? 0
                    if savedThisMonth > 0 {
                        Text(.goalsSavedThisMonth(amountThisMonth: PlanText.money(savedThisMonth, in: store, sign: .always)))
                            .font(.footnote)
                            .foregroundStyle(.ybPositive)
                    } else {
                        Text(.goalsCardNothingAddedThisMonth)
                            .font(.footnote)
                            .foregroundStyle(.ybTextSecondary)
                    }
                    Spacer(minLength: 0)
                    Button {
                        router.present(.addMoney(goal.id))
                    } label: {
                        Label(.goalsAddMoneyButton, systemImage: "plus")
                    }
                    .buttonStyle(.yb(.secondary, size: .compact))
                    .accessibilityLabel(.goalsAddMoneyButtonAccessibilityLabel(goalName: goal.name))
                }
            }
        }
        .ybCard()
    }

    @ViewBuilder
    private var ring: some View {
        if isCompleted {
            YBRing(value: 1, state: .done, large: true) {
                Image(systemName: "checkmark").font(.system(size: 16, weight: .bold))
            }
            .accessibilityLabel(.goalsCompleted)
        } else {
            YBRing(value: status?.progress ?? 0, state: .done, large: true)
        }
    }

    private var amountLine: String {
        if isCompleted { return PlanText.money(goal.target, in: store) }
        return PlanText.pair(goal.saved, goal.target, hidden: store.amountsHidden)
    }

    private var detailLine: String {
        if isCompleted {
            let date = goal.completedAt ?? goal.deadline ?? AppClock.today
            return String(localized: .goalsCardCompletedIn(completedMonth: PlanText.locative(Fmt.monthYearShort(date))))
        }
        let remaining = PlanText.money(status?.remaining ?? 0, in: store)
        guard let deadline = goal.deadline else { return String(localized: .goalsCardNoDateRemaining(remainingAmount: remaining)) }
        if status?.deadlinePassed == true { return String(localized: .goalsCardDatePassedRemaining(remainingAmount: remaining)) }
        if let monthly = status?.monthlyNeeded {
            return String(localized: .goalsCardMonthlyNeeded(monthlyAmount: PlanText.money(monthly, in: store), targetDate: Fmt.monthYearShort(deadline)))
        }
        return String(localized: .goalsCardRemaining(remainingAmount: remaining))
    }
}

#Preview {
    NavigationStack {
        YBPage { PlanGoalsSection() }
    }
    .environment(AppStore(mode: .demo))
    .environment(Router())
}
