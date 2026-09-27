import Foundation
import Testing
@testable import YabidiModel

/// spec/format.json
struct FormatFixture: Decodable, Sendable {
    struct Constants: Decodable, Sendable {
        let minus: String
        let nbsp: String
        let hidden: String
    }

    struct Money: Decodable, Sendable, LocaleCase, CustomTestStringConvertible {
        let locale: String
        let value: String
        let currency: String?
        let sign: String?
        let decimals: Bool?
        let expected: String
        let pending: Bool?
        var testDescription: String { "\(locale) \(value) \(currency ?? "TRY") \(sign ?? "auto")\(decimals == false ? " kuruşsuz" : "")" }
    }

    struct Number: Decodable, Sendable, LocaleCase, CustomTestStringConvertible {
        let locale: String
        let value: String
        let fraction: Int?
        let expected: String
        let pending: Bool?
        var testDescription: String { "\(value) (\(fraction ?? 2) ondalık)" }
    }

    struct Percent: Decodable, Sendable, LocaleCase, CustomTestStringConvertible {
        let locale: String
        let value: Double
        let fraction: Int?
        let expected: String
        let pending: Bool?
        var testDescription: String { "\(locale) \(value)" }
    }

    struct DateCase: Decodable, Sendable, LocaleCase, CustomTestStringConvertible {
        let locale: String
        let style: String
        let date: String
        let expected: String
        let pending: Bool?
        var testDescription: String { "\(locale) \(style) \(date)" }
    }

    struct DayHeader: Decodable, Sendable, LocaleCase, CustomTestStringConvertible {
        let locale: String
        let date: String
        let expected: String
        let pending: Bool?
        var testDescription: String { "\(locale) \(date)" }
    }

    struct Clock: Decodable, Sendable, CustomTestStringConvertible {
        enum Expected: Decodable, Sendable {
            case date(String)
            case days(Int)

            init(from decoder: Decoder) throws {
                let container = try decoder.singleValueContainer()
                if let days = try? container.decode(Int.self) { self = .days(days) } else { self = .date(try container.decode(String.self)) }
            }
        }

        let op: String
        let args: [Int]?
        let date: String?
        let months: Int?
        let from: String?
        let to: String?
        let expected: Expected
        var testDescription: String { op + " " + [date, from, to].compactMap { $0 }.joined(separator: " → ") + (args.map { " \($0)" } ?? "") }
    }

    let timeZone: String
    let referenceDay: String
    let constants: Constants
    let money: [Money]
    let number: [Number]
    let percent: [Percent]
    let date: [DateCase]
    let dayHeader: [DayHeader]
    let clock: [Clock]

    var localeCases: [any LocaleCase] { money + number + percent + date + dayHeader }
}

@Suite("spec/format.json")
struct FormatTests {
    @Test("Sabitler ve saat dilimi")
    func constants() throws {
        let fixture = try Spec.format()
        #expect(Fmt.minus == fixture.constants.minus)
        #expect(Fmt.nbsp == fixture.constants.nbsp)
        #expect(Fmt.hidden == fixture.constants.hidden)
        #expect(AppClock.calendar.timeZone.identifier == fixture.timeZone)
        #expect(WireFormat.timeZone.identifier == fixture.timeZone)
        #expect(WireFormat.dateString(AppClock.today).hasPrefix(fixture.referenceDay + "T00:00:00"))
    }

    @Test("Para (Fmt.money)", arguments: try Spec.format().money.filter(\.isEnforced))
    func money(_ c: FormatFixture.Money) throws {
        let sign: SignDisplay
        switch c.sign ?? "auto" {
        case "auto": sign = .auto
        case "always": sign = .always
        case "never": sign = .never
        default: Issue.record("Bilinmeyen sign: \(c.sign ?? "")"); return
        }
        let value = try dec(c.value)
        #expect(Fmt.money(value, currency: c.currency ?? "TRY", sign: sign, decimals: c.decimals ?? true,
                          locale: c.formatLocale) == c.expected)
    }

    @Test("Sayı (Fmt.number)", arguments: try Spec.format().number.filter(\.isEnforced))
    func number(_ c: FormatFixture.Number) throws {
        let value = try dec(c.value)
        #expect(Fmt.number(value, fraction: c.fraction ?? 2, locale: c.formatLocale) == c.expected)
    }

    @Test("Yüzde (Fmt.percent)", arguments: try Spec.format().percent.filter(\.isEnforced))
    func percent(_ c: FormatFixture.Percent) {
        #expect(Fmt.percent(c.value, fraction: c.fraction ?? 0, locale: c.formatLocale) == c.expected)
    }

    @Test("Tarih (Fmt)", arguments: try Spec.format().date.filter(\.isEnforced))
    func date(_ c: FormatFixture.DateCase) throws {
        let date = try isoDate(c.date)
        let locale = c.formatLocale
        let actual: String
        switch c.style {
        case "day": actual = Fmt.day(date, locale: locale)
        case "dayMonth": actual = Fmt.dayMonth(date, locale: locale)
        case "dayMonthYear": actual = Fmt.dayMonthYear(date, locale: locale)
        case "monthName": actual = Fmt.monthName(date, locale: locale)
        case "monthShort": actual = Fmt.monthShort(date, locale: locale)
        case "monthYear": actual = Fmt.monthYear(date, locale: locale)
        case "monthYearShort": actual = Fmt.monthYearShort(date, locale: locale)
        case "weekday": actual = Fmt.weekday(date, locale: locale)
        case "weekdayShort": actual = Fmt.weekdayShort(date, locale: locale)
        case "time": actual = Fmt.time(date, locale: locale)
        default: Issue.record("Bilinmeyen tarih biçimi: \(c.style)"); return
        }
        #expect(actual == c.expected)
    }

    @Test("Liste gün başlığı (Fmt.dayHeader)", arguments: try Spec.format().dayHeader.filter(\.isEnforced))
    func dayHeader(_ c: FormatFixture.DayHeader) throws {
        #expect(Fmt.dayHeader(try isoDate(c.date), locale: c.formatLocale) == c.expected)
    }

    @Test("AppClock", arguments: try Spec.format().clock)
    func clock(_ c: FormatFixture.Clock) throws {
        switch (c.op, c.expected) {
        case ("today", .date(let expected)):
            #expect(AppClock.today == (try isoDate(expected)))
        case ("date", .date(let expected)):
            let a = try #require(c.args)
            let date = a.count >= 5 ? AppClock.date(a[0], a[1], a[2], a[3], a[4]) : AppClock.date(a[0], a[1], a[2])
            #expect(date == (try isoDate(expected)))
        case ("startOfMonth", .date(let expected)):
            #expect(AppClock.startOfMonth(try isoDate(try #require(c.date))) == (try isoDate(expected)))
        case ("addMonths", .date(let expected)):
            let date = try isoDate(try #require(c.date))
            #expect(AppClock.addMonths(try #require(c.months), to: date) == (try isoDate(expected)))
        case ("daysBetween", .days(let expected)):
            let from = try isoDate(try #require(c.from))
            let to = try isoDate(try #require(c.to))
            #expect(AppClock.daysBetween(from, to) == expected)
        default:
            Issue.record("Bilinmeyen saat işlemi: \(c.op)")
        }
    }

    @Test("Bekleyen durum yok; her dilde en az bir para ve bir gün başlığı örneği var")
    func everyLocaleIsEnforced() throws {
        let fixture = try Spec.format()
        #expect(fixture.localeCases.allSatisfy { $0.pending != true })
        for language in ["tr", "en", "fr"] {
            #expect(fixture.money.contains { $0.locale.hasPrefix(language) }, "\(language) para örneği yok")
            #expect(fixture.dayHeader.contains { $0.locale.hasPrefix(language) }, "\(language) gün başlığı örneği yok")
        }
    }
}
