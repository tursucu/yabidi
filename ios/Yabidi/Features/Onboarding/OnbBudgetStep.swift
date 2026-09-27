import SwiftUI

/// `YbOnbBudget`: önerilen aylık bütçe (sunucunun `budgetStart` önerisi), düzenlenebilir tutar, hazır seçenek
/// çipleri ve bu ayın geliri.
struct OnbBudgetStep: View {
    @Binding var amount: Int
    /// Bütçe sunucuda kuruluyor (düğmede bekleme göstergesi).
    var busy = false
    var onContinue: () -> Void

    @Environment(AppStore.self) private var store
    @FocusState private var focused: Bool
    @State private var text = ""
    @State private var showError = false
    @State private var errorTick = 0

    var body: some View {
        OnbStepPage {
            OnbTitleBlock(title: Text(.onboardingBudgetTitle), message: message)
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
                     ? String(localized: .onboardingBudgetAiNoteDefault)
                     : String(localized: .onboardingBudgetAiNoteHistory))
                    .font(.callout)
                    .foregroundStyle(.ybText)
                    .frame(maxWidth: .infinity, alignment: .leading)
            }
            .ybCard()
        } dock: {
            Button(action: submit) {
                Text(.commonContinueAction).ybBusy(busy)
            }
            .buttonStyle(.yb(.primary, size: .block))
            .disabled(busy)
        }
        .toolbar {
            ToolbarItemGroup(placement: .keyboard) {
                Spacer()
                Button(.commonDone) { focused = false }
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
                if Fmt.symbolLeads(currency) { symbol }
                TextField("0", text: $text)
                    .keyboardType(.numberPad)
                    .multilineTextAlignment(.center)
                    .focused($focused)
                    .fixedSize()
                    .foregroundStyle(.ybText)
                    .accessibilityLabel(.onboardingBudgetAmountA11y)
                if !Fmt.symbolLeads(currency) { symbol }
            }
            .ybAmountLarge()
            Group {
                if showError {
                    Label(.onboardingBudgetAmountError, systemImage: "exclamationmark.circle.fill")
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

    /// Bütçenin para birimi: kullanıcının temel para birimi (Ayarlar'dan değişir).
    private var currency: String { store.baseCurrency }

    /// Tutarın yanındaki simge ("₺" sonda; "$" başta).
    private var symbol: some View {
        Text(verbatim: Fmt.symbol(for: currency))
            .foregroundStyle(.ybTextSecondary)
            .accessibilityHidden(true)
    }

    /// Para birimi kapsülü: bütçe temel para biriminde kurulur.
    private var currencyButton: some View {
        Menu {
            Button {} label: {
                if currency == "TRY" {
                    Label(.onboardingBudgetCurrencyTRY, systemImage: "checkmark")
                } else {
                    Label(.onboardingBudgetCurrencyOption(currencyName: Fmt.currencyName(currency), currencyCode: currency),
                          systemImage: "checkmark")
                }
            }
            Text(.onboardingBudgetCurrencyChangeHint)
        } label: {
            HStack(spacing: YBSpace.s1) {
                Text(verbatim: currency)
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
        .accessibilityLabel(.onboardingBudgetCurrencyA11y)
    }

    /// "Aylık gelir 42.500 ₺" (sunucunun bu ayki geliri).
    private var approx: Text {
        let income = store.monthIncome
        guard income > 0 else { return Text(.onboardingBudgetNoIncome) }
        return Text(.onboardingBudgetIncome(income: Fmt.money(income, decimals: false)))
    }

    // MARK: Öneri

    /// "Son 3 ayda ortalama 35.200 ₺ harcamışsın…": ortalama ve ay sayısı sunucudan (`budgetStart`); geçmiş yoksa
    /// ortalama gelmez.
    private var message: Text {
        let start = store.budgetStart
        guard let average = start.averageExpense, start.averageMonths > 0 else {
            return store.budgets.isEmpty
                ? Text(.onboardingBudgetMessageNoHistory)
                : Text(.onboardingBudgetMessageExistingBudgets)
        }
        return Text(.onboardingBudgetMessageAverage(months: start.averageMonths, averageSpending: Fmt.money(average, decimals: false)))
    }

    /// Hazır seçenekler sunucudan: önerinin (kategori bütçeleri toplamı) altındaki iki yuvarlak tutar ve öneri,
    /// ör. 30.000 · 35.000 · 37.500.
    private var options: [Int] {
        store.budgetStart.presets.map { NSDecimalNumber(decimal: $0.value).intValue }.filter { $0 > 0 }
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
