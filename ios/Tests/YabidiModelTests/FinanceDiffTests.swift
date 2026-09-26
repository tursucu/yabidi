import Foundation
import Testing
@testable import YabidiModel

/// Eşitleme karşılaştırması ve partiler (docs/decisions/data-on-server.md).
@Suite("FinanceDiff")
struct FinanceDiffTests {
    /// Örnek verinin sabit kimlikli hâli (spec/mock-data.json ile aynı kimlikler).
    static func base() throws -> FinanceState {
        let s = try MockSnapshot.fromMockData()
        let profile = FinanceProfile(userName: s.userName, onboarded: true, debtMonthlyBudget: 7_500, aiMessagesUsed: 7,
                                     netWorthSnapshots: [NetWorthSnapshot(month: "2026-07", value: 20_400),
                                                         NetWorthSnapshot(month: "2026-08", value: 22_160)])
        return FinanceState(profile: profile, accounts: s.accounts, transactions: s.transactions, budgets: s.budgets,
                            goals: s.goals, recurring: s.recurring, notifications: s.notifications)
    }

    static func transaction(_ index: Int) -> Transaction {
        Transaction(id: UUID(), title: "Hareket \(index)", amount: Decimal(index + 1), kind: .expense, category: .market,
                    accountID: MockData.ID.maas, date: AppClock.date(2026, 9, 1 + index % 28))
    }

    @Test("Aynı hâlde değişiklik yok; sıra farkı değişiklik sayılmaz")
    func noChanges() throws {
        let state = try Self.base()
        #expect(FinanceDiff.changes(from: state, to: state).isEmpty)
        #expect(FinanceDiff.batches(from: state, to: state).isEmpty)

        var reordered = state
        reordered.transactions.reverse()
        reordered.accounts.swapAt(0, 1)
        reordered.profile.netWorthSnapshots.reverse()
        #expect(FinanceDiff.changes(from: state, to: reordered).isEmpty)
        #expect(FinanceDiff.batches(from: state, to: reordered).isEmpty)
    }

    @Test("Hesaplar: ekle, değiştir, sil")
    func accounts() throws {
        try check(\.accounts, \.upsertAccounts, \.deleteAccounts,
                  make: { Account(id: $0, name: "Yeni hesap", institution: "Banka", kind: .bank, balance: 100) },
                  change: { $0.balance += 1 })
    }

    @Test("Hareketler: ekle, değiştir, sil")
    func transactions() throws {
        try check(\.transactions, \.upsertTransactions, \.deleteTransactions,
                  make: { Transaction(id: $0, title: "Kahve", amount: 85, kind: .expense, category: .food, accountID: nil,
                                      date: AppClock.date(2026, 9, 26, 8, 20)) },
                  change: { $0.note = "Not eklendi" })
    }

    @Test("Bütçeler: ekle, değiştir, sil")
    func budgets() throws {
        try check(\.budgets, \.upsertBudgets, \.deleteBudgets,
                  make: { Budget(id: $0, category: .education, limit: 500) },
                  change: { $0.isFixed.toggle() })
    }

    @Test("Hedefler: ekle, değiştir, sil")
    func goals() throws {
        try check(\.goals, \.upsertGoals, \.deleteGoals,
                  make: { Goal(id: $0, name: "Bisiklet", symbol: "bicycle", target: 9_000, saved: 0, deadline: nil) },
                  change: { $0.saved += 250 })
    }

    @Test("Tekrarlayanlar: ekle, değiştir, sil")
    func recurring() throws {
        try check(\.recurring, \.upsertRecurring, \.deleteRecurring,
                  make: { RecurringPayment(id: $0, title: "Bulut depolama", amount: 39, category: .bills, accountID: nil,
                                           frequency: .monthly, nextDate: AppClock.date(2026, 10, 3)) },
                  change: { $0.isPaused.toggle() })
    }

    @Test("Bildirimler: ekle, değiştir, sil")
    func notifications() throws {
        try check(\.notifications, \.upsertNotifications, \.deleteNotifications,
                  make: { AppNotification(id: $0, title: "Yeni", body: "Gövde", date: AppClock.date(2026, 9, 26), kind: .goal) },
                  change: { $0.isRead.toggle() })
    }

    /// İlk kayıt değişir, ikincisi silinir, yenisi sona eklenir: yalnızca o koleksiyonun alanları dolar.
    private func check<T: Identifiable & Equatable>(
        _ path: WritableKeyPath<FinanceState, [T]>,
        _ upserts: KeyPath<FinanceChanges, [T]?>,
        _ deletes: KeyPath<FinanceChanges, [UUID]?>,
        make: (UUID) -> T,
        change: (inout T) -> Void
    ) throws where T.ID == UUID {
        let baseline = try Self.base()
        try #require(baseline[keyPath: path].count >= 2)
        var current = baseline
        change(&current[keyPath: path][0])
        let changed = current[keyPath: path][0]
        let removed = current[keyPath: path].remove(at: 1)
        let added = make(UUID())
        current[keyPath: path].append(added)

        let changes = FinanceDiff.changes(from: baseline, to: current)
        #expect(changes[keyPath: upserts] == [changed, added])
        #expect(changes[keyPath: deletes] == [removed.id])
        #expect(changes.profile == nil)
        #expect(changes.entityCount == 3)
        #expect(FinanceDiff.changes(from: baseline.applying(changes), to: current).isEmpty)
    }

    @Test("Profil: bir alan değişince tamamı gider")
    func profile() throws {
        let baseline = try Self.base()
        let edits: [(inout FinanceProfile) -> Void] = [
            { $0.userName = "Ali" },
            { $0.onboarded = false },
            { $0.debtStrategy = .snowball },
            { $0.debtMonthlyBudget = 8_000 },
            { $0.aiMessagesUsed += 1 },
            { $0.amountsHidden.toggle() },
            { $0.netWorthSnapshots.append(NetWorthSnapshot(month: "2026-09", value: 23_397.7)) },
            { $0.netWorthSnapshots[0].value += 1 },
        ]
        for edit in edits {
            var current = baseline
            edit(&current.profile)
            let changes = FinanceDiff.changes(from: baseline, to: current)
            #expect(changes.profile == current.profile.normalized)
            #expect(changes.entityCount == 0)
            let batches = FinanceDiff.batches(from: baseline, to: current)
            #expect(batches == [FinanceChanges(profile: current.profile.normalized)])
            #expect(FinanceDiff.changes(from: baseline.applying(changes), to: current).isEmpty)
        }
    }

    @Test("Partiler en çok 200 kayıt; profil yalnızca ilk partide", arguments: [0, 1, 199, 200, 201, 399, 400, 401, 1_000])
    func batching(count: Int) throws {
        var current = FinanceState()
        current.profile.userName = "Ayşe"
        current.transactions = (0..<count).map(Self.transaction)

        let batches = FinanceDiff.batches(from: FinanceState(), to: current)
        #expect(batches.count == max(1, (count + 199) / 200))
        #expect(batches.allSatisfy { $0.entityCount <= FinanceDiff.batchLimit })
        #expect(batches.map(\.entityCount).reduce(0, +) == count)
        #expect(batches.first?.profile == current.profile)
        #expect(batches.dropFirst().allSatisfy { $0.profile == nil })
        #expect(batches.flatMap { $0.upsertTransactions ?? [] } == current.transactions)
        #expect(batches.allSatisfy(Self.upsertsAndDeletesAreDisjoint))

        // Partiler sırayla tabana işlenince bellekteki hâle varılır.
        var baseline = FinanceState()
        for batch in batches { baseline = baseline.applying(batch) }
        #expect(FinanceDiff.changes(from: baseline, to: current).isEmpty)
    }

    @Test("Karışık partiler: önce eklenen ve değişenler, sonra silinenler; sınır koleksiyonlar arasında da geçerli")
    func mixedBatches() throws {
        var baseline = FinanceState()
        baseline.transactions = (0..<150).map(Self.transaction)
        baseline.goals = (0..<60).map { Goal(id: UUID(), name: "Hedef \($0)", symbol: "star", target: 1_000, saved: 0, deadline: nil) }
        var current = baseline
        current.transactions = []
        for i in 0..<50 { current.goals[i].saved += 10 }
        current.accounts = (0..<120).map { Account(id: UUID(), name: "Hesap \($0)", institution: "Banka", kind: .cash, balance: 0) }

        let batches = FinanceDiff.batches(from: baseline, to: current)
        #expect(batches.map(\.entityCount) == [200, 120])
        #expect(batches[0].upsertAccounts?.count == 120)
        #expect(batches[0].upsertGoals?.count == 50)
        #expect(batches[0].deleteTransactions?.count == 30)
        #expect(batches[1].deleteTransactions?.count == 120)
        #expect(batches[1].upsertAccounts == nil && batches[1].upsertGoals == nil)
        #expect(batches.flatMap { $0.deleteTransactions ?? [] } == baseline.transactions.map(\.id))

        var applied = baseline
        for batch in batches { applied = applied.applying(batch) }
        #expect(FinanceDiff.changes(from: applied, to: current).isEmpty)
        #expect(batches.allSatisfy(Self.upsertsAndDeletesAreDisjoint))
    }

    /// Sunucu aynı partide aynı kimliği hem silip hem ekleyen isteği reddeder (INVALID_INPUT).
    static func upsertsAndDeletesAreDisjoint(_ batch: FinanceChanges) -> Bool {
        func disjoint<T: Identifiable>(_ upserts: [T]?, _ deletes: [UUID]?) -> Bool where T.ID == UUID {
            Set((upserts ?? []).map(\.id)).isDisjoint(with: deletes ?? [])
        }
        return disjoint(batch.upsertAccounts, batch.deleteAccounts)
            && disjoint(batch.upsertTransactions, batch.deleteTransactions)
            && disjoint(batch.upsertBudgets, batch.deleteBudgets)
            && disjoint(batch.upsertGoals, batch.deleteGoals)
            && disjoint(batch.upsertRecurring, batch.deleteRecurring)
            && disjoint(batch.upsertNotifications, batch.deleteNotifications)
    }

    @Test("Silinip aynı kimlikle yeniden eklenen kayıt yalnızca upsert olur")
    func deleteAndRecreate() throws {
        let baseline = try Self.base()
        var current = baseline
        let tx = current.transactions.removeFirst()
        var recreated = tx
        recreated.amount += 1
        current.transactions.append(recreated)
        let changes = FinanceDiff.changes(from: baseline, to: current)
        #expect(changes.upsertTransactions == [recreated])
        #expect(changes.deleteTransactions == nil)
        #expect(Self.upsertsAndDeletesAreDisjoint(changes))
    }

    @Test("Uçuştaki parti tabana yalnızca gönderileni yazar; arada gelenler sonraki partiye kalır")
    func inFlight() throws {
        let baseline = try Self.base()
        var sent = baseline
        sent.transactions[0].amount += 10
        let batch = try #require(FinanceDiff.batches(from: baseline, to: sent).first)

        var current = sent
        current.transactions[0].title = "Başlık değişti"
        let removedBudget = current.budgets.removeLast()

        let next = FinanceDiff.changes(from: baseline.applying(batch), to: current)
        #expect(next.upsertTransactions == [current.transactions[0]])
        #expect(next.deleteBudgets == [removedBudget.id])
        #expect(next.entityCount == 2)
    }

    @Test("Aynı kimlik iki kez geçerse bir kez gönderilir, sonuncusu geçerli")
    func duplicateIDs() throws {
        let tx = Self.transaction(0)
        var later = tx
        later.amount = 99
        var current = FinanceState()
        current.transactions = [tx, later]
        let changes = FinanceDiff.changes(from: FinanceState(), to: current)
        #expect(changes.upsertTransactions == [later])
        #expect(FinanceDiff.changes(from: FinanceState().applying(changes), to: current).isEmpty)
    }
}

/// `AppStore` ile sunucu biçimi arasındaki köprü (gerçek mod).
@Suite("AppStore ↔ FinanceState")
struct AppStoreFinanceStateTests {
    @Test("Yüklenen hâl belleğe birebir yazılır; yalnızca bu ayın net değeri eklenir")
    func applyRoundTrip() throws {
        let state = try FinanceDiffTests.base()
        let store = AppStore(mode: .live)
        store.apply(state)
        #expect(store.userName == state.profile.userName)
        #expect(store.onboarded)
        #expect(store.debtMonthlyBudget == 7_500)
        #expect(store.netWorthSnapshots == ["2026-07": 20_400, "2026-08": 22_160])

        let current = store.financeState
        let changes = FinanceDiff.changes(from: state, to: current)
        #expect(changes.entityCount == 0)
        #expect(changes.profile?.netWorthSnapshots.map(\.month) == ["2026-07", "2026-08", "2026-09"])
        #expect(changes.profile?.netWorthSnapshots.last?.value == store.netWorth)
        // Değişiklik yoksa ikinci kez bir şey çıkmaz.
        #expect(FinanceDiff.changes(from: current, to: store.financeState).isEmpty)
    }

    @Test("Bellekteki değişiklik diff'e yansır")
    func storeEdits() throws {
        let state = try FinanceDiffTests.base()
        let store = AppStore(mode: .live)
        store.apply(state)
        let baseline = store.financeState
        let tx = FinanceDiffTests.transaction(1)
        store.add(tx)
        store.onboarded = false
        let changes = FinanceDiff.changes(from: baseline, to: store.financeState)
        #expect(changes.upsertTransactions == [tx])
        #expect(changes.upsertAccounts?.map(\.id) == [MockData.ID.maas])   // bakiye etkisi
        #expect(changes.profile?.onboarded == false)
    }

    @Test("Hedefler bellekte yeniden eskiye, sunucuda ekleniş sırasıyla")
    func goalOrder() throws {
        var state = try FinanceDiffTests.base()
        state.goals = (0..<3).map { Goal(id: UUID(), name: "Hedef \($0)", symbol: "star", target: 1_000, saved: 0, deadline: nil) }
        let store = AppStore(mode: .live)
        store.apply(state)
        #expect(store.goals.map(\.id) == state.goals.reversed().map(\.id))
        #expect(store.financeState.goals.map(\.id) == state.goals.map(\.id))

        // Aynı partide eklenen iki hedef sunucuda da ekleniş sırasıyla durur; yeniden yüklenince en yeni başta.
        let first = Goal(id: UUID(), name: "Yeni 1", symbol: "star", target: 1, saved: 0, deadline: nil)
        let second = Goal(id: UUID(), name: "Yeni 2", symbol: "star", target: 1, saved: 0, deadline: nil)
        store.addGoal(first)
        store.addGoal(second)
        let changes = FinanceDiff.changes(from: state, to: store.financeState)
        #expect(changes.upsertGoals?.map(\.id) == [first.id, second.id])
        let server = state.applying(changes)
        let reloaded = AppStore(mode: .live)
        reloaded.apply(server)
        #expect(reloaded.goals.map(\.id) == store.goals.map(\.id))
    }

    @Test("Çıkış belleği boşaltır")
    func clearAll() throws {
        let store = AppStore(mode: .live)
        store.apply(try FinanceDiffTests.base())
        store.clearAll()
        #expect(store.accounts.isEmpty && store.transactions.isEmpty && store.budgets.isEmpty)
        #expect(store.goals.isEmpty && store.recurring.isEmpty && store.notifications.isEmpty)
        #expect(store.userName.isEmpty && !store.onboarded && store.netWorthSnapshots.isEmpty)
        #expect(store.debtMonthlyBudget == 0 && store.aiMessagesUsed == 0)
    }

    @Test("Gerçek mod boş başlar (telefonda veri yok)")
    func liveStartsEmpty() {
        let store = AppStore(mode: .live)
        #expect(store.accounts.isEmpty && store.transactions.isEmpty && !store.onboarded)
    }
}
