import SwiftUI

extension View {
    /// Sekme içi push hedefleri. Her sekmenin kök ekranına uygulanır.
    func ybRouteDestinations() -> some View {
        navigationDestination(for: Route.self) { route in
            switch route {
            case .notifications: NotificationsView()
            case .report: ReportView()
            case .settings: SettingsView()
            case .profile: ProfileView()
            case .transactionDetail(let id): TransactionDetailView(transactionID: id)
            case .search: SearchView()
            case .recurring: RecurringView()
            case .accountDetail(let id): AccountDetailView(accountID: id)
            case .debtDetail(let id): DebtDetailView(accountID: id)
            case .addAccount: AddAccountView()
            }
        }
    }
}
