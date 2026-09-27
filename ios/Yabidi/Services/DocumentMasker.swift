import Foundation

/// Belgeden okunan metni telefondan çıkmadan önce maskeler (api/README.md › Sohbet protokolü › Ekler). Kurallar ve
/// örnekler ortak fikstürdedir: spec/document-masking.json (`DocumentMaskerTests`).
/// - Kart numarası: bitişik ya da tek boşluk/tireyle gruplanmış 13–19 rakam, Luhn'dan geçerse `•••• 1234`. Son dört rakam
///   kalır: asistan kartı hesaplardaki son dört rakamla eşler. Belgede yarı maskeli yazılmış numara
///   (`5400 61** **** 4821`, okumada birleşmiş `******** ****  4821`) da aynı biçime iner.
/// - IBAN: mod 97 sağlamasından ya da ülkenin IBAN uzunluğundan (okuma hatası sağlamayı bozsa da) tanınır:
///   `TR•• •••• 1326` (ülke ve son dört rakam kalır).
/// - Kimlik numaraları tamamen: TCKN (11 rakam, iki sağlama hanesi), ABD SSN (`123-45-6789`; "SSN" etiketliyse bitişik
///   9 rakam da), Kanada SIN (`046 454 286`, Luhn; etiketliyse bitişik).
/// - E-posta adresleri `[email]`; profildeki ad soyad (iki sırayla da, büyük/küçük harf ve aksan farkı gözetmeden) `[name]`.
/// Tutarlar, tarihler, saatler, telefonlar ve işyeri adları olduğu gibi kalır.
nonisolated struct DocumentMasker: Sendable {
    /// Maskelenen bilgi türü.
    enum Kind: String, CaseIterable, Codable, Sendable {
        case card, iban, tckn, ssn, sin, email, name
    }

    struct Result: Equatable, Sendable {
        var text: String
        /// Türe göre kaç yer maskelendi.
        var counts: [Kind: Int]

        var total: Int { counts.values.reduce(0, +) }
    }

    /// Maskelenecek adlar: her biri katlanmış (küçük harf, aksansız) en az iki sözcük.
    let names: [[String]]

    /// `fullNames`: "Ad Soyad" biçiminde adlar; iki sözcükten kısa olanlar yok sayılır.
    init(fullNames: [String] = []) {
        var seen = Set<[String]>()
        names = fullNames.compactMap { name in
            let tokens = name.split(whereSeparator: { $0.isWhitespace || $0 == "," })
                .map { Self.fold(String($0)) }
                .filter { $0.count >= 2 }
            guard tokens.count >= 2, seen.insert(tokens).inserted else { return nil }
            return tokens
        }
    }

    /// Profildeki ad ve soyadı (ya da görünen ad) ile.
    init(givenName: String?, familyName: String?, displayName: String? = nil) {
        let full = [givenName, familyName].compactMap { $0?.trimmingCharacters(in: .whitespacesAndNewlines) }
            .filter { !$0.isEmpty }.joined(separator: " ")
        self.init(fullNames: [full, displayName ?? ""])
    }

    func mask(_ text: String) -> Result {
        var counts: [Kind: Int] = [:]
        var text = text
        text = Self.replace(text, Self.email, count: &counts[.email, default: 0]) { _, _ in "[email]" }
        text = Self.replace(text, Self.iban, count: &counts[.iban, default: 0], Self.maskIBAN)
        text = Self.replace(text, Self.partialCard, count: &counts[.card, default: 0], Self.maskPartialCard)
        text = Self.maskCards(text, count: &counts[.card, default: 0])
        text = Self.replace(text, Self.tckn, count: &counts[.tckn, default: 0]) { match, ns in
            Self.isTCKN(ns.substring(with: match.range)) ? "•••••••••••" : nil
        }
        text = Self.replace(text, Self.ssn, count: &counts[.ssn, default: 0], Self.maskSSN)
        text = Self.replace(text, Self.ssnLabelled, count: &counts[.ssn, default: 0]) { match, ns in
            ns.substring(with: match.range(at: 1)) + "•••-••-••••"
        }
        text = Self.replace(text, Self.sin, count: &counts[.sin, default: 0]) { match, ns in
            let digits = Self.digits(ns.substring(with: match.range))
            return Self.isSIN(digits) ? "•••-•••-•••" : nil
        }
        text = Self.replace(text, Self.sinLabelled, count: &counts[.sin, default: 0]) { match, ns in
            Self.isSIN(Self.digits(ns.substring(with: match.range(at: 2)))) ? ns.substring(with: match.range(at: 1)) + "•••-•••-•••" : nil
        }
        if !names.isEmpty {
            text = maskNames(text, count: &counts[.name, default: 0])
        }
        return Result(text: text, counts: counts.filter { $0.value > 0 })
    }

    // MARK: - Kalıplar

    // Rakamlar [0-9]: \d başka yazı sistemlerinin rakamlarını da tutar.
    private static let email = regex(#"[A-Za-z0-9._%+\-]+@[A-Za-z0-9\-]+(?:\.[A-Za-z0-9\-]+)*\.[A-Za-z]{2,}"#)
    /// Ülke + 2 sağlama rakamı + 4'lü gruplar (boşluklu ya da bitişik) + 1–3 karakterlik son grup.
    private static let iban = regex(#"(?<![A-Za-z0-9])[A-Z]{2} ?[0-9]{2}(?: ?[A-Z0-9]{4}){2,7}(?: ?[A-Z0-9]{1,3})?(?![A-Za-z0-9])"#)
    /// Yarı maskeli numara: baştaki en çok iki rakam grubu (BIN, "5400 61"), maske karakteri grupları (* • · x X; okuma
    /// grupları birleştirebilir: "******** ****") ve son dört rakam; gruplar arasında en çok iki boşluk ya da tire.
    private static let partialCard = regex(
        #"(?<![\p{L}\p{N}*•·])(?:[0-9]{2,6}[ \-]{0,2}){0,2}[*•·xX]{2,12}(?:[ \-]{0,2}[*•·xX]{2,12}){0,5}[ \-]{0,2}[0-9]{4}(?![\p{L}\p{N}*•·])"#)
    /// Tek boşluk ya da tireyle ayrılmış rakam grupları; tarihin ya da tutarın parçası olan grup (önünde ya da ardında
    /// "12.09.", "/28", ",50") dizine girmez.
    private static let digitRun = regex(#"(?<![0-9.,/])[0-9]{1,19}(?:[ \-][0-9]{1,19})*(?![0-9]|[.,/][0-9])"#)
    private static let tckn = regex(#"(?<![0-9.,/])[1-9][0-9]{10}(?![0-9]|[.,/][0-9])"#)
    private static let ssn = regex(#"(?<![0-9.,/\-])([0-9]{3})([\- ])([0-9]{2})\2([0-9]{4})(?![0-9]|[.,/\-][0-9])"#)
    private static let ssnLabelled = regex(
        #"(\b(?:SSN|SS#|SOC(?:IAL)?\.? ?SEC(?:URITY)?\.?(?: ?(?:NUMBER|NO\.?|#))?)\s*[:#.]?\s*)[0-9]{9}(?![0-9])"#,
        options: [.caseInsensitive])
    private static let sin = regex(#"(?<![0-9.,/\-])[0-9]{3}([\- ])[0-9]{3}\1[0-9]{3}(?![0-9]|[.,/\-][0-9])"#)
    private static let sinLabelled = regex(
        #"(\b(?:SIN|NAS|SOCIAL INSURANCE(?: NUMBER| NO\.?)?|NUM[ÉE]RO D.ASSURANCE SOCIALE)\s*[:#.]?\s*)([0-9]{9})(?![0-9])"#,
        options: [.caseInsensitive])

    private static func regex(_ pattern: String, options: NSRegularExpression.Options = []) -> NSRegularExpression {
        // Kalıplar sabittir; derlenemezse test yakalar.
        try! NSRegularExpression(pattern: pattern, options: options)
    }

    /// Eşleşmeleri `transform`un verdiğiyle değiştirir (nil: dokunma); değiştirilenleri sayar.
    private static func replace(_ text: String, _ regex: NSRegularExpression, count: inout Int,
                                _ transform: (NSTextCheckingResult, NSString) -> String?) -> String {
        let ns = text as NSString
        let matches = regex.matches(in: text, range: NSRange(location: 0, length: ns.length))
        guard !matches.isEmpty else { return text }
        let out = NSMutableString(string: text)
        for match in matches.reversed() {
            guard let replacement = transform(match, ns) else { continue }
            out.replaceCharacters(in: match.range, with: replacement)
            count += 1
        }
        return out as String
    }

    private static func digits(_ text: String) -> [Int] {
        text.unicodeScalars.compactMap { scalar in
            ("0"..."9").contains(scalar) ? Int(scalar.value) - 48 : nil
        }
    }

    // MARK: - Kart

    /// Luhn sağlaması.
    static func luhn(_ digits: [Int]) -> Bool {
        guard !digits.isEmpty else { return false }
        var sum = 0
        for (index, digit) in digits.reversed().enumerated() {
            var value = digit
            if index % 2 == 1 {
                value *= 2
                if value > 9 { value -= 9 }
            }
            sum += value
        }
        return sum % 10 == 0
    }

    /// Kart numarası biçimi: tek grup 13–19 rakam; 4-4-4-(1…4) ve 4-4-4-4-(1…3); Amex 4-6-5; Diners 4-6-4.
    private static func isCardShape(_ lengths: ArraySlice<Int>) -> Bool {
        let total = lengths.reduce(0, +)
        guard (13...19).contains(total) else { return false }
        if lengths.count == 1 { return true }
        let groups = Array(lengths)
        if groups.dropLast().allSatisfy({ $0 == 4 }) { return (1...4).contains(groups.last!) }
        return groups == [4, 6, 5] || groups == [4, 6, 4]
    }

    /// Rakam dizilerinde kart biçimli ve Luhn'dan geçen bölümleri bulur; üst üste binenler tek bölüm olur (fazla
    /// maskelemek eksik maskelemekten iyidir). Her bölüm "•••• " + bölümün son dört rakamı olur.
    private static func maskCards(_ text: String, count: inout Int) -> String {
        let ns = text as NSString
        let runs = digitRun.matches(in: text, range: NSRange(location: 0, length: ns.length))
        guard !runs.isEmpty else { return text }
        let out = NSMutableString(string: text)
        for run in runs.reversed() {
            let runText = ns.substring(with: run.range) as NSString
            // Grupların run içindeki aralıkları.
            var groups: [NSRange] = []
            var start = -1
            for i in 0..<runText.length {
                let c = runText.character(at: i)
                let isDigit = c >= 48 && c <= 57
                if isDigit, start < 0 { start = i }
                if !isDigit, start >= 0 {
                    groups.append(NSRange(location: start, length: i - start))
                    start = -1
                }
            }
            if start >= 0 { groups.append(NSRange(location: start, length: runText.length - start)) }
            let lengths = groups.map(\.length)
            var spans: [ClosedRange<Int>] = []
            for i in groups.indices {
                for j in i..<groups.count where isCardShape(lengths[i...j]) {
                    let digits = groups[i...j].flatMap { Self.digits(runText.substring(with: $0)) }
                    if luhn(digits) { spans.append(i...j) }
                }
            }
            guard !spans.isEmpty else { continue }
            // Üst üste binenleri birleştir.
            var merged: [ClosedRange<Int>] = []
            for span in spans.sorted(by: { $0.lowerBound < $1.lowerBound }) {
                if let last = merged.last, span.lowerBound <= last.upperBound {
                    merged[merged.count - 1] = last.lowerBound...max(last.upperBound, span.upperBound)
                } else {
                    merged.append(span)
                }
            }
            for span in merged.reversed() {
                let first = groups[span.lowerBound], last = groups[span.upperBound]
                let range = NSRange(location: first.location, length: last.location + last.length - first.location)
                let digits = groups[span].map { runText.substring(with: $0) }.joined()
                let replacement = "•••• " + String(digits.suffix(4))
                out.replaceCharacters(in: NSRange(location: run.range.location + range.location, length: range.length),
                                      with: replacement)
                count += 1
            }
        }
        return out as String
    }

    /// Yarı maskeli kart numarası (ayırıcısız 13–19 karakter, en az dört maske karakteri): "•••• 1234".
    private static func maskPartialCard(_ match: NSTextCheckingResult, _ ns: NSString) -> String? {
        let compact = ns.substring(with: match.range).filter { $0 != " " && $0 != "-" }
        let masks = compact.filter { "*•·xX".contains($0) }.count
        guard masks >= 4, (13...19).contains(compact.count) else { return nil }
        return "•••• " + String(compact.suffix(4))
    }

    // MARK: - IBAN

    /// Ülkelere göre IBAN uzunluğu (sağlama okuma hatasıyla bozulsa da maskelemek için).
    private static let ibanLengths: [String: Int] = [
        "TR": 26, "DE": 22, "FR": 27, "GB": 22, "NL": 18, "ES": 24, "IT": 27, "BE": 16, "CH": 21, "AT": 20, "PT": 25,
        "IE": 22, "PL": 28, "SE": 24, "DK": 18, "NO": 15, "FI": 18, "LU": 20, "GR": 27, "CZ": 24, "RO": 24, "HU": 28,
        "SK": 24, "SI": 19, "HR": 21, "BG": 22, "LT": 20, "LV": 21, "EE": 20, "CY": 28, "MT": 31, "IS": 26,
    ]

    private static func maskIBAN(_ match: NSTextCheckingResult, _ ns: NSString) -> String? {
        let compact = ns.substring(with: match.range).replacingOccurrences(of: " ", with: "")
        let country = String(compact.prefix(2))
        guard (15...34).contains(compact.count),
              ibanChecksumValid(compact) || ibanLengths[country] == compact.count else { return nil }
        return country + "•• •••• " + String(compact.suffix(4))
    }

    /// ISO 13616: ilk dört karakter sona, harfler 10…35, mod 97 = 1.
    static func ibanChecksumValid(_ iban: String) -> Bool {
        let rearranged = iban.dropFirst(4) + iban.prefix(4)
        var remainder = 0
        for scalar in rearranged.unicodeScalars {
            let value: Int
            switch scalar {
            case "0"..."9": value = Int(scalar.value) - 48
            case "A"..."Z": value = Int(scalar.value) - 55
            default: return false
            }
            remainder = (value < 10 ? remainder * 10 + value : remainder * 100 + value) % 97
        }
        return remainder == 1
    }

    // MARK: - Kimlik numaraları

    /// TCKN: ilk rakam 0 değil; 10. rakam (tek sıradakilerin toplamı × 7 − çift sıradakilerin toplamı) mod 10, 11. rakam
    /// ilk on rakamın toplamı mod 10.
    static func isTCKN(_ text: String) -> Bool {
        let d = digits(text)
        guard d.count == 11, d[0] != 0 else { return false }
        let odd = d[0] + d[2] + d[4] + d[6] + d[8], even = d[1] + d[3] + d[5] + d[7]
        let tenth = ((odd * 7 - even) % 10 + 10) % 10
        return d[9] == tenth && d[10] == d[0..<10].reduce(0, +) % 10
    }

    /// SSN: alan 000, 666 ya da 900–999 değil; grup 00 değil; sıra 0000 değil.
    private static func maskSSN(_ match: NSTextCheckingResult, _ ns: NSString) -> String? {
        guard let area = Int(ns.substring(with: match.range(at: 1))), let group = Int(ns.substring(with: match.range(at: 3))),
              let serial = Int(ns.substring(with: match.range(at: 4))),
              area != 0, area != 666, area < 900, group != 0, serial != 0 else { return nil }
        return "•••-••-••••"
    }

    /// SIN: 9 rakam, Luhn; 0 ve 8 ile başlamaz.
    static func isSIN(_ digits: [Int]) -> Bool {
        digits.count == 9 && digits[0] != 0 && digits[0] != 8 && luhn(digits)
    }

    // MARK: - Ad

    /// Ad sözcükleri sırayla (ya da soyadı başta), aralarında boşluk ya da virgül; sözcük sınırında. Eşleşme katlanmış
    /// metinde aranır; katlama karakter başına olduğu için konumlar asıl metinle aynıdır.
    private func maskNames(_ text: String, count: inout Int) -> String {
        var characters = Array(text)
        let folded = String(characters.map(Self.fold))
        // Katlama grafemleri birleştirirse konumlar kayar: o zaman dokunma (çok nadir).
        guard folded.count == characters.count else { return text }
        let separator = #"(?:[ \t]*,[ \t]*|[ \t]+)"#
        var alternatives: [String] = []
        for tokens in names {
            let escaped = tokens.map(NSRegularExpression.escapedPattern(for:))
            alternatives.append(escaped.joined(separator: separator))
            // Soyadı başta: "TURŞUCU MEHMET", "Turşucu, Mehmet".
            alternatives.append(([escaped.last!] + escaped.dropLast()).joined(separator: separator))
        }
        let pattern = #"(?<![\p{L}\p{N}])(?:"# + alternatives.joined(separator: "|") + #")(?![\p{L}\p{N}])"#
        guard let regex = try? NSRegularExpression(pattern: pattern) else { return text }
        let matches = regex.matches(in: folded, range: NSRange(folded.startIndex..., in: folded))
        for match in matches.reversed() {
            guard let range = Range(match.range, in: folded) else { continue }
            let lower = folded.distance(from: folded.startIndex, to: range.lowerBound)
            let upper = folded.distance(from: folded.startIndex, to: range.upperBound)
            characters.replaceSubrange(lower..<upper, with: Array("[name]"))
            count += 1
        }
        return String(characters)
    }

    /// Karşılaştırma için katlama: küçük harf, aksansız; Türkçe ı/İ → i. Her karakter tek karaktere katlanır.
    static func fold(_ character: Character) -> Character {
        switch character {
        case "ı", "I", "İ", "i": return "i"
        default: break
        }
        let folded = String(character).folding(options: [.caseInsensitive, .diacriticInsensitive, .widthInsensitive],
                                               locale: Locale(identifier: "en_US_POSIX"))
        return folded.count == 1 ? folded.first! : character
    }

    static func fold(_ text: String) -> String { String(text.map { fold($0) }) }
}
