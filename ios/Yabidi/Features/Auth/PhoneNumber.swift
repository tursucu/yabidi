import Foundation

/// Telefon numarasının ülkesi: ISO 3166-1 bölge kodu ve uluslararası ülke kodu. Ad uygulamanın dilinde gösterilir.
/// NANP üyeleri (ABD, Kanada, Karayipler) "+1" paylaşır; alan kodu numaranın parçasıdır.
nonisolated struct PhoneCountry: Identifiable, Hashable, Sendable {
    let region: String
    let dialCode: String

    var id: String { region }
    var prefix: String { "+" + dialCode }

    /// Bayrak: bölge harflerinin bölgesel gösterge sembolleri ("TR" → 🇹🇷).
    var flag: String {
        var scalars = String.UnicodeScalarView()
        for letter in region.unicodeScalars {
            if let scalar = Unicode.Scalar(0x1F1A5 + letter.value) { scalars.append(scalar) }
        }
        return String(scalars)
    }

    var name: String { PhoneNumber.displayLocale.localizedString(forRegionCode: region) ?? region }

    /// Numara alanının örneği (yalnızca biçimi bilinen ülkelerde).
    var placeholder: String {
        switch dialCode {
        case "90": "532 123 45 67"
        case "1": "555 123 4567"
        default: ""
        }
    }

    static let turkey = PhoneCountry(region: "TR", dialCode: "90")

    /// Seçici listesi: Türkiye başta, diğerleri uygulama dilinin alfabe sırasıyla.
    static let all: [PhoneCountry] = {
        let locale = PhoneNumber.displayLocale
        let others = PhoneNumber.dialCodes
            .filter { $0.key != turkey.region }
            .map { PhoneCountry(region: $0.key, dialCode: $0.value) }
            .sorted { $0.name.compare($1.name, locale: locale) == .orderedAscending }
        return [turkey] + others
    }()

    /// Arama: ad (büyük-küçük harf ve aksan fark etmez), ülke kodu ("+49", "49") ya da bölge kodu ("DE").
    func matches(_ query: String) -> Bool {
        let text = query.trimmingCharacters(in: .whitespaces)
        guard !text.isEmpty else { return true }
        let digits = text.filter(\.isASCII).filter(\.isNumber)
        if !digits.isEmpty, text.allSatisfy({ $0 == "+" || $0.isNumber || $0 == " " }) {
            return dialCode.hasPrefix(digits)
        }
        if text.count == 2, text.uppercased() == region { return true }
        let options: String.CompareOptions = [.caseInsensitive, .diacriticInsensitive]
        return name.range(of: text, options: options, locale: PhoneNumber.displayLocale) != nil
    }
}

/// Telefon numarasını E.164'e çevirir, doğrular ve gösterir. Sunucu yalnızca katı E.164 kabul eder
/// (`^\+[1-9][0-9]{7,14}$`); numara buna uygun hâle burada getirilir.
nonisolated enum PhoneNumber {
    /// Ülke adlarının dili: uygulamanın gösterdiği dil.
    static let displayLocale = Locale(identifier: Bundle.main.preferredLocalizations.first ?? "tr")

    /// Yazılanı E.164'e çevirir: "0532 123 45 67" (Türkiye) → "+905321234567". Boşluk, tire, parantez atılır; başta "+"
    /// ya da "00" varsa numara uluslararası sayılır ve ülke seçimi yok sayılır. Ülkenin şehirlerarası öneki (çoğunda
    /// "0") düşer. Türkiye'de 5 ile başlayan 10 haneli cep numarası beklenir. Geçersizse nil.
    static func e164(_ input: String, country: PhoneCountry) -> String? {
        let trimmed = input.trimmingCharacters(in: .whitespacesAndNewlines)
        let digits = asciiDigits(trimmed)
        guard !digits.isEmpty else { return nil }
        var full: String
        if trimmed.hasPrefix("+") || trimmed.hasPrefix("＋") {
            full = withoutTrunkZero(digits)
        } else if digits.hasPrefix("00") {
            full = withoutTrunkZero(String(digits.dropFirst(2)))
        } else {
            full = country.dialCode + national(digits, dialCode: country.dialCode)
        }
        if full.hasPrefix("90") {
            // Türkiye: cep numarası 10 hanedir ve 5 ile başlar.
            let rest = full.dropFirst(2)
            guard rest.count == 10, rest.first == "5" else { return nil }
        }
        guard (8...15).contains(full.count), full.first != "0" else { return nil }
        return "+" + full
    }

    /// Geçersiz numara için alan hatası.
    static func invalidMessage(for country: PhoneCountry) -> String {
        if country.dialCode == "90" {
            return String(localized: "Numarayı 5 ile başlayan 10 hane olarak yaz. Örn. 532 123 45 67")
        }
        return String(localized: "Bu numara geçerli görünmüyor. Numarayı ülke kodu olmadan yaz.")
    }

    /// Gösterim: "+90 532 123 45 67", "+1 555 123 4567"; diğerlerinde "+49 15112345678".
    static func display(_ e164: String) -> String {
        let digits = asciiDigits(e164)
        if digits.hasPrefix("90"), digits.count == 12 {
            return "+90 " + grouped(digits.dropFirst(2), sizes: [3, 3, 2, 2])
        }
        if digits.hasPrefix("1"), digits.count == 11 {
            return "+1 " + grouped(digits.dropFirst(1), sizes: [3, 3, 4])
        }
        // En uzun eşleşen ülke kodu (1–3 hane).
        for length in stride(from: 3, through: 1, by: -1) where digits.count > length {
            let code = String(digits.prefix(length))
            if knownDialCodes.contains(code) { return "+" + code + " " + digits.dropFirst(length) }
        }
        return "+" + digits
    }

    /// Uluslararası yazımda ülke kodundan sonra kalan şehirlerarası "0" düşer: "+44 (0) 7911 …", "+90 0532 …".
    private static func withoutTrunkZero(_ digits: String) -> String {
        for length in stride(from: 3, through: 1, by: -1) where digits.count > length + 1 {
            let code = String(digits.prefix(length))
            guard knownDialCodes.contains(code) else { continue }
            let rest = digits.dropFirst(length)
            guard rest.hasPrefix("0"), code != "39", code != "378" else { return digits }
            return code + rest.dropFirst()
        }
        return digits
    }

    /// Ulusal numaradan şehirlerarası önek düşer. İtalya ve San Marino'da baştaki 0 numaranın parçasıdır.
    private static func national(_ digits: String, dialCode: String) -> String {
        switch dialCode {
        case "90" where digits.count == 12 && digits.hasPrefix("905"):
            // Ülke kodu "+" olmadan yazılmış: "90 532 …".
            return String(digits.dropFirst(2))
        case "1" where digits.count == 11 && digits.hasPrefix("1"):
            return String(digits.dropFirst())
        case "7" where digits.count == 11 && digits.hasPrefix("8"):
            return String(digits.dropFirst())
        case "36" where digits.hasPrefix("06"):
            return String(digits.dropFirst(2))
        case "370" where digits.count == 9 && digits.hasPrefix("8"):
            return String(digits.dropFirst())
        case "375" where digits.hasPrefix("80"):
            return String(digits.dropFirst(2))
        case "39", "378":
            return digits
        default:
            return digits.hasPrefix("0") ? String(digits.dropFirst()) : digits
        }
    }

    /// Yalnızca rakamlar, ASCII'ye çevrilerek (Arapça-Hint ve Farsça rakamlar da).
    static func asciiDigits(_ text: String) -> String {
        var result = ""
        for character in text {
            guard let value = character.wholeNumberValue, (0...9).contains(value) else { continue }
            result.append(String(value))
        }
        return result
    }

    private static func grouped(_ digits: Substring, sizes: [Int]) -> String {
        var groups: [Substring] = []
        var rest = digits
        for size in sizes where !rest.isEmpty {
            groups.append(rest.prefix(size))
            rest = rest.dropFirst(size)
        }
        if !rest.isEmpty { groups.append(rest) }
        return groups.joined(separator: " ")
    }

    private static let knownDialCodes = Set(dialCodes.values)

    /// Bölge → ülke kodu (ITU-T E.164). Kullanılmayan ya da yalnızca uydu numarası olan bölgeler yok.
    static let dialCodes: [String: String] = [
        "AD": "376", "AE": "971", "AF": "93", "AG": "1", "AI": "1", "AL": "355", "AM": "374", "AO": "244",
        "AR": "54", "AS": "1", "AT": "43", "AU": "61", "AW": "297", "AX": "358", "AZ": "994", "BA": "387",
        "BB": "1", "BD": "880", "BE": "32", "BF": "226", "BG": "359", "BH": "973", "BI": "257", "BJ": "229",
        "BL": "590", "BM": "1", "BN": "673", "BO": "591", "BQ": "599", "BR": "55", "BS": "1", "BT": "975",
        "BW": "267", "BY": "375", "BZ": "501", "CA": "1", "CC": "61", "CD": "243", "CF": "236", "CG": "242",
        "CH": "41", "CI": "225", "CK": "682", "CL": "56", "CM": "237", "CN": "86", "CO": "57", "CR": "506",
        "CU": "53", "CV": "238", "CW": "599", "CX": "61", "CY": "357", "CZ": "420", "DE": "49", "DJ": "253",
        "DK": "45", "DM": "1", "DO": "1", "DZ": "213", "EC": "593", "EE": "372", "EG": "20", "EH": "212",
        "ER": "291", "ES": "34", "ET": "251", "FI": "358", "FJ": "679", "FK": "500", "FM": "691", "FO": "298",
        "FR": "33", "GA": "241", "GB": "44", "GD": "1", "GE": "995", "GF": "594", "GG": "44", "GH": "233",
        "GI": "350", "GL": "299", "GM": "220", "GN": "224", "GP": "590", "GQ": "240", "GR": "30", "GT": "502",
        "GU": "1", "GW": "245", "GY": "592", "HK": "852", "HN": "504", "HR": "385", "HT": "509", "HU": "36",
        "ID": "62", "IE": "353", "IL": "972", "IM": "44", "IN": "91", "IO": "246", "IQ": "964", "IR": "98",
        "IS": "354", "IT": "39", "JE": "44", "JM": "1", "JO": "962", "JP": "81", "KE": "254", "KG": "996",
        "KH": "855", "KI": "686", "KM": "269", "KN": "1", "KP": "850", "KR": "82", "KW": "965", "KY": "1",
        "KZ": "7", "LA": "856", "LB": "961", "LC": "1", "LI": "423", "LK": "94", "LR": "231", "LS": "266",
        "LT": "370", "LU": "352", "LV": "371", "LY": "218", "MA": "212", "MC": "377", "MD": "373", "ME": "382",
        "MF": "590", "MG": "261", "MH": "692", "MK": "389", "ML": "223", "MM": "95", "MN": "976", "MO": "853",
        "MP": "1", "MQ": "596", "MR": "222", "MS": "1", "MT": "356", "MU": "230", "MV": "960", "MW": "265",
        "MX": "52", "MY": "60", "MZ": "258", "NA": "264", "NC": "687", "NE": "227", "NF": "672", "NG": "234",
        "NI": "505", "NL": "31", "NO": "47", "NP": "977", "NR": "674", "NU": "683", "NZ": "64", "OM": "968",
        "PA": "507", "PE": "51", "PF": "689", "PG": "675", "PH": "63", "PK": "92", "PL": "48", "PM": "508",
        "PR": "1", "PS": "970", "PT": "351", "PW": "680", "PY": "595", "QA": "974", "RE": "262", "RO": "40",
        "RS": "381", "RU": "7", "RW": "250", "SA": "966", "SB": "677", "SC": "248", "SD": "249", "SE": "46",
        "SG": "65", "SH": "290", "SI": "386", "SJ": "47", "SK": "421", "SL": "232", "SM": "378", "SN": "221",
        "SO": "252", "SR": "597", "SS": "211", "ST": "239", "SV": "503", "SX": "1", "SY": "963", "SZ": "268",
        "TC": "1", "TD": "235", "TG": "228", "TH": "66", "TJ": "992", "TK": "690", "TL": "670", "TM": "993",
        "TN": "216", "TO": "676", "TR": "90", "TT": "1", "TV": "688", "TW": "886", "TZ": "255", "UA": "380",
        "UG": "256", "US": "1", "UY": "598", "UZ": "998", "VA": "39", "VC": "1", "VE": "58", "VG": "1",
        "VI": "1", "VN": "84", "VU": "678", "WF": "681", "WS": "685", "XK": "383", "YE": "967", "YT": "262",
        "ZA": "27", "ZM": "260", "ZW": "263",
    ]
}
