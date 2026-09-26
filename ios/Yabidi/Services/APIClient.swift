import Foundation
import os

/// Yetkili API çağrıları: Bearer token, 401'de token'ı yenileyip bir kez tekrar, GraphQL ve v0 sarmalayıcıları.
/// Tutarlar ondalık metin olarak gider ve gelir; `DecimalString` ya da `APIDecimal.parse` ile `Decimal` olur.
nonisolated final class APIClient: Sendable {
    @MainActor static let shared = APIClient(auth: .shared)

    let auth: AuthService
    let transport: HTTPTransport

    private static let log = Logger(subsystem: "com.yabidi.app", category: "api")

    init(auth: AuthService, transport: HTTPTransport = HTTPTransport()) {
        self.auth = auth
        self.transport = transport
    }

    /// Yetkili istek; 401 gelirse token'ı yenileyip bir kez tekrar dener. 2xx dışı yanıt `APIError.server` olur.
    func send(_ path: String, method: String = "POST", json body: Data? = nil) async throws -> Data {
        let token = try await auth.refreshIfNeeded()
        var (data, response) = try await transport.data(for: transport.request(path, method: method, json: body, bearer: token))
        if response.statusCode == 401 {
            let fresh = try await auth.accessTokenAfterUnauthorized(token)
            (data, response) = try await transport.data(for: transport.request(path, method: method, json: body, bearer: fresh))
        }
        guard (200..<300).contains(response.statusCode) else {
            throw HTTPTransport.serverError(status: response.statusCode, body: data)
        }
        return data
    }

    /// `POST /graphql`. İlk GraphQL hatası `APIError.server(code: extensions.code, status: 200)` olarak fırlatılır.
    func graphQL<T: Decodable>(query: String, variables: [String: JSONValue] = [:], as type: T.Type = T.self) async throws -> T {
        let body: Data
        do {
            body = try JSONEncoder().encode(GraphQLRequest(query: query, variables: variables.isEmpty ? nil : variables))
        } catch {
            throw APIError.invalidResponse
        }
        let data = try await send("graphql", json: body)
        let envelope: GraphQLResponse<T>
        do {
            envelope = try JSONDecoder().decode(GraphQLResponse<T>.self, from: data)
        } catch {
            // Sözleşme uyuşmazlığı: hangi alanın çözülemediği geliştirmede görünsün.
            Self.log.error("GraphQL yanıtı çözülemedi (\(String(describing: T.self), privacy: .public)): \(String(describing: error))")
            throw APIError.invalidResponse
        }
        if let error = envelope.errors?.first {
            let code = error.extensions?.code ?? "GRAPHQL"
            Self.log.error("GraphQL hatası \(code, privacy: .public): \(error.message)")
            throw APIError.server(code: code, status: 200)
        }
        guard let result = envelope.data else { throw APIError.invalidResponse }
        return result
    }

    // MARK: - v0 GraphQL

    /// Oturumdaki kullanıcı. Telefon doğrulanmamışsa finans ve sohbet PHONE_VERIFICATION_REQUIRED döner; `me` serbesttir.
    func me() async throws -> UserProfile {
        try await graphQL(query: "query Me { me { id displayName email emailVerified phone phoneVerified provider createdAt } }",
                          as: MeData.self).me
    }

    /// Asistanın hatırladığı kısa bilgiler (en çok 15).
    func memory() async throws -> [MemoryItem] {
        try await graphQL(query: "query Memory { memory { id text createdAt } }", as: MemoryData.self).memory
    }

    /// Tek bilgiyi siler; aynı bilgi yeniden çıkarılmaz. Bulunamazsa false.
    @discardableResult
    func deleteMemoryItem(id: String) async throws -> Bool {
        try await graphQL(query: "mutation DeleteMemoryItem($id: ID!) { deleteMemoryItem(id: $id) }",
                          variables: ["id": .string(id)], as: DeleteMemoryItemData.self).deleteMemoryItem
    }

    /// Tüm hafızayı siler; silinen bilgi sayısı.
    @discardableResult
    func deleteAllMemory() async throws -> Int {
        try await graphQL(query: "mutation DeleteAllMemory { deleteAllMemory }", as: DeleteAllMemoryData.self).deleteAllMemory
    }

    /// Tüm sohbetleri ve mesajları siler; silinen sohbet sayısı.
    @discardableResult
    func deleteChatHistory() async throws -> Int {
        try await graphQL(query: "mutation DeleteChatHistory { deleteChatHistory }", as: DeleteChatHistoryData.self).deleteChatHistory
    }
}

// MARK: - GraphQL modelleri

/// `User` (GraphQL). `createdAt` RFC 3339 metninden okunur.
nonisolated struct UserProfile: Decodable, Sendable, Equatable {
    let id: String
    let displayName: String?
    let email: String?
    /// E-postayla girişte true; Apple ve Google'da kimlik token'ındaki `email_verified`.
    let emailVerified: Bool
    /// SMS koduyla doğrulanmış numara (E.164); doğrulanmadıysa nil.
    let phone: String?
    /// Dev token kullanıcısı doğrulanmış sayılır (numarası nil olsa da).
    let phoneVerified: Bool
    let provider: AuthProvider
    let createdAt: Date?

    enum CodingKeys: String, CodingKey { case id, displayName, email, emailVerified, phone, phoneVerified, provider, createdAt }

    init(from decoder: any Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        id = try c.decode(String.self, forKey: .id)
        displayName = try c.decodeIfPresent(String.self, forKey: .displayName)
        email = try c.decodeIfPresent(String.self, forKey: .email)
        emailVerified = try c.decode(Bool.self, forKey: .emailVerified)
        phone = try c.decodeIfPresent(String.self, forKey: .phone)
        phoneVerified = try c.decode(Bool.self, forKey: .phoneVerified)
        provider = try c.decode(AuthProvider.self, forKey: .provider)
        createdAt = try c.decodeIfPresent(String.self, forKey: .createdAt).flatMap(APIDate.timestamp)
    }
}

/// `MemoryItem` (GraphQL).
nonisolated struct MemoryItem: Decodable, Sendable, Equatable, Identifiable {
    let id: String
    let text: String
    let createdAt: Date?

    enum CodingKeys: String, CodingKey { case id, text, createdAt }

    init(from decoder: any Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        id = try c.decode(String.self, forKey: .id)
        text = try c.decode(String.self, forKey: .text)
        createdAt = try c.decodeIfPresent(String.self, forKey: .createdAt).flatMap(APIDate.timestamp)
    }
}

nonisolated private struct GraphQLRequest: Encodable {
    let query: String
    let variables: [String: JSONValue]?
}

nonisolated private struct GraphQLResponse<T: Decodable>: Decodable {
    struct ErrorItem: Decodable {
        struct Extensions: Decodable { let code: String? }
        let message: String
        let extensions: Extensions?
    }

    let data: T?
    let errors: [ErrorItem]?
}

nonisolated private struct MeData: Decodable { let me: UserProfile }
nonisolated private struct MemoryData: Decodable { let memory: [MemoryItem] }
nonisolated private struct DeleteMemoryItemData: Decodable { let deleteMemoryItem: Bool }
nonisolated private struct DeleteAllMemoryData: Decodable { let deleteAllMemory: Int }
nonisolated private struct DeleteChatHistoryData: Decodable { let deleteChatHistory: Int }
