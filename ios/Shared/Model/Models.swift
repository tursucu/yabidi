import Foundation

// MARK: - Kategori

enum Category: String, CaseIterable, Identifiable, Hashable, Sendable, Codable {
    case market, food, transport, home, bills, health, shopping, entertainment, education, other
    /// Gelir hareketleri için (maaş, iade…).
    case income

    var id: String { rawValue }

    /// Gider kategorileri (seçicide ve bütçede görünenler).
    static var expenseCases: [Category] { [.market, .food, .transport, .home, .bills, .health, .shopping, .entertainment, .education, .other] }

    var title: String {
        switch self {
        case .market: "Market"
        case .food: "Yeme-içme"
        case .transport: "Ulaşım"
        case .home: "Ev ve kira"
        case .bills: "Faturalar"
        case .health: "Sağlık"
        case .shopping: "Alışveriş"
        case .entertainment: "Eğlence"
        case .education: "Eğitim"
        case .other: "Diğer"
        case .income: "Gelir"
        }
    }

    /// SF Symbol adı.
    var symbol: String {
        switch self {
        case .market: "cart"
        case .food: "fork.knife"
        case .transport: "car"
        case .home: "house"
        case .bills: "bolt"
        case .health: "cross.case"
        case .shopping: "bag"
        case .entertainment: "ticket"
        case .education: "book"
        case .other: "ellipsis"
        case .income: "arrow.down.left"
        }
    }

    /// Kategori paleti. Gelir `positive` kullanır (nil).
    var tint: CategoryTint? {
        switch self {
        case .market: .green
        case .food: .orange
        case .transport: .sky
        case .home: .indigo
        case .bills: .ochre
        case .health: .teal
        case .shopping: .pink
        case .entertainment: .plum
        case .education: .brown
        case .other: .gray
        case .income: nil
        }
    }
}

// MARK: - Hesap

enum AccountKind: String, CaseIterable, Identifiable, Hashable, Sendable, Codable {
    case bank, cash, investment, creditCard, loan, person

    var id: String { rawValue }

    var title: String {
        switch self {
        case .bank: "Banka hesabı"
        case .cash: "Nakit"
        case .investment: "Yatırım"
        case .creditCard: "Kredi kartı"
        case .loan: "Kredi"
        case .person: "Kişi"
        }
    }

    /// Hesaplar ekranındaki grup başlığı.
    var groupTitle: String {
        switch self {
        case .bank: "Banka"
        case .cash: "Nakit"
        case .investment: "Yatırım"
        case .creditCard, .loan: "Kartlar ve krediler"
        case .person: "Kişiler"
        }
    }

    var symbol: String {
        switch self {
        case .bank: "building.columns"
        case .cash: "banknote"
        case .investment: "chart.line.uptrend.xyaxis"
        case .creditCard: "creditcard"
        case .loan: "building.columns"
        case .person: "person"
        }
    }

    /// Borç türü mü (kart, kredi, kişiye borç)?
    var isLiability: Bool { self == .creditCard || self == .loan || self == .person }
}

struct Account: Identifiable, Hashable, Sendable, Codable {
    let id: UUID
    var name: String
    var institution: String
    var lastFour: String? = nil
    var kind: AccountKind
    /// Varlıklarda bakiye; borçlarda kalan borç (pozitif).
    var balance: Decimal
    var currency: String = "TRY"
    /// Satır alt metni için ek bilgi ("Elle güncelleniyor", "Fon ve hisse").
    var note: String? = nil
    /// Yatırım: bu ayki değişim yüzdesi.
    var monthChangePercent: Double? = nil
    var connectionBroken: Bool = false
    var isManual: Bool = false
    /// Arşivlenen hesap listelerden, toplamlardan ve borç planından çıkar; eski hareketlerde adı görünmeye devam eder.
    var isArchived: Bool = false

    // Kredi kartı
    var cardLimit: Decimal? = nil
    var statementDay: Int? = nil

    // Borç bilgileri (kart, kredi, kişi) — borç planı aynı kaydı kullanır.
    /// Aylık faiz oranı yüzdesi (ör. 4.25). Faizsizse nil.
    var monthlyInterestPercent: Decimal? = nil
    /// Yıllık faiz (APR, ör. 20.99): pazarın faiz tabanı yıllıksa (ABD, Kanada) sunucunun gösterdiği oran; aylık tabanda nil.
    var annualInterestPercent: Decimal? = nil
    /// Kartta asgari tutar; sunucu kayıt anında borç × `minimumPaymentPercent` ile hesaplayıp saklar. Kredide taksit tutarı.
    var minimumPayment: Decimal? = nil
    /// Kredi kartının asgari ödeme oranı (ör. 20): kullanıcı ekstresindekini girer. Nil ise sunucu ülkenin kuralını uygular
    /// (ABD en az 35 $ ya da %1 + faiz, Kanada en az 10 $ ya da %3, Türkiye limite göre %20 ya da %40).
    var minimumPaymentPercent: Decimal? = nil
    var nextPaymentAmount: Decimal? = nil
    var nextPaymentDate: Date? = nil
    var originalBalance: Decimal? = nil
    var installmentsPaid: Int? = nil
    var installmentsTotal: Int? = nil

    var isLiability: Bool { kind.isLiability }

    /// "Ziraat •••• 5530"
    var subtitle: String {
        if let lastFour { return institution + " •••• " + lastFour }
        return note ?? institution
    }
}

// MARK: - Hareket

enum TransactionKind: String, CaseIterable, Hashable, Sendable, Codable {
    case expense, income, transfer

    var title: String {
        switch self {
        case .expense: "Gider"
        case .income: "Gelir"
        case .transfer: "Transfer"
        }
    }
}

enum TransactionSource: String, Hashable, Sendable, Codable {
    case manual, ai, statement, receipt

    var badgeTitle: String? {
        switch self {
        case .manual: nil
        case .ai: "AI ile eklendi"
        case .statement: "Ekstreden"
        case .receipt: "Fişten"
        }
    }
}

struct Transaction: Identifiable, Hashable, Sendable, Codable {
    let id: UUID
    var title: String
    /// Her zaman pozitif büyüklük; yönü `kind` belirler.
    var amount: Decimal
    var kind: TransactionKind
    var category: Category
    var accountID: UUID?
    /// Transferde hedef hesap.
    var toAccountID: UUID? = nil
    var date: Date
    var note: String? = nil
    var source: TransactionSource = .manual
    var isRecurring: Bool = false
    var installmentCurrent: Int? = nil
    var installmentTotal: Int? = nil
    var needsReview: Bool = false
    var receiptMatched: Bool = false
    var currency: String = "TRY"
    /// Döviz hareketlerinde TL karşılığı.
    var approxTRY: Decimal? = nil

    var installmentText: String? {
        guard let c = installmentCurrent, let t = installmentTotal else { return nil }
        return "Taksit \(c)/\(t)"
    }
}

/// Yeni hareket sheet'ini önceden doldurmak için (asistan, fiş, kısayol).
struct TransactionDraft: Hashable, Sendable, Codable {
    var title: String = ""
    var amount: Decimal? = nil
    var kind: TransactionKind = .expense
    var category: Category? = nil
    var accountID: UUID? = nil
    var date: Date? = nil
    var note: String = ""
}

// MARK: - Bütçe, hedef, tekrarlayan

struct Budget: Identifiable, Hashable, Sendable, Codable {
    let id: UUID
    var category: Category
    var limit: Decimal
    /// Kira gibi sabit gider: dolunca "ödendi" sayılır.
    var isFixed: Bool = false
}

enum BudgetState: String, Hashable, Sendable, Codable {
    case normal, warning, over, done
}

struct Goal: Identifiable, Hashable, Sendable, Codable {
    let id: UUID
    var name: String
    var symbol: String
    var target: Decimal
    var saved: Decimal
    var deadline: Date?
    var savedThisMonth: Decimal = 0
    var completedAt: Date? = nil
    var accountID: UUID? = nil
}

/// Tekrar sıklığı; tarihleri sunucu hesaplar (iki haftalık 14 gün, ayda iki kez D ve D + 15. gün).
enum RecurrenceFrequency: String, CaseIterable, Hashable, Sendable, Codable {
    case weekly, biweekly, semimonthly, monthly, yearly

    var title: String {
        switch self {
        case .weekly: "Haftalık"
        case .biweekly: "2 haftada bir"
        case .semimonthly: "Ayda iki kez"
        case .monthly: "Aylık"
        case .yearly: "Yıllık"
        }
    }

    /// Bilinmeyen değer (sunucuya sonradan eklenen bir sıklık) aylık okunur: kayıt ve görünüm çözülmeye devam eder,
    /// tarihleri yine sunucu hesaplar.
    init(from decoder: any Decoder) throws {
        let raw = try decoder.singleValueContainer().decode(String.self)
        self = RecurrenceFrequency(rawValue: raw) ?? .monthly
    }
}

struct RecurringPayment: Identifiable, Hashable, Sendable, Codable {
    let id: UUID
    var title: String
    var amount: Decimal
    var category: Category
    var accountID: UUID?
    var frequency: RecurrenceFrequency
    var nextDate: Date
    var isSubscription: Bool = false
    var isIncome: Bool = false
    var isPaused: Bool = false
}

// MARK: - Bildirim ve geçmiş

enum NotificationKind: String, Hashable, Sendable, Codable {
    case budget, payment, assistant, goal, account, income

    var symbol: String {
        switch self {
        case .budget: "exclamationmark.triangle.fill"
        case .payment: "calendar"
        case .assistant: "sparkles"
        case .goal: "target"
        case .account: "wifi.slash"
        case .income: "arrow.down.left"
        }
    }
}

struct AppNotification: Identifiable, Hashable, Sendable, Codable {
    let id: UUID
    var title: String
    var body: String
    var date: Date
    var kind: NotificationKind
    var isRead: Bool = false
    var tone: BudgetState = .normal
    /// Dokununca açılacak yer ("yabidi://debt/<hesap>", "yabidi://budget"…); yoksa nil.
    var link: String? = nil
}

struct MonthSummary: Identifiable, Hashable, Sendable, Codable {
    var id: Date { month }
    var month: Date
    var income: Decimal
    var expense: Decimal
    var netWorth: Decimal
}

// MARK: - JSON biçimi (dışa aktarım ve API)

// Modellerin Codable çıktısı JSONEncoder ayarından bağımsızdır:
// - Decimal alan ondalık metindir: "8742.30", "17080.00", "-640.00" (nokta, gruplama yok, en az 2, en çok 8 ondalık).
//   Kayan nokta yok.
// - Date alan İstanbul saatiyle ISO 8601'dir: "2026-09-26T14:32:00+03:00" (milisaniyeye yuvarlanır; kesir yalnızca varsa).
// Aşağıdaki kap eklemeleri bu modüldeki sentezlenen Codable uygulamalarında tekil Decimal ve Date alanlarına uygulanır;
// dateEncodingStrategy bu alanları etkilemez. Dizi ve sözlük içindeki değerler Foundation'ın varsayılanıyla kodlanır.
// Çözerken sayı olarak gelen tutar ve başka ISO 8601 yazımları ("Z", "+0300", kesirli saniye) da kabul edilir; sunucunun
// gün ve ay alanları ("2026-09-26", "2026-09") İstanbul takvimiyle günün ya da ayın başı olur.

enum WireFormat {
    /// Uygulama takviminin saat dilimi; AppClock da bunu kullanır (AppClock uygulamada ana aktöre bağlı olduğu için
    /// burada tutulur). Gerçek modda İstanbul; örnek veride setin saat dilimi (ABD New York, Kanada Toronto; `DemoMarket`).
    nonisolated static let timeZone = TimeZone(identifier: DataMode.current == .demo ? DemoMarket.current.timeZoneIdentifier
                                                                                     : "Europe/Istanbul") ?? .current
    nonisolated private static let dateStyle = Date.ISO8601FormatStyle(timeZoneSeparator: .colon, timeZone: timeZone)
    nonisolated private static let fractionalDateStyle = Date.ISO8601FormatStyle(timeZoneSeparator: .colon,
                                                                                 includingFractionalSeconds: true,
                                                                                 timeZone: timeZone)

    /// Yazılan en çok ondalık. Sunucu Decimal128 tutar (en çok 34 anlamlı basamak) ve fazlasını reddeder; bölmeden gelen
    /// 38 basamaklı değerler (1/3) bu yüzden yarım yukarı yuvarlanır.
    nonisolated static let maxFractionDigits = 8

    /// 8742.3 → "8742.30", 20 → "20.00", 3.195 → "3.195", 1/3 → "0.33333333" (en az 2, en çok 8 ondalık).
    nonisolated static func decimalString(_ value: Decimal) -> String {
        var input = value
        var rounded = Decimal()
        NSDecimalRound(&rounded, &input, maxFractionDigits, .plain)
        var text = (rounded.isZero ? Decimal(0) : rounded).description
        let fraction = text.firstIndex(of: ".").map { text.distance(from: $0, to: text.endIndex) - 1 } ?? -1
        if fraction < 0 { text += ".00" } else if fraction < 2 { text += String(repeating: "0", count: 2 - fraction) }
        return text
    }

    /// "8742.30", "-640", "20" → Decimal. Gruplama, virgül ya da üslü yazım kabul edilmez.
    nonisolated static func decimal(from text: String) -> Decimal? {
        var digits = Substring(text)
        if digits.first == "-" { digits = digits.dropFirst() }
        let parts = digits.split(separator: ".", omittingEmptySubsequences: false)
        guard (1...2).contains(parts.count), parts.allSatisfy({ !$0.isEmpty && $0.allSatisfy { $0.isASCII && $0.isNumber } })
        else { return nil }
        return Decimal(string: text, locale: Locale(identifier: "en_US_POSIX"))
    }

    /// "2026-09-26T14:32:00+03:00"; kesirli saniye varsa "2026-09-26T14:32:00.250+03:00". Milisaniyeye yuvarlanır
    /// (sunucu da öyle saklar). Kesir elle yazılır: biçimleyici keser ve çözülen değer Double'da bir tık aşağı
    /// düşebildiği için çöz-yaz gidiş dönüşü her seferinde 1 ms kaydırırdı.
    nonisolated static func dateString(_ date: Date) -> String {
        let millis = (date.timeIntervalSinceReferenceDate * 1000).rounded()
        let seconds = (millis / 1000).rounded(.down)
        let text = dateStyle.format(Date(timeIntervalSinceReferenceDate: seconds))
        let fraction = Int(millis - seconds * 1000)
        // "2026-09-26T14:32:00" 19 karakter; kesir saat diliminden önce girer.
        guard fraction > 0, let zone = text.index(text.startIndex, offsetBy: 19, limitedBy: text.endIndex) else { return text }
        let digits = String(fraction)
        return String(text[..<zone]) + "." + String(repeating: "0", count: 3 - digits.count) + digits + String(text[zone...])
    }

    /// ISO 8601 tarih-saat: "+03:00", "+0300" ya da "Z" ile; kesirli saniyeli ya da değil.
    nonisolated static func date(from text: String) -> Date? {
        try? fractionalDateStyle.parse(text)
    }

    /// Takvim günü ya da ayı (İstanbul): "2026-09-26" → o günün başı, "2026-09" → ayın ilk günü. Sunucunun gün ve ay
    /// alanları (plan tarihleri, rapor çubukları) bu biçimde gelir.
    nonisolated static func calendarDate(from text: String) -> Date? {
        let parts = text.split(separator: "-", omittingEmptySubsequences: false)
        guard (2...3).contains(parts.count), parts.allSatisfy({ !$0.isEmpty && $0.allSatisfy { $0.isASCII && $0.isNumber } }),
              parts[0].count == 4, let year = Int(parts[0]), let month = Int(parts[1]), (1...12).contains(month) else { return nil }
        let day = parts.count == 3 ? Int(parts[2]) ?? 0 : 1
        guard (1...31).contains(day) else { return nil }
        var calendar = Calendar(identifier: .gregorian)
        calendar.timeZone = timeZone
        return calendar.date(from: DateComponents(year: year, month: month, day: day))
    }
}

extension KeyedEncodingContainer {
    nonisolated mutating func encode(_ value: Decimal, forKey key: Key) throws {
        try encode(WireFormat.decimalString(value), forKey: key)
    }

    nonisolated mutating func encodeIfPresent(_ value: Decimal?, forKey key: Key) throws {
        guard let value else { return }
        try encode(WireFormat.decimalString(value), forKey: key)
    }

    nonisolated mutating func encode(_ value: Date, forKey key: Key) throws {
        try encode(WireFormat.dateString(value), forKey: key)
    }

    nonisolated mutating func encodeIfPresent(_ value: Date?, forKey key: Key) throws {
        guard let value else { return }
        try encode(WireFormat.dateString(value), forKey: key)
    }
}

extension KeyedDecodingContainer {
    nonisolated func decode(_ type: Decimal.Type, forKey key: Key) throws -> Decimal {
        guard let text = try? decode(String.self, forKey: key) else { return try decodeFoundationDefault(type, forKey: key) }
        guard let value = WireFormat.decimal(from: text) else {
            throw DecodingError.dataCorruptedError(forKey: key, in: self, debugDescription: "Ondalık metin bekleniyordu: \(text)")
        }
        return value
    }

    nonisolated func decodeIfPresent(_ type: Decimal.Type, forKey key: Key) throws -> Decimal? {
        guard contains(key), try !decodeNil(forKey: key) else { return nil }
        return try decode(type, forKey: key)
    }

    nonisolated func decode(_ type: Date.Type, forKey key: Key) throws -> Date {
        guard let text = try? decode(String.self, forKey: key) else { return try decodeFoundationDefault(type, forKey: key) }
        guard let value = WireFormat.date(from: text) ?? WireFormat.calendarDate(from: text) else {
            throw DecodingError.dataCorruptedError(forKey: key, in: self, debugDescription: "ISO 8601 tarih bekleniyordu: \(text)")
        }
        return value
    }

    nonisolated func decodeIfPresent(_ type: Date.Type, forKey key: Key) throws -> Date? {
        guard contains(key), try !decodeNil(forKey: key) else { return nil }
        return try decode(type, forKey: key)
    }

    /// Metin değilse (sayı olarak gelen tutar, sayı tarih) Foundation'ın varsayılan çözümü. Genel (generic) olduğu için
    /// yukarıdaki eklemelere geri dönmez.
    nonisolated private func decodeFoundationDefault<T: Decodable>(_ type: T.Type, forKey key: Key) throws -> T {
        try decode(type, forKey: key)
    }
}
