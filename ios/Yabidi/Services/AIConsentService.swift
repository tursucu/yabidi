import Foundation

/// Yapay zeka veri paylaşımı onayı (App Store 5.1.2(i); docs/decisions/launch-v1.md §9). Onay sunucuda tutulur ve
/// sunucuda uygulanır: `GET/POST/DELETE /v1/me/ai-consent` (api/README.md › Yapay zeka onayı). Onay yoksa sohbet 403
/// `ai_consent_required` döner; uygulama onay sayfasını yeniden gösterir.
nonisolated struct AIConsentStatus: Decodable, Sendable, Equatable {
    var granted: Bool
    /// Kabul edilen onay metninin sürümü (onay yoksa nil).
    var version: String?
    /// RFC 3339 zaman (sunucu metni; yalnızca gösterilir).
    var grantedAt: String?
    /// Sunucunun beklediği güncel sürüm.
    var currentVersion: String
}

/// Onayın sunucu tarafı (testlerde sahte).
@MainActor protocol AIConsentServicing: AnyObject {
    func status() async throws -> AIConsentStatus
    @discardableResult func grant(version: String) async throws -> AIConsentStatus
    @discardableResult func withdraw() async throws -> AIConsentStatus
}

@MainActor final class AIConsentService: AIConsentServicing {
    static let shared = AIConsentService(client: .shared)

    private let client: ChatStreamClient

    init(client: ChatStreamClient) {
        self.client = client
    }

    func status() async throws -> AIConsentStatus {
        try await client.aiConsent(method: "GET", body: nil)
    }

    @discardableResult
    func grant(version: String) async throws -> AIConsentStatus {
        let body = try JSONEncoder().encode(["version": version])
        return try await client.aiConsent(method: "POST", body: body)
    }

    @discardableResult
    func withdraw() async throws -> AIConsentStatus {
        try await client.aiConsent(method: "DELETE", body: nil)
    }
}

nonisolated extension ChatStreamClient {
    /// `/v1/me/ai-consent`. 401'de token yenilenip bir kez tekrar denenir; 2xx dışı yanıt `APIError.server` olur.
    func aiConsent(method: String, body: Data?) async throws -> AIConsentStatus {
        var token = try await auth.refreshIfNeeded()
        var (data, response) = try await transport.data(for: transport.request("v1/me/ai-consent", method: method, json: body,
                                                                               bearer: token))
        if response.statusCode == 401 {
            token = try await auth.accessTokenAfterUnauthorized(token)
            (data, response) = try await transport.data(for: transport.request("v1/me/ai-consent", method: method, json: body,
                                                                               bearer: token))
        }
        guard (200..<300).contains(response.statusCode) else {
            throw HTTPTransport.serverError(status: response.statusCode, body: data)
        }
        do {
            return try JSONDecoder().decode(AIConsentStatus.self, from: data)
        } catch {
            throw APIError.invalidResponse
        }
    }
}
