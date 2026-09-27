import SwiftUI

/// Beş sabit sekme. Sekme çubuğu kaydırınca küçülür (iOS 26). Sheet'ler, tam ekranlar ve bant burada sunulur.
struct MainTabView: View {
    @Environment(AppStore.self) private var store
    @Environment(Router.self) private var router
    @State private var assistant = AssistantModel(engine: DemoChat.engine())

    var body: some View {
        // Bant, TabView'in üstünde ayrı bir katmanda: iOS 26'da TabView'e eklenen overlay sekme içeriğinin altında kalıyor.
        ZStack(alignment: .bottom) {
            tabs
            toastOverlay
        }
    }

    private var tabs: some View {
        @Bindable var router = router

        return TabView(selection: $router.tab) {
            Tab(.tabSummary, systemImage: "chart.pie", value: AppTab.home) {
                NavigationStack(path: $router.homePath) {
                    HomeView().ybRouteDestinations()
                }
            }
            Tab(.tabTransactions, systemImage: "list.bullet.rectangle", value: AppTab.transactions) {
                NavigationStack(path: $router.transactionsPath) {
                    TransactionsView().ybRouteDestinations()
                }
            }
            Tab(.tabAssistant, systemImage: "sparkles", value: AppTab.assistant) {
                NavigationStack(path: $router.assistantPath) {
                    AssistantView().ybRouteDestinations()
                }
            }
            Tab(.tabPlans, systemImage: "target", value: AppTab.plans) {
                NavigationStack(path: $router.plansPath) {
                    PlansView().ybRouteDestinations()
                }
            }
            Tab(.tabAccounts, systemImage: "wallet.bifold", value: AppTab.accounts) {
                NavigationStack(path: $router.accountsPath) {
                    AccountsView().ybRouteDestinations()
                }
            }
        }
        .tint(.ybPrimary)
        .tabBarMinimizeBehavior(.onScrollDown)
        .environment(assistant)
        .sheet(item: $router.sheet) { route in
            sheetContent(route)
                .environment(store)
                .environment(router)
                .environment(assistant)
                .onAppear { router.sheetOnScreen = true }
                .onDisappear { router.sheetOnScreen = false }
        }
        .fullScreenCover(item: $router.fullScreen) { route in
            fullScreenContent(route)
                .environment(store)
                .environment(router)
                .environment(assistant)
        }
        .onOpenURL(perform: handleDeepLink)
        #if DEBUG
        // Ekran görüntüleri için açılışta bir ekranı açar: `-ybOpen yabidi://paywall`.
        .task {
            guard let raw = UserDefaults.standard.string(forKey: "ybOpen"), let url = URL(string: raw) else { return }
            try? await Task.sleep(for: .milliseconds(300))
            handleDeepLink(url)
        }
        // Mağaza görüntüleri için örnek sohbet: `-ybDemoChat spec/demo-chat.us.json` (DemoChat.swift).
        .task { await DemoChat.play(assistant, store: store) }
        #endif
        .onChange(of: IntentBridge.shared.pendingDraft, initial: true) { _, draft in
            guard let draft else { return }
            router.present(.addTransaction(draft: draft))
            IntentBridge.shared.pendingDraft = nil
        }
        .onChange(of: store.highlightedTransactionID) { _, id in
            guard id != nil else { return }
            Task {
                try? await Task.sleep(for: .seconds(1.5))
                if store.highlightedTransactionID == id { store.highlightedTransactionID = nil }
            }
        }
    }

    /// Widget, bildirim, kısayol ve web sitesi bağlantıları. Ekranlar (`<id>` UUID):
    /// `add`, `scan`, `assistant`, `budget`, `goals`, `debts`, `transactions`, `accounts`, `report`, `notifications`,
    /// `settings`, `profile`, `search`, `recurring`, `filter`, `paywall` (`paywall/goals`, `paywall/debtPlan`: nedeniyle),
    /// `account/new`, `account/<id>`, `debt/<id>`,
    /// `debt/<id>/pay`, `goal/new`, `goal/<id>/add`, `tx/<id>`, `tx/<id>/split`.
    private func handleDeepLink(_ url: URL) {
        guard url.scheme == "yabidi" else { return }
        let parts = url.pathComponents.filter { $0 != "/" }
        let idArg = parts.first.flatMap(UUID.init(uuidString:))
        let action = parts.dropFirst().first
        switch url.host() {
        case "add": router.present(.addTransaction())
        case "scan":
            if Capabilities.documentReading { router.requestAttachment(.camera) } else { router.tab = .assistant }
        case "assistant": router.tab = .assistant
        case "budget": router.openPlans(.budget)
        case "goals": router.openPlans(.goals)
        case "debts": router.openPlans(.debts)
        case "transactions": router.tab = .transactions
        case "accounts": router.tab = .accounts
        case "report": router.open(.report, in: .home)
        case "notifications": router.open(.notifications, in: .home)
        case "settings": router.open(.settings, in: .home)
        case "profile":
            router.open(.settings, in: .home)
            router.homePath.append(Route.profile)
        case "search": router.open(.search, in: .transactions)
        case "recurring": router.open(.recurring, in: .transactions)
        case "filter":
            router.tab = .transactions
            router.present(.filter)
        case "paywall": router.present(.paywall(parts.first.flatMap(PremiumFeature.init(rawValue:))))
        case "account":
            if parts.first == "new" { router.open(.addAccount, in: .accounts) }
            else if let idArg { router.open(.accountDetail(idArg), in: .accounts) }
        case "debt":
            guard let idArg else { break }
            if action == "pay" { router.present(.payment(idArg)) } else { router.open(.debtDetail(idArg), in: .plans) }
        case "goal":
            if parts.first == "new" {
                router.openPlans(.goals)
                router.presentNewGoal(store)
            } else if let idArg, action == "add" {
                router.present(.addMoney(idArg))
            }
        case "tx":
            guard let idArg else { break }
            if action == "split" { router.present(.split(idArg)) } else { router.open(.transactionDetail(idArg), in: .transactions) }
        default: break
        }
    }

    @ViewBuilder
    private func sheetContent(_ route: SheetRoute) -> some View {
        switch route {
        case .addTransaction(let draft, let editing): AddTransactionView(draft: draft, editingID: editing)
        case .filter: FilterView()
        case .split(let id): SplitView(transactionID: id)
        case .newGoal: NewGoalView()
        case .payment(let id): PaymentView(debtID: id)
        case .paywall(let feature): PaywallView(feature: feature)
        case .addMoney(let id): AddMoneyView(goalID: id)
        }
    }

    @ViewBuilder
    private func fullScreenContent(_ route: FullScreenRoute) -> some View {
        switch route {
        case .camera: CameraView()
        case .paidOff(let id): PaidOffView(debtID: id)
        case .goalDone(let id): GoalDoneView(goalID: id)
        }
    }

    @ViewBuilder
    private var toastOverlay: some View {
        if let toast = router.toast {
            YBToast(toast: toast) {
                toast.undo?()
                withAnimation(.smooth(duration: 0.3)) { router.toast = nil }
            } onDismiss: {
                withAnimation(.smooth(duration: 0.3)) { router.toast = nil }
            }
            // Asistan sekmesinde yazma çubuğunun üstünde durur.
            .padding(.bottom, router.tab == .assistant ? 150 : 96)
            .transition(.move(edge: .bottom).combined(with: .opacity))
            .task(id: toast.id) {
                UIAccessibility.post(notification: .announcement, argument: toast.message)
                try? await Task.sleep(for: .seconds(6))
                if router.toast?.id == toast.id {
                    withAnimation(.smooth(duration: 0.3)) { router.toast = nil }
                }
            }
        }
    }
}
