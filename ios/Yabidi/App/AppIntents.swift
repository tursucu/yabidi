import AppIntents
import Observation

/// Siri ve Kısayollar'dan gelen isteği uygulamaya taşır (uygulama açılınca Hareket ekle sheet'i dolu gelir).
@Observable
final class IntentBridge {
    static let shared = IntentBridge()
    var pendingDraft: TransactionDraft?
}

/// "Add an expense in yabidi" ("yabidi’ye harcama ekle"): tutar ve açıklamayı alır, kaydetmeden önce onay için
/// uygulamada Hareket ekle ekranını açar. App Intents metinleri derlemede okunduğu için anahtar ve İngilizce varsayılan
/// burada yazılıdır (Localizable.xcstrings'teki intent.addExpense.* kayıtları); Siri ifadeleri AppShortcuts.xcstrings'te.
struct AddExpenseIntent: AppIntent {
    static let title = LocalizedStringResource("intent.addExpense.title", defaultValue: "Add expense")
    static let description = IntentDescription(LocalizedStringResource(
        "intent.addExpense.description", defaultValue: "Adds an expense to yabidi and asks you to confirm before saving."))
    static let openAppWhenRun = true

    @Parameter(title: LocalizedStringResource("intent.addExpense.amountParam", defaultValue: "Amount"))
    var amount: Double

    /// Boşsa harcamanın başlığı arayüzün dilinde "Expense" ("Harcama") olur.
    @Parameter(title: LocalizedStringResource("intent.addExpense.descriptionParam", defaultValue: "Description"))
    var title: String?

    @MainActor
    func perform() async throws -> some IntentResult {
        IntentBridge.shared.pendingDraft = TransactionDraft(
            title: title ?? String(localized: .intentAddExpenseDescriptionDefault),
            amount: Decimal(amount).rounded(2),
            kind: .expense,
            date: AppClock.now
        )
        return .result()
    }
}

struct YabidiShortcuts: AppShortcutsProvider {
    static var appShortcuts: [AppShortcut] {
        AppShortcut(
            intent: AddExpenseIntent(),
            phrases: [
                "Add an expense in \(.applicationName)",
                "Log an expense with \(.applicationName)",
            ],
            shortTitle: LocalizedStringResource("intent.addExpense.title", defaultValue: "Add expense"),
            systemImageName: "plus.circle"
        )
    }
}
