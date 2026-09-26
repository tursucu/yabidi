import AppIntents
import Observation

/// Siri ve Kısayollar'dan gelen isteği uygulamaya taşır (uygulama açılınca Hareket ekle sheet'i dolu gelir).
@Observable
final class IntentBridge {
    static let shared = IntentBridge()
    var pendingDraft: TransactionDraft?
}

/// "yabidi’ye harcama ekle": tutar ve açıklamayı alır, kaydetmeden önce onay için uygulamada Hareket ekle ekranını açar.
struct AddExpenseIntent: AppIntent {
    static let title: LocalizedStringResource = "Harcama ekle"
    static let description = IntentDescription("yabidi’ye harcama ekler. Kaydetmeden önce onayını ister.")
    static let openAppWhenRun = true

    @Parameter(title: "Tutar")
    var amount: Double

    @Parameter(title: "Açıklama", default: "Harcama")
    var title: String

    @MainActor
    func perform() async throws -> some IntentResult {
        IntentBridge.shared.pendingDraft = TransactionDraft(
            title: title,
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
                "\(.applicationName)’ye harcama ekle",
                "\(.applicationName) ile harcama kaydet",
            ],
            shortTitle: "Harcama ekle",
            systemImageName: "plus.circle"
        )
    }
}
