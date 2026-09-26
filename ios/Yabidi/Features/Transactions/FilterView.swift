import SwiftUI

/// `YbFilter`: Hareketler filtresinin yerel kopyasını düzenler (tür, tarih, kategoriler, hesaplar, kaynak, kontrol bekleyenler).
/// "N hareketi göster" canlı sayıyı gösterir, uygular ve kapatır; "Sıfırla" varsayılana döner.
struct FilterView: View {
    @Environment(Router.self) private var router

    init() {}

    var body: some View {
        // Yerel kopya ilk karede hazır olsun diye başlangıç değeri burada verilir.
        FilterSheet(initial: router.transactionFilter)
    }
}

private struct FilterSheet: View {
    @Environment(AppStore.self) private var store
    @Environment(Router.self) private var router
    @Environment(\.dismiss) private var dismiss

    @State private var draft: TransactionFilter

    init(initial: TransactionFilter) {
        _draft = State(initialValue: initial)
    }

    private var matchCount: Int { store.transactions.filter { draft.matches($0) }.count }

    var body: some View {
        NavigationStack {
            ScrollView {
                VStack(alignment: .leading, spacing: YBSpace.s5) {
                    field("Tür") { kindPicker }
                    field("Tarih") { periodChips }
                    field(draft.categories.isEmpty ? "Kategori" : "Kategori · \(draft.categories.count)") { categoryChips }
                    field("Hesap") { accountList }
                    field("Kaynak") { sourceChips }
                    reviewToggle
                }
                .padding(.horizontal, YBSpace.s4)
                .padding(.top, YBSpace.s2)
                .padding(.bottom, YBSpace.s6)
            }
            .safeAreaInset(edge: .bottom) { applyBar }
            .navigationTitle("Filtrele")
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .topBarLeading) {
                    Button("Sıfırla") { draft = TransactionFilter() }
                        .disabled(draft.isDefault)
                }
                ToolbarItem(placement: .topBarTrailing) {
                    Button {
                        dismiss()
                    } label: {
                        Image(systemName: "xmark")
                    }
                    .accessibilityLabel("Kapat")
                }
            }
        }
        .presentationDetents([.large])
        .presentationDragIndicator(.visible)
        .presentationCornerRadius(YBRadius.sheet)
        .presentationBackground(Color.ybSurface)
        .sensoryFeedback(.selection, trigger: draft)
    }

    // MARK: Bölümler

    private var kindPicker: some View {
        Picker("Tür", selection: $draft.kind) {
            Text("Tümü").tag(TransactionFilter.Kind.all)
            Text("Gider").tag(TransactionFilter.Kind.expense)
            Text("Gelir").tag(TransactionFilter.Kind.income)
        }
        .pickerStyle(.segmented)
        .labelsHidden()
    }

    private var periodChips: some View {
        let current = store.currentMonth
        let previous = AppClock.addMonths(-1, to: current)
        let isCustom = draft.month != current && draft.month != previous
        let olderMonths = TxFilterOptions.recentMonths(12).dropFirst(2)
        return YBFlowLayout {
            chip("Bu ay", selected: draft.month == current) { draft.month = current }
            chip("Geçen ay", selected: draft.month == previous) { draft.month = previous }
            Menu {
                ForEach(Array(olderMonths), id: \.self) { month in
                    Button {
                        draft.month = month
                    } label: {
                        if month == draft.month {
                            Label(TxFilterOptions.monthTitle(month), systemImage: "checkmark")
                        } else {
                            Text(TxFilterOptions.monthTitle(month))
                        }
                    }
                }
            } label: {
                YBChipLabel(title: isCustom ? TxFilterOptions.monthTitle(draft.month) : "Özel",
                            systemImage: "calendar", isSelected: isCustom)
            }
            .menuStyle(.button)
            .buttonStyle(.plain)
            .accessibilityLabel(isCustom ? "Dönem: \(TxFilterOptions.monthTitle(draft.month))" : "Özel dönem seç")
        }
    }

    private var categoryChips: some View {
        YBFlowLayout {
            ForEach(Category.expenseCases) { category in
                let selected = draft.categories.contains(category)
                Button {
                    if selected { draft.categories.remove(category) } else { draft.categories.insert(category) }
                } label: {
                    YBChipLabel(title: category.title, isSelected: selected, category: category)
                }
                .buttonStyle(.plain)
            }
        }
    }

    private var accountList: some View {
        YBList(style: .inset) {
            ForEach(TxFilterOptions.accounts(store, including: draft.accountIDs)) { account in
                let isOn = draft.accountIDs.contains(account.id)
                Button {
                    if isOn { draft.accountIDs.remove(account.id) } else { draft.accountIDs.insert(account.id) }
                } label: {
                    HStack(spacing: YBSpace.s3) {
                        YBCheckbox(isOn: isOn)
                        Text(account.name)
                            .font(.body)
                            .foregroundStyle(.ybText)
                            .frame(maxWidth: .infinity, alignment: .leading)
                        Text(account.kind.title)
                            .font(.footnote)
                            .foregroundStyle(.ybTextSecondary)
                    }
                    .padding(.horizontal, YBSpace.s4)
                    .padding(.vertical, 10)
                    .frame(minHeight: 52)
                    .contentShape(Rectangle())
                }
                .buttonStyle(.ybRow)
                .accessibilityElement(children: .combine)
                .accessibilityAddTraits(isOn ? .isSelected : [])
            }
        }
    }

    private var sourceChips: some View {
        let sources: [(TransactionSource, String, String)] = [
            (.ai, "AI", "sparkles"),
            (.statement, "Ekstre", "doc.text"),
            (.receipt, "Fiş", "receipt"),
            (.manual, "Elle", "hand.point.up"),
        ]
        return YBFlowLayout {
            ForEach(sources, id: \.0) { source, title, symbol in
                let selected = draft.sources.contains(source)
                Button {
                    if selected { draft.sources.remove(source) } else { draft.sources.insert(source) }
                } label: {
                    YBChipLabel(title: title, systemImage: selected ? "checkmark" : symbol, isSelected: selected)
                }
                .buttonStyle(.plain)
            }
        }
    }

    private var reviewToggle: some View {
        Toggle(isOn: $draft.onlyNeedsReview) {
            VStack(alignment: .leading, spacing: 2) {
                Text("Kontrol bekleyenler")
                    .font(.body)
                    .foregroundStyle(.ybText)
                Text("Yalnızca “Kontrol et” rozetli hareketler")
                    .font(.footnote)
                    .foregroundStyle(.ybTextSecondary)
            }
        }
        .tint(.ybPrimary)
        .padding(.horizontal, YBSpace.s4)
        .padding(.vertical, 10)
        .frame(minHeight: 52)
        .background(.ybSurface2, in: RoundedRectangle(cornerRadius: YBRadius.lg, style: .continuous))
    }

    private var applyBar: some View {
        let count = matchCount
        return Button {
            router.transactionFilter = draft
            dismiss()
        } label: {
            if count > 0 {
                Text("\(count) hareketi göster")
            } else {
                Text("Eşleşen hareket yok")
            }
        }
        .buttonStyle(.yb(.primary, size: .block))
        .disabled(count == 0)
        .padding(.horizontal, YBSpace.s4)
        .padding(.vertical, YBSpace.s2)
        .background(Color.ybSurface.ignoresSafeArea(edges: .bottom))
    }

    // MARK: Yardımcılar

    private func field<Content: View>(_ title: String, @ViewBuilder content: () -> Content) -> some View {
        VStack(alignment: .leading, spacing: YBSpace.s2) {
            Text(title)
                .font(.subheadline.weight(.medium))
                .foregroundStyle(.ybText)
                .accessibilityAddTraits(.isHeader)
            content()
        }
    }

    private func chip(_ title: String, selected: Bool, action: @escaping () -> Void) -> some View {
        Button(action: action) {
            YBChipLabel(title: title, systemImage: selected ? "checkmark" : nil, isSelected: selected)
        }
        .buttonStyle(.plain)
    }
}

#Preview {
    Color.ybBg.sheet(isPresented: .constant(true)) {
        FilterView()
    }
    .environment(AppStore())
    .environment(Router())
}
