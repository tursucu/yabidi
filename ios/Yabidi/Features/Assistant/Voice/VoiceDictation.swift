import AVFoundation
import Observation
import UIKit

/// Giriş çubuğundaki mikrofon: dokununca konuşma telefonda canlı yazıya dökülür ve metin yazma alanında belirir;
/// tekrar dokununca (ya da alana dokununca) biter. Kullanıcı metni düzeltip kendisi gönderir. Önceden yazılmış metin
/// korunur, söylenenler sonuna eklenir. İzin ilk dokunuşta, ön ekrandan sonra istenir.
@Observable
final class VoiceDictation {
    enum State: Equatable { case idle, preparing, listening }

    private(set) var state: State = .idle
    /// Mikrofon düzeyi (0...1), dalga göstergesi için; saniyede en çok ~15 kez güncellenir.
    private(set) var level: Float = 0
    /// Başlama ve bitişte artar (haptik).
    private(set) var startTick = 0
    private(set) var stopTick = 0

    @ObservationIgnored let transcriber: any SpeechTranscribing
    @ObservationIgnored private weak var model: AssistantModel?
    @ObservationIgnored private var listenTask: Task<Void, Never>?
    @ObservationIgnored private var interruptionTask: Task<Void, Never>?
    /// Dinleme başlamadan yazma alanında olan metin.
    @ObservationIgnored private var base = ""
    @ObservationIgnored private var lastLevelUpdate: TimeInterval = 0
    @ObservationIgnored private var sessionActive = false

    var isListening: Bool { state == .listening }
    var isActive: Bool { state != .idle }

    init(transcriber: (any SpeechTranscribing)? = nil) {
        self.transcriber = transcriber ?? VoiceServices.makeTranscriber()
    }

    /// Mikrofon düğmesi: dinlemiyorsa başlar, dinliyorsa biter.
    func toggle(model: AssistantModel) {
        if isActive {
            Task { await stop() }
        } else {
            begin(model: model)
        }
    }

    /// İzin varsa dinlemeye başlar; ilk kullanımda izin ön ekranı, kapalıysa Ayarlar yönlendirmesi açılır.
    func begin(model: AssistantModel) {
        self.model = model
        switch transcriber.permission {
        case .granted: Task { await start() }
        case .undetermined: model.sheet = .microphone(voiceMode: false)
        case .denied: model.sheet = .microphoneDenied
        }
    }

    /// Ön ekranda "İzin ver": sistem istemleri açılır, izin çıkarsa dinleme başlar.
    func requestPermissionAndStart(model: AssistantModel) async {
        self.model = model
        guard await transcriber.requestPermission() == .granted else {
            model.sheet = .microphoneDenied
            return
        }
        await start()
    }

    private func start() async {
        guard state == .idle, let model else { return }
        state = .preparing
        // Asistan dilinde tanıma hazır değilse (model indirilecek ya da dil yok) sayfa açılır; sessizce başlamaz.
        let locale = AsstLanguage.locale
        if let issue = AsstSpeechIssue(await transcriber.availability(for: locale), voiceMode: false) {
            state = .idle
            model.sheet = .speechLanguage(issue)
            return
        }
        guard state == .preparing else { return }
        base = model.draft.trimmingCharacters(in: .whitespacesAndNewlines)
        do {
            try VoiceAudioSession.activate()
            sessionActive = true
            let stream = try await transcriber.start(locale: locale)
            guard state == .preparing else {
                transcriber.cancel()
                return
            }
            state = .listening
            startTick &+= 1
            observeInterruptions()
            listenTask = Task { [weak self] in
                for await event in stream {
                    guard let self, self.state == .listening else { return }
                    switch event {
                    case .text(let text):
                        self.model?.draft = Self.join(self.base, text)
                    case .level(let value):
                        self.updateLevel(value)
                    }
                }
            }
        } catch {
            state = .idle
            endSession()
            let speechError = error as? SpeechInputError ?? .unavailable
            if speechError == .permissionDenied {
                model.sheet = .microphoneDenied
            } else {
                model.showVoiceNotice(speechError.message)
            }
        }
    }

    /// Dinlemeyi bitirir; son metin yazma alanında kalır.
    func stop() async {
        guard state != .idle else { return }
        let wasListening = state == .listening
        state = .idle
        interruptionTask?.cancel()
        interruptionTask = nil
        let final = wasListening ? await transcriber.finish() : ""
        if !wasListening { transcriber.cancel() }
        listenTask?.cancel()
        listenTask = nil
        if !final.isEmpty { model?.draft = Self.join(base, final) }
        level = 0
        stopTick &+= 1
        endSession()
    }

    /// Hemen durdurur (sekme ya da uygulama değişti).
    func cancel() {
        guard state != .idle else { return }
        state = .idle
        interruptionTask?.cancel()
        interruptionTask = nil
        transcriber.cancel()
        listenTask?.cancel()
        listenTask = nil
        level = 0
        stopTick &+= 1
        endSession()
    }

    private func endSession() {
        guard sessionActive else { return }
        sessionActive = false
        VoiceAudioSession.deactivate()
    }

    private func updateLevel(_ value: Float) {
        let now = ProcessInfo.processInfo.systemUptime
        guard now - lastLevelUpdate > 0.066 else { return }
        lastLevelUpdate = now
        level = value
    }

    /// Telefon araması gibi bir kesintide dikte biter; o ana kadarki metin kalır.
    private func observeInterruptions() {
        interruptionTask?.cancel()
        interruptionTask = Task { [weak self] in
            for await note in NotificationCenter.default.notifications(named: AVAudioSession.interruptionNotification) {
                guard let self else { return }
                let raw = note.userInfo?[AVAudioSessionInterruptionTypeKey] as? UInt
                if raw.flatMap(AVAudioSession.InterruptionType.init(rawValue:)) == .began {
                    await self.stop()
                    return
                }
            }
        }
    }

    /// Yazma alanındaki metin + söylenenler.
    static func join(_ base: String, _ text: String) -> String {
        let spoken = text.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !base.isEmpty else { return spoken }
        guard !spoken.isEmpty else { return base }
        return base + " " + spoken
    }
}
