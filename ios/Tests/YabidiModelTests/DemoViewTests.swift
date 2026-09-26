import Foundation
import Testing
@testable import YabidiModel

/// spec/mock-view.json: sunucunun spec/mock-data.json'dan 26 Eylül 2026 için hesapladığı görünüm (uygulamanın
/// financeView sorgusunun yanıtı) ve örnek sayfaların önizlemeleri. Örnek veri modu bu dosyanın paketteki kopyasını
/// okur; telefon hiçbir değeri hesaplamaz.
@Suite("spec/mock-view.json ve örnek veri modu")
struct DemoViewTests {
    static let bundled = Fixture.directory.deletingLastPathComponent()
        .appendingPathComponent("ios/Shared/Model/DemoData/mock-view.json")

    @Test("Paketteki kopya spec dosyasıyla birebir aynı")
    func bundledCopyMatchesSpec() throws {
        let spec = try Data(contentsOf: Fixture.url("mock-view.json"))
        let copy = try Data(contentsOf: Self.bundled)
        #expect(spec == copy, "cp spec/mock-view.json ios/Shared/Model/DemoData/mock-view.json")
    }

    @Test("Dosya uygulamanın görünüm modeline çözülür")
    func decodes() throws {
        let file = try JSONDecoder().decode(DemoFile.self, from: Data(contentsOf: Fixture.url("mock-view.json")))
        let view = file.financeView
        #expect(view.accounts.count == 8)
        #expect(view.transactions.count == 42)
        #expect(view.goals.map(\.name) == ["Acil durum fonu", "Yaz tatili", "Yeni telefon"])
        #expect(view.txExtras.count == view.transactions.count)
        #expect(view.today == AppClock.today)
        #expect(view.currentMonth == AppClock.startOfMonth(AppClock.today))
        #expect(file.previews?.payment?.isEmpty == false)
        #expect(FinanceView.demo == view, "paketteki kopya okunamadı")
    }

    /// Tasarımdaki rakamlar (MockData belgesi): telefon bunları sunucu görünümünden okur, hesaplamaz.
    @Test("Örnek mağaza tasarımdaki rakamları gösterir")
    func storeShowsDesignNumbers() throws {
        let store = AppStore(mode: .demo)
        #expect(store.netWorth == (try dec("23397.70")))
        #expect(store.assetsTotal == (try dec("76320.00")))
        #expect(store.liabilitiesTotal == (try dec("52922.30")))
        #expect(store.netWorthChangeThisMonth == (try dec("1237.70")))
        #expect(store.monthIncome == (try dec("42500.00")))
        #expect(store.monthExpense == (try dec("31860.40")))
        #expect(store.monthNet == (try dec("10639.60")))
        #expect(store.budgetLimitTotal == (try dec("37500.00")))
        #expect(store.budgetSpentTotal == (try dec("31860.40")))
        #expect(store.budgetRemaining == (try dec("5639.60")))
        #expect(store.budgetState == .warning)
        #expect(store.daysLeftInMonth == 4)
        #expect(store.todayTotal == (try dec("-1732.40")))
        #expect(store.todaysTransactions.first?.id == MockData.ID.mahalleMarketToday)
        #expect(store.todaysTransactions.count == 5)
        #expect(store.upcomingPayments.map(\.title) == ["İhtiyaç kredisi", "Garanti Bonus"])
        #expect(store.upcomingPayments.map(\.daysLeft) == [5, 16])
        #expect(store.topBudgetAlert.over?.category == .entertainment)
        #expect(store.topBudgetAlert.warning?.category == .food)
        #expect(store.spent(.market) == (try dec("4210.00")))
        #expect(store.categorySpend(.market)?.previousAmount == (try dec("4784.00")))
        #expect(store.totalSaved == (try dec("33400.00")))
        #expect(store.savedThisMonth == (try dec("2600.00")))
        #expect(store.activeGoals.map(\.id) == [MockData.ID.acilFon, MockData.ID.yazTatili])
        #expect(store.recurringMonthlyTotal == (try dec("14966.08")))
        #expect(store.recurringOverview.incomeSharePercent == 35)
        #expect(store.history.count == 5)
        #expect(store.debtPlan?.months == 9)
        #expect(store.debtPlan?.totalInterest == (try dec("7442.76")))
        #expect(store.debts.budgetMin == (try dec("5000.00")))
        #expect(store.unreadNotificationCount == 3)
        #expect(store.debtMonthlyBudget == 7_500)
        #expect(store.aiMessagesUsed == 7)
        // Kurulumun bütçe adımı: son 3 ayın ortalaması ve seçenekler.
        #expect(store.budgetStart?.averageExpense == (try dec("35200.00")))
        #expect(store.budgetStart?.averageMonths == 3)
        #expect(store.budgetStart?.suggestedTotal == 37_500)
        #expect(store.budgetStart?.presets.map(\.value) == [30_000, 35_000, 37_500])
    }

    @Test("Dışa aktarımın sorgusu uygulamanın sorgusuyla aynı")
    func exportQueryMatchesApp() throws {
        let url = Fixture.directory.deletingLastPathComponent()
            .appendingPathComponent("api/internal/calc/demoexport/testdata/financeview.graphql")
        let export = try String(contentsOf: url, encoding: .utf8)
        let words = { (text: String) in text.split(whereSeparator: \.isWhitespace).joined(separator: " ") }
        guard let start = export.range(of: "fragment View") else {
            Issue.record("dışa aktarım belgesinde View parçası yok")
            return
        }
        #expect(words(String(export[start.lowerBound...])) == words(FinanceDocuments.viewFragments),
                "api/internal/calc/demoexport/testdata/financeview.graphql uygulamanın sorgusundan ayrıldı")
    }

    @Test("Süzgeçsiz gün toplamları liste başlıklarına gider")
    func daySections() throws {
        let store = AppStore(mode: .demo)
        let sections = store.daySections(store.transactions)
        #expect(sections.first?.day == AppClock.today)
        #expect(sections.first?.total == (try dec("-1732.40")))
        #expect(sections.allSatisfy { $0.total != nil })
        // 25 Eylül: maaş − iki gider.
        #expect(sections.dropFirst().first?.total == (try dec("41264.00")))
    }

    @Test("Örnek veride işlem kaydedilmez, önizleme yalnızca dosyadaysa gelir")
    func demoIsReadOnly() async throws {
        let store = AppStore(mode: .demo)
        await #expect(throws: FinanceOperationError.demoReadOnly) {
            try await store.perform(.deleteTransaction(MockData.ID.mahalleMarketToday))
        }
        // Asistanın "ayda 1.000 ₺ fazla" simülasyonu dosyada; başka tutar yok.
        let plus1000 = try await store.simulateDebtPlan(DebtPlanRequest(extraMonthly: 1_000))
        #expect(plus1000.monthlyBudget == 8_500)
        #expect(plus1000.months == 7)
        #expect(plus1000.totalInterest == (try dec("6543.21")))
        await #expect(throws: FinanceOperationError.demoReadOnly) {
            _ = try await store.simulateDebtPlan(DebtPlanRequest(extraMonthly: 300))
        }
        let request = FinancePreviewRequest.payment(debtID: MockData.ID.garanti, amount: try dec("8742.30"), fromAccountID: MockData.ID.maas)
        guard case .payment(let preview) = try await store.preview(request) else {
            Issue.record("ödeme önizlemesi yok")
            return
        }
        #expect(preview.sourceRemaining == (try dec("8337.70")))
        #expect(preview.closesDebt)
        let other = FinancePreviewRequest.payment(debtID: MockData.ID.garanti, amount: 100, fromAccountID: MockData.ID.maas)
        await #expect(throws: FinanceOperationError.demoReadOnly) { _ = try await store.preview(other) }
    }
}

/// İşlemin yanıtı belleğe yazılır; sunucu yoksa gerçek modda işlem yapılmaz.
@Suite("AppStore işlemleri")
struct AppStoreOperationTests {
    @MainActor
    final class FakeBackend: FinanceBackend {
        var operations: [FinanceOperation] = []
        var next = FinanceView()

        func perform(_ operation: FinanceOperation) async throws -> FinanceView {
            operations.append(operation)
            return next
        }

        func debtPlan(_ request: DebtPlanRequest) async throws -> DebtPlan {
            throw FinanceOperationError.unavailable
        }

        func preview(_ request: FinancePreviewRequest) async throws -> FinancePreview {
            throw FinanceOperationError.unavailable
        }
    }

    @Test("Yanıttaki görünüm belleğe yazılır")
    @MainActor
    func appliesReturnedView() async throws {
        let store = AppStore(mode: .live)
        let backend = FakeBackend()
        var view = FinanceView()
        view.dashboard.netWorth.value = 1_234
        view.profile.userName = "Ayşe"
        backend.next = view
        store.backend = backend
        try await store.perform(.markAllNotificationsRead)
        #expect(backend.operations == [.markAllNotificationsRead])
        #expect(store.netWorth == 1_234)
        #expect(store.userName == "Ayşe")
    }

    @Test("Sunucu bağlantısı yoksa gerçek modda işlem yapılmaz")
    func noBackend() async {
        let store = AppStore(mode: .live)
        await #expect(throws: FinanceOperationError.unavailable) { try await store.perform(.markAllNotificationsRead) }
    }

    @Test("Tutarları gizle hemen görünür ve sunucuya işlem olarak gider")
    @MainActor
    func amountsHidden() async throws {
        let store = AppStore(mode: .live)
        let backend = FakeBackend()
        var view = FinanceView()
        view.profile.amountsHidden = true
        backend.next = view
        store.backend = backend
        store.amountsHidden = true
        #expect(store.amountsHidden)
        #expect(store.money(10) == Fmt.hidden)
        for _ in 0..<20 where backend.operations.isEmpty { await Task.yield() }
        #expect(backend.operations == [.updateProfile(ProfileChange(amountsHidden: true))])
    }

    @Test("Çıkışta bellek boşalır")
    func clearAll() {
        let store = AppStore(mode: .demo)
        store.highlightedTransactionID = MockData.ID.mahalleMarketToday
        store.clearAll()
        #expect(store.transactions.isEmpty && store.accounts.isEmpty && store.netWorth == 0)
        #expect(store.highlightedTransactionID == nil)
    }
}
