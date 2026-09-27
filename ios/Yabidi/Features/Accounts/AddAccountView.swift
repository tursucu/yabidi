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
        .navigationTitle(kind.map { Self.option(for: $0).title } ?? "Hesap ekle")
        .navigationBarTitleDisplayMode(.inline)
        .navigationBarBackButtonHidden(kind != nil)
        .toolbar {
            if kind != nil {
                ToolbarItem(placement: .topBarLeading) {
                    Button { select(nil) } label: {
                        Image(systemName: "chevron.left")
                    }
                    .accessibilityLabel("Geri")
                    .accessibilityHint("Hesap türlerine döner")
                }
            }
            ToolbarItemGroup(placement: .keyboard) {
                Spacer()
                Button("Bitti", action: acctHideKeyboard)
            }
        }
    }

    // MARK: Tür seçici

    private var chooser: some View {
        YBPage {
            let showsDocument = onSave == nil && Capabilities.documentReading
            if showsDocument {
                documentCard
            }
            YBSectionHeader(title: showsDocument ? "Ya da türünü seç" : "Türünü seç")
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
            Text("Banka şifreni hiçbir zaman sormayız. Açık bankacılık bağlantısı yakında.")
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
                    Text("Belgeden ekle").font(.headline).foregroundStyle(.ybText)
                    Text("Ekstre ya da döküm gönder; hesabı ve hareketleri ben çıkarayım.")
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
            router.showToast("Hesap eklendi", undo: router.undo {
                try await store.perform(.deleteAccount(form.id))
            })
            dismiss()
        }
    }

    // MARK: Türler

    fileprivate struct TypeOption: Identifiable {
        let kind: AccountKind
        let title: String
        let subtitle: String
        let symbol: String
        var id: AccountKind { kind }
    }

    fileprivate static let options: [TypeOption] = [
        TypeOption(kind: .bank, title: "Banka hesabı", subtitle: "Vadesiz, birikim, döviz", symbol: "building.columns"),
        TypeOption(kind: .creditCard, title: "Kredi kartı", subtitle: "Limit, kesim ve son ödeme günü", symbol: "creditcard"),
        TypeOption(kind: .cash, title: "Nakit", subtitle: "Cüzdan, kasa", symbol: "banknote"),
        TypeOption(kind: .investment, title: "Yatırım hesabı", subtitle: "Fon, hisse, altın · değeri elle ya da dökümle",
                   symbol: "chart.line.uptrend.xyaxis"),
        TypeOption(kind: .loan, title: "Kredi", subtitle: "Taksit sayısı ve tutarı", symbol: "doc.text"),
        TypeOption(kind: .person, title: "Kişiye borç", subtitle: "Arkadaş, aile · faizsiz olabilir", symbol: "person"),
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
    var submitTitle: LocalizedStringKey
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
         submitTitle: LocalizedStringKey = "Hesabı ekle", isDirty: Binding<Bool> = .constant(false), busy: Bool = false,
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
                if kind == .bank && existing == nil {
                    bankConnectRow
                }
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
            YBTextField(label: "Hesap adı", text: $fields.name, placeholder: "Maaş hesabı", error: error(.name))
            pair(YBTextField(label: "Banka", text: $fields.institution, placeholder: "Ziraat", error: error(.institution)),
                 YBTextField(label: "Son 4 hane", text: $fields.lastFour, placeholder: "5530", help: "İsteğe bağlı",
                             error: error(.lastFour), keyboard: .numberPad))
            amountField("Bakiye")
            currencyPicker
            Text("Banka şifreni hiçbir zaman sormayız.")
                .font(.footnote)
                .foregroundStyle(.ybTextSecondary)
        case .creditCard:
            YBTextField(label: "Kart adı", text: $fields.name, placeholder: "Garanti Bonus", error: error(.name))
            pair(YBTextField(label: "Banka", text: $fields.institution, placeholder: "Garanti BBVA", error: error(.institution)),
                 YBTextField(label: "Son 4 hane", text: $fields.lastFour, placeholder: "4821",
                             help: existing == nil ? "İsteğe bağlı" : "Kart yenilenince güncelle",
                             error: error(.lastFour), keyboard: .numberPad))
            pair(YBTextField(label: "Kart limiti", text: $fields.limit, placeholder: "40.000,00", error: error(.limit),
                             keyboard: .decimalPad, trailing: Fmt.symbol(for: Fmt.defaultCurrency)),
                 amountField("Güncel borç"))
            pair(dayPicker("Hesap kesim", selection: $fields.statementDay),
                 dayPicker("Son ödeme", selection: $fields.dueDay))
            pair(rateField, minimumPercentField)
            Text("Kart numarasının tamamını, CVV'yi ve son kullanma tarihini hiçbir zaman sormayız.")
                .font(.footnote)
                .foregroundStyle(.ybTextSecondary)
        case .cash:
            YBTextField(label: "Ad", text: $fields.name, placeholder: "Cüzdan", error: error(.name))
            amountField("Bakiye")
            currencyPicker
        case .investment:
            YBTextField(label: "Hesap adı", text: $fields.name, placeholder: "Yatırım hesabı", error: error(.name))
            YBTextField(label: "Aracı kurum", text: $fields.institution, placeholder: "Kurum adı", help: "İsteğe bağlı")
            amountField("Güncel değer")
            YBTextField(label: "İçerik", text: $fields.note, placeholder: "Fon, hisse, altın", help: "İsteğe bağlı")
            currencyPicker
            SimulationNote(text: "Yalnızca takip içindir, tavsiye değildir.")
        case .loan:
            YBTextField(label: "Kredi adı", text: $fields.name, placeholder: "İhtiyaç kredisi", error: error(.name))
            YBTextField(label: "Banka", text: $fields.institution, placeholder: "Akbank", error: error(.institution))
            amountField("Kalan borç")
            pair(YBTextField(label: "Kalan taksit", text: $fields.installments, placeholder: "18", error: error(.installments),
                             keyboard: .numberPad),
                 YBTextField(label: "Taksit tutarı", text: $fields.installmentAmount, placeholder: "2.130,00",
                             error: error(.installmentAmount), keyboard: .decimalPad,
                             trailing: Fmt.symbol(for: Fmt.defaultCurrency)))
            pair(rateField, dayPicker("Taksit günü", selection: $fields.paymentDay))
        case .person:
            YBTextField(label: "Kişi", text: $fields.name, placeholder: "Ablam", error: error(.name))
            amountField("Borç tutarı", help: "Bu kişiye olan borcun.")
            YBTextField(label: "Not", text: $fields.note, placeholder: "Ör. yaz sonuna kadar", help: "İsteğe bağlı")
            HStack(alignment: .top, spacing: YBSpace.s3) {
                IconTile(systemImage: "percent", primary: true)
                Text("Kişisel borçlar faizsiz izlenir; borç planında faiz eklenmez.")
                    .font(.subheadline)
                    .foregroundStyle(.ybText)
                    .padding(.top, 5)
            }
            .accessibilityElement(children: .combine)
        }
    }

    private func amountField(_ label: String, help: String? = nil) -> some View {
        YBTextField(label: label, text: $fields.amount, placeholder: "0,00", help: help, error: error(.amount),
                    keyboard: .decimalPad, trailing: Fmt.symbol(for: kind.isLiability ? Fmt.defaultCurrency : fields.currency))
    }

    /// ABD ve Kanada'da yıllık oran (APR), Türkiye'de aylık oran sorulur; aylığa çevirmeyi sunucu yapar.
    private var annualRate: Bool { interestBasis == .annual }

    private var rateField: some View {
        YBTextField(label: annualRate ? "Yıllık faiz (APR)" : "Aylık faiz (%)", text: $fields.rate,
                    placeholder: annualRate ? "22,15" : "4,25",
                    help: kind == .creditCard ? "Borç planı bu oranla hesaplanır." : nil,
                    error: error(.rate), keyboard: .decimalPad)
    }

    /// Asgari ödeme oranı ülkeye ve limite göre değişir; kullanıcı ekstresindeki oranı yazar. Boşsa sunucu ülkenin
    /// kuralını uygular (ABD en az 35 $ ya da %1 + faiz, Kanada en az 10 $ ya da %3, Türkiye limite göre %20 ya da %40).
    private var minimumPercentField: some View {
        YBTextField(label: "Asgari ödeme (%)", text: $fields.minimumPercent, placeholder: "Otomatik",
                    help: "Ekstrende yazan oran; boşsa ülkenin kuralı", error: error(.minimumPercent), keyboard: .decimalPad)
    }

    private var currencyPicker: some View {
        VStack(alignment: .leading, spacing: YBSpace.s2) {
            Text("Para birimi").font(.subheadline.weight(.medium)).foregroundStyle(.ybText)
            Picker("Para birimi", selection: $fields.currency) {
                ForEach(["TRY", "USD", "EUR"], id: \.self) { code in
                    Text(code).tag(code)
                }
            }
            .pickerStyle(.segmented)
            .sensoryFeedback(.selection, trigger: fields.currency)
        }
    }

    /// Ayın günü seçici ("Ayın 12’si").
    private func dayPicker(_ label: String, selection: Binding<Int>) -> some View {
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

    /// Açık bankacılık bağlantısı: ilk sürümde yok ("Yakında").
    private var bankConnectRow: some View {
        HStack(spacing: YBSpace.s3) {
            IconTile(systemImage: "link")
            VStack(alignment: .leading, spacing: 2) {
                Text("Bankayla bağlan").font(.body).foregroundStyle(.ybTextDisabled)
                Text("Bakiye ve hareketler otomatik gelsin").font(.footnote).foregroundStyle(.ybTextSecondary)
            }
            .frame(maxWidth: .infinity, alignment: .leading)
            YBBadge(text: "Yakında", tone: .neutral)
        }
        .padding(.horizontal, YBSpace.s4)
        .padding(.vertical, 10)
        .frame(minHeight: 52)
        .background(.ybSurface, in: RoundedRectangle(cornerRadius: YBRadius.lg, style: .continuous))
        .overlay {
            RoundedRectangle(cornerRadius: YBRadius.lg, style: .continuous).strokeBorder(.ybBorder, lineWidth: 1)
        }
        .accessibilityElement(children: .combine)
        .accessibilityHint("Açık bankacılık bağlantısı yakında. Şimdilik bakiyeyi elle gir.")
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
            e[.name] = kind == .person ? "Kişinin adını yaz." : "Hesaba bir ad ver."
        }
        if [.bank, .creditCard, .loan].contains(kind), fields.institution.acctTrimmed.isEmpty {
            e[.institution] = "Banka adını yaz."
        }
        let four = fields.lastFour.acctTrimmed
        if !four.isEmpty, four.count != 4 || !four.allSatisfy({ $0 >= "0" && $0 <= "9" }) {
            e[.lastFour] = "4 rakam olmalı."
        }
        let amount = acctParseAmount(fields.amount)
        switch kind {
        case .bank:
            if amount == nil { e[.amount] = "Geçerli bir tutar yaz." }
        case .cash, .investment:
            if amount == nil { e[.amount] = "Geçerli bir tutar yaz." } else if let amount, amount < 0 { e[.amount] = "Tutar eksi olamaz." }
        case .creditCard:
            let limit = acctParseAmount(fields.limit)
            if limit == nil || (limit ?? 0) <= 0 { e[.limit] = "Kart limitini yaz." }
            if amount == nil { e[.amount] = "Güncel borcu yaz; yoksa 0." }
            else if let amount, amount < 0 { e[.amount] = "Borç eksi olamaz." }
            else if let amount, let limit, limit > 0, amount > limit { e[.amount] = "Borç, limitten büyük olamaz." }
            if !fields.minimumPercent.acctTrimmed.isEmpty {
                if let p = acctParseAmount(fields.minimumPercent), p >= 1, p <= 100 {} else {
                    e[.minimumPercent] = "1 ile 100 arasında bir oran yaz."
                }
            }
        case .loan:
            if (amount ?? 0) <= 0 { e[.amount] = "Kalan borcu yaz." }
            if let n = Int(fields.installments.acctTrimmed), (1...480).contains(n) {} else { e[.installments] = "Kalan taksit sayısını yaz." }
            if (acctParseAmount(fields.installmentAmount) ?? 0) <= 0 { e[.installmentAmount] = "Taksit tutarını yaz." }
        case .person:
            if (amount ?? 0) <= 0 { e[.amount] = "Borç tutarını yaz." }
        }
        if kind == .creditCard || kind == .loan, !fields.rate.acctTrimmed.isEmpty {
            let maxRate: Decimal = annualRate ? 240 : 20
            if let r = acctParseAmount(fields.rate), r >= 0, r <= maxRate {} else {
                e[.rate] = annualRate ? "0 ile 240 arasında bir oran yaz." : "0 ile 20 arasında bir oran yaz."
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

    /// Sunucuya gidecek form: yalnızca kullanıcının yazdıkları. Nakitte kurum "Nakit", kişide "Faizsiz · not" ve
    /// düzenlemede değişmeyen tarih ve asgari tutarın korunması sunucudadır.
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
            let raw = (a.note ?? "").replacingOccurrences(of: "Faizsiz · ", with: "")
            note = raw == "tarih yok" ? "" : raw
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
                            submitTitle: "Kaydet", isDirty: $isDirty,
                            busy: saving) { form in
                save(form)
            }
            .navigationTitle(acctEditTitle(account.kind))
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    Button("Vazgeç") {
                        if isDirty { confirmDiscard = true } else { dismiss() }
                    }
                    .disabled(saving)
                }
                ToolbarItemGroup(placement: .keyboard) {
                    Spacer()
                    Button("Bitti", action: acctHideKeyboard)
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
            .navigationTitle("Kredi kartı")
            .navigationBarTitleDisplayMode(.inline)
    }
    .environment(AppStore(mode: .demo))
    .environment(Router())
}
