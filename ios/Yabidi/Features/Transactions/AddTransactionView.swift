import SwiftUI

/// `YbAdd`: hareket ekle / düzenle (tam sheet). Tür, tutar (TRY/USD/EUR), açıklama, kategori, hesap,
/// tarih, taksit (yalnızca kredi kartı), not ve "Tekrarlayan". Kaydedilmemiş değişiklik varken kapatma onay ister.
struct AddTransactionView: View {
    var draft: TransactionDraft?
    var editingID: UUID?
    /// Tekrarlayanlar ekranından açılınca "Tekrarlayan" anahtarı açık başlar.
    var startsRecurring: Bool

    @Environment(AppStore.self) private var store

    init(draft: TransactionDraft? = nil, editingID: UUID? = nil, startsRecurring: Bool = false) {
        self.draft = draft
        self.editingID = editingID
        self.startsRecurring = startsRecurring
    }

    var body: some View {
        // Form durumu ilk karede hazır olsun diye başlangıç değerleri burada hesaplanır (yalnızca ilk oluşturmada kullanılır).
        AddTransactionSheet(seed: AddSeed(store: store, draft: draft, editingID: editingID, startsRecurring: startsRecurring),
                            draft: startsRecurring ? nil : draft, editingID: editingID)
    }
}

// MARK: - Sheet

private struct AddTransactionSheet: View {
    let draft: TransactionDraft?
    let editingID: UUID?

    @Environment(AppStore.self) private var store
    @Environment(Router.self) private var router
    @Environment(\.dismiss) private var dismiss
    @ScaledMetric(relativeTo: .largeTitle) private var amountBase: CGFloat = 44

    @State private var form: AddForm
    @State private var initialForm: AddForm
    /// Seçilen günün saati bu kaynaktan gelir (yeni harekette şimdiki saat, düzenlemede kayıtlı saat).
    @State private var timeSource: Date
    /// Kategori asistandan ya da geçmiş hareketlerden önerildi ("AI önerisi" rozeti).
    @State private var categorySuggested: Bool
    /// Öneri başlıktan (geçmiş hareketler) geldi; başlık değişince güncellenebilir.
    @State private var categoryFromHistory = false
    @State private var showCategorySheet = false
    @State private var confirmDiscard = false
    @State private var savedFeedback = 0
    /// Kayıt sunucuda sürüyor (Kaydet düğmesinde bekleme göstergesi).
    @State private var saving = false
    /// Sunucunun önizlemesi: taksit tutarı, TL karşılığı, kart ekstresinin ayı.
    @State private var preview: TransactionPreview?
    @FocusState private var focus: AddField?

    init(seed: AddSeed, draft: TransactionDraft?, editingID: UUID?) {
        self.draft = draft
        self.editingID = editingID
        _form = State(initialValue: seed.form)
        _initialForm = State(initialValue: seed.form)
        _timeSource = State(initialValue: seed.timeSource)
        _categorySuggested = State(initialValue: seed.categorySuggested)
    }

    // MARK: Türetilen değerler

    private var editing: Transaction? { editingID.flatMap { store.transaction($0) } }
    /// Yazılan tutar: "1250", "1.250,50", "1250.5" (yazarken biçimlenmez; odak kalkınca "1.250,50" olur).
    private var amount: Decimal { AmountParser.parse(form.amountText).map { max($0, 0) } ?? 0 }
    private var selectedAccount: Account? { store.account(form.accountID) }
    private var installmentsAllowed: Bool { form.kind == .expense && selectedAccount?.kind == .creditCard }
    private var isDirty: Bool { form != initialForm }

    private var canSave: Bool {
        guard amount > 0 else { return false }
        switch form.kind {
        case .expense: return form.category != nil
        case .income: return true
        case .transfer: return form.accountID != nil && form.toAccountID != nil && form.accountID != form.toAccountID
        }
    }

    private var saveHint: String? {
        guard amount > 0 else { return nil }
        switch form.kind {
        case .expense where form.category == nil: return String(localized: .txAddSaveHintCategory)
        case .transfer where !canSave: return String(localized: .txAddSaveHintTransfer)
        default: return nil
        }
    }

    // MARK: Gövde

    var body: some View {
        NavigationStack {
            ScrollView {
                VStack(alignment: .leading, spacing: YBSpace.s4) {
                    kindPicker
                    amountBlock
                    titleField
                    detailsList
                    dateSection
                    if form.kind == .expense { installmentSection }
                    noteField
                    recurringToggle
                }
                .padding(.horizontal, YBSpace.s4)
                .padding(.top, YBSpace.s2)
                .padding(.bottom, YBSpace.s6)
            }
            .scrollDismissesKeyboard(.interactively)
            .safeAreaInset(edge: .bottom) { bottomBar }
            .navigationTitle(editingID != nil ? String(localized: .txEditTitle) : String(localized: .txAddTitle))
            .navigationBarTitleDisplayMode(.inline)
            .toolbar { toolbarContent }
            .ybDiscardGuard(isDirty: isDirty, isAsking: $confirmDiscard,
                            message: .txAddDiscardMessage) { dismiss() }
        }
        .ybSheet()
        .sheet(isPresented: $showCategorySheet) {
            let suggestion = categorySuggestion
            TxCategorySheet(selected: form.category, suggestion: suggestion?.category, suggestionReason: suggestion?.reason) { category in
                form.category = category
                categorySuggested = false
                categoryFromHistory = false
            }
        }
        .sensoryFeedback(.success, trigger: savedFeedback)
        .sensoryFeedback(.selection, trigger: form.kind)
        .sensoryFeedback(.selection, trigger: form.installments)
        .task {
            // Yeni harekette tutar alanı odaklanır (sheet açılış animasyonundan sonra).
            guard editingID == nil, form.amountText.isEmpty else { return }
            try? await Task.sleep(for: .milliseconds(450))
            focus = .amount
        }
        // Tutar alanı yazarken yeniden yazılmaz (araya binlik noktası girerken gelen tuş kaybolmasın); odağa girince
        // gruplama kalkar, odak kalkınca Türkçe biçime döner ("1.250,50").
        .onChange(of: focus) { old, new in
            if new == .amount {
                form.amountText = TxAmountFormat.editingText(form.amountText)
            } else if old == .amount {
                form.amountText = TxAmountFormat.displayText(form.amountText)
            }
        }
        .onChange(of: form.kind) { _, _ in AddRules.normalize(&form, in: store) }
        .onChange(of: form.accountID) { _, _ in AddRules.normalize(&form, in: store) }
        .onChange(of: form.title) { _, title in suggestCategory(for: title) }
        .task(id: previewRequest) { await loadPreview(previewRequest) }
        .interactiveDismissDisabled(saving)
    }

    @ToolbarContentBuilder
    private var toolbarContent: some ToolbarContent {
        ToolbarItem(placement: .cancellationAction) {
            Button {
                if isDirty { confirmDiscard = true } else { dismiss() }
            } label: {
                Image(systemName: "xmark")
            }
            .accessibilityLabel(.commonCancel)
        }
        ToolbarItem(placement: .confirmationAction) {
            Button(action: save) {
                YBToolbarBusyIcon(systemImage: "checkmark", busy: saving)
            }
            .buttonStyle(.glassProminent)
            .tint(.ybPrimary)
            .disabled(!canSave || saving)
            .accessibilityLabel(.commonSave)
        }
        ToolbarItemGroup(placement: .keyboard) {
            Spacer()
            Button(.commonDone) { focus = nil }
        }
    }

    // MARK: Tür ve tutar

    private var kindPicker: some View {
        Picker(.txKindLabel, selection: $form.kind) {
            Text(.commonExpense).tag(TransactionKind.expense)
            Text(.commonIncome).tag(TransactionKind.income)
            Text(.commonTransfer).tag(TransactionKind.transfer)
        }
        .pickerStyle(.segmented)
        .labelsHidden()
    }

    private var amountFontSize: CGFloat {
        let count = form.amountText.count
        return amountBase * (count > 11 ? 0.68 : (count > 8 ? 0.82 : 1))
    }

    private var amountBlock: some View {
        VStack(spacing: 6) {
            HStack(alignment: .firstTextBaseline, spacing: 6) {
                // Simge yerel ayarın para biçimindeki yerde: "$ 85", "85 ₺".
                if Fmt.symbolLeads(form.currency) { amountSymbol }
                TextField(.txAddAmountLabel, text: $form.amountText, prompt: Text(verbatim: "0").foregroundStyle(Color.ybTextTertiary))
                    .keyboardType(.decimalPad)
                    .focused($focus, equals: .amount)
                    .font(.system(size: amountFontSize, weight: .semibold, design: .rounded))
                    .monospacedDigit()
                    .multilineTextAlignment(.center)
                    .foregroundStyle(form.kind == .income ? Color.ybPositive : Color.ybText)
                    .fixedSize()
                    .accessibilityLabel(.txAddAmountLabel)
                if !Fmt.symbolLeads(form.currency) { amountSymbol }
            }
            .frame(maxWidth: .infinity)
            .contentShape(Rectangle())
            .onTapGesture { focus = .amount }

            currencyMenu

            // Temel para birimindeki karşılığı ve kur sunucudan (önizleme; sunucu yalnızca temel para birimi TRY iken verir).
            if form.currency != store.baseCurrency, amount > 0, let approx = preview?.approxTRY {
                Text(preview?.fxRate.map { "≈ \(Fmt.money(approx)) · 1 \(form.currency) = \(Fmt.money($0))" } ?? "≈ \(Fmt.money(approx))")
                    .font(.footnote)
                    .foregroundStyle(.ybTextSecondary)
            }
        }
        .padding(.vertical, YBSpace.s2)
    }

    private var amountSymbol: some View {
        Text(verbatim: Fmt.symbol(for: form.currency))
            .font(.system(size: amountFontSize, weight: .semibold, design: .rounded))
            .foregroundStyle(.ybTextSecondary)
            .accessibilityHidden(true)
    }

    private var currencyMenu: some View {
        Menu {
            Picker(.txAddCurrencyLabel, selection: $form.currency) {
                ForEach(TxFX.currencies, id: \.self) { code in
                    Text(verbatim: "\(code) · \(TxFX.name(code))").tag(code)
                }
            }
        } label: {
            HStack(spacing: YBSpace.s1) {
                Text(verbatim: form.currency)
                Image(systemName: "chevron.down").font(.caption2.weight(.bold))
            }
            .font(.subheadline.weight(.semibold))
            .foregroundStyle(.ybText)
            .padding(.horizontal, YBSpace.s3)
            .frame(minHeight: YBSize.controlSm)
            .background(.ybSurface2, in: Capsule())
            .frame(minHeight: YBSize.touchMin)
            .contentShape(Rectangle())
        }
        .menuStyle(.button)
        .buttonStyle(.plain)
        .accessibilityLabel(.txAddCurrencyA11y(currencyCode: form.currency))
    }

    private var titlePrompt: String {
        switch form.kind {
        case .expense: String(localized: .txAddTitlePlaceholderExpense)
        case .income: String(localized: .txAddTitlePlaceholderIncome)
        case .transfer: String(localized: .txAddTitlePlaceholderTransfer)
        }
    }

    private var titleField: some View {
        TextField(.txAddTitleLabel, text: $form.title, prompt: Text(titlePrompt).foregroundStyle(Color.ybTextTertiary))
            .font(.body)
            .foregroundStyle(.ybText)
            .focused($focus, equals: .title)
            .submitLabel(.done)
            .padding(.horizontal, YBSpace.s4)
            .frame(minHeight: YBSize.controlMd)
            .background(.ybSurface2, in: RoundedRectangle(cornerRadius: YBRadius.md, style: .continuous))
            .overlay {
                RoundedRectangle(cornerRadius: YBRadius.md, style: .continuous)
                    .strokeBorder(focus == .title ? Color.ybPrimary : Color.clear, lineWidth: 2)
            }
    }

    // MARK: Kategori ve hesap

    private var detailsList: some View {
        YBList(style: .inset) {
            switch form.kind {
            case .expense:
                categoryRow
                accountMenu(destination: false)
            case .income:
                accountMenu(destination: false)
            case .transfer:
                accountMenu(destination: false)
                accountMenu(destination: true)
            }
        }
    }

    private var categoryRow: some View {
        Button {
            focus = nil
            showCategorySheet = true
        } label: {
            HStack(spacing: YBSpace.s3) {
                if let category = form.category {
                    YBCategoryBadge(category: category)
                } else {
                    YBIconBadge(systemImage: "square.grid.2x2", bg: .ybSurface)
                }
                VStack(alignment: .leading, spacing: 2) {
                    Text(form.category?.title ?? String(localized: .txAddChooseCategory))
                        .font(.body)
                        .foregroundStyle(form.category == nil ? Color.ybTextSecondary : Color.ybText)
                    if categorySuggested && form.category != nil {
                        YBBadge(text: .txAddAiSuggestion, systemImage: "sparkles", tone: .ai)
                    }
                }
                .frame(maxWidth: .infinity, alignment: .leading)
                YBChevron()
            }
            .padding(.horizontal, YBSpace.s4)
            .padding(.vertical, 10)
            .frame(minHeight: 52)
            .contentShape(Rectangle())
        }
        .buttonStyle(.ybRow)
        .accessibilityElement(children: .ignore)
        .accessibilityLabel(form.category.map {
            String(localized: categorySuggested ? .txAddCategoryA11ySuggested(categoryName: $0.title) : .txCategoryA11y(categoryName: $0.title))
        } ?? String(localized: .txAddChooseCategory))
        .accessibilityAddTraits(.isButton)
    }

    private func accountMenu(destination: Bool) -> some View {
        let selectedID = destination ? form.toAccountID : form.accountID
        let options = destination
            ? store.activeAccounts.filter { $0.id != form.accountID }
            : AddRules.eligibleAccounts(for: form.kind, in: store)
        let account = store.account(selectedID)
        let subtitle: String = {
            switch form.kind {
            case .transfer: return destination ? String(localized: .txTransferTo) : String(localized: .txTransferFrom)
            case .income: return account?.institution ?? String(localized: .txAccountLabel)
            case .expense: return account?.kind.title ?? String(localized: .txAccountLabel)
            }
        }()
        return Menu {
            ForEach(options) { option in
                Button {
                    if destination { form.toAccountID = option.id } else { form.accountID = option.id }
                } label: {
                    if option.id == selectedID {
                        Label(option.name, systemImage: "checkmark")
                    } else {
                        Text(option.name)
                    }
                    Text(option.subtitle)
                }
            }
        } label: {
            HStack(spacing: YBSpace.s3) {
                YBIconBadge(systemImage: account?.kind.symbol ?? "wallet.bifold", bg: .ybSurface)
                VStack(alignment: .leading, spacing: 2) {
                    Text(account?.name ?? String(localized: .txAddChooseAccount))
                        .font(.body)
                        .foregroundStyle(account == nil ? Color.ybTextSecondary : Color.ybText)
                    Text(subtitle)
                        .font(.footnote)
                        .foregroundStyle(.ybTextSecondary)
                }
                .frame(maxWidth: .infinity, alignment: .leading)
                YBChevron()
            }
            .padding(.horizontal, YBSpace.s4)
            .padding(.vertical, 10)
            .frame(minHeight: 52)
            .contentShape(Rectangle())
        }
        .menuStyle(.button)
        .buttonStyle(.ybRow)
        .accessibilityLabel(account.map { "\(subtitle): \($0.name)" } ?? String(localized: .txAddAccountA11yNotSelected(role: subtitle)))
    }

    // MARK: Tarih ve taksit

    private var dateSection: some View {
        VStack(alignment: .leading, spacing: YBSpace.s2) {
            fieldLabel(.txDateLabel)
            HStack(spacing: YBSpace.s2) {
                YBChip(title: .commonToday, isSelected: form.day == .today) { form.day = .today }
                YBChip(title: .commonYesterday, isSelected: form.day == .yesterday) { form.day = .yesterday }
                YBChip(title: form.day == .custom ? Fmt.dayMonth(form.customDate) : String(localized: .txAddChooseDate),
                       systemImage: "calendar", isSelected: form.day == .custom) {
                    focus = nil
                    form.day = .custom
                }
            }
            if form.day == .custom {
                DatePicker(.txDateLabel, selection: $form.customDate, in: ...endOfToday, displayedComponents: .date)
                    .datePickerStyle(.graphical)
                    .labelsHidden()
                    .tint(.ybPrimary)
                    .environment(\.locale, Fmt.locale)
                    .environment(\.calendar, AppClock.calendar)
                    .padding(YBSpace.s2)
                    .background(.ybSurface2, in: RoundedRectangle(cornerRadius: YBRadius.lg, style: .continuous))
            }
        }
    }

    private var installmentSection: some View {
        VStack(alignment: .leading, spacing: YBSpace.s2) {
            fieldLabel(.txInstallmentsLabel, enabled: installmentsAllowed)
            HStack(spacing: 6) {
                installmentButton(1).fixedSize(horizontal: true, vertical: false)
                ForEach([2, 3, 6, 9, 12], id: \.self) { count in
                    installmentButton(count)
                }
            }
            .disabled(!installmentsAllowed)
            Text(installmentNote)
                .font(.footnote)
                .foregroundStyle(.ybTextSecondary)
        }
    }

    private func installmentButton(_ count: Int) -> some View {
        let isSelected = installmentsAllowed && form.installments == count
        let foreground: Color = !installmentsAllowed ? .ybTextDisabled : (isSelected ? .ybOnPrimary : .ybText)
        return Button {
            form.installments = count
        } label: {
            Text(count == 1 ? String(localized: .txInstallmentsPayInFull) : Fmt.number(Decimal(count), fraction: 0))
                .font(.subheadline.weight(.semibold))
                .monospacedDigit()
                .lineLimit(1)
                .foregroundStyle(foreground)
                .padding(.horizontal, 10)
                .frame(maxWidth: .infinity, minHeight: YBSize.touchMin)
                .background(isSelected ? Color.ybPrimary : Color.ybSurface2,
                            in: RoundedRectangle(cornerRadius: YBRadius.md, style: .continuous))
                .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityLabel(count == 1 ? String(localized: .txInstallmentsPayInFull) : String(localized: .txAddInstallmentCountA11y(installments: count)))
        .accessibilityAddTraits(isSelected ? .isSelected : [])
    }

    /// Taksit notu: taksit tutarı ve ekstre ayı sunucunun önizlemesinden; toplam kullanıcının yazdığı tutar.
    private var installmentNote: String {
        guard installmentsAllowed else { return String(localized: .txAddInstallmentNoteCardOnly) }
        if form.installments <= 1 {
            // Kartın hesap kesim gününe göre "Tek çekim · Eki ekstresinde" (sunucu).
            if let month = currentPreview?.statementMonth {
                return String(localized: .txAddInstallmentNotePayInFullStatement(statementMonth: Fmt.monthShort(month)))
            }
            return String(localized: .txInstallmentsPayInFull)
        }
        let total = Fmt.money(amount, currency: form.currency)
        guard let part = currentPreview?.installmentAmount, part > 0 else {
            return String(localized: .txAddInstallmentNoteCountTotal(installments: form.installments, total: total))
        }
        return String(localized: .txAddInstallmentNotePerInstallment(installments: form.installments,
                                                                     perInstallment: Fmt.money(part, currency: form.currency),
                                                                     total: total))
    }

    // MARK: Önizleme

    /// Formun önizleme isteği; değişince sunucudan yeni önizleme istenir.
    private var previewRequest: FinancePreviewRequest {
        .transaction(kind: form.kind, amount: amount, accountID: form.accountID, date: finalDate,
                     installments: installmentsAllowed ? form.installments : 1, currency: form.currency)
    }

    /// Önizleme yalnızca istendiği formla eşleşiyorsa kullanılır (yazarken eski değer görünmesin).
    private var currentPreview: TransactionPreview? {
        previewKey == previewRequest ? preview : nil
    }

    @State private var previewKey: FinancePreviewRequest?

    private func loadPreview(_ request: FinancePreviewRequest) async {
        // Yazarken art arda istek gitmesin.
        if preview != nil { try? await Task.sleep(for: .milliseconds(250)) }
        guard !Task.isCancelled, case .transaction(let result)? = try? await store.preview(request) else { return }
        preview = result
        previewKey = request
    }

    // MARK: Not ve tekrarlayan

    private var noteField: some View {
        TextField(.txNoteLabel, text: $form.note, prompt: Text(.txAddNotePlaceholder).foregroundStyle(Color.ybTextTertiary), axis: .vertical)
            .lineLimit(1...4)
            .font(.body)
            .foregroundStyle(.ybText)
            .focused($focus, equals: .note)
            .padding(.horizontal, YBSpace.s4)
            .padding(.vertical, 11)
            .frame(minHeight: YBSize.controlMd)
            .background(.ybSurface2, in: RoundedRectangle(cornerRadius: YBRadius.md, style: .continuous))
            .overlay {
                RoundedRectangle(cornerRadius: YBRadius.md, style: .continuous)
                    .strokeBorder(focus == .note ? Color.ybPrimary : Color.clear, lineWidth: 2)
            }
    }

    /// Yeni seri açılıyorsa sıklık seçilir (2 haftada bir, ayda iki kez…); tarihleri sunucu hesaplar.
    private var opensSeries: Bool { form.isRecurring && editing?.isRecurring != true }

    private var recurringToggle: some View {
        VStack(spacing: 0) {
            YBSettingsRow(
                title: Text(.txAddRecurringTitle),
                subtitle: form.isRecurring ? recurrenceText : Text(.txAddRecurringExamples),
                accessory: .toggle($form.isRecurring)
            )
            if opensSeries {
                Divider().padding(.leading, YBSpace.s4)
                Menu {
                    Picker(.txAddRecurringFrequency, selection: $form.recurrenceFrequency) {
                        ForEach(RecurrenceFrequency.allCases, id: \.self) { frequency in
                            Text(verbatim: frequency.title).tag(frequency)
                        }
                    }
                } label: {
                    YBSettingsRow(.txAddRecurringFrequency, value: form.recurrenceFrequency.title, accessory: .menu)
                }
                .buttonStyle(.ybRow)
            }
        }
        .background(.ybSurface2, in: RoundedRectangle(cornerRadius: YBRadius.lg, style: .continuous))
        .sensoryFeedback(.selection, trigger: form.recurrenceFrequency)
    }

    /// "Her ayın 5’i tekrarlar" ("Repeats monthly on day 5"), "2 haftada bir tekrarlar" ("Repeats every 2 weeks").
    private var recurrenceText: Text {
        switch form.recurrenceFrequency {
        case .monthly:
            let date = finalDate
            let day = AppClock.calendar.component(.day, from: date)
            // Türkçede gün iyelik ekiyle: "Her ayın 26’sı tekrarlar".
            return Text(.txAddRecurringRepeatsMonthly(dayOfMonth: Fmt.day(date) + (L10n.isTurkish ? TxTurkish.accusative(day) : "")))
        case .weekly: return Text(.txAddRecurringRepeatsWeekly)
        case .biweekly: return Text(.txAddRecurringRepeatsBiweekly)
        case .semimonthly: return Text(.txAddRecurringRepeatsSemimonthly)
        case .yearly: return Text(.txAddRecurringRepeatsYearly)
        }
    }

    private var bottomBar: some View {
        VStack(spacing: YBSpace.s2) {
            if let saveHint {
                Text(saveHint)
                    .font(.footnote)
                    .foregroundStyle(.ybTextSecondary)
            }
            Button(action: save) {
                Text(.commonSave).ybBusy(saving)
            }
            .buttonStyle(.yb(.primary, size: .block))
            .disabled(!canSave || saving)
        }
        .padding(.horizontal, YBSpace.s4)
        .padding(.vertical, YBSpace.s2)
        .background(Color.ybSurface.ignoresSafeArea(edges: .bottom))
    }

    private func fieldLabel(_ title: LocalizedStringResource, enabled: Bool = true) -> some View {
        Text(title)
            .font(.subheadline.weight(.medium))
            .foregroundStyle(enabled ? Color.ybText : Color.ybTextDisabled)
    }

    // MARK: Kategori önerisi

    private var categorySuggestion: (category: Category, reason: String)? {
        if let tx = editing, tx.source == .receipt, tx.kind == .expense { return (tx.category, String(localized: .categorySheetReasonReceipt)) }
        if let category = draft?.category, category != .income { return (category, String(localized: .categorySheetReasonAssistant)) }
        if let category = historyCategory(for: form.title) { return (category, String(localized: .categorySheetReasonHistory)) }
        return nil
    }

    /// Aynı adla girilmiş en son giderin kategorisi.
    private func historyCategory(for title: String) -> Category? {
        let key = TxText.key(title)
        guard key.count >= 3 else { return nil }
        return store.transactions
            .filter { $0.kind == .expense && $0.id != editingID }
            .sorted { $0.date > $1.date }
            .first { TxText.key($0.title).hasPrefix(key) }?
            .category
    }

    private func suggestCategory(for title: String) {
        guard form.kind == .expense, form.category == nil || categoryFromHistory else { return }
        guard let category = historyCategory(for: title) else { return }
        form.category = category
        categorySuggested = true
        categoryFromHistory = true
    }

    // MARK: Kayıt

    private var endOfToday: Date {
        AppClock.calendar.date(bySettingHour: 23, minute: 59, second: 59, of: AppClock.today) ?? AppClock.now
    }

    private var finalDate: Date {
        let cal = AppClock.calendar
        let day: Date
        switch form.day {
        case .today: day = AppClock.today
        case .yesterday: day = cal.date(byAdding: .day, value: -1, to: AppClock.today) ?? AppClock.today
        case .custom: day = cal.startOfDay(for: form.customDate)
        }
        let time = cal.dateComponents([.hour, .minute], from: timeSource)
        return cal.date(bySettingHour: time.hour ?? 12, minute: time.minute ?? 0, second: 0, of: day) ?? day
    }

    /// Formdaki değerler sunucuya gider; taksit tutarını, TL karşılığını, boş başlığı ve tekrarlayan ödemeyi sunucu
    /// kurar. Kayıt bitince sayfa kapanır ve "Geri al"lı bant görünür; kaydedilemezse sayfa açık kalır.
    private func save() {
        guard canSave, !saving else { return }
        focus = nil
        let store = store
        let router = router
        let original = editing
        let note = form.note.trimmingCharacters(in: .whitespacesAndNewlines)
        // Tekrarlayan yeni açılıyorsa serinin kimliği (geri almada silinir).
        let opensSeries = form.isRecurring && original?.isRecurring != true
        let seriesID = opensSeries ? UUID() : nil
        // Kapatılan serinin geri alma için kopyası: bu ay bu harekete eşleşen tekrarlayan ödeme.
        let closedSeries = !form.isRecurring && original?.isRecurring == true
            ? store.recurringOverview.items.first { $0.paidTransactionID == original?.id }.flatMap { store.recurringPayment($0.recurringID) }
            : nil
        let input = TransactionForm(
            id: original?.id ?? UUID(),
            title: form.title.trimmingCharacters(in: .whitespacesAndNewlines),
            amount: amount,
            kind: form.kind,
            category: form.kind == .expense ? form.category : nil,
            accountID: form.accountID,
            toAccountID: form.kind == .transfer ? form.toAccountID : nil,
            date: finalDate,
            note: note.isEmpty ? nil : note,
            source: original == nil ? .manual : nil,
            isRecurring: form.isRecurring,
            recurringID: seriesID,
            recurrenceFrequency: opensSeries ? form.recurrenceFrequency : nil,
            installments: installmentsAllowed ? form.installments : 1,
            currency: form.currency
        )
        saving = true
        Task {
            let saved = await router.perform {
                try await store.perform(original == nil ? .addTransaction(input) : .updateTransaction(input))
            }
            saving = false
            guard saved else { return }
            store.highlightedTransactionID = input.id
            // Başka aya düştüyse Hareketler listesi "… ayına 1 hareket eklendi · Göster" der.
            router.noteSaved([(id: input.id, date: input.date)])
            let title = store.transaction(input.id)?.title ?? input.title
            router.showToast(.txToastSaved(title: title), undo: router.undo {
                router.forgetSaved([input.id])
                if let original {
                    try await store.perform(.restoreTransaction(original))
                    if let closedSeries { try await store.perform(.restoreRecurring(closedSeries)) }
                } else {
                    try await store.perform(.deleteTransaction(input.id))
                }
                if let seriesID { try await store.perform(.deleteRecurring(seriesID)) }
            })
            savedFeedback += 1
            dismiss()
        }
    }
}

// MARK: - Form durumu ve kurallar

private struct AddForm: Equatable {
    var kind: TransactionKind = .expense
    var amountText = ""
    var currency = Fmt.defaultCurrency
    var title = ""
    var category: Category?
    var accountID: UUID?
    var toAccountID: UUID?
    var day: AddDay = .today
    var customDate = AppClock.now
    var installments = 1
    var note = ""
    var isRecurring = false
    /// Açılacak serinin sıklığı (yalnızca yeni seride gönderilir).
    var recurrenceFrequency: RecurrenceFrequency = .monthly
}

private enum AddDay: Hashable {
    case today, yesterday, custom
}

private enum AddField: Hashable {
    case amount, title, note
}

/// Taslaktan, düzenlenen hareketten ya da varsayılanlardan başlangıç formu.
private struct AddSeed {
    var form = AddForm()
    var categorySuggested = false
    var timeSource = AppClock.now

    init(store: AppStore, draft: TransactionDraft?, editingID: UUID?, startsRecurring: Bool) {
        if let tx = editingID.flatMap({ store.transaction($0) }) {
            let count = tx.installmentTotal ?? 1
            form.kind = tx.kind
            // Taksitli harekette kayıtlı tutar bir taksittir; formda toplam gösterilir (sunucu).
            form.amountText = TxAmountFormat.text(for: store.installmentTotalAmount(tx.id) ?? tx.amount)
            form.currency = tx.currency
            form.title = tx.title
            form.category = tx.kind == .expense ? tx.category : nil
            form.accountID = tx.accountID
            form.toAccountID = tx.toAccountID
            (form.day, form.customDate) = AddRules.dayChoice(for: tx.date)
            form.installments = count
            form.note = tx.note ?? ""
            form.isRecurring = tx.isRecurring
            timeSource = tx.date
        } else {
            if let d = draft {
                form.kind = d.kind
                if let value = d.amount, value > 0 { form.amountText = TxAmountFormat.text(for: value) }
                form.title = d.title
                if d.kind == .expense, let category = d.category, category != .income {
                    form.category = category
                    // Tekrarlayan kaydından gelen kategori öneri değildir.
                    categorySuggested = !startsRecurring
                }
                form.accountID = d.accountID
                if let date = d.date {
                    (form.day, form.customDate) = AddRules.dayChoice(for: date)
                    timeSource = date
                }
                form.note = d.note
                // Borç hesabından (kredi, kişi) "Hareket ekle": o hesaba ödeme (transfer) olarak başlar.
                if d.kind == .expense, let account = store.account(d.accountID), account.kind == .loan || account.kind == .person {
                    form.kind = .transfer
                    form.toAccountID = account.id
                    form.accountID = AddRules.defaultAccount(for: .transfer, in: store)
                }
            }
            if form.accountID == nil { form.accountID = AddRules.defaultAccount(for: form.kind, in: store) }
            form.isRecurring = startsRecurring
        }
        AddRules.normalize(&form, in: store)
    }
}

private enum AddRules {
    static func eligibleAccounts(for kind: TransactionKind, in store: AppStore) -> [Account] {
        let kinds: Set<AccountKind>
        switch kind {
        case .expense: kinds = [.bank, .cash, .creditCard]
        case .income: kinds = [.bank, .cash, .investment]
        case .transfer: kinds = [.bank, .cash, .investment]
        }
        return store.activeAccounts.filter { kinds.contains($0.kind) }
    }

    /// Bu türdeki en son hareketin hesabı (yoksa ilk uygun hesap).
    static func defaultAccount(for kind: TransactionKind, in store: AppStore) -> UUID? {
        let eligible = eligibleAccounts(for: kind, in: store)
        let ids = Set(eligible.map(\.id))
        let recent = store.transactions
            .filter { $0.kind == kind }
            .sorted { $0.date > $1.date }
            .compactMap(\.accountID)
            .first { ids.contains($0) }
        return recent ?? eligible.first?.id
    }

    static func defaultDestination(excluding source: UUID?, in store: AppStore) -> UUID? {
        let recent = store.transactions
            .filter { $0.kind == .transfer }
            .sorted { $0.date > $1.date }
            .compactMap(\.toAccountID)
            .first { $0 != source }
        return recent ?? store.activeAccounts.first { $0.id != source }?.id
    }

    /// Türe uymayan hesabı, aynı kaynak/hedefi ve karta özel taksidi düzeltir (idempotent).
    static func normalize(_ form: inout AddForm, in store: AppStore) {
        if !eligibleAccounts(for: form.kind, in: store).contains(where: { $0.id == form.accountID }) {
            form.accountID = defaultAccount(for: form.kind, in: store)
        }
        if form.kind == .transfer, form.toAccountID == nil || form.toAccountID == form.accountID {
            form.toAccountID = defaultDestination(excluding: form.accountID, in: store)
        }
        let isCard = store.account(form.accountID)?.kind == .creditCard
        if !(form.kind == .expense && isCard) && form.installments != 1 { form.installments = 1 }
    }

    static func dayChoice(for date: Date) -> (AddDay, Date) {
        let cal = AppClock.calendar
        if cal.isDate(date, inSameDayAs: AppClock.today) { return (.today, date) }
        if let yesterday = cal.date(byAdding: .day, value: -1, to: AppClock.today), cal.isDate(date, inSameDayAs: yesterday) {
            return (.yesterday, date)
        }
        return (.custom, date)
    }
}

#Preview("Yeni") {
    Color.ybBg.sheet(isPresented: .constant(true)) {
        AddTransactionView()
    }
    .environment(AppStore(mode: .demo))
    .environment(Router())
}

#Preview("Taslak") {
    Color.ybBg.sheet(isPresented: .constant(true)) {
        AddTransactionView(draft: TransactionDraft(title: String(localized: .launchIntroChatSampleTitle), amount: 85, kind: .expense, category: .food))
    }
    .environment(AppStore(mode: .demo))
    .environment(Router())
}
