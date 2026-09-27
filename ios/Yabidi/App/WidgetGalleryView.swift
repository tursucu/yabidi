#if DEBUG
import SwiftUI
import WidgetKit

/// DEBUG: widget'lar uygulamanın içinde, widget boyutlarında çizilir (her dilde metin kontrolü ve ekran görüntüleri):
/// `-ybWidgetGallery YES`. Veri örnek veri modunun setidir (`DemoMarket.current`); görünümler widget'ın kendi
/// görünümleridir (Shared/Widgets/WidgetViews.swift). Boyutlar 6,3 inç iPhone'un widget ölçüleri.
struct WidgetGalleryView: View {
    static var isRequested: Bool { UserDefaults.standard.bool(forKey: "ybWidgetGallery") }

    private var entry: YabidiEntry { .sample(market: DemoMarket.current) }
    private var stale: YabidiEntry { YabidiEntry(date: .now, content: entry.content, isStale: true) }

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 18) {
                HStack(spacing: 18) {
                    home(width: 170, entry) { TodayWidgetView(summary: $0, stale: $1) }
                    home(width: 170, entry) { NetWorthWidgetView(summary: $0, stale: $1) }
                }
                home(width: 358, entry) { BudgetWidgetView(summary: $0, stale: $1) }
                HStack(spacing: 18) {
                    lock(.accessoryCircular, width: 72, height: 72, entry)
                    lock(.accessoryRectangular, width: 172, height: 76, entry)
                }
                lock(.accessoryInline, width: 358, height: 28, entry)
                // Güncellenemedi ve özet yok hâlleri.
                HStack(spacing: 18) {
                    home(width: 170, stale) { TodayWidgetView(summary: $0, stale: $1) }
                    home(width: 170, YabidiEntry.openApp()) { TodayWidgetView(summary: $0, stale: $1) }
                }
                lock(.accessoryRectangular, width: 172, height: 76, stale)
            }
            .padding(16)
        }
        .background(Color.ybBg.ignoresSafeArea())
    }

    private func home(width: CGFloat, _ entry: YabidiEntry,
                      @ViewBuilder content: @escaping (WidgetSummary, Bool) -> some View) -> some View {
        HomeWidgetBody(entry: entry, content: content)
            .padding(16)
            .frame(width: width, height: 170)
            .background(Color.ybSurface, in: RoundedRectangle(cornerRadius: 22, style: .continuous))
    }

    private func lock(_ family: WidgetFamily, width: CGFloat, height: CGFloat, _ entry: YabidiEntry) -> some View {
        LockScreenView(entry: entry, familyOverride: family)
            .foregroundStyle(.white)
            .padding(6)
            .frame(width: width, height: height)
            .background(Color.black.opacity(0.75), in: RoundedRectangle(cornerRadius: 14, style: .continuous))
            .environment(\.colorScheme, .dark)
    }
}
#endif
