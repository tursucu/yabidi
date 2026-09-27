import SwiftUI
import Observation

enum AppTab: Hashable {
    case home, transactions, assistant, plans, accounts
}

/// Sekme içinde push edilen ekranlar. Hedef view'lar `App/RouteDestinations.swift` içinde eşlenir.
enum Route: Hashable {
    case notifications
    case report
    case settings
    /// Profil bilgileri: fotoğraf, ad, soyadı, e-posta (Ayarlar › profil başlığı).
    case profile
    case transactionDetail(UUID)
    case search
    case recurring
    case accountDetail(UUID)
    case debtDetail(UUID)
    case addAccount
}

/// Sheet olarak açılan ekranlar.
enum SheetRoute: Identifiable, Hashable {
    /// Hareket ekle (tam sheet). `draft` ile önceden doldurulabilir; `editing` düzenlenen hareket.
    case addTransaction(draft: TransactionDraft? = nil, editing: UUID? = nil)
    case filter
    case split(UUID)
    case newGoal
    case payment(UUID)
    /// yabidi Premium. Premium'a ait bir özellikten açıldıysa (hedef sınırı, birden çok borcun planı) nedeni üstte yazar.
    case paywall(PremiumFeature? = nil)
    case addMoney(UUID)

    var id: String {
        switch self {
        case .addTransaction(_, let editing): "add-\(editing?.uuidString ?? "new")"
        case .filter: "filter"
        case .split(let id): "split-\(id)"
        case .newGoal: "newGoal"
        case .payment(let id): "payment-\(id)"
        case .paywall(let feature): "paywall-\(feature?.rawValue ?? "")"
        case .addMoney(let id): "addMoney-\(id)"
        }
    }
}

/// Tam ekran açılanlar.
enum FullScreenRoute: Identifiable, Hashable {
    case camera
    case paidOff(UUID)
    case goalDone(UUID)

    var id: String {
        switch self {
        case .camera: "camera"
        case .paidOff(let id): "paidOff-\(id)"
        case .goalDone(let id): "goalDone-\(id)"
        }
    }
}

/// Asistanın ek seçicisi: başka ekranlardaki "Ekstre yükle" ve "Fiş tara" asistanı bununla açar.
enum AttachRequest: Hashable {
    case camera, photo, file
}

struct ToastData: Identifiable {
    let id = UUID()
    let message: String
    var systemImage: String? = "checkmark.circle.fill"
    var undo: (() -> Void)? = nil
}

/// Sekme seçimi, sheet'ler, tam ekranlar ve "Kaydedildi · Geri al" bandı.
@Observable
final class Router {
    var tab: AppTab = .home
    var sheet: SheetRoute?
    /// Sheet içeriği gerçekten ekranda mı; `MainTabView` sheet'in onAppear/onDisappear'ında yazar.
    @ObservationIgnored var sheetOnScreen = false
    var fullScreen: FullScreenRoute?
    var toast: ToastData?

    var homePath = NavigationPath()
    var transactionsPath = NavigationPath()
    var assistantPath = NavigationPath()
    var plansPath = NavigationPath()
    var accountsPath = NavigationPath()

    /// Planlar sekmesinde seçili bölüm.
    var plansSection: PlansSection = .budget
    /// Hareketler listesinin filtresi (Filtrele sheet'i ile paylaşılır).
    var transactionFilter = TransactionFilter()
    /// Asistan açılınca gösterilecek ek seçici (fotoğraf ya da dosya); asistan gösterip boşaltır.
    var attachRequest: AttachRequest?
    /// Son kayıtta listenin açık ayı dışına düşen hareketler (belgedeki ya da seçilen geçmiş tarih). Hareketler
    /// listesinde "Ağustos ayına 3 hareket eklendi · Göster" bandı olarak durur; o aya geçilince silinir.
    var savedInOtherMonth: SavedInOtherMonth?

    /// Asistana geçer ve eki ister: asistan ekranı kamerayı (varsa) ya da fotoğraf veya dosya seçicisini açar. Belge
    /// telefonda okunur, gönderilmeden önce yazma alanında durur.
    func requestAttachment(_ request: AttachRequest) {
        tab = .assistant
        attachRequest = request
    }

    /// Bir onay penceresi kapanırken istenen sunum ekrana gelmeyebilir; `sheet` o zaman dolu kalır ve aynı rota
    /// yeniden yazılınca SwiftUI bir şey yapmaz ("Hareket ekle" ve "+" ölü kalır). Ekranda olmayan böyle bir değer
    /// önce boşaltılır, sunum bir sonraki turda yeniden istenir.
    func present(_ route: SheetRoute) {
        guard sheet != nil, !sheetOnScreen else {
            sheet = route
            return
        }
        sheet = nil
        Task { self.sheet = route }
    }
    func presentFullScreen(_ route: FullScreenRoute) { fullScreen = route }

    /// "Yeni hedef": ücretsiz planda hedef sınırı doluysa (sunucunun görünümü, `AppStore.canAddGoal`) form yerine ödeme
    /// ekranı nedeniyle açılır. Görünüm eskiyse sunucu yine `PREMIUM_REQUIRED` der; form da ödeme ekranını açar.
    func presentNewGoal(_ store: AppStore) {
        present(store.canAddGoal ? .newGoal : .paywall(.goals))
    }

    func showToast(_ message: LocalizedStringResource, systemImage: String? = "checkmark.circle.fill", undo: (() -> Void)? = nil) {
        showToast(String(localized: message), systemImage: systemImage, undo: undo)
    }

    /// Olduğu gibi gösterilen bant metni (ör. sunucunun hata metni).
    @_disfavoredOverload
    func showToast(_ message: String, systemImage: String? = "checkmark.circle.fill", undo: (() -> Void)? = nil) {
        toast = ToastData(message: message, systemImage: systemImage, undo: undo)
    }

    /// Başka bir sekmedeki ekrana derin bağlantı.
    func open(_ route: Route, in tab: AppTab) {
        self.tab = tab
        switch tab {
        case .home: homePath.append(route)
        case .transactions: transactionsPath.append(route)
        case .assistant: assistantPath.append(route)
        case .plans: plansPath.append(route)
        case .accounts: accountsPath.append(route)
        }
    }

    /// Kaydedilen hareketlerden listenin açık ayı dışında kalanları not eder: en yeni tarihli olanın ayı ve o aya
    /// düşenlerin sayısı. Hepsi açık aydaysa önceki not kalır.
    @discardableResult
    func noteSaved(_ saved: [(id: UUID, date: Date)]) -> SavedInOtherMonth? {
        let open = transactionFilter.month
        let outside = saved.filter { AppClock.startOfMonth($0.date) != open }
        guard let latest = outside.max(by: { $0.date < $1.date }) else { return nil }
        let month = AppClock.startOfMonth(latest.date)
        let note = SavedInOtherMonth(month: month,
                                     count: outside.filter { AppClock.startOfMonth($0.date) == month }.count,
                                     transactionID: latest.id, ids: Set(saved.map(\.id)))
        savedInOtherMonth = note
        return note
    }

    /// "Geri al" ya da silme: bu hareketlerin notu kalkar.
    func forgetSaved(_ ids: [UUID]) {
        if let note = savedInOtherMonth, !note.ids.isDisjoint(with: ids) { savedInOtherMonth = nil }
    }

    /// Hareketler sekmesinde o ayı süzgeçsiz açar (tür, hesap ve kategori süzgeçleri kaydedileni gizlemesin).
    func showTransactions(month: Date) {
        var filter = TransactionFilter()
        filter.month = AppClock.startOfMonth(month)
        transactionFilter = filter
        transactionsPath = NavigationPath()
        tab = .transactions
        if savedInOtherMonth?.month == filter.month { savedInOtherMonth = nil }
    }

    func openPlans(_ section: PlansSection) {
        plansSection = section
        tab = .plans
    }

    /// Oturum kapanınca: sekme, yığınlar, sayfalar, filtre ve bant başa döner; sonraki giriş Özet kökünden başlar.
    func reset() {
        tab = .home
        sheet = nil
        fullScreen = nil
        toast = nil
        homePath = NavigationPath()
        transactionsPath = NavigationPath()
        assistantPath = NavigationPath()
        plansPath = NavigationPath()
        accountsPath = NavigationPath()
        plansSection = .budget
        transactionFilter = TransactionFilter()
    }
}

enum PlansSection: String, CaseIterable, Identifiable, Hashable {
    case budget, goals, debts

    var id: String { rawValue }

    var title: LocalizedStringResource {
        switch self {
        case .budget: .routerPlansSectionBudget
        case .goals: .routerPlansSectionGoals
        case .debts: .routerPlansSectionDebts
        }
    }
}

/// Listenin açık ayı dışına kaydedilen hareketler (`Router.noteSaved`).
struct SavedInOtherMonth: Equatable {
    /// Ayın ilk günü.
    let month: Date
    /// O aya düşen hareket sayısı.
    let count: Int
    /// "Göster"de vurgulanan hareket: o aydaki en yeni kayıt.
    let transactionID: UUID
    /// Kayıttaki bütün hareketler ("Geri al" notu siler).
    let ids: Set<UUID>

    /// "Ağustos ayına 3 hareket eklendi"; başka yıldaysa "Kasım 2025 ayına…".
    var message: String {
        String(localized: .txListSavedElsewhere(count: count, month: TxFilterOptions.monthTitle(month)))
    }
}

/// Hareketler listesi filtresi.
struct TransactionFilter: Hashable {
    enum Kind: String, CaseIterable, Hashable { case all, expense, income }
    var kind: Kind = .all
    var month: Date = AppClock.startOfMonth(AppClock.today)
    var accountIDs: Set<UUID> = []
    var categories: Set<Category> = []
    var sources: Set<TransactionSource> = []
    var onlyNeedsReview = false

    var isDefault: Bool {
        kind == .all && accountIDs.isEmpty && categories.isEmpty && sources.isEmpty && !onlyNeedsReview
            && month == AppClock.startOfMonth(AppClock.today)
    }

    var activeCount: Int {
        (accountIDs.isEmpty ? 0 : 1) + (categories.isEmpty ? 0 : 1) + (sources.isEmpty ? 0 : 1) + (onlyNeedsReview ? 1 : 0)
    }

    func matches(_ tx: Transaction) -> Bool {
        switch kind {
        case .all: break
        case .expense: if tx.kind != .expense { return false }
        case .income: if tx.kind != .income { return false }
        }
        let start = AppClock.startOfMonth(month)
        if tx.date < start || tx.date >= AppClock.addMonths(1, to: start) { return false }
        if !accountIDs.isEmpty {
            let hit = (tx.accountID.map { accountIDs.contains($0) } ?? false) || (tx.toAccountID.map { accountIDs.contains($0) } ?? false)
            if !hit { return false }
        }
        if !categories.isEmpty && !categories.contains(tx.category) { return false }
        if !sources.isEmpty && !sources.contains(tx.source) { return false }
        if onlyNeedsReview && !tx.needsReview { return false }
        return true
    }
}
