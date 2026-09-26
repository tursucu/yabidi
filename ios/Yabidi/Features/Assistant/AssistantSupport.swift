import SwiftUI
import PhotosUI
import PDFKit
import UIKit

// MARK: - Asistan metni (tutar belirteçleri + kalın/madde)

/// Asistan metinleri tutarları belirteçle taşır; balon çizilirken gizli moda göre ("••••") biçimlenir.
enum AsstText {
    /// Tutar belirteci: `⟪642.5|n|1⟫` (değer | işaret a/s/n | kuruş 1/0).
    static func money(_ value: Decimal, sign: SignDisplay = .never, decimals: Bool = true) -> String {
        let code: String = switch sign {
        case .auto: "a"
        case .always: "s"
        case .never: "n"
        }
        return "⟪\(value)|\(code)|\(decimals ? 1 : 0)⟫"
    }

    /// Belirteçleri `Fmt.money` ile (gizli modda "••••" ya da sesli "gizli tutar") değiştirir.
    static func resolve(_ source: String, hidden: Bool, spoken: Bool = false) -> String {
        guard source.contains("⟪") else { return source }
        var output = ""
        var rest = Substring(source)
        while let open = rest.firstIndex(of: "⟪") {
            output += rest[..<open]
            guard let close = rest[open...].firstIndex(of: "⟫") else {
                output += rest[open...]
                return output
            }
            let token = rest[rest.index(after: open)..<close]
            output += render(token, hidden: hidden, spoken: spoken)
            rest = rest[rest.index(after: close)...]
        }
        output += rest
        return output
    }

    private static func render(_ token: Substring, hidden: Bool, spoken: Bool) -> String {
        let parts = token.split(separator: "|")
        guard parts.count == 3, let value = Decimal(string: String(parts[0])) else { return String(token) }
        if hidden { return spoken ? String(localized: "gizli tutar") : Fmt.hidden }
        let sign: SignDisplay = parts[1] == "s" ? .always : (parts[1] == "a" ? .auto : .never)
        return Fmt.money(value, sign: sign, decimals: parts[2] == "1")
    }

    enum Block {
        case paragraph(String)
        case bullets([String])
    }

    /// Satırları paragraf ve madde listesi bloklarına ayırır ("- " ile başlayan satırlar madde).
    static func blocks(_ text: String) -> [Block] {
        var blocks: [Block] = []
        for line in text.components(separatedBy: "\n") {
            let trimmed = line.trimmingCharacters(in: .whitespaces)
            guard !trimmed.isEmpty else { continue }
            if trimmed.hasPrefix("- ") || trimmed.hasPrefix("• ") {
                let item = String(trimmed.dropFirst(2))
                if case .bullets(var items)? = blocks.last {
                    items.append(item)
                    blocks[blocks.count - 1] = .bullets(items)
                } else {
                    blocks.append(.bullets([item]))
                }
            } else {
                blocks.append(.paragraph(trimmed))
            }
        }
        return blocks
    }

    /// Satır içi markdown (`**kalın**` → semibold, handoff: `b { 600 }`).
    static func inline(_ text: String, weight: Font.Weight = .semibold, base: Font = .body) -> AttributedString {
        var attributed = (try? AttributedString(markdown: text, options: .init(interpretedSyntax: .inlineOnlyPreservingWhitespace)))
            ?? AttributedString(text)
        for run in attributed.runs where run.inlinePresentationIntent?.contains(.stronglyEmphasized) == true {
            attributed[run.range].inlinePresentationIntent = nil
            var container = AttributeContainer()
            container.font = base.weight(weight)
            attributed[run.range].mergeAttributes(container)
        }
        return attributed
    }

    /// Erişilebilirlik için düz metin.
    static func plain(_ text: String) -> String {
        sentences(blocks(text).map { block in
            switch block {
            case .paragraph(let s): s.replacingOccurrences(of: "**", with: "")
            case .bullets(let items): items.map { $0.replacingOccurrences(of: "**", with: "") }.joined(separator: ", ")
            }
        })
    }

    /// Cümleleri birleştirir; noktalama yoksa nokta ekler.
    static func sentences(_ parts: [String]) -> String {
        parts.filter { !$0.isEmpty }.reduce(into: "") { result, part in
            if result.isEmpty {
                result = part
            } else if let last = result.last, ".?!:".contains(last) {
                result += " " + part
            } else {
                result += ". " + part
            }
        }
    }
}

/// Asistan balonundaki zengin metin: paragraflar, madde listesi, kalın rakamlar.
struct AsstRichText: View {
    let source: String
    var font: Font = .body
    @Environment(AppStore.self) private var store

    var body: some View {
        let resolved = AsstText.resolve(source, hidden: store.amountsHidden)
        let blocks = AsstText.blocks(resolved)
        VStack(alignment: .leading, spacing: YBSpace.s2) {
            ForEach(Array(blocks.enumerated()), id: \.offset) { _, block in
                switch block {
                case .paragraph(let text):
                    Text(AsstText.inline(text, base: font))
                        .fixedSize(horizontal: false, vertical: true)
                case .bullets(let items):
                    VStack(alignment: .leading, spacing: YBSpace.s1) {
                        ForEach(Array(items.enumerated()), id: \.offset) { _, item in
                            HStack(alignment: .firstTextBaseline, spacing: YBSpace.s2) {
                                Text(verbatim: "•")
                                Text(AsstText.inline(item, base: font))
                                    .fixedSize(horizontal: false, vertical: true)
                            }
                        }
                    }
                    .padding(.leading, 6)
                }
            }
        }
        .font(font)
        .accessibilityElement(children: .ignore)
        .accessibilityLabel(AsstText.plain(AsstText.resolve(source, hidden: store.amountsHidden, spoken: true)))
    }
}

// MARK: - Türkçe ekler

enum AsstTurkish {
    /// Sayıdan sonra 3. tekil iyelik: "2’si", "11’i", "3’ü".
    static func possessive(_ n: Int) -> String {
        n.formatted(.number.locale(Fmt.locale)) + "’" + possessiveSuffix(n)
    }

    static func possessiveSuffix(_ n: Int) -> String {
        let n = abs(n)
        if n == 0 { return "ı" }
        let ones = ["", "i", "si", "ü", "ü", "i", "sı", "si", "i", "u"]
        let tens = ["", "u", "si", "u", "ı", "si", "ı", "i", "i", "ı"]
        if n % 10 != 0 { return ones[n % 10] }
        if (n / 10) % 10 != 0 { return tens[(n / 10) % 10] }
        if (n / 100) % 10 != 0 { return "ü" }
        if (n / 1_000) % 1_000 != 0 { return "i" }
        return "u"
    }

    /// Ay adından sonra bulunma eki: "Eylül’de", "Ağustos’ta", "12 Eki’de".
    static func locativeSuffix(month date: Date) -> String {
        let month = AppClock.calendar.component(.month, from: date)
        let suffixes = ["", "ta", "ta", "ta", "da", "ta", "da", "da", "ta", "de", "de", "da", "ta"]
        return suffixes[max(0, min(12, month))]
    }
}

// MARK: - Akış yerleşimi (`yb-chips`, `yb-actions`)

/// Satıra sığmayan öğeleri alt satıra kaydıran yerleşim. Aynı satırdakiler dikeyde ortalanır.
struct AsstFlowLayout: Layout {
    var spacing: CGFloat = YBSpace.s2
    var lineSpacing: CGFloat = YBSpace.s2

    func sizeThatFits(proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) -> CGSize {
        let rows = arrange(maxWidth: proposal.width ?? .infinity, subviews: subviews)
        let height = rows.last.map { $0.y + $0.height } ?? 0
        let widest = rows.map(\.width).max() ?? 0
        if let width = proposal.width, width.isFinite { return CGSize(width: width, height: height) }
        return CGSize(width: widest, height: height)
    }

    func placeSubviews(in bounds: CGRect, proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) {
        for row in arrange(maxWidth: bounds.width, subviews: subviews) {
            for item in row.items {
                let y = bounds.minY + row.y + (row.height - item.size.height) / 2
                subviews[item.index].place(at: CGPoint(x: bounds.minX + item.x, y: y), anchor: .topLeading,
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

// MARK: - İskelet

/// Yavaş nabızlı iskelet blok. `surface-2` kutunun içinde `border` rengiyle (`.yb-ai-inner .yb-skel`).
struct AsstSkeleton: View {
    var width: CGFloat?
    var height: CGFloat = 12
    var radius: CGFloat = 6
    var fill: Color = .ybBorder
    @Environment(\.accessibilityReduceMotion) private var reduceMotion
    @State private var dim = false

    var body: some View {
        RoundedRectangle(cornerRadius: radius, style: .continuous)
            .fill(fill)
            .frame(width: width, height: height)
            .opacity(dim ? 0.55 : 1)
            .onAppear {
                guard !reduceMotion else { return }
                withAnimation(.easeInOut(duration: 0.7).repeatForever(autoreverses: true)) { dim = true }
            }
            .accessibilityHidden(true)
    }
}

// MARK: - Ek yükleme

enum AsstAttachments {
    /// Galeriden seçilen görselin küçük önizlemesi (balon 180 × 220 pt).
    static func thumbnail(from item: PhotosPickerItem) async -> UIImage? {
        guard let data = try? await item.loadTransferable(type: Data.self), let image = UIImage(data: data) else { return nil }
        let target = CGSize(width: 360, height: 440)
        let scale = max(target.width / max(image.size.width, 1), target.height / max(image.size.height, 1))
        guard scale < 1 else { return image }
        let size = CGSize(width: image.size.width * scale, height: image.size.height * scale)
        return await image.byPreparingThumbnail(ofSize: size) ?? image
    }

    /// Seçilen PDF'in adı ve "3 sayfa · 412 KB" bilgisi.
    static func file(from url: URL) -> AsstFile {
        let access = url.startAccessingSecurityScopedResource()
        defer { if access { url.stopAccessingSecurityScopedResource() } }
        var parts: [String] = []
        if let pages = PDFDocument(url: url)?.pageCount, pages > 0 {
            parts.append(String(localized: "\(pages) sayfa"))
        }
        if let size = try? url.resourceValues(forKeys: [.fileSizeKey]).fileSize {
            parts.append(Int64(size).formatted(.byteCount(style: .file).locale(Fmt.locale)))
        }
        return AsstFile(name: url.lastPathComponent, detail: parts.joined(separator: " · "))
    }
}
