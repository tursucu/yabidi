import Foundation
import Testing
@testable import YabidiModel

/// api/graph/schema/*.graphqls: modellerin Codable biçimi ve uygulamanın GraphQL belgeleri sözleşmeyle birebir mi?
/// Sunucu ayrı yazıldığı için alan, girdi ve enum adları şemadan okunur ve karşılaştırılır.
enum FinanceSchema {
    static let directory = Fixture.directory.deletingLastPathComponent().appendingPathComponent("api/graph/schema")
    static let files = ["schema.graphqls", "finance.graphqls", "finance_views.graphqls", "devices.graphqls"]

    static func text() throws -> String {
        if let cached = cache.text { return cached }
        let text = try files.map { try String(contentsOf: directory.appendingPathComponent($0), encoding: .utf8) }.joined(separator: "\n")
        cache.text = text
        return text
    }

    private final class Cache: @unchecked Sendable {
        var text: String?
        var blocks: [String: [String]]?
    }

    private static let cache = Cache()

    /// `type Account { … }`, `input AccountInput { … }`, `enum AccountKind { … }` ya da `extend type X { … }` bloklarının
    /// satırları (açıklamalar hariç); aynı adlı bloklar birleşir.
    static func block(_ kind: String, _ name: String) throws -> [String] {
        guard let body = try blocks()["\(kind) \(name)"] else { throw SchemaError.missing("\(kind) \(name)") }
        return body
    }

    /// Bütün bloklar ("type Account" → satırlar); aynı adlı (extend) bloklar birleşir.
    static func blocks() throws -> [String: [String]] {
        if let cached = cache.blocks { return cached }
        let lines = try text().components(separatedBy: "\n")
        var result: [String: [String]] = [:]
        var index = 0
        while index < lines.count {
            var header = Substring(lines[index].trimmingCharacters(in: .whitespaces))
            if header.hasPrefix("extend ") { header = header.dropFirst("extend ".count) }
            let words = header.split(whereSeparator: { $0 == " " || $0 == "{" })
            guard words.count >= 2, ["type", "input", "enum"].contains(String(words[0])) else {
                index += 1
                continue
            }
            let key = "\(words[0]) \(words[1])"
            // Başlık birden çok satıra yayılabilir (yönergeler); ilk "{" bulunana kadar ilerle.
            while index < lines.count, !lines[index].contains("{") { index += 1 }
            index += 1
            var body: [String] = []
            var inBlockString = false
            while index < lines.count {
                let line = lines[index].trimmingCharacters(in: .whitespaces)
                index += 1
                if line == "}" { break }
                if line.hasPrefix("\"\"\"") {
                    if !(line.count > 3 && line.hasSuffix("\"\"\"")) { inBlockString.toggle() }
                    continue
                }
                if inBlockString || line.isEmpty || line.hasPrefix("\"") || line.hasPrefix("#") { continue }
                body.append(line)
            }
            result[key, default: []] += body
        }
        cache.blocks = result
        return result
    }

    enum SchemaError: Error { case missing(String) }

    /// Tür ya da girdi alanlarının adları.
    static func fields(_ kind: String, _ name: String) throws -> Set<String> {
        Set(try block(kind, name).compactMap(fieldName))
    }

    static func enumValues(_ name: String) throws -> Set<String> {
        Set(try block("enum", name))
    }

    static func fieldName(_ line: String) -> String? {
        let end = line.firstIndex { $0 == ":" || $0 == "(" }
        return end.map { String(line[..<$0]).trimmingCharacters(in: .whitespaces) }
    }

    /// Alanın dönüş türü (liste ve zorunluluk işaretleri atılmış).
    static func fieldType(_ kind: String, _ type: String, _ field: String) throws -> String? {
        for line in try block(kind, type) where fieldName(line) == field {
            // Argümanlar atlanır: "debtPlan(strategy: X): DebtPlan! @goField(…)" → "DebtPlan"
            var rest = Substring(line)
            if let colon = rest.firstIndex(of: ":"), let open = rest.firstIndex(of: "("), open < colon {
                var depth = 0
                var close = open
                for index in rest[open...].indices {
                    if rest[index] == "(" { depth += 1 }
                    if rest[index] == ")" { depth -= 1 }
                    if depth == 0 {
                        close = index
                        break
                    }
                }
                rest = rest[..<open] + rest[rest.index(after: close)...]
            }
            guard let colon = rest.firstIndex(of: ":") else { return nil }
            let tail = rest[rest.index(after: colon)...].trimmingCharacters(in: .whitespaces)
            let typeText = tail.split(separator: " ").first.map(String.init) ?? tail
            return typeText.filter { $0 != "[" && $0 != "]" && $0 != "!" }
        }
        return nil
    }
}

/// Uygulamanın belgelerini şemaya göre denetleyen küçük GraphQL okuyucu: her seçilen alan türünde var mı, nesne alanının
/// seçimi var mı, yaprak alanın yok mu, parça türleri doğru mu.
struct GraphQLDocumentChecker {
    enum Token: Equatable { case name(String), punct(String) }

    let tokens: [Token]
    var errors: [String] = []

    init(_ document: String) {
        var result: [Token] = []
        var index = document.startIndex
        while index < document.endIndex {
            let c = document[index]
            if c.isWhitespace || c == "," {
                index = document.index(after: index)
            } else if c == "#" {
                while index < document.endIndex, document[index] != "\n" { index = document.index(after: index) }
            } else if c == "." {
                result.append(.punct("..."))
                index = document.index(index, offsetBy: 3)
            } else if c.isLetter || c == "_" || c == "$" {
                var end = document.index(after: index)
                while end < document.endIndex, document[end].isLetter || document[end].isNumber || document[end] == "_" {
                    end = document.index(after: end)
                }
                result.append(.name(String(document[index..<end])))
                index = end
            } else if c == "\"" {
                var end = document.index(after: index)
                while end < document.endIndex, document[end] != "\"" { end = document.index(after: end) }
                index = document.index(after: end)
            } else {
                result.append(.punct(String(c)))
                index = document.index(after: index)
            }
        }
        tokens = result
    }

    /// Belgenin tanımları: işlemler ve parçalar.
    mutating func check() throws -> [String] {
        var fragments: [String: (type: String, start: Int)] = [:]
        var operations: [(root: String, start: Int)] = []
        var i = 0
        while i < tokens.count {
            guard case .name(let keyword) = tokens[i] else {
                i += 1
                continue
            }
            if keyword == "fragment", case .name(let name) = tokens[i + 1], case .name(let type) = tokens[i + 3] {
                let start = i + 4
                fragments[name] = (type, start)
                i = skipBlock(from: start)
            } else if keyword == "query" || keyword == "mutation" {
                var j = i + 1
                while tokens[j] != .punct("{") {
                    if tokens[j] == .punct("(") { j = skip(from: j, open: "(", close: ")") } else { j += 1 }
                }
                operations.append((keyword == "query" ? "Query" : "Mutation", j))
                i = skipBlock(from: j)
            } else {
                i += 1
            }
        }
        for (name, fragment) in fragments { try selection(fragment.start, type: fragment.type, fragments: fragments, path: name) }
        for operation in operations { try selection(operation.start, type: operation.root, fragments: fragments, path: operation.root) }
        return errors
    }

    /// `{` konumundan başlayan seçim kümesi.
    private mutating func selection(_ start: Int, type: String, fragments: [String: (type: String, start: Int)], path: String) throws {
        var i = start + 1
        while tokens[i] != .punct("}") {
            if tokens[i] == .punct("...") {
                guard case .name(let name) = tokens[i + 1] else { return }
                if let fragment = fragments[name] {
                    if fragment.type != type { errors.append("\(path): ...\(name) \(fragment.type) üzerinde, alan türü \(type)") }
                } else {
                    errors.append("\(path): parça yok: \(name)")
                }
                i += 2
                continue
            }
            guard case .name(var field) = tokens[i] else { return }
            i += 1
            if tokens[i] == .punct(":"), case .name(let real) = tokens[i + 1] {
                field = real
                i += 2
            }
            if tokens[i] == .punct("(") { i = skip(from: i, open: "(", close: ")") }
            let fieldType = try FinanceSchema.fieldType("type", type, field)
            guard let fieldType else {
                errors.append("\(path): \(type).\(field) şemada yok")
                if tokens[i] == .punct("{") { i = skipBlock(from: i) }
                continue
            }
            let isObject = (try? FinanceSchema.block("type", fieldType)) != nil
            if tokens[i] == .punct("{") {
                if isObject {
                    try selection(i, type: fieldType, fragments: fragments, path: path + "." + field)
                } else {
                    errors.append("\(path).\(field): yaprak alanda seçim var")
                }
                i = skipBlock(from: i)
            } else if isObject {
                errors.append("\(path).\(field): \(fieldType) için seçim yok")
            }
        }
    }

    private func skipBlock(from start: Int) -> Int { skip(from: start, open: "{", close: "}") }

    private func skip(from start: Int, open: String, close: String) -> Int {
        var depth = 0
        var i = start
        repeat {
            if tokens[i] == .punct(open) { depth += 1 }
            if tokens[i] == .punct(close) { depth -= 1 }
            i += 1
        } while depth > 0 && i < tokens.count
        return i
    }
}

@Suite("GraphQL sözleşmesi (finance.graphqls, finance_views.graphqls)")
struct FinanceContractTests {
    /// Nesnenin JSON anahtarları (nil alanlar yazılmaz; bu yüzden örnekler bütün alanları doludur).
    static func keys(_ value: some Encodable) throws -> Set<String> {
        let object = try JSONSerialization.jsonObject(with: JSONEncoder().encode(value))
        return Set(try #require(object as? [String: Any]).keys)
    }

    static let date = AppClock.date(2026, 10, 12)
    static let full = Account(id: UUID(), name: "Kart", institution: "Banka", lastFour: "4821", kind: .creditCard, balance: 1,
                              note: "Not", monthChangePercent: 2.4, cardLimit: 40_000, statementDay: 30,
                              monthlyInterestPercent: 4.25, annualInterestPercent: 51, minimumPayment: 1, minimumPaymentPercent: 20,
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
    static let notification = AppNotification(id: UUID(), title: "Başlık", body: "Gövde", date: date, kind: .budget,
                                              link: "yabidi://budget")
    static let budget = Budget(id: UUID(), category: .market, limit: 6_000)
    static var profile: FinanceProfile {
        var profile = MockData.profile
        profile.netWorthSnapshots = [NetWorthSnapshot(month: "2026-08", value: 22_160)]
        // Boş ülke ve dil yazılmaz; alanların sözleşmesi dolu değerle denetlenir.
        profile.country = "TR"
        profile.locale = "tr-TR"
        return profile
    }

    @Test("Kayıtların alanları GraphQL türü ve girdisiyle aynı")
    func entityFields() throws {
        let cases: [(any Encodable, String)] = [
            (Self.full, "Account"), (Self.transaction, "Transaction"), (Self.budget, "Budget"), (Self.goal, "Goal"),
            (Self.recurring, "RecurringPayment"), (Self.notification, "Notification"), (Self.profile, "FinanceProfile"),
            (Self.profile.netWorthSnapshots[0], "NetWorthSnapshot"),
        ]
        for (value, name) in cases {
            let keys = try Self.keys(value)
            // `extend type Transaction` (installmentTotalAmount) yalnızca görünümdedir; ham girdide yoktur.
            let typeFields = try FinanceSchema.fields("type", name).subtracting(["installmentTotalAmount"])
            #expect(keys == typeFields, "type \(name)")
            #expect(keys == (try FinanceSchema.fields("input", name + "Input")), "input \(name)Input")
        }
    }

    @Test("İşlem formlarının alanları GraphQL girdileriyle aynı")
    func formFields() throws {
        let id = UUID()
        let tx = TransactionForm(id: id, title: "Kahve", amount: 85, kind: .expense, category: .food, accountID: id, toAccountID: id,
                                 date: Self.date, note: "Not", source: .manual, isRecurring: true, recurringID: id,
                                 recurrenceFrequency: .biweekly, installments: 3, installmentCurrent: 1, installmentTotal: 3,
                                 currency: "TRY")
        let account = AccountForm(id: id, kind: .creditCard, name: "Kart", institution: "Banka", lastFour: "4821", balance: 1,
                                  currency: "TRY", note: "Not", cardLimit: 1, statementDay: 1, dueDay: 1, monthlyInterestPercent: 1,
                                  annualInterestPercent: 12, minimumPaymentPercent: 20, remainingInstallments: 1, installmentAmount: 1)
        let goal = GoalForm(id: id, name: "Tatil", symbol: "sun.max", target: 1, deadline: Self.date, accountID: id)
        let payment = DebtPaymentForm(id: id, debtID: id, amount: 1, fromAccountID: id, date: Self.date)
        let profile = ProfileChange(userName: "Ayşe", onboarded: true, amountsHidden: true, baseCurrency: "TRY", notifyPayments: true,
                                    paymentReminderDays: 3, notifyBudget: true, notifyWeekly: true, timeZone: "Europe/Istanbul",
                                    country: "TR", locale: "tr-TR")
        let part = SplitPart(id: id, category: .food, amount: 1)
        let cases: [(any Encodable, String)] = [
            (tx, "TransactionFormInput"), (account, "AccountFormInput"), (goal, "GoalFormInput"),
            (payment, "DebtPaymentInput"), (profile, "ProfileUpdateInput"), (part, "SplitPartInput"),
        ]
        for (value, name) in cases {
            #expect(try Self.keys(value) == (try FinanceSchema.fields("input", name)), "input \(name)")
        }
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
        let tones: [DueTone] = [.neutral, .warning, .negative]
        #expect(Set(tones.map(\.rawValue)) == (try FinanceSchema.enumValues("DueTone")))
        let recurringStates: [RecurringState] = [.paid, .upcoming, .paused]
        #expect(Set(recurringStates.map(\.rawValue)) == (try FinanceSchema.enumValues("RecurringState")))
        #expect(Set(ReportPeriod.allCases.map(\.rawValue)) == (try FinanceSchema.enumValues("ReportPeriod")))
    }

    @Test("Bilinmeyen tekrar sıklığı görünümü bozmaz (aylık okunur)")
    func unknownFrequencyDecodes() throws {
        func payment(_ frequency: String) throws -> RecurringPayment {
            let json = """
            {"id": "0E000000-0000-0000-0000-000000000009", "title": "Paycheck", "amount": "3146.20", "category": "income",
             "frequency": "\(frequency)", "nextDate": "2026-10-09T09:00:00-04:00", "isSubscription": false,
             "isIncome": true, "isPaused": false}
            """
            return try JSONDecoder().decode(RecurringPayment.self, from: Data(json.utf8))
        }
        #expect(try payment("biweekly").frequency == .biweekly)
        #expect(try payment("semimonthly").frequency == .semimonthly)
        #expect(try payment("fourWeekly").frequency == .monthly)
        // Görünümün tamamı da çözülür (bir kayıttaki yeni değer bütün yanıtı düşürmez).
        let view = try JSONDecoder().decode(FinanceView.self, from: Data("""
        {"recurring": [{"id": "0E000000-0000-0000-0000-000000000009", "title": "Bakıcı", "amount": "100.00", "category": "home",
          "frequency": "quarterly", "nextDate": "2026-10-09T09:00:00+03:00", "isSubscription": false, "isIncome": false,
          "isPaused": false}]}
        """.utf8))
        #expect(view.recurring.first?.frequency == .monthly)
        // Yazarken ham değer değişmez.
        let encoded = try JSONEncoder().encode(RecurrenceFrequency.semimonthly)
        #expect(String(decoding: encoded, as: UTF8.self) == "\"semimonthly\"")
    }

    /// Her işlemin bir örneği (belge ve değişken denetimi için).
    static var sampleOperations: [FinanceOperation] {
        let id = UUID()
        let form = TransactionForm(id: id, title: "Kahve", amount: 85, kind: .expense, category: .food, accountID: id, date: date)
        let account = AccountForm(id: id, kind: .cash, name: "Cüzdan", balance: 100)
        return [
            .addTransaction(form), .addTransactions([form]), .updateTransaction(form), .deleteTransaction(id), .deleteTransactions([id]),
            .restoreTransaction(transaction), .splitTransaction(id: id, parts: [SplitPart(id: id, category: .food, amount: 1)]),
            .revertSplit(original: transaction, partIDs: [id]), .duplicateTransaction(id: id, newID: id),
            .setTransactionCategory(id: id, category: .food), .markTransactionReviewed(id), .setReceiptMatched(id: id, matched: true),
            .setTransactionRecurring(id: id, isRecurring: true, recurringID: id), .addAccount(account), .updateAccount(account),
            .restoreAccount(full), .deleteAccount(id), .setAccountArchived(id: id, archived: true), .adjustBalance(id: id, balance: 1),
            .reconnectAccount(id), .setBudget(category: .food, limit: 1), .deleteBudget(.food), .createDefaultBudgets(total: 1),
            .rescaleBudgets(total: 1), .addGoal(GoalForm(id: id, name: "T", symbol: "sun.max", target: 1)), .deleteGoal(id),
            .addMoneyToGoal(goalID: id, contributionID: id, amount: 1), .removeGoalContribution(goalID: id, contributionID: id),
            .recordDebtPayment(DebtPaymentForm(id: id, debtID: id, amount: 1)), .setDebtPlan(strategy: .snowball, monthlyBudget: 1),
            .deleteRecurring(id), .restoreRecurring(recurring), .markNotificationRead(id), .markAllNotificationsRead,
            .updateProfile(ProfileChange(amountsHidden: true)),
        ]
    }

    static var previewRequests: [FinancePreviewRequest] {
        [.transaction(kind: .expense, amount: 0, accountID: UUID(), date: date, installments: 1, currency: "TRY"),
         .payment(debtID: UUID(), amount: 1, fromAccountID: UUID()), .goal(target: 1, deadline: date),
         .transactionTotals(ids: [UUID()])]
    }

    @Test("Belgelerin seçtiği her alan şemada, türü doğru")
    func documentsMatchSchema() throws {
        var documents = [FinanceDocuments.financeViewQuery, FinanceDocuments.debtPlanQuery, FinanceDocuments.deleteMyAccountMutation]
        documents += try Self.sampleOperations.map { try FinanceDocuments.mutation($0).document }
        documents += try Self.previewRequests.map { try FinanceDocuments.preview($0).document }
        for document in documents {
            var checker = GraphQLDocumentChecker(document)
            let errors = try checker.check()
            #expect(errors.isEmpty, "\(document.prefix(60))…: \(errors)")
        }
    }

    @Test("Görünümün anahtarları belgedeki adlar")
    func viewKeysMatchDocument() throws {
        let file = try JSONSerialization.jsonObject(with: Data(contentsOf: Fixture.url("mock-view.json"))) as? [String: Any]
        let view = try #require(file?["financeView"] as? [String: Any])
        var encoded = try #require(try JSONSerialization.jsonObject(with: JSONEncoder().encode(FinanceView.demo)) as? [String: Any])
        encoded["serverTime"] = view["serverTime"]
        encoded["today"] = view["today"]
        encoded["currentMonth"] = view["currentMonth"]
        #expect(Set(encoded.keys) == Set(view.keys))
    }

    @Test("Değişkenler JSON nesnesi: tutar ondalık metin, kimlik büyük harf, boş alan yok")
    func variables() throws {
        let form = TransactionForm(id: MockData.ID.mahalleMarketToday, title: "Mahalle Market", amount: try dec("642.5"),
                                   kind: .expense, category: .market, accountID: MockData.ID.garanti,
                                   date: AppClock.date(2026, 9, 26, 14, 32), installments: 3)
        let request = try FinanceDocuments.mutation(.addTransaction(form))
        #expect(request.document.hasPrefix("mutation AddTransaction($input: TransactionFormInput!)"))
        #expect(request.document.contains("result: addTransaction(input: $input) { ...View profile { country locale } }"))
        let variables = try #require(try JSONSerialization.jsonObject(with: request.variables) as? [String: Any])
        let input = try #require(variables["input"] as? [String: Any])
        #expect(input["id"] as? String == "0B000000-0000-0000-0000-000000000001")
        #expect(input["amount"] as? String == "642.50")
        #expect(input["date"] as? String == "2026-09-26T14:32:00+03:00")
        #expect(input["installments"] as? Int == 3)
        #expect(input["toAccountID"] == nil && input["note"] == nil)

        let budget = try JSONSerialization.jsonObject(with: FinanceDocuments.mutation(.setBudget(category: .food, limit: 3_500)).variables)
        #expect(budget as? [String: String] == ["category": "food", "limit": "3500.00"])
        let plan = try JSONSerialization.jsonObject(with: FinanceDocuments.mutation(.setDebtPlan(strategy: nil, monthlyBudget: 8_000)).variables)
        #expect(plan as? [String: String] == ["monthlyBudget": "8000.00"])
        let all = try FinanceDocuments.mutation(.markAllNotificationsRead)
        #expect(all.document.hasPrefix("mutation MarkAllNotificationsRead {"))
        #expect(try JSONSerialization.jsonObject(with: all.variables) as? [String: Any] != nil)
    }
}
