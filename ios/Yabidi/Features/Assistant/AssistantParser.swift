import Foundation

// MARK: - Niyet

/// Yazılan cümleden çıkarılan hareket.
struct AsstParsedItem: Hashable {
    var title: String
    var amount: Decimal
    var kind: TransactionKind
    var category: Category
}

enum AsstAccountHint { case card, cash, bank, loan }

enum AsstIntent {
    /// "dün markete 450 TL, taksiye 180 TL verdim", "kahve 85 lira ekle"
    case expenses([AsstParsedItem], dayOffset: Int, hint: AsstAccountHint?)
    /// "Borçlarıma 1.000 ₺ fazla ayırsam?"
    case simulation(Decimal)
    /// "Kart borcuma 2.000 TL ödedim"
    case debtPayment(AsstAccountHint?)
    /// "Market bütçemi 5.000 TL yap"
    case budgetSet(Category, Decimal)
    /// "Tatil hedefime 1.000 TL ekle" (katlanmış metinle; hedef adı modelde eşlenir)
    case goalDeposit(Decimal, text: String)
    case summary, debts, budget, goals, portfolio
    /// Yatırım tavsiyesi, kredi başvurusu gibi yapılamayan istekler.
    case limit(AsstLimit.Topic)
    case receiptHelp, statementHelp, addHelp
    case greeting, thanks
    case unknown
}

/// Senaryolu asistanın Türkçe cümle çözümleyicisi (ağsız, kural tabanlı).
enum AsstParser {
    private static let locale = Locale(identifier: "tr_TR")

    static func intent(for text: String) -> AsstIntent {
        let lower = normalize(text)
        let folded = fold(lower)
        let words = tokens(lower).map(\.folded)
        let amounts = preferringCurrency(amountMatches(in: lower))
        func has(_ s: String) -> Bool { folded.contains(s) }
        func word(_ prefix: String) -> Bool { words.contains { $0.hasPrefix(prefix) } }

        // 1) Yapılamayanlar: yatırım tavsiyesi, hisse, kredi başvurusu.
        if let topic = limitTopic(folded: folded, words: words) { return .limit(topic) }

        // 2) Tutar içeren mesajlar.
        if let first = amounts.first {
            let debtWord = word("borc")
            let paid = ["odedim", "yatirdim", "kapattim"].contains(where: has)
            if debtWord && paid && !has("fazla") { return .debtPayment(hint(words: words)) }
            if has("fazla") && (debtWord || word("kredi") || has("ayir") || has("odesem") || has("odersem")) { return .simulation(first.amount) }
            if debtWord { return .simulation(first.amount) }
            if word("butce"), let category = keywordMatch(in: tokens(lower))?.category, category != .income {
                return .budgetSet(category, first.amount)
            }
            if word("hedef") { return .goalDeposit(first.amount, text: folded) }
            let parsed = items(in: lower, matches: amounts)
            if !parsed.isEmpty { return .expenses(parsed, dayOffset: dayOffset(words: words), hint: hint(words: words)) }
        }

        // 3) Tutarsız sorular.
        if word("borc") { return .debts }
        if has("nereye harca") || has("ne kadar harca") || word("harcamalarim") || word("ozet") || word("rapor")
            || (has("bu ay") && has("harca")) { return .summary }
        if word("butce") { return .budget }
        if word("portfoy") || word("varlik") || has("yatirim hesab") || word("yatirimlarim") { return .portfolio }
        if word("hedef") || word("birikim") { return .goals }
        if word("fis") { return .receiptHelp }
        if word("ekstre") { return .statementHelp }
        if word("tesekkur") || has("sag ol") || word("sagol") || word("eyvallah") || word("mersi") { return .thanks }
        if word("merhaba") || word("selam") || word("gunaydin") || has("iyi aksam") || has("ne yapabilirsin") || word("yardim") {
            return .greeting
        }
        if word("ekle") || word("harcama") || word("gider") { return .addHelp }
        return .unknown
    }

    // MARK: Sınır

    private static func limitTopic(folded: String, words: [String]) -> AsstLimit.Topic? {
        if words.contains(where: { $0.hasPrefix("hisse") && !$0.hasPrefix("hissed") && !$0.hasPrefix("hisset") }) { return .stock }
        let loan = ["kredi cek", "kredi basvur", "kredi al", "kredi kullan", "kredi ciks", "kredi mi cek", "kredi cekmeli"]
        if loan.contains(where: folded.contains) { return .loan }
        let invest = ["borsa", "kripto", "bitcoin", "ethereum", "altin al", "gram altin", "altina yatir", "altin mi",
                      "altin yatir", "doviz al", "dolar al", "euro al", "avro al", "doviz mi", "dolar mi", "yatirim tavsiye",
                      "yatirim yap", "nereye yatir", "neye yatir", "hangi fon", "fon al", "yatirim oner", "yatirim fikri"]
        if invest.contains(where: folded.contains) { return .investment }
        return nil
    }

    // MARK: Tutar

    struct AmountMatch {
        let range: NSRange
        let amount: Decimal
        /// Yanında "TL", "lira" ya da "₺" var.
        let hasCurrency: Bool
    }

    /// Para birimi yazılmış tutar varsa yalnızca onları kullanır ("3 kahve 255 TL" → 255).
    private static func preferringCurrency(_ matches: [AmountMatch]) -> [AmountMatch] {
        matches.contains(where: \.hasCurrency) ? matches.filter(\.hasCurrency) : matches
    }

    private static let amountRegex: NSRegularExpression? = try? NSRegularExpression(
        pattern: #"(?<![\p{L}\d.,:/%])(\d(?:[\d.,]*\d)?)(?:\s*(bin)(?!\p{L}))?(?![\d:/])"#)

    /// Birim alan sayılar tutar değildir ("6 taksit", "3 ay").
    private static let unitWords: Set<String> = ["taksit", "taksitle", "ay", "aylik", "gun", "gunluk", "hafta", "yil", "kisi",
                                                 "adet", "kg", "gr", "gram", "litre", "lt", "saat", "dakika", "sayfa", "kalem"]

    static func amountMatches(in text: String) -> [AmountMatch] {
        guard let regex = amountRegex else { return [] }
        let ns = text as NSString
        return regex.matches(in: text, range: NSRange(location: 0, length: ns.length)).compactMap { m in
            guard var value = decimal(from: ns.substring(with: m.range(at: 1))) else { return nil }
            if m.range(at: 2).location != NSNotFound { value *= 1_000 }
            guard value > 0, value < 100_000_000 else { return nil }
            let rest = ns.substring(from: m.range.location + m.range.length)
            let next = tokens(rest).first?.folded
            if let next, unitWords.contains(next) { return nil }
            let before = ns.substring(to: m.range.location).trimmingCharacters(in: .whitespaces)
            let trimmedRest = rest.trimmingCharacters(in: .whitespaces)
            let currencyWord = next.map { ["tl", "lira", "liralik", "try", "tlye", "liraya", "tllik"].contains($0) } ?? false
            let hasCurrency = trimmedRest.hasPrefix("₺") || before.hasSuffix("₺") || (currencyWord && !trimmedRest.hasPrefix(","))
            return AmountMatch(range: m.range, amount: value, hasCurrency: hasCurrency)
        }
    }

    /// "450", "1.250,50", "1,250.50", "12,5", "1.000" → Decimal.
    static func decimal(from raw: String) -> Decimal? {
        var s = raw
        let dots = s.filter { $0 == "." }.count
        let commas = s.filter { $0 == "," }.count
        if dots > 0 && commas > 0 {
            if let lastComma = s.lastIndex(of: ","), let lastDot = s.lastIndex(of: "."), lastComma > lastDot {
                s = s.replacingOccurrences(of: ".", with: "").replacingOccurrences(of: ",", with: ".")
            } else {
                s = s.replacingOccurrences(of: ",", with: "")
            }
        } else if dots > 0 || commas > 0 {
            let separator: Character = dots > 0 ? "." : ","
            let groups = s.split(separator: separator, omittingEmptySubsequences: false)
            let grouped = groups.count > 2 || groups.last?.count == 3
            if grouped {
                guard groups.dropFirst().allSatisfy({ $0.count == 3 }) else { return nil }
                s = groups.joined()
            } else {
                s = s.replacingOccurrences(of: String(separator), with: ".")
            }
        }
        return Decimal(string: s, locale: Locale(identifier: "en_US_POSIX"))
    }

    // MARK: Harcama kalemleri

    /// Tutarları sırayla açıklamalarıyla eşler. Açıklama tutardan önceyse ("markete 450") her kalem kendinden önceki
    /// parçayı, sonraysa ("450 lira market") kendinden sonraki parçayı alır.
    private static func items(in lower: String, matches: [AmountMatch]) -> [AsstParsedItem] {
        let ns = lower as NSString
        func segment(_ from: Int, _ to: Int) -> String {
            guard to > from else { return "" }
            return ns.substring(with: NSRange(location: from, length: to - from))
        }
        let firstBefore = descriptor(segment(0, matches[0].range.location))
        let descriptionFirst = !firstBefore.isEmpty
        let dativeVerb = ["verdim", "odedim", "harcadim", "gitti", "yatirdim"].contains { fold(lower).contains($0) }
        let isIncomeSentence = ["yatti", "geldi", "kazandim"].contains { fold(lower).contains($0) }

        var result: [AsstParsedItem] = []
        for (i, match) in matches.enumerated() {
            let words: [AsstToken]
            if descriptionFirst {
                let start = i == 0 ? 0 : matches[i - 1].range.location + matches[i - 1].range.length
                words = descriptor(segment(start, match.range.location))
            } else {
                let start = match.range.location + match.range.length
                let end = i + 1 < matches.count ? matches[i + 1].range.location : ns.length
                words = descriptor(segment(start, end))
            }
            if let keyword = keywordMatch(in: words) {
                let kind: TransactionKind = keyword.category == .income ? .income : .expense
                result.append(AsstParsedItem(title: keyword.title, amount: match.amount, kind: kind, category: keyword.category))
            } else {
                let fallback = isIncomeSentence ? String(localized: "Gelir") : String(localized: "Harcama")
                let title = phraseTitle(words, stripDative: dativeVerb) ?? fallback
                result.append(AsstParsedItem(title: title, amount: match.amount, kind: isIncomeSentence ? .income : .expense,
                                             category: isIncomeSentence ? .income : .other))
            }
        }
        return result
    }

    private static func dayOffset(words: [String]) -> Int {
        if words.contains("dun") { return -1 }
        if words.contains(where: { $0 == "onceki" || $0 == "evvelsi" || $0 == "evvelki" }) { return -2 }
        return 0
    }

    private static func hint(words: [String]) -> AsstAccountHint? {
        if words.contains(where: { $0.hasPrefix("kart") }) { return .card }
        if words.contains(where: { $0.hasPrefix("nakit") }) { return .cash }
        if words.contains(where: { ["havale", "eft", "hesaptan", "hesabimdan", "bankadan"].contains($0) }) { return .bank }
        if words.contains(where: { $0.hasPrefix("kredi") }) { return .loan }
        return nil
    }

    // MARK: Kategori sözlüğü

    private struct Keyword {
        let prefix: String
        let title: String
        let category: Category
        var exclude: [String] = []
    }

    /// Katlanmış (ASCII) önek → başlık ve kategori. Sıra önemlidir; ilk eşleşen kazanır.
    private static let keywords: [Keyword] = [
        // Gelir
        Keyword(prefix: "maas", title: "Maaş", category: .income),
        Keyword(prefix: "iade", title: "İade", category: .income),
        Keyword(prefix: "ikramiye", title: "İkramiye", category: .income),
        Keyword(prefix: "burs", title: "Burs", category: .income, exclude: ["bursa"]),
        // Market
        Keyword(prefix: "market", title: "Market", category: .market),
        Keyword(prefix: "migros", title: "Migros", category: .market),
        Keyword(prefix: "carrefour", title: "Carrefour", category: .market),
        Keyword(prefix: "manav", title: "Manav", category: .market),
        Keyword(prefix: "firin", title: "Fırın", category: .market),
        Keyword(prefix: "kasap", title: "Kasap", category: .market),
        Keyword(prefix: "bakkal", title: "Bakkal", category: .market),
        // Yeme-içme
        Keyword(prefix: "kahve", title: "Kahve", category: .food),
        Keyword(prefix: "starbucks", title: "Kahve", category: .food),
        Keyword(prefix: "yemek", title: "Yemek", category: .food),
        Keyword(prefix: "yemeg", title: "Yemek", category: .food),
        Keyword(prefix: "restoran", title: "Restoran", category: .food),
        Keyword(prefix: "lokanta", title: "Lokanta", category: .food),
        Keyword(prefix: "kafe", title: "Kafe", category: .food, exclude: ["kafes"]),
        Keyword(prefix: "cafe", title: "Kafe", category: .food),
        Keyword(prefix: "pastane", title: "Pastane", category: .food),
        Keyword(prefix: "pizza", title: "Pizza", category: .food),
        Keyword(prefix: "doner", title: "Döner", category: .food),
        Keyword(prefix: "burger", title: "Burger", category: .food),
        Keyword(prefix: "hamburger", title: "Hamburger", category: .food),
        Keyword(prefix: "kebap", title: "Kebap", category: .food),
        Keyword(prefix: "simit", title: "Simit", category: .food),
        // Ulaşım
        Keyword(prefix: "taksi", title: "Taksi", category: .transport, exclude: ["taksit"]),
        Keyword(prefix: "benzin", title: "Benzin", category: .transport),
        Keyword(prefix: "mazot", title: "Mazot", category: .transport),
        Keyword(prefix: "akaryakit", title: "Akaryakıt", category: .transport),
        Keyword(prefix: "istanbulkart", title: "İstanbulkart", category: .transport),
        Keyword(prefix: "otobus", title: "Otobüs", category: .transport),
        Keyword(prefix: "metro", title: "Metro", category: .transport),
        Keyword(prefix: "dolmus", title: "Dolmuş", category: .transport),
        Keyword(prefix: "otopark", title: "Otopark", category: .transport),
        Keyword(prefix: "vapur", title: "Vapur", category: .transport),
        // Ev ve kira
        Keyword(prefix: "kira", title: "Kira", category: .home, exclude: ["kiraz"]),
        Keyword(prefix: "aidat", title: "Aidat", category: .home),
        // Faturalar
        Keyword(prefix: "elektrik", title: "Elektrik faturası", category: .bills),
        Keyword(prefix: "dogalgaz", title: "Doğalgaz faturası", category: .bills),
        Keyword(prefix: "internet", title: "İnternet", category: .bills),
        Keyword(prefix: "telefon", title: "Telefon", category: .bills),
        Keyword(prefix: "fatura", title: "Fatura", category: .bills),
        // Sağlık
        Keyword(prefix: "eczane", title: "Eczane", category: .health),
        Keyword(prefix: "ilac", title: "İlaç", category: .health),
        Keyword(prefix: "doktor", title: "Doktor", category: .health),
        Keyword(prefix: "hastane", title: "Hastane", category: .health),
        Keyword(prefix: "vitamin", title: "Vitamin", category: .health),
        // Eğlence
        Keyword(prefix: "sinema", title: "Sinema", category: .entertainment),
        Keyword(prefix: "konser", title: "Konser", category: .entertainment),
        Keyword(prefix: "tiyatro", title: "Tiyatro", category: .entertainment),
        Keyword(prefix: "netflix", title: "Netflix", category: .entertainment),
        Keyword(prefix: "spotify", title: "Spotify", category: .entertainment),
        // Alışveriş
        Keyword(prefix: "giyim", title: "Giyim", category: .shopping),
        Keyword(prefix: "kiyafet", title: "Kıyafet", category: .shopping),
        Keyword(prefix: "ayakkabi", title: "Ayakkabı", category: .shopping),
        Keyword(prefix: "alisveris", title: "Alışveriş", category: .shopping),
        // Eğitim
        Keyword(prefix: "kitap", title: "Kitap", category: .education),
        Keyword(prefix: "kurs", title: "Kurs", category: .education),
    ]

    /// Katlanmadan (Türkçe harfleriyle) birebir eşleşen kısa kelimeler ("şu" ≠ "su").
    private static let exactWords: [String: (title: String, category: Category)] = [
        "su": ("Su faturası", .bills), "suya": ("Su faturası", .bills), "suyu": ("Su faturası", .bills),
        "çay": ("Çay", .food), "şok": ("Şok", .market), "bim": ("BİM", .market),
    ]

    private static func keywordMatch(in words: [AsstToken]) -> (title: String, category: Category)? {
        for word in words {
            if let exact = exactWords[word.original] { return exact }
            for k in keywords {
                let hit = word.folded.hasPrefix(k.prefix) || (k.prefix.count >= 6 && word.folded.contains(k.prefix))
                if hit && !k.exclude.contains(where: { word.folded.hasPrefix($0) }) { return (k.title, k.category) }
            }
        }
        return nil
    }

    // MARK: Kelimeler

    struct AsstToken {
        let original: String
        let folded: String
    }

    private static let stopwords: Set<String> = [
        "dun", "bugun", "onceki", "evvelsi", "evvelki", "gun", "ve", "ile", "icin", "bir", "de", "da", "ki", "mi", "mu",
        "ekle", "ekler", "ekleyebilir", "ekleyelim", "eklesene", "misin", "kaydet", "yaz", "gir", "verdim", "odedim", "harcadim",
        "aldim", "tuttu", "yaptim", "oldu", "lira", "liralik", "liraya", "tl", "try", "tlye", "tllik", "bin", "kart", "kartla",
        "kartimla", "karttan", "kartiyla", "kredi", "karti", "nakit", "nakitle", "toplam", "olarak", "gitti", "ettim", "harcama",
        "harcamasi", "gider", "masraf", "bana", "benim", "ben", "sabah", "aksam", "ogle", "ogleden", "sonra", "once", "gece",
        "hesaptan", "hesabimdan", "banka", "bankadan", "havale", "eft", "odeme", "odemesi", "cuzdan", "cuzdandan", "yatti",
        "geldi", "kazandim", "tane", "adet", "taksit", "taksitle", "taksitli", "pesin",
    ]

    private static func descriptor(_ text: String) -> [AsstToken] {
        tokens(text).filter { !stopwords.contains($0.folded) }
    }

    private static func tokens(_ text: String) -> [AsstToken] {
        text.split { !$0.isLetter }
            .map(String.init)
            .filter { $0.count >= 2 }
            .map { AsstToken(original: $0, folded: fold($0)) }
    }

    /// Sözlükte olmayan açıklama: en fazla üç kelime, ilk harf büyük ("Kuaför", "Doğum günü hediyesi").
    private static func phraseTitle(_ words: [AsstToken], stripDative: Bool) -> String? {
        var parts = words.prefix(3).map(\.original)
        guard !parts.isEmpty else { return nil }
        if stripDative, let last = parts.last { parts[parts.count - 1] = removeDative(last) }
        let phrase = parts.joined(separator: " ")
        return phrase.prefix(1).uppercased(with: locale) + phrase.dropFirst()
    }

    /// "kuaföre" → "kuaför", "hediyeye" → "hediye", "kitaba" → "kitap", "ekmeğe" → "ekmek".
    private static func removeDative(_ word: String) -> String {
        let vowels = Set("aeıioöuü")
        let chars = Array(word)
        guard chars.count > 3 else { return word }
        if chars.count > 4, word.hasSuffix("ye") || word.hasSuffix("ya"), vowels.contains(chars[chars.count - 3]) {
            return String(chars.dropLast(2))
        }
        if let last = chars.last, last == "e" || last == "a", !vowels.contains(chars[chars.count - 2]) {
            var stem = Array(chars.dropLast())
            switch stem.last {
            case "b": stem[stem.count - 1] = "p"
            case "c": stem[stem.count - 1] = "ç"
            case "ğ": stem[stem.count - 1] = "k"
            default: break
            }
            return String(stem)
        }
        return word
    }

    // MARK: Normalleştirme

    private static func normalize(_ text: String) -> String {
        text.lowercased(with: locale)
            .replacingOccurrences(of: "\u{00A0}", with: " ")
            .replacingOccurrences(of: "doğal gaz", with: "doğalgaz")
            .replacingOccurrences(of: "’", with: "'")
    }

    /// Türkçe harfleri ASCII'ye katlar (klavyesi Türkçe olmayan yazımları da yakalamak için).
    static func fold(_ text: String) -> String {
        var out = ""
        out.reserveCapacity(text.count)
        for c in text {
            switch c {
            case "ç": out.append("c")
            case "ğ": out.append("g")
            case "ı", "î": out.append("i")
            case "ö": out.append("o")
            case "ş": out.append("s")
            case "ü", "û": out.append("u")
            case "â": out.append("a")
            default: out.append(c)
            }
        }
        return out
    }
}
