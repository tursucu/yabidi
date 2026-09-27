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
/// solda "15 bin ₺" biçiminde eksen. Gizli modda tutar etiketleri görünmez.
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
                AreaMark(x: .value("Ay", p.index), y: .value("Değer", p.value.doubleValue))
                    .foregroundStyle(Color.ybPrimary.opacity(0.12))
                LineMark(x: .value("Ay", p.index), y: .value("Değer", p.value.doubleValue))
                    .foregroundStyle(Color.ybPrimary)
                    .lineStyle(StrokeStyle(lineWidth: 2, lineCap: .round, lineJoin: .round))
            }
            RuleMark(y: .value("Sıfır", 0))
                .foregroundStyle(Color.ybBorderStrong)
                .lineStyle(StrokeStyle(lineWidth: 1))
            if let last = points.last {
                PointMark(x: .value("Ay", last.index), y: .value("Değer", last.value.doubleValue))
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
        .accessibilityLabel(store.amountsHidden ? "Grafik, tutarlar gizli." : summary)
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

/// Eksen etiketi: "0", "15 bin ₺", "7,5 bin ₺", "1,2 mn ₺".
func acctAxisMoney(_ value: Double, currency: String = Fmt.defaultCurrency) -> String {
    if value == 0 { return "0" }
    let sign = value < 0 ? Fmt.minus : ""
    let a = abs(value)
    let symbol = Fmt.symbol(for: currency)
    func scaled(_ unit: Double) -> String {
        let v = a / unit
        return Fmt.number(Decimal(v), fraction: v.rounded() == v ? 0 : 1)
    }
    if a >= 1_000_000 { return sign + scaled(1_000_000) + " mn" + Fmt.nbsp + symbol }
    if a >= 1_000 { return sign + scaled(1_000) + " bin" + Fmt.nbsp + symbol }
    return sign + Fmt.number(Decimal(a), fraction: 0) + Fmt.nbsp + symbol
}

// MARK: - Tutar girişi

/// Türkçe tutar metnini çözer: "8.742,30", "8742,30", "8742.30", "40.000" → Decimal. Geçersizse nil.
func acctParseAmount(_ raw: String) -> Decimal? {
    var s = raw
    for token in ["₺", "$", "€", "£", "TL", "TRY", " ", Fmt.nbsp, "\u{202F}"] {
        s = s.replacingOccurrences(of: token, with: "")
    }
    s = s.replacingOccurrences(of: Fmt.minus, with: "-")
    guard !s.isEmpty else { return nil }
    if s.contains(",") {
        // Türkçe: nokta binlik, virgül ondalık.
        s = s.replacingOccurrences(of: ".", with: "").replacingOccurrences(of: ",", with: ".")
    } else if s.filter({ $0 == "." }).count > 1 {
        s = s.replacingOccurrences(of: ".", with: "")
    } else if let dot = s.firstIndex(of: "."), s[s.index(after: dot)...].count == 3 {
        // "40.000" → binlik ayırıcı
        s = s.replacingOccurrences(of: ".", with: "")
    }
    var body = Substring(s)
    if body.hasPrefix("-") { body = body.dropFirst() }
    let parts = body.split(separator: ".", omittingEmptySubsequences: false)
    guard parts.count <= 2, !(parts.first ?? "").isEmpty || parts.count == 2 else { return nil }
    let isDigits: (Substring) -> Bool = { $0.allSatisfy { $0 >= "0" && $0 <= "9" } }
    guard parts.allSatisfy(isDigits), parts.contains(where: { !$0.isEmpty }) else { return nil }
    return Decimal(string: s, locale: Locale(identifier: "en_US_POSIX"))?.rounded(2)
}

/// Tutar alanının başlangıç metni: 17080 → "17.080,00"; değer yoksa boş.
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

/// "Ayın 12’si"
func acctDayOfMonthText(_ day: Int) -> String {
    "Ayın \(day)" + acctPossessiveSuffix(day)
}

// MARK: - Banka hesabı bilgileri

/// "Vadesiz", "Birikim" ya da "Döviz" (modelde alt tür yok; ad ve para biriminden çıkarılır). Döviz, tabandan
/// (`Fmt.defaultCurrency`) farklı birimdeki hesaptır.
func acctBankType(_ account: Account) -> String {
    if account.currency != Fmt.defaultCurrency { return "Döviz" }
    let name = account.name.lowercased(with: Fmt.locale)
    if name.contains("birikim") || name.contains("saving") { return "Birikim" }
    return "Vadesiz"
}

/// "TR•• •••• •••• 5530"
func acctMaskedIBAN(_ lastFour: String) -> String {
    "TR•• •••• •••• " + lastFour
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
    case .creditCard: "Kartı düzenle"
    case .loan: "Krediyi düzenle"
    case .person: "Borcu düzenle"
    default: "Hesabı düzenle"
    }
}

/// Kayıttan sonraki bant metni.
func acctUpdatedToast(_ kind: AccountKind) -> String {
    switch kind {
    case .creditCard: "Kart güncellendi"
    case .loan: "Kredi güncellendi"
    case .person: "Borç güncellendi"
    default: "Hesap güncellendi"
    }
}

extension View {
    /// "Arşivle" onayı. Hesap silinmez, sunucuda arşivlenir; listelerden, toplamlardan ve borç planından çıkar.
    /// Sunucu onaylayınca `onArchived` çağrılır (detay ekranı geri döner), bant "Geri al" ile arşivden çıkarır.
    func acctArchiveDialog(_ account: Account, isPresented: Binding<Bool>, store: AppStore, router: Router,
                           onArchived: @escaping () -> Void) -> some View {
        let isOpenDebt = account.isLiability && !(store.debtStatus(account.id)?.isClosed ?? true)
        return ybConfirmDialog(Text("“\(account.name)” arşivlensin mi?"), isPresented: isPresented,
                               message: isOpenDebt
                                   ? Text("Borç planından ve listelerden kalkar; net değer ve plan buna göre değişir. Geçmiş hareketlerin silinmez.")
                                   : Text("Hesap listelerden kalkar; geçmiş hareketlerin silinmez."),
                               confirmTitle: "Arşivle", systemImage: "archivebox") {
            let id = account.id
            Task {
                guard await router.perform({ try await store.perform(.setAccountArchived(id: id, archived: true)) }) else { return }
                onArchived()
                router.showToast(account.isLiability ? "Borç arşivlendi" : "Hesap arşivlendi", undo: router.undo {
                    try await store.perform(.setAccountArchived(id: id, archived: false))
                })
            }
        }
    }
}
