import SwiftUI

/// Hedefe para ekle (yarım sheet; tasarımda ayrı ekranı yok, `YbNewGoal` diliyle). Tutar alanı + hızlı çipler.
/// Hedef tamamlanırsa sheet kapanır ve kutlama (`GoalDoneView`) açılır; yoksa "Geri al"lı bant gösterilir.
struct AddMoneyView: View {
    let goalID: UUID

    @Environment(AppStore.self) private var store
    @Environment(Router.self) private var router
    @Environment(\.dismiss) private var dismiss

    @State private var text = ""
    @State private var askDiscard = false
    @State private var savedTick = 0
    /// Para sunucuda ekleniyor.
    @State private var saving = false

    /// Hızlı tutarlar temel para biriminin büyüklüğüne göre: TRY'de 500 · 1.000 · 2.000, diğerlerinde 50 · 100 · 250.
    private static var quickAmounts: [Decimal] { Fmt.defaultCurrency == "TRY" ? [500, 1_000, 2_000] : [50, 100, 250] }

    private var amount: Decimal? { PlanText.parseAmount(text) }
    private var isValid: Bool { (amount ?? 0) > 0 }

    var body: some View {
        NavigationStack {
            Group {
                if let goal = store.goal(goalID) {
                    form(goal)
                } else {
                    YBEmptyState(systemImage: "target", title: .goalsNotFoundTitle, message: .goalsNotFoundMessage)
                }
            }
            .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .top)
            .background(Color.ybSurface)
            .navigationTitle(.goalsAddMoneyTitle)
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    Button(.commonCancel) {
                        if text.isEmpty { dismiss() } else { askDiscard = true }
                    }
                }
            }
            .ybKeyboardDone()
        }
        .ybDiscardGuard(isDirty: !text.isEmpty, isAsking: $askDiscard) { dismiss() }
        .ybSheet(detents: [.medium, .large])
        .interactiveDismissDisabled(saving)
        .sensoryFeedback(.success, trigger: savedTick)
    }

    private func form(_ goal: Goal) -> some View {
        // İlerleme ve hedefe kalan sunucudan.
        let status = store.goalStatus(goal.id)
        let remaining = status?.remaining ?? 0
        return ScrollView {
            VStack(alignment: .leading, spacing: YBSpace.s4) {
                // Hedef özeti
                VStack(alignment: .leading, spacing: 10) {
                    HStack(spacing: YBSpace.s3) {
                        YBIconBadge(systemImage: goal.symbol, fg: .ybPositive, bg: .ybPositiveSoft, large: true)
                            .accessibilityHidden(true)
                        VStack(alignment: .leading, spacing: 2) {
                            Text(goal.name).font(.headline).foregroundStyle(.ybText)
                            Text(PlanText.pair(goal.saved, goal.target, hidden: store.amountsHidden))
                                .font(.footnote)
                                .monospacedDigit()
                                .foregroundStyle(.ybTextSecondary)
                        }
                        Spacer(minLength: 0)
                        Text(Fmt.percent(Double(status?.progressPercent ?? 0)))
                            .font(.system(.body, design: .rounded, weight: .semibold))
                            .monospacedDigit()
                            .foregroundStyle(.ybPositive)
                    }
                    YBProgressBar(value: status?.progress ?? 0, state: .done)
                }
                .accessibilityElement(children: .combine)

                PlanAmountField(text: $text,
                                error: !text.isEmpty && !isValid ? String(localized: .plansAmountFieldInvalidAmount) : nil,
                                accessibilityTitle: String(localized: .goalsAddMoneyAmountAccessibilityLabel))

                ScrollView(.horizontal, showsIndicators: false) {
                    HStack(spacing: YBSpace.s2) {
                        ForEach(Self.quickAmounts, id: \.self) { value in
                            YBChip(title: PlanText.money(value, in: store), isSelected: amount == value) {
                                text = PlanText.inputString(value)
                            }
                        }
                        if remaining > 0 {
                            YBChip(title: .goalsAddMoneyRemainingChip, isSelected: amount == remaining) {
                                text = PlanText.inputString(remaining)
                            }
                        }
                    }
                }
                .scrollClipDisabled()

                Text(helperText(goal, remaining: remaining))
                    .font(.footnote)
                    .foregroundStyle(.ybTextSecondary)
                    .fixedSize(horizontal: false, vertical: true)

                Button {
                    save(goal)
                } label: {
                    Text(ctaTitle).ybBusy(saving)
                }
                .buttonStyle(.yb(.primary, size: .block))
                .disabled(!isValid || saving)
            }
            .padding(.horizontal, YBSpace.s4)
            .padding(.top, YBSpace.s2)
            .padding(.bottom, YBSpace.s4)
        }
        .scrollDismissesKeyboard(.interactively)
    }

    private var ctaTitle: String {
        guard let amount, amount > 0, !store.amountsHidden else { return String(localized: .commonAdd) }
        return String(localized: .goalsAddMoneyCta(amount: PlanText.money(amount, in: store)))
    }

    private func helperText(_ goal: Goal, remaining: Decimal) -> String {
        let account = goal.accountID.map { store.accountName($0) }
        let left = String(localized: .goalsAddMoneyHelperRemaining(remainingAmount: PlanText.money(remaining, in: store)))
        guard let account else { return left }
        return String(localized: .goalsAddMoneyHelperRemainingWithAccount(remainingAmount: PlanText.money(remaining, in: store),
                                                                           accountName: account))
    }

    private func save(_ goal: Goal) {
        guard let amount, amount > 0, !saving else { return }
        let goalID = goal.id
        let contributionID = UUID()
        let store = store
        let router = router
        saving = true
        Task {
            let saved = await router.perform {
                try await store.perform(.addMoneyToGoal(goalID: goalID, contributionID: contributionID, amount: amount))
            }
            saving = false
            guard saved else { return }
            savedTick += 1
            dismiss()
            // Hedefin tamamlandığını sunucunun yeni görünümü söyler.
            if store.goalStatus(goalID)?.isCompleted == true {
                // Sheet kapanma animasyonu bitince kutlamayı aç.
                try? await Task.sleep(for: .milliseconds(600))
                router.presentFullScreen(.goalDone(goalID))
            } else {
                router.showToast(.goalsAddMoneyAddedToast(amount: PlanText.money(amount, in: store)), undo: router.undo {
                    try await store.perform(.removeGoalContribution(goalID: goalID, contributionID: contributionID))
                })
            }
        }
    }
}

#Preview {
    Color.ybBg
        .sheet(isPresented: .constant(true)) { AddMoneyView(goalID: MockData.ID.acilFon) }
        .environment(AppStore(mode: .demo))
        .environment(Router())
}
