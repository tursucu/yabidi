import SwiftUI

// MARK: - Akış yerleşimi (`yb-chips`, `yb-actions`)

/// Satıra sığmayan öğeleri alt satıra kaydıran yerleşim (çipler, rozetler, kart eylemleri).
/// Aynı satırdakiler dikeyde ortalanır; `centered` açıkken her satır yatayda da ortalanır.
struct YBFlowLayout: Layout {
    var spacing: CGFloat = YBSpace.s2
    var lineSpacing: CGFloat = YBSpace.s2
    var centered = false

    func sizeThatFits(proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) -> CGSize {
        let rows = arrange(maxWidth: proposal.width ?? .infinity, subviews: subviews)
        let height = rows.last.map { $0.y + $0.height } ?? 0
        if let width = proposal.width, width.isFinite { return CGSize(width: width, height: height) }
        return CGSize(width: rows.map(\.width).max() ?? 0, height: height)
    }

    func placeSubviews(in bounds: CGRect, proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) {
        for row in arrange(maxWidth: bounds.width, subviews: subviews) {
            let x = bounds.minX + (centered ? (bounds.width - row.width) / 2 : 0)
            for item in row.items {
                let y = bounds.minY + row.y + (row.height - item.size.height) / 2
                subviews[item.index].place(at: CGPoint(x: x + item.x, y: y), anchor: .topLeading,
                                           proposal: ProposedViewSize(item.size))
            }
        }
    }

    private struct Item {
        let index: Int
        let x: CGFloat
        let size: CGSize
    }

    private struct Row {
        var items: [Item] = []
        var y: CGFloat = 0
        var width: CGFloat = 0
        var height: CGFloat = 0
    }

    private func arrange(maxWidth: CGFloat, subviews: Subviews) -> [Row] {
        var rows: [Row] = []
        var row = Row()
        var y: CGFloat = 0
        for (index, subview) in subviews.enumerated() {
            var size = subview.sizeThatFits(.unspecified)
            if size.width > maxWidth { size = subview.sizeThatFits(ProposedViewSize(width: maxWidth, height: nil)) }
            let x = row.items.isEmpty ? 0 : row.width + spacing
            if !row.items.isEmpty && x + size.width > maxWidth {
                row.y = y
                rows.append(row)
                y += row.height + lineSpacing
                row = Row(items: [Item(index: index, x: 0, size: size)], width: size.width, height: size.height)
            } else {
                row.items.append(Item(index: index, x: x, size: size))
                row.width = x + size.width
                row.height = max(row.height, size.height)
            }
        }
        if !row.items.isEmpty {
            row.y = y
            rows.append(row)
        }
        return rows
    }
}
