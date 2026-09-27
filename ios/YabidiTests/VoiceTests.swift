import AVFoundation
import Foundation
import Testing
@testable import Yabidi

/// Sesle yazma ve sesli sohbet: yazıya dökülen metin yazma alanına, oradan normal bir mesaj olarak sunucuya gider;
/// sesli sohbette cevap cümle cümle okunur ve dinleme yeniden başlar. Mikrofon ve hoparlör yerine senaryo ve sahte.
@MainActor
@Suite(.serialized)
struct VoiceTests {
    init() {
        AIConsent.markGranted()
        VoiceAudioSession.isEnabled = false
        // Asistan dili Otomatik (test ortamı Türkçe); elle denemede seçilen dil testlere taşınmasın.
        UserDefaults.standard.removeObject(forKey: AsstLanguage.choiceKey)
    }

    private func remoteModel(_ server: FakeChatServer) -> AssistantModel {
        let model = AssistantModel(engine: server.engine(), fallback: LocalAssistantEngine.instant())
        model.textThrottle = .zero
        model.consent = .inMemory()
        return model
    }

    // MARK: Sesle yazma

    @Test func dictationWritesLiveTranscriptIntoTheDraft() async throws {
        let transcriber = ScriptedSpeechTranscriber(scripts: ["kahve 85 lira ekle"], wordInterval: .milliseconds(10))
        let dictation = VoiceDictation(transcriber: transcriber)
        let model = AssistantModel(engine: LocalAssistantEngine.instant())
        model.draft = "bugün"

        dictation.begin(model: model)
        #expect(await waitUntil { dictation.isListening })
        // Canlı metin, önceden yazılanın sonuna eklenir.
        #expect(await waitUntil { model.draft == "bugün kahve 85" || model.draft == "bugün kahve 85 lira" || model.draft == "bugün kahve 85 lira ekle" })
        #expect(await waitUntil { model.draft == "bugün kahve 85 lira ekle" })
        await dictation.stop()
        #expect(!dictation.isActive)
        #expect(model.draft == "bugün kahve 85 lira ekle")
        #expect(dictation.startTick == 1)
        #expect(dictation.stopTick == 1)
    }

    @Test func transcriptIsSentAsANormalTextMessage() async throws {
        let server = FakeChatServer()
        server.scripts = [[
            .event(.line(#"{"v":1,"type":"tool","id":"toolu_v","name":"propose_transactions","input":{"items":[{"title":"Kahve","amount":"85.00","currency":"TRY","categoryKey":"food","date":"2026-09-26"}]}}"#)),
            .event(.line(#"{"v":1,"type":"done","messageId":"m1","stopReason":"end_turn","conversationId":"c1"}"#)),
        ]]
        let model = remoteModel(server)
        let store = AppStore(mode: .demo)
        let dictation = VoiceDictation(transcriber: ScriptedSpeechTranscriber(scripts: ["kahve 85 lira ekle"],
                                                                              wordInterval: .milliseconds(5)))
        dictation.begin(model: model)
        #expect(await waitUntil { model.draft == "kahve 85 lira ekle" })
        await dictation.stop()

        // Kullanıcı düzeltip gönderir; giden yalnızca metindir.
        model.draft = "kahve 85 lira ekle"
        #expect(model.send(store: store))
        #expect(model.draft.isEmpty)
        #expect(await waitUntil { model.turnTick == 1 })
        let request = try #require(server.requests.first)
        #expect(request.message?.text == "kahve 85 lira ekle")
        #expect(request.events == nil && request.toolResults == nil)
        #expect(model.userTexts == ["kahve 85 lira ekle"])
        #expect(model.cards.contains { model.isPendingProposal($0.id) })
    }

    @Test func deniedPermissionOpensSettingsSheet() async throws {
        let transcriber = ScriptedSpeechTranscriber(scripts: [])
        transcriber.permission = .denied
        let dictation = VoiceDictation(transcriber: transcriber)
        let model = AssistantModel(engine: LocalAssistantEngine.instant())
        dictation.begin(model: model)
        #expect(model.sheet == .microphoneDenied)

        transcriber.permission = .undetermined
        transcriber.permissionAfterRequest = .granted
        model.sheet = nil
        dictation.begin(model: model)
        #expect(model.sheet == .microphone(voiceMode: false))
        await dictation.requestPermissionAndStart(model: model)
        #expect(dictation.isListening)
        dictation.cancel()
    }

    // MARK: Konuşma tanıma dili

    /// Asistan dilinin modeli telefonda yoksa dikte sessizce başlamaz: indirme sayfası açılır; indirilince dinler.
    @Test func dictationAsksToDownloadTheLanguageModelFirst() async throws {
        let transcriber = ScriptedSpeechTranscriber(scripts: ["kahve 85 lira ekle"], wordInterval: .milliseconds(10))
        transcriber.availabilityResult = .needsDownload
        let dictation = VoiceDictation(transcriber: transcriber)
        let model = AssistantModel(engine: LocalAssistantEngine.instant())

        dictation.begin(model: model)
        #expect(await waitUntil { model.sheet != nil })
        #expect(model.sheet == .speechLanguage(AsstSpeechIssue(kind: .needsDownload, voiceMode: false)))
        #expect(!dictation.isActive)
        #expect(transcriber.startCount == 0)

        try await transcriber.downloadModel(for: Locale(identifier: "tr-TR")) { _ in }
        #expect(transcriber.downloadCount == 1)
        model.sheet = nil
        dictation.begin(model: model)
        #expect(await waitUntil { dictation.isListening })
        #expect(model.sheet == nil)
        dictation.cancel()
    }

    /// O dilde telefonda tanıma yoksa sesli sohbet açılmaz; sayfa sonraki adımı söyler, yazarak devam edilir.
    @Test func voiceModeExplainsAnUnsupportedLanguage() async throws {
        let transcriber = ScriptedSpeechTranscriber(scripts: ["borçlarım"])
        transcriber.availabilityResult = .unsupported
        let voice = VoiceConversation(transcriber: transcriber, speaker: FakeSpeaker())
        let model = AssistantModel(engine: LocalAssistantEngine.instant())

        voice.start(model: model, store: AppStore(mode: .demo))
        #expect(await waitUntil { model.sheet != nil })
        #expect(model.sheet == .speechLanguage(AsstSpeechIssue(kind: .unsupported, voiceMode: true)))
        #expect(voice.phase == .off)
        #expect(transcriber.startCount == 0)
        #expect(model.turnObserver == nil)
    }

    /// Yalnızca temel ses yüklüyse sesli sohbette ipucu dil başına bir kez çıkar ve kapatılabilir.
    @Test func voiceQualityHintShowsOncePerLanguage() async throws {
        let suite = "yabidi-voice-hint-\(UUID().uuidString)"
        let defaults = try #require(UserDefaults(suiteName: suite))
        defer { defaults.removePersistentDomain(forName: suite) }
        let speaker = FakeSpeaker()
        speaker.onlyDefaultVoice = true
        let transcriber = ScriptedSpeechTranscriber(scripts: [], wordInterval: .milliseconds(5))
        let voice = VoiceConversation(transcriber: transcriber, speaker: speaker)
        voice.locale = { Locale(identifier: "en-US") }
        voice.hintDefaults = defaults
        let model = AssistantModel(engine: LocalAssistantEngine.instant())
        let store = AppStore(mode: .demo)

        voice.start(model: model, store: store)
        #expect(await waitUntil { voice.phase == .listening })
        #expect(voice.showsVoiceQualityHint)
        voice.dismissVoiceQualityHint()
        #expect(!voice.showsVoiceQualityHint)
        voice.stop()

        // İkinci açılışta aynı dil için yok; başka dilde (Fransızca) yine bir kez.
        voice.start(model: model, store: store)
        #expect(await waitUntil { voice.phase == .listening })
        #expect(!voice.showsVoiceQualityHint)
        voice.stop()
        voice.locale = { Locale(identifier: "fr-CA") }
        voice.start(model: model, store: store)
        #expect(await waitUntil { voice.phase == .listening })
        #expect(voice.showsVoiceQualityHint)
        voice.stop()
        #expect(!voice.showsVoiceQualityHint)

        // İyi ses yüklüyse hiç çıkmaz.
        speaker.onlyDefaultVoice = false
        voice.locale = { Locale(identifier: "tr-TR") }
        voice.start(model: model, store: store)
        #expect(await waitUntil { voice.phase == .listening })
        #expect(!voice.showsVoiceQualityHint)
        voice.stop()
    }

    // MARK: Sesli sohbet

    @Test func voiceModeSendsAfterSilenceSpeaksAndListensAgain() async throws {
        let server = FakeChatServer()
        server.scripts = [[
            .event(.text(delta: "Eylül’de ⟪31860.4|n|1⟫ harcadın. ")),
            .event(.text(delta: "En büyük kalem **Ev ve kira**.")),
            .event(.line(#"{"v":1,"type":"done","messageId":"m1","stopReason":"end_turn","conversationId":"c1"}"#)),
        ]]
        let model = remoteModel(server)
        let store = AppStore(mode: .demo)
        let transcriber = ScriptedSpeechTranscriber(scripts: ["bu ay nereye harcadım"], wordInterval: .milliseconds(10))
        let speaker = FakeSpeaker()
        let voice = VoiceConversation(transcriber: transcriber, speaker: speaker)
        voice.silence = 0.2
        voice.locale = { Locale(identifier: "tr-TR") }

        voice.start(model: model, store: store)
        #expect(await waitUntil { voice.phase == .listening })
        #expect(model.turnObserver === voice)
        // Susunca (0,2 sn) söylenen normal mesaj olarak gider.
        #expect(await waitUntil { server.requests.count == 1 })
        #expect(server.requests[0].message?.text == "bu ay nereye harcadım")
        #expect(model.userTexts == ["bu ay nereye harcadım"])
        // Cevap cümle cümle, tutar doğal söylenir.
        #expect(await waitUntil { speaker.spoken.count == 2 })
        #expect(speaker.spoken == ["Eylül’de 31860 lira 40 kuruş harcadın.", "En büyük kalem Ev ve kira."])
        // Okuma bitince yeniden dinler.
        #expect(await waitUntil { transcriber.startCount == 2 && voice.phase == .listening })

        voice.stop()
        #expect(voice.phase == .off)
        #expect(model.turnObserver == nil)
        #expect(!transcriber.isListening)
    }

    @Test func hiddenAmountsAreNotReadAloud() async throws {
        let server = FakeChatServer()
        server.scripts = [[
            .event(.text(delta: "Toplam borcun ⟪52922.3|n|1⟫.")),
            .event(.line(#"{"v":1,"type":"done","messageId":"m1","stopReason":"end_turn","conversationId":"c1"}"#)),
        ]]
        let model = remoteModel(server)
        let store = AppStore(mode: .demo)
        store.amountsHidden = true
        let speaker = FakeSpeaker()
        let voice = VoiceConversation(transcriber: ScriptedSpeechTranscriber(scripts: ["borçlarım"], wordInterval: .milliseconds(5)),
                                      speaker: speaker)
        voice.silence = 0.15
        voice.locale = { Locale(identifier: "tr-TR") }

        voice.start(model: model, store: store)
        #expect(await waitUntil { speaker.spoken.count == 2 })
        #expect(speaker.spoken == ["Toplam borcun gizli tutar.", "Tutarlar gizli olduğu için onları okumadım."])
        voice.stop()
    }

    @Test func proposalCardPausesListeningUntilResolved() async throws {
        let server = FakeChatServer()
        server.scripts = [
            [
                .event(.text(delta: "Kahveyi ekleyeyim.")),
                .event(.line(#"{"v":1,"type":"tool","id":"toolu_c","name":"propose_transactions","input":{"items":[{"title":"Kahve","amount":"85.00","currency":"TRY","categoryKey":"food","date":"2026-09-26"}]}}"#)),
                .event(.line(#"{"v":1,"type":"done","messageId":"m1","stopReason":"end_turn","conversationId":"c1"}"#)),
            ],
            [.event(.line(#"{"v":1,"type":"done","messageId":"m2","stopReason":"recorded","conversationId":"c1"}"#))],
        ]
        let model = remoteModel(server)
        let store = AppStore(mode: .demo)
        let transcriber = ScriptedSpeechTranscriber(scripts: ["kahve 85 lira ekle"], wordInterval: .milliseconds(5))
        let speaker = FakeSpeaker()
        let voice = VoiceConversation(transcriber: transcriber, speaker: speaker)
        voice.silence = 0.15
        voice.locale = { Locale(identifier: "tr-TR") }

        voice.start(model: model, store: store)
        #expect(await waitUntil { voice.phase == .waitingForCard })
        #expect(speaker.spoken == ["Kahveyi ekleyeyim."])
        #expect(transcriber.startCount == 1)
        // Onay dokunuşla verilir; kart kapanınca dinleme sürer.
        let (cardID, _) = try #require(model.cards.last)
        model.cancel(cardID)
        voice.resumeIfCardsResolved()
        #expect(await waitUntil { transcriber.startCount == 2 && voice.phase == .listening })
        #expect(await waitUntil { server.requests.count == 2 })
        #expect(server.requests[1].events?.first?.type == .cardCancelled)
        voice.stop()
    }

    @Test func tappingWhileSpeakingInterruptsAndListens() async throws {
        let server = FakeChatServer()
        server.scripts = [[
            .event(.text(delta: "Uzun bir cevap. Devamı da var.")),
            .event(.line(#"{"v":1,"type":"done","messageId":"m1","stopReason":"end_turn","conversationId":"c1"}"#)),
        ]]
        let model = remoteModel(server)
        let transcriber = ScriptedSpeechTranscriber(scripts: ["merhaba"], wordInterval: .milliseconds(5))
        let speaker = FakeSpeaker()
        speaker.duration = nil   // durdurulana kadar okur
        let voice = VoiceConversation(transcriber: transcriber, speaker: speaker)
        voice.silence = 0.15
        voice.locale = { Locale(identifier: "tr-TR") }

        voice.start(model: model, store: AppStore(mode: .demo))
        #expect(await waitUntil { voice.phase == .speaking })
        voice.primaryAction()
        #expect(speaker.stopCount >= 1)
        #expect(await waitUntil { voice.phase == .listening && transcriber.startCount == 2 })
        voice.stop()
    }

    @Test func interruptionPausesAndResumes() async throws {
        let transcriber = ScriptedSpeechTranscriber(scripts: ["", ""], wordInterval: .milliseconds(5))
        let voice = VoiceConversation(transcriber: transcriber, speaker: FakeSpeaker())
        let model = AssistantModel(engine: LocalAssistantEngine.instant())
        voice.start(model: model, store: AppStore(mode: .demo))
        #expect(await waitUntil { voice.phase == .listening })
        try await Task.sleep(for: .milliseconds(100))   // bildirim dinleyicileri kurulsun

        NotificationCenter.default.post(name: AVAudioSession.interruptionNotification, object: nil,
                                        userInfo: [AVAudioSessionInterruptionTypeKey: AVAudioSession.InterruptionType.began.rawValue])
        #expect(await waitUntil { voice.phase == .paused(.interrupted) })
        #expect(!transcriber.isListening)

        NotificationCenter.default.post(name: AVAudioSession.interruptionNotification, object: nil,
                                        userInfo: [AVAudioSessionInterruptionTypeKey: AVAudioSession.InterruptionType.ended.rawValue,
                                                   AVAudioSessionInterruptionOptionKey: AVAudioSession.InterruptionOptions.shouldResume.rawValue])
        #expect(await waitUntil { voice.phase == .listening && transcriber.startCount == 2 })
        voice.stop()
    }

    @Test func quotaExceededInVoiceModeIsSpokenAndPauses() async throws {
        let server = FakeChatServer()
        server.scripts = [[.fail(ChatQuotaExceeded(message: "Bu ayki 10 ücretsiz mesaj hakkın doldu.", limit: 10, used: 10,
                                                   resetsAt: Date().addingTimeInterval(86_400)))]]
        let model = remoteModel(server)
        let speaker = FakeSpeaker()
        let voice = VoiceConversation(transcriber: ScriptedSpeechTranscriber(scripts: ["bütçem nasıl"], wordInterval: .milliseconds(5)),
                                      speaker: speaker)
        voice.silence = 0.15
        voice.locale = { Locale(identifier: "tr-TR") }

        voice.start(model: model, store: AppStore(mode: .demo))
        #expect(await waitUntil { voice.phase == .paused(.quota) })
        #expect(speaker.spoken.last == "Bu ayki 10 ücretsiz mesaj hakkın doldu.")
        voice.stop()
    }
}
