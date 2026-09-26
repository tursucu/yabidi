import Foundation

/// Eşitlemenin hesap kısmı: bellekteki hâli sunucuya en son ulaşan hâlle (taban) karşılaştırır ve gönderilecek partileri
/// üretir. Saf ve deterministiktir; ağ ve zamanlama `FinanceSync`'tedir. Protokol: docs/decisions/data-on-server.md.
enum FinanceDiff {
    /// Bir partide en çok kayıt (upsert + delete). Sunucu sınırı 500; gövde küçük kalsın diye 200.
    static let batchLimit = 200

    /// Tabandan bu yana değişenler. Kimliğe göre yeni ya da farklı kayıtlar upsert, tabanda olup bellekte olmayanlar
    /// delete olur; sıra bellekteki (silmede tabandaki) sıradır. Profil alanlarından biri değiştiyse profilin tamamı gider.
    static func changes(from baseline: FinanceState, to current: FinanceState) -> FinanceChanges {
        var changes = FinanceChanges()
        let profile = current.profile.normalized
        if profile != baseline.profile.normalized { changes.profile = profile }
        (changes.upsertAccounts, changes.deleteAccounts) = diff(baseline.accounts, current.accounts)
        (changes.upsertTransactions, changes.deleteTransactions) = diff(baseline.transactions, current.transactions)
        (changes.upsertBudgets, changes.deleteBudgets) = diff(baseline.budgets, current.budgets)
        (changes.upsertGoals, changes.deleteGoals) = diff(baseline.goals, current.goals)
        (changes.upsertRecurring, changes.deleteRecurring) = diff(baseline.recurring, current.recurring)
        (changes.upsertNotifications, changes.deleteNotifications) = diff(baseline.notifications, current.notifications)
        return changes
    }

    /// Bekleyen değişikliklerin partileri; değişiklik yoksa boş dizi.
    static func batches(from baseline: FinanceState, to current: FinanceState, limit: Int = batchLimit) -> [FinanceChanges] {
        batches(changes(from: baseline, to: current), limit: limit)
    }

    /// Değişiklikleri en çok `limit` kayıtlık partilere böler; profil ilk partidedir. Önce eklenen ve değişenler
    /// (başvurulan hesaplar başta), sonra silinenler (başvuran hareketler başta) gelir.
    static func batches(_ changes: FinanceChanges, limit: Int = batchLimit) -> [FinanceChanges] {
        let limit = max(1, limit)
        var result: [FinanceChanges] = []
        var batch = FinanceChanges(profile: changes.profile)
        var room = limit

        func add<T>(_ items: [T]?, _ path: WritableKeyPath<FinanceChanges, [T]?>) {
            var rest = items?[...] ?? []
            while !rest.isEmpty {
                if room == 0 {
                    result.append(batch)
                    batch = FinanceChanges()
                    room = limit
                }
                let chunk = rest.prefix(room)
                batch[keyPath: path] = (batch[keyPath: path] ?? []) + chunk
                room -= chunk.count
                rest = rest.dropFirst(chunk.count)
            }
        }

        add(changes.upsertAccounts, \.upsertAccounts)
        add(changes.upsertBudgets, \.upsertBudgets)
        add(changes.upsertGoals, \.upsertGoals)
        add(changes.upsertRecurring, \.upsertRecurring)
        add(changes.upsertTransactions, \.upsertTransactions)
        add(changes.upsertNotifications, \.upsertNotifications)
        add(changes.deleteTransactions, \.deleteTransactions)
        add(changes.deleteNotifications, \.deleteNotifications)
        add(changes.deleteRecurring, \.deleteRecurring)
        add(changes.deleteGoals, \.deleteGoals)
        add(changes.deleteBudgets, \.deleteBudgets)
        add(changes.deleteAccounts, \.deleteAccounts)
        if !batch.isEmpty { result.append(batch) }
        return result
    }

    /// Kimliğe göre karşılaştırma. Aynı kimlik iki kez geçerse sonuncusu geçerlidir ve bir kez gönderilir.
    private static func diff<T: Identifiable & Equatable>(_ old: [T], _ new: [T]) -> (upserts: [T]?, deletes: [UUID]?)
    where T.ID == UUID {
        let before = Dictionary(old.map { ($0.id, $0) }, uniquingKeysWith: { _, last in last })
        let after = Dictionary(new.map { ($0.id, $0) }, uniquingKeysWith: { _, last in last })
        var seen = Set<UUID>()
        var upserts: [T] = []
        for item in new {
            guard seen.insert(item.id).inserted, let latest = after[item.id] else { continue }
            if before[item.id] != latest { upserts.append(latest) }
        }
        var deletes: [UUID] = []
        for item in old where after[item.id] == nil {
            guard seen.insert(item.id).inserted else { continue }
            deletes.append(item.id)
        }
        return (upserts.isEmpty ? nil : upserts, deletes.isEmpty ? nil : deletes)
    }
}

extension FinanceState {
    /// Sunucuya ulaşan partinin işlendiği taban: upsert edilenler yazılır (yeni kayıt sona eklenir), silinenler çıkar,
    /// profil değişir. Parti uçarken bellekte olan başka değişiklikler tabana girmez; sonraki karşılaştırmada çıkar.
    func applying(_ changes: FinanceChanges) -> FinanceState {
        var state = self
        if let profile = changes.profile { state.profile = profile }
        state.accounts = Self.merge(accounts, changes.upsertAccounts, changes.deleteAccounts)
        state.transactions = Self.merge(transactions, changes.upsertTransactions, changes.deleteTransactions)
        state.budgets = Self.merge(budgets, changes.upsertBudgets, changes.deleteBudgets)
        state.goals = Self.merge(goals, changes.upsertGoals, changes.deleteGoals)
        state.recurring = Self.merge(recurring, changes.upsertRecurring, changes.deleteRecurring)
        state.notifications = Self.merge(notifications, changes.upsertNotifications, changes.deleteNotifications)
        return state
    }

    private static func merge<T: Identifiable>(_ items: [T], _ upserts: [T]?, _ deletes: [UUID]?) -> [T] where T.ID == UUID {
        guard upserts?.isEmpty == false || deletes?.isEmpty == false else { return items }
        let gone = Set(deletes ?? [])
        let latest = Dictionary((upserts ?? []).map { ($0.id, $0) }, uniquingKeysWith: { _, last in last })
        var written = Set<UUID>()
        var result: [T] = []
        result.reserveCapacity(items.count + latest.count)
        for item in items where !gone.contains(item.id) {
            if let replacement = latest[item.id] {
                // Aynı kimlikli eski kopyalar tek kayda iner.
                if written.insert(item.id).inserted { result.append(replacement) }
            } else {
                result.append(item)
            }
        }
        for item in upserts ?? [] {
            guard written.insert(item.id).inserted else { continue }
            result.append(latest[item.id] ?? item)
        }
        return result
    }
}
