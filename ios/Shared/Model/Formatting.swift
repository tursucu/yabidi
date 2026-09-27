import Foundation

/// Uygulamanın "şimdi"si. Gerçek modda gerçek tarih ve saattir. Örnek veriler 26 Eylül 2026 Cumartesi'ye göre
/// kurulu olduğundan örnek modda tarih bu güne sabitlenir, saat gerçek saatten gelir.
enum AppClock {
    /// Gregoryen takvim; yerel ayarı `L10n.locale` (haftanın ilk günü ondan gelir: Türkiye'de Pazartesi, ABD'de Pazar),
    /// saat dilimi `timeZone`. Cihaz takviminden (ör. ISO 8601) etkilenmez.
    static let calendar: Calendar = {
        var c = Calendar(identifier: .gregorian)
        c.locale = L10n.locale
        c.timeZone = timeZone
        return c
    }()

    /// Günlerin ve ayların saat dilimi (`WireFormat.timeZone`): gerçek modda cihazınki (uygulama açılışta profile yazar,
    /// `FinanceProfile.timeZone`; sunucu günleri aynı saatle hesaplar), örnek veride setinki.
    nonisolated static var timeZone: TimeZone { WireFormat.timeZone }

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

/// Para, sayı, yüzde ve tarih biçimleri: yerel ayar (varsayılan `L10n.locale`, testlerde parametre) ve kullanıcının para
/// birimiyle. Türkçede tasarımın yazımı korunur: ₺ tutarın arkasında ("1.250,50 ₺"), yüzde işareti önde ("%82"). Diğer
/// dillerde yazım yerel ayarındır ("$1,250.50", "1 250,50 $", "82 %"). Eksi her dilde gerçek eksidir (U+2212).
enum Fmt {
    /// Biçimlerin yerel ayarı.
    nonisolated static var locale: Locale { L10n.locale }
    static let minus = "\u{2212}"
    static let nbsp = "\u{00A0}"

    /// Para birimi verilmeyen tutarların birimi: kullanıcının temel para birimi, sunucunun toplamları hesapladığı taban.
    /// Gerçek modda `FinanceProfile.baseCurrency` (`AppStore` profil gelince yazar; o zamana kadar cihazın bölgesinin
    /// para birimi); örnek veride setin birimi (USD, CAD, TRY; `DemoMarket`).
    nonisolated(unsafe) static var defaultCurrency: String = DataMode.current == .demo
        ? DemoMarket.current.currency : (Locale.current.currency?.identifier ?? "USD")

    /// Temel para biriminin tutar adımı birimi (sunucu `marketRules.amountUnit`; `AppStore` görünüm gelince yazar):
    /// hazır tutarlar (hedefe hızlı ekleme, asistanın ek ödeme çipleri) bunun katıdır. TRY 10, USD ve CAD 1.
    nonisolated(unsafe) static var amountUnit: Decimal = fallbackAmountUnit(defaultCurrency)

    /// Sunucu birimi göndermediyse: TRY 10, diğerleri 1.
    nonisolated static func fallbackAmountUnit(_ currency: String) -> Decimal { currency.uppercased() == "TRY" ? 10 : 1 }

    /// Para biriminin simgesi. Türkçede tr_TR'deki gibi (CLDR) "₺", "$", "CA$", "€", "£", diğerleri kod; diğer dillerde
    /// yerel ayarın simgesi (en-US'de CAD "CA$", en-CA'da CAD "$" ve USD "US$", fr-CA'da USD "$ US"), yerel ayarda
    /// simgesi olmayan para biriminde dar simge (İngilizcede TRY "₺").
    static func symbol(for currency: String, locale: Locale? = nil) -> String {
        let locale = locale ?? self.locale
        if L10n.isTurkish(locale) {
            switch currency {
            case "TRY": return "₺"
            case "USD": return "$"
            case "CAD": return "CA$"
            case "EUR": return "€"
            case "GBP": return "£"
            default: return currency
            }
        }
        let symbol = currencyText(0, currency, fraction: 0, locale: locale).filter { !$0.isNumber }
            .trimmingCharacters(in: .whitespaces)
        return symbol.isEmpty ? currency : symbol
    }

    /// Simge tutarın önünde mi ("$1,250.50") arkasında mı ("1.250,50 ₺", "1 250,50 $"). Tutar alanlarındaki simge
    /// buna göre yerleşir.
    static func symbolLeads(_ currency: String? = nil, locale: Locale? = nil) -> Bool {
        let locale = locale ?? self.locale
        if L10n.isTurkish(locale) { return false }
        return !(currencyText(1, currency ?? defaultCurrency, fraction: 0, locale: locale).first?.isNumber ?? false)
    }

    /// "1.250,50" (tr), "1,250.50" (en) gibi sayı.
    static func number(_ value: Decimal, fraction: Int = 2, locale: Locale? = nil) -> String {
        value.formatted(.number.precision(.fractionLength(fraction)).locale(locale ?? self.locale))
    }

    /// Gruplamasız sayı ("1250,50", "1250.50"): tutar alanının düzenlenirken görünen metni.
    static func plainNumber(_ value: Decimal, fraction: Int = 2, locale: Locale? = nil) -> String {
        value.formatted(.number.precision(.fractionLength(fraction)).grouping(.never).locale(locale ?? self.locale))
    }

    /// Para biriminin arayüz dilindeki adı: "US dollar", "Türk lirası", "Dollar canadien" (cümle başı büyük harf).
    static func currencyName(_ code: String, locale: Locale? = nil) -> String {
        let locale = locale ?? self.locale
        let name = locale.localizedString(forCurrencyCode: code) ?? code
        return name.prefix(1).uppercased(with: locale) + name.dropFirst()
    }

    /// Tutar: "1.250,50 ₺" (tr), "$1,250.50" (en-US), "1 250,50 $" (fr-CA). `decimals: false` → "42.500 ₺", "$42,500".
    /// Para birimi verilmezse kullanıcının temel para birimi (`defaultCurrency`).
    static func money(_ value: Decimal, currency: String? = nil, sign: SignDisplay = .auto, decimals: Bool = true,
                      locale: Locale? = nil) -> String {
        let locale = locale ?? self.locale
        let code = currency ?? defaultCurrency
        let magnitude = value < 0 ? -value : value
        let body: String
        if L10n.isTurkish(locale) {
            body = number(magnitude, fraction: decimals ? 2 : 0, locale: locale) + nbsp + symbol(for: code, locale: locale)
        } else {
            body = currencyText(magnitude, code, fraction: decimals ? nil : 0, locale: locale)
        }
        switch sign {
        case .never: return body
        case .auto: return value < 0 ? minus + body : body
        case .always:
            if value < 0 { return minus + body }
            if value > 0 { return "+" + body }
            return body
        }
    }

    /// Yerel ayarın para birimi biçimi (işaretsiz). Yerel ayarda simgesi olmayan para birimi (ör. İngilizcede "TRY")
    /// dar simgeyle yazılır ("₺1,250.50"). `fraction` nil ise para biriminin kuruş hanesi.
    static func currencyText(_ value: Decimal, _ code: String, fraction: Int?, locale: Locale,
                             compact: Bool = false) -> String {
        var style = Decimal.FormatStyle.Currency(code: code, locale: locale)
        if let fraction { style = style.precision(.fractionLength(fraction)) }
        if compact { style = style.notation(.compactName) }
        let text = value.formatted(style)
        guard text.contains(code) else { return text }
        return value.formatted(style.presentation(.narrow))
    }

    /// Gizli moddaki tutar.
    static let hidden = "••••"

    /// Yüzde (`value` 0–100 ölçeğinde): "%82" (tr, yüzde işareti önde), "82%" (en), "82 %" (fr).
    static func percent(_ value: Double, fraction: Int = 0, locale: Locale? = nil) -> String {
        let locale = locale ?? self.locale
        if L10n.isTurkish(locale) {
            return "%" + Decimal(value).formatted(.number.precision(.fractionLength(fraction)).locale(locale))
        }
        return (Decimal(value) / 100).formatted(.percent.precision(.fractionLength(fraction)).locale(locale))
    }

    /// Uygulama takvimi (Gregoryen, `AppClock.calendar`) ile tarih biçimi; cihaz takviminden (ör. ISO 8601) etkilenmez.
    static func date(_ date: Date, locale: Locale? = nil, _ build: (Date.FormatStyle) -> Date.FormatStyle) -> String {
        var style = build(Date.FormatStyle())
        style.locale = locale ?? self.locale
        style.calendar = AppClock.calendar
        style.timeZone = AppClock.calendar.timeZone
        return date.formatted(style)
    }

    /// "26"
    static func day(_ d: Date, locale: Locale? = nil) -> String { date(d, locale: locale) { $0.day() } }

    /// "26 Eyl", "Sep 26"
    static func dayMonth(_ d: Date, locale: Locale? = nil) -> String {
        date(d, locale: locale) { $0.day().month(.abbreviated) }
    }

    /// "26 Eyl 2026", "Sep 26, 2026"
    static func dayMonthYear(_ d: Date, locale: Locale? = nil) -> String {
        date(d, locale: locale) { $0.day().month(.abbreviated).year() }
    }

    /// "Eylül", "September"
    static func monthName(_ d: Date, locale: Locale? = nil) -> String { date(d, locale: locale) { $0.month(.wide) } }

    /// "Eyl", "Sep"
    static func monthShort(_ d: Date, locale: Locale? = nil) -> String { date(d, locale: locale) { $0.month(.abbreviated) } }

    /// "Mayıs 2027", "May 2027"
    static func monthYear(_ d: Date, locale: Locale? = nil) -> String { date(d, locale: locale) { $0.month(.wide).year() } }

    /// "Haz 2027", "Jun 2027"
    static func monthYearShort(_ d: Date, locale: Locale? = nil) -> String {
        date(d, locale: locale) { $0.month(.abbreviated).year() }
    }

    /// "Cumartesi", "Saturday"
    static func weekday(_ d: Date, locale: Locale? = nil) -> String { date(d, locale: locale) { $0.weekday(.wide) } }

    /// "Cmt", "Sat"
    static func weekdayShort(_ d: Date, locale: Locale? = nil) -> String {
        date(d, locale: locale) { $0.weekday(.abbreviated) }
    }

    /// Saat, yerel ayarın 12/24 saat tercihiyle: "14:32" (tr), "2:32 PM" (en-US).
    static func time(_ d: Date, locale: Locale? = nil) -> String { date(d, locale: locale) { $0.hour().minute() } }

    /// Gün, ay ve haftanın günü (Özet'in tarihi): "26 Eyl, Cumartesi" (tr, tasarımın yazımı), "Saturday, Sep 26" (en),
    /// "samedi 26 sept." (fr).
    static func dayMonthWeekday(_ d: Date, locale: Locale? = nil) -> String {
        let locale = locale ?? self.locale
        if L10n.isTurkish(locale) {
            let tz = AppClock.calendar.timeZone
            return d.formatted(Date.VerbatimFormatStyle(format: "\(day: .defaultDigits) \(month: .abbreviated), \(weekday: .wide)",
                                                        locale: locale, timeZone: tz, calendar: AppClock.calendar))
        }
        return date(d, locale: locale) { $0.weekday(.wide).month(.abbreviated).day() }
    }

    /// Liste gün başlığı: "Bugün"/"Today", "Dün"/"Yesterday"; diğer günler "24 Eyl, Perşembe" (tr), "Thu, Sep 24" (en).
    static func dayHeader(_ date: Date, locale: Locale? = nil) -> String {
        let locale = locale ?? self.locale
        let cal = AppClock.calendar
        let day = cal.startOfDay(for: date)
        if day == AppClock.today { return relativeDay(0, locale: locale) }
        if let y = cal.date(byAdding: .day, value: -1, to: AppClock.today), day == y { return relativeDay(-1, locale: locale) }
        if L10n.isTurkish(locale) { return dayMonthWeekday(date, locale: locale) }
        return self.date(date, locale: locale) { $0.weekday(.abbreviated).month(.abbreviated).day() }
    }

    /// Yerel ayarın "Bugün" (0) ya da "Dün" (-1) sözcüğü, cümle başı yazımıyla ("Aujourd’hui"). Sözcük sistemin göreli
    /// tarih biçiminden alınır; örnek modun sabit günü gerçek günden farklı olabileceği için gerçek güne göre sorulur.
    static func relativeDay(_ offset: Int, locale: Locale? = nil) -> String {
        let f = DateFormatter()
        f.locale = locale ?? self.locale
        f.calendar = Calendar(identifier: .gregorian)
        f.dateStyle = .medium
        f.timeStyle = .none
        f.doesRelativeDateFormatting = true
        f.formattingContext = .beginningOfSentence
        return f.string(from: Date().addingTimeInterval(Double(offset) * 86_400))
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
