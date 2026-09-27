import SwiftUI
import PhotosUI
import PDFKit
import UIKit

// MARK: - Para birimi

extension AppStore {
    /// Asistanın tutar birimi: kullanıcının taban para birimi (profile.baseCurrency; sohbet sunucusu toplamları bununla
    /// hesaplar). Örnek veride setin birimi (`Fmt.defaultCurrency`: USD, CAD, TRY).
    var assistantCurrency: String {
        guard mode == .live else { return Fmt.defaultCurrency }
        let code = profile.baseCurrency.uppercased()
        return code.count == 3 ? code : Fmt.defaultCurrency
    }
}

/// Borca ek ödeme önerileri (çipler): sunucunun tutar adımının katı (50 · 100 · 200 birim; TRY 500 · 1.000 · 2.000, USD
/// 50 · 100 · 200); örnek veride dosyadaki hazır planların tutarları (telefonda plan hesaplanmaz, yalnızca hazır sonuç
/// gösterilir).
enum AsstDebtExtras {
    /// Para biriminin adım birimi: kullanıcının temel para birimiyse sunucunun birimi (`Fmt.amountUnit`).
    static func unit(_ currency: String) -> Decimal {
        currency.uppercased() == Fmt.defaultCurrency.uppercased() ? Fmt.amountUnit : Fmt.fallbackAmountUnit(currency)
    }

    static func options(currency: String) -> [Decimal] {
        if DataMode.current == .demo, let extras = FinanceView.demoFile?.previews?.debtPlan?.compactMap(\.extraMonthly),
           !extras.isEmpty {
            return Array(Set(extras)).sorted()
        }
        return [50, 100, 200].map { $0 * unit(currency) }
    }

    /// Çipteki tutar: 100 birim (TRY 1.000 ₺, USD 100 $); listede yoksa en küçük seçenek.
    static func suggested(currency: String) -> Decimal {
        let all = options(currency: currency)
        let hundred = 100 * unit(currency)
        return all.contains(hundred) ? hundred : (all.first ?? hundred)
    }
}

// MARK: - Asistan metni (tutar belirteçleri + kalın/madde)

/// Asistan metinleri tutarları belirteçle taşır; balon çizilirken gizli moda göre ("••••") biçimlenir.
enum AsstText {
    /// Tutar belirteci: `⟪642.5|n|1⟫` (değer | işaret a/s/n | kuruş 1/0), TRY dışında dördüncü alan para birimi:
    /// `⟪1500|n|0|USD⟫` (sunucu kullanıcının taban para birimiyle gönderir; api/README.md › Tutar belirteci).
    static func money(_ value: Decimal, sign: SignDisplay = .never, decimals: Bool = true,
                      currency: String = Fmt.defaultCurrency) -> String {
        let code: String = switch sign {
        case .auto: "a"
        case .always: "s"
        case .never: "n"
        }
        let suffix = currency == "TRY" ? "" : "|\(currency)"
        return "⟪\(value)|\(code)|\(decimals ? 1 : 0)\(suffix)⟫"
    }

    /// Çözülmüş tutar belirteci.
    struct MoneyToken: Equatable {
        var value: Decimal
        var sign: SignDisplay
        var decimals: Bool
        /// ISO 4217; üç alanlı belirteçte TRY.
        var currency: String
    }

    /// `⟪…⟫` içindeki metni çözer (üç ya da dört alan); tanınmazsa nil.
    static func parseToken(_ token: Substring) -> MoneyToken? {
        let parts = token.split(separator: "|", omittingEmptySubsequences: false)
        guard parts.count == 3 || parts.count == 4,
              let value = Decimal(string: String(parts[0]), locale: Locale(identifier: "en_US_POSIX")) else { return nil }
        let currency = parts.count == 4 ? parts[3].uppercased() : "TRY"
        guard currency.count == 3, currency.allSatisfy({ $0.isASCII && $0.isLetter }) else { return nil }
        let sign: SignDisplay = parts[1] == "s" ? .always : (parts[1] == "a" ? .auto : .never)
        return MoneyToken(value: value, sign: sign, decimals: parts[2] == "1", currency: currency)
    }

    /// Belirteçleri `Fmt.money` ile (gizli modda "••••" ya da sesli "gizli tutar") değiştirir. Gizli modda belirteçsiz
    /// yazılmış tutarlar da ("1.748,46 ₺", "$100.50") ve modelin işaretlemeyi unuttuğu çıplak tutarlar da
    /// ("**31860.40**") gizlenir. `streaming`: cevap akarken sonda yarım kalan belirteç gösterilmez, açık kalan kalın
    /// işareti kapatılır; gizli modda sonda henüz bitmemiş sayı da gösterilmez (tamamlanınca tutar olup olmadığı belli olur).
    static func resolve(_ source: String, hidden: Bool, spoken: Bool = false, streaming: Bool = false) -> String {
        var output = ""
        if source.contains("⟪") {
            var rest = Substring(source)
            while let open = rest.firstIndex(of: "⟪") {
                output += rest[..<open]
                guard let close = rest[open...].firstIndex(of: "⟫") else {
                    if !streaming { output += rest[open...] }
                    rest = rest[rest.endIndex...]
                    break
                }
                let token = rest[rest.index(after: open)..<close]
                output += render(token, hidden: hidden, spoken: spoken)
                rest = rest[rest.index(after: close)...]
            }
            output += rest
        } else {
            output = source
        }
        if hidden {
            let mask = spoken ? AsstSpeech.hiddenWord : Fmt.hidden
            if streaming, let tail = output.range(of: #"[−\-+]?\d[\d.,\x{0020}\x{00A0}\x{202F}]*$"#, options: .regularExpression) {
                output.removeSubrange(tail)
            }
            output = AsstSpeech.replaceLooseAmounts(output) { _ in mask }
            output = AsstSpeech.maskBareAmounts(output, with: mask).text
        }
        if streaming, output.components(separatedBy: "**").count % 2 == 0 {
            output += "**"
        }
        return output
    }

    private static func render(_ token: Substring, hidden: Bool, spoken: Bool) -> String {
        guard let money = parseToken(token) else { return String(token) }
        if hidden { return spoken ? AsstSpeech.hiddenWord : Fmt.hidden }
        return Fmt.money(money.value, currency: money.currency, sign: money.sign, decimals: money.decimals)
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
    /// Cevap akarken (yarım belirteç gösterilmez).
    var streaming = false
    @Environment(AppStore.self) private var store

    var body: some View {
        let resolved = AsstText.resolve(source, hidden: store.amountsHidden, streaming: streaming)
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

// MARK: - İskelet

/// AI kartındaki iskelet blok: `YBSkeleton`, `surface-2` kutunun içinde `border` rengiyle (`.yb-ai-inner .yb-skel`).
struct AsstSkeleton: View {
    var width: CGFloat?
    var height: CGFloat = 12
    var radius: CGFloat = 6
    var fill: Color = .ybBorder

    var body: some View {
        YBSkeleton(width: width, height: height, radius: radius, fill: fill)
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
            parts.append(String(localized: .assistantAttachmentPageCount(pageCount: pages)))
        }
        if let size = try? url.resourceValues(forKeys: [.fileSizeKey]).fileSize {
            parts.append(Int64(size).formatted(.byteCount(style: .file).locale(Fmt.locale)))
        }
        return AsstFile(name: url.lastPathComponent, detail: parts.joined(separator: " · "))
    }
}
