import Foundation
import Testing
@testable import Yabidi

/// Asistanda belge eki: okunurken ve okununca yazma alanı, gönderme (metinli ve metinsiz), öneri kartı, sorun sayfası,
/// "Tekrar dene", kota ve yeni sohbet. Okuma sahtedir (okuyucunun kendi testleri: DocumentReaderTests).
@MainActor
@Suite(.serialized)
struct AssistantAttachmentTests {
    init() {
        AIConsent.markGranted()
        VoiceAudioSession.isEnabled = false
    }

    static let receipt = ReadDocument(source: .photo, pages: 1, text: "MIGROS\nTOPLAM 244,90\nKART •••• 4821", masked: [.card: 1])
    static let statement = ReadDocument(source: .file, pages: 2, text: "12.09.2026 MIGROS 1.245,90\n15.09.2026 MEDIAMARKT 2/6 1.500,00",
                                        masked: [.card: 1, .name: 1])

    private func makeModel(_ server: FakeChatServer) -> AssistantModel {
        let model = AssistantModel(engine: server.engine(), fallback: LocalAssistantEngine.instant())
        model.textThrottle = .zero
        model.allowsLocalFallback = true
        model.consentService = FakeConsentService()
        model.consent = .inMemory()
        return model
    }

    private func attachReady(_ model: AssistantModel, _ document: ReadDocument, fileName: String? = nil) async {
        model.attach(source: document.source, fileName: fileName) { _ in document }
        #expect(await waitUntil { model.attachment?.document != nil })
    }

    private static func done(_ id: String = "m1") -> FakeChatServer.Step {
        .event(.line(#"{"v":1,"type":"done","messageId":"\#(id)","stopReason":"end_turn","conversationId":"c1"}"#))
    }

    /// Fiş: önce "Okunuyor…", okununca metinsiz gönderilir; istekte yalnızca maskelenmiş metin gider; kart fişten gelir ve
    /// hesabı adından seçer.
    @Test func receiptIsReadThenSentWithoutText() async throws {
        let store = AppStore(mode: .demo)
        let card = try #require(store.activeAccounts.first { $0.kind == .creditCard })
        let server = FakeChatServer()
        server.scripts = [[
            .event(.line(#"{"v":1,"type":"tool","id":"toolu_r","name":"propose_transactions","input":{"items":[{"title":"Migros","amount":"244.90","currency":"TRY","categoryKey":"market","date":"2026-09-26","accountName":"\#(card.name)"}]}}"#)),
            .event(.line(#"{"v":1,"type":"text","delta":"Onaylarsan kaydederim."}"#)),
            Self.done(),
        ]]
        let model = makeModel(server)

        model.attach(source: .photo) { _ in
            try await Task.sleep(for: .milliseconds(80))
            return Self.receipt
        }
        guard case .reading? = model.attachment?.phase else {
            Issue.record("önce okunuyor olmalı")
            return
        }
        #expect(!model.send(store: store), "okunmadan gönderilmez")
        #expect(await waitUntil { model.attachment?.document != nil })
        #expect(model.send(store: store))
        #expect(model.attachment == nil)
        #expect(await waitUntil { model.turnTick == 1 })

        let request = try #require(server.requests.first)
        #expect(request.message?.text == "")
        #expect(request.message?.attachments == [ChatAttachment(source: .photo, pages: 1, text: Self.receipt.text)])
        // Kullanıcı balonu: ek (önizleme yoksa ad ve "1 sayfa · 1 bilgi gizlendi"); metin balonu yok.
        #expect(model.userTexts.isEmpty)
        #expect(model.messages.contains { if case .userFile(let file) = $0.body { file.detail.contains("1") } else { false } })
        guard case .confirm(let confirm)? = model.cards.last?.card.kind else {
            Issue.record("onay kartı bekleniyordu")
            return
        }
        #expect(confirm.origin == .receipt)
        #expect(!confirm.isMulti)
        #expect(confirm.items.first?.accountID == card.id)
        #expect(confirm.selected.count == 1)
    }

    /// Ekstre: notla birlikte gider; kontrol edilecek satır seçilmeden, notuyla gelir; kart ekstreden gelir.
    @Test func statementWithNoteProposesLinesToReview() async throws {
        let server = FakeChatServer()
        server.scripts = [[
            .event(.line(#"{"v":1,"type":"tool","id":"toolu_s","name":"propose_transactions","input":{"items":[{"title":"Migros","amount":"1245.90","currency":"TRY","categoryKey":"market","date":"2026-09-12"},{"title":"MediaMarkt 2/6","amount":"1500.00","currency":"TRY","categoryKey":"shopping","date":"2026-09-15","needsReview":true}]}}"#)),
            Self.done(),
        ]]
        let model = makeModel(server)
        let store = AppStore(mode: .demo)
        await attachReady(model, Self.statement, fileName: "ekstre.pdf")
        #expect(model.attachment?.title == "ekstre.pdf")

        model.draft = "Eylül ekstrem"
        #expect(model.send(store: store))
        #expect(await waitUntil { model.turnTick == 1 })
        let request = try #require(server.requests.first)
        #expect(request.message?.text == "Eylül ekstrem")
        #expect(request.message?.attachments?.first?.source == .file)
        #expect(request.message?.attachments?.first?.pages == 2)
        #expect(model.userTexts == ["Eylül ekstrem"])
        #expect(model.messages.contains { if case .userFile(let file) = $0.body { file.name == "ekstre.pdf" } else { false } })

        guard case .confirm(let confirm)? = model.cards.last?.card.kind else {
            Issue.record("onay kartı bekleniyordu")
            return
        }
        #expect(confirm.origin == .statement)
        #expect(confirm.isMulti)
        let review = try #require(confirm.items.first { $0.needsReview })
        #expect(!confirm.selected.contains(review.id))
        #expect(confirm.selected.count == 1)
        #expect(confirm.reviewNote == String(localized: .assistantConfirmReviewNoteDocument))
    }

    /// Sunucuya ulaşılamazsa ekli mesajı cihazdaki asistan cevaplamaz: "Tekrar dene" eki de yeniden gönderir.
    @Test func failureRetriesWithTheAttachment() async throws {
        let server = FakeChatServer()
        server.scripts = [
            [.fail(APIError.network(.notConnectedToInternet))],
            [.event(.line(#"{"v":1,"type":"text","delta":"Belgede bir harcama var."}"#)), Self.done("m2")],
        ]
        let model = makeModel(server)
        let store = AppStore(mode: .demo)
        await attachReady(model, Self.receipt)
        #expect(model.send(store: store))
        #expect(await waitUntil { model.turnTick == 1 })
        #expect(!model.messages.contains { if case .notice = $0.body { true } else { false } })
        let failure = try #require(model.messages.last)
        guard case .failure(let body) = failure.body else {
            Issue.record("hata satırı bekleniyordu")
            return
        }
        #expect(body.retryAttachments == [Self.receipt.attachment])

        model.retry(failure.id, store: store)
        #expect(await waitUntil { model.turnTick == 2 })
        #expect(server.requests.count == 2)
        #expect(server.requests[1].message?.attachments == [Self.receipt.attachment])
        #expect(model.assistantTexts.last == "Belgede bir harcama var.")
    }

    /// 402: mesaj gönderilmedi, balonlar kalkar; not ve ek yazma alanına döner.
    @Test func quotaRestoresTheAttachment() async throws {
        let server = FakeChatServer()
        server.scripts = [[.fail(ChatQuotaExceeded(message: "Doldu.", limit: 10, used: 10, resetsAt: Date().addingTimeInterval(86_400)))]]
        let model = makeModel(server)
        let store = AppStore(mode: .demo)
        await attachReady(model, Self.receipt)
        model.draft = "ekle"
        #expect(model.send(store: store))
        #expect(await waitUntil { model.turnTick == 1 })
        #expect(model.draft == "ekle")
        #expect(model.attachment?.document == Self.receipt)
        #expect(!model.messages.contains { if case .userFile = $0.body { true } else { false } })
        #expect(model.userTexts.isEmpty)
    }

    /// Okunamayan belge: ek kalkar, neden alttan açılan sayfada; hiçbir şey gönderilmez.
    @Test func readingErrorsOpenTheIssueSheet() async throws {
        let server = FakeChatServer()
        let model = makeModel(server)
        let cases: [(DocumentReadError, AsstAttachmentIssue.Kind, ChatAttachment.Source)] = [
            (.tooManyPages(12), .tooBig, .file), (.tooLong(31_000), .tooBig, .file), (.noText, .noText, .camera),
            (.locked, .cantOpen, .file), (.unreadable, .cantOpen, .photo),
        ]
        for (error, kind, source) in cases {
            model.sheet = nil
            model.attach(source: source) { _ in throw error }
            #expect(await waitUntil { model.sheet != nil })
            guard case .attachmentIssue(let issue)? = model.sheet else {
                Issue.record("sorun sayfası bekleniyordu: \(error)")
                continue
            }
            #expect(issue.kind == kind)
            #expect(issue.source == source)
            #expect(!issue.message.isEmpty)
            #expect(model.attachment == nil)
        }
        #expect(server.requests.isEmpty)
        #expect(AsstAttachmentIssue.cameraUnavailable.kind == .camera)
    }

    /// Kaldırmak okumayı durdurur; yeni sohbet eki de siler.
    @Test func removeAndNewConversationClearTheAttachment() async throws {
        let model = makeModel(FakeChatServer())
        model.attach(source: .photo) { _ in
            try await Task.sleep(for: .milliseconds(150))
            return Self.receipt
        }
        model.removeAttachment()
        try await Task.sleep(for: .milliseconds(300))
        #expect(model.attachment == nil)
        #expect(model.sheet == nil)

        await attachReady(model, Self.receipt)
        model.newConversation()
        #expect(model.attachment == nil)
    }

    /// Sunucunun "ek çok büyük" cevabı yeniden denenmez; metni uygulamanın dilinde.
    @Test func attachmentTooLargeIsNotRetried() {
        let mapped = RemoteAssistantEngine.map(APIError.server(code: "attachment_too_large", status: 400), started: false)
        #expect(mapped == .failed(message: String(localized: .errorAssistantAttachmentTooLarge), retryable: false, partial: false))
    }

    /// Belgeden gelmeyen öneri yazılmış gibi (tümü seçili); belgedeki bilinmeyen hesap adı varsayılan hesaba düşer.
    @Test func toolCardOriginAndAccounts() throws {
        let store = AppStore(mode: .demo)
        let input = #"{"items":[{"title":"Kahve","amount":"85","currency":"TRY","categoryKey":"food","date":"2026-09-26","accountName":"Olmayan Kart"}]}"#
        let call = ChatToolCall(id: "t1", name: "propose_transactions", input: try JSONDecoder().decode(JSONValue.self, from: Data(input.utf8)))
        guard case .card(let typed)? = AsstToolCards.body(for: call, store: store),
              case .confirm(let confirm) = typed.kind else {
            Issue.record("onay kartı bekleniyordu")
            return
        }
        #expect(confirm.origin == .typed)
        #expect(confirm.items.first?.accountID != nil)
        guard case .card(let fromDocument)? = AsstToolCards.body(for: call, store: store, fromDocument: true),
              case .confirm(let receipt) = fromDocument.kind else {
            Issue.record("onay kartı bekleniyordu")
            return
        }
        #expect(receipt.origin == .receipt)
    }
}
