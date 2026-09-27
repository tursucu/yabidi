import Foundation

// MARK: - Dil

/// Asistanın dili: Türkçe, İngilizce ya da Fransızca. Ayarlar › Asistan ve yapay zeka › Asistan dili (`choice`):
/// Otomatik (varsayılan) uygulamanın dilidir; uygulama bu üç dilden birinde değilse İngilizce. Çözümlenen tek dil
/// konuşma tanımayı (dikte ve sesli sohbet), sesli okumanın sesini ve sohbet isteğinin `locale` alanını belirler.
/// Bölge cihazdan: İngilizce ve Fransızcada Kanada'da en-CA / fr-CA, diğer bölgelerde en-US / fr-FR; Türkçe tr-TR.
/// Sunucu dile göre istemi seçer: "tr" Türkçe, diğer diller İngilizce istemle o dilde cevap (api/internal/chat/locale.go).
/// Cihazdaki kural tabanlı asistan (örnek veri, sunucuya ulaşılamadığında yedek) yalnızca Türkçe anlar.
nonisolated enum AsstLanguage {
    /// Asistanın konuştuğu diller.
    enum Code: String, CaseIterable, Sendable {
        case tr, en, fr
    }

    /// Ayardaki seçenek.
    enum Choice: String, CaseIterable, Identifiable, Sendable {
        case automatic
        case turkish = "tr"
        case english = "en"
        case french = "fr"

        var id: String { rawValue }
    }

    /// Seçimin saklandığı anahtar (UserDefaults; cihaza özel).
    static let choiceKey = "yb.assistantLanguage"

    /// Kullanıcının seçimi; yoksa Otomatik.
    static var choice: Choice {
        get { choice(stored: UserDefaults.standard.string(forKey: choiceKey)) }
        set { UserDefaults.standard.set(newValue.rawValue, forKey: choiceKey) }
    }

    /// Saklanan değerden seçim; yoksa ya da tanınmıyorsa Otomatik.
    static func choice(stored raw: String?) -> Choice {
        raw.flatMap(Choice.init(rawValue:)) ?? .automatic
    }

    /// Şu anki dil.
    static var current: Code { resolve(choice, appLanguage: L10n.language) }

    /// "tr", "en", "fr".
    static var code: String { current.rawValue }

    /// Konuşma tanıma ve sesli okuma dili: "tr-TR", "en-US", "en-CA", "fr-FR", "fr-CA".
    static var locale: Locale { locale(for: current, region: Locale.current.region?.identifier) }

    /// Sohbet isteğinin `locale` alanı (BCP 47).
    static var chatLocale: String { locale.identifier(.bcp47) }

    /// Cihazdaki kural tabanlı asistan (örnek veri ve sunucuya ulaşılamadığında yedek) yalnızca Türkçe cümle çözer.
    static var supportsLocalEngine: Bool { current == .tr }

    /// Seçimden dil. Otomatik: uygulamanın dili ("tr", "en", "fr", "fr-CA"); başka bir dil İngilizce.
    static func resolve(_ choice: Choice, appLanguage: String) -> Code {
        switch choice {
        case .turkish: return .tr
        case .english: return .en
        case .french: return .fr
        case .automatic:
            let base = appLanguage.split(whereSeparator: { $0 == "-" || $0 == "_" }).first.map { String($0).lowercased() }
            return base.flatMap(Code.init(rawValue:)) ?? .en
        }
    }

    /// Dilin bölgeli yerel ayarı: İngilizce ve Fransızcada Kanada bölgesinde kanadalı çeşit, diğerlerinde en-US ve fr-FR.
    static func locale(for code: Code, region: String?) -> Locale {
        let canada = region?.uppercased() == "CA"
        switch code {
        case .tr: return Locale(identifier: "tr-TR")
        case .en: return Locale(identifier: canada ? "en-CA" : "en-US")
        case .fr: return Locale(identifier: canada ? "fr-CA" : "fr-FR")
        }
    }

    /// Dilin adı kendi dilinde ("Türkçe", "English", "Français"): ayardaki seçenekler.
    static func endonym(_ code: Code) -> String {
        let locale = Locale(identifier: code.rawValue)
        let name = locale.localizedString(forLanguageCode: code.rawValue) ?? code.rawValue
        return name.prefix(1).uppercased(with: locale) + name.dropFirst()
    }

    /// Dilin adı arayüzün dilinde, cümle içinde ("İngilizce", "English", "anglais").
    static func displayName(_ code: Code, in locale: Locale = L10n.locale) -> String {
        locale.localizedString(forLanguageCode: code.rawValue) ?? code.rawValue
    }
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
        let hiddenWord = spoken(.commonHiddenAmount, language)
        var text = replaceTokens(source) { money in
            if hidden {
                masked += 1
                return hiddenWord
            }
            return amount(money.value, sign: money.sign, decimals: money.decimals, currency: money.currency, language: language)
        }
        text = replaceLooseAmounts(text) { match in
            if hidden {
                masked += 1
                return hiddenWord
            }
            guard let value = match.value else { return match.original }
            return amount(value, sign: match.negative ? .auto : .never, decimals: match.hasFraction, currency: match.currency,
                          language: language)
        }
        if hidden {
            let bare = maskBareAmounts(text, with: hiddenWord)
            text = bare.text
            masked += bare.count
        }
        if language == "tr" { text = expandMonths(text) }
        text = text
            .replacingOccurrences(of: "≈", with: spoken(.speechApproximately, language) + " ")
            .replacingOccurrences(of: " · ", with: ", ")
            .replacingOccurrences(of: "·", with: ", ")
            .replacingOccurrences(of: " / ", with: ", ")
            .replacingOccurrences(of: Fmt.nbsp, with: " ")
        let plain = AsstText.plain(text)
        return Output(text: collapseSpaces(plain), maskedAmounts: masked)
    }

    /// Gizli modda tur sonunda bir kez söylenen not (okunan dilde).
    static func hiddenNotice(_ language: String = AsstLanguage.code) -> String { spoken(.speechHiddenNotice, language) }

    /// "gizli tutar", arayüzün dilinde (VoiceOver'ın okuduğu balon metni).
    static var hiddenWord: String { String(localized: .commonHiddenAmount) }

    /// Sesli okunan kısa söz okunan dilde (asistanın dili; arayüz başka dilde olabilir).
    private static func spoken(_ resource: LocalizedStringResource, _ language: String) -> String {
        var resource = resource
        resource.locale = Locale(identifier: language)
        return String(localized: resource)
    }

    /// Tek tutarın söylenişi: "1748 lira 46 kuruş", "eksi 640 lira 50 kuruş", "artı 42500 lira"; İngilizcede
    /// "1748 dollars and 46 cents", Fransızcada "1748 dollars et 46 cents". Rakamlar gruplamasız yazılır; sentezleyici
    /// sayıyı dilin kurallarıyla okur ("bin yedi yüz kırk sekiz").
    static func amount(_ value: Decimal, sign: SignDisplay, decimals: Bool, currency: String = "TRY",
                       language: String = AsstLanguage.code) -> String {
        let negative = value < 0
        let magnitude = negative ? -value : value
        let rounded = decimals ? magnitude.rounded(2) : magnitude.rounded(0)
        var whole = Decimal()
        var copy = rounded
        NSDecimalRound(&whole, &copy, 0, .down)
        let fraction = NSDecimalNumber(decimal: (rounded - whole) * 100).intValue
        let wholeText = NSDecimalNumber(decimal: whole).stringValue
        let words = CurrencyWords(currency: currency, language: language)
        let prefix: String = switch sign {
        case .never: ""
        case .auto: negative ? words.minus : ""
        case .always: negative ? words.minus : (value > 0 ? words.plus : "")
        }
        var body = "\(wholeText) \(whole == 1 ? words.one : words.many)"
        if fraction > 0 {
            body += "\(words.joiner)\(fraction) \(fraction == 1 ? words.minorOne : words.minorMany)"
        }
        return prefix + body
    }

    /// Para biriminin okunuşu (dil: tr, en, fr; diğer diller İngilizce). Bilinmeyen para biriminde kodun kendisi ve
    /// küsurat "virgül" ile.
    struct CurrencyWords: Equatable {
        var one: String
        var many: String
        var minorOne: String
        var minorMany: String
        var joiner: String
        var minus: String
        var plus: String

        init(currency: String, language: String) {
            let code = currency.uppercased()
            switch language {
            case "tr":
                (joiner, minus, plus) = (" ", "eksi ", "artı ")
                let (major, minor): (String, String) = switch code {
                case "TRY": ("lira", "kuruş")
                case "USD": ("dolar", "sent")
                case "CAD": ("Kanada doları", "sent")
                case "EUR": ("avro", "sent")
                case "GBP": ("sterlin", "peni")
                default: (code, "")
                }
                (one, many, minorOne, minorMany) = (major, major, minor, minor)
            case "fr":
                (joiner, minus, plus) = (" et ", "moins ", "plus ")
                (one, many, minorOne, minorMany) = switch code {
                case "TRY": ("livre turque", "livres turques", "kurus", "kurus")
                case "USD", "CAD": ("dollar", "dollars", "cent", "cents")
                case "EUR": ("euro", "euros", "centime", "centimes")
                case "GBP": ("livre sterling", "livres sterling", "penny", "pence")
                default: (code, code, "", "")
                }
            default:
                (joiner, minus, plus) = (" and ", "minus ", "plus ")
                (one, many, minorOne, minorMany) = switch code {
                case "TRY": ("lira", "lira", "kurus", "kurus")
                case "USD", "CAD": ("dollar", "dollars", "cent", "cents")
                case "EUR": ("euro", "euros", "cent", "cents")
                case "GBP": ("pound", "pounds", "penny", "pence")
                default: (code, code, "", "")
                }
            }
            if minorMany.isEmpty {
                joiner = switch language {
                case "tr": " virgül "
                case "fr": " virgule "
                default: " point "
                }
            }
        }
    }

    // MARK: Belirteçler

    /// `⟪değer|işaret|kuruş⟫` ve `⟪değer|işaret|kuruş|USD⟫` belirteçlerini `replace` sonucuyla değiştirir; kapanmamış
    /// belirteç atılır (akışta yarım).
    static func replaceTokens(_ source: String, _ replace: (AsstText.MoneyToken) -> String) -> String {
        guard source.contains("⟪") else { return source }
        var output = ""
        var rest = Substring(source)
        while let open = rest.firstIndex(of: "⟪") {
            output += rest[..<open]
            guard let close = rest[open...].firstIndex(of: "⟫") else { return output }
            let token = rest[rest.index(after: open)..<close]
            if let money = AsstText.parseToken(token) {
                output += replace(money)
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
        /// "TRY", "USD", "CAD", "EUR", "GBP"…
        let currency: String
        let value: Decimal?
        let negative: Bool
        let hasFraction: Bool
    }

    /// Türkçe ("1.748,46", "1 748,46") ve İngilizce ("1,748.46") biçimli sayı.
    private static let number = #"\d{1,3}(?:[.,\x{0020}\x{00A0}\x{202F}]\d{3})+(?:[.,]\d{1,2})?|\d+(?:[.,]\d{1,2})?"#
    /// Para birimi kodları büyük harfle (İngilizce "try" kelimesi tutar sayılmasın).
    private static let codes = #"(?-i:TRY|USD|EUR|GBP|CAD|AUD|CHF|JPY)"#
    /// Sunucunun düz metin yazdığı tutarlar: "1.748,46 ₺", "₺1,748.46", "$100.50", "CAD1,500.00", "1.500,00 CAD".
    private static let looseRegex: NSRegularExpression? = try? NSRegularExpression(pattern:
        #"(?<![\p{L}\d.,])([−\-+]?)(?:((?-i:CA)\$|[$€£₺]|\#(codes)(?!\p{L}))\s?(\#(number))|(\#(number))\s?((?-i:CA)\$|₺|\$|€|£|(?-i:TL)\b|\#(codes)\b|lira(?:ya|dan|lık|lik)?\b|dolar\b|dollars?\b|euros?\b|avro\b))"#,
        options: [.caseInsensitive])

    /// Metinde belirteçsiz yazılmış tutarları bulur ve değiştirir ("1.748,46 ₺", "−640,50 ₺", "85 lira", "$100.50").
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
            case "ca$": "CAD"
            case "$", "dolar", "dollar", "dollars": "USD"
            case "€", "euro", "euros", "avro": "EUR"
            case "£": "GBP"
            case "₺", "tl": "TRY"
            case let s where s.hasPrefix("lira"): "TRY"
            default: symbol.uppercased()
            }
            let parsed = parseNumber(digits)
            let negative = sign == "−" || sign == "-"
            let amount = LooseAmount(original: original, currency: currency,
                                     value: parsed.map { negative ? -$0.value : $0.value },
                                     negative: negative, hasFraction: parsed?.fraction ?? false)
            output += replace(amount)
            cursor = match.range.location + match.range.length
        }
        output += ns.substring(from: cursor)
        return output
    }

    /// Ayırıcılı sayıyı çözer: iki ayırıcı türü varsa sondaki ondalıktır ("1.748,46", "1,748.46"); tek tür bir kez ve
    /// ardında bir ya da iki rakamla geçiyorsa ondalık ("100,50", "100.50"), değilse binlik ("12.500", "1,500").
    static func parseNumber(_ raw: String) -> (value: Decimal, fraction: Bool)? {
        let compact = raw.filter { $0.isNumber || $0 == "." || $0 == "," }
        let separators = compact.filter { $0 == "." || $0 == "," }
        var decimalSeparator: Character?
        if Set(separators).count == 2 {
            decimalSeparator = separators.last
        } else if separators.count == 1, let only = separators.first, let index = compact.lastIndex(of: only),
                  (1...2).contains(compact.distance(from: compact.index(after: index), to: compact.endIndex)) {
            decimalSeparator = only
        }
        var normalized = ""
        for c in compact {
            if c == decimalSeparator {
                normalized.append(".")
            } else if c.isNumber {
                normalized.append(c)
            }
        }
        guard !normalized.isEmpty, let value = Decimal(string: normalized, locale: Locale(identifier: "en_US_POSIX")) else {
            return nil
        }
        return (value, decimalSeparator != nil)
    }

    /// Gizli modda ekranda da belirteçsiz tutarlar gizlenir ("1.748,46 ₺" → "••••").
    static func maskLooseAmounts(_ text: String) -> String {
        replaceLooseAmounts(text) { _ in Fmt.hidden }
    }

    // MARK: Para birimsiz tutarlar (gizli mod güvenlik ağı)

    /// Model tutarı işaretlemeyi unutup çıplak yazdıysa ("**31860.40**", "**12500**", "1.748,46") gizli modda bunlar da
    /// gizlenir. Tutar sayılanlar: kalın yazılmış en az üç haneli sayılar (yıl gibi görünenler hariç), iki ondalıklı
    /// sayılar ve binlik ayırıcılı sayılar. Yüzde, tarih, adet ve yıl ("%82", "9 ay", "2027") dokunulmaz.
    static func maskBareAmounts(_ text: String, with replacement: String) -> (text: String, count: Int) {
        var count = 0
        var output = replace(boldNumberRegex, in: text) { match in
            guard looksLikeAmount(match, allowPlainInteger: true) else { return nil }
            count += 1
            return "**" + replacement + "**"
        }
        output = replace(bareNumberRegex, in: output) { match in
            guard looksLikeAmount(match, allowPlainInteger: false) else { return nil }
            count += 1
            return replacement
        }
        return (output, count)
    }

    private static let boldNumberRegex: NSRegularExpression? = try? NSRegularExpression(
        pattern: #"\*\*[−\-+]?\d[\d.,]*\*\*"#)
    private static let bareNumberRegex: NSRegularExpression? = try? NSRegularExpression(
        pattern: #"(?<![\p{L}\d.,%/:])[−\-+]?\d+(?:[.,]\d+)*(?![\d%]|[.,]\d)"#)

    /// Sayı tutar gibi mi: iki ondalıklı ("31860.40", "1.748,46") ya da binlik ayırıcılı ("12.500", "1,500");
    /// `allowPlainInteger` ise (kalın yazılmışsa) en az üç haneli düz sayı ("12500"), 1900–2100 arası yıl hariç.
    private static func looksLikeAmount(_ raw: String, allowPlainInteger: Bool) -> Bool {
        let number = raw.replacingOccurrences(of: "*", with: "")
            .trimmingCharacters(in: CharacterSet(charactersIn: "−-+"))
        let digits = number.filter(\.isNumber)
        guard digits.count >= 3 else { return false }
        let groups = number.split(whereSeparator: { $0 == "." || $0 == "," })
        if groups.count >= 2, groups.last?.count == 2 { return true }                        // 31860.40, 1.748,46
        if groups.count >= 2, groups.dropFirst().allSatisfy({ $0.count == 3 }) { return true } // 12.500, 1,500
        guard allowPlainInteger, groups.count == 1 else { return false }
        if digits.count == 4, let value = Int(digits), (1900...2100).contains(value) { return false }
        return true
    }

    private static func replace(_ regex: NSRegularExpression?, in text: String, _ transform: (String) -> String?) -> String {
        guard let regex else { return text }
        let ns = text as NSString
        var output = ""
        var cursor = 0
        for match in regex.matches(in: text, range: NSRange(location: 0, length: ns.length)) {
            let original = ns.substring(with: match.range)
            guard let replacement = transform(original) else { continue }
            output += ns.substring(with: NSRange(location: cursor, length: match.range.location - cursor))
            output += replacement
            cursor = match.range.location + match.range.length
        }
        output += ns.substring(from: cursor)
        return output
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
