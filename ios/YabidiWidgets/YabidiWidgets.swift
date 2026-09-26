import SwiftUI
import WidgetKit
import AppIntents

// MARK: - Veri

/// Widget'ın gösterdiği özet. Gerçek veride finans verisi yalnızca sunucuda ve uygulamanın belleğindedir; widget'ın
/// okuyabileceği bir kopya yok (ortak Keychain ve App Group gelene kadar). Bu yüzden gerçek modda `summary` boştur ve
/// widget "yabidi’yi aç" der; galeri önizlemesi ve örnek veri modu sunucunun önceden hesapladığı örnek görünümle
/// (spec/mock-view.json) çizilir. Widget hiçbir rakamı kendisi hesaplamaz.
struct YabidiEntry: TimelineEntry {
    let date: Date
    let summary: YabidiSummary?

    /// Galeri ve yer tutucu: örnek görünüm.
    static func sample() -> YabidiEntry {
        YabidiEntry(date: .now, summary: FinanceView.demo.map { YabidiSummary(view: $0) })
    }

    /// Ana ekrandaki widget: örnek veri modunda örnek veriler, gerçek modda "yabidi’yi aç".
    static func current() -> YabidiEntry {
        DataMode.current == .demo ? sample() : YabidiEntry(date: .now, summary: nil)
    }
}

struct YabidiSummary {
    let todayTotal: Decimal
    let todayCount: Int
    let budgetProgress: Double
    let budgetState: BudgetState
    let budgetRemaining: Decimal
    let daysLeft: Int
    let critical: [BudgetStatus]
    let netWorth: Decimal
    let netWorthChange: Decimal
    let nextPayment: UpcomingPayment?

    /// Bütün değerler sunucunun görünümünden; burada yalnızca seçilir ve sıralanır.
    init(view: FinanceView) {
        let dashboard = view.dashboard
        let critical = dashboard.budget.lines
            .filter { $0.state == .over || $0.state == .warning }
            .sorted { $0.progress > $1.progress }
        todayTotal = dashboard.todayTotal
        todayCount = dashboard.todayTransactionIDs.count
        budgetProgress = dashboard.budget.progress
        budgetState = dashboard.budget.state
        budgetRemaining = dashboard.budget.remaining
        daysLeft = view.daysLeftInMonth
        self.critical = critical.prefix(2).map { BudgetStatus($0) }
        netWorth = dashboard.netWorth.value
        netWorthChange = dashboard.netWorth.changeThisMonth
        nextPayment = dashboard.upcomingPayments.first
    }
}

struct YabidiProvider: TimelineProvider {
    func placeholder(in context: Context) -> YabidiEntry { .sample() }
    func getSnapshot(in context: Context, completion: @escaping (YabidiEntry) -> Void) {
        completion(context.isPreview ? .sample() : .current())
    }
    func getTimeline(in context: Context, completion: @escaping (Timeline<YabidiEntry>) -> Void) {
        completion(Timeline(entries: [.current()], policy: .never))
    }
}

// MARK: - Ortak parçalar

private struct WidgetHeader: View {
    let title: String
    var body: some View {
        HStack(spacing: 6) {
            Image("mark").resizable().renderingMode(.template).foregroundStyle(.ybPrimary)
                .frame(width: 14, height: 14)
                .widgetAccentable()
            Text(title).font(.caption.weight(.semibold)).foregroundStyle(.ybTextSecondary)
        }
    }
}

private struct WidgetRing: View {
    let value: Double
    let state: BudgetState
    var size: CGFloat = 56

    var body: some View {
        ZStack {
            Circle().stroke(state.track, lineWidth: 6)
            Circle().trim(from: 0, to: min(1, value))
                .stroke(state.fill, style: StrokeStyle(lineWidth: 6, lineCap: .round))
                .rotationEffect(.degrees(-90))
                .widgetAccentable()
            Text(Fmt.percent(value * 100))
                .font(.system(size: 14, weight: .semibold, design: .rounded))
                .monospacedDigit()
                .foregroundStyle(.ybText)
        }
        .frame(width: size, height: size)
    }
}

/// Gösterilecek veri yokken (gerçek mod): işaret ve "yabidi’yi aç"; dokununca uygulama açılır.
private struct WidgetOpenApp: View {
    var body: some View {
        VStack(spacing: 8) {
            Image("mark").resizable().renderingMode(.template).foregroundStyle(.ybPrimary)
                .frame(width: 32, height: 32)
                .widgetAccentable()
            Text("yabidi’yi aç").font(.footnote.weight(.semibold)).foregroundStyle(.ybTextSecondary)
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity)
        .accessibilityElement(children: .combine)
    }
}

// MARK: - Ana ekran: Bugün (küçük)

struct TodayWidget: Widget {
    var body: some WidgetConfiguration {
        StaticConfiguration(kind: "yabidi.today", provider: YabidiProvider()) { entry in
            Group {
                if let summary = entry.summary {
                    TodayWidgetView(summary: summary)
                } else {
                    WidgetOpenApp()
                }
            }
            .containerBackground(for: .widget) { Color.ybSurface }
        }
        .configurationDisplayName("Bugün")
        .description("Bugünkü harcaman ve hızlı ekleme.")
        .supportedFamilies([.systemSmall])
    }
}

private struct TodayWidgetView: View {
    let summary: YabidiSummary

    var body: some View {
        VStack(alignment: .leading, spacing: 6) {
            WidgetHeader(title: "Bugün")
            Spacer(minLength: 0)
            Text(Fmt.money(summary.todayTotal))
                .font(.system(size: 24, weight: .semibold, design: .rounded))
                .monospacedDigit()
                .minimumScaleFactor(0.7)
                .lineLimit(1)
                .foregroundStyle(.ybText)
            Text("\(summary.todayCount) hareket").font(.footnote).foregroundStyle(.ybTextSecondary)
            Link(destination: URL(string: "yabidi://add")!) {
                Label("Ekle", systemImage: "plus")
                    .font(.subheadline.weight(.semibold))
                    .foregroundStyle(.ybOnPrimary)
                    .frame(maxWidth: .infinity, minHeight: 32)
                    .background(.ybPrimary, in: RoundedRectangle(cornerRadius: 12, style: .continuous))
                    .widgetAccentable()
            }
        }
        .widgetURL(URL(string: "yabidi://transactions"))
    }
}

// MARK: - Ana ekran: Bütçe (orta)

struct BudgetWidget: Widget {
    var body: some WidgetConfiguration {
        StaticConfiguration(kind: "yabidi.budget", provider: YabidiProvider()) { entry in
            Group {
                if let summary = entry.summary {
                    BudgetWidgetView(summary: summary)
                } else {
                    WidgetOpenApp()
                }
            }
            .containerBackground(for: .widget) { Color.ybSurface }
        }
        .configurationDisplayName("Bütçe")
        .description("Aylık bütçe ve dikkat isteyen kategoriler.")
        .supportedFamilies([.systemMedium])
    }
}

private struct BudgetWidgetView: View {
    let summary: YabidiSummary

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            WidgetHeader(title: Fmt.monthName(AppClock.today) + " bütçesi")
            HStack(spacing: 16) {
                WidgetRing(value: summary.budgetProgress, state: summary.budgetState, size: 64)
                VStack(alignment: .leading, spacing: 8) {
                    ForEach(summary.critical) { status in
                        VStack(alignment: .leading, spacing: 4) {
                            HStack {
                                Text(status.category.title).font(.footnote).foregroundStyle(.ybText)
                                Spacer()
                                Text("\(Fmt.number(status.spent, fraction: 0)) / \(Fmt.number(status.limit, fraction: 0))")
                                    .font(.footnote.weight(.semibold)).monospacedDigit().foregroundStyle(.ybText)
                            }
                            GeometryReader { geo in
                                ZStack(alignment: .leading) {
                                    Capsule().fill(status.state.track)
                                    Capsule().fill(status.state.fill)
                                        .frame(width: geo.size.width * min(1, status.progress))
                                        .widgetAccentable()
                                }
                            }
                            .frame(height: 6)
                        }
                    }
                }
            }
            .frame(maxHeight: .infinity)
            Text("Kalan \(Fmt.money(summary.budgetRemaining)) · \(summary.daysLeft) gün")
                .font(.footnote).foregroundStyle(.ybTextSecondary)
        }
        .widgetURL(URL(string: "yabidi://budget"))
    }
}

// MARK: - Ana ekran: Net değer (küçük)

struct NetWorthWidget: Widget {
    var body: some WidgetConfiguration {
        StaticConfiguration(kind: "yabidi.networth", provider: YabidiProvider()) { entry in
            Group {
                if let summary = entry.summary {
                    NetWorthWidgetView(summary: summary)
                } else {
                    WidgetOpenApp()
                }
            }
            .containerBackground(for: .widget) { Color.ybSurface }
        }
        .configurationDisplayName("Net değer")
        .description("Varlıklar eksi borçlar.")
        .supportedFamilies([.systemSmall])
    }
}

private struct NetWorthWidgetView: View {
    let summary: YabidiSummary

    var body: some View {
        VStack(alignment: .leading, spacing: 6) {
            WidgetHeader(title: "Net değer")
            Spacer(minLength: 0)
            Text(Fmt.money(summary.netWorth))
                .font(.system(size: 24, weight: .semibold, design: .rounded))
                .monospacedDigit()
                .minimumScaleFactor(0.7)
                .lineLimit(1)
                .foregroundStyle(.ybText)
            // Bu ayki değişim: artışta yukarı ok ve pozitif renk, azalışta aşağı ok ve ikincil renk (Hesaplar ekranı gibi).
            let rising = summary.netWorthChange >= 0
            Label(Fmt.money(summary.netWorthChange, sign: .always), systemImage: rising ? "arrow.up.right" : "arrow.down.right")
                .font(.footnote)
                .monospacedDigit()
                .foregroundStyle(rising ? Color.ybPositive : Color.ybTextSecondary)
        }
        .widgetURL(URL(string: "yabidi://accounts"))
    }
}

// MARK: - Kilit ekranı

struct LockScreenWidget: Widget {
    var body: some WidgetConfiguration {
        StaticConfiguration(kind: "yabidi.lock", provider: YabidiProvider()) { entry in
            LockScreenView(entry: entry)
                .containerBackground(for: .widget) { Color.clear }
        }
        .configurationDisplayName("yabidi")
        .description("Bütçe, yaklaşan ödeme ve bugünkü harcama.")
        .supportedFamilies([.accessoryCircular, .accessoryRectangular, .accessoryInline])
    }
}

private struct LockScreenView: View {
    @Environment(\.widgetFamily) private var family
    let entry: YabidiEntry

    var body: some View {
        if let summary = entry.summary {
            content(summary)
        } else {
            openApp
        }
    }

    @ViewBuilder
    private func content(_ summary: YabidiSummary) -> some View {
        switch family {
        case .accessoryCircular:
            Gauge(value: min(1, summary.budgetProgress)) {
                Text("Bütçe")
            } currentValueLabel: {
                Text(Fmt.percent(summary.budgetProgress * 100)).monospacedDigit()
            }
            .gaugeStyle(.accessoryCircularCapacity)
            .widgetURL(URL(string: "yabidi://budget"))
        case .accessoryRectangular:
            if let p = summary.nextPayment {
                VStack(alignment: .leading, spacing: 1) {
                    Label("\(Fmt.dayMonth(p.date)) · \(DueRule.text(daysLeft: p.daysLeft))", systemImage: "calendar")
                        .font(.caption.weight(.semibold))
                    Text(p.title).font(.subheadline.weight(.semibold))
                    Text(Fmt.money(p.amount)).font(.system(.body, design: .rounded, weight: .semibold)).monospacedDigit()
                }
                .widgetURL(URL(string: "yabidi://debt/\(p.accountID.uuidString)"))
            } else {
                Text("Yaklaşan ödeme yok").font(.subheadline)
            }
        default:
            Text("Bugün \(Fmt.money(summary.todayTotal))").monospacedDigit()
        }
    }

    /// Veri yokken (gerçek mod): işaret ve "yabidi’yi aç".
    @ViewBuilder
    private var openApp: some View {
        switch family {
        case .accessoryCircular:
            ZStack {
                AccessoryWidgetBackground()
                Image("mark").resizable().renderingMode(.template).scaledToFit()
                    .frame(width: 24, height: 24)
                    .widgetAccentable()
            }
            .accessibilityLabel("yabidi’yi aç")
        case .accessoryRectangular:
            HStack(spacing: 6) {
                Image("mark").resizable().renderingMode(.template).scaledToFit()
                    .frame(width: 18, height: 18)
                    .widgetAccentable()
                Text("yabidi’yi aç").font(.headline)
            }
            .frame(maxWidth: .infinity, alignment: .leading)
            .accessibilityElement(children: .combine)
        default:
            Text("yabidi’yi aç")
        }
    }
}

// MARK: - Kontrol Merkezi

struct AddExpenseControl: ControlWidget {
    var body: some ControlWidgetConfiguration {
        StaticControlConfiguration(kind: "yabidi.control.add") {
            ControlWidgetButton(action: OpenURLIntent(URL(string: "yabidi://add")!)) {
                Label("Harcama ekle", systemImage: "plus")
            }
        }
        .displayName("Harcama ekle")
    }
}

struct ScanReceiptControl: ControlWidget {
    var body: some ControlWidgetConfiguration {
        StaticControlConfiguration(kind: "yabidi.control.scan") {
            ControlWidgetButton(action: OpenURLIntent(URL(string: "yabidi://scan")!)) {
                Label("Fiş tara", systemImage: "camera")
            }
        }
        .displayName("Fiş tara")
    }
}

struct AskAssistantControl: ControlWidget {
    var body: some ControlWidgetConfiguration {
        StaticControlConfiguration(kind: "yabidi.control.assistant") {
            ControlWidgetButton(action: OpenURLIntent(URL(string: "yabidi://assistant")!)) {
                Label("Asistana sor", systemImage: "sparkles")
            }
        }
        .displayName("Asistana sor")
    }
}

// MARK: - Paket

@main
struct YabidiWidgetBundle: WidgetBundle {
    var body: some Widget {
        TodayWidget()
        BudgetWidget()
        NetWorthWidget()
        LockScreenWidget()
        AddExpenseControl()
        ScanReceiptControl()
        AskAssistantControl()
    }
}
