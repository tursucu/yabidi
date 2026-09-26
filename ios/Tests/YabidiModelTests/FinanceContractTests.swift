import Foundation
import Testing
@testable import YabidiModel

/// api/graph/schema/finance.graphqls: modellerin Codable biçimi GraphQL sözleşmesiyle birebir mi?
/// Sunucu ayrı yazıldığı için alan ve enum adları şemadan okunur ve karşılaştırılır.
enum FinanceSchema {
    static let url = Fixture.directory.deletingLastPathComponent()
        .appendingPathComponent("api/graph/schema/finance.graphqls")

    /// `type Account { … }`, `input AccountInput { … }` ya da `enum AccountKind { … }` bloğunun satırları
    /// (açıklamalar hariç).
    static func block(_ kind: String, _ name: String) throws -> [String] {
        let lines = try String(contentsOf: url, encoding: .utf8).components(separatedBy: "\n")
        let start = try #require(lines.firstIndex(of: "\(kind) \(name) {"), "şemada yok: \(kind) \(name)")
        var body: [String] = []
        var inBlockString = false
        for raw in lines[(start + 1)...] {
            let line = raw.trimmingCharacters(in: .whitespaces)
            if line == "}" { break }
            if line.hasPrefix("\"\"\"") {
                if !(line.count > 3 && line.hasSuffix("\"\"\"")) { inBlockString.toggle() }
                continue
            }
            if inBlockString || line.isEmpty || line.hasPrefix("\"") || line.hasPrefix("#") { continue }
            body.append(line)
        }
        return body
    }

    /// Tür ya da girdi alanlarının adları.
    static func fields(_ kind: String, _ name: String) throws -> Set<String> {
        Set(try block(kind, name).compactMap { line in
            line.firstIndex(of: ":").map { String(line[..<$0]).trimmingCharacters(in: .whitespaces) }
        })
    }

    static func enumValues(_ name: String) throws -> Set<String> {
        Set(try block("enum", name))
    }
}

@Suite("GraphQL sözleşmesi (finance.graphqls)")
struct FinanceContractTests {
    /// Nesnenin JSON anahtarları (nil alanlar yazılmaz; bu yüzden örnekler bütün alanları doludur).
    static func keys(_ value: some Encodable) throws -> Set<String> {
        let object = try JSONSerialization.jsonObject(with: JSONEncoder().encode(value))
        return Set(try #require(object as? [String: Any]).keys)
    }

    static let date = AppClock.date(2026, 10, 12)
    static let full = Account(id: UUID(), name: "Kart", institution: "Banka", lastFour: "4821", kind: .creditCard, balance: 1,
                              note: "Not", monthChangePercent: 2.4, cardLimit: 40_000, statementDay: 30,
                              monthlyInterestPercent: 4.25, minimumPayment: 1, minimumPaymentPercent: 20,
                              nextPaymentAmount: 1, nextPaymentDate: date, originalBalance: 1, installmentsPaid: 1,
                              installmentsTotal: 2)
    static let transaction = Transaction(id: UUID(), title: "Kahve", amount: 85, kind: .transfer, category: .food,
                                         accountID: UUID(), toAccountID: UUID(), date: date, note: "Not", source: .ai,
                                         isRecurring: true, installmentCurrent: 1, installmentTotal: 3, needsReview: true,
                                         receiptMatched: true, currency: "USD", approxTRY: 3_400)
    static let goal = Goal(id: UUID(), name: "Tatil", symbol: "sun.max", target: 20_000, saved: 8_000, deadline: date,
                           savedThisMonth: 1_000, completedAt: date, accountID: UUID())
    static let recurring = RecurringPayment(id: UUID(), title: "Kira", amount: 12_500, category: .home, accountID: UUID(),
                                            frequency: .monthly, nextDate: date)
    static let notification = AppNotification(id: UUID(), title: "Başlık", body: "Gövde", date: date, kind: .budget)
    static let budget = Budget(id: UUID(), category: .market, limit: 6_000)
    static let profile = FinanceProfile(netWorthSnapshots: [NetWorthSnapshot(month: "2026-08", value: 22_160)])

    @Test("Kayıtların alanları GraphQL türü ve girdisiyle aynı")
    func entityFields() throws {
        let cases: [(any Encodable, String)] = [
            (Self.full, "Account"), (Self.transaction, "Transaction"), (Self.budget, "Budget"), (Self.goal, "Goal"),
            (Self.recurring, "RecurringPayment"), (Self.notification, "Notification"), (Self.profile, "FinanceProfile"),
            (Self.profile.netWorthSnapshots[0], "NetWorthSnapshot"),
        ]
        for (value, name) in cases {
            let keys = try Self.keys(value)
            #expect(keys == (try FinanceSchema.fields("type", name)), "type \(name)")
            #expect(keys == (try FinanceSchema.fields("input", name + "Input")), "input \(name)Input")
        }
    }

    @Test("FinanceState ve FinanceChanges alanları")
    func containerFields() throws {
        let state = FinanceState(serverTime: Self.date)
        #expect(try Self.keys(state) == FinanceSchema.fields("type", "FinanceState"))

        let id = [UUID()]
        let changes = FinanceChanges(profile: Self.profile, upsertAccounts: [Self.full], deleteAccounts: id,
                                     upsertTransactions: [Self.transaction], deleteTransactions: id,
                                     upsertBudgets: [Self.budget], deleteBudgets: id, upsertGoals: [Self.goal], deleteGoals: id,
                                     upsertRecurring: [Self.recurring], deleteRecurring: id,
                                     upsertNotifications: [Self.notification], deleteNotifications: id)
        #expect(try Self.keys(changes) == FinanceSchema.fields("input", "FinanceChanges"))
        #expect(changes.entityCount == 12)
        // Boş parti hiçbir alan yazmaz.
        #expect(try Self.keys(FinanceChanges()).isEmpty)
    }

    @Test("Enum değerleri iOS rawValue'larıyla aynı")
    func enumValues() throws {
        #expect(Set(Category.allCases.map(\.rawValue)) == (try FinanceSchema.enumValues("CategoryKey")))
        #expect(Set(AccountKind.allCases.map(\.rawValue)) == (try FinanceSchema.enumValues("AccountKind")))
        #expect(Set(TransactionKind.allCases.map(\.rawValue)) == (try FinanceSchema.enumValues("TransactionKind")))
        let sources: [TransactionSource] = [.manual, .ai, .statement, .receipt]
        #expect(Set(sources.map(\.rawValue)) == (try FinanceSchema.enumValues("TransactionSource")))
        #expect(Set(RecurrenceFrequency.allCases.map(\.rawValue)) == (try FinanceSchema.enumValues("RecurrenceFrequency")))
        let kinds: [NotificationKind] = [.budget, .payment, .assistant, .goal, .account, .income]
        #expect(Set(kinds.map(\.rawValue)) == (try FinanceSchema.enumValues("NotificationKind")))
        let states: [BudgetState] = [.normal, .warning, .over, .done]
        #expect(Set(states.map(\.rawValue)) == (try FinanceSchema.enumValues("BudgetState")))
        #expect(Set(PayoffStrategy.allCases.map(\.rawValue)) == (try FinanceSchema.enumValues("PayoffStrategy")))
    }

    @Test("Parti JSON'u: ondalık metin, ISO tarih, büyük harf UUID; boş alan yok")
    func changesJSON() throws {
        let account = Account(id: MockData.ID.garanti, name: "Garanti Bonus", institution: "Garanti BBVA", kind: .creditCard,
                              balance: try dec("8742.3"), nextPaymentDate: AppClock.date(2026, 10, 12))
        let changes = FinanceChanges(profile: FinanceProfile(userName: "Ayşe", debtMonthlyBudget: 7_500),
                                     upsertAccounts: [account], deleteTransactions: [MockData.ID.mahalleMarketToday])
        let json = try #require(try JSONSerialization.jsonObject(with: JSONEncoder().encode(changes)) as? [String: Any])
        #expect(Set(json.keys) == ["profile", "upsertAccounts", "deleteTransactions"])
        let profile = try #require(json["profile"] as? [String: Any])
        #expect(profile["debtMonthlyBudget"] as? String == "7500.00")
        #expect(profile["debtStrategy"] as? String == "avalanche")
        #expect((profile["netWorthSnapshots"] as? [Any])?.isEmpty == true)
        let sent = try #require((json["upsertAccounts"] as? [[String: Any]])?.first)
        #expect(sent["id"] as? String == "0A000000-0000-0000-0000-000000000005")
        #expect(sent["balance"] as? String == "8742.30")
        #expect(sent["nextPaymentDate"] as? String == "2026-10-12T12:00:00+03:00")
        #expect(sent["kind"] as? String == "creditCard")
        #expect(sent["cardLimit"] == nil && sent["lastFour"] == nil)
        #expect(json["deleteTransactions"] as? [String] == ["0B000000-0000-0000-0000-000000000001"])
    }

    @Test("Sunucu yanıtı çözülür: UTC saat, değişken milisaniye, küçük harf kimlik, null alanlar")
    func decodesServerResponse() throws {
        let json = """
        {"profile":{"userName":"Ayşe","onboarded":true,"debtStrategy":"snowball","debtMonthlyBudget":"7500",
                    "aiMessagesUsed":3,"amountsHidden":false,"netWorthSnapshots":[{"month":"2026-08","value":"22160.5"}]},
         "accounts":[{"id":"0a000000-0000-0000-0000-000000000005","name":"Garanti Bonus","institution":"Garanti BBVA",
                      "lastFour":"4821","kind":"creditCard","balance":"8742.3","currency":"TRY","note":null,
                      "monthChangePercent":null,"connectionBroken":false,"isManual":false,"isArchived":false,
                      "cardLimit":"40000","statementDay":30,"monthlyInterestPercent":"4.25","minimumPayment":"1748.46",
                      "minimumPaymentPercent":"20","nextPaymentAmount":"2190","nextPaymentDate":"2026-10-12T09:00:00Z",
                      "originalBalance":"12000","installmentsPaid":null,"installmentsTotal":null}],
         "transactions":[{"id":"0B000000-0000-0000-0000-000000000001","title":"Mahalle Market","amount":"642.5",
                          "kind":"expense","category":"market","accountID":"0A000000-0000-0000-0000-000000000005",
                          "toAccountID":null,"date":"2026-09-26T11:32:00.5Z","note":null,"source":"receipt",
                          "isRecurring":false,"installmentCurrent":null,"installmentTotal":null,"needsReview":false,
                          "receiptMatched":true,"currency":"TRY","approxTRY":null}],
         "budgets":[{"id":"0D000000-0000-0000-0000-000000000001","category":"home","limit":"12500","isFixed":true}],
         "goals":[{"id":"0C000000-0000-0000-0000-000000000001","name":"Acil durum fonu","symbol":"lifepreserver",
                   "target":"60000","saved":"25400","deadline":null,"savedThisMonth":"2000","completedAt":null,"accountID":null}],
         "recurring":[{"id":"0E000000-0000-0000-0000-000000000001","title":"Kira","amount":"12500","category":"home",
                       "accountID":null,"frequency":"monthly","nextDate":"2026-10-01T09:00:00.12Z","isSubscription":false,
                       "isIncome":false,"isPaused":false}],
         "notifications":[{"id":"0F000000-0000-0000-0000-000000000001","title":"Maaş yattı","body":"+42.500,00 ₺",
                           "date":"2026-09-25T06:00:00.123Z","kind":"income","isRead":true,"tone":"done"}],
         "serverTime":"2026-09-26T11:32:00.123456789Z"}
        """
        let state = try JSONDecoder().decode(FinanceState.self, from: Data(json.utf8))
        #expect(state.profile.debtStrategy == .snowball)
        #expect(state.profile.netWorthSnapshots == [NetWorthSnapshot(month: "2026-08", value: try dec("22160.5"))])
        let account = try #require(state.accounts.first)
        #expect(account.id == MockData.ID.garanti)
        #expect(account.balance == (try dec("8742.30")))
        #expect(account.nextPaymentDate == AppClock.date(2026, 10, 12))
        #expect(account.note == nil && account.installmentsPaid == nil && account.statementDay == 30)
        let tx = try #require(state.transactions.first)
        #expect(tx.id == MockData.ID.mahalleMarketToday)
        #expect(tx.date == AppClock.date(2026, 9, 26, 14, 32).addingTimeInterval(0.5))
        let nextDate = try #require(state.recurring.first?.nextDate)
        #expect(abs(nextDate.timeIntervalSince(AppClock.date(2026, 10, 1)) - 0.12) < 0.000_1)
        #expect(state.notifications.first?.tone == .done)
        let serverTime = try #require(state.serverTime)
        #expect(abs(serverTime.timeIntervalSince(AppClock.date(2026, 9, 26, 14, 32)) - 0.123_457) < 0.000_1)
    }
}
