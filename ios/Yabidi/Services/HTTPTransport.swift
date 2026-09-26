import Foundation
import os

/// URLSession üzerinde ince katman: istek kurar, ağ ve sunucu hatalarını `APIError`'a çevirir. Token tutmaz;
/// yetkili istekler `APIClient` ve `ChatStreamClient` üzerinden gider.
nonisolated struct HTTPTransport: Sendable {
    let config: APIConfig
    let session: URLSession

    init(config: APIConfig = .current, session: URLSession = HTTPTransport.sharedSession) {
        self.config = config
        self.session = session
    }

    /// Önbelleksiz, çerezsiz oturum. Sohbet akışında sunucu 10 sn sessizlikte ping yollar; 60 sn boşta kalan istek düşer.
    static let sharedSession: URLSession = {
        let configuration = URLSessionConfiguration.ephemeral
        configuration.timeoutIntervalForRequest = 60
        configuration.urlCache = nil
        return URLSession(configuration: configuration)
    }()

    // MARK: - İstek

    func request(_ path: String, method: String = "POST", json body: Data? = nil, bearer token: String? = nil,
                 accept: String = "application/json") -> URLRequest {
        request(path, method: method, body: body, contentType: body == nil ? nil : "application/json", bearer: token,
                accept: accept)
    }

    /// Gövdesi JSON olmayan istek (profil fotoğrafı: `image/jpeg`).
    func request(_ path: String, method: String, body: Data?, contentType: String?, bearer token: String? = nil,
                 accept: String) -> URLRequest {
        var request = URLRequest(url: config.url(path))
        request.httpMethod = method
        request.httpBody = body
        if let contentType { request.setValue(contentType, forHTTPHeaderField: "Content-Type") }
        request.setValue(accept, forHTTPHeaderField: "Accept")
        if let token { request.setValue("Bearer " + token, forHTTPHeaderField: "Authorization") }
        if let key = config.clientKey { request.setValue(key, forHTTPHeaderField: "X-Yabidi-Key") }
        return request
    }

    /// Yanıtı tamamen okur. Durum kodunu denetlemez.
    func data(for request: URLRequest) async throws -> (Data, HTTPURLResponse) {
        do {
            let (data, response) = try await session.data(for: request)
            guard let http = response as? HTTPURLResponse else { throw APIError.invalidResponse }
            return (data, http)
        } catch {
            throw Self.mapError(error)
        }
    }

    /// Başlıklar gelince döner; gövde akış olarak okunur. Durum kodunu denetlemez.
    func bytes(for request: URLRequest) async throws -> (URLSession.AsyncBytes, HTTPURLResponse) {
        do {
            let (bytes, response) = try await session.bytes(for: request)
            guard let http = response as? HTTPURLResponse else {
                bytes.task.cancel()
                throw APIError.invalidResponse
            }
            return (bytes, http)
        } catch {
            throw Self.mapError(error)
        }
    }

    /// Kimliksiz JSON POST (giriş uçları). 2xx dışı yanıt `APIError.server` olur; gövdeyi döndürür.
    @discardableResult
    func post(_ path: String, body: some Encodable) async throws -> Data {
        let payload: Data
        do { payload = try JSONEncoder().encode(body) } catch { throw APIError.invalidResponse }
        let (responseBody, response) = try await self.data(for: request(path, json: payload))
        guard (200..<300).contains(response.statusCode) else {
            throw Self.serverError(status: response.statusCode, body: responseBody)
        }
        return responseBody
    }

    func post<Response: Decodable>(_ path: String, body: some Encodable, decoding type: Response.Type) async throws -> Response {
        let data = try await post(path, body: body)
        do { return try JSONDecoder().decode(type, from: data) } catch { throw APIError.invalidResponse }
    }

    // MARK: - Hata

    private struct ErrorEnvelope: Decodable {
        struct Detail: Decodable { let code: String }
        let error: Detail
    }

    /// GraphQL'in 2xx dışı hatası (ör. 422 GRAPHQL_VALIDATION_FAILED: eksik alan, yanlış tür, bilinmeyen enum).
    private struct GraphQLErrorEnvelope: Decodable {
        struct Item: Decodable {
            struct Extensions: Decodable { let code: String? }
            let message: String
            let extensions: Extensions?
        }
        let errors: [Item]
    }

    private static let log = Logger(subsystem: "com.yabidi.app", category: "api")

    /// `{"error":{"code":"…","message":"…"}}` ya da GraphQL `{"errors":[…]}` gövdesinden hata; gövde yoksa HTTP durumundan.
    static func serverError(status: Int, body: Data) -> APIError {
        if let envelope = try? JSONDecoder().decode(ErrorEnvelope.self, from: body) {
            return .server(code: envelope.error.code, status: status)
        }
        if let graphQL = try? JSONDecoder().decode(GraphQLErrorEnvelope.self, from: body), let first = graphQL.errors.first,
           let code = first.extensions?.code {
            log.error("GraphQL hatası \(code, privacy: .public) (HTTP \(status, privacy: .public)): \(first.message)")
            return .server(code: code, status: status)
        }
        return .server(code: status == 401 ? "unauthorized" : "http_\(status)", status: status)
    }

    /// URLSession ve kodlama hatalarını `APIError`'a çevirir; tanımadığını olduğu gibi bırakır.
    static func mapError(_ error: any Error) -> any Error {
        switch error {
        case let error as APIError: error
        case is CancellationError: APIError.cancelled
        case let error as URLError: error.code == .cancelled ? APIError.cancelled : APIError.network(error.code)
        case is DecodingError, is EncodingError: APIError.invalidResponse
        default: error
        }
    }
}
