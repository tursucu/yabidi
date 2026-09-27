import SwiftUI

// Hareketler grubunun ortak yardımcıları. Grup dışına açık her şey `Tx` önekini taşır.

// MARK: - Gezinme

extension Router {
    /// Seçili sekmenin yığınına push eder. Hareket detayı hangi sekmede açıldıysa (Özet, Hesaplar…) orada kalır.
    func txPush(_ route: Route) {
        switch tab {
        case .home: homePath.append(route)
        case .transactions: transactionsPath.append(route)
        case .assistant: assistantPath.append(route)
        case .plans: plansPath.append(route)
        case .accounts: accountsPath.append(route)
        }
    }
}

/// Arama ekranını bir sorguyla açmak için tek seferlik tohum ("Mahalle Market’teki diğer hareketler").
enum TxSearchSeed {
    static var pending: String?

    static func take() -> String? {
        defer { pending = nil }
        return pending
    }
}

// MARK: - Hareket rozeti

/// Hareketin önündeki rozet: gider kategori rozeti, gelir `positive` ok, transfer nötr ok.
struct TxTransactionBadge: View {
    let transaction: Transaction
    var large = false

    var body: some View {
        switch transaction.kind {
        case .income:
            YBIconBadge(systemImage: "arrow.down.left", fg: .ybPositive, bg: .ybPositiveSoft, large: large)
                .accessibilityLabel(.commonIncome)
        case .transfer:
            YBIconBadge(systemImage: "arrow.right", large: large)
                .accessibilityLabel(.commonTransfer)
        case .expense:
            YBCategoryBadge(category: transaction.category, large: large)
        }
    }
}

// MARK: - Tutar girişi

/// Tutar girişi (yerel ayarın ayırıcılarıyla): yazılan metin `AmountParser` ile okunur ("1250", "1.250,50", "1250.5";
/// en-US "1,250.50"). Alan yazarken yeniden yazılmaz (hızlı yazışta tuş kaybolmasın); odağa girince gruplama kalkar,
/// odak kalkınca yerel biçim gelir ("1.250,50", "1,250.50").
enum TxAmountFormat {
    /// Kayıtlı tutarın düzenleme metni ("642,50", "642.50").
    static func text(for value: Decimal) -> String { Fmt.number(value) }

    /// Odaktaki alanın metni: binlik ayırıcılar kalkar ("1.250,50" → "1250,50"); yazarken metin yeniden yazılmaz.
    /// Okunamayan metin olduğu gibi kalır.
    static func editingText(_ text: String) -> String {
        guard let value = AmountParser.parse(text) else { return text }
        return Fmt.plainNumber(value, fraction: value.rounded(0) == value ? 0 : 2)
    }

    /// Odak kalkınca yerel biçim: "1250" → "1.250" ("1,250"), "12.5" → "12,50" ("12.50"). Okunamayan metin olduğu
    /// gibi kalır.
    static func displayText(_ text: String) -> String {
        guard !text.isEmpty, let value = AmountParser.parse(text) else { return text }
        return Fmt.number(value, fraction: value.rounded(0) == value ? 0 : 2)
    }
}

/// Hareketin para birimi seçenekleri: önce temel para birimi, sonra ilk çıkış ülkelerininkiler ve Euro (temel para
/// birimindeki karşılığını ve kuru sunucu verir).
enum TxFX {
    static var currencies: [String] {
        var codes = [Fmt.defaultCurrency]
        for code in ["TRY", "USD", "CAD", "EUR"] where !codes.contains(code) { codes.append(code) }
        return codes
    }

    /// Para biriminin adı. Türkçede eski adlar ("ABD doları", "Türk lirası") katalogdan; diğerleri yerel ayarın adı.
    static func name(_ currency: String) -> String {
        guard L10n.isTurkish else { return Fmt.currencyName(currency) }
        switch currency {
        case "USD": return String(localized: .txAddCurrencyNameUsd)
        case "EUR": return String(localized: .txAddCurrencyNameEur)
        case "TRY": return String(localized: .txAddCurrencyNameTry)
        default: return Fmt.currencyName(currency)
        }
    }
}

/// Metin karşılaştırma anahtarı (arama geçmişi, kategori önerisi): küçük harf, baş ve son boşluksuz.
enum TxText {
    static func key(_ s: String) -> String {
        s.lowercased(with: Fmt.locale).trimmingCharacters(in: .whitespacesAndNewlines)
    }
}

// MARK: - Tekrarlayan bağlantısı

/// "Tekrarlayan yap / kaldır": sunucu tekrarlayan ödemeyi açar ya da eşleşen seriyi siler.
enum TxRecurring {
    /// Hareketin tekrarlayan durumunu sunucuda değiştirir; başarılıysa bant gösterilir, "Geri al" eski hâline döndürür.
    static func set(_ isOn: Bool, for transaction: Transaction, store: AppStore, router: Router) async {
        guard transaction.isRecurring != isOn else { return }
        let id = transaction.id
        let seriesID = UUID()
        // Kapatırken silinecek seri: bu ay bu harekete eşleşen tekrarlayan ödeme (geri almada aynen geri gelir).
        let oldSeries = store.recurringOverview.items.first { $0.paidTransactionID == id }
            .flatMap { store.recurringPayment($0.recurringID) }
        let done = await router.perform {
            try await store.perform(.setTransactionRecurring(id: id, isRecurring: isOn, recurringID: isOn ? seriesID : nil))
        }
        guard done else { return }
        router.showToast(isOn ? String(localized: .txRecurringToastMade) : String(localized: .txRecurringToastRemoved), undo: router.undo {
            if isOn {
                try await store.perform(.setTransactionRecurring(id: id, isRecurring: false, recurringID: nil))
            } else if let oldSeries {
                try await store.perform(.restoreTransaction(transaction))
                try await store.perform(.restoreRecurring(oldSeries))
            } else {
                try await store.perform(.setTransactionRecurring(id: id, isRecurring: true, recurringID: nil))
            }
        })
    }
}

// MARK: - Türkçe ekler

/// Türkçe ekler; yalnızca arayüz Türkçeyken kullanılır (`L10n.isTurkish`), diğer dillerde metin ek almaz.
enum TxTurkish {
    /// Sayıdan sonraki belirtme/iyelik eki: 1’i, 12’si, 9’u, 26’sı, %35’i.
    static func accusative(_ number: Int) -> String {
        let n = abs(number)
        if n == 0 { return "’ı" }
        let ones = n % 10
        if ones != 0 { return ["", "’i", "’si", "’ü", "’ü", "’i", "’sı", "’si", "’i", "’u"][ones] }
        let tens = (n / 10) % 10
        if tens != 0 { return ["", "’u", "’si", "’u", "’ı", "’si", "’ı", "’i", "’i", "’ı"][tens] }
        if (n / 100) % 10 != 0 { return "’ü" }
        if (n / 1000) % 1000 != 0 { return "’i" }
        return "’u"
    }

    /// Bulunma eki + "ki": "Market’teki", "Kira’daki", "Eczane’deki", "Akaryakıt’taki".
    static func locativeKi(_ word: String) -> String {
        let lower = word.lowercased(with: Fmt.locale)
        let back: Set<Character> = ["a", "ı", "o", "u"]
        let front: Set<Character> = ["e", "i", "ö", "ü"]
        let lastVowel = lower.last { back.contains($0) || front.contains($0) }
        let vowel = (lastVowel.map { back.contains($0) } ?? false) ? "a" : "e"
        let voiceless: Set<Character> = ["f", "s", "t", "k", "ç", "ş", "h", "p"]
        let lastLetter = lower.last { $0.isLetter || $0.isNumber }
        let consonant = (lastLetter.map { voiceless.contains($0) } ?? false) ? "t" : "d"
        return "’" + consonant + vowel + "ki"
    }
}

// MARK: - Metinler

enum TxCopy {
    /// Listede ve onay diyaloğunda gösterilen işaretli tutar (gider −, gelir +, transfer işaretsiz).
    static func signedText(_ tx: Transaction, store: AppStore) -> String {
        switch tx.kind {
        case .expense: store.money(-tx.amount, currency: tx.currency)
        case .income: store.money(tx.amount, currency: tx.currency, sign: .always)
        case .transfer: store.money(tx.amount, currency: tx.currency)
        }
    }

    /// `YbDeleteConfirm`: "Mahalle Market · −642,50 ₺ kalıcı olarak silinecek. Bağlı fiş de kaldırılır."
    static func deleteMessage(_ tx: Transaction, store: AppStore) -> String {
        let amount = signedText(tx, store: store)
        if tx.source == .receipt || tx.receiptMatched {
            return String(localized: .txDeleteMessageWithReceipt(title: tx.title, signedAmount: amount))
        }
        return String(localized: .txDeleteMessage(title: tx.title, signedAmount: amount))
    }
}

// MARK: - Filtre seçenekleri

enum TxFilterOptions {
    /// Bu aydan geriye `count` ay.
    static func recentMonths(_ count: Int = 6) -> [Date] {
        let current = AppClock.startOfMonth(AppClock.today)
        return (0..<count).map { AppClock.addMonths(-$0, to: current) }
    }

    /// "Eylül"; başka yıldaysa "Kasım 2025".
    static func monthTitle(_ month: Date) -> String {
        let cal = AppClock.calendar
        return cal.component(.year, from: month) == cal.component(.year, from: AppClock.today)
            ? Fmt.monthName(month) : Fmt.monthYear(month)
    }

    /// Hareketi olan hesaplar (filtre ve hesap menüsünde) ve filtrede zaten seçili olanlar.
    static func accounts(_ store: AppStore, including selected: Set<UUID> = []) -> [Account] {
        let used = Set(store.transactions.flatMap { [$0.accountID, $0.toAccountID].compactMap { $0 } })
        return store.accounts.filter { used.contains($0.id) || selected.contains($0.id) }
    }
}
