import SwiftUI

/// `YbAddAccount`: önce "Belgeden ekle" ya da hesap türü seçilir, sonra türe göre form açılır.
/// Kaydedince hesap sunucuda eklenir, ekran kapanır ve "Hesap eklendi" bandı görünür.
struct AddAccountView: View {
    /// Kurulumda kullanılır: form sunucuya gönderilmez, bu kapanışla geri verilir (kurulum "Devam"da ekler; bant yok).
    var onSave: ((AccountForm) -> Void)? = nil

    @Environment(AppStore.self) private var store
    @Environment(Router.self) private var router
    @Environment(\.dismiss) private var dismiss
    @Environment(\.accessibilityReduceMotion) private var reduceMotion
    @State private var kind: AccountKind?
    /// Hesap sunucuda ekleniyor.
    @State private var saving = false

    var body: some View {
        ZStack {
            chooser
                .offset(x: kind != nil && !reduceMotion ? -72 : 0)
                .opacity(kind != nil && reduceMotion ? 0 : 1)
                .accessibilityHidden(kind != nil)
                .allowsHitTesting(kind == nil)
            if let kind {
                AcctAccountForm(kind: kind, interestBasis: store.marketRules.interestBasis, busy: saving) { form in save(form) }
                    .id(kind)
                    .transition(reduceMotion ? .opacity : .move(edge: .trailing))
                    .zIndex(1)
            }
        }
        .background(Color.ybBg.ignoresSafeArea())
        .navigationTitle(kind.map { Self.option(for: $0).title } ?? .addAccountTitle)
        .navigationBarTitleDisplayMode(.inline)
        .navigationBarBackButtonHidden(kind != nil)
        .toolbar {
            if kind != nil {
                ToolbarItem(placement: .topBarLeading) {
                    Button { select(nil) } label: {
                        Image(systemName: "chevron.left")
                    }
                    .accessibilityLabel(.addAccountBackA11y)
                    .accessibilityHint(.addAccountBackHint)
                }
            }
            ToolbarItemGroup(placement: .keyboard) {
                Spacer()
                Button(.commonDone, action: acctHideKeyboard)
            }
        }
    }

    // MARK: Tür seçici

    private var chooser: some View {
        YBPage {
            let showsDocument = onSave == nil && Capabilities.accountsFromDocuments
            if showsDocument {
                documentCard
            }
            YBSectionHeader(title: showsDocument ? String(localized: .addAccountChooserOrChooseType) : String(localized: .addAccountChooserChooseType))
            YBList {
                ForEach(Self.options) { option in
                    Button { select(option.kind) } label: {
                        YBRow(title: option.title) {
                            YBIconBadge(systemImage: option.symbol)
                        } subtitle: {
                            Text(option.subtitle)
                        } trailing: {
                            YBChevron()
                        }
                    }
                    .buttonStyle(.ybRow)
                    .accessibilityElement(children: .combine)
                }
            }
            Text(.addAccountChooserPrivacyNote)
                .font(.footnote)
                .foregroundStyle(.ybTextSecondary)
                .padding(.horizontal, YBSpace.s1)
        }
    }

    /// `yb-ai` kartı: ekstre ya da dökümden hesap çıkarma (Asistan).
    private var documentCard: some View {
        Button {
            router.tab = .assistant
        } label: {
            HStack(spacing: YBSpace.s3) {
                InsightIcon(systemImage: "sparkles")
                VStack(alignment: .leading, spacing: 2) {
                    Text(.addAccountDocumentTitle).font(.headline).foregroundStyle(.ybText)
                    Text(.addAccountDocumentMessage)
                        .font(.footnote)
                        .foregroundStyle(.ybTextSecondary)
                        .multilineTextAlignment(.leading)
                }
                .frame(maxWidth: .infinity, alignment: .leading)
                YBChevron()
            }
            .padding(YBSpace.s4)
        }
        .buttonStyle(.ybPressable(radius: YBRadius.xl))
        .background(.ybSurface, in: RoundedRectangle(cornerRadius: YBRadius.xl, style: .continuous))
        .overlay {
            RoundedRectangle(cornerRadius: YBRadius.xl, style: .continuous).strokeBorder(.ybBorder, lineWidth: 1)
        }
        .accessibilityElement(children: .combine)
    }

    // MARK: Eylemler

    private func select(_ newKind: AccountKind?) {
        acctHideKeyboard()
        withAnimation(reduceMotion ? .easeInOut(duration: 0.2) : .smooth(duration: 0.35)) { kind = newKind }
    }

    private func save(_ form: AccountForm) {
        if let onSave {
            onSave(form)
            dismiss()
            return
        }
        guard !saving else { return }
        let store = store
        let router = router
        saving = true
        Task {
            let saved = await router.perform { try await store.perform(.addAccount(form)) }
            saving = false
            guard saved else { return }
            router.showToast(.addAccountToastAdded, undo: router.undo {
                try await store.perform(.deleteAccount(form.id))
            })
            dismiss()
        }
    }

    // MARK: Türler

    fileprivate struct TypeOption: Identifiable {
        let kind: AccountKind
        let title: LocalizedStringResource
        let subtitle: LocalizedStringResource
        let symbol: String
        var id: AccountKind { kind }
    }

    fileprivate static let options: [TypeOption] = [
        TypeOption(kind: .bank, title: .addAccountTypeBankTitle, subtitle: .addAccountTypeBankSubtitle, symbol: "building.columns"),
        TypeOption(kind: .creditCard, title: .addAccountTypeCreditCardTitle, subtitle: .addAccountTypeCreditCardSubtitle, symbol: "creditcard"),
        TypeOption(kind: .cash, title: .addAccountTypeCashTitle, subtitle: .addAccountTypeCashSubtitle, symbol: "banknote"),
        TypeOption(kind: .investment, title: .addAccountTypeInvestmentTitle, subtitle: .addAccountTypeInvestmentSubtitle,
                   symbol: "chart.line.uptrend.xyaxis"),
        TypeOption(kind: .loan, title: .addAccountTypeLoanTitle, subtitle: .addAccountTypeLoanSubtitle, symbol: "doc.text"),
        TypeOption(kind: .person, title: .addAccountTypePersonTitle, subtitle: .addAccountTypePersonSubtitle, symbol: "person"),
    ]

    fileprivate static func option(for kind: AccountKind) -> TypeOption {
        options.first { $0.kind == kind } ?? options[0]
    }
}

// MARK: - Hesap formu (ekle ve düzenle)

/// Türe göre hesap formu: ad, kurum, bakiye/borç, para birimi; kartta limit, kesim ve son ödeme günü, faiz, son 4 hane;
/// kredide kalan taksit, taksit tutarı, faiz ve taksit günü; kişide not (faizsiz). Kaydet'e basınca satır içi hatalar.
/// Yalnızca kullanıcının yazdıkları gönderilir (`AccountForm`); asgari ödeme, son ödeme tarihi, başlangıç borcu ve toplam
/// taksit sayısını sunucu hesaplar.
struct AcctAccountForm: View {
    let kind: AccountKind
    var existing: Account?
    /// Faizin sorulduğu taban (sunucunun `marketRules`'ı): ABD ve Kanada yıllık (APR), Türkiye aylık.
    var interestBasis: InterestBasis
    var submitTitle: LocalizedStringResource
    @Binding var isDirty: Bool
    /// Kayıt sürüyor: düğmede bekleme göstergesi.
    var busy: Bool
    var onSubmit: (AccountForm) -> Void

    @Environment(\.dynamicTypeSize) private var typeSize
    @State private var fields: AcctFormFields
    @State private var initial: AcctFormFields
    @State private var attempted = false
    @State private var failTick = 0
    @State private var successTick = 0
    /// Yeni hesabın kimliği: tekrar gönderilse de aynı kalır (sunucu ikinci kez eklemez).
    @State private var newID = UUID()

    /// `installmentsLeft`: düzenlenen kredinin kalan taksit sayısı (sunucu).
    init(kind: AccountKind, existing: Account? = nil, installmentsLeft: Int? = nil, interestBasis: InterestBasis = .monthly,
         submitTitle: LocalizedStringResource = .addAccountFormSubmit, isDirty: Binding<Bool> = .constant(false), busy: Bool = false,
         onSubmit: @escaping (AccountForm) -> Void) {
        self.kind = kind
        self.existing = existing
        self.interestBasis = interestBasis
        self.submitTitle = submitTitle
        self._isDirty = isDirty
        self.busy = busy
        self.onSubmit = onSubmit
        let start = AcctFormFields(kind: kind, account: existing, installmentsLeft: installmentsLeft, interestBasis: interestBasis)
        _fields = State(initialValue: start)
        _initial = State(initialValue: start)
    }

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: YBSpace.s4) {
                formFields
            }
            .padding(.horizontal, YBSpace.s4)
            .padding(.top, YBSpace.s2)
            .padding(.bottom, YBSpace.s8)
        }
        .scrollDismissesKeyboard(.interactively)
        .background(Color.ybBg.ignoresSafeArea())
        .safeAreaBar(edge: .bottom) {
            Button(action: submit) {
                Text(submitTitle).ybBusy(busy)
            }
            .buttonStyle(.yb(.primary, size: .block))
            .disabled(busy)
            .padding(.horizontal, YBSpace.s4)
            .padding(.vertical, YBSpace.s2)
        }
        .onChange(of: fields) { _, new in isDirty = new != initial }
        .sensoryFeedback(.error, trigger: failTick)
        .sensoryFeedback(.success, trigger: successTick)
    }

    // MARK: Alanlar

    @ViewBuilder
    private var formFields: some View {
        switch kind {
        case .bank:
            YBTextField(label: .addAccountFormAccountName, text: $fields.name, placeholder: .addAccountFormAccountNamePlaceholder, error: error(.name))
            pair(YBTextField(label: .addAccountFormBank, text: $fields.institution, placeholder: .addAccountFormBankPlaceholder, error: error(.institution)),
                 YBTextField(label: .addAccountFormLastFour, text: $fields.lastFour, placeholder: "5530", help: .addAccountFormOptional,
                             error: error(.lastFour), keyboard: .numberPad))
            amountField(.addAccountFormBalance)
            currencyPicker
            Text(.addAccountFormBankPasswordNote)
                .font(.footnote)
                .foregroundStyle(.ybTextSecondary)
        case .creditCard:
            YBTextField(label: .addAccountFormCardName, text: $fields.name, placeholder: .addAccountFormCardNamePlaceholder, error: error(.name))
            pair(YBTextField(label: .addAccountFormBank, text: $fields.institution, placeholder: .addAccountFormCardBankPlaceholder, error: error(.institution)),
                 YBTextField(label: .addAccountFormLastFour, text: $fields.lastFour, placeholder: "4821",
                             help: existing == nil ? LocalizedStringResource.addAccountFormOptional : .addAccountFormLastFourHelpRenewed,
                             error: error(.lastFour), keyboard: .numberPad))
            pair(YBTextField(label: .addAccountFormCreditLimit, text: $fields.limit, placeholder: .addAccountFormCreditLimitPlaceholder, error: error(.limit),
                             keyboard: .decimalPad, trailing: Fmt.symbol(for: currency), leadingUnit: Fmt.symbolLeads(currency)),
                 amountField(.addAccountFormCardBalance))
            pair(dayPicker(.addAccountFormStatementDay, selection: $fields.statementDay),
                 dayPicker(.addAccountFormDueDay, selection: $fields.dueDay))
            pair(rateField, minimumPercentField)
            Text(.addAccountFormCardDataNote)
                .font(.footnote)
                .foregroundStyle(.ybTextSecondary)
        case .cash:
            YBTextField(label: .addAccountFormName, text: $fields.name, placeholder: .addAccountFormCashNamePlaceholder, error: error(.name))
            amountField(.addAccountFormBalance)
            currencyPicker
        case .investment:
            YBTextField(label: .addAccountFormAccountName, text: $fields.name, placeholder: .addAccountFormInvestmentNamePlaceholder, error: error(.name))
            YBTextField(label: .addAccountFormBrokerage, text: $fields.institution, placeholder: .addAccountFormBrokeragePlaceholder, help: .addAccountFormOptional)
            amountField(.addAccountFormCurrentValue)
            YBTextField(label: .addAccountFormHoldings, text: $fields.note, placeholder: .addAccountFormHoldingsPlaceholder, help: .addAccountFormOptional)
            currencyPicker
            SimulationNote(text: .accountTrackingOnlyNote)
        case .loan:
            YBTextField(label: .addAccountFormLoanName, text: $fields.name, placeholder: .addAccountFormLoanNamePlaceholder, error: error(.name))
            YBTextField(label: .addAccountFormBank, text: $fields.institution, placeholder: .addAccountFormLoanBankPlaceholder, error: error(.institution))
            amountField(.addAccountFormRemainingBalance)
            pair(YBTextField(label: .addAccountFormPaymentsLeft, text: $fields.installments, placeholder: "18", error: error(.installments),
                             keyboard: .numberPad),
                 YBTextField(label: .addAccountFormMonthlyPayment, text: $fields.installmentAmount, placeholder: .addAccountFormMonthlyPaymentPlaceholder,
                             error: error(.installmentAmount), keyboard: .decimalPad, trailing: Fmt.symbol(for: currency),
                             leadingUnit: Fmt.symbolLeads(currency)))
            pair(rateField, dayPicker(.addAccountFormLoanDueDay, selection: $fields.paymentDay))
        case .person:
            YBTextField(label: .addAccountFormPersonName, text: $fields.name, placeholder: .addAccountFormPersonNamePlaceholder, error: error(.name))
            amountField(.addAccountFormAmountOwed, help: .addAccountFormAmountOwedHelp)
            YBTextField(label: .addAccountFormNote, text: $fields.note, placeholder: .addAccountFormNotePlaceholder, help: .addAccountFormOptional)
            HStack(alignment: .top, spacing: YBSpace.s3) {
                IconTile(systemImage: "percent", primary: true)
                Text(.addAccountFormPersonInterestNote)
                    .font(.subheadline)
                    .foregroundStyle(.ybText)
                    .padding(.top, 5)
            }
            .accessibilityElement(children: .combine)
        }
    }

    /// Tutar alanlarının para birimi: borçlarda temel para birimi (sunucu öyle kaydeder), diğerlerinde seçilen.
    private var currency: String { kind.isLiability ? (existing?.currency ?? Fmt.defaultCurrency) : fields.currency }

    private func amountField(_ label: LocalizedStringResource, help: LocalizedStringResource? = nil) -> some View {
        YBTextField(label: label, text: $fields.amount, placeholder: .addAccountFormAmountPlaceholder, help: help,
                    error: error(.amount), keyboard: .decimalPad, trailing: Fmt.symbol(for: currency),
                    leadingUnit: Fmt.symbolLeads(currency))
    }

    /// ABD ve Kanada'da yıllık oran (APR), Türkiye'de aylık oran sorulur; aylığa çevirmeyi sunucu yapar.
    private var annualRate: Bool { interestBasis == .annual }

    private var rateField: some View {
        YBTextField(label: annualRate ? LocalizedStringResource.addAccountFormAnnualInterest : .addAccountFormMonthlyInterest,
                    text: $fields.rate,
                    placeholder: annualRate ? LocalizedStringResource.addAccountFormAnnualInterestPlaceholder
                                            : .addAccountFormMonthlyInterestPlaceholder,
                    help: kind == .creditCard ? LocalizedStringResource.addAccountFormMonthlyInterestHelp : nil,
                    error: error(.rate), keyboard: .decimalPad)
    }

    /// Asgari ödeme oranı ülkeye ve limite göre değişir; kullanıcı ekstresindeki oranı yazar. Boşsa sunucu ülkenin
    /// kuralını uygular (ABD en az 35 $ ya da %1 + faiz, Kanada en az 10 $ ya da %3, Türkiye limite göre %20 ya da %40).
    private var minimumPercentField: some View {
        YBTextField(label: .addAccountFormMinimumPayment, text: $fields.minimumPercent,
                    placeholder: .addAccountFormMinimumPaymentAuto, help: .addAccountFormMinimumPaymentHelpAuto,
                    error: error(.minimumPercent), keyboard: .decimalPad)
    }

    private var currencyPicker: some View {
        VStack(alignment: .leading, spacing: YBSpace.s2) {
            Text(.addAccountFormCurrency).font(.subheadline.weight(.medium)).foregroundStyle(.ybText)
            Picker(.addAccountFormCurrency, selection: $fields.currency) {
                ForEach(currencyOptions, id: \.self) { code in
                    Text(verbatim: code).tag(code)
                }
            }
            .pickerStyle(.segmented)
            .sensoryFeedback(.selection, trigger: fields.currency)
        }
    }

    /// Para birimi seçenekleri: önce temel para birimi, sonra pazarın yaygın iki dövizi (TRY: USD, EUR; diğerleri:
    /// USD, CAD, EUR). Düzenlenen hesabın para birimi listede yoksa sona eklenir.
    private var currencyOptions: [String] {
        let base = Fmt.defaultCurrency
        let common = base == "TRY" ? ["USD", "EUR"] : ["USD", "CAD", "EUR"]
        var codes = [base] + common.filter { $0 != base }.prefix(2)
        if !codes.contains(fields.currency) { codes.append(fields.currency) }
        return codes
    }

    /// Ayın günü seçici ("Ayın 12’si", "Day 12").
    private func dayPicker(_ label: LocalizedStringResource, selection: Binding<Int>) -> some View {
        YBFieldBox(label: label, value: acctDayOfMonthText(selection.wrappedValue)) {
            Picker(label, selection: selection) {
                ForEach(1...31, id: \.self) { day in
                    Text(acctDayOfMonthText(day)).tag(day)
                }
            }
        }
    }

    /// İki alan yan yana; erişilebilirlik boyutlarında alt alta.
    @ViewBuilder
    private func pair(_ a: some View, _ b: some View) -> some View {
        if typeSize.isAccessibilitySize {
            VStack(alignment: .leading, spacing: YBSpace.s4) { a; b }
        } else {
            HStack(alignment: .top, spacing: YBSpace.s3) { a; b }
        }
    }

    // MARK: Doğrulama

    private enum FieldKey: Hashable {
        case name, institution, lastFour, amount, limit, rate, minimumPercent, installments, installmentAmount
    }

    private func error(_ key: FieldKey) -> String? {
        attempted ? errors[key] : nil
    }

    private var errors: [FieldKey: String] {
        var e: [FieldKey: String] = [:]
        if fields.name.acctTrimmed.isEmpty {
            e[.name] = kind == .person ? String(localized: .addAccountErrorPersonName) : String(localized: .addAccountErrorAccountName)
        }
        if [.bank, .creditCard, .loan].contains(kind), fields.institution.acctTrimmed.isEmpty {
            e[.institution] = String(localized: .addAccountErrorBankName)
        }
        let four = fields.lastFour.acctTrimmed
        if !four.isEmpty, four.count != 4 || !four.allSatisfy({ $0 >= "0" && $0 <= "9" }) {
            e[.lastFour] = String(localized: .addAccountErrorLastFour)
        }
        let amount = acctParseAmount(fields.amount)
        switch kind {
        case .bank:
            if amount == nil { e[.amount] = String(localized: .addAccountErrorInvalidAmount) }
        case .cash, .investment:
            if amount == nil { e[.amount] = String(localized: .addAccountErrorInvalidAmount) } else if let amount, amount < 0 { e[.amount] = String(localized: .addAccountErrorNegativeAmount) }
        case .creditCard:
            let limit = acctParseAmount(fields.limit)
            if limit == nil || (limit ?? 0) <= 0 { e[.limit] = String(localized: .addAccountErrorCreditLimit) }
            if amount == nil { e[.amount] = String(localized: .addAccountErrorCardBalance) }
            else if let amount, amount < 0 { e[.amount] = String(localized: .addAccountErrorNegativeBalance) }
            else if let amount, let limit, limit > 0, amount > limit { e[.amount] = String(localized: .addAccountErrorOverLimit) }
            if !fields.minimumPercent.acctTrimmed.isEmpty {
                if let p = acctParseAmount(fields.minimumPercent), p >= 1, p <= 100 {} else {
                    e[.minimumPercent] = String(localized: .addAccountErrorMinimumPaymentRange)
                }
            }
        case .loan:
            if (amount ?? 0) <= 0 { e[.amount] = String(localized: .addAccountErrorRemainingBalance) }
            if let n = Int(fields.installments.acctTrimmed), (1...480).contains(n) {} else { e[.installments] = String(localized: .addAccountErrorPaymentsLeft) }
            if (acctParseAmount(fields.installmentAmount) ?? 0) <= 0 { e[.installmentAmount] = String(localized: .addAccountErrorMonthlyPayment) }
        case .person:
            if (amount ?? 0) <= 0 { e[.amount] = String(localized: .addAccountErrorAmountOwed) }
        }
        if kind == .creditCard || kind == .loan, !fields.rate.acctTrimmed.isEmpty {
            let maxRate: Decimal = annualRate ? 240 : 20
            if let r = acctParseAmount(fields.rate), r >= 0, r <= maxRate {} else {
                e[.rate] = annualRate ? String(localized: .addAccountErrorAnnualInterestRange)
                                      : String(localized: .addAccountErrorInterestRange)
            }
        }
        return e
    }

    private func submit() {
        guard !busy else { return }
        acctHideKeyboard()
        attempted = true
        guard errors.isEmpty else {
            failTick += 1
            return
        }
        successTick += 1
        onSubmit(buildForm())
    }

    // MARK: Hesap

    /// Sunucuya gidecek form: yalnızca kullanıcının yazdıkları. Türün varsayılan metinleri (nakitte "Nakit", kişide
    /// "Faizsiz · not") kayda yazılmaz, uygulama kendi dilinde gösterir; düzenlemede değişmeyen tarih ve asgari tutarın
    /// korunması sunucudadır.
    private func buildForm() -> AccountForm {
        let institution = fields.institution.acctTrimmed
        let lastFour = fields.lastFour.acctTrimmed
        let note = fields.note.acctTrimmed
        let rate = fields.rate.acctTrimmed.isEmpty ? nil : acctParseAmount(fields.rate)
        var form = AccountForm(id: existing?.id ?? newID, kind: kind, name: fields.name.acctTrimmed,
                               balance: acctParseAmount(fields.amount) ?? 0)
        switch kind {
        case .bank:
            form.institution = institution
            form.lastFour = lastFour.isEmpty ? nil : lastFour
            form.currency = fields.currency
        case .cash:
            form.currency = fields.currency
        case .investment:
            form.institution = institution.isEmpty ? nil : institution
            form.currency = fields.currency
            form.note = note.isEmpty ? nil : note
        case .creditCard:
            form.institution = institution
            form.lastFour = lastFour.isEmpty ? nil : lastFour
            form.cardLimit = acctParseAmount(fields.limit)
            form.statementDay = fields.statementDay
            form.dueDay = fields.dueDay
            setRate(rate, on: &form)
            form.minimumPaymentPercent = fields.minimumPercent.acctTrimmed.isEmpty ? nil : acctParseAmount(fields.minimumPercent)
        case .loan:
            form.institution = institution
            form.remainingInstallments = Int(fields.installments.acctTrimmed)
            form.installmentAmount = acctParseAmount(fields.installmentAmount)
            setRate(rate, on: &form)
            form.dueDay = fields.paymentDay
        case .person:
            form.note = note.isEmpty ? nil : note
        }
        return form
    }

    /// Faiz pazarın tabanıyla gider: yıllık (APR) ya da aylık.
    private func setRate(_ rate: Decimal?, on form: inout AccountForm) {
        if annualRate {
            form.annualInterestPercent = rate
        } else {
            form.monthlyInterestPercent = rate
        }
    }
}

/// Form alanlarının metin hâli (değişiklik kontrolü için karşılaştırılabilir).
struct AcctFormFields: Equatable {
    var name = ""
    var institution = ""
    var lastFour = ""
    var amount = ""
    var currency = Fmt.defaultCurrency
    var limit = ""
    var statementDay = 1
    var dueDay = 11
    /// Faiz: pazarın tabanında (yıllık APR ya da aylık).
    var rate = ""
    /// Kart asgari ödeme oranı; boşsa sunucu ülkenin kuralını uygular.
    var minimumPercent = ""
    var installments = ""
    var installmentAmount = ""
    var paymentDay = 1
    var note = ""

    init(kind: AccountKind, account: Account?, installmentsLeft: Int? = nil, interestBasis: InterestBasis = .monthly) {
        guard let a = account else { return }
        name = a.name
        if kind == .bank || kind == .creditCard || kind == .loan || kind == .investment { institution = a.institution }
        lastFour = a.lastFour ?? ""
        amount = acctAmountFieldText(a.balance)
        currency = a.currency
        limit = acctAmountFieldText(a.cardLimit)
        statementDay = a.statementDay ?? 1
        let day = a.nextPaymentDate.map { AppClock.calendar.component(.day, from: $0) }
        dueDay = day ?? 11
        paymentDay = day ?? 1
        let shownRate = interestBasis == .annual ? a.annualInterestPercent : a.monthlyInterestPercent
        rate = shownRate.map { Fmt.number($0) } ?? ""
        if let percent = a.minimumPaymentPercent {
            minimumPercent = Fmt.number(percent, fraction: percent == percent.rounded(0) ? 0 : 2)
        }
        if let installmentsLeft { installments = String(installmentsLeft) }
        installmentAmount = acctAmountFieldText(a.nextPaymentAmount ?? a.minimumPayment)
        switch kind {
        case .person:
            // Eski kayıtlarda sunucu notu "Faizsiz · …" ya da "tarih yok" diye yazıyordu; kullanıcının notu ayıklanır.
            note = a.personNote ?? ""
        case .investment:
            note = a.note ?? ""
        default:
            break
        }
    }
}

// MARK: - Hesabı düzenle (sheet)

/// Hesap detayındaki "Düzenle": aynı form, kaydedilmemiş değişiklikte aşağı çekme kapalı ve onay sorulur.
struct AcctEditAccountSheet: View {
    let account: Account
    @Environment(AppStore.self) private var store
    @Environment(Router.self) private var router
    @Environment(\.dismiss) private var dismiss
    @State private var isDirty = false
    @State private var confirmDiscard = false
    /// Değişiklik sunucuda kaydediliyor.
    @State private var saving = false

    var body: some View {
        NavigationStack {
            AcctAccountForm(kind: account.kind, existing: account,
                            installmentsLeft: store.debtStatus(account.id)?.installmentsLeft,
                            interestBasis: store.marketRules.interestBasis,
                            submitTitle: .commonSave, isDirty: $isDirty,
                            busy: saving) { form in
                save(form)
            }
            .navigationTitle(acctEditTitle(account.kind))
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    Button(.commonCancel) {
                        if isDirty { confirmDiscard = true } else { dismiss() }
                    }
                    .disabled(saving)
                }
                ToolbarItemGroup(placement: .keyboard) {
                    Spacer()
                    Button(.commonDone, action: acctHideKeyboard)
                }
            }
            .ybDiscardGuard(isDirty: isDirty, isAsking: $confirmDiscard) { dismiss() }
        }
        // Sürükleme tutamağı yok (ybSheet görünür tutamak ekler); bu yüzden sunum ayarları burada.
        .presentationCornerRadius(YBRadius.sheet)
        .presentationBackground(Color.ybBg)
        .interactiveDismissDisabled(saving)
    }

    /// Hesap sunucuda güncellenir; "Geri al" önceki kaydı geri koyar.
    private func save(_ form: AccountForm) {
        guard !saving else { return }
        let original = account
        let store = store
        let router = router
        saving = true
        Task {
            let saved = await router.perform { try await store.perform(.updateAccount(form)) }
            saving = false
            guard saved else { return }
            router.showToast(acctUpdatedToast(original.kind), undo: router.undo {
                try await store.perform(.restoreAccount(original))
            })
            dismiss()
        }
    }
}

// MARK: - Yardımcılar

extension String {
    /// Baş ve sondaki boşluklar atılmış hâl.
    var acctTrimmed: String { trimmingCharacters(in: .whitespacesAndNewlines) }
}

/// Klavyeyi kapatır ("Bitti").
func acctHideKeyboard() {
    UIApplication.shared.sendAction(#selector(UIResponder.resignFirstResponder), to: nil, from: nil, for: nil)
}

#Preview("Tür seçici") {
    NavigationStack {
        AddAccountView()
    }
    .environment(AppStore(mode: .demo))
    .environment(Router())
}

#Preview("Kredi kartı formu") {
    NavigationStack {
        AcctAccountForm(kind: .creditCard) { _ in }
            .navigationTitle(.addAccountTypeCreditCardTitle)
            .navigationBarTitleDisplayMode(.inline)
    }
    .environment(AppStore(mode: .demo))
    .environment(Router())
}
