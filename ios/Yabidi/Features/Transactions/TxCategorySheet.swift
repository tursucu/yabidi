import SwiftUI

/// `YbCategorySheet`: 4 sütunlu kategori seçici (tam sheet). Seçince kapanır.
struct TxCategorySheet: View {
    var selected: Category?
    var suggestion: Category?
    var suggestionReason: String?
    var onSelect: (Category) -> Void

    @Environment(\.dismiss) private var dismiss
    @State private var query = ""
    @State private var picked: Category?

    init(selected: Category?, suggestion: Category? = nil, suggestionReason: String? = nil, onSelect: @escaping (Category) -> Void) {
        self.selected = selected
        self.suggestion = suggestion
        self.suggestionReason = suggestionReason
        self.onSelect = onSelect
    }

    private var categories: [Category] {
        let q = query.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !q.isEmpty else { return Category.expenseCases }
        return Category.expenseCases.filter {
            $0.title.range(of: q, options: [.caseInsensitive, .diacriticInsensitive], locale: Fmt.locale) != nil
        }
    }

    var body: some View {
        NavigationStack {
            ScrollView {
                VStack(alignment: .leading, spacing: YBSpace.s4) {
                    searchField
                    if let suggestion, query.isEmpty { suggestionRow(suggestion) }
                    if categories.isEmpty {
                        YBEmptyState(systemImage: "magnifyingglass", title: "Kategori bulunamadı",
                                     message: "Farklı bir kelimeyle ara.")
                    } else {
                        grid
                    }
                }
                .padding(.horizontal, YBSpace.s4)
                .padding(.top, YBSpace.s2)
                .padding(.bottom, YBSpace.s8)
            }
            .scrollDismissesKeyboard(.interactively)
            .navigationTitle("Kategori")
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    Button("Vazgeç") { dismiss() }
                }
            }
        }
        .presentationDetents([.large])
        .presentationDragIndicator(.visible)
        .presentationCornerRadius(YBRadius.sheet)
        .presentationBackground(Color.ybSurface)
        .sensoryFeedback(.selection, trigger: picked)
    }

    private var searchField: some View {
        HStack(spacing: YBSpace.s2) {
            Image(systemName: "magnifyingglass").foregroundStyle(.ybTextSecondary)
            TextField("Kategori ara", text: $query, prompt: Text("Kategori ara").foregroundStyle(Color.ybTextTertiary))
                .font(.body)
                .foregroundStyle(.ybText)
                .autocorrectionDisabled()
                .submitLabel(.search)
        }
        .padding(.horizontal, YBSpace.s4)
        .frame(minHeight: YBSize.controlMd)
        .background(.ybSurface2, in: Capsule())
    }

    private func suggestionRow(_ category: Category) -> some View {
        HStack(spacing: YBSpace.s2) {
            Button { choose(category) } label: {
                YBBadge(text: "AI önerisi: " + category.title, systemImage: "sparkles", tone: .ai)
                    .frame(minHeight: YBSize.touchMin)
                    .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .accessibilityLabel("AI önerisi: \(category.title). Seç")
            if let suggestionReason {
                Text(suggestionReason).font(.footnote).foregroundStyle(.ybTextSecondary)
            }
        }
    }

    private var grid: some View {
        LazyVGrid(columns: Array(repeating: GridItem(.flexible(), spacing: YBSpace.s2), count: 4), spacing: YBSpace.s3) {
            ForEach(categories) { category in
                cell(category)
            }
        }
    }

    private func cell(_ category: Category) -> some View {
        let isSelected = category == (picked ?? selected)
        let shape = RoundedRectangle(cornerRadius: YBRadius.md, style: .continuous)
        return Button { choose(category) } label: {
            VStack(spacing: 6) {
                CategoryBadge(category: category, large: true)
                Text(category.title)
                    .font(.caption.weight(isSelected ? .semibold : .regular))
                    .foregroundStyle(.ybText)
                    .multilineTextAlignment(.center)
                    .lineLimit(2)
                    .minimumScaleFactor(0.85)
            }
            .padding(.vertical, YBSpace.s2)
            .padding(.horizontal, 2)
            .frame(maxWidth: .infinity)
            .background(isSelected ? Color.ybPrimarySoft : Color.clear, in: shape)
            .overlay {
                if isSelected { shape.strokeBorder(Color.ybPrimary, lineWidth: 2) }
            }
            .contentShape(shape)
        }
        .buttonStyle(.ybPressable(radius: YBRadius.md))
        .accessibilityLabel(category.title)
        .accessibilityAddTraits(isSelected ? .isSelected : [])
    }

    private func choose(_ category: Category) {
        picked = category
        onSelect(category)
        dismiss()
    }
}

#Preview {
    Color.ybBg.sheet(isPresented: .constant(true)) {
        TxCategorySheet(selected: .market, suggestion: .market, suggestionReason: "Fişteki ürünlere göre") { _ in }
    }
}
