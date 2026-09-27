import Foundation

/// `POST /v1/chat/report`: kullanıcının bir asistan cevabını bildirmesi (App Store 1.2 ve 4.7.1: yapay zeka içeriği için
/// bildirim yolu). Sunucu bildirimi inceleme kuyruğuna (`chatReports`) yazar ve 204 döner; mesajın metni gönderilmez,
/// sunucu kendi kaydından kopyalar.
nonisolated struct ChatReport: Encodable, Sendable, Equatable {
    enum Reason: String, Encodable, CaseIterable, Identifiable, Sendable {
        case wrong, advice, harmful, other

        var id: String { rawValue }
    }

    var v = ChatProtocol.version
    var conversationId: String?
    var messageId: String?
    var reason: Reason
    /// İsteğe bağlı kısa not (en çok 500 karakter).
    var note: String?
    /// Cihazın dili ve uygulama sürümü (inceleme için).
    var locale: String? = AsstLanguage.chatLocale
    var appVersion: String? = APIConfig.current.appVersion
}

nonisolated extension ChatStreamClient {
    /// Bildirimi gönderir. 401'de token yenilenip bir kez tekrar denenir; 2xx dışı yanıt `APIError.server` olur.
    func report(_ report: ChatReport) async throws {
        let body: Data
        do { body = try JSONEncoder().encode(report) } catch { throw APIError.invalidResponse }
        var token = try await auth.refreshIfNeeded()
        var (data, response) = try await transport.data(for: transport.request("v1/chat/report", json: body, bearer: token))
        if response.statusCode == 401 {
            token = try await auth.accessTokenAfterUnauthorized(token)
            (data, response) = try await transport.data(for: transport.request("v1/chat/report", json: body, bearer: token))
        }
        guard (200..<300).contains(response.statusCode) else {
            throw HTTPTransport.serverError(status: response.statusCode, body: data)
        }
    }
}
