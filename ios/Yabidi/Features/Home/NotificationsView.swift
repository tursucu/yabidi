import SwiftUI

/// `YbNotifications`: günlere göre bildirimler. Dokunulan bildirim okunur ve ilgili yere gider;
/// ekrandan çıkınca hepsi okundu sayılır.
struct NotificationsView: View {
    @Environment(AppStore.self) private var store
    @Environment(Router.self) private var router
    @Environment(\.openURL) private var openURL

    var body: some View {
        YBPage {
            if store.notifications.isEmpty {
                YBEmptyState(systemImage: "bell",
                             title: String(localized: .notificationsEmptyTitle),
                             message: String(localized: .notificationsEmptyMessage))
            } else {
                ForEach(sections) { section in
                    YBSectionHeader(title: section.group.title)
                    YBList {
                        ForEach(section.items) { notification in
                            row(notification, group: section.group)
                        }
                    }
                }
            }
        }
        .navigationTitle(.notificationsTitle)
        .navigationBarTitleDisplayMode(.inline)
        .toolbar {
            ToolbarItem(placement: .topBarTrailing) {
                NavigationLink(value: Route.settings) {
                    Image(systemName: "gearshape")
                }
                .accessibilityLabel(.notificationsToolbarSettingsA11y)
            }
        }
        .onDisappear(perform: markAllRead)
    }

    /// Ekrandan çıkınca hepsi okundu sayılır (sunucuda).
    private func markAllRead() {
        guard store.unreadNotificationCount > 0 else { return }
        let store = store
        router.performInBackground { try await store.perform(.markAllNotificationsRead) }
    }

    // MARK: - Gruplama

    private var sections: [HomeNotificationSection] {
        let sorted = store.notifications.sorted { $0.date > $1.date }
        let grouped = Dictionary(grouping: sorted) { HomeNotificationGroup(for: $0.date) }
        return HomeNotificationGroup.allCases.compactMap { group in
            guard let items = grouped[group], !items.isEmpty else { return nil }
            return HomeNotificationSection(group: group, items: items)
        }
    }

    // MARK: - Satır

    private func row(_ notification: AppNotification, group: HomeNotificationGroup) -> some View {
        let style = HomeNotificationStyle(notification)
        let time = timeText(notification.date, group: group)
        return Button {
            open(notification)
        } label: {
            YBRow(title: notification.title, strong: true) {
                InsightIcon(systemImage: style.symbol, fg: style.fg, bg: style.bg)
            } subtitle: {
                Text(verbatim: notification.body)
            } trailing: {
                VStack(alignment: .trailing, spacing: 6) {
                    Text(verbatim: time)
                        .font(.footnote)
                        .monospacedDigit()
                        .foregroundStyle(.ybTextSecondary)
                    if !notification.isRead {
                        Circle()
                            .fill(Color.ybPrimary)
                            .frame(width: 8, height: 8)
                    }
                }
            }
        }
        .buttonStyle(.ybRow)
        .accessibilityLabel(notification.isRead
            ? Text("\(notification.title), \(notification.body), \(time)")
            : Text(.notificationsRowUnreadA11y(title: notification.title, body: notification.body, time: time)))
    }

    /// Bugün ve dün saat ("10:12"), bu hafta kısa gün ("Çar"), daha önce tarih ("21 Eyl").
    private func timeText(_ date: Date, group: HomeNotificationGroup) -> String {
        switch group {
        case .today, .yesterday: Fmt.time(date)
        case .thisWeek: Fmt.weekdayShort(date)
        case .earlier: Fmt.dayMonth(date)
        }
    }

    // MARK: - Dokunma

    /// Okundu işaretlenir (sunucuda) ve bildirimin bağlantısı açılır; bağlantı yoksa türüne göre ilgili sekme.
    private func open(_ notification: AppNotification) {
        if !notification.isRead {
            let store = store
            let id = notification.id
            router.performInBackground { try await store.perform(.markNotificationRead(id)) }
        }
        if let link = notification.link, let url = URL(string: link), url.scheme == "yabidi" {
            openURL(url)
            return
        }
        switch notification.kind {
        case .budget: router.openPlans(.budget)
        case .goal: router.openPlans(.goals)
        case .assistant: router.tab = .assistant
        case .income, .account: router.tab = .accounts
        case .payment: router.openPlans(.debts)
        }
    }
}

// MARK: - Yardımcı tipler

private enum HomeNotificationGroup: Int, CaseIterable, Hashable {
    case today, yesterday, thisWeek, earlier

    init(for date: Date) {
        let calendar = AppClock.calendar
        let day = calendar.startOfDay(for: date)
        if day == AppClock.today {
            self = .today
        } else if let yesterday = calendar.date(byAdding: .day, value: -1, to: AppClock.today), day == yesterday {
            self = .yesterday
        } else if calendar.isDate(date, equalTo: AppClock.today, toGranularity: .weekOfYear) {
            self = .thisWeek
        } else {
            self = .earlier
        }
    }

    var title: String {
        switch self {
        case .today: String(localized: .commonToday)
        case .yesterday: String(localized: .commonYesterday)
        case .thisWeek: String(localized: .notificationsGroupThisWeek)
        case .earlier: String(localized: .notificationsGroupEarlier)
        }
    }
}

private struct HomeNotificationSection: Identifiable {
    let group: HomeNotificationGroup
    let items: [AppNotification]
    var id: HomeNotificationGroup { group }
}

/// Tür ve tona göre ikon: bütçe uyarısı ve ödeme `warning`, aşım `negative`, gelir ve hedef `positive`, asistan `primary`.
private struct HomeNotificationStyle {
    let symbol: String
    let fg: Color
    let bg: Color

    init(_ notification: AppNotification) {
        switch notification.kind {
        case .budget where notification.tone == .over:
            (symbol, fg, bg) = ("exclamationmark.circle.fill", .ybNegative, .ybNegativeSoft)
        case .budget:
            (symbol, fg, bg) = (notification.kind.symbol, .ybWarning, .ybWarningSoft)
        case .payment where notification.tone == .over:
            (symbol, fg, bg) = (notification.kind.symbol, .ybNegative, .ybNegativeSoft)
        case .payment:
            (symbol, fg, bg) = (notification.kind.symbol, .ybWarning, .ybWarningSoft)
        case .income:
            (symbol, fg, bg) = (notification.kind.symbol, .ybPositive, .ybPositiveSoft)
        case .goal:
            (symbol, fg, bg) = ("flag.fill", .ybPositive, .ybPositiveSoft)
        case .assistant:
            (symbol, fg, bg) = (notification.kind.symbol, .ybPrimary, .ybPrimarySoft)
        case .account:
            (symbol, fg, bg) = (notification.kind.symbol, .ybNegative, .ybNegativeSoft)
        }
    }
}

#Preview {
    NavigationStack { NotificationsView() }
        .environment(AppStore(mode: .demo))
        .environment(Router())
}
