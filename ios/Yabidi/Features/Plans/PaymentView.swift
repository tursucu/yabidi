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
    /// Ödeme sunucuda kaydediliyor.
    @State private var saving = false
    /// Sunucunun önizlemesi (kalan borç, kaynakta kalan) ve hangi istek için alındığı.
    @State private var preview: PaymentPreview?
    @State private var previewKey: FinancePreviewRequest?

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
                if let debt = store.account(debtID), !(store.debtStatus(debtID)?.isClosed ?? (debt.balance <= 0)) {
                    form(debt)
                } else {
                    YBEmptyState(systemImage: "checkmark.circle", title: .paymentClosedTitle, message: .paymentClosedMessage)
                        .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .top)
                }
            }
            .background(Color.ybSurface)
            .navigationTitle(.paymentTitle)
            .navigationSubtitle(store.account(debtID)?.name ?? "")
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    Button(.commonCancel) {
                        if isDirty { askDiscard = true } else { dismiss() }
                    }
                }
            }
            .ybKeyboardDone()
        }
        .ybDiscardGuard(isDirty: isDirty, isAsking: $askDiscard) { dismiss() }
        .ybSheet()
        .interactiveDismissDisabled(saving)
        .sensoryFeedback(.success, trigger: savedTick)
    }

    // MARK: Form

    private func form(_ debt: Account) -> some View {
        let options = options(for: debt)
        let selected = currentChoice(debt, options: options)
        let amount = amount(for: selected, options: options)
        let source = sourceAccount
        let request = previewRequest(debt, amount: amount, source: source)
        let result = previewKey == request ? preview : nil

        return ScrollView {
            VStack(alignment: .leading, spacing: 14) {
                VStack(spacing: 10) {
                    ForEach(options) { option in
                        optionCard(option, isSelected: option.id == selected, currency: debt.currency)
                        if option.id == .custom && selected == .custom {
                            PlanAmountField(text: $customText,
                                            error: !customText.isEmpty && (PlanText.parseAmount(customText) ?? 0) <= 0
                                                ? String(localized: .plansAmountFieldInvalidAmount) : nil,
                                            accessibilityTitle: String(localized: .paymentCustomAmountAccessibilityLabel),
                                            autoFocus: true, currency: debt.currency)
                                .transition(.opacity.combined(with: .move(edge: .top)))
                        }
                    }
                }
                .accessibilityElement(children: .contain)
                .sensoryFeedback(.selection, trigger: selected)

                sourceAndDate(source: source, amount: amount, preview: result)

                noteBanner(noteText(debt, choice: selected, amount: amount, preview: result))
            }
            .padding(.horizontal, YBSpace.s4)
            .padding(.top, YBSpace.s2)
            .padding(.bottom, YBSpace.s4)
            .animation(reduceMotion ? nil : .smooth(duration: 0.25), value: selected)
        }
        .scrollDismissesKeyboard(.interactively)
        .task(id: request) { await loadPreview(request) }
        .safeAreaInset(edge: .bottom) {
            Button {
                save(debt, amount: amount, source: source)
            } label: {
                Text(ctaTitle(amount)).ybBusy(saving)
            }
            .buttonStyle(.yb(.primary, size: .block))
            .disabled((amount ?? 0) <= 0 || saving)
            .padding(.horizontal, YBSpace.s4)
            .padding(.vertical, YBSpace.s2)
            .background(Color.ybSurface)
        }
    }

    private func options(for debt: Account) -> [Option] {
        let balance = debt.balance
        var list: [Option] = []
        // Kayıtlı planın bu ayki ödemesi (sunucu); borcu aşıyorsa ya da asgariyle aynıysa ayrı seçenek olarak gösterilmez.
        // Plan temel para birimindedir: borç başka para birimindeyse (ör. TRY kart, USD temel) tutar borcun para
        // biriminde değildir, seçenek gösterilmez.
        if debt.currency == store.baseCurrency, let planned = store.debtStatus(debt.id)?.plannedThisMonth, planned > 0,
           planned < balance, planned != debt.minimumPayment {
            list.append(Option(id: .planned, title: String(localized: .paymentOptionPlannedTitle), subtitle: String(localized: .paymentOptionPlannedSubtitle), amount: planned))
        }
        if let minimum = debt.minimumPayment, minimum > 0, minimum < balance {
            let isLoan = debt.kind == .loan
            list.append(Option(id: .minimum,
                               title: isLoan ? String(localized: .paymentOptionLoanPaymentTitle) : String(localized: .paymentOptionMinimumTitle),
                               subtitle: isLoan ? String(localized: .paymentOptionLoanPaymentSubtitle) : String(localized: .paymentOptionMinimumSubtitle),
                               amount: minimum))
        }
        list.append(Option(id: .full, title: String(localized: .paymentOptionFullTitle), subtitle: PlanDebtInfo.closesText(debt), amount: balance))
        list.append(Option(id: .custom, title: String(localized: .paymentOptionCustomTitle), subtitle: String(localized: .paymentOptionCustomSubtitle), amount: nil))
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

    /// Seçenek tutarları borcun para biriminde.
    private func optionCard(_ option: Option, isSelected: Bool, currency: String) -> some View {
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
                    Text(store.money(amount, currency: currency))
                        .ybAmountSmall()
                        .foregroundStyle(.ybText)
                }
            }
            .padding(.horizontal, YBSpace.s4)
            .padding(.vertical, 14)
            .ybSelectable(isSelected: isSelected)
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

    private func sourceAndDate(source: Account?, amount: Decimal?, preview: PaymentPreview?) -> some View {
        VStack(spacing: 0) {
            if let source {
                Menu {
                    Picker(.paymentSourcePickerLabel, selection: Binding(get: { source.id }, set: { sourceID = $0 })) {
                        ForEach(sources) { account in
                            Text(account.name).tag(account.id)
                        }
                    }
                } label: {
                    HStack(spacing: YBSpace.s3) {
                        YBIconBadge(systemImage: source.kind.symbol, bg: .ybSurface)
                        VStack(alignment: .leading, spacing: 2) {
                            Text(PlanText.ablative(source.name))
                                .font(.body)
                                .foregroundStyle(.ybText)
                            afterPaymentText(source: source, amount: amount, preview: preview)
                        }
                        .frame(maxWidth: .infinity, alignment: .leading)
                        YBChevron()
                    }
                    .padding(.horizontal, YBSpace.s4)
                    .padding(.vertical, 10)
                    .frame(minHeight: 52)
                    .contentShape(Rectangle())
                }
                .accessibilityLabel(.paymentSourceAccessibilityLabel(accountName: source.name))

                Rectangle().fill(.ybBorder).frame(height: 1).padding(.leading, YBSpace.s4)
            }

            HStack(spacing: YBSpace.s3) {
                Text(.paymentDate).font(.body).foregroundStyle(.ybText)
                Spacer(minLength: YBSpace.s2)
                DatePicker(.paymentDate, selection: $date, in: ...AppClock.now, displayedComponents: .date)
                    .labelsHidden()
                    .environment(\.locale, Fmt.locale)
            }
            .padding(.horizontal, YBSpace.s4)
            .padding(.vertical, 6)
            .frame(minHeight: 52)
        }
        .background(.ybSurface2, in: RoundedRectangle(cornerRadius: YBRadius.lg, style: .continuous))
    }

    /// Kaynak hesapta ödeme sonrası kalan (sunucu önizlemesi); önizleme gelene kadar bugünkü bakiye.
    @ViewBuilder
    private func afterPaymentText(source: Account, amount: Decimal?, preview: PaymentPreview?) -> some View {
        if let amount, amount > 0, let preview {
            if preview.insufficientFunds {
                Text(.paymentSourceInsufficientFunds(balance: store.money(source.balance, currency: source.currency)))
                    .font(.footnote)
                    .foregroundStyle(.ybWarning)
            } else if let after = preview.sourceRemaining {
                Text(.paymentSourceAfterPayment(remainingBalance: store.money(after, currency: source.currency)))
                    .font(.footnote)
                    .foregroundStyle(.ybTextSecondary)
            } else {
                balanceText(source)
            }
        } else {
            balanceText(source)
        }
    }

    private func balanceText(_ source: Account) -> some View {
        Text(.paymentSourceBalance(balance: store.money(source.balance, currency: source.currency)))
            .font(.footnote)
            .foregroundStyle(.ybTextSecondary)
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

    /// Seçeneğe göre not; kalan borç ve borcun kapanıp kapanmadığı sunucu önizlemesinden. Önizleme gelene kadar
    /// metinde tutar yer almaz.
    private func noteText(_ debt: Account, choice: Choice, amount: Decimal?, preview: PaymentPreview?) -> String {
        let rate = PlanDebtInfo.rate(debt)
        let remainingText = preview.map { store.money($0.debtRemaining, currency: debt.currency) }

        func fullText() -> String {
            switch debt.kind {
            case .creditCard: return String(localized: .paymentNoteFullCard)
            case .loan: return String(localized: .paymentNoteFullLoan)
            default: return String(localized: .paymentNoteFullOther)
            }
        }
        func partialText() -> String {
            guard let remainingText else {
                return rate > 0 ? String(localized: .paymentNotePartialRateNoPreview(monthlyRate: PlanText.rate(rate))) : String(localized: .paymentNotePartialNoRateNoPreview)
            }
            return rate > 0
                ? String(localized: .paymentNotePartialRate(remainingBalance: remainingText, monthlyRate: PlanText.rate(rate)))
                : String(localized: .paymentNotePartialNoRate(remainingBalance: remainingText))
        }

        switch choice {
        case .planned:
            guard let remainingText else {
                return rate > 0 ? String(localized: .paymentNotePlannedRateNoPreview) : String(localized: .paymentNotePlannedNoRateNoPreview)
            }
            return rate > 0
                ? String(localized: .paymentNotePlannedRate(remainingBalance: remainingText))
                : String(localized: .paymentNotePlannedNoRate(remainingBalance: remainingText))
        case .minimum:
            if debt.kind == .loan {
                return remainingText.map { String(localized: .paymentNoteLoanPaymentWithRemaining(remainingBalance: $0)) } ?? String(localized: .paymentNoteLoanPayment)
            }
            guard let remainingText else {
                return rate > 0
                    ? String(localized: .paymentNoteMinimumRateNoPreview(monthlyRate: PlanText.rate(rate)))
                    : String(localized: .paymentNoteMinimumNoRateNoPreview)
            }
            return rate > 0
                ? String(localized: .paymentNoteMinimumRate(remainingBalance: remainingText, monthlyRate: PlanText.rate(rate)))
                : String(localized: .paymentNoteMinimumNoRate(remainingBalance: remainingText))
        case .full:
            return fullText()
        case .custom:
            guard let amount, amount > 0 else { return String(localized: .paymentNoteCustomEmpty) }
            return preview?.closesDebt == true ? fullText() : partialText()
        }
    }

    // MARK: Önizleme

    /// Ödeme önizlemesinin isteği; tutar yoksa istenmez.
    private func previewRequest(_ debt: Account, amount: Decimal?, source: Account?) -> FinancePreviewRequest? {
        guard let amount, amount > 0 else { return nil }
        return .payment(debtID: debt.id, amount: amount, fromAccountID: source?.id)
    }

    private func loadPreview(_ request: FinancePreviewRequest?) async {
        guard let request else { return }
        // Yazarken art arda istek gitmesin.
        if preview != nil { try? await Task.sleep(for: .milliseconds(250)) }
        guard !Task.isCancelled, case .payment(let result)? = try? await store.preview(request) else { return }
        preview = result
        previewKey = request
    }

    // MARK: Kaydet

    private func ctaTitle(_ amount: Decimal?) -> String {
        guard let amount, amount > 0 else { return String(localized: .paymentCtaEnterAmount) }
        if store.amountsHidden { return String(localized: .paymentCtaRecordHiddenAmount) }
        return String(localized: .paymentCtaRecord(amount: store.money(amount, currency: store.currency(ofAccount: debtID))))
    }

    /// Seçilen gün bugünse şimdiki saat, değilse o günün öğlesi.
    private var paymentDate: Date {
        let cal = AppClock.calendar
        if cal.isDate(date, inSameDayAs: AppClock.today) { return AppClock.now }
        return cal.date(bySettingHour: 12, minute: 0, second: 0, of: date) ?? date
    }

    private func save(_ debt: Account, amount: Decimal?, source: Account?) {
        guard let amount, amount > 0, !saving else { return }
        let payment = DebtPaymentForm(id: UUID(), debtID: debt.id, amount: amount, fromAccountID: source?.id, date: paymentDate)
        let store = store
        let router = router
        saving = true
        Task {
            let saved = await router.perform { try await store.perform(.recordDebtPayment(payment)) }
            saving = false
            guard saved else { return }
            store.highlightedTransactionID = payment.id
            savedTick += 1
            dismiss()

            // Borcun kapandığını sunucunun yeni görünümü söyler.
            if store.debtStatus(payment.debtID)?.isClosed == true {
                // Sheet kapanma animasyonu bitince kutlamayı aç.
                try? await Task.sleep(for: .milliseconds(600))
                router.presentFullScreen(.paidOff(payment.debtID))
            } else {
                router.showToast(.paymentRecordedToast, undo: router.undo {
                    try await store.perform(.deleteTransaction(payment.id))
                })
            }
        }
    }
}

#Preview {
    Color.ybBg
        .sheet(isPresented: .constant(true)) { PaymentView(debtID: MockData.ID.garanti) }
        .environment(AppStore(mode: .demo))
        .environment(Router())
}
