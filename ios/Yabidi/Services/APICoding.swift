import Foundation

// Kablo biçimleri. Tutarlar her yerde ondalık metindir ("1748.46"); Double'a hiç uğramaz.
// Yalnızca Foundation kullanır; FinanceSnapshotBuilder ile birlikte UIKit'siz derlenebilir.

// MARK: - Ondalık metin

nonisolated enum APIDecimal {
    private static let posix = Locale(identifier: "en_US_POSIX")

    /// Tutar: para biriminin ondalık basamağıyla, yarım yukarı yuvarlanır. 8742.3 → "8742.30", 12500 → "12500.00".
    static func amount(_ value: Decimal, fractionDigits: Int = 2) -> String {
        var text = rounded(value, scale: fractionDigits).description
        guard fractionDigits > 0 else { return text }
        if let dot = text.firstIndex(of: ".") {
            let present = text.distance(from: text.index(after: dot), to: text.endIndex)
            if present < fractionDigits { text += String(repeating: "0", count: fractionDigits - present) }
        } else {
            text += "." + String(repeating: "0", count: fractionDigits)
        }
        return text
    }

    /// Oran ve yüzde: gereksiz sıfır olmadan, en çok `maxFractionDigits` ondalık. 20 → "20", 4.25 → "4.25".
    static func plain(_ value: Decimal, maxFractionDigits: Int = 4) -> String {
        rounded(value, scale: maxFractionDigits).description
    }

    /// "1748.46", "-640", "85.5" → Decimal. Binlik ayırıcı, virgül, "+" ve üslü yazım reddedilir.
    static func parse(_ text: String) -> Decimal? {
        var body = Substring(text)
        if body.first == "-" { body = body.dropFirst() }
        let parts = body.split(separator: ".", omittingEmptySubsequences: false)
        guard (1...2).contains(parts.count),
              parts.allSatisfy({ !$0.isEmpty && $0.utf8.allSatisfy { $0 >= 0x30 && $0 <= 0x39 } })
        else { return nil }
        return Decimal(string: text, locale: posix)
    }

    /// ISO 4217 ondalık basamağı (sunucudaki `money.Exponent` ile aynı).
    static func fractionDigits(for currency: String) -> Int {
        switch currency {
        case "JPY", "KRW", "CLP", "ISK", "VND", "XAF", "XOF", "UGX", "PYG": 0
        case "BHD", "IQD", "JOD", "KWD", "LYD", "OMR", "TND": 3
        default: 2
        }
    }

    /// Yarım yukarı yuvarlama (72.5 → 73); "-0" üretmez, NaN 0 olur.
    static func rounded(_ value: Decimal, scale: Int) -> Decimal {
        guard !value.isNaN else { return 0 }
        var input = value
        var result = Decimal()
        NSDecimalRound(&result, &input, scale, .plain)
        return result.isZero ? 0 : result
    }
}

/// JSON'da metin ("1748.46"), Swift'te `Decimal` olan tutar alanı. Sayı olarak gelen tutarı reddeder.
nonisolated struct DecimalString: Codable, Hashable, Sendable, CustomStringConvertible {
    var value: Decimal

    init(_ value: Decimal) { self.value = value }

    init(from decoder: any Decoder) throws {
        let container = try decoder.singleValueContainer()
        let text = try container.decode(String.self)
        guard let value = APIDecimal.parse(text) else {
            throw DecodingError.dataCorruptedError(in: container, debugDescription: "Ondalık metin bekleniyordu: \(text)")
        }
        self.value = value
    }

    func encode(to encoder: any Encoder) throws {
        var container = encoder.singleValueContainer()
        try container.encode(APIDecimal.plain(value))
    }

    var description: String { APIDecimal.plain(value) }
}

// MARK: - Tarih

nonisolated enum APIDate {
    /// Takvimdeki gün: "2026-09-26".
    static func day(_ date: Date, calendar: Calendar) -> String {
        let c = calendar.dateComponents([.year, .month, .day], from: date)
        return pad(c.year ?? 0, 4) + "-" + pad(c.month ?? 0, 2) + "-" + pad(c.day ?? 0, 2)
    }

    /// Takvimdeki ay: "2026-09".
    static func month(_ date: Date, calendar: Calendar) -> String {
        let c = calendar.dateComponents([.year, .month], from: date)
        return pad(c.year ?? 0, 4) + "-" + pad(c.month ?? 0, 2)
    }

    /// RFC 3339 zaman damgası (GraphQL `Time`, Go `time.Time`), kesirli saniyeli ya da değil.
    static func timestamp(_ text: String) -> Date? {
        if let date = try? Date(text, strategy: Date.ISO8601FormatStyle(includingFractionalSeconds: true)) { return date }
        return try? Date(text, strategy: .iso8601)
    }

    private static func pad(_ value: Int, _ width: Int) -> String {
        let digits = String(value)
        return String(repeating: "0", count: max(0, width - digits.count)) + digits
    }
}

// MARK: - Serbest JSON

/// Araç girdileri ve sonuçları gibi şeması serbest JSON. Sayılar `Decimal` tutulur (Double yok).
nonisolated enum JSONValue: Codable, Hashable, Sendable, ExpressibleByStringLiteral, ExpressibleByIntegerLiteral,
    ExpressibleByBooleanLiteral, ExpressibleByArrayLiteral, ExpressibleByDictionaryLiteral, ExpressibleByNilLiteral {
    case null
    case bool(Bool)
    case number(Decimal)
    case string(String)
    case array([JSONValue])
    case object([String: JSONValue])

    init(stringLiteral value: String) { self = .string(value) }
    init(integerLiteral value: Int) { self = .number(Decimal(value)) }
    init(booleanLiteral value: Bool) { self = .bool(value) }
    init(arrayLiteral elements: JSONValue...) { self = .array(elements) }
    init(dictionaryLiteral elements: (String, JSONValue)...) {
        self = .object(Dictionary(elements, uniquingKeysWith: { _, last in last }))
    }
    init(nilLiteral: ()) { self = .null }

    init(from decoder: any Decoder) throws {
        let container = try decoder.singleValueContainer()
        if container.decodeNil() {
            self = .null
        } else if let value = try? container.decode(Bool.self) {
            self = .bool(value)
        } else if let value = try? container.decode(Decimal.self) {
            self = .number(value)
        } else if let value = try? container.decode(String.self) {
            self = .string(value)
        } else if let value = try? container.decode([JSONValue].self) {
            self = .array(value)
        } else if let value = try? container.decode([String: JSONValue].self) {
            self = .object(value)
        } else {
            throw DecodingError.dataCorruptedError(in: container, debugDescription: "JSON değeri çözülemedi")
        }
    }

    func encode(to encoder: any Encoder) throws {
        var container = encoder.singleValueContainer()
        switch self {
        case .null: try container.encodeNil()
        case .bool(let value): try container.encode(value)
        case .number(let value): try container.encode(value)
        case .string(let value): try container.encode(value)
        case .array(let value): try container.encode(value)
        case .object(let value): try container.encode(value)
        }
    }

    /// Kodlanabilir bir değeri JSON'a çevirir (araç sonucu göndermek için).
    init(encoding value: some Encodable) throws {
        let data = try JSONEncoder().encode(value)
        self = try JSONDecoder().decode(JSONValue.self, from: data)
    }

    /// JSON'u tipli bir modele çözer (araç girdisini okumak için).
    func decode<T: Decodable>(_ type: T.Type) throws -> T {
        try JSONDecoder().decode(type, from: JSONEncoder().encode(self))
    }

    subscript(key: String) -> JSONValue? {
        if case .object(let object) = self { object[key] } else { nil }
    }

    var stringValue: String? {
        if case .string(let value) = self { value } else { nil }
    }

    var boolValue: Bool? {
        if case .bool(let value) = self { value } else { nil }
    }

    var intValue: Int? {
        guard case .number(let value) = self, value == APIDecimal.rounded(value, scale: 0) else { return nil }
        return NSDecimalNumber(decimal: value).intValue
    }

    /// Tutar: ondalık metin ("85.00") ya da sayı.
    var decimalValue: Decimal? {
        switch self {
        case .string(let text): APIDecimal.parse(text)
        case .number(let value): value
        default: nil
        }
    }

    var arrayValue: [JSONValue]? {
        if case .array(let value) = self { value } else { nil }
    }

    var objectValue: [String: JSONValue]? {
        if case .object(let value) = self { value } else { nil }
    }
}
