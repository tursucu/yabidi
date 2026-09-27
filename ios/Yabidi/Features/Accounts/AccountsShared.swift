import SwiftUI
import Charts

// MARK: - Eşitleme saati (yalnızca örnek veri)

/// Banka bağlantısı ve otomatik eşitleme henüz yok; gerçek modda saat gösterilmez. Örnek veride tasarımdaki son
/// eşitleme saati (09:41; gerçek saat daha erkense şimdi).
func acctSyncTime(_ store: AppStore) -> Date? {
    guard store.mode == .demo else { return nil }
    return min(AppClock.now, AppClock.date(2026, 9, 26, 9, 41))
}

// MARK: - Yatırım değer geçmişi (yalnızca örnek veri)

/// Hesap bazında değer geçmişi sunucuda tutulmuyor; gerçek modda grafik gösterilmez. Örnek veride tasarımdaki yatırım
/// hesabının hazır değerleri: Nisan–Temmuz 2026 sabit, son iki nokta sunucunun ay başı değeri ve bugünkü bakiye.
enum AcctDemoValueHistory {
    private static let earlierMonths: [UUID: [String]] = [
        MockData.ID.yatirim: ["30541.47", "31091.22", "30811.40", "31458.44"],
    ]

    static func points(for account: Account, in store: AppStore) -> [AcctTrendPoint]? {
        guard store.mode == .demo, let earlier = earlierMonths[account.id],
              let monthStart = store.accountStat(account.id)?.monthStartValue else { return nil }
        let posix = Locale(identifier: "en_US_POSIX")
        let values = earlier.compactMap { Decimal(string: $0, locale: posix) } + [monthStart, account.balance]
        let first = AppClock.addMonths(-(values.count - 1), to: store.currentMonth)
        return values.enumerated().map { i, value in
            AcctTrendPoint(index: i, month: AppClock.addMonths(i, to: first), value: value)
        }
    }
}

// MARK: - Net değer / değer geçmişi grafiği

struct AcctTrendPoint: Identifiable, Hashable {
    let index: Int
    let month: Date
    let value: Decimal
    var id: Int { index }
}

/// Alan + çizgi grafiği: ana seri `primary` (alan %12), son noktada nokta ve tutar etiketi,
/// solda "15 bin ₺" ("$15K") biçiminde eksen. Gizli modda tutar etiketleri görünmez.
struct AcctTrendChart: View {
    @Environment(AppStore.self) private var store
    let points: [AcctTrendPoint]
    var currency: String = Fmt.defaultCurrency
    var height: CGFloat = 140
    /// Sesli özet ("Net değer, Nisan … ile Eylül … arasında yükseliyor.").
    let summary: String

    var body: some View {
        let ticks = Self.ticks(for: points.map { $0.value.doubleValue })
        Chart {
            ForEach(points) { p in
                AreaMark(x: .value(String(localized: .accountsChartAxisMonth), p.index), y: .value(String(localized: .accountsChartAxisValue), p.value.doubleValue))
                    .foregroundStyle(Color.ybPrimary.opacity(0.12))
                LineMark(x: .value(String(localized: .accountsChartAxisMonth), p.index), y: .value(String(localized: .accountsChartAxisValue), p.value.doubleValue))
                    .foregroundStyle(Color.ybPrimary)
                    .lineStyle(StrokeStyle(lineWidth: 2, lineCap: .round, lineJoin: .round))
            }
            RuleMark(y: .value(String(localized: .accountsChartZeroLine), 0))
                .foregroundStyle(Color.ybBorderStrong)
                .lineStyle(StrokeStyle(lineWidth: 1))
            if let last = points.last {
                PointMark(x: .value(String(localized: .accountsChartAxisMonth), last.index), y: .value(String(localized: .accountsChartAxisValue), last.value.doubleValue))
                    .symbol {
                        Circle()
                            .fill(Color.ybPrimary)
                            .frame(width: 10, height: 10)
                            .overlay(Circle().stroke(Color.ybSurface, lineWidth: 2))
                    }
                    .annotation(position: .topLeading, alignment: .trailing, spacing: 2) {
                        Text(store.money(last.value, currency: currency))
                            .font(.caption2.weight(.semibold))
                            .monospacedDigit()
                            .foregroundStyle(Color.ybText)
                    }
            }
        }
        .chartXScale(domain: 0...max(1, points.count - 1), range: .plotDimension(startPadding: 14, endPadding: 14))
        .chartYScale(domain: (ticks.first ?? 0)...(ticks.last ?? 1))
        .chartXAxis {
            AxisMarks(values: points.map(\.index)) { value in
                AxisValueLabel {
                    if let i = value.as(Int.self), points.indices.contains(i) {
                        Text(Fmt.monthShort(points[i].month))
                            .font(.caption2)
                            .foregroundStyle(Color.ybTextSecondary)
                    }
                }
            }
        }
        .chartYAxis {
            AxisMarks(position: .leading, values: ticks) { value in
                AxisGridLine(stroke: StrokeStyle(lineWidth: 1))
                    .foregroundStyle(Color.ybBorder)
                AxisValueLabel {
                    Text(store.amountsHidden ? "" : acctAxisMoney(value.as(Double.self) ?? 0, currency: currency))
                        .font(.caption2)
                        .monospacedDigit()
                        .foregroundStyle(Color.ybTextSecondary)
                }
            }
        }
        .frame(height: height)
        .accessibilityLabel(store.amountsHidden ? String(localized: .accountsChartHiddenA11y) : summary)
    }

    /// 0'ı içeren, iki aralıklı "yuvarlak" eksen değerleri (ör. 0 · 15 bin · 30 bin).
    static func ticks(for values: [Double]) -> [Double] {
        let lo = min(0, values.min() ?? 0)
        let hi = max(0, values.max() ?? 0)
        let step = niceStep(max(hi - lo, 1) / 2)
        let start = (lo / step).rounded(.down) * step
        var end = (hi / step).rounded(.up) * step
        if end <= start { end = start + step }
        return Array(stride(from: start, through: end + step / 2, by: step))
    }

    private static func niceStep(_ raw: Double) -> Double {
        let magnitude = pow(10, floor(log10(raw)))
        let f = raw / magnitude
        let nice: Double = f <= 1 ? 1 : f <= 1.5 ? 1.5 : f <= 2 ? 2 : f <= 2.5 ? 2.5 : f <= 3 ? 3 : f <= 5 ? 5 : f <= 7.5 ? 7.5 : 10
        return nice * magnitude
    }
}

/// Eksen etiketi: "0", "15 bin ₺", "7,5 bin ₺", "1,2 mn ₺" (tr); diğer dillerde yerel ayarın kısa para biçimi ("$15K").
func acctAxisMoney(_ value: Double, currency: String? = nil) -> String {
    if value == 0 { return "0" }
    let code = currency ?? Fmt.defaultCurrency
    guard L10n.isTurkish else { return ChartAxis.money(value, currency: code) }
    let sign = value < 0 ? Fmt.minus : ""
    let a = abs(value)
    let symbol = Fmt.symbol(for: code)
    func scaled(_ unit: Double) -> String {
        let v = a / unit
        return Fmt.number(Decimal(v), fraction: v.rounded() == v ? 0 : 1)
    }
    if a >= 1_000_000 { return sign + String(localized: .accountsChartAxisMillions(currencySymbol: symbol, scaledAmount: scaled(1_000_000))) }
    if a >= 1_000 { return sign + String(localized: .accountsChartAxisThousands(currencySymbol: symbol, scaledAmount: scaled(1_000))) }
    return sign + Fmt.number(Decimal(a), fraction: 0) + Fmt.nbsp + symbol
}

// MARK: - Tutar girişi

/// Tutar metnini yerel ayarın ayırıcılarıyla çözer (`AmountParser`): tr "8.742,30", "40.000"; en "8,742.30", "1,250" →
/// Decimal (kuruşa yuvarlanır). Geçersizse nil.
func acctParseAmount(_ raw: String) -> Decimal? {
    AmountParser.parse(raw)?.rounded(2)
}

/// Tutar alanının başlangıç metni: 17080 → "17.080,00" (tr), "17,080.00" (en); değer yoksa boş.
func acctAmountFieldText(_ value: Decimal?) -> String {
    guard let value else { return "" }
    return Fmt.number(value)
}

// MARK: - Türkçe ekler ve günler

/// Sayının okunuşunun son kelimesine göre 3. tekil iyelik eki: 1’i, 2’si, 3’ü, 6’sı, 9’u, 10’u, 40’ı, 100’ü.
func acctPossessiveSuffix(_ number: Int) -> String {
    let n = abs(number)
    if n == 0 { return "’ı" }
    if n % 1_000_000 == 0 { return "’u" }
    if n % 1_000 == 0 { return "’i" }
    if n % 100 == 0 { return "’ü" }
    let units = n % 10
    if units != 0 { return ["", "’i", "’si", "’ü", "’ü", "’i", "’sı", "’si", "’i", "’u"][units] }
    return ["", "’u", "’si", "’u", "’ı", "’si", "’ı", "’i", "’i", "’ı"][(n % 100) / 10]
}

/// "Ayın 12’si" (tr), "Day 12" (en). Türkçe iyelik eki yalnızca Türkçede.
func acctDayOfMonthText(_ day: Int) -> String {
    let number = Fmt.number(Decimal(day), fraction: 0) + (L10n.isTurkish ? acctPossessiveSuffix(day) : "")
    return String(localized: .addAccountFormDayOfMonth(day: number))
}

// MARK: - Banka hesabı bilgileri

/// "Vadesiz", "Birikim" ya da "Döviz" (modelde alt tür yok; ad ve para biriminden çıkarılır). Döviz, tabandan
/// (`Fmt.defaultCurrency`) farklı birimdeki hesaptır.
func acctBankType(_ account: Account) -> String {
    if account.currency != Fmt.defaultCurrency { return String(localized: .accountBankTypeForeignCurrency) }
    let name = account.name.lowercased(with: Fmt.locale)
    if ["birikim", "saving", "épargne"].contains(where: { name.contains($0) }) { return String(localized: .accountBankTypeSavings) }
    return String(localized: .accountBankTypeChecking)
}

/// Hesap numarası IBAN biçiminde mi gösterilir: yalnızca Türkiye'deki kullanıcının TL hesabı (Türk IBAN'ı). ABD ve
/// Kanada'da IBAN kullanılmaz; orada "•••• 5530".
func acctShowsIBAN(_ account: Account, store: AppStore) -> Bool {
    let country = store.country.isEmpty ? (Locale.current.region?.identifier ?? "") : store.country
    return account.currency == "TRY" && country == "TR"
}

/// "TR•• •••• •••• 5530" (Türk IBAN'ı) ya da "•••• 5530".
func acctMaskedAccountNumber(_ lastFour: String, iban: Bool) -> String {
    (iban ? "TR•• •••• •••• " : "•••• ") + lastFour
}

/// Hesaba özgü, sağlama basamakları doğru örnek IBAN (yalnızca örnek veri; gerçek modda IBAN tutulmaz, son 4 hane
/// hesabınki).
func acctMockIBAN(for account: Account) -> String {
    let bankCodes = ["ziraat": "00010", "halkbank": "00012", "vakıf": "00015", "akbank": "00046", "garanti": "00062",
                     "iş": "00064", "yapı kredi": "00067", "enpara": "00111", "qnb": "00111", "deniz": "00134"]
    let institution = account.institution.lowercased(with: Fmt.locale)
    let bankCode = bankCodes.first { institution.contains($0.key) }?.value
        ?? String(format: "%05d", institution.unicodeScalars.reduce(0) { ($0 * 31 + Int($1.value)) % 1000 })
    let seed = account.id.uuidString.compactMap(\.hexDigitValue).map { String($0 % 10) }.joined()
    let lastFour = (account.lastFour ?? "0000").filter(\.isNumber)
    let accountNumber = String((seed + "000000000000").prefix(16 - lastFour.count)) + lastFour
    let bban = bankCode + "0" + accountNumber
    // Sağlama: BBAN + "TR00" (T=29, R=27) mod 97
    var remainder = 0
    for ch in bban + "292700" {
        guard let d = ch.wholeNumberValue else { continue }
        remainder = (remainder * 10 + d) % 97
    }
    return "TR" + String(format: "%02d", 98 - remainder) + bban
}

// MARK: - Düzenleme ve arşiv (hesap ve borç detayı ortak)

/// Düzenleme sayfasının başlığı hesap türüne göre.
func acctEditTitle(_ kind: AccountKind) -> String {
    switch kind {
    case .creditCard: String(localized: .accountEditTitleCard)
    case .loan: String(localized: .accountEditTitleLoan)
    case .person: String(localized: .accountEditTitleDebt)
    default: String(localized: .accountEditTitleAccount)
    }
}

/// Kayıttan sonraki bant metni.
func acctUpdatedToast(_ kind: AccountKind) -> String {
    switch kind {
    case .creditCard: String(localized: .accountToastCardUpdated)
    case .loan: String(localized: .accountToastLoanUpdated)
    case .person: String(localized: .accountToastDebtUpdated)
    default: String(localized: .accountToastAccountUpdated)
    }
}

extension View {
    /// "Arşivle" onayı. Hesap silinmez, sunucuda arşivlenir; listelerden, toplamlardan ve borç planından çıkar.
    /// Sunucu onaylayınca `onArchived` çağrılır (detay ekranı geri döner), bant "Geri al" ile arşivden çıkarır.
    func acctArchiveDialog(_ account: Account, isPresented: Binding<Bool>, store: AppStore, router: Router,
                           onArchived: @escaping () -> Void) -> some View {
        let isOpenDebt = account.isLiability && !(store.debtStatus(account.id)?.isClosed ?? true)
        return ybConfirmDialog(Text(.accountArchiveDialogTitle(accountName: account.name)), isPresented: isPresented,
                               message: isOpenDebt
                                   ? Text(.accountArchiveDialogMessageDebt)
                                   : Text(.accountArchiveDialogMessage),
                               confirmTitle: .accountArchive, systemImage: "archivebox") {
            let id = account.id
            Task {
                guard await router.perform({ try await store.perform(.setAccountArchived(id: id, archived: true)) }) else { return }
                onArchived()
                router.showToast(account.isLiability ? String(localized: .accountToastDebtArchived) : String(localized: .accountToastAccountArchived), undo: router.undo {
                    try await store.perform(.setAccountArchived(id: id, archived: false))
                })
            }
        }
    }
}
