import Foundation

/// Uygulamanın "şimdi"si. Gerçek modda gerçek tarih ve saattir. Örnek veriler 26 Eylül 2026 Cumartesi'ye göre
/// kurulu olduğundan örnek modda tarih bu güne sabitlenir, saat gerçek saatten gelir. Saat dilimi `WireFormat`'ınkidir:
/// gerçek modda İstanbul, örnek veride setin saat dilimi.
enum AppClock {
    static let calendar: Calendar = {
        var c = Calendar(identifier: .gregorian)
        c.locale = Locale(identifier: "tr_TR")
        c.timeZone = WireFormat.timeZone
        c.firstWeekday = 2
        return c
    }()

    /// Örnek verilerin günü.
    static let demoDay: Date = date(2026, 9, 26)
    static let isDemo = DataMode.current == .demo

    /// "Bugün": örnek modda sabit, gerçek modda gerçek gün (gece yarısını geçince ilerler).
    static var referenceDay: Date { isDemo ? demoDay : calendar.startOfDay(for: Date()) }

    static var now: Date {
        #if DEBUG
        if let fixedTime { return fixedTime }
        #endif
        let real = Date()
        guard isDemo else { return real }
        let t = calendar.dateComponents([.hour, .minute, .second], from: real)
        return calendar.date(bySettingHour: t.hour ?? 12, minute: t.minute ?? 0, second: t.second ?? 0, of: demoDay) ?? demoDay
    }

    #if DEBUG
    /// Ekran görüntüleri için saati sabitler: `-ybClockTime 09:41`.
    private static let fixedTime: Date? = {
        guard let raw = UserDefaults.standard.string(forKey: "ybClockTime") else { return nil }
        let parts = raw.split(separator: ":").compactMap { Int($0) }
        guard parts.count == 2 else { return nil }
        return calendar.date(bySettingHour: parts[0], minute: parts[1], second: 0, of: referenceDay)
    }()
    #endif

    static var today: Date { calendar.startOfDay(for: referenceDay) }

    static func date(_ y: Int, _ m: Int, _ d: Int, _ h: Int = 12, _ min: Int = 0) -> Date {
        calendar.date(from: DateComponents(year: y, month: m, day: d, hour: h, minute: min)) ?? Date()
    }

    static func startOfMonth(_ date: Date) -> Date {
        calendar.date(from: calendar.dateComponents([.year, .month], from: date)) ?? date
    }

    static func daysBetween(_ a: Date, _ b: Date) -> Int {
        calendar.dateComponents([.day], from: calendar.startOfDay(for: a), to: calendar.startOfDay(for: b)).day ?? 0
    }

    static func addMonths(_ n: Int, to date: Date) -> Date {
        calendar.date(byAdding: .month, value: n, to: date) ?? date
    }
}

enum SignDisplay {
    /// Yalnızca eksi değerlerde "−".
    case auto
    /// Pozitifte "+", negatifte "−".
    case always
    /// İşaretsiz (mutlak değer).
    case never
}

/// Para, yüzde ve tarih biçimleri. Türkçede ₺ tutarın arkasındadır; eksi işareti gerçek eksidir (U+2212).
enum Fmt {
    static let locale = Locale(identifier: "tr_TR")
    static let minus = "\u{2212}"
    static let nbsp = "\u{00A0}"

    /// Para birimi verilmeyen tutarların birimi: sunucunun toplamları hesapladığı taban. Gerçek modda TRY (sunucu
    /// tabanı henüz profile.baseCurrency'ye bağlı değil); örnek veride setin birimi (USD, CAD, TRY; `DemoMarket`).
    nonisolated static let defaultCurrency = DataMode.current == .demo ? DemoMarket.current.currency : "TRY"

    /// Simge tr_TR'deki gibi (CLDR): Kanada doları "CA$"; en_CA biçimi i18n ile "$" olur.
    static func symbol(for currency: String) -> String {
        switch currency {
        case "TRY": "₺"
        case "USD": "$"
        case "CAD": "CA$"
        case "EUR": "€"
        case "GBP": "£"
        default: currency
        }
    }

    /// "1.250,50" gibi sayı.
    static func number(_ value: Decimal, fraction: Int = 2) -> String {
        value.formatted(.number.precision(.fractionLength(fraction)).locale(locale))
    }

    /// "1.250,50 ₺". `decimals: false` → "42.500 ₺". Birim verilmezse `defaultCurrency`.
    static func money(_ value: Decimal, currency: String = Fmt.defaultCurrency, sign: SignDisplay = .auto,
                      decimals: Bool = true) -> String {
        let magnitude = value < 0 ? -value : value
        let body = number(magnitude, fraction: decimals ? 2 : 0) + nbsp + symbol(for: currency)
        switch sign {
        case .never: return body
        case .auto: return value < 0 ? minus + body : body
        case .always:
            if value < 0 { return minus + body }
            if value > 0 { return "+" + body }
            return body
        }
    }

    /// Gizli moddaki tutar.
    static let hidden = "••••"

    /// "%82" (Türkçede yüzde işareti önde).
    static func percent(_ value: Double, fraction: Int = 0) -> String {
        "%" + Decimal(value).formatted(.number.precision(.fractionLength(fraction)).locale(locale))
    }

    /// Uygulama takvimi (Gregoryen, tr_TR, İstanbul) ile tarih biçimi; cihaz takviminden (ör. ISO 8601) etkilenmez.
    static func date(_ date: Date, _ build: (Date.FormatStyle) -> Date.FormatStyle) -> String {
        var style = build(Date.FormatStyle())
        style.locale = locale
        style.calendar = AppClock.calendar
        style.timeZone = AppClock.calendar.timeZone
        return date.formatted(style)
    }

    /// "26"
    static func day(_ d: Date) -> String { date(d) { $0.day() } }

    /// "26 Eyl"
    static func dayMonth(_ d: Date) -> String { date(d) { $0.day().month(.abbreviated) } }

    /// "26 Eyl 2026"
    static func dayMonthYear(_ d: Date) -> String { date(d) { $0.day().month(.abbreviated).year() } }

    /// "Eylül"
    static func monthName(_ d: Date) -> String { date(d) { $0.month(.wide) } }

    /// "Eyl"
    static func monthShort(_ d: Date) -> String { date(d) { $0.month(.abbreviated) } }

    /// "Mayıs 2027"
    static func monthYear(_ d: Date) -> String { date(d) { $0.month(.wide).year() } }

    /// "Haz 2027"
    static func monthYearShort(_ d: Date) -> String { date(d) { $0.month(.abbreviated).year() } }

    /// "Cumartesi"
    static func weekday(_ d: Date) -> String { date(d) { $0.weekday(.wide) } }

    /// "Cmt"
    static func weekdayShort(_ d: Date) -> String { date(d) { $0.weekday(.abbreviated) } }

    /// "14:32"
    static func time(_ d: Date) -> String { date(d) { $0.hour(.twoDigits(amPM: .omitted)).minute(.twoDigits) } }

    /// Liste gün başlığı: "Bugün", "Dün", "24 Eyl, Perşembe".
    static func dayHeader(_ date: Date) -> String {
        let cal = AppClock.calendar
        let day = cal.startOfDay(for: date)
        if day == AppClock.today { return "Bugün" }
        if let y = cal.date(byAdding: .day, value: -1, to: AppClock.today), day == y { return "Dün" }
        return dayMonth(date) + ", " + weekday(date)
    }
}

extension Decimal {
    var doubleValue: Double { NSDecimalNumber(decimal: self).doubleValue }

    /// Kuruş hassasiyetinde yuvarlama.
    func rounded(_ scale: Int = 2) -> Decimal {
        var input = self
        var result = Decimal()
        NSDecimalRound(&result, &input, scale, .plain)
        return result
    }
}
