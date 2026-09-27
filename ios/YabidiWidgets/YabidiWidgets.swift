import SwiftUI
import WidgetKit
import AppIntents

// Widget'ların verisi ve görünümleri (YabidiEntry, *WidgetView, LockScreenView): Shared/Widgets/WidgetViews.swift.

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

// MARK: - Ana ekran: Bugün (küçük)

struct TodayWidget: Widget {
    var body: some WidgetConfiguration {
        StaticConfiguration(kind: "yabidi.today", provider: YabidiProvider()) { entry in
            HomeWidgetBody(entry: entry) { TodayWidgetView(summary: $0, stale: $1) }
        }
        .configurationDisplayName(.widgetTodayName)
        .description(.widgetTodayDescription)
        .supportedFamilies([.systemSmall])
    }
}

// MARK: - Ana ekran: Bütçe (orta)

struct BudgetWidget: Widget {
    var body: some WidgetConfiguration {
        StaticConfiguration(kind: "yabidi.budget", provider: YabidiProvider()) { entry in
            HomeWidgetBody(entry: entry) { BudgetWidgetView(summary: $0, stale: $1) }
        }
        .configurationDisplayName(.widgetBudgetName)
        .description(.widgetBudgetDescription)
        .supportedFamilies([.systemMedium])
    }
}

// MARK: - Ana ekran: Net değer (küçük)

struct NetWorthWidget: Widget {
    var body: some WidgetConfiguration {
        StaticConfiguration(kind: "yabidi.networth", provider: YabidiProvider()) { entry in
            HomeWidgetBody(entry: entry) { NetWorthWidgetView(summary: $0, stale: $1) }
        }
        .configurationDisplayName(.widgetNetWorthName)
        .description(.widgetNetWorthDescription)
        .supportedFamilies([.systemSmall])
    }
}

// MARK: - Kilit ekranı

struct LockScreenWidget: Widget {
    var body: some WidgetConfiguration {
        StaticConfiguration(kind: "yabidi.lock", provider: YabidiProvider()) { entry in
            LockScreenView(entry: entry)
                .containerBackground(for: .widget) { Color.clear }
        }
        .configurationDisplayName(.widgetLockName)
        .description(.widgetLockDescription)
        .supportedFamilies([.accessoryCircular, .accessoryRectangular, .accessoryInline])
    }
}

// MARK: - Kontrol Merkezi

struct AddExpenseControl: ControlWidget {
    var body: some ControlWidgetConfiguration {
        StaticControlConfiguration(kind: "yabidi.control.add") {
            ControlWidgetButton(action: OpenURLIntent(URL(string: "yabidi://add")!)) {
                Label(.widgetControlAddExpense, systemImage: "plus")
            }
        }
        .displayName(.widgetControlAddExpense)
    }
}

// "Fiş tara" kontrolü v1'de yok: fiş okuma yayında değil (docs/launch/app-review.md A4).

struct AskAssistantControl: ControlWidget {
    var body: some ControlWidgetConfiguration {
        StaticControlConfiguration(kind: "yabidi.control.assistant") {
            ControlWidgetButton(action: OpenURLIntent(URL(string: "yabidi://assistant")!)) {
                Label(.widgetControlAskAssistant, systemImage: "sparkles")
            }
        }
        .displayName(.widgetControlAskAssistant)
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
        AskAssistantControl()
    }
}
