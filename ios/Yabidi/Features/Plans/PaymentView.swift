import SwiftUI

/// `YbPayment`: borca ödeme kaydet (sheet). Radyo seçenekleri Planlanan / Asgari (kredide Taksit) / Tamamı / Başka tutar,
/// kaynak hesap ve tarih; alt bantta seçeneğe göre faiz notu. Kaydedince borç kapanırsa kutlama (`PaidOffView`) açılır.
struct PaymentView: View {
    let debtID: UUID

    @Environment(AppStore.self) private var store
    @Environment(Router.self) private var router
    @Environment(\.dismiss) private var dismiss
    @Environment(\.accessibilityReduceMotion) private var reduceMotion

    @State private var choice: Choice?
    @State private var customText = ""
    @State private var sourceID: UUID?
    @State private var date = AppClock.now
    @State private var askDiscard = false
    @State private var savedTick = 0

    private enum Choice: Hashable { case planned, minimum, full, custom }

    private struct Option: Identifiable {
        let id: Choice
        let title: String
        let subtitle: String
        let amount: Decimal?
    }

    private var isDirty: Bool { selectedChoiceIsCustom && !customText.isEmpty }
    private var selectedChoiceIsCustom: Bool { choice == .custom }

    var body: some View {
        NavigationStack {
            Group {
                if let debt = store.account(debtID), debt.balance > 0 {
                    form(debt)
                } else {
                    YBEmptyState(systemImage: "checkmark.circle", title: "Bu borç kapandı", message: "Kaydedilecek ödeme kalmadı.")
                        .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .top)
                }
            }
            .background(Color.ybSurface)
            .navigationTitle("Ödeme kaydet")
            .navigationSubtitle(store.account(debtID)?.name ?? "")
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    Button("Vazgeç") {
                        if isDirty { askDiscard = true } else { dismiss() }
                    }
                }
            }
            .planKeyboardDoneButton()
        }
        .planDiscardGuard(isDirty: isDirty, isAsking: $askDiscard) { dismiss() }
        .planSheetStyle()
        .sensoryFeedback(.success, trigger: savedTick)
    }

    // MARK: Form

    private func form(_ debt: Account) -> some View {
        let options = options(for: debt)
        let selected = currentChoice(debt, options: options)
        let amount = amount(for: selected, options: options)
        let source = sourceAccount

        return ScrollView {
            VStack(alignment: .leading, spacing: 14) {
                VStack(spacing: 10) {
                    ForEach(options) { option in
                        optionCard(option, isSelected: option.id == selected)
                        if option.id == .custom && selected == .custom {
                            PlanAmountField(text: $customText,
                                            error: !customText.isEmpty && (PlanText.parseAmount(customText) ?? 0) <= 0
                                                ? "Geçerli bir tutar yaz." : nil,
                                            accessibilityTitle: "Ödeme tutarı",
                                            autoFocus: true)
                                .transition(.opacity.combined(with: .move(edge: .top)))
                        }
                    }
                }
                .accessibilityElement(children: .contain)
                .sensoryFeedback(.selection, trigger: selected)

                sourceAndDate(source: source, amount: amount)

                noteBanner(noteText(debt, choice: selected, amount: amount))
            }
            .padding(.horizontal, YBSpace.s4)
            .padding(.top, YBSpace.s2)
            .padding(.bottom, YBSpace.s4)
            .animation(reduceMotion ? nil : .smooth(duration: 0.25), value: selected)
        }
        .scrollDismissesKeyboard(.interactively)
        .safeAreaInset(edge: .bottom) {
            Button(ctaTitle(amount)) { save(debt, amount: amount, source: source) }
                .buttonStyle(.yb(.primary, size: .block))
                .disabled((amount ?? 0) <= 0)
                .padding(.horizontal, YBSpace.s4)
                .padding(.vertical, YBSpace.s2)
                .background(Color.ybSurface)
        }
    }

    private func options(for debt: Account) -> [Option] {
        let balance = debt.balance
        var list: [Option] = []
        // Planın bu ayki ödemesi; borcu aşıyorsa ya da asgariyle aynıysa ayrı seçenek olarak gösterilmez.
        if let planned = store.debtPlan().firstMonthPayments[debt.id], planned > 0, planned < balance,
           planned != debt.minimumPayment {
            list.append(Option(id: .planned, title: "Planlanan", subtitle: "Bu ayın planı", amount: planned))
        }
        if let minimum = debt.minimumPayment, minimum > 0, minimum < balance {
            let isLoan = debt.kind == .loan
            list.append(Option(id: .minimum,
                               title: isLoan ? "Taksit" : "Asgari",
                               subtitle: isLoan ? "Bu ayın taksiti" : "Gecikme faizi işlemez",
                               amount: minimum))
        }
        list.append(Option(id: .full, title: "Tamamı", subtitle: PlanDebtInfo.closesText(debt), amount: balance))
        list.append(Option(id: .custom, title: "Başka tutar", subtitle: "Tutarı sen yaz", amount: nil))
        return list
    }

    /// Tasarımdaki varsayılan "Tamamı"; kredide bu ayın taksiti.
    private func currentChoice(_ debt: Account, options: [Option]) -> Choice {
        if let choice, options.contains(where: { $0.id == choice }) { return choice }
        if debt.kind == .loan, options.contains(where: { $0.id == .minimum }) { return .minimum }
        return .full
    }

    private func amount(for choice: Choice, options: [Option]) -> Decimal? {
        if choice == .custom { return PlanText.parseAmount(customText) }
        return options.first { $0.id == choice }?.amount
    }

    private func optionCard(_ option: Option, isSelected: Bool) -> some View {
        Button {
            choice = option.id
        } label: {
            HStack(spacing: YBSpace.s3) {
                YBRadio(isOn: isSelected)
                VStack(alignment: .leading, spacing: 2) {
                    Text(option.title).font(.headline).foregroundStyle(.ybText)
                    Text(option.subtitle).font(.footnote).foregroundStyle(.ybTextSecondary)
                }
                .frame(maxWidth: .infinity, alignment: .leading)
                if let amount = option.amount {
                    Text(store.money(amount))
                        .ybAmountSmall()
                        .foregroundStyle(.ybText)
                }
            }
            .padding(.horizontal, YBSpace.s4)
            .padding(.vertical, 14)
            .background(isSelected ? Color.ybPrimarySoft : Color.ybSurface,
                        in: RoundedRectangle(cornerRadius: YBRadius.lg, style: .continuous))
            .overlay {
                RoundedRectangle(cornerRadius: YBRadius.lg, style: .continuous)
                    .strokeBorder(isSelected ? Color.ybPrimary : Color.ybBorder, lineWidth: isSelected ? 2 : 1)
            }
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityElement(children: .combine)
        .accessibilityAddTraits(isSelected ? [.isSelected, .isButton] : .isButton)
    }

    // MARK: Kaynak hesap ve tarih

    private var sources: [Account] { store.assetAccounts.filter { $0.kind != .investment } }

    private var sourceAccount: Account? {
        if let sourceID, let account = store.account(sourceID) { return account }
        return sources.first { $0.kind == .bank } ?? sources.first
    }

    private func sourceAndDate(source: Account?, amount: Decimal?) -> some View {
        VStack(spacing: 0) {
            if let source {
                Menu {
                    Picker("Kaynak hesap", selection: Binding(get: { source.id }, set: { sourceID = $0 })) {
                        ForEach(sources) { account in
                            Text(account.name).tag(account.id)
                        }
                    }
                } label: {
                    HStack(spacing: YBSpace.s3) {
                        IconBadge(systemImage: source.kind.symbol, bg: .ybSurface)
                        VStack(alignment: .leading, spacing: 2) {
                            Text(PlanText.ablative(source.name))
                                .font(.body)
                                .foregroundStyle(.ybText)
                            afterPaymentText(source: source, amount: amount)
                        }
                        .frame(maxWidth: .infinity, alignment: .leading)
                        Image(systemName: "chevron.right")
                            .font(.footnote.weight(.semibold))
                            .foregroundStyle(.ybTextTertiary)
                    }
                    .padding(.horizontal, YBSpace.s4)
                    .padding(.vertical, 10)
                    .frame(minHeight: 52)
                    .contentShape(Rectangle())
                }
                .accessibilityLabel("Kaynak hesap, \(source.name)")

                Rectangle().fill(.ybBorder).frame(height: 1).padding(.leading, YBSpace.s4)
            }

            HStack(spacing: YBSpace.s3) {
                Text("Tarih").font(.body).foregroundStyle(.ybText)
                Spacer(minLength: YBSpace.s2)
                DatePicker("Tarih", selection: $date, in: ...AppClock.now, displayedComponents: .date)
                    .labelsHidden()
                    .environment(\.locale, Fmt.locale)
            }
            .padding(.horizontal, YBSpace.s4)
            .padding(.vertical, 6)
            .frame(minHeight: 52)
        }
        .background(.ybSurface2, in: RoundedRectangle(cornerRadius: YBRadius.lg, style: .continuous))
    }

    @ViewBuilder
    private func afterPaymentText(source: Account, amount: Decimal?) -> some View {
        if let amount, amount > 0 {
            let after = source.balance - amount
            if after < 0 {
                Text("Bakiye yetmiyor · \(store.money(source.balance))")
                    .font(.footnote)
                    .foregroundStyle(.ybWarning)
            } else {
                Text("Ödeme sonrası \(store.money(after)) kalır")
                    .font(.footnote)
                    .foregroundStyle(.ybTextSecondary)
            }
        } else {
            Text("Bakiye \(store.money(source.balance))")
                .font(.footnote)
                .foregroundStyle(.ybTextSecondary)
        }
    }

    // MARK: Not bandı

    private func noteBanner(_ text: String) -> some View {
        HStack(alignment: .top, spacing: YBSpace.s2) {
            Image(systemName: "info.circle")
                .foregroundStyle(.ybPrimary)
                .padding(.top, 1)
                .accessibilityHidden(true)
            Text(text)
                .font(.subheadline)
                .foregroundStyle(.ybText)
                .fixedSize(horizontal: false, vertical: true)
            Spacer(minLength: 0)
        }
        .padding(.horizontal, YBSpace.s4)
        .padding(.vertical, 10)
        .background(.ybPrimarySoft, in: RoundedRectangle(cornerRadius: YBRadius.md, style: .continuous))
    }

    private func noteText(_ debt: Account, choice: Choice, amount: Decimal?) -> String {
        let rate = PlanDebtInfo.rate(debt)
        let remaining = debt.balance - (amount ?? 0)
        let remainingText = store.money(max(remaining, 0))

        func fullText() -> String {
            switch debt.kind {
            case .creditCard: return "Tamamını ödersen bu ekstreye faiz işlemez ve kart kapanır."
            case .loan: return "Tamamını ödersen kredi kapanır; kalan taksitlere faiz işlemez."
            default: return "Tamamını ödersen borcun kapanır."
            }
        }
        func partialText() -> String {
            rate > 0
                ? "Kalan \(remainingText) üzerinden aylık \(PlanText.rate(rate)) faiz işler."
                : "Kalan borcun \(remainingText) olur."
        }

        switch choice {
        case .planned:
            return rate > 0
                ? "Plana uygun; kalan \(remainingText) üzerinden faiz işler."
                : "Plana uygun; kalan borcun \(remainingText) olur."
        case .minimum:
            if debt.kind == .loan { return "Bu ayın taksiti; kalan borcun \(remainingText) olur." }
            return rate > 0
                ? "Asgari ödersen kalan \(remainingText) üzerinden aylık \(PlanText.rate(rate)) faiz işler."
                : "Asgari ödersen kalan borcun \(remainingText) olur."
        case .full:
            return fullText()
        case .custom:
            guard let amount, amount > 0 else { return "Tutarı yaz; kalan borç ve faiz buna göre hesaplanır." }
            return amount >= debt.balance ? fullText() : partialText()
        }
    }

    // MARK: Kaydet

    private func ctaTitle(_ amount: Decimal?) -> String {
        guard let amount, amount > 0 else { return "Tutar gir" }
        if store.amountsHidden { return "Ödemeyi kaydet" }
        return "\(store.money(amount)) ödemeyi kaydet"
    }

    /// Seçilen gün bugünse şimdiki saat, değilse o günün öğlesi.
    private var paymentDate: Date {
        let cal = AppClock.calendar
        if cal.isDate(date, inSameDayAs: AppClock.today) { return AppClock.now }
        return cal.date(bySettingHour: 12, minute: 0, second: 0, of: date) ?? date
    }

    private func save(_ debt: Account, amount: Decimal?, source: Account?) {
        guard let amount, amount > 0 else { return }
        let closed = store.recordPayment(debtID: debt.id, amount: amount, from: source?.id, date: paymentDate)
        let transactionID = store.highlightedTransactionID
        savedTick += 1
        dismiss()

        let router = router
        if closed {
            let id = debt.id
            Task { @MainActor in
                // Sheet kapanma animasyonu bitince kutlamayı aç.
                try? await Task.sleep(for: .milliseconds(600))
                router.presentFullScreen(.paidOff(id))
            }
        } else {
            router.showToast("Ödeme kaydedildi") { [store] in
                if let transactionID { store.delete(transactionID) }
            }
        }
    }
}

#Preview {
    Color.ybBg
        .sheet(isPresented: .constant(true)) { PaymentView(debtID: MockData.ID.garanti) }
        .environment(AppStore())
        .environment(Router())
}
