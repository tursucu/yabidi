import Foundation

/// Sunucunun arayüz araçlarını (`tool` olayı, api/README.md › Araçlar) sohbet öğesine çevirir. Rakamlar ya aracın
/// girdisinden (kullanıcının söylediği tutar, sunucunun hesapladığı simülasyon) ya da sunucunun görünümünden
/// (`AppStore`) gelir; telefonda hesap yapılmaz. Öneri kartları onaylanınca var olan sunucu işlemleriyle yazılır.
/// Tanınmayan araç ya da bozuk girdi nil döner ve yok sayılır.
enum AsstToolCards {
    /// `fromDocument`: tur ekli (fiş, ekstre) bir mesajın cevabı; öneri kartı kaynağını ve kontrol notunu buna göre gösterir.
    static func body(for call: ChatToolCall, store: AppStore, fromDocument: Bool = false) -> AsstBody? {
        guard let tool = call.tool else { return nil }
        let input = call.input
        switch tool {
        case .proposeTransactions: return transactions(input, id: call.id, store: store, fromDocument: fromDocument)
        case .proposeBudget: return budget(input, id: call.id, store: store)
        case .goalDeposit: return goalDeposit(input, id: call.id, store: store)
        case .debtPayment: return debtPayment(input, id: call.id, store: store)
        case .proposeAccountUpdate: return accountUpdate(input, id: call.id, store: store)
        case .showSummary: return summary(input)
        case .showBudget:
            let category = input["categoryKey"]?.stringValue.flatMap(Category.init(rawValue:))
            return .card(AsstCard(kind: .budgetOverview(category), toolUseID: call.id))
        case .showDebts: return .card(AsstCard(kind: .debtsOverview, toolUseID: call.id))
        case .showGoals:
            let focus = input["goalName"]?.stringValue.flatMap { goal(named: $0, store: store)?.id }
            return .card(AsstCard(kind: .goalsOverview(focus), toolUseID: call.id))
        case .showPortfolio: return .card(AsstCard(kind: .portfolio, toolUseID: call.id))
        case .suggestChips: return chips(input)
        case .openScreen: return openScreen(input, store: store)
        case .limit:
            guard let topic = input["topic"]?.stringValue.flatMap(AsstLimit.Topic.init(rawValue:)) else { return nil }
            return .limit(AsstLimit(topic: topic, chips: AsstChipSet(chips: [])))
        case .showSupportResources:
            let kind = input["kind"]?.stringValue.flatMap(AsstSupportKind.init(rawValue:)) ?? .debt
            return .card(AsstCard(kind: .support(kind), toolUseID: call.id))
        case .simulateDebtExtra: return simulation(input, id: call.id, store: store)
        case .queryTransactions: return nil
        }
    }

    // MARK: Öneriler

    /// `propose_transactions`: onay kartı. Tutar toplamdır; taksitli alışverişte taksit tutarını sunucu hesaplar.
    /// Belgeden gelen satırda `accountName` (son dört rakamdan ya da bankadan eşlenen hesap) hesabı seçer; emin olunmayan
    /// satır (`needsReview`) "Kontrol et" rozetiyle, seçilmemiş gelir. Tek satırlı belge fiştir, çok satırlı ekstredir.
    private static func transactions(_ input: JSONValue, id: String, store: AppStore, fromDocument: Bool) -> AsstBody? {
        guard let rows = input["items"]?.arrayValue, !rows.isEmpty else { return nil }
        let items: [AsstItem] = rows.compactMap { row in
            guard let title = row["title"]?.stringValue?.trimmingCharacters(in: .whitespacesAndNewlines), !title.isEmpty,
                  let amount = row["amount"]?.decimalValue, amount > 0 else { return nil }
            let category = row["categoryKey"]?.stringValue.flatMap(Category.init(rawValue:)) ?? .other
            let kind: TransactionKind = category == .income ? .income : .expense
            let currency = row["currency"]?.stringValue?.uppercased() ?? store.assistantCurrency
            let installments = row["installments"]?.intValue.flatMap { $0 >= 2 ? $0 : nil }
            var hint = row["accountHint"]?.stringValue.flatMap { AsstAccountHint(wireValue: $0) }
            // Taksit yalnızca kartta olur.
            if installments != nil, kind == .expense { hint = .card }
            let named = row["accountName"]?.stringValue.flatMap { account(named: $0, in: store.activeAccounts) }
            return AsstItem(title: title, amount: amount, kind: kind, category: kind == .income ? .income : category,
                            accountID: named?.id ?? AsstAccounts.defaultAccount(kind: kind, category: category, amount: amount,
                                                                                 hint: hint, store: store),
                            date: AsstDates.date(row["date"]?.stringValue), needsReview: row["needsReview"]?.boolValue == true,
                            currency: currency, installments: installments)
        }
        guard !items.isEmpty else { return nil }
        let isMulti = items.count > 1
        // Çok satırlı kartta kontrol edilecek satırlar seçilmeden gelir; tek satır her zaman seçilidir.
        let selected = isMulti ? items.filter { !$0.needsReview }.map(\.id) : items.map(\.id)
        let origin: AsstConfirm.Origin = !fromDocument ? .typed : isMulti ? .statement : .receipt
        let note = isMulti && items.contains(where: \.needsReview) ? String(localized: .assistantConfirmReviewNoteDocument) : nil
        let confirm = AsstConfirm(origin: origin, items: items, selected: Set(selected), isMulti: isMulti, reviewNote: note)
        return .card(AsstCard(kind: .confirm(confirm), toolUseID: id))
    }

    /// `propose_budget`: öneri kartı; kategorinin bu ayki durumu sunucunun görünümünden.
    private static func budget(_ input: JSONValue, id: String, store: AppStore) -> AsstBody? {
        guard let category = input["categoryKey"]?.stringValue.flatMap(Category.init(rawValue:)), category != .income,
              let limit = input["newLimit"]?.decimalValue, limit > 0 else { return nil }
        return .card(AsstCard(kind: .suggestion(.requested(category, newLimit: limit, store: store)), toolUseID: id))
    }

    /// `goal_deposit`: hedefe para ekleme onayı. Hedef bulunamazsa Hedefler'e götüren çip.
    private static func goalDeposit(_ input: JSONValue, id: String, store: AppStore) -> AsstBody? {
        guard let amount = input["amount"]?.decimalValue, amount > 0 else { return nil }
        guard let goal = input["goalName"]?.stringValue.flatMap({ goal(named: $0, store: store) }) else {
            return .chips(AsstChipSet(chips: [AsstChip(title: String(localized: .assistantChipGoToGoals), systemImage: "target",
                                                       action: .openGoals)]))
        }
        return .card(AsstCard(kind: .goalDeposit(AsstGoalDeposit(goalID: goal.id, amount: amount)), toolUseID: id))
    }

    /// `debt_payment`: borç ödemesi onayı (tutar yoksa ödeme ekranına götürür).
    private static func debtPayment(_ input: JSONValue, id: String, store: AppStore) -> AsstBody? {
        guard let debt = input["debtName"]?.stringValue.flatMap({ account(named: $0, in: store.openDebts) }) else {
            return .chips(AsstChipSet(chips: [AsstChip(title: String(localized: .assistantActionOpenPayoffPlan), systemImage: "list.bullet",
                                                       action: .openDebts)]))
        }
        let amount = input["amount"]?.decimalValue.flatMap { $0 > 0 ? $0 : nil }
        return .card(AsstCard(kind: .debtPayment(AsstDebtPayment(debtID: debt.id, amount: amount)), toolUseID: id))
    }

    /// `propose_account_update`: kart ya da hesap bilgisi güncelleme onayı.
    private static func accountUpdate(_ input: JSONValue, id: String, store: AppStore) -> AsstBody? {
        guard let account = input["accountName"]?.stringValue.flatMap({ account(named: $0, in: store.activeAccounts) }) else {
            return .chips(AsstChipSet(chips: [AsstChip(title: String(localized: .assistantChipMyAccounts), systemImage: "wallet.bifold",
                                                       action: .openAccounts)]))
        }
        let update = AsstAccountUpdate(accountID: account.id,
                                       lastFour: input["lastFour"]?.stringValue,
                                       cardLimit: input["cardLimit"]?.decimalValue,
                                       minimumPaymentPercent: input["minimumPaymentPercent"]?.decimalValue)
        guard update.hasChanges else { return nil }
        return .card(AsstCard(kind: .accountUpdate(update), toolUseID: id))
    }

    // MARK: Gösterim

    /// `show_summary`: bu ay için harcama kartı; geçen ay ve son 30 gün raporda.
    private static func summary(_ input: JSONValue) -> AsstBody {
        switch input["period"]?.stringValue {
        case "last_month", "last_30_days":
            return .chips(AsstChipSet(chips: [AsstChip(title: String(localized: .assistantCardOpenReport), systemImage: "chart.bar",
                                                       action: .openScreen(.report))]))
        default:
            return .card(AsstCard(kind: .spendingSummary))
        }
    }

    /// `suggest_chips`: dokununca mesaj olarak gönderilen kısa cevaplar.
    private static func chips(_ input: JSONValue) -> AsstBody? {
        let titles = (input["chips"]?.arrayValue ?? []).compactMap(\.stringValue)
            .map { $0.trimmingCharacters(in: .whitespacesAndNewlines) }
            .filter { !$0.isEmpty }
            .prefix(4)
        guard !titles.isEmpty else { return nil }
        return .chips(AsstChipSet(chips: titles.map { AsstChip(title: $0) }))
    }

    /// `open_screen`: ekranı kendiliğinden açmaz (sohbet ve sesli sohbet bölünmesin); dokununca açan çip.
    private static func openScreen(_ input: JSONValue, store: AppStore) -> AsstBody? {
        guard let raw = input["screen"]?.stringValue else { return nil }
        let name = input["name"]?.stringValue
        let screen: AsstScreen? = switch raw {
        case "home": .home
        case "transactions": .transactions
        case "add_transaction": .addTransaction
        // Fiş okuma v1'de yok (launch-v1 §6): eski sunucu gönderse de çip çıkmaz.
        case "scan_receipt": AssistantModel.documentReadingAvailable ? .scanReceipt : nil
        case "budget": .budget
        case "goals": .goals
        case "debts": .debts
        case "accounts": .accounts
        case "report": .report
        case "recurring": .recurring
        case "notifications": .notifications
        case "settings": .settings
        case "search": .search
        case "debt_detail": name.flatMap { account(named: $0, in: store.debtAccounts) }.map { .debtDetail($0.id) } ?? .debts
        case "account_detail": name.flatMap { account(named: $0, in: store.activeAccounts) }.map { .accountDetail($0.id) } ?? .accounts
        default: nil
        }
        guard let screen else { return nil }
        return .chips(AsstChipSet(chips: [AsstChip(title: screen.title(store: store), systemImage: screen.systemImage,
                                                   action: .openScreen(screen))]))
    }

    /// `simulate_debt_extra` kartı: iki plan da sunucunun hesabıdır (ay, tarih, faiz, ay ay kalan borç). Ücretsiz planda
    /// birden çok borç varsa sunucu hesaplamaz (`{"status":"premium_required","feature":"debtPlan"}`): Premium kartı.
    private static func simulation(_ input: JSONValue, id: String, store: AppStore) -> AsstBody? {
        if input["status"]?.stringValue == "premium_required" {
            let feature = input["feature"]?.stringValue.flatMap(PremiumFeature.init(rawValue:)) ?? .debtPlan
            return .card(AsstCard(kind: .premium(feature), toolUseID: id))
        }
        guard let extra = input["extraMonthly"]?.decimalValue,
              let current = plan(input["current"], balances: input["balances"]?["current"], input: input, store: store),
              let proposed = plan(input["proposed"], balances: input["balances"]?["proposed"], input: input, store: store)
        else { return nil }
        return .card(AsstCard(kind: .simulation(AsstSimulation(extra: extra, current: current, proposed: proposed)),
                              toolUseID: id))
    }

    private static func plan(_ value: JSONValue?, balances: JSONValue?, input: JSONValue, store: AppStore) -> DebtPlan? {
        guard let value, value["isFeasible"]?.boolValue == true,
              let budget = value["monthlyBudget"]?.decimalValue,
              let months = value["months"]?.intValue,
              let dateText = value["debtFreeDate"]?.stringValue, let date = AsstDates.day(dateText),
              let interest = value["totalInterest"]?.decimalValue else { return nil }
        let strategy = input["strategy"]?.stringValue.flatMap(PayoffStrategy.init(rawValue:)) ?? store.debtStrategy
        let series = (balances?.arrayValue ?? []).compactMap(\.decimalValue).map { DecimalText($0) }
        return DebtPlan(strategy: strategy, monthlyBudget: budget, months: months, debtFreeDate: date,
                        totalInterest: interest, isFeasible: true, order: [], payoffs: [], firstMonthPayments: [],
                        cumulativeInterest: [], totalBalance: series)
    }

    // MARK: Ad eşleme

    /// Modelin yazdığı adı kayıtlı hedefle eşler (büyük/küçük harf ve Türkçe harf farkı gözetilmez).
    static func goal(named name: String, store: AppStore) -> Goal? {
        let key = fold(name)
        let goals = store.activeGoals + store.completedGoals
        return goals.first { fold($0.name) == key }
            ?? goals.first { fold($0.name).contains(key) || key.contains(fold($0.name)) }
    }

    static func account(named name: String, in accounts: [Account]) -> Account? {
        let key = fold(name)
        return accounts.first { fold($0.name) == key }
            ?? accounts.first { fold($0.name).contains(key) || key.contains(fold($0.name)) }
            ?? accounts.first { fold($0.institution) == key }
    }

    private static func fold(_ text: String) -> String {
        AsstParser.fold(text.lowercased(with: Fmt.locale)).trimmingCharacters(in: .whitespacesAndNewlines)
    }
}

// MARK: - Tarih

enum AsstDates {
    /// "2026-09-26" → uygulama takviminde o gün (öğlen). Bozuksa nil.
    static func day(_ text: String) -> Date? {
        let parts = text.split(separator: "-").compactMap { Int($0) }
        guard parts.count == 3 else { return nil }
        return AppClock.calendar.date(from: DateComponents(year: parts[0], month: parts[1], day: parts[2], hour: 12))
    }

    /// Önerilen hareketin tarihi: bugünse şimdiki saat, başka günse öğlen; yoksa şimdi.
    static func date(_ text: String?) -> Date {
        guard let text, let day = day(text) else { return AppClock.now }
        return AppClock.calendar.isDate(day, inSameDayAs: AppClock.today) ? AppClock.now : day
    }
}

extension AsstAccountHint {
    /// Araç girdisindeki `accountHint`.
    init?(wireValue: String) {
        switch wireValue {
        case "card": self = .card
        case "cash": self = .cash
        case "bank": self = .bank
        case "loan": self = .loan
        default: return nil
        }
    }
}

extension AsstSuggestion {
    /// Kullanıcının istediği limit için öneri: kategorinin bu ayki harcaması ve durumu sunucunun görünümünden.
    static func requested(_ category: Category, newLimit: Decimal, store: AppStore) -> AsstSuggestion {
        let status = store.budgetStatuses.first { $0.category == category }
        let current = store.budgets.first { $0.category == category }?.limit
        return AsstSuggestion(reason: .requested, category: category, limit: current ?? 0, spent: store.spent(category),
                              progress: status?.progress ?? 0, state: status?.state ?? .normal, newLimit: newLimit)
    }
}
