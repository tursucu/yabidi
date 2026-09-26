import SwiftUI

/// `YbNewGoal`: yeni hedef (tam sheet). Ad, simge, hedef tutar, isteğe bağlı tarih, birikeceği hesap, aylık hatırlatma;
/// asistan kartı ay sayısını ve aylık gereken tutarı hesaplar. Kaydedilmemiş veri varken kapatmak onay ister.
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

    /// 12 ay sonrasının son günü.
    private static var defaultDeadline: Date {
        let nextYearMonth = AppClock.addMonths(13, to: AppClock.startOfMonth(AppClock.today))
        return AppClock.calendar.date(byAdding: .day, value: -1, to: nextYearMonth) ?? nextYearMonth
    }

    private static let symbols: [(name: String, label: String)] = [
        ("target", "Hedef"), ("house", "Ev"), ("airplane", "Seyahat"), ("car", "Araba"),
        ("graduationcap", "Eğitim"), ("iphone", "Telefon"), ("lifepreserver", "Acil durum"),
    ]

    private var trimmedName: String { name.trimmingCharacters(in: .whitespacesAndNewlines) }
    private var amount: Decimal? { PlanText.parseAmount(amountText) }
    private var canSave: Bool { !trimmedName.isEmpty && (amount ?? 0) > 0 }
    private var isDirty: Bool { !trimmedName.isEmpty || !amountText.isEmpty }
    private var amountError: String? {
        guard !amountText.isEmpty else { return nil }
        return (amount ?? 0) > 0 ? nil : "Geçerli bir tutar yaz."
    }

    private var savingAccounts: [Account] { store.assetAccounts.filter { $0.kind != .investment } }

    var body: some View {
        NavigationStack {
            ScrollView {
                VStack(alignment: .leading, spacing: YBSpace.s4) {
                    YBTextField(label: "Hedefin adı", text: $name, placeholder: "Ör. Ev için peşinat")
                    symbolPicker
                    VStack(alignment: .leading, spacing: YBSpace.s2) {
                        Text("Hedef tutar").font(.subheadline.weight(.medium)).foregroundStyle(.ybText)
                        PlanAmountField(text: $amountText, error: amountError, accessibilityTitle: "Hedef tutar")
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
                Button("Hedefi oluştur", action: save)
                    .buttonStyle(.yb(.primary, size: .block))
                    .disabled(!canSave)
                    .padding(.horizontal, YBSpace.s4)
                    .padding(.top, YBSpace.s2)
                    .padding(.bottom, YBSpace.s2)
                    .background(Color.ybSurface)
            }
            .navigationTitle("Yeni hedef")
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
        .sensoryFeedback(.selection, trigger: symbol)
        .onAppear(perform: setDefaults)
    }

    // MARK: Simge

    private var symbolPicker: some View {
        VStack(alignment: .leading, spacing: YBSpace.s2) {
            Text("Simge").font(.subheadline.weight(.medium)).foregroundStyle(.ybText)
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
                            .background(selected ? Color.ybPrimarySoft : Color.ybSurface2,
                                        in: RoundedRectangle(cornerRadius: YBRadius.md, style: .continuous))
                            .overlay {
                                RoundedRectangle(cornerRadius: YBRadius.md, style: .continuous)
                                    .strokeBorder(selected ? Color.ybPrimary : Color.clear, lineWidth: 2)
                            }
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
                Text("Hedef tarih").font(.body).foregroundStyle(.ybText)
                Spacer(minLength: YBSpace.s2)
                if hasDeadline {
                    DatePicker("Hedef tarih", selection: $deadline, in: minimumDeadline..., displayedComponents: .date)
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
                    .accessibilityLabel("Tarihi kaldır")
                } else {
                    Button("Tarih seç") {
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
                Picker("Birikeceği hesap", selection: $accountID) {
                    Text("Hesap seçme").tag(UUID?.none)
                    ForEach(savingAccounts) { account in
                        Text(account.name).tag(UUID?.some(account.id))
                    }
                }
            } label: {
                HStack(spacing: YBSpace.s3) {
                    Text("Birikeceği hesap").font(.body).foregroundStyle(.ybText)
                    Spacer(minLength: YBSpace.s2)
                    Text(accountID.map { store.accountName($0) } ?? "Seçilmedi")
                        .font(.body)
                        .foregroundStyle(.ybTextSecondary)
                        .lineLimit(1)
                    Image(systemName: "chevron.right")
                        .font(.footnote.weight(.semibold))
                        .foregroundStyle(.ybTextTertiary)
                }
                .planRowPadding()
                .contentShape(Rectangle())
            }
            .accessibilityLabel("Birikeceği hesap")
            .accessibilityValue(accountID.map { store.accountName($0) } ?? "Seçilmedi")

            rowSeparator

            Toggle(isOn: $remindMonthly) {
                Text("Her ay hatırlat").font(.body).foregroundStyle(.ybText)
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
            ? "Bu ayki net fazlan \(store.money(net)) idi."
            : "Bu ay net fazlan olmadı."
        guard let amount, amount > 0 else {
            return Text("Tutarı ve tarihi yaz; ayda ne kadar ayırman gerektiğini hesaplayayım. \(netText)")
        }
        guard hasDeadline else {
            return Text("Tarih seçersen aylık tutarı hesaplarım. \(netText)")
        }
        let preview = Goal(id: UUID(), name: trimmedName, symbol: symbol, target: amount, saved: 0, deadline: deadline)
        let months = max(1, AppClock.calendar.dateComponents([.month], from: AppClock.today, to: deadline).month ?? 1)
        let monthly = PlanText.money(preview.monthlyNeeded ?? amount, in: store)
        return Text("\(months) ay · ayda yaklaşık \(Text(monthly).bold()). \(netText)")
    }

    // MARK: Kaydet

    private func setDefaults() {
        guard !didSetDefaults else { return }
        didSetDefaults = true
        let usual = store.goals.compactMap(\.accountID).first { id in savingAccounts.contains { $0.id == id } }
        accountID = usual ?? savingAccounts.first { $0.kind == .bank }?.id
    }

    private func save() {
        guard canSave, let amount else { return }
        let goal = Goal(id: UUID(), name: trimmedName, symbol: symbol, target: amount, saved: 0,
                        deadline: hasDeadline ? deadline : nil, accountID: accountID)
        store.addGoal(goal)
        router.plansSection = .goals
        savedTick += 1
        router.showToast("Hedef oluşturuldu") { [store] in
            store.goals.removeAll { $0.id == goal.id }
        }
        dismiss()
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
        .environment(AppStore())
        .environment(Router())
}
