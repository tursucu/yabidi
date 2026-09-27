import AVFoundation
import Observation
import UIKit

/// Sesli sohbet: başlıktaki dalga düğmesiyle açılır. Açıkken
/// 1. dinler; konuşma bitince (≈1,2 sn sessizlik) söylenen normal bir sohbet mesajı olarak gider,
/// 2. cevap gelirken cümle cümle sesli okunur (tutarlar doğal söylenir; gizli modda okunmaz ve bu söylenir),
/// 3. okuma bitince yeniden dinler.
/// Okurken dokunmak okumayı keser ve dinlemeye geçer. Onay bekleyen bir kart gelirse dinleme durur: kartı onayla ya
/// da vazgeç, sonra dinleme kendiliğinden sürer. Arama gibi kesintide duraklar; kesinti bitince devam eder. Kulaklık
/// takılıp çıkarılınca mikrofon yeniden kurulur; çıkarılırken okuma durur. Ses kaydı telefondan çıkmaz.
@Observable
final class VoiceConversation: AssistantTurnObserver {
    enum Phase: Equatable {
        case off
        /// Mikrofon açılıyor.
        case starting
        case listening
        /// Söylenen gönderildi, cevap bekleniyor.
        case sending
        case speaking
        /// Onay bekleyen kart var; kart kapanınca ya da dokununca dinler.
        case waitingForCard
        case paused(PauseReason)
    }

    enum PauseReason: Equatable {
        /// Arama ya da başka bir uygulama sesi kesti.
        case interrupted
        /// Uzun süre konuşma gelmedi.
        case idle
        /// Aylık mesaj hakkı doldu.
        case quota
        /// Yapay zeka onayı gerekiyor (onay sayfası açık).
        case consent
        /// Kulaklık çıkarıldı.
        case route
        case error(String)
    }

    private(set) var phase: Phase = .off
    /// Şimdiye kadar söylenen (canlı).
    private(set) var transcript = ""
    /// Mikrofon düzeyi (0...1).
    private(set) var level: Float = 0
    /// Başlama ve bitişte artar (haptik).
    private(set) var startTick = 0
    private(set) var stopTick = 0
    /// Asistan dilinde yalnızca temel ses yüklü: daha iyi ses indirme ipucu (dil başına bir kez, kapatılabilir).
    private(set) var showsVoiceQualityHint = false

    @ObservationIgnored let transcriber: any SpeechTranscribing
    @ObservationIgnored let speaker: any SpeechSpeaking
    /// Konuşmanın bittiği sayılan sessizlik (sn).
    @ObservationIgnored var silence: TimeInterval = 1.2
    /// Hiç konuşma gelmezse dinlemenin duraklayacağı süre (sn).
    @ObservationIgnored var idleTimeout: TimeInterval = 30
    @ObservationIgnored var clock: () -> TimeInterval = { ProcessInfo.processInfo.systemUptime }
    /// Konuşma tanıma ve sesli okuma dili (asistan dili; testlerde sabit).
    @ObservationIgnored var locale: () -> Locale = { AsstLanguage.locale }
    /// Ses ipucunun gösterildiği diller (testlerde bellekte).
    @ObservationIgnored var hintDefaults: UserDefaults = .standard

    @ObservationIgnored private weak var model: AssistantModel?
    /// Uygulamanın tek mağazası (uygulama boyunca yaşar).
    @ObservationIgnored private var store: AppStore?
    @ObservationIgnored private var detector = EndOfSpeechDetector()
    @ObservationIgnored private var listenTask: Task<Void, Never>?
    @ObservationIgnored private var watchTask: Task<Void, Never>?
    @ObservationIgnored private var observers: [Task<Void, Never>] = []
    @ObservationIgnored private var chunker = AsstSpeechChunker()
    @ObservationIgnored private var chunkMessage: UUID?
    @ObservationIgnored private var chunkText = ""
    @ObservationIgnored private var maskedAmounts = 0
    @ObservationIgnored private var turnFinished = false
    @ObservationIgnored private var afterSpeech: Phase?
    @ObservationIgnored private var awaitedCards: [UUID] = []
    @ObservationIgnored private var sessionActive = false
    @ObservationIgnored private var lastLevelUpdate: TimeInterval = 0

    var isActive: Bool { phase != .off }

    init(transcriber: (any SpeechTranscribing)? = nil, speaker: (any SpeechSpeaking)? = nil) {
        self.transcriber = transcriber ?? VoiceServices.makeTranscriber()
        self.speaker = speaker ?? SystemSpeechOutput()
        self.speaker.onIdle = { [weak self] in self?.speechDidFinish() }
    }

    // MARK: Aç ve kapat

    /// Başlıktaki düğme.
    func toggle(model: AssistantModel, store: AppStore) {
        if isActive { stop() } else { start(model: model, store: store) }
    }

    /// Sesli sohbeti açar: önce yapay zeka onayı (gerçek veride), sonra mikrofon izni.
    func start(model: AssistantModel, store: AppStore) {
        guard !isActive else { return }
        self.model = model
        self.store = store
        model.withConsent { [weak self] in self?.checkPermission() }
    }

    private func checkPermission() {
        guard let model else { return }
        switch transcriber.permission {
        case .granted: Task { await checkLanguageAndBegin() }
        case .undetermined: model.sheet = .microphone(voiceMode: true)
        case .denied: model.sheet = .microphoneDenied
        }
    }

    /// İzin ön ekranında "İzin ver".
    func requestPermissionAndStart() async {
        guard let model else { return }
        guard await transcriber.requestPermission() == .granted else {
            model.sheet = .microphoneDenied
            return
        }
        await checkLanguageAndBegin()
    }

    /// Asistan dilinde telefondaki tanıma hazır değilse (model indirilecek ya da dil yok) sayfa açılır; hazırsa başlar.
    private func checkLanguageAndBegin() async {
        guard let model, !isActive else { return }
        if let issue = AsstSpeechIssue(await transcriber.availability(for: locale()), voiceMode: true) {
            model.sheet = .speechLanguage(issue)
            return
        }
        begin()
    }

    private func begin() {
        guard let model, !isActive else { return }
        do {
            try VoiceAudioSession.activate()
            sessionActive = true
        } catch {
            model.showVoiceNotice(SpeechInputError.audio.message)
            return
        }
        model.turnObserver = self
        model.suppressAnnouncements = true
        observeAudioSession()
        startTick &+= 1
        showVoiceQualityHintIfNeeded()
        listen()
    }

    /// Asistan dilinde yalnızca temel ses varsa ipucu bir kez gösterilir (dil başına).
    private func showVoiceQualityHintIfNeeded() {
        let current = locale()
        let key = "yb.voiceQualityHintShown." + (current.language.languageCode?.identifier ?? "")
        guard !hintDefaults.bool(forKey: key), speaker.hasOnlyDefaultVoice(for: current) else { return }
        hintDefaults.set(true, forKey: key)
        showsVoiceQualityHint = true
    }

    /// İpucunun kapatma düğmesi.
    func dismissVoiceQualityHint() {
        showsVoiceQualityHint = false
    }

    /// Sesli sohbeti kapatır (çıkış düğmesi, sekme ya da uygulama değişince).
    func stop() {
        guard isActive else { return }
        listenTask?.cancel()
        listenTask = nil
        watchTask?.cancel()
        watchTask = nil
        observers.forEach { $0.cancel() }
        observers = []
        transcriber.cancel()
        afterSpeech = nil
        turnFinished = false
        phase = .off
        speaker.stop()
        transcript = ""
        level = 0
        showsVoiceQualityHint = false
        if let model, model.turnObserver === self {
            model.turnObserver = nil
            model.suppressAnnouncements = false
        }
        if sessionActive {
            sessionActive = false
            VoiceAudioSession.deactivate()
        }
        stopTick &+= 1
        if UIAccessibility.isVoiceOverRunning {
            UIAccessibility.post(notification: .announcement, argument: String(localized: .voiceEnded))
        }
    }

    /// Paneldeki ana düğme ya da panele dokunuş: dinlerken hemen gönderir, okurken keser ve dinler, duraklamışken dinler.
    func primaryAction() {
        switch phase {
        case .listening: finishListening(send: true)
        case .speaking, .waitingForCard, .paused: listen()
        case .off, .starting, .sending: break
        }
    }

    // MARK: Dinleme

    private func listen() {
        guard let model, let store else { return }
        afterSpeech = nil
        turnFinished = false
        speaker.stop()
        listenTask?.cancel()
        watchTask?.cancel()
        transcriber.cancel()
        guard model.canSend(store) else {
            phase = .paused(.quota)
            return
        }
        transcript = ""
        level = 0
        detector = EndOfSpeechDetector(silence: silence)
        phase = .starting
        listenTask = Task { [weak self] in
            guard let self else { return }
            do {
                let stream = try await self.transcriber.start(locale: self.locale())
                guard self.phase == .starting else {
                    self.transcriber.cancel()
                    return
                }
                self.phase = .listening
                self.watchSilence()
                for await event in stream {
                    guard self.phase == .listening else { return }
                    let now = self.clock()
                    switch event {
                    case .text(let text):
                        self.transcript = text
                        self.detector.observe(text: text, at: now)
                    case .level(let value):
                        self.detector.observe(level: value, at: now)
                        if now - self.lastLevelUpdate > 0.066 {
                            self.lastLevelUpdate = now
                            self.level = value
                        }
                    }
                }
            } catch {
                guard self.phase == .starting || self.phase == .listening else { return }
                let speechError = error as? SpeechInputError ?? .unavailable
                self.phase = .paused(.error(speechError.message))
            }
        }
    }

    /// Konuşma bitti mi (sessizlik) ya da hiç konuşma gelmedi mi, düzenli bakar.
    private func watchSilence() {
        let started = clock()
        watchTask = Task { [weak self] in
            while !Task.isCancelled {
                try? await Task.sleep(for: .milliseconds(100))
                guard let self, self.phase == .listening else { return }
                let now = self.clock()
                if self.detector.shouldFinish(at: now) {
                    self.finishListening(send: true)
                    return
                }
                if self.detector.text.isEmpty && now - started > self.idleTimeout {
                    self.finishListening(send: false)
                    return
                }
            }
        }
    }

    private func finishListening(send: Bool) {
        guard phase == .listening else { return }
        watchTask?.cancel()
        watchTask = nil
        phase = send ? .sending : .paused(.idle)
        level = 0
        Task { [weak self] in
            guard let self else { return }
            let final = await self.transcriber.finish()
            self.listenTask?.cancel()
            self.listenTask = nil
            guard send, self.phase == .sending else { return }
            let text = (final.isEmpty ? self.transcript : final).trimmingCharacters(in: .whitespacesAndNewlines)
            guard !text.isEmpty, let model = self.model, let store = self.store else {
                self.listen()
                return
            }
            self.transcript = text
            self.prepareForReply()
            if !model.send(text, store: store) {
                self.phase = model.canSend(store) ? .paused(.idle) : .paused(.quota)
            }
        }
    }

    private func prepareForReply() {
        chunker.reset()
        chunkMessage = nil
        chunkText = ""
        maskedAmounts = 0
        turnFinished = false
        afterSpeech = nil
        awaitedCards = []
    }

    // MARK: Cevabı okuma (AssistantTurnObserver)

    func assistantDidUpdate(text: String, in messageID: UUID) {
        guard phase == .sending || phase == .speaking else { return }
        if chunkMessage != messageID {
            flushChunk()
            chunker.reset()
            chunkMessage = messageID
        }
        chunkText = text
        if let chunk = chunker.next(in: text, final: false) { speak(chunk) }
    }

    func assistantDidFinishTurn(_ summary: AsstTurnSummary) {
        guard phase == .sending || phase == .speaking else { return }
        flushChunk()
        for note in summary.notes { speak(note, raw: true) }
        if maskedAmounts > 0 {
            speaker.enqueue(AsstSpeech.hiddenNotice(locale().language.languageCode?.identifier ?? AsstLanguage.code))
            if phase == .sending { phase = .speaking }
        }
        awaitedCards = summary.pendingProposals
        if summary.quotaExceeded {
            afterSpeech = .paused(.quota)
        } else if summary.consentRequired {
            afterSpeech = .paused(.consent)
        } else if !awaitedCards.isEmpty {
            afterSpeech = .waitingForCard
        }
        turnFinished = true
        if !speaker.isSpeaking { speechDidFinish() }
    }

    /// Akan balonun kalanını okur.
    private func flushChunk() {
        guard chunkMessage != nil else { return }
        if let rest = chunker.next(in: chunkText, final: true) { speak(rest) }
        chunkMessage = nil
        chunkText = ""
    }

    private func speak(_ source: String, raw: Bool = false) {
        let hidden = store?.amountsHidden ?? false
        let output = AsstSpeech.speakable(source, hidden: hidden, language: locale().language.languageCode?.identifier ?? "tr")
        if !raw { maskedAmounts += output.maskedAmounts }
        guard !output.text.isEmpty else { return }
        phase = .speaking
        speaker.enqueue(output.text)
    }

    /// Okuma bitti: tur da bittiyse sıradaki adım (dinle, kartı bekle, duraklat).
    private func speechDidFinish() {
        guard isActive, turnFinished else { return }
        guard phase == .speaking || phase == .sending else { return }
        turnFinished = false
        let next = afterSpeech
        afterSpeech = nil
        switch next {
        case .waitingForCard?:
            phase = .waitingForCard
            resumeIfCardsResolved()
        case .paused(let reason)?:
            phase = .paused(reason)
        default:
            listen()
        }
    }

    /// Onay bekleyen kartlar onaylandı ya da vazgeçildiyse dinleme sürer (ekran kart durumu değişince çağırır).
    func resumeIfCardsResolved() {
        guard phase == .waitingForCard, let model else { return }
        guard !awaitedCards.contains(where: model.isPendingProposal) else { return }
        awaitedCards = []
        listen()
    }

    // MARK: Ses oturumu olayları

    private func observeAudioSession() {
        observers.forEach { $0.cancel() }
        observers = [
            Task { [weak self] in
                for await note in NotificationCenter.default.notifications(named: AVAudioSession.interruptionNotification) {
                    guard let self else { return }
                    let type = (note.userInfo?[AVAudioSessionInterruptionTypeKey] as? UInt)
                        .flatMap(AVAudioSession.InterruptionType.init(rawValue:))
                    let options = (note.userInfo?[AVAudioSessionInterruptionOptionKey] as? UInt)
                        .map(AVAudioSession.InterruptionOptions.init(rawValue:)) ?? []
                    switch type {
                    case .began?: self.interrupted()
                    case .ended?: if options.contains(.shouldResume) { self.interruptionEnded() }
                    default: break
                    }
                }
            },
            Task { [weak self] in
                for await note in NotificationCenter.default.notifications(named: AVAudioSession.routeChangeNotification) {
                    guard let self else { return }
                    let reason = (note.userInfo?[AVAudioSessionRouteChangeReasonKey] as? UInt)
                        .flatMap(AVAudioSession.RouteChangeReason.init(rawValue:))
                    self.routeChanged(reason)
                }
            },
        ]
    }

    /// Arama ya da başka bir ses: dinleme ve okuma durur.
    private func interrupted() {
        guard isActive else { return }
        listenTask?.cancel()
        watchTask?.cancel()
        transcriber.cancel()
        afterSpeech = nil
        turnFinished = false
        phase = .paused(.interrupted)
        speaker.stop()
    }

    private func interruptionEnded() {
        guard phase == .paused(.interrupted) else { return }
        VoiceAudioSession.reactivate()
        listen()
    }

    /// Kulaklık takıldı ya da çıkarıldı: dinlerken mikrofon yeni aygıtla yeniden kurulur; çıkarılırken okuma durur.
    private func routeChanged(_ reason: AVAudioSession.RouteChangeReason?) {
        guard isActive else { return }
        switch reason {
        case .oldDeviceUnavailable?:
            if phase == .speaking || phase == .waitingForCard {
                afterSpeech = nil
                turnFinished = false
                phase = .paused(.route)
                speaker.stop()
            } else if phase == .listening || phase == .starting {
                listen()
            }
        case .newDeviceAvailable?:
            if phase == .listening || phase == .starting { listen() }
        default:
            break
        }
    }
}
