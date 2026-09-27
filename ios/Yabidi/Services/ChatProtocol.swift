import Foundation

// `POST /v1/chat` sözleşmesi (api/internal/chat/protocol.go, api/README.md › Sohbet protokolü).
// İstek JSON'dur; cevap application/x-ndjson: her satır bir olay, hepsinde "v":1. Akış `done` ya da `error` ile biter.

nonisolated enum ChatProtocol {
    static let version = 1
}

// MARK: - İstek

/// `POST /v1/chat` gövdesi. `message`, `toolResults`, `events` alanlarından en az biri gerekir. Finans özetini sunucu
/// kayıtlı veriden kurar; istemci rakam göndermez (docs/decisions/server-calculations.md).
nonisolated struct ChatRequest: Codable, Sendable, Equatable {
    var v: Int
    var appVersion: String
    /// Yoksa yeni sohbet açılır; kimlik `done` olayında gelir.
    var conversationId: String?
    var message: ChatMessageIn?
    var toolResults: [ChatToolResult]?
    var events: [ChatAppEvent]?
    /// Cihazın dili (BCP 47: "tr-TR", "en-US", "fr-CA"). Sunucu "tr" ile Türkçe, diğer dillerde İngilizce istemle
    /// kullanıcının dilinde konuşur; hata ve kota metinleri de bu dilde gelir. Yoksa sunucu en-US sayar.
    var locale: String
    /// İstemcinin çizebildiği araçlar; boşsa hepsi. `show_support_resources` her zaman açıktır.
    var tools: [String]
    /// Kurulumdaki örnek mesaj (ilk çalıştırma çipi): kullanıcı başına bir kez ücretsiz kotadan düşmez.
    var intro: Bool?

    /// `attachments`: fiş ya da ekstrenin telefonda okunmuş, maskelenmiş metni (`DocumentReader`); varsa `message` boş
    /// olabilir ve mesaj yine gönderilir.
    init(conversationId: String? = nil, message: String? = nil, attachments: [ChatAttachment] = [],
         toolResults: [ChatToolResult]? = nil, events: [ChatAppEvent]? = nil, locale: String = AsstLanguage.chatLocale,
         tools: [String] = ChatToolName.allCases.map(\.rawValue), appVersion: String = APIConfig.current.appVersion) {
        self.v = ChatProtocol.version
        self.appVersion = appVersion
        self.conversationId = conversationId
        if message != nil || !attachments.isEmpty {
            self.message = ChatMessageIn(text: message ?? "", attachments: attachments.isEmpty ? nil : attachments)
        }
        self.toolResults = toolResults
        self.events = events
        self.locale = locale
        self.tools = tools
    }
}

nonisolated struct ChatMessageIn: Codable, Sendable, Equatable {
    var text: String
    /// Ekler (en çok 3). Görsel ya da dosya gitmez; yalnızca telefonda okunup maskelenmiş metin.
    var attachments: [ChatAttachment]?

    init(text: String, attachments: [ChatAttachment]? = nil) {
        self.text = text
        self.attachments = attachments
    }
}

/// Mesaja eklenen belge: fiş, ekstre ya da başka bir belgenin telefonda okunmuş ve maskelenmiş metni
/// (api/README.md › Sohbet protokolü › Ekler). Sunucu en çok 10 sayfa ve 30.000 karakter kabul eder (`DocumentLimits`).
nonisolated struct ChatAttachment: Codable, Sendable, Equatable {
    enum Kind: String, Codable, Sendable {
        case document
    }

    /// Belgenin nereden geldiği.
    enum Source: String, Codable, Sendable {
        /// Kamerayla çekildi.
        case camera
        /// Galeriden seçildi.
        case photo
        /// Dosyalar'dan seçildi (PDF ya da görsel).
        case file
    }

    var kind: Kind
    var source: Source
    /// Okunan sayfa sayısı (fotoğrafta 1).
    var pages: Int
    /// Maskelenmiş metin.
    var text: String

    init(kind: Kind = .document, source: Source, pages: Int, text: String) {
        self.kind = kind
        self.source = source
        self.pages = pages
        self.text = text
    }
}

/// Veri aracının (`tool_request`) istemcide hesaplanan sonucu.
nonisolated struct ChatToolResult: Codable, Sendable, Equatable {
    var toolUseId: String
    var content: JSONValue
    var isError: Bool?

    init(toolUseId: String, content: JSONValue, isError: Bool = false) {
        self.toolUseId = toolUseId
        self.content = content
        self.isError = isError ? true : nil
    }
}

/// Kullanıcının kartla yaptığı işlem. Yalnızca olay gönderilirse model çağrılmaz (`done.stopReason = recorded`).
nonisolated struct ChatAppEvent: Codable, Sendable, Equatable {
    enum Kind: String, Codable, Sendable {
        case cardConfirmed = "card_confirmed"
        case cardCancelled = "card_cancelled"
        case undo
    }

    var type: Kind
    var toolUseId: String?
    /// Ör. `{"savedCount": 2}`.
    var detail: JSONValue?
}

/// Sunucunun tanıdığı araçlar (api/internal/chat/tools.go). Bilinmeyen araç olayları yok sayılmalı.
nonisolated enum ChatToolName: String, CaseIterable, Sendable {
    // Öneri kartları: kullanıcı onaylamadan hiçbir şey yazılmaz.
    case proposeTransactions = "propose_transactions"
    case proposeBudget = "propose_budget"
    case goalDeposit = "goal_deposit"
    case debtPayment = "debt_payment"
    case proposeAccountUpdate = "propose_account_update"
    // Kart, çip ya da ekran.
    case showSummary = "show_summary"
    case showBudget = "show_budget"
    case showDebts = "show_debts"
    case showGoals = "show_goals"
    case showPortfolio = "show_portfolio"
    case suggestChips = "suggest_chips"
    case openScreen = "open_screen"
    case limit
    case showSupportResources = "show_support_resources"
    // Veri araçları: akış `tool_request` ile durur, sonuç `toolResults` ile gider.
    case queryTransactions = "query_transactions"
    case simulateDebtExtra = "simulate_debt_extra"

    var isDataTool: Bool { self == .queryTransactions || self == .simulateDebtExtra }
}

// MARK: - Olaylar

/// NDJSON akışındaki tek olay.
nonisolated enum ChatEvent: Decodable, Sendable, Equatable {
    /// Metin parçası. Tutarlar `AsstText.money` belirtecindedir (`⟪1748.46|n|1⟫`); yeni blok "\n\n" ile başlar.
    case text(delta: String)
    /// Arayüz aracı (kart, çip, ekran); model beklemez.
    case tool(ChatToolCall)
    /// Veri aracı: istemci hesaplar, sonucu yeni istekte `toolResults` ile yollar.
    case toolRequest(ChatToolCall)
    /// Hafıza güncellendi (GraphQL `memory` yeniden okunabilir).
    case memory(updated: Bool)
    case usage(ChatUsage)
    /// Bağlantı canlı (10 sn sessizlikte).
    case ping
    case done(ChatDone)
    /// Tur kaydedilmedi.
    case error(ChatStreamError)
    /// Bu sürümün tanımadığı olay (ileri uyumluluk); yok sayılabilir.
    case unknown(type: String)

    /// `done` ya da `error`: akış biter.
    var isTerminal: Bool {
        switch self {
        case .done, .error: true
        default: false
        }
    }

    private enum CodingKeys: String, CodingKey {
        case type, delta, updated
    }

    init(from decoder: any Decoder) throws {
        let container = try decoder.container(keyedBy: CodingKeys.self)
        let type = try container.decode(String.self, forKey: .type)
        switch type {
        case "text": self = .text(delta: try container.decode(String.self, forKey: .delta))
        case "tool": self = .tool(try ChatToolCall(from: decoder))
        case "tool_request": self = .toolRequest(try ChatToolCall(from: decoder))
        case "memory": self = .memory(updated: try container.decodeIfPresent(Bool.self, forKey: .updated) ?? true)
        case "usage": self = .usage(try ChatUsage(from: decoder))
        case "ping": self = .ping
        case "done": self = .done(try ChatDone(from: decoder))
        case "error": self = .error(try ChatStreamError(from: decoder))
        default: self = .unknown(type: type)
        }
    }
}

/// `tool` ve `tool_request` olaylarının gövdesi. `input` kanonik JSON'dur; tutarlar ondalık metin ("85.00").
nonisolated struct ChatToolCall: Decodable, Sendable, Equatable {
    let id: String
    /// Araç adı; bilinenler `ChatToolName`.
    let name: String
    let input: JSONValue

    var tool: ChatToolName? { ChatToolName(rawValue: name) }

    private enum CodingKeys: String, CodingKey { case id, name, input }

    init(id: String, name: String, input: JSONValue) {
        self.id = id
        self.name = name
        self.input = input
    }

    init(from decoder: any Decoder) throws {
        let container = try decoder.container(keyedBy: CodingKeys.self)
        id = try container.decode(String.self, forKey: .id)
        name = try container.decode(String.self, forKey: .name)
        input = try container.decodeIfPresent(JSONValue.self, forKey: .input) ?? .object([:])
    }
}

/// Bu isteğin token toplamı.
nonisolated struct ChatUsage: Decodable, Sendable, Equatable {
    let input: Int
    let output: Int
    let cacheRead: Int
    let cacheWrite: Int
}

nonisolated struct ChatDone: Decodable, Sendable, Equatable {
    let messageId: String
    let stopReason: ChatStopReason
    let conversationId: String
}

/// `done.stopReason`. Bilinmeyen değer `other` olur.
nonisolated enum ChatStopReason: Decodable, Sendable, Equatable {
    case endTurn, toolRequest, maxTokens, refusal, maxSteps
    /// Yalnızca olay kaydedildi, model çağrılmadı.
    case recorded
    case other(String)

    init(from decoder: any Decoder) throws {
        let raw = try decoder.singleValueContainer().decode(String.self)
        self = switch raw {
        case "end_turn": .endTurn
        case "tool_request": .toolRequest
        case "max_tokens": .maxTokens
        case "refusal": .refusal
        case "max_steps": .maxSteps
        case "recorded": .recorded
        default: .other(raw)
        }
    }
}

/// 402 `ai_quota_exceeded`: ücretsiz planın aylık mesaj sınırı doldu; akış başlamadı, mesaj sayılmadı. `message`
/// sunucunun kullanıcı metnidir ("Bu ayki 10 ücretsiz mesaj hakkın doldu. Hakların 1 Eki’de yenilenir."). İstemci
/// yeniden denemez; kota bandını ve ödeme ekranını gösterir.
nonisolated struct ChatQuotaExceeded: Error, Equatable, Sendable {
    var message: String
    var limit: Int?
    var used: Int?
    /// Kullanıcının saat dilimindeki gelecek ayın başı.
    var resetsAt: Date?

    init(message: String = "", limit: Int? = nil, used: Int? = nil, resetsAt: Date? = nil) {
        self.message = message
        self.limit = limit
        self.used = used
        self.resetsAt = resetsAt
    }

    private struct Envelope: Decodable {
        struct Body: Decodable {
            let code: String
            let message: String?
            let limit: Int?
            let used: Int?
            let resetsAt: String?
        }
        let error: Body
    }

    /// `{"error":{"code":"ai_quota_exceeded","message":…,"limit":10,"used":10,"resetsAt":"…"}}`; başka kodda nil.
    init?(body: Data) {
        guard let envelope = try? JSONDecoder().decode(Envelope.self, from: body),
              envelope.error.code == "ai_quota_exceeded" else { return nil }
        self.init(message: envelope.error.message ?? "", limit: envelope.error.limit, used: envelope.error.used,
                  resetsAt: envelope.error.resetsAt.flatMap(APIDate.timestamp))
    }
}

/// `error` olayı. Kodlar: `ai_unavailable`, `ai_rate_limited`, `ai_overloaded`, `ai_error`, `timeout`, `internal`.
/// `message` sunucunun isteğin diline göre yazdığı kullanıcı metnidir.
nonisolated struct ChatStreamError: Decodable, Sendable, Equatable, LocalizedError {
    let code: String
    let message: String

    var errorDescription: String? {
        if !message.isEmpty { return message }
        return switch code {
        case "ai_unavailable": String(localized: .errorAssistantUnavailable)
        case "ai_rate_limited", "ai_overloaded": String(localized: .errorAssistantBusy)
        case "timeout": String(localized: .errorAssistantTimedOut)
        default: String(localized: .errorAssistantFailed)
        }
    }

    private enum CodingKeys: String, CodingKey { case code, message }

    init(from decoder: any Decoder) throws {
        let container = try decoder.container(keyedBy: CodingKeys.self)
        code = try container.decode(String.self, forKey: .code)
        message = try container.decodeIfPresent(String.self, forKey: .message) ?? ""
    }
}
