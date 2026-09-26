import Foundation

// MARK: - Dil

/// Asistanın konuştuğu dil: uygulamanın arayüz dili (bugün Türkçe) ve cihazın bölgesi. Konuşma tanıma, sesli okuma ve
/// sohbet isteğinin `locale` alanı aynı kaynaktan okunur; İngilizce yerelleştirme gelince kendiliğinden İngilizce olur.
nonisolated enum AsstLanguage {
    /// "tr", "en"…
    static var code: String {
        let preferred = Bundle.main.preferredLocalizations.first ?? "tr"
        return Locale(identifier: preferred).language.languageCode?.identifier ?? "tr"
    }

    /// Konuşma tanıma ve sesli okuma dili: "tr-TR", "en-US"… Bölge cihazdan; dil Türkçeyse ve bölge yoksa TR.
    static var locale: Locale {
        let language = code
        if let region = Locale.current.region?.identifier, !region.isEmpty {
            return Locale(identifier: "\(language)-\(region)")
        }
        return Locale(identifier: language == "tr" ? "tr-TR" : language)
    }

    /// Sohbet isteğinin `locale` alanı (BCP 47). Sunucu "en" ile başlayanda İngilizce, diğerlerinde Türkçe konuşur.
    static var chatLocale: String { locale.identifier(.bcp47) }
}

// MARK: - Sesli okuma metni

/// Asistan metnini sesli okumaya hazırlar (sesli sohbet). Tutar belirteçleri (`⟪1748.46|n|1⟫`) doğal söylenir:
/// "1748 lira 46 kuruş". Gizli modda hiçbir tutar okunmaz: yerine "gizli tutar" denir ve tur sonunda bir kez nedeni
/// söylenir (`hiddenNotice`). Belirteçsiz yazılmış tutarlar ("1.748,46 ₺", "100,50 $") de aynı kurala uyar.
/// Kalın işaretleri atılır, maddeler cümle olur. Rakam hesaplanmaz; yalnızca gelen değer söylenir.
enum AsstSpeech {
    struct Output: Equatable {
        var text: String
        /// Gizli mod yüzünden okunmayan tutar sayısı.
        var maskedAmounts: Int
    }

    static func speakable(_ source: String, hidden: Bool, language: String = AsstLanguage.code) -> Output {
        var masked = 0
        var text = replaceTokens(source) { value, sign, decimals in
            if hidden {
                masked += 1
                return hiddenWord
            }
            return amount(value, sign: sign, decimals: decimals, language: language)
        }
        text = replaceLooseAmounts(text) { match in
            if hidden {
                masked += 1
                return hiddenWord
            }
            guard match.currency == "TRY", let value = match.value else { return match.original }
            return amount(value, sign: match.negative ? .auto : .never, decimals: match.hasFraction, language: language)
        }
        if language == "tr" { text = expandMonths(text) }
        text = text
            .replacingOccurrences(of: "≈", with: approximately + " ")
            .replacingOccurrences(of: " · ", with: ", ")
            .replacingOccurrences(of: "·", with: ", ")
            .replacingOccurrences(of: " / ", with: ", ")
            .replacingOccurrences(of: Fmt.nbsp, with: " ")
        let plain = AsstText.plain(text)
        return Output(text: collapseSpaces(plain), maskedAmounts: masked)
    }

    /// Gizli modda tur sonunda bir kez söylenen not.
    static var hiddenNotice: String { String(localized: "Tutarlar gizli olduğu için onları okumadım.") }

    static var hiddenWord: String { String(localized: "gizli tutar") }

    private static var approximately: String { String(localized: "yaklaşık") }

    /// Tek tutarın söylenişi: "1748 lira 46 kuruş", "eksi 640 lira 50 kuruş", "artı 42500 lira". Rakamlar gruplamasız
    /// yazılır; sentezleyici sayıyı dilin kurallarıyla okur ("bin yedi yüz kırk sekiz").
    static func amount(_ value: Decimal, sign: SignDisplay, decimals: Bool, language: String = AsstLanguage.code) -> String {
        let negative = value < 0
        let magnitude = negative ? -value : value
        let rounded = decimals ? magnitude.rounded(2) : magnitude.rounded(0)
        var whole = Decimal()
        var copy = rounded
        NSDecimalRound(&whole, &copy, 0, .down)
        let fraction = NSDecimalNumber(decimal: (rounded - whole) * 100).intValue
        let wholeText = NSDecimalNumber(decimal: whole).stringValue
        let prefix: String = switch sign {
        case .never: ""
        case .auto: negative ? minusWord(language) : ""
        case .always: negative ? minusWord(language) : (value > 0 ? plusWord(language) : "")
        }
        let body: String
        if language == "tr" {
            body = fraction > 0 ? "\(wholeText) lira \(fraction) kuruş" : "\(wholeText) lira"
        } else {
            body = fraction > 0 ? "\(wholeText) lira \(fraction) kurus" : "\(wholeText) lira"
        }
        return prefix + body
    }

    private static func minusWord(_ language: String) -> String { language == "tr" ? "eksi " : "minus " }
    private static func plusWord(_ language: String) -> String { language == "tr" ? "artı " : "plus " }

    // MARK: Belirteçler

    /// `⟪değer|işaret|kuruş⟫` belirteçlerini `replace` sonucuyla değiştirir; kapanmamış belirteç atılır (akışta yarım).
    static func replaceTokens(_ source: String, _ replace: (Decimal, SignDisplay, Bool) -> String) -> String {
        guard source.contains("⟪") else { return source }
        var output = ""
        var rest = Substring(source)
        while let open = rest.firstIndex(of: "⟪") {
            output += rest[..<open]
            guard let close = rest[open...].firstIndex(of: "⟫") else { return output }
            let token = rest[rest.index(after: open)..<close]
            let parts = token.split(separator: "|")
            if parts.count == 3, let value = Decimal(string: String(parts[0]), locale: Locale(identifier: "en_US_POSIX")) {
                let sign: SignDisplay = parts[1] == "s" ? .always : (parts[1] == "a" ? .auto : .never)
                output += replace(value, sign, parts[2] == "1")
            } else {
                output += token
            }
            rest = rest[rest.index(after: close)...]
        }
        output += rest
        return output
    }

    // MARK: Belirteçsiz tutarlar

    struct LooseAmount {
        let original: String
        /// "TRY", "USD", "EUR", "GBP".
        let currency: String
        let value: Decimal?
        let negative: Bool
        let hasFraction: Bool
    }

    private static let number = #"\d{1,3}(?:[.  ]\d{3})+(?:,\d{1,2})?|\d+(?:,\d{1,2})?"#
    private static let looseRegex: NSRegularExpression? = try? NSRegularExpression(pattern:
        #"(?<![\p{L}\d.,])([−\-+]?)(?:([$€£])\s?(\#(number))|(\#(number))\s?(₺|TL\b|TRY\b|lira(?:ya|dan|lık|lik)?\b|\$|€|£|USD\b|EUR\b|GBP\b|dolar\b|euro\b|avro\b))"#,
        options: [.caseInsensitive])

    /// Metinde belirteçsiz yazılmış tutarları bulur ve değiştirir ("1.748,46 ₺", "−640,50 ₺", "85 lira", "100,50 $").
    static func replaceLooseAmounts(_ text: String, _ replace: (LooseAmount) -> String) -> String {
        guard let regex = looseRegex else { return text }
        let ns = text as NSString
        var output = ""
        var cursor = 0
        for match in regex.matches(in: text, range: NSRange(location: 0, length: ns.length)) {
            output += ns.substring(with: NSRange(location: cursor, length: match.range.location - cursor))
            let original = ns.substring(with: match.range)
            func group(_ i: Int) -> String? {
                let r = match.range(at: i)
                return r.location == NSNotFound ? nil : ns.substring(with: r)
            }
            let sign = group(1) ?? ""
            let digits = group(3) ?? group(4) ?? ""
            let symbol = (group(2) ?? group(5) ?? "").lowercased()
            let currency: String = switch symbol {
            case "$", "usd", "dolar": "USD"
            case "€", "eur", "euro", "avro": "EUR"
            case "£", "gbp": "GBP"
            default: "TRY"
            }
            let normalized = digits
                .replacingOccurrences(of: ".", with: "")
                .replacingOccurrences(of: "\u{00A0}", with: "")
                .replacingOccurrences(of: " ", with: "")
                .replacingOccurrences(of: ",", with: ".")
            let value = Decimal(string: normalized, locale: Locale(identifier: "en_US_POSIX"))
            let amount = LooseAmount(original: original, currency: currency,
                                     value: value.map { sign == "−" || sign == "-" ? -$0 : $0 },
                                     negative: sign == "−" || sign == "-", hasFraction: digits.contains(","))
            output += replace(amount)
            cursor = match.range.location + match.range.length
        }
        output += ns.substring(from: cursor)
        return output
    }

    /// Gizli modda ekranda da belirteçsiz tutarlar gizlenir ("1.748,46 ₺" → "••••").
    static func maskLooseAmounts(_ text: String) -> String {
        replaceLooseAmounts(text) { _ in Fmt.hidden }
    }

    // MARK: Tarih kısaltmaları

    private static let months = ["Oca": "Ocak", "Şub": "Şubat", "Mar": "Mart", "Nis": "Nisan", "May": "Mayıs",
                                 "Haz": "Haziran", "Tem": "Temmuz", "Ağu": "Ağustos", "Eyl": "Eylül", "Eki": "Ekim",
                                 "Kas": "Kasım", "Ara": "Aralık"]
    private static let monthRegex: NSRegularExpression? = try? NSRegularExpression(
        pattern: #"(\d{1,2})\s(Oca|Şub|Mar|Nis|May|Haz|Tem|Ağu|Eyl|Eki|Kas|Ara)(?!\p{L})"#)

    /// "12 Eki" → "12 Ekim" (kısaltma okunurken anlaşılmaz).
    static func expandMonths(_ text: String) -> String {
        guard let regex = monthRegex else { return text }
        let ns = text as NSString
        var output = ""
        var cursor = 0
        for match in regex.matches(in: text, range: NSRange(location: 0, length: ns.length)) {
            output += ns.substring(with: NSRange(location: cursor, length: match.range.location - cursor))
            let day = ns.substring(with: match.range(at: 1))
            let short = ns.substring(with: match.range(at: 2))
            output += day + " " + (months[short] ?? short)
            cursor = match.range.location + match.range.length
        }
        output += ns.substring(from: cursor)
        return output
    }

    private static func collapseSpaces(_ text: String) -> String {
        text.split(whereSeparator: { $0 == " " || $0 == "\n" || $0 == "\t" }).joined(separator: " ")
    }
}

// MARK: - Akıştan cümle ayırma

/// Akan asistan metninden okunmaya hazır parçaları ayırır: cevap gelirken tamamlanan cümleler hemen okunur, kalan
/// kısım tur bitince. Tutar belirtecinin içindeki nokta cümle sonu sayılmaz; yarım belirteç beklenir.
struct AsstSpeechChunker {
    /// Okunmak üzere verilen karakter sayısı.
    private(set) var consumed = 0

    mutating func reset() { consumed = 0 }

    /// `text` şimdiye kadar gelen metnin tamamı. Tamamlanan son cümle sınırına kadarki yeni kısmı döndürür; `final`
    /// ise kalanın hepsini. Okunacak bir şey yoksa nil.
    mutating func next(in text: String, final: Bool) -> String? {
        let chars = Array(text)
        guard consumed < chars.count else { return nil }
        var end: Int?
        if final {
            end = chars.count
        } else {
            var inToken = false
            for i in consumed..<chars.count {
                let c = chars[i]
                if c == "⟪" {
                    inToken = true
                } else if c == "⟫" {
                    inToken = false
                } else if !inToken, isBoundary(chars, at: i) {
                    end = i + 1
                }
            }
        }
        guard let end, end > consumed else { return nil }
        let chunk = String(chars[consumed..<end])
        consumed = end
        return chunk.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty ? nil : chunk
    }

    private func isBoundary(_ chars: [Character], at i: Int) -> Bool {
        let c = chars[i]
        if c == "\n" { return true }
        guard c == "." || c == "!" || c == "?" || c == ":" else { return false }
        // Sonrası boşluk olmalı; metnin sonundaysa devamı henüz bilinmiyor ("1.7" gibi), beklenir.
        guard i + 1 < chars.count else { return false }
        return chars[i + 1].isWhitespace
    }
}

// MARK: - Konuşmanın bitişi

/// Sesli sohbette konuşmanın bittiğini anlar: yazıya dökülen metin boş değilken yaklaşık 1,2 sn boyunca ne yeni metin
/// ne de belirgin ses gelirse. Ses düzeyi ortam gürültüsüne göre değerlendirilir (en düşük düzey + pay); metin
/// gelmeden duyulan ses (gürültü) mesaj göndermez.
struct EndOfSpeechDetector {
    var silence: TimeInterval = 1.2
    /// Gürültü tabanının bu kadar üstündeki ses konuşma sayılır (0...1 ölçeğinde).
    var margin: Float = 0.12

    private(set) var lastActivity: TimeInterval?
    private(set) var noiseFloor: Float = 1
    private(set) var text = ""

    init(silence: TimeInterval = 1.2, margin: Float = 0.12) {
        self.silence = silence
        self.margin = margin
    }

    mutating func reset() {
        lastActivity = nil
        noiseFloor = 1
        text = ""
    }

    /// Mikrofon düzeyi (0...1).
    mutating func observe(level: Float, at time: TimeInterval) {
        // Taban yavaşça yükselebilir (ortam değişince), hızla düşer.
        noiseFloor = min(level, noiseFloor + 0.002)
        if !text.isEmpty, level > noiseFloor + margin { lastActivity = time }
    }

    /// Yazıya dökülen metnin son hâli.
    mutating func observe(text newText: String, at time: TimeInterval) {
        let trimmed = newText.trimmingCharacters(in: .whitespacesAndNewlines)
        guard trimmed != text else { return }
        text = trimmed
        if !trimmed.isEmpty { lastActivity = time }
    }

    func shouldFinish(at time: TimeInterval) -> Bool {
        guard !text.isEmpty, let lastActivity else { return false }
        return time - lastActivity >= silence
    }
}
