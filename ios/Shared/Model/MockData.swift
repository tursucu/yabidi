import Foundation

/// Tasarımdaki rakamlarla birebir tutarlı örnek veri (26 Eylül 2026 Cumartesi): spec/mock-data.json'un kaynağı.
/// Uygulama bu kayıtları çalışırken kullanmaz: örnek veri modu, sunucunun bu veriden hesapladığı görünümü
/// (spec/mock-view.json) okur. Net değer 23.397,70 ₺ = varlıklar 76.320,00 ₺ − borçlar 52.922,30 ₺.
/// Eylül: gelir 42.500,00 ₺, gider 31.860,40 ₺, bütçe 37.500 ₺.
enum MockData {
    // MARK: Sabit kimlikler

    enum ID {
        static let maas = UUID(uuidString: "0A000000-0000-0000-0000-000000000001")!
        static let birikim = UUID(uuidString: "0A000000-0000-0000-0000-000000000002")!
        static let cuzdan = UUID(uuidString: "0A000000-0000-0000-0000-000000000003")!
        static let yatirim = UUID(uuidString: "0A000000-0000-0000-0000-000000000004")!
        static let garanti = UUID(uuidString: "0A000000-0000-0000-0000-000000000005")!
        static let yapiKredi = UUID(uuidString: "0A000000-0000-0000-0000-000000000006")!
        static let akbank = UUID(uuidString: "0A000000-0000-0000-0000-000000000007")!
        static let ablam = UUID(uuidString: "0A000000-0000-0000-0000-000000000008")!

        static let mahalleMarketToday = UUID(uuidString: "0B000000-0000-0000-0000-000000000001")!
        static let acilFon = UUID(uuidString: "0C000000-0000-0000-0000-000000000001")!
        static let yazTatili = UUID(uuidString: "0C000000-0000-0000-0000-000000000002")!
        static let yeniTelefon = UUID(uuidString: "0C000000-0000-0000-0000-000000000003")!
    }

    static let userName = "Ayşe"

    /// Profil: borç planı 7.500 ₺/ay çığ, bu ay 7 asistan mesajı.
    static var profile: FinanceProfile {
        var profile = FinanceProfile()
        profile.userName = userName
        profile.onboarded = true
        profile.debtStrategy = .avalanche
        profile.debtMonthlyBudget = 7_500
        profile.aiMessagesUsed = 7
        return profile
    }

    // MARK: Hesaplar

    static var accounts: [Account] {
        [
            Account(id: ID.maas, name: "Maaş hesabı", institution: "Ziraat", lastFour: "5530", kind: .bank, balance: 17_080),
            Account(id: ID.birikim, name: "Birikim hesabı", institution: "Enpara", lastFour: "2210", kind: .bank, balance: 25_400),
            Account(id: ID.cuzdan, name: "Cüzdan", institution: "Nakit", kind: .cash, balance: 1_240, note: "Elle güncelleniyor", isManual: true),
            Account(id: ID.yatirim, name: "Yatırım hesabı", institution: "Aracı kurum", kind: .investment, balance: 32_600, note: "Fon ve hisse", monthChangePercent: 2.4),
            Account(id: ID.garanti, name: "Garanti Bonus", institution: "Garanti BBVA", lastFour: "4821", kind: .creditCard, balance: dec("8742.30"),
                    cardLimit: 40_000, statementDay: 30, monthlyInterestPercent: dec("4.25"), minimumPayment: dec("1748.46"), minimumPaymentPercent: 20,
                    nextPaymentAmount: 2_190, nextPaymentDate: AppClock.date(2026, 10, 12), originalBalance: 12_000),
            Account(id: ID.yapiKredi, name: "Yapı Kredi World", institution: "Yapı Kredi", lastFour: "7719", kind: .creditCard, balance: 3_180,
                    cardLimit: 25_000, statementDay: 25, monthlyInterestPercent: dec("4.25"), minimumPayment: 636, minimumPaymentPercent: 20,
                    nextPaymentAmount: 3_180, nextPaymentDate: AppClock.date(2026, 11, 5), originalBalance: 4_500),
            Account(id: ID.akbank, name: "İhtiyaç kredisi", institution: "Akbank", kind: .loan, balance: 38_200, connectionBroken: true,
                    monthlyInterestPercent: dec("3.19"), minimumPayment: 2_130, nextPaymentAmount: 2_130,
                    nextPaymentDate: AppClock.date(2026, 10, 1), originalBalance: 45_000, installmentsPaid: 18, installmentsTotal: 36),
            Account(id: ID.ablam, name: "Ablam", institution: "Kişisel", kind: .person, balance: 2_800, note: "Faizsiz · tarih yok",
                    originalBalance: 3_000),
        ]
    }

    // MARK: Eylül hareketleri

    static var transactions: [Transaction] {
        var list: [Transaction] = []
        func add(_ title: String, _ amount: String, _ category: Category, _ account: UUID?, _ day: Int, _ h: Int, _ m: Int,
                 kind: TransactionKind = .expense, source: TransactionSource = .manual, recurring: Bool = false,
                 installment: (Int, Int)? = nil, note: String? = nil, to: UUID? = nil, id: UUID = UUID(), matched: Bool = false) {
            list.append(Transaction(id: id, title: title, amount: dec(amount), kind: kind, category: category, accountID: account,
                                    toAccountID: to, date: AppClock.date(2026, 9, day, h, m), note: note, source: source,
                                    isRecurring: recurring, installmentCurrent: installment?.0, installmentTotal: installment?.1,
                                    receiptMatched: matched))
        }
        // Bugün (26 Eyl) — toplam −1.732,40 ₺
        add("Mahalle Market", "642.50", .market, ID.garanti, 26, 14, 32, source: .receipt, note: "Haftalık alışveriş", id: ID.mahalleMarketToday, matched: true)
        add("Elektrik faturası", "486.20", .bills, ID.maas, 26, 11, 5, recurring: true)
        add("Eczane", "268.70", .health, ID.cuzdan, 26, 10, 40)
        add("İstanbulkart", "250.00", .transport, ID.maas, 26, 8, 55)
        add("Kahve", "85.00", .food, ID.cuzdan, 26, 8, 20, source: .ai)
        // 25 Eyl, Cuma — +41.264,00 ₺
        add("Maaş", "42500.00", .income, ID.maas, 25, 9, 0, kind: .income, recurring: true)
        add("Zincir market", "586.00", .market, ID.garanti, 25, 19, 10)
        add("Akşam yemeği", "650.00", .food, ID.garanti, 25, 21, 30)
        // 24 Eyl, Perşembe — −2.115,63 ₺
        add("Online mağaza", "416.63", .shopping, ID.garanti, 24, 16, 20, installment: (3, 6))
        add("Akaryakıt", "1200.00", .transport, ID.garanti, 24, 18, 45, source: .statement)
        add("Sinema", "499.00", .entertainment, ID.garanti, 24, 20, 15)
        // 1–23 Eyl
        add("Fırın", "114.80", .market, ID.cuzdan, 23, 8, 40)
        add("Vitamin", "111.70", .health, ID.cuzdan, 23, 18, 5)
        add("Öğle yemeği", "320.00", .food, ID.garanti, 22, 13, 10)
        add("Mahalle Market", "80.00", .market, ID.cuzdan, 22, 19, 30)
        add("Ev eşyası", "773.37", .shopping, ID.garanti, 21, 15, 0)
        add("Süpermarket", "1240.00", .market, ID.garanti, 20, 18, 30)
        add("Yemek siparişi", "485.00", .food, ID.garanti, 19, 20, 45)
        add("Mahalle Market", "101.20", .market, ID.cuzdan, 19, 10, 15)
        add("Telefon", "390.00", .bills, ID.garanti, 18, 9, 0, recurring: true)
        add("Su faturası", "453.90", .bills, ID.cuzdan, 18, 11, 20)
        add("Kafe", "210.00", .food, ID.cuzdan, 17, 16, 30)
        add("Manav", "329.20", .market, ID.cuzdan, 16, 11, 20)
        add("Mahalle Market", "88.60", .market, ID.cuzdan, 16, 18, 40)
        add("İnternet", "449.90", .bills, ID.garanti, 15, 9, 0, recurring: true)
        add("Birikim hesabına", "2000.00", .other, ID.maas, 15, 10, 0, kind: .transfer, to: ID.birikim)
        add("Kuaför", "600.00", .other, ID.cuzdan, 14, 15, 0)
        add("Giyim mağazası", "1850.00", .shopping, ID.yapiKredi, 13, 17, 20)
        add("Mahalle Market", "812.30", .market, ID.cuzdan, 12, 18, 10)
        add("Video aboneliği", "229.99", .entertainment, ID.garanti, 12, 7, 0, recurring: true)
        add("Garanti Bonus ödemesi", "3000.00", .other, ID.maas, 12, 12, 0, kind: .transfer, to: ID.garanti)
        add("Pastane", "140.00", .food, ID.cuzdan, 11, 10, 30)
        add("Doğalgaz faturası", "1340.00", .bills, ID.garanti, 10, 9, 30)
        add("Doğum günü hediyesi", "1130.00", .other, ID.garanti, 9, 14, 0)
        add("Müzik aboneliği", "59.99", .entertainment, ID.garanti, 9, 7, 0, recurring: true)
        add("Mahalle Market", "120.00", .market, ID.cuzdan, 7, 19, 0)
        add("Konser bileti", "931.02", .entertainment, ID.yapiKredi, 7, 21, 0)
        add("Restoran", "570.00", .food, ID.yapiKredi, 6, 20, 30)
        add("Kira", "12500.00", .home, ID.maas, 5, 10, 0, recurring: true)
        add("Diş hekimi", "750.00", .health, ID.yapiKredi, 4, 16, 0)
        add("Bağış", "500.00", .other, ID.garanti, 3, 12, 0)
        add("Mahalle Market", "95.40", .market, ID.cuzdan, 2, 18, 20)
        return list
    }

    // MARK: Bütçe (toplam 37.500 ₺)

    static var budgets: [Budget] {
        [
            Budget(id: UUID(), category: .home, limit: 12_500, isFixed: true),
            Budget(id: UUID(), category: .market, limit: 6_000),
            Budget(id: UUID(), category: .bills, limit: 4_000),
            Budget(id: UUID(), category: .shopping, limit: 4_000),
            Budget(id: UUID(), category: .food, limit: 3_000),
            Budget(id: UUID(), category: .other, limit: 3_000),
            Budget(id: UUID(), category: .entertainment, limit: 1_500),
            Budget(id: UUID(), category: .transport, limit: 2_000),
            Budget(id: UUID(), category: .health, limit: 1_500),
        ]
    }

    // MARK: Hedefler (toplam birikim 33.400 ₺)

    static var goals: [Goal] {
        [
            Goal(id: ID.acilFon, name: "Acil durum fonu", symbol: "lifepreserver", target: 60_000, saved: 25_400,
                 deadline: AppClock.date(2027, 6, 30), savedThisMonth: 2_000, accountID: ID.birikim),
            Goal(id: ID.yazTatili, name: "Yaz tatili", symbol: "sun.max", target: 20_000, saved: 8_000,
                 deadline: AppClock.date(2027, 6, 30), savedThisMonth: 600, accountID: ID.birikim),
            Goal(id: ID.yeniTelefon, name: "Yeni telefon", symbol: "iphone", target: 18_000, saved: 18_000,
                 deadline: AppClock.date(2026, 8, 31), completedAt: AppClock.date(2026, 8, 20)),
        ]
    }

    // MARK: Tekrarlayan ödemeler (aylık 14.966,08 ₺, 7 ödeme)

    static var recurring: [RecurringPayment] {
        [
            RecurringPayment(id: UUID(), title: "Spor salonu", amount: 850, category: .health, accountID: ID.garanti, frequency: .monthly,
                             nextDate: AppClock.date(2026, 10, 1)),
            RecurringPayment(id: UUID(), title: "Kira", amount: 12_500, category: .home, accountID: ID.maas, frequency: .monthly,
                             nextDate: AppClock.date(2026, 10, 5)),
            RecurringPayment(id: UUID(), title: "Elektrik", amount: dec("486.20"), category: .bills, accountID: ID.maas, frequency: .monthly,
                             nextDate: AppClock.date(2026, 10, 26)),
            RecurringPayment(id: UUID(), title: "İnternet", amount: dec("449.90"), category: .bills, accountID: ID.garanti, frequency: .monthly,
                             nextDate: AppClock.date(2026, 10, 15)),
            RecurringPayment(id: UUID(), title: "Telefon", amount: 390, category: .bills, accountID: ID.garanti, frequency: .monthly,
                             nextDate: AppClock.date(2026, 10, 18)),
            RecurringPayment(id: UUID(), title: "Video aboneliği", amount: dec("229.99"), category: .entertainment, accountID: ID.garanti,
                             frequency: .monthly, nextDate: AppClock.date(2026, 10, 12), isSubscription: true),
            RecurringPayment(id: UUID(), title: "Müzik aboneliği", amount: dec("59.99"), category: .entertainment, accountID: ID.garanti,
                             frequency: .monthly, nextDate: AppClock.date(2026, 10, 9), isSubscription: true),
            RecurringPayment(id: UUID(), title: "Maaş", amount: 42_500, category: .income, accountID: ID.maas, frequency: .monthly,
                             nextDate: AppClock.date(2026, 10, 25), isIncome: true),
        ]
    }

    // MARK: Bildirimler

    static var notifications: [AppNotification] {
        [
            AppNotification(id: UUID(), title: "Yeme-içme bütçesinin %82’si doldu", body: "Ay sonuna 4 gün var, 540 ₺ kaldı.",
                            date: AppClock.date(2026, 9, 26, 10, 12), kind: .budget, tone: .warning),
            AppNotification(id: UUID(), title: "Garanti Bonus ekstresi okundu", body: "14 hareket, 3’ü onay bekliyor.",
                            date: AppClock.date(2026, 9, 26, 9, 30), kind: .assistant),
            AppNotification(id: UUID(), title: "Maaş yattı", body: "+42.500,00 ₺ · Maaş hesabı",
                            date: AppClock.date(2026, 9, 25, 9, 0), kind: .income, isRead: true),
            AppNotification(id: UUID(), title: "Kredi taksiti 1 Eki’de", body: "Akbank · 2.130,00 ₺",
                            date: AppClock.date(2026, 9, 25, 8, 0), kind: .payment, tone: .warning),
            AppNotification(id: UUID(), title: "Eğlence bütçesi aşıldı", body: "1.720 / 1.500 ₺",
                            date: AppClock.date(2026, 9, 23, 20, 0), kind: .budget, isRead: true, tone: .over),
            AppNotification(id: UUID(), title: "Acil durum fonu %42", body: "Bu ay +2.000 ₺ ekledin.",
                            date: AppClock.date(2026, 9, 21, 9, 0), kind: .goal, isRead: true, tone: .done),
        ]
    }

    // MARK: Geçmiş aylar (rapor ve net değer grafiği)

    /// Nisan–Ağustos özetleri. Örnek veride Eylül'den önce hareket yok; sunucu örnek görünümü üretirken bu seriyi ve
    /// Ağustos'un kategori harcamalarıyla günlük birikimli harcamasını sabit değer olarak kullanır (api/internal/calc).
    static var history: [MonthSummary] {
        [
            MonthSummary(month: AppClock.date(2026, 4, 1), income: 40_000, expense: 34_600, netWorth: 15_200),
            MonthSummary(month: AppClock.date(2026, 5, 1), income: 40_000, expense: 33_900, netWorth: 17_050),
            MonthSummary(month: AppClock.date(2026, 6, 1), income: 41_200, expense: 35_300, netWorth: 18_900),
            MonthSummary(month: AppClock.date(2026, 7, 1), income: 42_500, expense: 36_100, netWorth: 20_400),
            MonthSummary(month: AppClock.date(2026, 8, 1), income: 42_500, expense: 34_200, netWorth: 22_160),
        ]
    }

    // MARK: Yardımcı

    static func dec(_ s: String) -> Decimal { Decimal(string: s) ?? 0 }
}
