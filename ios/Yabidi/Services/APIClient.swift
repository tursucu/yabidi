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
        let (data, response) = try await exchange(path, method: method, body: body,
                                                  contentType: body == nil ? nil : "application/json", accept: "application/json")
        guard (200..<300).contains(response.statusCode) else {
            throw HTTPTransport.serverError(status: response.statusCode, body: data)
        }
        return data
    }

    /// Yetkili istek, yanıtın durumu denetlenmeden: 401'de token yenilenip bir kez tekrar denenir. Durumu ve hata gövdesini
    /// çağıran yorumlar (fotoğraf 404'ü, kod uçlarının `Retry-After`'ı).
    func exchange(_ path: String, method: String, body: Data? = nil, contentType: String? = nil,
                  accept: String) async throws -> (Data, HTTPURLResponse) {
        let token = try await auth.refreshIfNeeded()
        var result = try await transport.data(for: transport.request(path, method: method, body: body, contentType: contentType,
                                                                     bearer: token, accept: accept))
        if result.1.statusCode == 401 {
            let fresh = try await auth.accessTokenAfterUnauthorized(token)
            result = try await transport.data(for: transport.request(path, method: method, body: body, contentType: contentType,
                                                                     bearer: fresh, accept: accept))
        }
        return result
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
            throw Self.graphQLError(code: code, feature: error.extensions?.feature)
        }
        guard let result = envelope.data else { throw APIError.invalidResponse }
        return result
    }

    /// İlk GraphQL hatasının uygulamadaki karşılığı. `PREMIUM_REQUIRED` (ücretsiz planda Premium'a ait işlem; `feature`
    /// goals ya da debtPlan) hata bandı değildir: ekran ödeme sayfasını nedeniyle açar (`FinanceOperationError`,
    /// `Router.perform`). Diğerleri `APIError.server(code:status: 200)`.
    static func graphQLError(code: String, feature: String?) -> any Error {
        if code == "PREMIUM_REQUIRED" {
            return FinanceOperationError.premiumRequired(feature.flatMap(PremiumFeature.init(rawValue:)))
        }
        return APIError.server(code: code, status: 200)
    }

    // MARK: - v0 GraphQL

    /// Oturumdaki kullanıcının `User` alanları (ad, e-posta, fotoğraf sürümü).
    private static let userFields = "id displayName givenName familyName email emailVerified provider createdAt photoVersion"

    /// Oturumdaki kullanıcı.
    func me() async throws -> UserProfile {
        try await graphQL(query: "query Me { me { \(Self.userFields) } }", as: MeData.self).me
    }

    /// Adı ve soyadı değiştirir (kırpılır, her biri en çok 50 karakter, ikisi birden boş olamaz). Selamlama adı sunucuda
    /// yeni adı izler; çağıran finans görünümünü yeniler.
    func updateMyName(given: String, family: String) async throws -> UserProfile {
        try await graphQL(query: "mutation UpdateMyName($g: String!, $f: String!) { updateMyName(givenName: $g, familyName: $f) { \(Self.userFields) } }",
                          variables: ["g": .string(given), "f": .string(family)], as: UpdateMyNameData.self).updateMyName
    }

    // MARK: - Profil fotoğrafı (REST, docs/decisions/auth-and-notifications.md §1)

    /// `GET /v1/me/photo`: sunucunun kare JPEG'i; fotoğraf yoksa nil. Yanıt önbelleğe yazılmaz (oturum önbelleksizdir).
    func profilePhoto() async throws -> Data? {
        let (data, response) = try await exchange("v1/me/photo", method: "GET", accept: "image/jpeg")
        if response.statusCode == 404 { return nil }
        guard (200..<300).contains(response.statusCode) else {
            throw HTTPTransport.serverError(status: response.statusCode, body: data)
        }
        return data
    }

    /// `PUT /v1/me/photo`: telefonda küçültülmüş kare JPEG; yeni sürümü döndürür.
    func uploadProfilePhoto(_ jpeg: Data) async throws -> String {
        let (data, response) = try await exchange("v1/me/photo", method: "PUT", body: jpeg, contentType: "image/jpeg",
                                                  accept: "application/json")
        guard (200..<300).contains(response.statusCode) else {
            throw HTTPTransport.serverError(status: response.statusCode, body: data)
        }
        do { return try JSONDecoder().decode(PhotoUploadData.self, from: data).photoVersion } catch { throw APIError.invalidResponse }
    }

    /// `DELETE /v1/me/photo`: fotoğrafı kaldırır (Google'ın resmi bir daha gelmez).
    func deleteProfilePhoto() async throws {
        let (data, response) = try await exchange("v1/me/photo", method: "DELETE", accept: "application/json")
        guard (200..<300).contains(response.statusCode) else {
            throw HTTPTransport.serverError(status: response.statusCode, body: data)
        }
    }

    // MARK: - E-posta değişikliği (REST)

    /// `POST /v1/me/email/start`: yeni adrese 6 haneli kod gönderir. Hatalar `VerificationError` (geçersiz adres, aynı
    /// adres, bekleme süresi, gönderilemiyor) ya da `APIError`.
    func startEmailChange(email: String) async throws {
        _ = try await codeRequest("v1/me/email/start", body: EmailChangeBody(email: email, code: nil))
    }

    /// `POST /v1/me/email/verify`: kodu doğrular; doğrulanmış yeni adresi döndürür. Adres başka bir e-posta hesabının
    /// girişiyse `VerificationError.emailTaken`.
    func verifyEmailChange(email: String, code: String) async throws -> String {
        let data = try await codeRequest("v1/me/email/verify", body: EmailChangeBody(email: email, code: code))
        do { return try JSONDecoder().decode(EmailChangeData.self, from: data).email } catch { throw APIError.invalidResponse }
    }

    private func codeRequest(_ path: String, body: EmailChangeBody) async throws -> Data {
        let payload: Data
        do { payload = try JSONEncoder().encode(body) } catch { throw APIError.invalidResponse }
        let (data, response) = try await exchange(path, method: "POST", body: payload, contentType: "application/json",
                                                  accept: "application/json")
        guard (200..<300).contains(response.statusCode) else {
            throw VerificationError.from(status: response.statusCode, body: data,
                                         retryAfter: response.value(forHTTPHeaderField: "Retry-After"))
        }
        return data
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

/// `User` (GraphQL). `createdAt` RFC 3339 metninden okunur. Yalnızca bellekte tutulur (`ProfileService`).
nonisolated struct UserProfile: Decodable, Sendable, Equatable {
    let id: String
    /// "Ad Soyad"; ad yoksa nil.
    var displayName: String?
    var givenName: String?
    var familyName: String?
    /// E-postayla girişte giriş adresi; Apple ve Google'da iletişim adresi.
    var email: String?
    /// E-postayla girişte ve kodla değiştirilen adreste true; Apple ve Google'da kimlik token'ındaki `email_verified`.
    var emailVerified: Bool
    let provider: AuthProvider
    let createdAt: Date?
    /// Profil fotoğrafının sürümü; fotoğraf yoksa nil. Resim `GET /v1/me/photo`'dan iner.
    var photoVersion: String?

    enum CodingKeys: String, CodingKey {
        case id, displayName, givenName, familyName, email, emailVerified, provider, createdAt, photoVersion
    }

    init(id: String, displayName: String? = nil, givenName: String? = nil, familyName: String? = nil, email: String? = nil,
         emailVerified: Bool = false, provider: AuthProvider, createdAt: Date? = nil, photoVersion: String? = nil) {
        self.id = id
        self.displayName = displayName
        self.givenName = givenName
        self.familyName = familyName
        self.email = email
        self.emailVerified = emailVerified
        self.provider = provider
        self.createdAt = createdAt
        self.photoVersion = photoVersion
    }

    init(from decoder: any Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        id = try c.decode(String.self, forKey: .id)
        displayName = try c.decodeIfPresent(String.self, forKey: .displayName)
        givenName = try c.decodeIfPresent(String.self, forKey: .givenName)
        familyName = try c.decodeIfPresent(String.self, forKey: .familyName)
        email = try c.decodeIfPresent(String.self, forKey: .email)
        emailVerified = try c.decode(Bool.self, forKey: .emailVerified)
        provider = try c.decode(AuthProvider.self, forKey: .provider)
        createdAt = try c.decodeIfPresent(String.self, forKey: .createdAt).flatMap(APIDate.timestamp)
        photoVersion = try c.decodeIfPresent(String.self, forKey: .photoVersion)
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
        /// `code` ve PREMIUM_REQUIRED'da hangi özellik olduğu (`feature`: goals, debtPlan).
        struct Extensions: Decodable {
            let code: String?
            let feature: String?
        }
        let message: String
        let extensions: Extensions?
    }

    let data: T?
    let errors: [ErrorItem]?
}

nonisolated private struct MeData: Decodable { let me: UserProfile }
nonisolated private struct UpdateMyNameData: Decodable { let updateMyName: UserProfile }
nonisolated private struct PhotoUploadData: Decodable { let photoVersion: String }
nonisolated private struct EmailChangeData: Decodable { let email: String }

/// `POST /v1/me/email/start|verify` gövdesi (başvuruda kod yok).
nonisolated private struct EmailChangeBody: Encodable, Sendable {
    var email: String
    var code: String?
}
nonisolated private struct MemoryData: Decodable { let memory: [MemoryItem] }
nonisolated private struct DeleteMemoryItemData: Decodable { let deleteMemoryItem: Bool }
nonisolated private struct DeleteAllMemoryData: Decodable { let deleteAllMemory: Int }
nonisolated private struct DeleteChatHistoryData: Decodable { let deleteChatHistory: Int }
