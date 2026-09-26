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

    private static let quickAmounts: [Decimal] = [500, 1_000, 2_000]

    private var amount: Decimal? { PlanText.parseAmount(text) }
    private var isValid: Bool { (amount ?? 0) > 0 }

    var body: some View {
        NavigationStack {
            Group {
                if let goal = store.goal(goalID) {
                    form(goal)
                } else {
                    YBEmptyState(systemImage: "target", title: "Hedef bulunamadı", message: "Bu hedef silinmiş olabilir.")
                }
            }
            .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .top)
            .background(Color.ybSurface)
            .navigationTitle("Para ekle")
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    Button("Vazgeç") {
                        if text.isEmpty { dismiss() } else { askDiscard = true }
                    }
                    .ybDiscardDialog(isPresented: $askDiscard) { dismiss() }
                }
            }
            .ybKeyboardDone()
        }
        .ybDiscardGuard(isDirty: !text.isEmpty)
        .ybSheet(detents: [.medium, .large])
        .sensoryFeedback(.success, trigger: savedTick)
    }

    private func form(_ goal: Goal) -> some View {
        let remaining = max(goal.target - goal.saved, 0)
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
                        Text(Fmt.percent(goal.progress * 100))
                            .font(.system(.body, design: .rounded, weight: .semibold))
                            .monospacedDigit()
                            .foregroundStyle(.ybPositive)
                    }
                    YBProgressBar(value: goal.progress, state: .done)
                }
                .accessibilityElement(children: .combine)

                PlanAmountField(text: $text,
                                error: !text.isEmpty && !isValid ? "Geçerli bir tutar yaz." : nil,
                                accessibilityTitle: "Eklenecek tutar")

                ScrollView(.horizontal, showsIndicators: false) {
                    HStack(spacing: YBSpace.s2) {
                        ForEach(Self.quickAmounts, id: \.self) { value in
                            YBChip(title: PlanText.money(value, in: store), isSelected: amount == value) {
                                text = PlanText.inputString(value)
                            }
                        }
                        if remaining > 0 {
                            YBChip(title: "Kalanın tamamı", isSelected: amount == remaining) {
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

                Button(ctaTitle) { save(goal) }
                    .buttonStyle(.yb(.primary, size: .block))
                    .disabled(!isValid)
            }
            .padding(.horizontal, YBSpace.s4)
            .padding(.top, YBSpace.s2)
            .padding(.bottom, YBSpace.s4)
        }
        .scrollDismissesKeyboard(.interactively)
    }

    private var ctaTitle: String {
        guard let amount, amount > 0, !store.amountsHidden else { return "Ekle" }
        return "\(PlanText.money(amount, in: store)) ekle"
    }

    private func helperText(_ goal: Goal, remaining: Decimal) -> String {
        let account = goal.accountID.map { store.accountName($0) }
        let left = "Hedefe kalan \(PlanText.money(remaining, in: store))."
        guard let account else { return left }
        return left + " Birikeceği hesap: \(account)."
    }

    private func save(_ goal: Goal) {
        guard let amount, amount > 0 else { return }
        let completed = store.addMoney(to: goal.id, amount: amount)
        savedTick += 1
        dismiss()
        if completed {
            let router = router
            let id = goal.id
            Task { @MainActor in
                // Sheet kapanma animasyonu bitince kutlamayı aç.
                try? await Task.sleep(for: .milliseconds(600))
                router.presentFullScreen(.goalDone(id))
            }
        } else {
            let id = goal.id
            router.showToast("Hedefe \(PlanText.money(amount, in: store)) eklendi") { [store] in
                guard let i = store.goals.firstIndex(where: { $0.id == id }) else { return }
                store.goals[i].saved -= amount
                store.goals[i].savedThisMonth -= amount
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
