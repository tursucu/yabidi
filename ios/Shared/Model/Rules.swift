import Foundation

// Ekranlarda tekrar eden kuralların tek kopyası. Saf fonksiyonlar; SwiftUI yok.
// Davranış spec/ klasöründeki fikstürlerle sabitlenir (iOS, Android ve API aynı dosyaları geçer).

// MARK: - Son ödeme

/// Son ödeme rozetinin tonu. Arayüz kendi tonuna çevirir: rozet için nötr / uyarı / negatif,
/// tarih karosu için normal / uyarı / aşım.
enum DueTone: String, CaseIterable, Hashable, Sendable {
    case neutral, warning, negative
}

/// Son ödeme ve yaklaşan ödeme rozetlerinin kuralı. `daysLeft`, bugünden son güne kalan takvim günüdür
/// (İstanbul saatiyle); geçmişse eksidir.
enum DueRule {
    /// Kart ve kredi son ödemesi: 30 gün ve daha yakınsa uyarı.
    static let debtWindow = 30
    /// Tekrarlayan ödeme, taksit ve Özet'teki yaklaşan ödeme: 7 gün ve daha yakınsa uyarı.
    static let soonWindow = 7

    /// Bugünden `date`'e kalan gün: 26 Eyl → 12 Eki = 16, dün = −1.
    static func daysLeft(until date: Date, from today: Date = AppClock.today) -> Int {
        AppClock.daysBetween(today, date)
    }

    /// Geçtiyse `negative`; bugünden `window` güne kadar (ikisi dahil) `warning`; daha uzaksa `neutral`.
    static func tone(daysLeft: Int, window: Int) -> DueTone {
        if daysLeft < 0 { return .negative }
        return daysLeft <= window ? .warning : .neutral
    }

    /// "Gecikti", "Bugün", "Yarın", "16 gün".
    static func text(daysLeft: Int) -> String {
        switch daysLeft {
        case ..<0: "Gecikti"
        case 0: "Bugün"
        case 1: "Yarın"
        default: "\(daysLeft) gün"
        }
    }

    /// Rozet sembolü: geçtiyse "exclamationmark.circle.fill", değilse "calendar".
    static func symbol(daysLeft: Int) -> String {
        daysLeft < 0 ? "exclamationmark.circle.fill" : "calendar"
    }
}

// MARK: - Bütçe durumu

extension BudgetState {
    /// Uyarı eşiği: harcama limitin %80'ine ulaşınca.
    static let warningPercent: Decimal = 80

    /// Kategori bütçesinin durumu. Sırayla: sabit gider (kira) dolduysa `done`; limit aşıldıysa `over`;
    /// limitin %80'i ve üstüyse `warning`; yoksa `normal`. Limit 0 ya da eksiyse oran yoktur (`normal`).
    /// Karşılaştırmalar Decimal ile yapılır, kuruşta tam sonuç verir.
    static func classify(spent: Decimal, limit: Decimal, isFixed: Bool) -> BudgetState {
        if isFixed && spent >= limit { return .done }
        guard limit > 0 else { return .normal }
        if spent > limit { return .over }
        if spent * 100 >= limit * warningPercent { return .warning }
        return .normal
    }

    /// Yalnızca oran bilinirken (toplam bütçe halkası, widget): 1'in üstü `over`, 0,8 ve üstü `warning`.
    static func classify(progress: Double) -> BudgetState {
        if progress > 1 { return .over }
        if progress >= (warningPercent / 100).doubleValue { return .warning }
        return .normal
    }
}

// MARK: - Tutar girişi

/// Kullanıcının yazdığı ya da yapıştırdığı tutarı çözer. Türkçe önce: "," ondalık, "." binlik;
/// yalnızca açıkça başka türlü okunabiliyorsa ("8742.30", "1,250.50") İngilizce biçim kabul edilir.
enum AmountParser {
    /// Çözülen tutarın en çok tam sayı basamağı.
    static let maxIntegerDigits = 15
    /// Yazarken tam sayı kısmı bu kadar basamakla sınırlanır.
    static let typingIntegerDigits = 9

    private static let currencyTokens = ["TRY", "USD", "EUR", "GBP", "TL", "₺", "$", "€", "£"]

    /// "8.742,30", "8742,30", "8742.30", "40.000" (40000), "1,250.50", "₺ 1.250", "1.250 TL", "−642,50" → Decimal.
    ///
    /// - Para simgeleri ve kodları (₺ $ € £, TL TRY USD EUR GBP; harf büyüklüğü fark etmez) ve tüm boşluklar atılır.
    /// - Başta "+", "-" ya da gerçek eksi (U+2212) olabilir; eksi korunur, aralık denetimi alanın işidir.
    /// - "." ve "," birlikteyse sonda olan ondalıktır, diğeri binlik: "1.250,50" = "1,250.50" = 1250,50.
    /// - Yalnızca "," varsa: tek "," ondalıktır ("12,5", "1,250" = 1,25); birden çoksa binliktir ("1,250,000").
    /// - Yalnızca "." varsa: birden çoksa binliktir; tek "." geçerli bir binlik gruplama oluşturuyorsa
    ///   (ilk grup 1–3 hane ve 0 ile başlamaz, ardından tam 3 hane) binliktir ("40.000"), değilse ondalıktır ("8742.30", "0.500").
    /// - Binlik gruplar 3 hanedir; bozuk gruplama ("1.2.3", "1.25,50") geçersizdir.
    /// - Ondalık kısım en çok 2 haneli; fazlası yalnızca sıfırsa kabul edilir ("0,500" = 0,5, "1,255" geçersiz).
    /// - Yazarken kalan ayırıcı sorun değildir: "12," = 12, ",5" = 0,5.
    /// Boş ya da geçersizse nil.
    static func parse(_ text: String) -> Decimal? {
        var s = text.filter { !$0.isWhitespace }
        for token in currencyTokens {
            s = s.replacingOccurrences(of: token, with: "", options: .caseInsensitive)
        }
        var negative = false
        if let first = s.first, "+-\u{2212}".contains(first) {
            negative = first != "+"
            s.removeFirst()
        }
        guard !s.isEmpty, s.allSatisfy({ $0.isASCII && ($0.isNumber || $0 == "." || $0 == ",") }) else { return nil }

        let dots = s.filter { $0 == "." }.count
        let commas = s.filter { $0 == "," }.count
        var integer: String
        var fraction = ""
        if dots > 0 && commas > 0 {
            let decimalMark: Character = s.lastIndex(of: ",")! > s.lastIndex(of: ".")! ? "," : "."
            let groupMark: Character = decimalMark == "," ? "." : ","
            let parts = s.split(separator: decimalMark, omittingEmptySubsequences: false)
            guard parts.count == 2, !parts[1].contains(groupMark), let grouped = ungroup(String(parts[0]), by: groupMark)
            else { return nil }
            integer = grouped
            fraction = String(parts[1])
        } else if commas > 0 {
            if commas == 1 {
                let parts = s.split(separator: ",", omittingEmptySubsequences: false)
                integer = String(parts[0])
                fraction = String(parts[1])
            } else {
                guard let grouped = ungroup(s, by: ",") else { return nil }
                integer = grouped
            }
        } else if dots > 1 {
            guard let grouped = ungroup(s, by: ".") else { return nil }
            integer = grouped
        } else if dots == 1 {
            if let grouped = ungroup(s, by: ".") {
                integer = grouped
            } else {
                let parts = s.split(separator: ".", omittingEmptySubsequences: false)
                integer = String(parts[0])
                fraction = String(parts[1])
            }
        } else {
            integer = s
        }

        guard !(integer.isEmpty && fraction.isEmpty) else { return nil }
        while fraction.count > 2 && fraction.hasSuffix("0") { fraction.removeLast() }
        guard fraction.count <= 2 else { return nil }
        while integer.count > 1 && integer.hasPrefix("0") { integer.removeFirst() }
        guard integer.count <= maxIntegerDigits else { return nil }

        let plain = (integer.isEmpty ? "0" : integer) + (fraction.isEmpty ? "" : "." + fraction)
        guard let value = Decimal(string: plain, locale: Locale(identifier: "en_US_POSIX")) else { return nil }
        return negative && value != 0 ? -value : value
    }

    /// Binlik gruplamayı kaldırır: "1.250.000" → "1250000". İlk grup 1–3 hane (0 ile başlamaz), diğerleri tam 3 hane
    /// olmalı; ayırıcı yoksa metin aynen döner. Geçersizse nil.
    private static func ungroup(_ text: String, by mark: Character) -> String? {
        let groups = text.split(separator: mark, omittingEmptySubsequences: false)
        guard groups.count > 1 else { return text }
        guard let first = groups.first, (1...3).contains(first.count), !first.hasPrefix("0"),
              groups.dropFirst().allSatisfy({ $0.count == 3 }) else { return nil }
        return groups.joined()
    }

    /// Yazarken alanı Türkçe gruplamaya çevirir: binlik ".", ondalık ","; en çok 2 kuruş hanesi ve
    /// `typingIntegerDigits` tam basamak. Nokta ondalık tuşu olan klavyede sona yazılan "." virgül sayılır.
    /// Birden çok karakter birden eklenince (yapıştırma) virgülsüz, tek noktalı ve noktadan sonra 1–2 haneli metinde
    /// nokta ondalıktır. "1250" → "1.250", "12." (önceki "12") → "12,", ",5" → "0,5", "0012" → "12",
    /// yapıştırılan "8742.30" → "8.742,30".
    static func normalizeTyping(_ new: String, previous: String) -> String {
        var s = new
        if s.count == previous.count + 1, s.hasSuffix("."), s.hasPrefix(previous), !previous.contains(",") {
            s = String(s.dropLast()) + ","
        }
        s = s.filter { $0.isASCII && ($0.isNumber || $0 == "," || $0 == ".") }
        // Tek tuş ve silme eski kuralla kalır ("1.250"den 0 silinince "125").
        if insertedCount(new, previous: previous) >= 2, !s.contains(","), s.filter({ $0 == "." }).count == 1,
           let dot = s.firstIndex(of: "."), (1...2).contains(s.distance(from: dot, to: s.endIndex) - 1) {
            s.replaceSubrange(dot...dot, with: ",")
        }
        var integer: String
        var fraction: String?
        if let comma = s.firstIndex(of: ",") {
            integer = String(s[..<comma]).replacingOccurrences(of: ".", with: "")
            fraction = String(String(s[s.index(after: comma)...]).filter(\.isNumber).prefix(2))
        } else {
            integer = s.replacingOccurrences(of: ".", with: "")
        }
        while integer.count > 1 && integer.hasPrefix("0") { integer.removeFirst() }
        if integer.isEmpty && fraction != nil { integer = "0" }
        integer = String(integer.prefix(typingIntegerDigits))
        let grouped = group(integer)
        if let fraction { return grouped + "," + fraction }
        return grouped
    }

    /// Önceki metne göre eklenen karakter sayısı (ortak baş ve son atılınca kalan yeni kısım).
    private static func insertedCount(_ new: String, previous: String) -> Int {
        let old = Array(previous), updated = Array(new)
        var head = 0
        while head < old.count, head < updated.count, old[head] == updated[head] { head += 1 }
        var tail = 0
        while tail < old.count - head, tail < updated.count - head, old[old.count - 1 - tail] == updated[updated.count - 1 - tail] {
            tail += 1
        }
        return updated.count - head - tail
    }

    private static func group(_ digits: String) -> String {
        guard digits.count > 3 else { return digits }
        var out = ""
        for (i, c) in digits.enumerated() {
            if i > 0 && (digits.count - i) % 3 == 0 { out.append(".") }
            out.append(c)
        }
        return out
    }
}

// MARK: - Türkçe ekler

/// Türkçe hâl ve iyelik ekleri (büyük ünlü uyumu, ünsüz benzeşmesi). Ek, son kelimenin okunuşuna göre seçilir;
/// sayılar okunuşlarının son kelimesine göre ("2027" → yedi, "%82" → iki, "1.250" → elli, "2,5" → beş),
/// ay kısaltmaları tam adına göre ("Kas" → Kasım, TDK: kısaltmaya gelen ek okunuşa uyar, "km’ye" gibi).
/// Özel ad ve sayılara kesme işaretiyle (’, U+2019) bağlanır. `…Suffix` fonksiyonları yalnızca eki döner.
enum TurkishSuffix {
    static let apostrophe = "’"

    private static let locale = Locale(identifier: "tr_TR")
    private static let frontVowels: Set<Character> = ["e", "i", "ö", "ü"]
    private static let backVowels: Set<Character> = ["a", "ı", "o", "u"]
    /// Sert ünsüzler ("fıstıkçı şahap"): ardından gelen d → t.
    private static let hardConsonants: Set<Character> = ["ç", "f", "h", "k", "p", "s", "ş", "t"]
    /// Fmt.monthShort kısaltmaları ve okunuşları.
    private static let monthAbbreviations: [String: String] = [
        "oca": "ocak", "şub": "şubat", "mar": "mart", "nis": "nisan", "may": "mayıs", "haz": "haziran",
        "tem": "temmuz", "ağu": "ağustos", "eyl": "eylül", "eki": "ekim", "kas": "kasım", "ara": "aralık",
    ]

    // MARK: Hâl ekleri

    /// Bulunma: "Eylül’de", "Mayıs’ta", "12 Eki’de", "Kas’da", "Mayıs 2027’de", "%82’de", "%85’te".
    static func locative(_ text: String) -> String { text + apostrophe + locativeSuffix(text) }

    /// "de", "da", "te", "ta"
    static func locativeSuffix(_ text: String) -> String {
        let word = spokenTail(text)
        return (endsHard(word) ? "t" : "d") + (isFront(word) ? "e" : "a")
    }

    /// Ayrılma: "Ağustos’tan", "Ekim’den", "%12’den".
    static func ablative(_ text: String) -> String { text + apostrophe + ablativeSuffix(text) }

    /// "den", "dan", "ten", "tan"
    static func ablativeSuffix(_ text: String) -> String { locativeSuffix(text) + "n" }

    /// Yönelme: "Ablam’a", "Ayşe’ye", "Mehmet’e", "5’e".
    static func dative(_ text: String) -> String { text + apostrophe + dativeSuffix(text) }

    /// "a", "e", "ya", "ye"
    static func dativeSuffix(_ text: String) -> String {
        let word = spokenTail(text)
        return (endsWithVowel(word) ? "y" : "") + (isFront(word) ? "e" : "a")
    }

    /// Bulunma + "ki": "Market’teki", "Kira’daki", "Eczane’deki".
    static func locativeKi(_ text: String) -> String { locative(text) + "ki" }

    // MARK: İyelik

    /// Sayıya 3. tekil iyelik eki: "1’i", "2’si", "3’ü", "6’sı", "9’u", "30’u", "40’ı", "100’ü", "1.000’i".
    static func possessive(_ number: Int) -> String {
        Fmt.number(Decimal(number), fraction: 0) + apostrophe + possessiveSuffix(number)
    }

    /// Metne 3. tekil iyelik eki: "%82’si", "%35’i", "Ayşe’si".
    static func possessive(_ text: String) -> String { text + apostrophe + possessiveSuffix(text) }

    /// "i", "ı", "u", "ü", "si", "sı", "su", "sü"
    static func possessiveSuffix(_ number: Int) -> String { possessiveSuffix(word: numberWord(number)) }

    static func possessiveSuffix(_ text: String) -> String { possessiveSuffix(word: spokenTail(text)) }

    private static func possessiveSuffix(word: String) -> String {
        (endsWithVowel(word) ? "s" : "") + fourWayVowel(word)
    }

    // MARK: Diğer

    /// Cins isim gibi yazılan hesap adının ayrılma hâli, kesmesiz: "Maaş hesabından", "Cüzdandan", "Nakitten".
    /// Son kelime sayıysa kesmeyle: "Kart 4821’den".
    static func ablativeNoun(_ name: String) -> String {
        let word = spokenTail(name)
        let vowel = isFront(word) ? "e" : "a"
        let consonant = endsHard(word) ? "t" : "d"
        if numericReading(lastToken(name)) != nil { return name + apostrophe + consonant + vowel + "n" }
        // "Maaş hesabı" gibi iyelikli tamlama: araya "n" girer.
        let compound = name.split(whereSeparator: \.isWhitespace).count > 1 && ["ı", "i", "u", "ü"].contains(word.last ?? " ")
        if compound { return name + "nd" + vowel + "n" }
        return name + consonant + vowel + "n"
    }

    /// Ayrı yazılan "de/da" bağlacı: "Yeme-içme de", "Ulaşım da".
    static func conjunction(after word: String) -> String { isFront(spokenTail(word)) ? "de" : "da" }

    // MARK: Okunuş

    /// Ekin bakacağı kelime (küçük harf): metnin son kelimesi; sayıysa okunuşunun son kelimesi, ay kısaltmasıysa ayın adı.
    static func spokenTail(_ text: String) -> String {
        let token = lastToken(text)
        if let number = numericReading(token) { return numberWord(number) }
        let word = token.lowercased(with: locale)
        return monthAbbreviations[word] ?? word
    }

    /// Sayının okunuşundaki son kelime: 7 → "yedi", 30 → "otuz", 200 → "yüz", 2000 → "bin", 0 → "sıfır".
    static func numberWord(_ number: Int) -> String {
        let ones = ["", "bir", "iki", "üç", "dört", "beş", "altı", "yedi", "sekiz", "dokuz"]
        let tens = ["", "on", "yirmi", "otuz", "kırk", "elli", "altmış", "yetmiş", "seksen", "doksan"]
        let n = number.magnitude
        if n == 0 { return "sıfır" }
        if n % 10 != 0 { return ones[Int(n % 10)] }
        if n % 100 != 0 { return tens[Int(n / 10 % 10)] }
        if n % 1_000 != 0 { return "yüz" }
        if n % 1_000_000 != 0 { return "bin" }
        if n % 1_000_000_000 != 0 { return "milyon" }
        return "milyar"
    }

    private static func lastToken(_ text: String) -> String {
        let trimmed = text.trimmingCharacters(in: .whitespacesAndNewlines)
        return trimmed.split(whereSeparator: \.isWhitespace).last.map(String.init) ?? trimmed
    }

    /// Sayı gibi okunan kelimenin okunacak kısmı: "%82" → 82, "1.250" → 1250, "2,5" → 5 (ondalık okunur), "12," → 12.
    private static func numericReading(_ token: String) -> Int? {
        var body = Substring(token)
        while let first = body.first, "%+-\u{2212}".contains(first) { body = body.dropFirst() }
        while let last = body.last, last == "%" { body = body.dropLast() }
        guard let first = body.first, first.isASCII, first.isNumber,
              body.allSatisfy({ $0.isASCII && ($0.isNumber || $0 == "." || $0 == ",") }) else { return nil }
        var digits = String(body)
        if let comma = body.lastIndex(of: ",") {
            let fraction = body[body.index(after: comma)...].filter(\.isNumber)
            digits = fraction.isEmpty ? String(body[..<comma]) : String(fraction)
        }
        digits = String(digits.filter(\.isNumber).suffix(18))
        return Int(digits)
    }

    private static func lastVowel(_ word: String) -> Character? {
        word.last { frontVowels.contains($0) || backVowels.contains($0) }
    }

    /// Son ünlü ince mi? Ünlüsüz kelimede (ör. "TL") ince sayılır.
    private static func isFront(_ word: String) -> Bool {
        lastVowel(word).map { frontVowels.contains($0) } ?? true
    }

    private static func endsWithVowel(_ word: String) -> Bool {
        word.last { $0.isLetter }.map { frontVowels.contains($0) || backVowels.contains($0) } ?? false
    }

    private static func endsHard(_ word: String) -> Bool {
        word.last { $0.isLetter }.map { hardConsonants.contains($0) } ?? false
    }

    /// Dörtlü ünlü uyumu: a/ı → ı, e/i → i, o/u → u, ö/ü → ü.
    private static func fourWayVowel(_ word: String) -> String {
        switch lastVowel(word) {
        case "a", "ı": "ı"
        case "o", "u": "u"
        case "ö", "ü": "ü"
        default: "i"
        }
    }
}

// MARK: - Grafik ekseni

/// Swift Charts eksenleri için adım ve etiket.
enum ChartAxis {
    /// Adım çarpanları (10'un kuvvetiyle). Uygun olan en küçüğü seçilir.
    static let stepMultipliers: [Double] = [1, 1.5, 2, 2.5, 3, 5, 7.5, 10]

    /// `raw` değerine eşit ya da ondan büyük en küçük yuvarlak adım: 7.500 → 7.500, 11.700 → 15.000, 2.959 → 3.000.
    /// Aralığı kaç parçaya böleceğine çağıran karar verir (ör. `niceStep(enBüyük / 2)`). 0, eksi ya da sonsuzda 1.
    static func niceStep(_ raw: Double, multipliers: [Double] = stepMultipliers) -> Double {
        guard raw.isFinite, raw > 0 else { return 1 }
        var exponent = Int(floor(log10(raw)))
        if raw / pow(10, Double(exponent)) >= 10 { exponent += 1 } // log10 yuvarlama payı
        if raw / pow(10, Double(exponent)) < 1 { exponent -= 1 }
        let f = raw / pow(10, Double(exponent))
        let multiplier = multipliers.sorted().first { f <= $0 * (1 + 1e-9) } ?? 10
        // Ondalık metinden kurulur: 3 × 10⁻¹ = 0,3 (0,30000000000000004 değil).
        return Double("\(multiplier)e\(exponent)") ?? multiplier * pow(10, Double(exponent))
    }

    /// Eksen etiketi: "0", "500 ₺", "15 bin ₺", "7,5 bin ₺", "1,2 mn ₺", "−15 bin ₺".
    /// Bin ve milyon en çok 1 ondalıkla yazılır (yarım yukarı yuvarlanır; ",0" yazılmaz). Yuvarlama bir üst birime
    /// taşırsa o birim kullanılır (999.960 → "1 mn ₺"). Sayı, birim ve simge arasında bölünmez boşluk (U+00A0) var.
    static func money(_ value: Double, currency: String = "TRY") -> String {
        guard value.isFinite, value != 0 else { return "0" }
        let symbol = Fmt.nbsp + Fmt.symbol(for: currency)
        let sign = value < 0 ? Fmt.minus : ""
        // Double'ın kısa ondalık yazımından (1150.0) kurulur; üslü yazımda (1e+16) doğrudan çevrilir.
        let text = String(value.magnitude)
        let amount = text.contains("e") ? Decimal(value.magnitude)
            : Decimal(string: text, locale: Locale(identifier: "en_US_POSIX")) ?? Decimal(value.magnitude)
        let thousands = (amount / 1_000).rounded(1)
        let millions = (amount / 1_000_000).rounded(1)
        func short(_ x: Decimal) -> String { Fmt.number(x, fraction: x.rounded(0) == x ? 0 : 1) }
        if amount >= 1_000_000 || thousands >= 1_000 { return sign + short(millions) + Fmt.nbsp + "mn" + symbol }
        if amount >= 1_000 || amount.rounded(0) >= 1_000 { return sign + short(thousands) + Fmt.nbsp + "bin" + symbol }
        return sign + Fmt.number(amount.rounded(0), fraction: 0) + symbol
    }
}
