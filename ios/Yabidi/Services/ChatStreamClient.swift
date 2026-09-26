import Foundation

/// `POST /v1/chat` akışını okur: her NDJSON satırı bir `ChatEvent` olur, akış `done` ya da `error` olayından sonra biter.
/// Tüketici döngüden çıkarsa ya da görevi iptal edilirse URLSession görevi de iptal edilir.
///
/// ```swift
/// for try await event in ChatStreamClient.shared.send(request) {
///     if case .text(let delta) = event { reply += delta }
/// }
/// ```
nonisolated final class ChatStreamClient: Sendable {
    @MainActor static let shared = ChatStreamClient(auth: .shared)

    let auth: AuthService
    let transport: HTTPTransport

    /// Tek satır için üst sınır; aşılırsa akış bozuk sayılır.
    private static let maxLineBytes = 1 << 20

    init(auth: AuthService, transport: HTTPTransport = HTTPTransport()) {
        self.auth = auth
        self.transport = transport
    }

    /// Akış başlamadan gelen hatalar (`conversation_busy`, `rate_limited`, …) `APIError.server` olarak fırlatılır;
    /// 402 `ai_quota_exceeded` `ChatQuotaExceeded` olur. Başladıktan sonraki hatalar `.error` olayıdır. 401'de token
    /// yenilenip bir kez tekrar denenir.
    func send(_ request: ChatRequest) -> AsyncThrowingStream<ChatEvent, any Error> {
        let (stream, continuation) = AsyncThrowingStream.makeStream(of: ChatEvent.self, throwing: (any Error).self)
        let task = Task { [self] in
            await run(request, continuation)
        }
        continuation.onTermination = { _ in task.cancel() }
        return stream
    }

    @concurrent
    private func run(_ request: ChatRequest, _ continuation: AsyncThrowingStream<ChatEvent, any Error>.Continuation) async {
        do {
            let body = try JSONEncoder().encode(request)
            var token = try await auth.refreshIfNeeded()
            var (bytes, response) = try await transport.bytes(for: streamRequest(body, token))
            if response.statusCode == 401 {
                bytes.task.cancel()
                token = try await auth.accessTokenAfterUnauthorized(token)
                (bytes, response) = try await transport.bytes(for: streamRequest(body, token))
            }
            guard response.statusCode == 200 else {
                let data = try await Self.readAll(bytes, limit: 64 << 10)
                // Aylık ücretsiz mesaj hakkı doldu: sunucunun metni ve yenilenme tarihiyle.
                if response.statusCode == 402, let quota = ChatQuotaExceeded(body: data) { throw quota }
                throw HTTPTransport.serverError(status: response.statusCode, body: data)
            }
            try await Self.readEvents(bytes, into: continuation)
            continuation.finish()
        } catch {
            continuation.finish(throwing: HTTPTransport.mapError(error))
        }
    }

    private func streamRequest(_ body: Data, _ token: String) -> URLRequest {
        transport.request("v1/chat", json: body, bearer: token, accept: "application/x-ndjson")
    }

    /// Satırları yalnızca "\n" ile böler (NDJSON). `AsyncBytes.lines` U+0085 ve U+2028'de de böler; Go U+0085'i
    /// kaçışlamadığı için bu karakter bir metin parçasında gelirse satır ortadan bölünürdü.
    private static func readEvents(_ bytes: URLSession.AsyncBytes,
                                   into continuation: AsyncThrowingStream<ChatEvent, any Error>.Continuation) async throws {
        let dataTask = bytes.task
        try await withTaskCancellationHandler {
            let decoder = JSONDecoder()
            var line: [UInt8] = []
            line.reserveCapacity(4096)
            for try await byte in bytes {
                guard byte == 0x0A else {
                    line.append(byte)
                    if line.count > maxLineBytes { throw APIError.invalidResponse }
                    continue
                }
                if let event = try decodeLine(line, decoder) {
                    if case .terminated = continuation.yield(event) { return }
                    if event.isTerminal { return }
                }
                line.removeAll(keepingCapacity: true)
            }
            if let event = try decodeLine(line, decoder) {
                continuation.yield(event)
                if event.isTerminal { return }
            }
            // `done` ya da `error` gelmeden bağlantı kapandı.
            throw APIError.network(.networkConnectionLost)
        } onCancel: {
            dataTask.cancel()
        }
    }

    private static func decodeLine(_ line: [UInt8], _ decoder: JSONDecoder) throws -> ChatEvent? {
        var slice = line[...]
        while let last = slice.last, last == 0x0D || last == 0x20 || last == 0x09 { slice = slice.dropLast() }
        guard !slice.isEmpty else { return nil }
        do {
            return try decoder.decode(ChatEvent.self, from: Data(slice))
        } catch {
            throw APIError.invalidResponse
        }
    }

    /// Hata gövdesi (`{"error":{…}}`), en çok `limit` bayt.
    private static func readAll(_ bytes: URLSession.AsyncBytes, limit: Int) async throws -> Data {
        var data = Data()
        for try await byte in bytes {
            data.append(byte)
            if data.count >= limit {
                bytes.task.cancel()
                break
            }
        }
        return data
    }
}
