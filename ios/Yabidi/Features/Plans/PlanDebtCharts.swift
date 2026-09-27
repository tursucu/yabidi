import SwiftUI
import Charts

// MARK: - Kapanış planı (zaman çizelgesi)

/// `YbDebts` · Kapanış planı: her borç için bugünden kapanış ayına bir ilerleme çubuğu. Gri iz planın süresi, mavi dolgu
/// ödenen kısım (başlangıç borcuna göre; ödeme yapıldıkça ilerler). Uçta, kapanana kadar içi boş hedef noktası ve
/// kapanış ayı ("Oca 2035"); borç kapanınca yeşil onay. En çok 10 yıl gösterilir; daha uzak kapanışta iz sona dayar,
/// uçta devam oku. İki yıla kadar ay sütunları "Eki, Kas…" etiketli ve ay sınırlarında dikey ızgara; daha uzun
/// planlarda eksen yılları gösterir.
struct PlanPayoffTimelineChart: View {
    struct Row: Identifiable {
        let id: UUID
        let name: String
        /// Kapanış ayı (1 = önümüzdeki ay). Planda kapanmıyorsa nil.
        let month: Int?
        /// Ödenen oran (0…1), sunucudan (başlangıç borcuna göre).
        var paid: Double = 0
        /// Borç kapandı (onay gösterilir).
        var closed: Bool = false
    }

    let rows: [Row]
    let months: Int

    /// Gösterilen en uzun süre (10 yıl).
    private static let maxMonths = 120

    /// Gösterilen ay sayısı: kapanışı kapsayan sabit ölçek (1, 2, 5 ya da 10 yıl). Ölçek kapanışa tam oturmadığı için
    /// bütçe değişince çubuk kısalıp uzar; 10 yıldan uzun kapanış pencerenin sonunda okla gösterilir.
    private var total: Int {
        let needed = max(1, months, rows.compactMap(\.month).max() ?? 1)
        return [12, 24, 60].first { needed <= $0 } ?? Self.maxMonths
    }

    /// İki yıldan uzun planlarda eksen yıl gösterir; aylık ızgara çok sıklaşırdı.
    private var yearly: Bool { total > 24 }

    private var labelStride: Int { total <= 8 ? 1 : Int((Double(total) / 8).rounded(.up)) }

    /// Kapanış tarihi yazısı için çizelgenin sağında bırakılan pay (ay cinsinden).
    private var trailingRoom: Double { Double(total) * 0.24 + 1 }

    private func key(_ row: Row) -> String { row.id.uuidString }

    private func end(of month: Int) -> Double { Double(min(month, total)) - 0.08 }

    private func payoffDate(_ month: Int) -> Date { AppClock.addMonths(month, to: AppClock.today) }

    /// Kapanan borç tam dolu; diğerlerinde ödenen oran (0…1).
    private func progress(_ row: Row) -> Double { isDone(row) ? 1 : min(max(row.paid, 0), 1) }

    private func isDone(_ row: Row) -> Bool { row.closed || row.paid >= 0.999 }

    var body: some View {
        Chart {
            ForEach(rows) { row in
                // İz: planın süresi (kapanış ayına kadar; planda kapanmıyorsa pencerenin sonuna kadar).
                BarMark(xStart: .value(String(localized: .debtsChartTimelineStartLabel), 0.0),
                        xEnd: .value(String(localized: .debtsChartTimelineEndLabel), row.month.map(end(of:)) ?? Double(total)),
                        y: .value(String(localized: .debtsChartTimelineDebtLabel), key(row)),
                        height: .fixed(14))
                    .foregroundStyle(Color.ybSurface2)
                    .cornerRadius(7)
                if let month = row.month {
                    // Dolgu: ödenen kısım; ödeme yapıldıkça uca doğru ilerler.
                    if progress(row) > 0 {
                        BarMark(xStart: .value(String(localized: .debtsChartTimelineStartLabel), 0.0),
                                xEnd: .value(String(localized: .debtsChartTimelinePayoffLabel), end(of: month) * progress(row)),
                                y: .value(String(localized: .debtsChartTimelineDebtLabel), key(row)),
                                height: .fixed(14))
                            .foregroundStyle(Color.ybPrimary)
                            .cornerRadius(7)
                    }
                    PointMark(x: .value(String(localized: .debtsChartTimelinePayoffLabel), end(of: month)), y: .value(String(localized: .debtsChartTimelineDebtLabel), key(row)))
                        .symbol {
                            if isDone(row) { PlanCheckDot() } else if month > total { PlanContinueDot() } else { PlanTargetDot() }
                        }
                        .annotation(position: .trailing, alignment: .leading, spacing: 4) {
                            Text(Fmt.monthYearShort(payoffDate(month)))
                                .font(.caption2.weight(.semibold))
                                .foregroundStyle(Color.ybTextSecondary)
                                .fixedSize()
                        }
                }
            }
        }
        .chartXScale(domain: 0...(Double(total) + trailingRoom))
        .chartXAxis {
            AxisMarks(values: gridValues) { _ in
                AxisGridLine(stroke: StrokeStyle(lineWidth: 1))
                    .foregroundStyle(Color.ybBorder)
            }
            AxisMarks(values: labelCenters) { value in
                AxisValueLabel {
                    if let center = value.as(Double.self) {
                        Text(axisLabel(center))
                            .font(.caption2)
                            .foregroundStyle(Color.ybTextSecondary)
                    }
                }
            }
        }
        .chartYAxis {
            AxisMarks(position: .leading) { value in
                AxisValueLabel {
                    if let id = value.as(String.self) {
                        Text(name(for: id))
                            .font(.system(size: 12, weight: .semibold))
                            .foregroundStyle(Color.ybText)
                            .lineLimit(1)
                    }
                }
            }
        }
        .frame(height: CGFloat(max(rows.count, 1)) * 34 + 24)
        .accessibilityElement(children: .ignore)
        .accessibilityLabel(accessibilitySummary)
    }

    /// Yıl sınırları (ocak ayları): uzun planlarda ızgara ve etiketler bunlarda.
    private var januaries: [Int] {
        (1...total).filter { AppClock.calendar.component(.month, from: payoffDate($0)) == 1 }
    }

    private var gridValues: [Double] {
        guard yearly else { return Array(0...total).map(Double.init) }
        return ([0] + januaries + [total]).map(Double.init)
    }

    private var labelCenters: [Double] {
        guard yearly else { return stride(from: 1, through: total, by: labelStride).map { Double($0) - 0.5 } }
        // Çok yıllı planlarda her yılı yazmaya yer yoksa atlayarak (en çok ~8 etiket).
        let years = januaries
        let step = max(1, Int((Double(years.count) / 8).rounded(.up)))
        return stride(from: 0, to: years.count, by: step).map { Double(years[$0]) }
    }

    private func axisLabel(_ value: Double) -> String {
        if yearly {
            return String(AppClock.calendar.component(.year, from: payoffDate(Int(value.rounded()))))
        }
        return Fmt.monthShort(payoffDate(Int((value + 0.5).rounded())))
    }

    private func name(for key: String) -> String {
        rows.first { $0.id.uuidString == key }?.name ?? ""
    }

    private var accessibilitySummary: String {
        let parts = rows.map { row -> String in
            guard let month = row.month else { return String(localized: .debtsChartTimelineNotPaidOffAccessibility(debtName: row.name)) }
            return String(localized: .debtsChartTimelineRowAccessibility(
                debtName: row.name, payoffMonth: Fmt.monthYearShort(AppClock.addMonths(month, to: AppClock.today))))
        }
        return String(localized: .debtsChartTimelineSummaryAccessibility(debtList: parts.joined(separator: ", ")))
    }
}

private struct PlanCheckDot: View {
    var body: some View {
        ZStack {
            Circle().fill(Color.ybPositive)
            Image(systemName: "checkmark")
                .font(.system(size: 7, weight: .black))
                .foregroundStyle(Color.ybSurface)
        }
        .frame(width: 14, height: 14)
    }
}

/// Kapanış hedefi (borç henüz kapanmadı): içi boş, `primary` çerçeveli nokta.
private struct PlanTargetDot: View {
    var body: some View {
        Circle()
            .fill(Color.ybSurface)
            .overlay(Circle().strokeBorder(Color.ybPrimary, lineWidth: 2.5))
            .frame(width: 14, height: 14)
    }
}

/// Kapanış gösterilen 10 yılın ötesinde: çubuk sona dayanır, onay yerine devam oku.
private struct PlanContinueDot: View {
    var body: some View {
        ZStack {
            Circle().fill(Color.ybPrimary)
            Image(systemName: "arrow.right")
                .font(.system(size: 7, weight: .black))
                .foregroundStyle(Color.ybSurface)
        }
        .frame(width: 14, height: 14)
    }
}

// MARK: - Kalan borç (plan boyunca)

/// Toplam borç kartındaki eğri: bugünkü toplam borcun seçili yöntem ve bütçeyle ay ay azalışı (sunucunun
/// `totalBalance` serisi), kapanış ayında sıfır. Bütçe değişince eğim ve bitiş ayı değişir. Tutar yazmaz (gizli
/// modda da güvenli); eksende "Şimdi" ve kapanış ayı.
struct PlanBalanceChart: View {
    let values: [Decimal]

    private struct Point: Identifiable {
        let month: Int
        let value: Double
        var id: Int { month }
    }

    private var points: [Point] { values.enumerated().map { Point(month: $0.offset, value: $0.element.doubleValue) } }
    private var lastIndex: Int { max(values.count - 1, 1) }

    var body: some View {
        let pts = points
        let top = max(pts.map(\.value).max() ?? 0, 1)
        Chart {
            ForEach(pts) { p in
                AreaMark(x: .value(String(localized: .debtsChartStrategyMonthLabel), p.month),
                         y: .value(String(localized: .debtsTotalDebt), p.value))
                    .foregroundStyle(Color.ybPrimary.opacity(0.12))
                    .interpolationMethod(.monotone)
                LineMark(x: .value(String(localized: .debtsChartStrategyMonthLabel), p.month),
                         y: .value(String(localized: .debtsTotalDebt), p.value))
                    .foregroundStyle(Color.ybPrimary)
                    .lineStyle(StrokeStyle(lineWidth: 2, lineCap: .round, lineJoin: .round))
                    .interpolationMethod(.monotone)
            }
            if let last = pts.last {
                PointMark(x: .value(String(localized: .debtsChartStrategyMonthLabel), last.month),
                          y: .value(String(localized: .debtsTotalDebt), last.value))
                    .symbol { PlanEndDot(color: .ybPositive, size: 10) }
            }
        }
        .chartXScale(domain: 0...lastIndex)
        .chartYScale(domain: 0...top)
        .chartYAxis(.hidden)
        .chartXAxis {
            AxisMarks(values: [0, lastIndex]) { value in
                AxisValueLabel(anchor: value.as(Int.self) == 0 ? .topLeading : .topTrailing) {
                    if let i = value.as(Int.self) {
                        Text(i == 0 ? String(localized: .debtsChartStrategyNowTick)
                                    : Fmt.monthYearShort(AppClock.addMonths(i, to: AppClock.today)))
                            .font(.caption2)
                            .foregroundStyle(Color.ybTextSecondary)
                    }
                }
            }
        }
        .frame(height: 84)
        .accessibilityHidden(true) // Kart toplam borcu ve borçsuz tahminini zaten söylüyor.
    }
}

// MARK: - Çığ ve Kartopu (birikimli faiz)

/// İki yöntemin birikimli faiz çizgileri: Çığ ana seri (`primary` + alan), Kartopu kesikli `chart-neutral`; uçlarda toplamlar.
struct PlanStrategyChart: View {
    let avalanche: [Decimal]
    let snowball: [Decimal]
    let avalancheLabel: String
    let snowballLabel: String
    var hidden = false

    private struct Point: Identifiable {
        let month: Int
        let value: Double
        var id: Int { month }
    }

    private var lastIndex: Int { max(avalanche.count, snowball.count, 2) - 1 }

    private func points(_ values: [Decimal]) -> [Point] {
        guard !values.isEmpty else { return [] }
        return (0...lastIndex).map { i in Point(month: i, value: values[min(i, values.count - 1)].doubleValue) }
    }

    private var xTicks: [Int] {
        let step = lastIndex <= 10 ? 2 : Int((Double(lastIndex) / 5).rounded(.up))
        return Array(stride(from: 0, through: lastIndex, by: max(step, 1)))
    }

    var body: some View {
        let av = points(avalanche)
        let sb = points(snowball)
        let avLast = av.last?.value ?? 0
        let sbLast = sb.last?.value ?? 0
        let step = Self.niceStep(max(avLast, sbLast))
        let snowballOnTop = sbLast >= avLast

        Chart {
            ForEach(av) { p in
                AreaMark(x: .value(String(localized: .debtsChartStrategyMonthLabel), p.month), y: .value(String(localized: .debtsChartStrategyInterestLabel), p.value))
                    .foregroundStyle(Color.ybPrimary.opacity(0.12))
                    .interpolationMethod(.monotone)
            }
            ForEach(sb) { p in
                LineMark(x: .value(String(localized: .debtsChartStrategyMonthLabel), p.month), y: .value(String(localized: .debtsChartStrategyInterestLabel), p.value), series: .value(String(localized: .debtsChartStrategySeriesLabel), String(localized: .debtsStrategySnowball)))
                    .foregroundStyle(Color.ybChartNeutral)
                    .lineStyle(StrokeStyle(lineWidth: 2, lineCap: .round, dash: [4, 4]))
                    .interpolationMethod(.monotone)
            }
            ForEach(av) { p in
                LineMark(x: .value(String(localized: .debtsChartStrategyMonthLabel), p.month), y: .value(String(localized: .debtsChartStrategyInterestLabel), p.value), series: .value(String(localized: .debtsChartStrategySeriesLabel), String(localized: .debtsStrategyAvalanche)))
                    .foregroundStyle(Color.ybPrimary)
                    .lineStyle(StrokeStyle(lineWidth: 2, lineCap: .round, lineJoin: .round))
                    .interpolationMethod(.monotone)
            }
            PointMark(x: .value(String(localized: .debtsChartStrategyMonthLabel), lastIndex), y: .value(String(localized: .debtsChartStrategyInterestLabel), sbLast))
                .symbol { PlanEndDot(color: .ybChartNeutral, size: 9) }
                .annotation(position: snowballOnTop ? .top : .bottom, alignment: .trailing, spacing: 6) {
                    Text(snowballLabel)
                        .font(.caption2)
                        .monospacedDigit()
                        .foregroundStyle(Color.ybTextSecondary)
                }
            PointMark(x: .value(String(localized: .debtsChartStrategyMonthLabel), lastIndex), y: .value(String(localized: .debtsChartStrategyInterestLabel), avLast))
                .symbol { PlanEndDot(color: .ybPrimary, size: 11) }
                .annotation(position: snowballOnTop ? .bottom : .top, alignment: .trailing, spacing: 6) {
                    Text(avalancheLabel)
                        .font(.caption2.weight(.semibold))
                        .monospacedDigit()
                        .foregroundStyle(Color.ybText)
                }
        }
        .chartXScale(domain: 0...lastIndex)
        .chartYScale(domain: 0...(step * 2))
        .chartXAxis {
            AxisMarks(values: xTicks) { value in
                AxisValueLabel {
                    if let i = value.as(Int.self) {
                        Text(i == 0 ? String(localized: .debtsChartStrategyNowTick) : Fmt.monthShort(AppClock.addMonths(i, to: AppClock.today)))
                            .font(.caption2)
                            .foregroundStyle(Color.ybTextSecondary)
                    }
                }
            }
        }
        .chartYAxis {
            AxisMarks(position: .leading, values: [0, step, step * 2]) { value in
                AxisGridLine(stroke: StrokeStyle(lineWidth: 1))
                    .foregroundStyle(Color.ybBorder)
                AxisValueLabel {
                    if let v = value.as(Double.self) {
                        Text(yLabel(v))
                            .font(.caption2)
                            .foregroundStyle(Color.ybTextSecondary)
                    }
                }
            }
        }
        .frame(height: 176)
    }

    /// Türkçe ve TRY'de tasarımdaki "5 bin ₺"; diğerlerinde yerel ayarın kısa para biçimi (`ChartAxis.money`: "$5K").
    private func yLabel(_ value: Double) -> String {
        if hidden { return value == 0 ? "0" : "" }
        if value == 0 { return "0" }
        guard L10n.isTurkish, Fmt.defaultCurrency == "TRY" else { return ChartAxis.money(value) }
        let symbol = Fmt.symbol(for: Fmt.defaultCurrency)
        if value >= 1000 {
            let thousands = Decimal(value / 1000).rounded(1)
            return Fmt.number(thousands, fraction: PlanText.hasFraction(thousands) ? 1 : 0) + " bin " + symbol
        }
        return Fmt.number(Decimal(value).rounded(0), fraction: 0) + " " + symbol
    }

    /// Ekseni iki eşit aralığa bölen "yuvarlak" adım (5.918 → 4.000; 8.106 → 5.000).
    static func niceStep(_ maxValue: Double) -> Double {
        let raw = max(maxValue, 1) / 2
        let magnitude = pow(10, floor(log10(raw)))
        for m in [1.0, 2.0, 2.5, 4.0, 5.0, 10.0] where m * magnitude >= raw {
            return m * magnitude
        }
        return 10 * magnitude
    }
}

private struct PlanEndDot: View {
    let color: Color
    let size: CGFloat
    var body: some View {
        Circle()
            .fill(color)
            .overlay(Circle().stroke(Color.ybSurface, lineWidth: 2))
            .frame(width: size, height: size)
    }
}

// MARK: - Lejant (`yb-legend`)

struct PlanStrategyLegend: View {
    var body: some View {
        HStack(spacing: 14) {
            HStack(spacing: 6) {
                PlanLegendLine(dashed: false)
                Text(.debtsStrategyAvalanche)
            }
            HStack(spacing: 6) {
                PlanLegendLine(dashed: true)
                Text(.debtsStrategySnowball)
            }
        }
        .font(.footnote)
        .foregroundStyle(.ybTextSecondary)
        .accessibilityHidden(true)
    }
}

private struct PlanLegendLine: View {
    let dashed: Bool
    var body: some View {
        PlanHorizontalLine()
            .stroke(dashed ? Color.ybChartNeutral : Color.ybPrimary,
                    style: StrokeStyle(lineWidth: 2, lineCap: dashed ? .butt : .round, dash: dashed ? [4, 3] : []))
            .frame(width: 14, height: 2)
    }
}

private struct PlanHorizontalLine: Shape {
    func path(in rect: CGRect) -> Path {
        var p = Path()
        p.move(to: CGPoint(x: rect.minX, y: rect.midY))
        p.addLine(to: CGPoint(x: rect.maxX, y: rect.midY))
        return p
    }
}
