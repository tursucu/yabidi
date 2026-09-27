import Foundation
import Testing
@testable import Yabidi

// Uygulama içinde koşan birim testlerinin ortak sahteleri. Ağ, mikrofon ve hoparlör kullanılmaz.

/// `POST /v1/chat`'in sahtesi: her istek sıradaki betiği oynatır; gelen istekler saklanır.
@MainActor
final class FakeChatServer {
    enum Step {
        case event(ChatEvent)
        case fail(any Error)
        case pause(Duration)
    }

    var scripts: [[Step]] = []
    private(set) var requests: [ChatRequest] = []

    func transport(_ request: ChatRequest) -> AsyncThrowingStream<ChatEvent, any Error> {
        requests.append(request)
        let script = scripts.isEmpty ? [Step.event(.line(#"{"v":1,"type":"done","messageId":"r","stopReason":"recorded","conversationId":"c1"}"#))]
                                     : scripts.removeFirst()
        return AsyncThrowingStream { continuation in
            let task = Task {
                for step in script {
                    switch step {
                    case .event(let event): continuation.yield(event)
                    case .fail(let error):
                        continuation.finish(throwing: error)
                        return
                    case .pause(let duration): try? await Task.sleep(for: duration)
                    }
                }
                continuation.finish()
            }
            continuation.onTermination = { _ in task.cancel() }
        }
    }

    func engine() -> RemoteAssistantEngine {
        RemoteAssistantEngine(transport: { [unowned self] in self.transport($0) }, locale: { "tr-TR" })
    }
}

extension ChatEvent {
    /// Sunucunun gönderdiği NDJSON satırından olay (çözücüyü de dener).
    static func line(_ json: String) -> ChatEvent {
        do {
            return try JSONDecoder().decode(ChatEvent.self, from: Data(json.utf8))
        } catch {
            Issue.record("olay çözülemedi: \(json)")
            return .unknown(type: "bozuk")
        }
    }
}

/// İşlemleri kaydeden ve görünümü aynen döndüren sunucu sahtesi.
@MainActor
final class FakeBackend: FinanceBackend {
    var view: FinanceView
    private(set) var operations: [FinanceOperation] = []

    init(view: FinanceView) { self.view = view }

    func perform(_ operation: FinanceOperation) async throws -> FinanceView {
        operations.append(operation)
        return view
    }

    func debtPlan(_ request: DebtPlanRequest) async throws -> DebtPlan { throw FinanceOperationError.unavailable }
    func preview(_ request: FinancePreviewRequest) async throws -> FinancePreview { throw FinanceOperationError.unavailable }
}

/// Okunanları kaydeden okuyucu; her metni `duration` sonra bitirir (`nil`: `stop()` gelene kadar okur).
@MainActor
/// Sunucudaki yapay zeka onayının sahtesi (`/v1/me/ai-consent`).
final class FakeConsentService: AIConsentServicing {
    var granted = false
    var fail = false
    private(set) var grants: [String] = []
    private(set) var withdrawals = 0

    func status() async throws -> AIConsentStatus {
        AIConsentStatus(granted: granted, version: granted ? AIConsent.version : nil, grantedAt: nil,
                        currentVersion: AIConsent.version)
    }

    func grant(version: String) async throws -> AIConsentStatus {
        if fail { throw APIError.network(.notConnectedToInternet) }
        grants.append(version)
        granted = true
        return try await status()
    }

    func withdraw() async throws -> AIConsentStatus {
        withdrawals += 1
        granted = false
        return try await status()
    }
}

final class FakeSpeaker: SpeechSpeaking {
    private(set) var spoken: [String] = []
    private(set) var stopCount = 0
    private var pending = 0
    var duration: Duration? = .milliseconds(15)
    var onIdle: (() -> Void)?
    /// Dilde yalnızca temel ses var gibi davranır (ses ipucu).
    var onlyDefaultVoice = false

    var isSpeaking: Bool { pending > 0 }

    func hasOnlyDefaultVoice(for locale: Locale) -> Bool { onlyDefaultVoice }

    func enqueue(_ text: String) {
        spoken.append(text)
        pending += 1
        guard let duration else { return }
        Task {
            try? await Task.sleep(for: duration)
            self.finishOne()
        }
    }

    func stop() {
        stopCount += 1
        guard pending > 0 else { return }
        pending = 0
        onIdle?()
    }

    private func finishOne() {
        guard pending > 0 else { return }
        pending -= 1
        if pending == 0 { onIdle?() }
    }
}

extension LocalAssistantEngine {
    /// "Yazıyor" beklemesi olmadan cevap veren yerel motor.
    static func instant() -> LocalAssistantEngine {
        let engine = LocalAssistantEngine()
        engine.typingDelay = { 0 }
        return engine
    }
}

/// Koşul sağlanana kadar (en çok `timeout`) bekler.
@MainActor
func waitUntil(timeout: Duration = .seconds(3), _ condition: () -> Bool) async -> Bool {
    let clock = ContinuousClock()
    let deadline = clock.now.advanced(by: timeout)
    while !condition() {
        if clock.now >= deadline { return false }
        try? await Task.sleep(for: .milliseconds(10))
    }
    return true
}

extension AssistantModel {
    /// Sohbetteki asistan metin balonları.
    var assistantTexts: [String] {
        messages.compactMap { message in
            if case .text(let text) = message.body { text } else { nil }
        }
    }

    /// Sohbetteki kartlar (kimliğiyle).
    var cards: [(id: UUID, card: AsstCard)] {
        messages.compactMap { message in
            if case .card(let card) = message.body { (message.id, card) } else { nil }
        }
    }

    var userTexts: [String] {
        messages.compactMap { message in
            if case .userText(let text) = message.body { text } else { nil }
        }
    }
}
