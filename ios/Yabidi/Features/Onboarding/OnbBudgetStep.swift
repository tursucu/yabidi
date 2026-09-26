import SwiftUI

/// `YbOnbBudget`: önerilen aylık bütçe (mağazadaki kategori bütçelerinin toplamı), düzenlenebilir tutar,
/// hazır seçenek çipleri ve gelire oranı.
struct OnbBudgetStep: View {
    @Binding var amount: Int
    var onContinue: () -> Void

    @Environment(AppStore.self) private var store
    @FocusState private var focused: Bool
    @State private var text = ""
    @State private var showError = false
    @State private var errorTick = 0

    var body: some View {
        OnbStepPage {
            OnbTitleBlock(title: Text("Aylık bütçen ne olsun?"), message: message)
            amountCard
            if !options.isEmpty {
                HStack(spacing: YBSpace.s2) {
                    ForEach(options, id: \.self) { value in
                        YBChip(title: Fmt.money(Decimal(value), decimals: false),
                               systemImage: amount == value ? "checkmark" : nil,
                               isSelected: amount == value) {
                            focused = false
                            amount = value
                        }
                    }
                }
                .frame(maxWidth: .infinity)
            }
            HStack(alignment: .top, spacing: YBSpace.s3) {
                InsightIcon(systemImage: "sparkles")
                Text(store.history.isEmpty
                     ? "Kategorilere genel bir başlangıç dağılımıyla bölerim; sonra her birini değiştirebilirsin."
                     : "Kategori bütçelerini geçmiş harcamalarına göre ben dağıtırım; sonra her birini değiştirebilirsin.")
                    .font(.callout)
                    .foregroundStyle(.ybText)
                    .frame(maxWidth: .infinity, alignment: .leading)
            }
            .ybCard()
        } dock: {
            Button("Devam et", action: submit)
                .buttonStyle(.yb(.primary, size: .block))
        }
        .toolbar {
            ToolbarItemGroup(placement: .keyboard) {
                Spacer()
                Button("Bitti") { focused = false }
            }
        }
        .onAppear { text = display(amount) }
        // Yazarken metin yeniden yazılmaz: araya binlik noktası girerken gelen tuş kaybolmasın (hızlı yazış). Alan
        // odaktayken yalnızca rakamlar durur; biçim ("30.000") odak kalkınca uygulanır.
        .onChange(of: text) { _, new in
            let digits = String(new.filter { $0 >= "0" && $0 <= "9" }.prefix(9))
            let value = Int(digits) ?? 0
            if value != amount { amount = value }
            if value > 0 { showError = false }
            let shown = focused ? digits : display(value)
            if shown != new { text = shown }
        }
        .onChange(of: focused) { _, isFocused in
            text = isFocused ? (amount > 0 ? String(amount) : "") : display(amount)
        }
        .onChange(of: amount) { _, new in
            guard !focused else { return }
            let formatted = display(new)
            if formatted != text { text = formatted }
        }
        .sensoryFeedback(.error, trigger: errorTick)
    }

    // MARK: Tutar

    private var amountCard: some View {
        VStack(spacing: YBSpace.s2) {
            currencyButton
            HStack(alignment: .firstTextBaseline, spacing: 6) {
                TextField("0", text: $text)
                    .keyboardType(.numberPad)
                    .multilineTextAlignment(.center)
                    .focused($focused)
                    .fixedSize()
                    .foregroundStyle(.ybText)
                    .accessibilityLabel("Aylık bütçe")
                Text(Fmt.symbol(for: "TRY"))
                    .foregroundStyle(.ybTextSecondary)
                    .accessibilityHidden(true)
            }
            .ybAmountLarge()
            Group {
                if showError {
                    Label("Bir tutar yaz.", systemImage: "exclamationmark.circle.fill")
                        .foregroundStyle(.ybNegative)
                } else {
                    approx.foregroundStyle(.ybTextSecondary)
                }
            }
            .font(.footnote)
            .monospacedDigit()
            .multilineTextAlignment(.center)
        }
        .frame(maxWidth: .infinity)
        .padding(.vertical, YBSpace.s5)
        .padding(.horizontal, YBSpace.s4)
        .background(.ybSurface, in: RoundedRectangle(cornerRadius: YBRadius.xl, style: .continuous))
        .overlay {
            RoundedRectangle(cornerRadius: YBRadius.xl, style: .continuous)
                .strokeBorder(showError ? Color.ybNegative : (focused ? Color.ybPrimary : Color.ybBorder),
                              lineWidth: showError || focused ? 2 : 1)
        }
        .contentShape(Rectangle())
        .onTapGesture { focused = true }
    }

    /// Para birimi kapsülü: bütçe şimdilik yalnızca TRY.
    private var currencyButton: some View {
        Menu {
            Button {} label: { Label("Türk lirası (TRY)", systemImage: "checkmark") }
            Text("Diğer para birimleri yakında")
        } label: {
            HStack(spacing: YBSpace.s1) {
                Text("TRY")
                Image(systemName: "chevron.down").font(.caption2.weight(.bold))
            }
            .font(.subheadline.weight(.semibold))
            .foregroundStyle(.ybText)
            .padding(.horizontal, YBSpace.s3)
            .padding(.vertical, YBSpace.s1)
            .frame(minHeight: YBSize.controlSm)
            .background(.ybSurface2, in: Capsule())
            .frame(minHeight: YBSize.touchMin)
            .contentShape(Rectangle())
        }
        .accessibilityLabel("Para birimi, Türk lirası")
    }

    /// "Aylık gelir 42.500 ₺" (sunucunun bu ayki geliri).
    private var approx: Text {
        let income = store.monthIncome
        guard income > 0 else { return Text("Aylık gelir henüz yok") }
        return Text("Aylık gelir \(Fmt.money(income, decimals: false))")
    }

    // MARK: Öneri

    /// "Son 3 ayda ortalama 35.200 ₺ harcamışsın…" (geçmiş aylardan hesaplanır).
    private var message: Text {
        let recent = store.history.suffix(3)
        guard !recent.isEmpty else {
            return store.budgets.isEmpty
                ? Text("Ayda ne kadar harcamayı planladığını yaz. İstediğin zaman değiştirebilirsin.")
                : Text("Kategori bütçelerinin toplamıyla başlayabilir, sonra değiştirebilirsin.")
        }
        let average = (recent.reduce(Decimal(0)) { $0 + $1.expense } / Decimal(recent.count) / 100).rounded(0) * 100
        return Text("Son \(recent.count) ayda ortalama \(Fmt.money(average, decimals: false)) harcamışsın. Buna göre bir başlangıç seçebilirsin.")
    }

    /// Öneri (kategori bütçeleri toplamı) ve altındaki iki yuvarlak tutar: 30.000 · 35.000 · 37.500.
    private var options: [Int] {
        let suggested = NSDecimalNumber(decimal: store.budgetLimitTotal.rounded(0)).intValue
        guard suggested > 0 else { return [] }
        let step = 5_000
        let below = ((suggested - 1) / step) * step
        return Array(Set([below - step, below, suggested].filter { $0 > 0 })).sorted()
    }

    private func display(_ value: Int) -> String {
        value > 0 ? Fmt.number(Decimal(value), fraction: 0) : ""
    }

    private func submit() {
        focused = false
        guard amount > 0 else {
            showError = true
            errorTick += 1
            return
        }
        onContinue()
    }
}

#Preview {
    @Previewable @State var amount = 37_500
    OnbBudgetStep(amount: $amount, onContinue: {})
        .background(Color.ybBg)
        .environment(AppStore(mode: .demo))
        .environment(Router())
}
