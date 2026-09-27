import SwiftUI

/// `YbSplit`: hareketi kategorilere böler. Parçaların toplamı hareket tutarına eşit olmadan kaydedilmez.
/// İlk parça, kullanıcı elle değiştirene kadar kalan tutarı otomatik alır.
struct SplitView: View {
    let transactionID: UUID

    @Environment(AppStore.self) private var store

    init(transactionID: UUID) {
        self.transactionID = transactionID
    }

    var body: some View {
        // Parçalar ilk karede hazır olsun diye başlangıç önerisi burada hesaplanır (yalnızca ilk oluşturmada kullanılır).
        SplitSheet(transactionID: transactionID,
                   seed: SplitSeed(transaction: store.transaction(transactionID), isDemo: store.mode == .demo))
    }
}

private struct SplitSheet: View {
    let transactionID: UUID

    @Environment(AppStore.self) private var store
    @Environment(Router.self) private var router
    @Environment(\.dismiss) private var dismiss

    @State private var parts: [SplitRow]
    @State private var initialParts: [SplitRow]
    /// Kullanıcı ilk parçanın tutarını elle yazdıysa otomatik denkleştirme durur.
    @State private var firstPartLocked = false
    @State private var aiSuggested: Bool
    @State private var confirmDiscard = false
    @State private var savedFeedback = 0
    /// Bölme sunucuda sürüyor.
    @State private var saving = false
    @FocusState private var focusedPart: UUID?

    private static let maxParts = 6

    init(transactionID: UUID, seed: SplitSeed) {
        self.transactionID = transactionID
        _parts = State(initialValue: seed.parts)
        _initialParts = State(initialValue: seed.parts)
        _aiSuggested = State(initialValue: seed.aiSuggested)
    }

    private var transaction: Transaction? { store.transaction(transactionID) }
    /// Hareketin para birimi (yoksa temel para birimi).
    private var currency: String { transaction?.currency ?? store.baseCurrency }
    private var total: Decimal { transaction?.amount ?? 0 }
    private var remaining: Decimal { total - parts.reduce(0) { $0 + $1.amount } }
    private var isValid: Bool { parts.count >= 2 && parts.allSatisfy { $0.amount > 0 } && remaining == 0 }
    private var isDirty: Bool { parts != initialParts }

    var body: some View {
        NavigationStack {
            Group {
                if let tx = transaction {
                    content(tx)
                } else {
                    YBEmptyState(systemImage: "doc.text.magnifyingglass", title: .txNotFoundTitle,
                                 message: .txNotFoundMessage)
                }
            }
            .navigationTitle(.splitTitle)
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    Button(.commonCancel) {
                        if isDirty { confirmDiscard = true } else { dismiss() }
                    }
                }
                ToolbarItem(placement: .confirmationAction) {
                    Button(action: save) {
                        YBToolbarBusyIcon(systemImage: "checkmark", busy: saving)
                    }
                    .buttonStyle(.glassProminent)
                    .tint(.ybPrimary)
                    .disabled(!isValid || saving)
                    .accessibilityLabel(.commonSave)
                }
                ToolbarItemGroup(placement: .keyboard) {
                    Spacer()
                    Button(.commonDone) { focusedPart = nil }
                }
            }
            .ybDiscardGuard(isDirty: isDirty, isAsking: $confirmDiscard, title: .splitDiscardTitle) { dismiss() }
        }
        .ybSheet()
        .interactiveDismissDisabled(saving)
        .sensoryFeedback(.success, trigger: savedFeedback)
        .onChange(of: parts) { old, new in reconcile(old: old, new: new) }
        .onChange(of: focusedPart) { old, new in
            if let old { formatPart(old, editing: false) }
            if let new { formatPart(new, editing: true) }
        }
    }

    private func content(_ tx: Transaction) -> some View {
        ScrollView {
            VStack(alignment: .leading, spacing: YBSpace.s4) {
                VStack(spacing: 6) {
                    Text(tx.title + " · " + Fmt.dayMonth(tx.date))
                        .font(.subheadline)
                        .foregroundStyle(.ybTextSecondary)
                    Text(store.money(tx.amount, currency: tx.currency))
                        .ybAmountMedium()
                        .foregroundStyle(.ybText)
                }
                .frame(maxWidth: .infinity)
                .accessibilityElement(children: .combine)

                YBList(style: .inset, separatorInset: 60) {
                    ForEach(parts) { part in
                        partRow(part)
                    }
                    Button(action: addPart) {
                        HStack(spacing: YBSpace.s3) {
                            YBIconBadge(systemImage: "plus", bg: .ybSurface)
                            Text(.splitAddPart)
                                .font(.body)
                                .foregroundStyle(parts.count < Self.maxParts ? Color.ybPrimary : Color.ybTextDisabled)
                                .frame(maxWidth: .infinity, alignment: .leading)
                        }
                        .padding(.horizontal, YBSpace.s4)
                        .padding(.vertical, 10)
                        .frame(minHeight: 52)
                        .contentShape(Rectangle())
                    }
                    .buttonStyle(.ybRow)
                    .disabled(parts.count >= Self.maxParts)
                }

                remainingRow

                if aiSuggested {
                    HStack(alignment: .top, spacing: YBSpace.s3) {
                        Image(systemName: "sparkles")
                            .foregroundStyle(.ybPrimary)
                            .accessibilityHidden(true)
                        Text(.splitAiNote)
                            .font(.callout)
                            .foregroundStyle(.ybText)
                            .frame(maxWidth: .infinity, alignment: .leading)
                    }
                    .padding(YBSpace.s4)
                    .background(.ybPrimarySoft, in: RoundedRectangle(cornerRadius: YBRadius.lg, style: .continuous))
                }
            }
            .padding(.horizontal, YBSpace.s4)
            .padding(.top, YBSpace.s2)
            .padding(.bottom, YBSpace.s6)
        }
        .scrollDismissesKeyboard(.interactively)
        .safeAreaInset(edge: .bottom) {
            Button(action: save) {
                Text(.splitSave).ybBusy(saving)
            }
                .buttonStyle(.yb(.primary, size: .block))
                .disabled(!isValid || saving)
                .padding(.horizontal, YBSpace.s4)
                .padding(.vertical, YBSpace.s2)
                .background(Color.ybSurface.ignoresSafeArea(edges: .bottom))
        }
    }

    private func partRow(_ part: SplitRow) -> some View {
        HStack(spacing: YBSpace.s3) {
            Menu {
                Picker(.txCategoryLabel, selection: categoryBinding(part.id)) {
                    ForEach(Category.expenseCases) { category in
                        Label(category.title, systemImage: category.symbol).tag(category)
                    }
                }
                if parts.count > 2 {
                    Divider()
                    Button(role: .destructive) {
                        removePart(part.id)
                    } label: {
                        Label(.splitPartRemove, systemImage: "trash")
                    }
                }
            } label: {
                HStack(spacing: YBSpace.s3) {
                    YBCategoryBadge(category: part.category)
                    VStack(alignment: .leading, spacing: 2) {
                        Text(part.category.title)
                            .font(.body)
                            .foregroundStyle(.ybText)
                        if let note = part.note {
                            Text(note)
                                .font(.footnote)
                                .foregroundStyle(.ybTextSecondary)
                        }
                    }
                    .frame(maxWidth: .infinity, alignment: .leading)
                }
                .contentShape(Rectangle())
            }
            .menuStyle(.button)
            .buttonStyle(.plain)
            .accessibilityLabel(.txCategoryA11y(categoryName: part.category.title))
            .accessibilityHint(.splitPartCategoryHint)

            HStack(spacing: 2) {
                // Simge yerel ayarın para biçimindeki yerde ("$520.00", "520,00 ₺").
                if Fmt.symbolLeads(currency) { Text(verbatim: Fmt.symbol(for: currency)).accessibilityHidden(true) }
                TextField(Fmt.number(0), text: amountBinding(part.id))
                    .keyboardType(.decimalPad)
                    .multilineTextAlignment(.trailing)
                    .fixedSize()
                    .focused($focusedPart, equals: part.id)
                if !Fmt.symbolLeads(currency) { Text(verbatim: Fmt.symbol(for: currency)).accessibilityHidden(true) }
            }
            .font(.subheadline.weight(.semibold))
            .monospacedDigit()
            .foregroundStyle(.ybText)
            .padding(.horizontal, YBSpace.s3)
            .frame(minWidth: 88, minHeight: YBSize.controlSm, alignment: .trailing)
            .background(Color.ybSurface, in: Capsule())
            .overlay {
                Capsule().strokeBorder(focusedPart == part.id ? Color.ybPrimary : Color.clear, lineWidth: 2)
            }
            .contentShape(Capsule())
            .onTapGesture { focusedPart = part.id }
            .accessibilityElement(children: .combine)
            .accessibilityLabel(.splitPartAmountA11y(categoryName: part.category.title))
        }
        .padding(.horizontal, YBSpace.s4)
        .padding(.vertical, 10)
        .frame(minHeight: 52)
    }

    private var remainingRow: some View {
        let isDone = remaining == 0
        let isOver = remaining < 0
        let color: Color = isDone ? .ybPositive : (isOver ? .ybNegative : .ybWarning)
        return HStack(spacing: YBSpace.s3) {
            Text(isOver ? String(localized: .splitOver) : String(localized: .splitRemaining))
                .font(.subheadline)
                .foregroundStyle(.ybTextSecondary)
            Spacer(minLength: YBSpace.s3)
            HStack(spacing: YBSpace.s1) {
                Image(systemName: isDone ? "checkmark.circle" : "exclamationmark.circle")
                    .font(.subheadline.weight(.semibold))
                Text(store.money(abs(remaining), currency: currency))
                    .ybAmountSmall()
            }
            .foregroundStyle(color)
        }
        .padding(.horizontal, YBSpace.s1)
        .accessibilityElement(children: .combine)
    }

    // MARK: Bağlamalar

    private func amountBinding(_ id: UUID) -> Binding<String> {
        Binding {
            parts.first { $0.id == id }?.amountText ?? ""
        } set: { value in
            guard let index = parts.firstIndex(where: { $0.id == id }) else { return }
            parts[index].amountText = value
        }
    }

    private func categoryBinding(_ id: UUID) -> Binding<Category> {
        Binding {
            parts.first { $0.id == id }?.category ?? .other
        } set: { value in
            guard let index = parts.firstIndex(where: { $0.id == id }) else { return }
            parts[index].category = value
        }
    }

    // MARK: Mantık

    /// Tutarları Türkçe biçime çevirir ve ilk parçayı kalan tutarla denkleştirir.
    /// İlk parçayı kalan tutarla denkleştirir (kullanıcının yazdığı tutarlardan; sunucu kayıtta doğrular). Yazılan
    /// alan yeniden yazılmaz: hızlı yazışta tuş kaybolmasın; biçim odak kalkınca uygulanır (`formatPart`).
    private func reconcile(old: [SplitRow], new: [SplitRow]) {
        var updated = new
        var changed = false
        if !firstPartLocked, let first = updated.first, updated.count >= 2 {
            let oldFirst = old.first { $0.id == first.id }
            if focusedPart == first.id, let oldFirst, oldFirst.amountText != new[0].amountText {
                firstPartLocked = true
            } else {
                let others = updated.dropFirst().reduce(Decimal(0)) { $0 + $1.amount }
                let rest = total - others
                if rest >= 0 {
                    let text = rest > 0 ? TxAmountFormat.text(for: rest) : ""
                    if updated[0].amountText != text {
                        updated[0].amountText = text
                        changed = true
                    }
                }
            }
        }
        if changed { parts = updated }
    }

    /// Odağa giren parçanın gruplaması kalkar, odaktan çıkan Türkçe biçime döner.
    private func formatPart(_ id: UUID, editing: Bool) {
        guard let index = parts.firstIndex(where: { $0.id == id }) else { return }
        let text = parts[index].amountText
        let formatted = editing ? TxAmountFormat.editingText(text) : TxAmountFormat.displayText(text)
        if formatted != text { parts[index].amountText = formatted }
    }

    private func addPart() {
        guard parts.count < Self.maxParts else { return }
        let prefill = remaining > 0 ? TxAmountFormat.text(for: remaining) : ""
        let part = SplitRow(category: SplitSeed.nextCategory(excluding: parts.map(\.category)), amountText: prefill)
        parts.append(part)
        focusedPart = part.id
    }

    private func removePart(_ id: UUID) {
        guard parts.count > 2 else { return }
        parts.removeAll { $0.id == id }
    }

    /// Bölme sunucuda yapılır: ilk parça hareketi günceller, diğerleri yeni hareket olur. "Geri al" bölmeyi geri alır.
    private func save() {
        guard isValid, !saving, let original = transaction else { return }
        focusedPart = nil
        let split = parts.enumerated().map { index, part in
            SplitPart(id: index == 0 ? original.id : UUID(), category: part.category, amount: part.amount)
        }
        let added = split.dropFirst().map(\.id)
        let count = parts.count
        let store = store
        let router = router
        saving = true
        Task {
            let done = await router.perform { try await store.perform(.splitTransaction(id: original.id, parts: split)) }
            saving = false
            guard done else { return }
            savedFeedback += 1
            dismiss()
            router.showToast(.splitToastDone(partCount: count), undo: router.undo {
                try await store.perform(.revertSplit(original: original, partIDs: Array(added)))
            })
        }
    }
}

/// Başlangıç parçaları: fişli örnek harekette asistanın önerisi, diğerlerinde tüm tutar + boş ikinci parça.
private struct SplitSeed {
    var parts: [SplitRow] = []
    var aiSuggested = false

    init(transaction tx: Transaction?, isDemo: Bool) {
        guard let tx else { return }
        if isDemo, tx.id == MockData.ID.mahalleMarketToday, tx.source == .receipt, tx.amount == Decimal(64250) / 100 {
            // Asistanın fiş kalemlerinden önerdiği bölme (örnek fiş): gıda Market'te, temizlik Ev'de.
            parts = [
                SplitRow(category: .market, amountText: TxAmountFormat.text(for: 520), note: "Gıda, 9 kalem"),
                SplitRow(category: .home, amountText: TxAmountFormat.text(for: Decimal(12250) / 100), note: "Deterjan, kâğıt havlu"),
            ]
            aiSuggested = true
        } else {
            let first: Category = Category.expenseCases.contains(tx.category) ? tx.category : .other
            parts = [
                SplitRow(category: first, amountText: TxAmountFormat.text(for: tx.amount)),
                SplitRow(category: Self.nextCategory(excluding: [first]), amountText: ""),
            ]
        }
    }

    static func nextCategory(excluding used: [Category]) -> Category {
        let preferred: [Category] = [.other, .home, .shopping, .food, .market]
        return preferred.first { !used.contains($0) } ?? Category.expenseCases.first { !used.contains($0) } ?? .other
    }
}

private struct SplitRow: Identifiable, Equatable {
    let id = UUID()
    var category: Category
    var amountText: String
    var note: String?

    var amount: Decimal { AmountParser.parse(amountText).map { max($0, 0) } ?? 0 }
}

#Preview {
    Color.ybBg.sheet(isPresented: .constant(true)) {
        SplitView(transactionID: MockData.ID.mahalleMarketToday)
    }
    .environment(AppStore(mode: .demo))
    .environment(Router())
}
