import SwiftUI

/// Beş sabit sekme. Sekme çubuğu kaydırınca küçülür (iOS 26). Sheet'ler, tam ekranlar ve bant burada sunulur.
struct MainTabView: View {
    @Environment(AppStore.self) private var store
    @Environment(Router.self) private var router
    @State private var assistant = AssistantModel()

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
            Tab("Özet", systemImage: "chart.pie", value: AppTab.home) {
                NavigationStack(path: $router.homePath) {
                    HomeView().ybRouteDestinations()
                }
            }
            Tab("Hareketler", systemImage: "list.bullet.rectangle", value: AppTab.transactions) {
                NavigationStack(path: $router.transactionsPath) {
                    TransactionsView().ybRouteDestinations()
                }
            }
            Tab("Asistan", systemImage: "sparkles", value: AppTab.assistant) {
                NavigationStack(path: $router.assistantPath) {
                    AssistantView().ybRouteDestinations()
                }
            }
            Tab("Planlar", systemImage: "target", value: AppTab.plans) {
                NavigationStack(path: $router.plansPath) {
                    PlansView().ybRouteDestinations()
                }
            }
            Tab("Hesaplar", systemImage: "wallet.bifold", value: AppTab.accounts) {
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
        }
        .fullScreenCover(item: $router.fullScreen) { route in
            fullScreenContent(route)
                .environment(store)
                .environment(router)
                .environment(assistant)
        }
        .onOpenURL(perform: handleDeepLink)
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

    /// Widget, bildirim ve kısayol dokunuşları: `yabidi://add`, `scan`, `assistant`, `budget`, `goals`, `debts`,
    /// `transactions`, `accounts`, `report`, `debt/<uuid>`, `account/<uuid>`.
    private func handleDeepLink(_ url: URL) {
        guard url.scheme == "yabidi" else { return }
        let idArg = UUID(uuidString: url.lastPathComponent)
        switch url.host() {
        case "add": router.present(.addTransaction())
        case "scan": router.presentFullScreen(.camera)
        case "assistant": router.tab = .assistant
        case "budget": router.openPlans(.budget)
        case "goals": router.openPlans(.goals)
        case "debts": router.openPlans(.debts)
        case "transactions": router.tab = .transactions
        case "accounts": router.tab = .accounts
        case "report": router.open(.report, in: .home)
        case "debt": if let idArg { router.open(.debtDetail(idArg), in: .plans) }
        case "account": if let idArg { router.open(.accountDetail(idArg), in: .accounts) }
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
        case .paywall: PaywallView()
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
            ToastView(toast: toast) {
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
