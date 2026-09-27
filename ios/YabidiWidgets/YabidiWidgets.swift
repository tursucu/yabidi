import SwiftUI
import WidgetKit
import AppIntents

// MARK: - Veri

/// Widget'ın bir anı. Gerçek modda özet sunucudan gelir (`GET /v1/widget/summary`; `WidgetTimeline`): widget hiçbir
/// rakamı hesaplamaz ve diske bir şey yazmaz, yalnızca uygulamanın ortak Keychain'e yazdığı token'ı okur
/// (docs/decisions/data-on-server.md › Widget'lar). Galeri önizlemesi ve örnek veri modu sunucunun önceden hesapladığı
/// örnek görünümle (spec/mock-view.json) çizilir.
struct YabidiEntry: TimelineEntry {
    enum Content {
        /// Sunucunun özeti ya da örnek görünüm.
        case summary(WidgetSummary)
        /// Token yok ya da sunucu reddetti: "yabidi’yi aç".
        case openApp
        /// Özet alınamadı ve gösterilecek son rakam yok: "güncellenemedi". Rakam uydurulmaz.
        case unavailable
    }

    let date: Date
    let content: Content
    /// Özet güncellenemedi: son rakamlar "güncellenemedi" notuyla gösterilir.
    var isStale = false

    /// Galeri, yer tutucu ve örnek veri modu: örnek görünüm.
    static func sample(at date: Date = .now) -> YabidiEntry {
        YabidiEntry(date: date, content: FinanceView.demo.map { .summary(WidgetSummary(view: $0)) } ?? .openApp)
    }

    static func openApp(at date: Date = .now) -> YabidiEntry {
        YabidiEntry(date: date, content: .openApp)
    }
}

struct YabidiProvider: TimelineProvider {
    func placeholder(in context: Context) -> YabidiEntry { .sample() }

    func getSnapshot(in context: Context, completion: @escaping (YabidiEntry) -> Void) {
        if context.isPreview { return completion(.sample()) }
        let reply = Reply(completion)
        Task { reply.send(await WidgetTimeline.snapshot()) }
    }

    func getTimeline(in context: Context, completion: @escaping (Timeline<YabidiEntry>) -> Void) {
        let reply = Reply(completion)
        Task { reply.send(await WidgetTimeline.make()) }
    }

    /// WidgetKit'in tamamlama bloğu: bir kez, istek bitince çağrılır.
    private struct Reply<Value>: @unchecked Sendable {
        let send: (Value) -> Void
        init(_ send: @escaping (Value) -> Void) { self.send = send }
    }
}

// MARK: - Biçim

private extension WidgetSummary {
    /// Tutar; gizli modda (sunucu tutarı göndermez) "••••".
    func money(_ value: Decimal?, currency: String? = nil, sign: SignDisplay = .auto) -> String {
        guard let value else { return Fmt.hidden }
        return Fmt.money(value, currency: currency ?? self.currency, sign: sign)
    }

    /// VoiceOver için tutar.
    func spokenMoney(_ value: Decimal?, currency: String? = nil, sign: SignDisplay = .auto) -> String {
        value == nil ? String(localized: "gizli tutar") : money(value, currency: currency, sign: sign)
    }

    var monthTitle: String { Fmt.monthName(budget.month ?? AppClock.today) + " bütçesi" }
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

/// Özet güncellenemedi: son rakamların yanında sessiz bir not.
private struct StaleNote: View {
    var body: some View {
        Label("güncellenemedi", systemImage: "exclamationmark.arrow.triangle.2.circlepath")
            .font(.caption2)
            .foregroundStyle(.ybTextTertiary)
            .lineLimit(1)
            .minimumScaleFactor(0.8)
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

/// Gösterilecek özet yokken: işaret ve "yabidi’yi aç" (ya da "güncellenemedi"); dokununca uygulama açılır.
private struct WidgetMessage: View {
    var text = "yabidi’yi aç"

    var body: some View {
        VStack(spacing: 8) {
            Image("mark").resizable().renderingMode(.template).foregroundStyle(.ybPrimary)
                .frame(width: 32, height: 32)
                .widgetAccentable()
            Text(text).font(.footnote.weight(.semibold)).foregroundStyle(.ybTextSecondary)
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity)
        .accessibilityElement(children: .combine)
    }
}

/// Ana ekran widget'larının ortak kabuğu: özet varsa `content`, yoksa mesaj.
private struct HomeWidgetBody<Content: View>: View {
    let entry: YabidiEntry
    @ViewBuilder let content: (WidgetSummary, Bool) -> Content

    var body: some View {
        Group {
            switch entry.content {
            case .summary(let summary): content(summary, entry.isStale)
            case .openApp: WidgetMessage()
            case .unavailable: WidgetMessage(text: "güncellenemedi")
            }
        }
        .containerBackground(for: .widget) { Color.ybSurface }
    }
}

// MARK: - Ana ekran: Bugün (küçük)

struct TodayWidget: Widget {
    var body: some WidgetConfiguration {
        StaticConfiguration(kind: "yabidi.today", provider: YabidiProvider()) { entry in
            HomeWidgetBody(entry: entry) { TodayWidgetView(summary: $0, stale: $1) }
        }
        .configurationDisplayName("Bugün")
        .description("Bugünkü harcaman ve hızlı ekleme.")
        .supportedFamilies([.systemSmall])
    }
}

private struct TodayWidgetView: View {
    let summary: WidgetSummary
    let stale: Bool

    var body: some View {
        VStack(alignment: .leading, spacing: 6) {
            WidgetHeader(title: "Bugün")
            if stale { StaleNote() }
            Spacer(minLength: 0)
            Text(summary.money(summary.todayTotal))
                .font(.system(size: 24, weight: .semibold, design: .rounded))
                .monospacedDigit()
                .minimumScaleFactor(0.7)
                .lineLimit(1)
                .foregroundStyle(.ybText)
                .accessibilityLabel(summary.spokenMoney(summary.todayTotal))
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
            HomeWidgetBody(entry: entry) { BudgetWidgetView(summary: $0, stale: $1) }
        }
        .configurationDisplayName("Bütçe")
        .description("Aylık bütçe ve dikkat isteyen kategoriler.")
        .supportedFamilies([.systemMedium])
    }
}

private struct BudgetWidgetView: View {
    let summary: WidgetSummary
    let stale: Bool

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            HStack(spacing: 8) {
                WidgetHeader(title: summary.monthTitle)
                Spacer(minLength: 0)
                if stale { StaleNote() }
            }
            if summary.budget.count == 0 {
                noBudget
            } else {
                HStack(spacing: 16) {
                    WidgetRing(value: summary.budget.progress, state: summary.budget.state, size: 64)
                    VStack(alignment: .leading, spacing: 8) {
                        ForEach(summary.budget.critical) { line in
                            criticalLine(line)
                        }
                    }
                }
                .frame(maxHeight: .infinity)
                Text("Kalan \(summary.money(summary.budget.remaining)) · \(summary.budget.daysLeft) gün")
                    .font(.footnote).foregroundStyle(.ybTextSecondary)
                    .accessibilityLabel("Kalan \(summary.spokenMoney(summary.budget.remaining)), \(summary.budget.daysLeft) gün")
            }
        }
        .widgetURL(URL(string: "yabidi://budget"))
    }

    private func criticalLine(_ line: WidgetSummary.BudgetLine) -> some View {
        VStack(alignment: .leading, spacing: 4) {
            HStack {
                Text(line.category.title).font(.footnote).foregroundStyle(.ybText)
                Spacer()
                Text(fraction(line))
                    .font(.footnote.weight(.semibold)).monospacedDigit().foregroundStyle(.ybText)
            }
            GeometryReader { geo in
                ZStack(alignment: .leading) {
                    Capsule().fill(line.state.track)
                    Capsule().fill(line.state.fill)
                        .frame(width: geo.size.width * min(1, line.progress))
                        .widgetAccentable()
                }
            }
            .frame(height: 6)
        }
    }

    /// "1.720 / 1.500" (gizli modda "••••").
    private func fraction(_ line: WidgetSummary.BudgetLine) -> String {
        guard let spent = line.spent, let limit = line.limit else { return Fmt.hidden }
        return "\(Fmt.number(spent, fraction: 0)) / \(Fmt.number(limit, fraction: 0))"
    }

    private var noBudget: some View {
        VStack(alignment: .leading, spacing: 4) {
            Spacer(minLength: 0)
            Text("Henüz bütçen yok").font(.subheadline.weight(.semibold)).foregroundStyle(.ybText)
            Text("Kurunca ayın durumu burada görünür.").font(.footnote).foregroundStyle(.ybTextSecondary)
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .leading)
    }
}

// MARK: - Ana ekran: Net değer (küçük)

struct NetWorthWidget: Widget {
    var body: some WidgetConfiguration {
        StaticConfiguration(kind: "yabidi.networth", provider: YabidiProvider()) { entry in
            HomeWidgetBody(entry: entry) { NetWorthWidgetView(summary: $0, stale: $1) }
        }
        .configurationDisplayName("Net değer")
        .description("Varlıklar eksi borçlar.")
        .supportedFamilies([.systemSmall])
    }
}

private struct NetWorthWidgetView: View {
    let summary: WidgetSummary
    let stale: Bool

    var body: some View {
        VStack(alignment: .leading, spacing: 6) {
            WidgetHeader(title: "Net değer")
            if stale { StaleNote() }
            Spacer(minLength: 0)
            Text(summary.money(summary.netWorth.value))
                .font(.system(size: 24, weight: .semibold, design: .rounded))
                .monospacedDigit()
                .minimumScaleFactor(0.7)
                .lineLimit(1)
                .foregroundStyle(.ybText)
                .accessibilityLabel(summary.spokenMoney(summary.netWorth.value))
            // Bu ayki değişim: artışta yukarı ok ve pozitif renk, azalışta aşağı ok ve ikincil renk (Hesaplar ekranı gibi).
            // Gizli modda sunucu değişimi göndermez; yön de gösterilmez.
            if let change = summary.netWorth.changeThisMonth {
                let rising = change >= 0
                Label(Fmt.money(change, currency: summary.currency, sign: .always),
                      systemImage: rising ? "arrow.up.right" : "arrow.down.right")
                    .font(.footnote)
                    .monospacedDigit()
                    .foregroundStyle(rising ? Color.ybPositive : Color.ybTextSecondary)
            } else {
                Text(Fmt.hidden).font(.footnote).foregroundStyle(.ybTextSecondary)
                    .accessibilityLabel("gizli tutar")
            }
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
        switch entry.content {
        case .summary(let summary): content(summary, stale: entry.isStale)
        case .openApp: message("yabidi’yi aç")
        case .unavailable: message("güncellenemedi")
        }
    }

    @ViewBuilder
    private func content(_ summary: WidgetSummary, stale: Bool) -> some View {
        switch family {
        case .accessoryCircular:
            Gauge(value: min(1, summary.budget.progress)) {
                Text("Bütçe")
            } currentValueLabel: {
                Text(summary.budget.count == 0 ? "—" : Fmt.percent(summary.budget.progress * 100)).monospacedDigit()
            }
            .gaugeStyle(.accessoryCircularCapacity)
            .accessibilityLabel(stale ? "Bütçe, güncellenemedi" : "Bütçe")
            .widgetURL(URL(string: "yabidi://budget"))
        case .accessoryRectangular:
            if let p = summary.nextPayment {
                VStack(alignment: .leading, spacing: 1) {
                    // Güncellenemediyse kalan gün yazılmaz (gün geçmiş olabilir); tarih doğrudur.
                    Label(stale ? "\(Fmt.dayMonth(p.date)) · güncellenemedi" : "\(Fmt.dayMonth(p.date)) · \(DueRule.text(daysLeft: p.daysLeft))",
                          systemImage: stale ? "exclamationmark.arrow.triangle.2.circlepath" : "calendar")
                        .font(.caption.weight(.semibold))
                    Text(p.title).font(.subheadline.weight(.semibold))
                    Text(summary.money(p.amount, currency: p.currency))
                        .font(.system(.body, design: .rounded, weight: .semibold)).monospacedDigit()
                        .accessibilityLabel(summary.spokenMoney(p.amount, currency: p.currency))
                }
                .widgetURL(URL(string: "yabidi://debt/\(p.accountId.uuidString)"))
            } else {
                VStack(alignment: .leading, spacing: 1) {
                    Text("Yaklaşan ödeme yok").font(.subheadline)
                    if stale { Text("güncellenemedi").font(.caption) }
                }
            }
        default:
            if stale {
                Label("Bugün \(summary.money(summary.todayTotal))", systemImage: "exclamationmark.arrow.triangle.2.circlepath")
                    .monospacedDigit()
            } else {
                Text("Bugün \(summary.money(summary.todayTotal))").monospacedDigit()
            }
        }
    }

    /// Özet yokken (token yok ya da ilk özet alınamadı): işaret ve mesaj.
    @ViewBuilder
    private func message(_ text: String) -> some View {
        switch family {
        case .accessoryCircular:
            ZStack {
                AccessoryWidgetBackground()
                Image("mark").resizable().renderingMode(.template).scaledToFit()
                    .frame(width: 24, height: 24)
                    .widgetAccentable()
            }
            .accessibilityLabel(text)
        case .accessoryRectangular:
            HStack(spacing: 6) {
                Image("mark").resizable().renderingMode(.template).scaledToFit()
                    .frame(width: 18, height: 18)
                    .widgetAccentable()
                Text(text).font(.headline)
            }
            .frame(maxWidth: .infinity, alignment: .leading)
            .accessibilityElement(children: .combine)
        default:
            Text(text)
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
