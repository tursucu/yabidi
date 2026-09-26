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
            Picker("Dönem", selection: $period) {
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

            YBSectionHeader(title: String(localized: "En çok harcanan yerler"))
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
                .accessibilityLabel("Asistana sor")
            }
        }
        .sensoryFeedback(.selection, trigger: period)
    }

    // MARK: - Özet

    private func summaryCard(_ report: HomeReportSnapshot) -> some View {
        Grid(alignment: .leading, horizontalSpacing: YBSpace.s3, verticalSpacing: YBSpace.s3) {
            GridRow {
                KVItem(label: String(localized: "Gelir"), value: store.money(report.income, sign: .always),
                       valueColor: report.income > 0 ? .ybPositive : .ybText)
                KVItem(label: String(localized: "Gider"), value: store.money(-report.expense))
            }
            GridRow {
                KVItem(label: String(localized: "Net"), value: store.money(report.net, sign: .always),
                       valueColor: report.net > 0 ? .ybPositive : .ybText)
                KVItem(label: String(localized: "Birikim oranı"),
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
            cardHead("Gelir ve gider", caption: report.barCaption)
            HStack(spacing: 14) {
                legendSwatch(.ybPositive, "Gelir")
                legendSwatch(.ybChartNeutral, "Gider")
            }
            .accessibilityHidden(true)
            Chart {
                ForEach(report.bars) { bar in
                    if bar.isCurrent {
                        RectangleMark(x: .value("Dönem", bar.label),
                                      yStart: .value("Tutar", 0.0),
                                      yEnd: .value("Tutar", top),
                                      width: .ratio(0.86))
                            .foregroundStyle(Color.ybSurface2)
                            .clipShape(RoundedRectangle(cornerRadius: YBRadius.sm, style: .continuous))
                    }
                    BarMark(x: .value("Dönem", bar.label), y: .value("Tutar", bar.income), width: .fixed(barWidth))
                        .position(by: .value("Tür", "income"), axis: .horizontal, span: .fixed(barWidth * 2 + 2))
                        .foregroundStyle(Color.ybPositive)
                        .clipShape(UnevenRoundedRectangle(topLeadingRadius: 4, topTrailingRadius: 4, style: .continuous))
                    BarMark(x: .value("Dönem", bar.label), y: .value("Tutar", bar.expense), width: .fixed(barWidth))
                        .position(by: .value("Tür", "expense"), axis: .horizontal, span: .fixed(barWidth * 2 + 2))
                        .foregroundStyle(Color.ybChartNeutral)
                        .clipShape(UnevenRoundedRectangle(topLeadingRadius: 4, topTrailingRadius: 4, style: .continuous))
                }
                RuleMark(y: .value("Tutar", 0.0))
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
        guard let current = report.bars.last(where: \.isCurrent) else { return Text("Gelir ve gider") }
        return Text("\(report.barCaption) gelir ve gider. \(current.spokenLabel): gelir \(spoken(Decimal(current.income))), gider \(spoken(Decimal(current.expense))).")
    }

    // MARK: - Kategoriler

    private func categoryCard(_ report: HomeReportSnapshot) -> some View {
        let layout = dynamicTypeSize.isAccessibilitySize
            ? AnyLayout(VStackLayout(alignment: .leading, spacing: YBSpace.s4))
            : AnyLayout(HStackLayout(spacing: YBSpace.s3))
        return VStack(alignment: .leading, spacing: YBSpace.s3) {
            cardHead("Kategoriler", caption: report.categoryCaption)
            if report.slices.isEmpty {
                Text("Bu dönemde gider yok.")
                    .font(.subheadline)
                    .foregroundStyle(.ybTextSecondary)
            } else {
                layout {
                    donut(report)
                    VStack(alignment: .leading, spacing: 6) {
                        ForEach(report.slices) { slice in
                            legendRow(slice, total: report.categoryTotal)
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
            SectorMark(angle: .value("Tutar", slice.amount.doubleValue), innerRadius: .ratio(0.68), angularInset: 1)
                .foregroundStyle(slice.color)
        }
        .chartLegend(.hidden)
        .frame(width: 120, height: 120)
        .overlay {
            VStack(spacing: 0) {
                Text("Toplam")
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

    private func legendRow(_ slice: HomeReportSlice, total: Decimal) -> some View {
        let share = total > 0 ? (slice.amount / total).doubleValue : 0
        return HStack(spacing: YBSpace.s2) {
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
            Text(verbatim: Fmt.percent(share * 100))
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
                            AreaMark(x: .value("Gün", point.x), y: .value("Tutar", point.y),
                                     series: .value("Seri", series.id), stacking: .unstacked)
                                .foregroundStyle(Color.ybPrimary.opacity(0.12))
                        }
                        LineMark(x: .value("Gün", point.x), y: .value("Tutar", point.y), series: .value("Seri", series.id))
                            .foregroundStyle(series.isMain ? Color.ybPrimary : Color.ybChartNeutral)
                            .lineStyle(series.isMain
                                       ? StrokeStyle(lineWidth: 2, lineCap: .round, lineJoin: .round)
                                       : StrokeStyle(lineWidth: 2, lineCap: .round, dash: [4, 4]))
                    }
                    if let last = series.points.last {
                        PointMark(x: .value("Gün", last.x), y: .value("Tutar", last.y))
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
                RuleMark(y: .value("Tutar", 0.0))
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
            Text("Bu dönemde harcama yok.")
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
                            Text("\(merchant.count) hareket")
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

    private func cardHead(_ title: LocalizedStringKey, caption: String?) -> some View {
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

    private func legendSwatch(_ color: Color, _ title: LocalizedStringKey) -> some View {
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
        store.amountsHidden ? String(localized: "gizli tutar") : Fmt.money(value)
    }
}

// MARK: - Veri

private enum HomeReportPeriod: String, CaseIterable, Identifiable {
    case week, month, year

    var id: Self { self }

    var title: LocalizedStringKey {
        switch self {
        case .week: "Hafta"
        case .month: "Ay"
        case .year: "Yıl"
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

/// Seçili döneme ait tüm rapor rakamları; hepsi store'dan hesaplanır.
private struct HomeReportSnapshot {
    var title = ""
    var income: Decimal = 0
    var expense: Decimal = 0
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

    var net: Decimal { income - expense }
    var savingsRate: Double? { income > 0 ? (net / income).doubleValue : nil }

    init(store: AppStore, period: HomeReportPeriod) {
        switch period {
        case .week: buildWeek(store)
        case .month: buildMonth(store)
        case .year: buildYear(store)
        }
    }

    /// Son 7 gün (bugün dahil); çizgi önceki 7 günle karşılaştırılır.
    private mutating func buildWeek(_ store: AppStore) {
        let calendar = AppClock.calendar
        let today = AppClock.today
        let start = calendar.date(byAdding: .day, value: -6, to: today) ?? today
        let end = calendar.date(byAdding: .day, value: 1, to: today) ?? today
        let previousStart = calendar.date(byAdding: .day, value: -7, to: start) ?? start
        let inRange = store.transactions.filter { $0.date >= start && $0.date < end }
        let days = (0..<7).map { calendar.date(byAdding: .day, value: $0, to: start) ?? start }

        title = String(localized: "Haftalık rapor")
        income = Self.total(inRange, .income)
        expense = Self.total(inRange, .expense)

        bars = days.enumerated().map { index, day in
            let items = inRange.filter { calendar.isDate($0.date, inSameDayAs: day) }
            return HomeReportBar(id: index, label: Fmt.weekdayShort(day), spokenLabel: Fmt.weekday(day),
                             income: Self.total(items, .income).doubleValue,
                             expense: Self.total(items, .expense).doubleValue,
                             isCurrent: index == days.count - 1)
        }
        barCaption = String(localized: "7 gün")

        let expenses = inRange.filter { $0.kind == .expense }
        setCategories(Self.byCategory(expenses))
        categoryCaption = String(localized: "7 gün")
        categoryScope = String(localized: "Son 7 günün giderleri")

        trendTitle = String(localized: "Birikimli harcama")
        series = [
            HomeReportSeries(id: "alt", name: String(localized: "Önceki 7 gün"),
                         points: Self.cumulative(store.transactions, from: previousStart, days: 7), isMain: false),
            HomeReportSeries(id: "main", name: String(localized: "Son 7 gün"),
                         points: Self.cumulative(store.transactions, from: start, days: 7), isMain: true),
        ]
        xDomain = 1...7
        xLabels = Dictionary(uniqueKeysWithValues: days.enumerated().map { ($0.offset + 1, Fmt.weekdayShort($0.element)) })
        merchants = Self.merchants(expenses)
    }

    /// Bu ay; çubuklar son 6 ay, çizgi geçen ayla karşılaştırılır.
    private mutating func buildMonth(_ store: AppStore) {
        let calendar = AppClock.calendar
        let month = store.currentMonth
        let previous = AppClock.addMonths(-1, to: month)
        let monthName = Fmt.monthName(month)

        title = String(localized: "\(monthName) raporu")
        income = store.monthIncome
        expense = store.monthExpense

        let history = Array(store.history.filter { $0.month < month }.suffix(5))
        bars = history.enumerated().map { index, summary in
            HomeReportBar(id: index, label: Fmt.monthShort(summary.month), spokenLabel: Fmt.monthName(summary.month),
                      income: summary.income.doubleValue, expense: summary.expense.doubleValue, isCurrent: false)
        }
        bars.append(HomeReportBar(id: history.count, label: Fmt.monthShort(month), spokenLabel: monthName,
                              income: income.doubleValue, expense: expense.doubleValue, isCurrent: true))
        barCaption = String(localized: "\(bars.count) ay")

        let expenses = store.transactions(in: month).filter { $0.kind == .expense }
        setCategories(Self.byCategory(expenses))
        categoryScope = String(localized: "\(monthName) giderleri")

        let elapsedDays = calendar.component(.day, from: AppClock.today)
        // Geçen ayın çizgisi yalnızca o ay harcama varsa çizilir (yeni kullanıcıda boş kalır).
        let lastMonthValues = store.lastMonthCumulative
        let lastMonth = lastMonthValues.contains { $0 > 0 }
            ? lastMonthValues.enumerated().map { HomeReportPoint(x: $0.offset + 1, value: $0.element) }
            : []
        trendTitle = String(localized: "Birikimli harcama")
        series = (lastMonth.isEmpty ? [] : [HomeReportSeries(id: "alt", name: Fmt.monthName(previous), points: lastMonth, isMain: false)])
            + [HomeReportSeries(id: "main", name: monthName,
                                points: Self.cumulative(store.transactions, from: month, days: elapsedDays), isMain: true)]
        let daysInMonth = calendar.range(of: .day, in: .month, for: month)?.count ?? 30
        let lastDay = max(daysInMonth, lastMonth.count)
        xDomain = 1...lastDay
        xLabels = Dictionary([1, 10, 20, lastDay].map { ($0, String($0)) }, uniquingKeysWith: { first, _ in first })
        merchants = Self.merchants(expenses)
    }

    /// Bu yıl: geçmiş aylar + bu ay; çizgi net değerin aylık seyri.
    private mutating func buildYear(_ store: AppStore) {
        let calendar = AppClock.calendar
        let month = store.currentMonth
        let year = calendar.component(.year, from: month)
        let yearText = String(year)
        let history = store.history.filter { calendar.component(.year, from: $0.month) == year && $0.month < month }

        title = String(localized: "\(yearText) raporu")
        income = history.reduce(Decimal(0)) { $0 + $1.income } + store.monthIncome
        expense = history.reduce(Decimal(0)) { $0 + $1.expense } + store.monthExpense

        bars = history.enumerated().map { index, summary in
            HomeReportBar(id: index, label: Fmt.monthShort(summary.month), spokenLabel: Fmt.monthName(summary.month),
                      income: summary.income.doubleValue, expense: summary.expense.doubleValue, isCurrent: false)
        }
        bars.append(HomeReportBar(id: history.count, label: Fmt.monthShort(month), spokenLabel: Fmt.monthName(month),
                              income: store.monthIncome.doubleValue, expense: store.monthExpense.doubleValue, isCurrent: true))
        barCaption = yearText

        // Kategori kırılımı: gerçek veride yılın tüm giderleri; örnek veride yalnızca bilinen aylar (geçen ay + bu ay).
        let previous = AppClock.addMonths(-1, to: month)
        var amounts: [Category: Decimal]
        if store.mode == .live {
            let yearStart = AppClock.date(year, 1, 1)
            amounts = Self.byCategory(store.transactions.filter { $0.kind == .expense && $0.date >= yearStart && $0.date < AppClock.addMonths(1, to: month) })
            categoryCaption = yearText
        } else {
            amounts = Self.byCategory(store.transactions(in: month).filter { $0.kind == .expense })
            if calendar.component(.year, from: previous) == year {
                for (category, value) in store.lastMonthByCategory { amounts[category, default: 0] += value }
                categoryCaption = Fmt.monthShort(previous) + "–" + Fmt.monthShort(month)
            } else {
                categoryCaption = Fmt.monthShort(month)
            }
        }
        setCategories(amounts)
        categoryScope = String(localized: "\(categoryCaption ?? yearText) giderleri")

        var points = history.enumerated().map { HomeReportPoint(x: $0.offset + 1, value: $0.element.netWorth) }
        points.append(HomeReportPoint(x: points.count + 1, value: store.netWorth))
        trendTitle = String(localized: "Net değer")
        series = [HomeReportSeries(id: "main", name: String(localized: "Net değer"), points: points, isMain: true)]
        xDomain = 1...max(2, points.count)
        let months = history.map(\.month) + [month]
        xLabels = Dictionary(uniqueKeysWithValues: months.enumerated().map { ($0.offset + 1, Fmt.monthShort($0.element)) })

        let yearExpenses = store.transactions.filter { $0.kind == .expense && calendar.component(.year, from: $0.date) == year }
        merchants = Self.merchants(yearExpenses)
    }

    /// İlk 4 kategori + "Diğer" (Diğer kategorisi de burada toplanır).
    private mutating func setCategories(_ amounts: [Category: Decimal]) {
        let total = amounts.values.reduce(Decimal(0), +)
        let ranked = amounts
            .filter { $0.key != .other && $0.value > 0 }
            .sorted { $0.value == $1.value ? $0.key.rawValue < $1.key.rawValue : $0.value > $1.value }
        let top = ranked.prefix(4)
        var result = top.map { entry in
            HomeReportSlice(id: entry.key.rawValue, name: entry.key.title, amount: entry.value,
                        color: entry.key.tint?.fg ?? .ybPositive)
        }
        let rest = total - top.reduce(Decimal(0)) { $0 + $1.value }
        if rest > 0 {
            result.append(HomeReportSlice(id: "rest", name: String(localized: "Diğer"), amount: rest, color: .ybChartNeutral))
        }
        slices = result
        categoryTotal = total
    }

    private static func total(_ items: [Transaction], _ kind: TransactionKind) -> Decimal {
        items.filter { $0.kind == kind }.reduce(Decimal(0)) { $0 + $1.amount }
    }

    private static func byCategory(_ expenses: [Transaction]) -> [Category: Decimal] {
        expenses.reduce(into: [Category: Decimal]()) { $0[$1.category, default: 0] += $1.amount }
    }

    /// Günlük birikimli gider (x = 1…days).
    private static func cumulative(_ all: [Transaction], from start: Date, days: Int) -> [HomeReportPoint] {
        let calendar = AppClock.calendar
        var running = Decimal(0)
        return (0..<max(days, 0)).map { offset in
            let day = calendar.date(byAdding: .day, value: offset, to: start) ?? start
            running += all
                .filter { $0.kind == .expense && calendar.isDate($0.date, inSameDayAs: day) }
                .reduce(Decimal(0)) { $0 + $1.amount }
            return HomeReportPoint(x: offset + 1, value: running)
        }
    }

    /// Başlığa göre gruplanmış ilk 3 yer (toplam tutara göre).
    private static func merchants(_ expenses: [Transaction]) -> [HomeReportMerchant] {
        let grouped = Dictionary(grouping: expenses, by: \.title)
        let merchants: [HomeReportMerchant] = grouped.compactMap { title, items in
            guard let latest = items.max(by: { $0.date < $1.date }) else { return nil }
            return HomeReportMerchant(title: title, category: latest.category, count: items.count,
                                  total: items.reduce(Decimal(0)) { $0 + $1.amount }, latestID: latest.id)
        }
        return Array(merchants
            .sorted { $0.total == $1.total ? $0.title < $1.title : $0.total > $1.total }
            .prefix(3))
    }

}

/// Eksen ölçeği: 0 ve iki "yuvarlak" adım ("25 bin ₺", "50 bin ₺").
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
        if value >= 1_000_000 {
            let number = Fmt.number(Decimal(value / 1_000_000), fraction: value.truncatingRemainder(dividingBy: 1_000_000) == 0 ? 0 : 1)
            return String(localized: "\(number) mn ₺")
        }
        if value >= 1_000 {
            let number = Fmt.number(Decimal(value / 1_000), fraction: value.truncatingRemainder(dividingBy: 1_000) == 0 ? 0 : 1)
            return String(localized: "\(number) bin ₺")
        }
        return Fmt.money(Decimal(value), decimals: false)
    }
}

#Preview {
    NavigationStack { ReportView() }
        .environment(AppStore(mode: .demo))
        .environment(Router())
}
