import Foundation

/// Mağaza ve web sitesi ekran görüntüleri için örnek sohbet (yalnızca DEBUG; sürüm derlemesinde hiçbir şey yapmaz).
///
/// `-ybDemoChat <spec/demo-chat.<pazar>.json yolu>` verilirse asistan, sunucudaki Claude'un yerine bu dosyanın
/// turlarını oynatır: motor gerçek sohbet motorudur (`RemoteAssistantEngine`), yalnızca ağ yerine dosyadan beslenir.
/// Böylece balonlar, akan metin, araç kartları (`AsstToolCards`) ve "Bildir" gerçek kullanıcının gördüğü gibidir.
/// `-ybDemoChatPlay 1,2` hangi turların kullanıcı mesajının sırayla gönderileceğini seçer (1'den; varsayılan hepsi).
/// Yapay zeka onayı yalnızca bellekte verilir (örnek sohbet sunucuya gitmez). Kullanım: ios/scripts/appstore-shots.sh.
enum DemoChat {
    /// Asistan modelinin motoru: dosya verildiyse örnek sohbeti oynatan motor, yoksa nil (varsayılan motor).
    static func engine() -> (any AssistantEngine)? {
        #if DEBUG
        guard let script else { return nil }
        return RemoteAssistantEngine(transport: { request in script.stream(for: request) })
        #else
        return nil
        #endif
    }

    #if DEBUG
    /// Seçilen turların kullanıcı mesajlarını gönderir; her tur bitince sıradakine geçer.
    static func play(_ model: AssistantModel, store: AppStore) async {
        guard let script else { return }
        model.consent = .inMemory(true)
        let raw = UserDefaults.standard.string(forKey: "ybDemoChatPlay")
        let picked = raw.map { $0.split(separator: ",").compactMap { Int($0.trimmingCharacters(in: .whitespaces)) } }
        let turns = (picked ?? Array(1...script.turns.count)).filter { script.turns.indices.contains($0 - 1) }
        // -ybOpen sekmeyi açsın, asistan ekranı yerleşsin.
        try? await Task.sleep(for: .seconds(1.2))
        for number in turns {
            guard model.send(script.turns[number - 1].user, store: store) else { return }
            let deadline = Date.now.addingTimeInterval(15)
            while model.isResponding, Date.now < deadline {
                try? await Task.sleep(for: .milliseconds(100))
            }
        }
    }

    private static let script: Script? = {
        guard let path = UserDefaults.standard.string(forKey: "ybDemoChat"), !path.isEmpty else { return nil }
        do {
            let file = try JSONDecoder().decode(File.self, from: Data(contentsOf: URL(fileURLWithPath: path)))
            return Script(turns: file.turns)
        } catch {
            print("DemoChat: \(path) okunamadı: \(error)")
            return nil
        }
    }()

    nonisolated private struct File: Decodable {
        let turns: [Turn]
    }

    nonisolated struct Turn: Decodable {
        let user: String
        let assistant: String
        let tool: Tool?
    }

    nonisolated struct Tool: Decodable {
        let name: String
        let input: JSONValue
    }

    /// Sunucunun akışını taklit eder: kısa "yazıyor", kelime kelime metin, araç olayı, `done`.
    final class Script {
        let turns: [Turn]
        private var next = 0

        init(turns: [Turn]) { self.turns = turns }

        func stream(for request: ChatRequest) -> AsyncThrowingStream<ChatEvent, any Error> {
            let (stream, continuation) = AsyncThrowingStream.makeStream(of: ChatEvent.self)
            let text = request.message?.text.trimmingCharacters(in: .whitespacesAndNewlines)
            // Kart olayları (onay, vazgeç) yalnızca kaydedilir; mesajı olmayan istek model çağırmaz.
            guard let text else {
                continuation.yield(.done(ChatDone(messageId: "demo-event", stopReason: .recorded, conversationId: "demo")))
                continuation.finish()
                return stream
            }
            let index = turns.firstIndex { $0.user == text } ?? next
            next = index + 1
            guard turns.indices.contains(index) else {
                continuation.yield(.done(ChatDone(messageId: "demo-end", stopReason: .endTurn, conversationId: "demo")))
                continuation.finish()
                return stream
            }
            let turn = turns[index]
            let task = Task { @MainActor in
                try? await Task.sleep(for: .milliseconds(700))
                var words = turn.assistant.split(separator: " ", omittingEmptySubsequences: false).map(String.init)
                var first = true
                while !words.isEmpty, !Task.isCancelled {
                    let chunk = words.prefix(3).joined(separator: " ")
                    words.removeFirst(min(3, words.count))
                    continuation.yield(.text(delta: (first ? "" : " ") + chunk))
                    first = false
                    try? await Task.sleep(for: .milliseconds(35))
                }
                if let tool = turn.tool {
                    continuation.yield(.tool(ChatToolCall(id: "demo-tool-\(index + 1)", name: tool.name, input: tool.input)))
                }
                continuation.yield(.done(ChatDone(messageId: "demo-\(index + 1)", stopReason: .endTurn, conversationId: "demo")))
                continuation.finish()
            }
            continuation.onTermination = { _ in task.cancel() }
            return stream
        }
    }
    #endif
}
