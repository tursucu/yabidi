import AVFoundation

/// Asistanın cevabını sesli okuyan servis. Canlıda `AVSpeechSynthesizer`; testlerde sahte.
@MainActor
protocol SpeechSpeaking: AnyObject {
    var isSpeaking: Bool { get }
    /// Metni okuma sırasına ekler.
    func enqueue(_ text: String)
    /// Okumayı hemen keser (sıra boşalır).
    func stop()
    /// Sıra boşalınca (okuma bitti ya da kesildi) çağrılır.
    var onIdle: (() -> Void)? { get set }
    /// Dilde yalnızca varsayılan kalitede ses mi yüklü (daha iyi ses indirme ipucu).
    func hasOnlyDefaultVoice(for locale: Locale) -> Bool
}

extension SpeechSpeaking {
    func hasOnlyDefaultVoice(for locale: Locale) -> Bool { false }
}

/// `AVSpeechSynthesizer` ile okuma: asistan dilinin cihazdaki en iyi sesi (premium > gelişmiş > varsayılan; bölgesi uyan
/// önce). Dil değişince (Ayarlar › Asistan dili) ses yeniden seçilir. Uygulamanın ses oturumunu kullanır
/// (`.playAndRecord`, hoparlörden). VoiceOver kullanıcısının hız ve ses tercihleri geçerlidir.
@MainActor
final class SystemSpeechOutput: NSObject, SpeechSpeaking, AVSpeechSynthesizerDelegate {
    private let synthesizer = AVSpeechSynthesizer()
    private var pending = 0
    private let locale: () -> Locale
    private var voice: AVSpeechSynthesisVoice?
    private var voiceTag: String?
    var onIdle: (() -> Void)?

    var isSpeaking: Bool { pending > 0 }

    init(locale: @escaping () -> Locale = { AsstLanguage.locale }) {
        self.locale = locale
        super.init()
        synthesizer.delegate = self
        synthesizer.usesApplicationAudioSession = true
    }

    /// Asistan dilinin sesi; dil değiştiyse yeniden seçilir.
    private var currentVoice: AVSpeechSynthesisVoice? {
        let current = locale()
        let tag = current.identifier(.bcp47)
        if tag != voiceTag {
            voice = Self.bestVoice(for: current)
            voiceTag = tag
        }
        return voice
    }

    func hasOnlyDefaultVoice(for locale: Locale) -> Bool {
        guard let best = Self.bestVoice(for: locale) else { return true }
        return best.quality != .premium && best.quality != .enhanced
    }

    func enqueue(_ text: String) {
        let trimmed = text.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !trimmed.isEmpty else { return }
        let utterance = AVSpeechUtterance(string: trimmed)
        utterance.voice = currentVoice
        utterance.prefersAssistiveTechnologySettings = true
        utterance.postUtteranceDelay = 0.05
        pending += 1
        synthesizer.speak(utterance)
    }

    func stop() {
        guard pending > 0 else { return }
        synthesizer.stopSpeaking(at: .immediate)
    }

    nonisolated func speechSynthesizer(_ synthesizer: AVSpeechSynthesizer, didFinish utterance: AVSpeechUtterance) {
        Task { @MainActor in self.utteranceEnded() }
    }

    nonisolated func speechSynthesizer(_ synthesizer: AVSpeechSynthesizer, didCancel utterance: AVSpeechUtterance) {
        Task { @MainActor in self.utteranceEnded() }
    }

    private func utteranceEnded() {
        pending = max(0, pending - 1)
        if pending == 0 { onIdle?() }
    }

    /// Dilin en iyi sesi: yeniliğe dönük ve kişisel sesler dışarıda; kalite, sonra bölge uyumu.
    static func bestVoice(for locale: Locale) -> AVSpeechSynthesisVoice? {
        let language = locale.language.languageCode?.identifier ?? "tr"
        let tag = locale.identifier(.bcp47)
        let candidates = AVSpeechSynthesisVoice.speechVoices().filter { voice in
            voice.language.hasPrefix(language)
                && !voice.voiceTraits.contains(.isNoveltyVoice)
                && !voice.voiceTraits.contains(.isPersonalVoice)
        }
        func score(_ voice: AVSpeechSynthesisVoice) -> Int {
            let quality = switch voice.quality {
            case .premium: 3
            case .enhanced: 2
            default: 1
            }
            return quality * 10 + (voice.language == tag ? 1 : 0)
        }
        return candidates.max { score($0) < score($1) } ?? AVSpeechSynthesisVoice(language: tag)
            ?? AVSpeechSynthesisVoice(language: language)
    }
}

// MARK: - Ses oturumu

/// Mikrofon ve okuma için uygulamanın ses oturumu: `.playAndRecord`, hoparlörden (`defaultToSpeaker`), diğer
/// uygulamaların sesi kısılır (`duckOthers`), AirPods gibi Bluetooth mikrofonlar kullanılabilir. Dikte ve sesli sohbet
/// birlikte kullanırsa oturum ikisi de bırakınca kapanır; kapanırken diğer uygulamalara haber verilir.
@MainActor
enum VoiceAudioSession {
    private static var users = 0
    /// Birim testlerinde kapatılır (sahte yazıya dökücü ve okuyucuyla ses donanımına dokunulmaz).
    static var isEnabled = true

    static func activate() throws {
        guard isEnabled else { return }
        if users == 0 {
            let session = AVAudioSession.sharedInstance()
            try session.setCategory(.playAndRecord, mode: .default,
                                    options: [.defaultToSpeaker, .duckOthers, .allowBluetoothHFP])
            try session.setActive(true)
        }
        users += 1
    }

    static func deactivate() {
        guard isEnabled, users > 0 else { return }
        users -= 1
        guard users == 0 else { return }
        try? AVAudioSession.sharedInstance().setActive(false, options: .notifyOthersOnDeactivation)
    }

    /// Kesinti bittikten sonra oturumu yeniden açar.
    static func reactivate() {
        guard isEnabled, users > 0 else { return }
        try? AVAudioSession.sharedInstance().setActive(true)
    }
}
