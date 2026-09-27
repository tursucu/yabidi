import SwiftUI
import Charts

/// `YbReport`: dönem raporu — gelir/gider özeti, 6 aylık gelir-gider grafiği, kategori halkası,
/// birikimli harcama çizgisi ve en çok harcanan yerler. Hafta = son 7 gün, Ay = bu ay, Yıl = geçmiş aylar + bu ay.
struct ReportView: View {
    @Environment(AppStore.self) private var store
    @Environment(Router.self) private var router
    @Environment(\.accessibilityReduceMotion) private var reduceMotion
    @Environment(\.dynamicTypeSize) private var dynamicTypeSize
    @State private var period: HomeReportPeriod = .month

    var body: some View {
        let report = HomeReportSnapshot(store: store, period: period)
        YBPage {
            Picker(.reportPeriodLabel, selection: $period) {
                ForEach(HomeReportPeriod.allCases) { item in
                    Text(item.title).tag(item)
                }
            }
            .pickerStyle(.segmented)
            .labelsHidden()

            summaryCard(report)
            incomeExpenseCard(report)
            categoryCard(report)
            trendCard(report)

            YBSectionHeader(title: .reportMerchantsHeader)
            merchantList(report)
        }
        .animation(reduceMotion ? nil : .smooth(duration: 0.3), value: period)
        .navigationTitle(Text(verbatim: report.title))
        .navigationBarTitleDisplayMode(.inline)
        .toolbar {
            ToolbarItem(placement: .topBarTrailing) {
                Button {
                    router.tab = .assistant
                } label: {
                    Image(systemName: "sparkles")
                }
                .accessibilityLabel(.homeAskAssistant)
            }
        }
        .sensoryFeedback(.selection, trigger: period)
    }

    // MARK: - Özet

    private func summaryCard(_ report: HomeReportSnapshot) -> some View {
        Grid(alignment: .leading, horizontalSpacing: YBSpace.s3, verticalSpacing: YBSpace.s3) {
            GridRow {
                KVItem(label: String(localized: .commonIncome), value: store.money(report.income, sign: .always),
                       valueColor: report.income > 0 ? .ybPositive : .ybText)
                KVItem(label: String(localized: .commonExpense), value: store.money(-report.expense))
            }
            GridRow {
                KVItem(label: String(localized: .reportSummaryNet), value: store.money(report.net, sign: .always),
                       valueColor: report.net > 0 ? .ybPositive : .ybText)
                KVItem(label: String(localized: .reportSummarySavingsRate),
                       value: report.savingsRate.map { Fmt.percent($0 * 100) } ?? "—")
            }
        }
        .ybCard()
    }

    // MARK: - Gelir ve gider

    private func incomeExpenseCard(_ report: HomeReportSnapshot) -> some View {
        let ticks = HomeReportAxis.ticks(upTo: report.bars.map { max($0.income, $0.expense) }.max() ?? 0)
        let top = (ticks.last ?? 1) * 1.04
        let barWidth: CGFloat = report.bars.count > 8 ? 8 : 14
        let currentLabel = report.bars.last(where: \.isCurrent)?.label
        return VStack(alignment: .leading, spacing: YBSpace.s3) {
            cardHead(.reportIncomeExpenseTitle, caption: report.barCaption)
            HStack(spacing: 14) {
                legendSwatch(.ybPositive, .commonIncome)
                legendSwatch(.ybChartNeutral, .commonExpense)
            }
            .accessibilityHidden(true)
            Chart {
                ForEach(report.bars) { bar in
                    if bar.isCurrent {
                        RectangleMark(x: .value(String(localized: .reportPeriodLabel), bar.label),
                                      yStart: .value(String(localized: .reportChartAmountAxis), 0.0),
                                      yEnd: .value(String(localized: .reportChartAmountAxis), top),
                                      width: .ratio(0.86))
                            .foregroundStyle(Color.ybSurface2)
                            .clipShape(RoundedRectangle(cornerRadius: YBRadius.sm, style: .continuous))
                    }
                    BarMark(x: .value(String(localized: .reportPeriodLabel), bar.label), y: .value(String(localized: .reportChartAmountAxis), bar.income), width: .fixed(barWidth))
                        .position(by: .value(String(localized: .reportChartTypeAxis), "income"), axis: .horizontal, span: .fixed(barWidth * 2 + 2))
                        .foregroundStyle(Color.ybPositive)
                        .clipShape(UnevenRoundedRectangle(topLeadingRadius: 4, topTrailingRadius: 4, style: .continuous))
                    BarMark(x: .value(String(localized: .reportPeriodLabel), bar.label), y: .value(String(localized: .reportChartAmountAxis), bar.expense), width: .fixed(barWidth))
                        .position(by: .value(String(localized: .reportChartTypeAxis), "expense"), axis: .horizontal, span: .fixed(barWidth * 2 + 2))
                        .foregroundStyle(Color.ybChartNeutral)
                        .clipShape(UnevenRoundedRectangle(topLeadingRadius: 4, topTrailingRadius: 4, style: .continuous))
                }
                RuleMark(y: .value(String(localized: .reportChartAmountAxis), 0.0))
                    .foregroundStyle(Color.ybBorderStrong)
                    .lineStyle(StrokeStyle(lineWidth: 1))
            }
            .chartYScale(domain: 0...top)
            .chartYAxis { yAxis(ticks) }
            .chartXAxis {
                AxisMarks { value in
                    AxisValueLabel {
                        let label = value.as(String.self) ?? ""
                        Text(verbatim: label)
                            .font(.caption2.weight(label == currentLabel ? .semibold : .regular))
                            .foregroundStyle(label == currentLabel ? Color.ybText : Color.ybTextSecondary)
                    }
                }
            }
            .chartLegend(.hidden)
            .frame(height: 170)
            .accessibilityLabel(incomeExpenseSummary(report))
        }
        .ybCard()
    }

    private func incomeExpenseSummary(_ report: HomeReportSnapshot) -> Text {
        guard let current = report.bars.last(where: \.isCurrent) else { return Text(.reportIncomeExpenseTitle) }
        return Text(.reportIncomeExpenseA11ySummary(rangeCaption: report.barCaption, currentPeriodName: current.spokenLabel, income: spoken(Decimal(current.income)), expense: spoken(Decimal(current.expense))))
    }

    // MARK: - Kategoriler

    private func categoryCard(_ report: HomeReportSnapshot) -> some View {
        let layout = dynamicTypeSize.isAccessibilitySize
            ? AnyLayout(VStackLayout(alignment: .leading, spacing: YBSpace.s4))
            : AnyLayout(HStackLayout(spacing: YBSpace.s3))
        return VStack(alignment: .leading, spacing: YBSpace.s3) {
            cardHead(.settingsCategoriesTitle, caption: report.categoryCaption)
            if report.slices.isEmpty {
                Text(.reportCategoriesEmpty)
                    .font(.subheadline)
                    .foregroundStyle(.ybTextSecondary)
            } else {
                layout {
                    donut(report)
                    VStack(alignment: .leading, spacing: 6) {
                        ForEach(report.slices) { slice in
                            legendRow(slice)
                        }
                    }
                    .frame(maxWidth: .infinity, alignment: .leading)
                }
            }
        }
        .ybCard()
    }

    private func donut(_ report: HomeReportSnapshot) -> some View {
        Chart(report.slices) { slice in
            SectorMark(angle: .value(String(localized: .reportChartAmountAxis), slice.amount.doubleValue), innerRadius: .ratio(0.68), angularInset: 1)
                .foregroundStyle(slice.color)
        }
        .chartLegend(.hidden)
        .frame(width: 120, height: 120)
        .overlay {
            VStack(spacing: 0) {
                Text(.reportCategoriesTotal)
                    .font(.caption2)
                    .foregroundStyle(.ybTextSecondary)
                Text(verbatim: store.money(report.categoryTotal, decimals: false))
                    .font(.system(size: 15, weight: .semibold, design: .rounded))
                    .monospacedDigit()
                    .foregroundStyle(.ybText)
                    .lineLimit(1)
                    .minimumScaleFactor(0.7)
            }
            .frame(width: 72)
        }
        .accessibilityElement(children: .ignore)
        .accessibilityLabel(categorySummary(report))
    }

    private func categorySummary(_ report: HomeReportSnapshot) -> Text {
        let parts = report.slices.map { "\($0.name) \(spoken($0.amount))" }.joined(separator: ", ")
        return Text("\(report.categoryScope) \(spoken(report.categoryTotal)): \(parts).")
    }

    private func legendRow(_ slice: HomeReportSlice) -> some View {
        HStack(spacing: YBSpace.s2) {
            RoundedRectangle(cornerRadius: 3, style: .continuous)
                .fill(slice.color)
                .frame(width: 10, height: 10)
            Text(verbatim: slice.name)
                .lineLimit(1)
                .minimumScaleFactor(0.75)
                .frame(maxWidth: .infinity, alignment: .leading)
            Text(verbatim: store.money(slice.amount))
                .fontWeight(.semibold)
                .monospacedDigit()
                .lineLimit(1)
                .layoutPriority(1)
            Text(verbatim: Fmt.percent(slice.share * 100))
                .font(.footnote)
                .monospacedDigit()
                .foregroundStyle(.ybTextSecondary)
                .frame(minWidth: 30, alignment: .trailing)
                .layoutPriority(1)
        }
        .font(.subheadline)
        .foregroundStyle(.ybText)
        .accessibilityElement(children: .combine)
    }

    // MARK: - Birikimli harcama

    private func trendCard(_ report: HomeReportSnapshot) -> some View {
        let ticks = HomeReportAxis.ticks(upTo: report.series.flatMap(\.points).map(\.y).max() ?? 0)
        let top = ticks.last ?? 1
        return VStack(alignment: .leading, spacing: YBSpace.s3) {
            HStack(spacing: 14) {
                ForEach(Array(report.series.reversed())) { series in
                    legendLine(series)
                }
            }
            .accessibilityHidden(true)
            Chart {
                ForEach(report.series) { series in
                    ForEach(series.points) { point in
                        if series.isMain {
                            AreaMark(x: .value(String(localized: .reportChartDayAxis), point.x), y: .value(String(localized: .reportChartAmountAxis), point.y),
                                     series: .value(String(localized: .reportChartSeriesAxis), series.id), stacking: .unstacked)
                                .foregroundStyle(Color.ybPrimary.opacity(0.12))
                        }
                        LineMark(x: .value(String(localized: .reportChartDayAxis), point.x), y: .value(String(localized: .reportChartAmountAxis), point.y), series: .value(String(localized: .reportChartSeriesAxis), series.id))
                            .foregroundStyle(series.isMain ? Color.ybPrimary : Color.ybChartNeutral)
                            .lineStyle(series.isMain
                                       ? StrokeStyle(lineWidth: 2, lineCap: .round, lineJoin: .round)
                                       : StrokeStyle(lineWidth: 2, lineCap: .round, dash: [4, 4]))
                    }
                    if let last = series.points.last {
                        PointMark(x: .value(String(localized: .reportChartDayAxis), last.x), y: .value(String(localized: .reportChartAmountAxis), last.y))
                            .symbol {
                                Circle()
                                    .fill(series.isMain ? Color.ybPrimary : Color.ybChartNeutral)
                                    .overlay(Circle().stroke(Color.ybSurface, lineWidth: 2))
                                    .frame(width: series.isMain ? 10 : 8, height: series.isMain ? 10 : 8)
                            }
                            .annotation(position: series.isMain ? .bottomLeading : .topLeading, spacing: 2) {
                                Text(verbatim: store.money(last.value, decimals: false))
                                    .font(.caption2.weight(series.isMain ? .semibold : .regular))
                                    .monospacedDigit()
                                    .foregroundStyle(series.isMain ? Color.ybText : Color.ybTextSecondary)
                            }
                    }
                }
                RuleMark(y: .value(String(localized: .reportChartAmountAxis), 0.0))
                    .foregroundStyle(Color.ybBorderStrong)
                    .lineStyle(StrokeStyle(lineWidth: 1))
            }
            .chartXScale(domain: report.xDomain)
            .chartYScale(domain: 0...top)
            .chartYAxis { yAxis(ticks) }
            .chartXAxis {
                AxisMarks(values: report.xLabels.keys.sorted()) { value in
                    AxisValueLabel {
                        Text(verbatim: report.xLabels[value.as(Int.self) ?? -1] ?? "")
                            .font(.caption2)
                            .foregroundStyle(Color.ybTextSecondary)
                    }
                }
            }
            .chartLegend(.hidden)
            .frame(height: 150)
            .accessibilityLabel(trendSummary(report))
        }
        .ybCard()
    }

    private func trendSummary(_ report: HomeReportSnapshot) -> Text {
        let parts = report.series.reversed().compactMap { series in
            series.points.last.map { "\(series.name) \(spoken($0.value))" }
        }
        return Text("\(report.trendTitle): \(parts.joined(separator: ", ")).")
    }

    // MARK: - En çok harcanan yerler

    @ViewBuilder
    private func merchantList(_ report: HomeReportSnapshot) -> some View {
        if report.merchants.isEmpty {
            Text(.reportMerchantsEmpty)
                .font(.subheadline)
                .foregroundStyle(.ybTextSecondary)
                .ybCard()
        } else {
            YBList {
                ForEach(report.merchants) { merchant in
                    NavigationLink(value: merchant.count == 1 ? Route.transactionDetail(merchant.latestID) : Route.search) {
                        YBRow(title: merchant.title) {
                            YBCategoryBadge(category: merchant.category)
                        } subtitle: {
                            Text(.reportMerchantsCount(count: merchant.count))
                        } trailing: {
                            YBAmount(value: merchant.total)
                        }
                    }
                    .buttonStyle(.ybRow)
                    .simultaneousGesture(TapGesture().onEnded {
                        if merchant.count > 1 { TxSearchSeed.pending = merchant.title }
                    })
                }
            }
        }
    }

    // MARK: - Ortak parçalar

    private func cardHead(_ title: LocalizedStringResource, caption: String?) -> some View {
        HStack(alignment: .firstTextBaseline) {
            Text(title)
                .font(.ybTitle3)
                .foregroundStyle(.ybText)
                .accessibilityAddTraits(.isHeader)
            Spacer(minLength: YBSpace.s3)
            if let caption {
                Text(verbatim: caption)
                    .font(.footnote)
                    .foregroundStyle(.ybTextSecondary)
            }
        }
    }

    private func legendSwatch(_ color: Color, _ title: LocalizedStringResource) -> some View {
        HStack(spacing: 6) {
            RoundedRectangle(cornerRadius: 3, style: .continuous)
                .fill(color)
                .frame(width: 10, height: 10)
            Text(title)
        }
        .font(.footnote)
        .foregroundStyle(.ybTextSecondary)
    }

    private func legendLine(_ series: HomeReportSeries) -> some View {
        HStack(spacing: 6) {
            Path { path in
                path.move(to: CGPoint(x: 0, y: 1))
                path.addLine(to: CGPoint(x: 14, y: 1))
            }
            .stroke(series.isMain ? Color.ybPrimary : Color.ybChartNeutral,
                    style: StrokeStyle(lineWidth: 2, dash: series.isMain ? [] : [3, 2]))
            .frame(width: 14, height: 2)
            Text(verbatim: series.name)
        }
        .font(.footnote)
        .foregroundStyle(.ybTextSecondary)
    }

    private func yAxis(_ ticks: [Double]) -> some AxisContent {
        AxisMarks(position: .leading, values: ticks) { value in
            AxisGridLine(stroke: StrokeStyle(lineWidth: 1))
                .foregroundStyle(Color.ybBorder)
            AxisValueLabel {
                Text(verbatim: store.amountsHidden ? "" : HomeReportAxis.label(value.as(Double.self) ?? 0))
                    .font(.caption2)
                    .foregroundStyle(Color.ybTextSecondary)
            }
        }
    }

    /// Erişilebilirlik metninde tutar (gizli modda "gizli tutar").
    private func spoken(_ value: Decimal) -> String {
        store.amountsHidden ? String(localized: .commonHiddenAmount) : Fmt.money(value)
    }
}

// MARK: - Veri

private enum HomeReportPeriod: String, CaseIterable, Identifiable {
    case week, month, year

    var id: Self { self }

    var title: LocalizedStringResource {
        switch self {
        case .week: .reportPeriodWeek
        case .month: .reportPeriodMonth
        case .year: .reportPeriodYear
        }
    }

    var server: ReportPeriod {
        switch self {
        case .week: .week
        case .month: .month
        case .year: .year
        }
    }
}

private struct HomeReportBar: Identifiable {
    let id: Int
    /// Eksen etiketi ("Eyl", "Cmt").
    let label: String
    /// Erişilebilirlik için tam ad ("Eylül", "Cumartesi").
    let spokenLabel: String
    let income: Double
    let expense: Double
    let isCurrent: Bool
}

private struct HomeReportSlice: Identifiable {
    let id: String
    let name: String
    let amount: Decimal
    /// Toplamdaki payı (sunucu).
    let share: Double
    let color: Color
}

private struct HomeReportPoint: Identifiable {
    let x: Int
    let value: Decimal
    var id: Int { x }
    var y: Double { value.doubleValue }
}

private struct HomeReportSeries: Identifiable {
    let id: String
    let name: String
    let points: [HomeReportPoint]
    let isMain: Bool
}

private struct HomeReportMerchant: Identifiable {
    let title: String
    let category: Category
    let count: Int
    let total: Decimal
    let latestID: UUID
    var id: String { title }
}

/// Seçili dönemin rapor rakamları: hepsi sunucunun hesapladığı `Report`'tan gelir; burada yalnızca etiket, renk ve
/// eksen gibi gösterim işleri var.
private struct HomeReportSnapshot {
    var title = ""
    var income: Decimal = 0
    var expense: Decimal = 0
    var net: Decimal = 0
    var savingsRate: Double?
    var barCaption = ""
    var bars: [HomeReportBar] = []
    var categoryCaption: String?
    var categoryScope = ""
    var slices: [HomeReportSlice] = []
    var categoryTotal: Decimal = 0
    var trendTitle = ""
    var series: [HomeReportSeries] = []
    var xDomain: ClosedRange<Int> = 1...2
    var xLabels: [Int: String] = [:]
    var merchants: [HomeReportMerchant] = []

    init(store: AppStore, period: HomeReportPeriod) {
        let report = store.report(period.server)
        income = report.income
        expense = report.expense
        net = report.net
        savingsRate = report.savingsRate
        categoryTotal = report.categoryTotal
        slices = report.categories.map { slice in
            if let category = slice.category {
                return HomeReportSlice(id: category.rawValue, name: category.title, amount: slice.amount, share: slice.share,
                                       color: category.tint?.fg ?? .ybPositive)
            }
            return HomeReportSlice(id: "rest", name: String(localized: .reportCategoriesOtherSlice), amount: slice.amount, share: slice.share,
                                   color: .ybChartNeutral)
        }
        merchants = report.merchants.map {
            HomeReportMerchant(title: $0.title, category: $0.category, count: $0.count, total: $0.total, latestID: $0.latestTransactionID)
        }
        xDomain = 1...max(2, report.xMax)

        let month = store.currentMonth
        let monthName = Fmt.monthName(month)
        let yearText = String(AppClock.calendar.component(.year, from: month))
        let isWeek = period == .week
        bars = report.bars.enumerated().map { index, bar in
            HomeReportBar(id: index,
                          label: isWeek ? Fmt.weekdayShort(bar.key) : Fmt.monthShort(bar.key),
                          spokenLabel: isWeek ? Fmt.weekday(bar.key) : Fmt.monthName(bar.key),
                          income: bar.income.doubleValue, expense: bar.expense.doubleValue, isCurrent: bar.isCurrent)
        }
        // Karşılaştırma çizgisi önce çizilir, ana çizgi üstte kalır.
        let ordered = report.series.filter { $0.id != "main" } + report.series.filter { $0.id == "main" }
        let main = report.series.first { $0.id == "main" }

        switch period {
        case .week:
            title = String(localized: .reportTitleWeek)
            barCaption = String(localized: .reportCaptionSevenDays)
            categoryCaption = String(localized: .reportCaptionSevenDays)
            categoryScope = String(localized: .reportCategoriesScopeWeek)
            trendTitle = String(localized: .reportTrendTitle)
            series = ordered.map { series(from: $0, name: $0.id == "main" ? String(localized: .reportTrendSeriesLast7Days) : String(localized: .reportTrendSeriesPrevious7Days)) }
            xLabels = Dictionary((main?.points ?? []).compactMap { point in point.key.map { (point.x, Fmt.weekdayShort($0)) } },
                                 uniquingKeysWith: { first, _ in first })
        case .month:
            title = String(localized: .reportTitleMonth(monthName: monthName))
            barCaption = String(localized: .reportCaptionMonths(monthCount: bars.count))
            categoryCaption = nil
            categoryScope = String(localized: .reportCategoriesScopeMonth(monthName: monthName))
            trendTitle = String(localized: .reportTrendTitle)
            let previous = Fmt.monthName(AppClock.addMonths(-1, to: month))
            series = ordered.map { series(from: $0, name: $0.id == "main" ? monthName : previous) }
            let lastDay = xDomain.upperBound
            xLabels = Dictionary([1, 10, 20, lastDay].map { ($0, String($0)) }, uniquingKeysWith: { first, _ in first })
        case .year:
            title = String(localized: .reportTitleYear(year: yearText))
            barCaption = yearText
            categoryCaption = yearText
            categoryScope = String(localized: .reportCategoriesScopeYear(year: yearText))
            trendTitle = String(localized: .homeNetWorthTitle)
            series = ordered.map { series(from: $0, name: String(localized: .homeNetWorthTitle)) }
            xLabels = Dictionary((main?.points ?? []).compactMap { point in point.key.map { (point.x, Fmt.monthShort($0)) } },
                                 uniquingKeysWith: { first, _ in first })
        }
    }

    private func series(from series: ReportSeries, name: String) -> HomeReportSeries {
        HomeReportSeries(id: series.id, name: name, points: series.points.map { HomeReportPoint(x: $0.x, value: $0.value) },
                         isMain: series.id == "main")
    }
}

/// Eksen ölçeği: 0 ve iki "yuvarlak" adım ("25 bin ₺", "50 bin ₺"; "$25K", "$50K").
private enum HomeReportAxis {
    static func ticks(upTo maxValue: Double) -> [Double] {
        guard maxValue > 0 else { return [0, 1_000] }
        let step = niceStep(maxValue / 2)
        let count = max(1, Int((maxValue / step).rounded(.up)))
        return (0...count).map { Double($0) * step }
    }

    private static func niceStep(_ raw: Double) -> Double {
        let base = pow(10, floor(log10(raw)))
        for multiplier in [1.0, 2.0, 2.5, 5.0] where multiplier * base >= raw {
            return multiplier * base
        }
        return 10 * base
    }

    static func label(_ value: Double) -> String {
        if value == 0 { return "0" }
        // Türkçe ve TRY: tasarımın yazımı ("25 bin ₺"); diğerleri temel para birimiyle yerel ayarın kısa biçimi ("$25K",
        // "25 bin $").
        guard L10n.isTurkish, Fmt.defaultCurrency == "TRY" else { return ChartAxis.money(value) }
        if value >= 1_000_000 {
            let number = Fmt.number(Decimal(value / 1_000_000), fraction: value.truncatingRemainder(dividingBy: 1_000_000) == 0 ? 0 : 1)
            return String(localized: .reportAxisMillions(number: number))
        }
        if value >= 1_000 {
            let number = Fmt.number(Decimal(value / 1_000), fraction: value.truncatingRemainder(dividingBy: 1_000) == 0 ? 0 : 1)
            return String(localized: .reportAxisThousands(number: number))
        }
        return Fmt.money(Decimal(value), decimals: false)
    }
}

#Preview {
    NavigationStack { ReportView() }
        .environment(AppStore(mode: .demo))
        .environment(Router())
}
