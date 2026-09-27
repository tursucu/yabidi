import SwiftUI

/// `YbNewGoal`: yeni hedef (tam sheet). Ad, simge, hedef tutar, isteğe bağlı tarih, birikeceği hesap, aylık hatırlatma;
/// asistan kartı ay sayısını ve aylık gereken tutarı gösterir (sunucu önizlemesi). Kaydedilmemiş veri varken kapatmak
/// onay ister.
struct NewGoalView: View {
    @Environment(AppStore.self) private var store
    @Environment(Router.self) private var router
    @Environment(\.dismiss) private var dismiss
    @Environment(\.accessibilityReduceMotion) private var reduceMotion

    @State private var name = ""
    @State private var symbol = "target"
    @State private var amountText = ""
    @State private var hasDeadline = true
    @State private var deadline = NewGoalView.defaultDeadline
    @State private var accountID: UUID?
    @State private var remindMonthly = true
    @State private var didSetDefaults = false
    @State private var askDiscard = false
    @State private var savedTick = 0
    /// Hedef sunucuda oluşturuluyor.
    @State private var saving = false
    /// Sunucunun önizlemesi (ay sayısı, ayda gereken) ve hangi istek için alındığı; alınamadıysa `previewFailed`.
    @State private var preview: GoalPreview?
    @State private var previewKey: FinancePreviewRequest?
    @State private var previewFailed: FinancePreviewRequest?

    /// 12 ay sonrasının son günü.
    private static var defaultDeadline: Date {
        let nextYearMonth = AppClock.addMonths(13, to: AppClock.startOfMonth(AppClock.today))
        return AppClock.calendar.date(byAdding: .day, value: -1, to: nextYearMonth) ?? nextYearMonth
    }

    private static let symbols: [(name: String, label: String)] = [
        ("target", String(localized: .goalsNewIconGoal)), ("house", String(localized: .goalsNewIconHome)), ("airplane", String(localized: .goalsNewIconTravel)), ("car", String(localized: .goalsNewIconCar)),
        ("graduationcap", String(localized: .goalsNewIconEducation)), ("iphone", String(localized: .goalsNewIconPhone)), ("lifepreserver", String(localized: .goalsNewIconEmergency)),
    ]

    private var trimmedName: String { name.trimmingCharacters(in: .whitespacesAndNewlines) }
    private var amount: Decimal? { PlanText.parseAmount(amountText) }
    private var canSave: Bool { !trimmedName.isEmpty && (amount ?? 0) > 0 }
    private var isDirty: Bool { !trimmedName.isEmpty || !amountText.isEmpty }
    private var amountError: String? {
        guard !amountText.isEmpty else { return nil }
        return (amount ?? 0) > 0 ? nil : String(localized: .plansAmountFieldInvalidAmount)
    }

    private var savingAccounts: [Account] { store.assetAccounts.filter { $0.kind != .investment } }

    var body: some View {
        NavigationStack {
            ScrollView {
                VStack(alignment: .leading, spacing: YBSpace.s4) {
                    YBTextField(label: .goalsNewNameLabel, text: $name, placeholder: .goalsNewNamePlaceholder)
                    symbolPicker
                    VStack(alignment: .leading, spacing: YBSpace.s2) {
                        Text(.goalsNewAmountLabel).font(.subheadline.weight(.medium)).foregroundStyle(.ybText)
                        PlanAmountField(text: $amountText, error: amountError, accessibilityTitle: String(localized: .goalsNewAmountLabel))
                    }
                    optionsList
                    assistantHint
                }
                .padding(.horizontal, YBSpace.s4)
                .padding(.top, YBSpace.s2)
                .padding(.bottom, YBSpace.s4)
            }
            .scrollDismissesKeyboard(.interactively)
            .background(Color.ybSurface)
            .safeAreaInset(edge: .bottom) {
                Button(action: save) {
                    Text(.goalsNewCreateButton).ybBusy(saving)
                }
                .buttonStyle(.yb(.primary, size: .block))
                .disabled(!canSave || saving)
                .padding(.horizontal, YBSpace.s4)
                .padding(.top, YBSpace.s2)
                .padding(.bottom, YBSpace.s2)
                .background(Color.ybSurface)
            }
            .task(id: previewRequest) { await loadPreview(previewRequest) }
            .navigationTitle(.goalsNewTitle)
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
        .sensoryFeedback(.selection, trigger: symbol)
        .onAppear(perform: setDefaults)
    }

    // MARK: Simge

    private var symbolPicker: some View {
        VStack(alignment: .leading, spacing: YBSpace.s2) {
            Text(.goalsNewIconLabel).font(.subheadline.weight(.medium)).foregroundStyle(.ybText)
            HStack(spacing: YBSpace.s2) {
                ForEach(Self.symbols, id: \.name) { item in
                    let selected = symbol == item.name
                    Button {
                        symbol = item.name
                    } label: {
                        Image(systemName: item.name)
                            .font(.system(size: 18, weight: .semibold))
                            .foregroundStyle(selected ? Color.ybPrimary : Color.ybText)
                            .frame(maxWidth: .infinity)
                            .frame(height: YBSize.controlMd)
                            .ybSelectable(isSelected: selected, radius: YBRadius.md, fill: .ybSurface2, border: nil)
                            .contentShape(Rectangle())
                    }
                    .buttonStyle(.plain)
                    .accessibilityLabel(item.label)
                    .accessibilityAddTraits(selected ? .isSelected : [])
                }
            }
        }
    }

    // MARK: Tarih, hesap, hatırlatma (`surface-2` liste)

    private var optionsList: some View {
        VStack(spacing: 0) {
            HStack(spacing: YBSpace.s3) {
                Text(.goalsNewTargetDate).font(.body).foregroundStyle(.ybText)
                Spacer(minLength: YBSpace.s2)
                if hasDeadline {
                    DatePicker(.goalsNewTargetDate, selection: $deadline, in: minimumDeadline..., displayedComponents: .date)
                        .labelsHidden()
                        .environment(\.locale, Fmt.locale)
                    Button {
                        withAnimation(reduceMotion ? nil : .smooth(duration: 0.2)) { hasDeadline = false }
                    } label: {
                        Image(systemName: "xmark.circle.fill")
                            .font(.body)
                            .foregroundStyle(.ybTextTertiary)
                            .frame(width: 28, height: YBSize.touchMin)
                            .contentShape(Rectangle())
                    }
                    .buttonStyle(.plain)
                    .accessibilityLabel(.goalsNewRemoveDateAccessibilityLabel)
                } else {
                    Button(.goalsNewAddDate) {
                        withAnimation(reduceMotion ? nil : .smooth(duration: 0.2)) { hasDeadline = true }
                    }
                    .font(.subheadline.weight(.semibold))
                    .foregroundStyle(.ybPrimary)
                    .padding(.horizontal, YBSpace.s3)
                    .frame(minHeight: YBSize.controlSm)
                    .background(.ybSurface, in: Capsule())
                    .frame(minHeight: YBSize.touchMin)
                }
            }
            .planRowPadding()

            rowSeparator

            Menu {
                Picker(.goalsNewSaveIn, selection: $accountID) {
                    Text(.goalsNewNoAccountOption).tag(UUID?.none)
                    ForEach(savingAccounts) { account in
                        Text(account.name).tag(UUID?.some(account.id))
                    }
                }
            } label: {
                HStack(spacing: YBSpace.s3) {
                    Text(.goalsNewSaveIn).font(.body).foregroundStyle(.ybText)
                    Spacer(minLength: YBSpace.s2)
                    Text(accountID.map { store.accountName($0) } ?? String(localized: .goalsNewNoAccountValue))
                        .font(.body)
                        .foregroundStyle(.ybTextSecondary)
                        .lineLimit(1)
                    YBChevron()
                }
                .planRowPadding()
                .contentShape(Rectangle())
            }
            .accessibilityLabel(.goalsNewSaveIn)
            .accessibilityValue(accountID.map { store.accountName($0) } ?? String(localized: .goalsNewNoAccountValue))

            rowSeparator

            Toggle(isOn: $remindMonthly) {
                Text(.goalsNewRemindMonthly).font(.body).foregroundStyle(.ybText)
            }
            .tint(.ybPrimary)
            .planRowPadding()
        }
        .background(.ybSurface2, in: RoundedRectangle(cornerRadius: YBRadius.lg, style: .continuous))
    }

    private var rowSeparator: some View {
        Rectangle().fill(.ybBorder).frame(height: 1).padding(.leading, YBSpace.s4)
    }

    private var minimumDeadline: Date {
        AppClock.calendar.date(byAdding: .day, value: 1, to: AppClock.today) ?? AppClock.today
    }

    // MARK: Asistan kartı

    private var assistantHint: some View {
        HStack(alignment: .top, spacing: YBSpace.s3) {
            Image(systemName: "sparkles")
                .font(.body.weight(.semibold))
                .foregroundStyle(.ybPrimary)
                .accessibilityHidden(true)
            hintText
                .font(.callout)
                .foregroundStyle(.ybText)
                .fixedSize(horizontal: false, vertical: true)
            Spacer(minLength: 0)
        }
        .padding(YBSpace.s4)
        .background(.ybPrimarySoft, in: RoundedRectangle(cornerRadius: YBRadius.lg, style: .continuous))
        .accessibilityElement(children: .combine)
    }

    private var hintText: Text {
        let net = store.monthNet
        let netText = net > 0
            ? String(localized: .goalsNewHintNetSurplus(netSurplus: store.money(net)))
            : String(localized: .goalsNewHintNoSurplus)
        guard let amount, amount > 0 else {
            return Text(.goalsNewHintEnterAmountAndDate(netSentence: netText))
        }
        guard hasDeadline else {
            return Text(.goalsNewHintPickDate(netSentence: netText))
        }
        if let request = previewRequest, previewKey == request, let preview, let months = preview.months,
           let monthlyNeeded = preview.monthlyNeeded {
            let monthly = PlanText.money(monthlyNeeded, in: store)
            // Aylık tutar kalın.
            var text = AttributedString(localized: .goalsNewHintProjection(months: months, monthlyAmount: monthly, netSentence: netText))
            if let range = text.range(of: monthly) { text[range].inlinePresentationIntent = .stronglyEmphasized }
            return Text(text)
        }
        if previewFailed != nil, previewFailed == previewRequest {
            return Text(.goalsNewHintPreviewFailed(netSentence: netText))
        }
        return Text(.goalsNewHintCalculating(netSentence: netText))
    }

    // MARK: Önizleme

    /// Ay sayısı ve ayda gereken tutar için sunucu önizlemesinin isteği; tutar ya da tarih yoksa istenmez.
    private var previewRequest: FinancePreviewRequest? {
        guard let amount, amount > 0, hasDeadline else { return nil }
        return .goal(target: amount, deadline: deadline)
    }

    private func loadPreview(_ request: FinancePreviewRequest?) async {
        guard let request else { return }
        // Yazarken art arda istek gitmesin.
        if preview != nil { try? await Task.sleep(for: .milliseconds(250)) }
        guard !Task.isCancelled else { return }
        do {
            guard case .goal(let result) = try await store.preview(request) else { return }
            preview = result
            previewKey = request
        } catch {
            guard !Task.isCancelled else { return }
            previewFailed = request
        }
    }

    // MARK: Kaydet

    private func setDefaults() {
        guard !didSetDefaults else { return }
        didSetDefaults = true
        let usual = store.goals.compactMap(\.accountID).first { id in savingAccounts.contains { $0.id == id } }
        accountID = usual ?? savingAccounts.first { $0.kind == .bank }?.id
    }

    private func save() {
        guard canSave, let amount, !saving else { return }
        let form = GoalForm(id: UUID(), name: trimmedName, symbol: symbol, target: amount,
                            deadline: hasDeadline ? deadline : nil, accountID: accountID)
        let store = store
        let router = router
        saving = true
        Task {
            let saved = await router.perform { try await store.perform(.addGoal(form)) }
            saving = false
            guard saved else { return }
            router.plansSection = .goals
            savedTick += 1
            router.showToast(.goalsNewCreatedToast, undo: router.undo {
                try await store.perform(.deleteGoal(form.id))
            })
            dismiss()
        }
    }
}

private extension View {
    func planRowPadding() -> some View {
        padding(.horizontal, YBSpace.s4)
            .padding(.vertical, 6)
            .frame(minHeight: 52)
    }
}

#Preview {
    Color.ybBg
        .sheet(isPresented: .constant(true)) { NewGoalView() }
        .environment(AppStore(mode: .demo))
        .environment(Router())
}
