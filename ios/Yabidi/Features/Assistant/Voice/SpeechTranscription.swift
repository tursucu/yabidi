@preconcurrency import AVFoundation
import Speech
import os

// Konuşmayı telefonda yazıya dökme. Ses kaydı telefondan çıkmaz: yalnızca yazıya dönen metin, normal bir sohbet
// mesajı olarak gönderilir.
// - Dil `SpeechTranscriber` (iOS 26, SpeechAnalyzer) tarafından destekleniyorsa o kullanılır (gerekirse dil modeli
//   bir kez indirilir; indirilen yalnızca modeldir).
// - Desteklenmiyorsa `SFSpeechRecognizer`, `requiresOnDeviceRecognition` ile. Cihazda tanıma yoksa sunucu tanıması
//   kullanılmaz (ses telefondan çıkardı); mikrofon bunu söyler, klavyedeki dikte önerilir.
// Bugün Türkçe (tr-TR) `SpeechTranscriber`'da yok; Türkçede cihazdaki `SFSpeechRecognizer` çalışır. İngilizce
// yerelleştirme gelince `SpeechTranscriber` kendiliğinden devreye girer.

/// Yazıya dökmenin olayı.
enum TranscriptEvent: Equatable, Sendable {
    /// Şimdiye kadarki metnin tamamı (kesinleşen + henüz oynak kısım).
    case text(String)
    /// Mikrofon düzeyi (0...1).
    case level(Float)
}

enum SpeechPermission: Equatable, Sendable {
    case undetermined, granted, denied
}

/// Asistan dilinde telefondaki konuşma tanıma: hazır, dil modeli bir kez indirilecek (`SpeechTranscriber`), ya da bu
/// telefonda yok. Dikte ve sesli sohbet başlamadan bakılır; hazır değilse sayfa açılır, sessizce başlamaz.
enum SpeechAvailability: Equatable, Sendable {
    case ready, needsDownload, unsupported
}

enum SpeechInputError: Error, Equatable {
    /// Mikrofon ya da konuşma tanıma izni yok.
    case permissionDenied
    /// Bu dil için cihazda yazıya dökme yok.
    case unsupportedLanguage
    /// Tanıyıcı şu an kullanılamıyor (ör. dil modeli indirilemedi).
    case unavailable
    /// Mikrofon açılamadı.
    case audio

    var message: String {
        switch self {
        case .permissionDenied:
            String(localized: .speechErrorPermission)
        case .unsupportedLanguage:
            String(localized: .speechErrorLanguage)
        case .unavailable:
            String(localized: .speechErrorUnavailable)
        case .audio:
            String(localized: .speechErrorMicrophone)
        }
    }
}

/// Konuşmayı yazıya döken servis. Canlıda mikrofon ve telefondaki tanıyıcı (`DeviceSpeechTranscriber`); testlerde ve
/// DEBUG ekran görüntülerinde önceden yazılmış konuşma (`ScriptedSpeechTranscriber`).
@MainActor
protocol SpeechTranscribing: AnyObject {
    var permission: SpeechPermission { get }
    /// Mikrofon ve konuşma tanıma izinlerini sistemden ister (ilk dokunuşta, ön ekrandan sonra).
    func requestPermission() async -> SpeechPermission
    /// Dinlemeye başlar. Akış `finish()` ya da `cancel()` ile biter.
    func start(locale: Locale) async throws -> AsyncStream<TranscriptEvent>
    /// Kalan sesi işler ve son metni döndürür; akış biter.
    func finish() async -> String
    /// Hemen durdurur; akış biter.
    func cancel()
    /// Dilin telefondaki tanıma durumu (dinlemeden önce).
    func availability(for locale: Locale) async -> SpeechAvailability
    /// Dilin modelini indirir (`needsDownload`); ilerleme 0…1.
    func downloadModel(for locale: Locale, progress: @escaping @MainActor (Double) -> Void) async throws
}

extension SpeechTranscribing {
    func availability(for locale: Locale) async -> SpeechAvailability { .ready }
    func downloadModel(for locale: Locale, progress: @escaping @MainActor (Double) -> Void) async throws {}
}

// MARK: - Telefondaki tanıyıcı

@MainActor
final class DeviceSpeechTranscriber: SpeechTranscribing {
    private var capture: MicrophoneCapture?
    private var pipeline: (any TranscriptionPipeline)?
    private var continuation: AsyncStream<TranscriptEvent>.Continuation?

    private static let log = Logger(subsystem: "com.yabidi.app", category: "voice")

    var permission: SpeechPermission {
        let microphone = AVAudioApplication.shared.recordPermission
        let speech = SFSpeechRecognizer.authorizationStatus()
        if microphone == .denied || speech == .denied || speech == .restricted { return .denied }
        if microphone == .undetermined || speech == .notDetermined { return .undetermined }
        return .granted
    }

    func requestPermission() async -> SpeechPermission {
        if AVAudioApplication.shared.recordPermission == .undetermined {
            _ = await AVAudioApplication.requestRecordPermission()
        }
        if SFSpeechRecognizer.authorizationStatus() == .notDetermined {
            _ = await withCheckedContinuation { (continuation: CheckedContinuation<SFSpeechRecognizerAuthorizationStatus, Never>) in
                SFSpeechRecognizer.requestAuthorization { continuation.resume(returning: $0) }
            }
        }
        return permission
    }

    func start(locale: Locale) async throws -> AsyncStream<TranscriptEvent> {
        cancel()
        guard permission == .granted else { throw SpeechInputError.permissionDenied }
        let (stream, continuation) = AsyncStream.makeStream(of: TranscriptEvent.self, bufferingPolicy: .bufferingNewest(64))
        let pipeline = try await Self.makePipeline(locale: locale, continuation: continuation)
        let capture = MicrophoneCapture()
        do {
            try capture.start(onBuffer: { pipeline.append($0) }, onLevel: { continuation.yield(.level($0)) })
        } catch {
            Self.log.error("mikrofon açılamadı: \(String(describing: error), privacy: .public)")
            pipeline.cancel()
            continuation.finish()
            throw SpeechInputError.audio
        }
        self.pipeline = pipeline
        self.capture = capture
        self.continuation = continuation
        return stream
    }

    func finish() async -> String {
        capture?.stop()
        capture = nil
        guard let pipeline else { return "" }
        self.pipeline = nil
        let text = await pipeline.finish()
        continuation?.yield(.text(text))
        continuation?.finish()
        continuation = nil
        return text
    }

    func cancel() {
        capture?.stop()
        capture = nil
        pipeline?.cancel()
        pipeline = nil
        continuation?.finish()
        continuation = nil
    }

    /// `SpeechTranscriber` dili destekliyorsa modeli yüklü mü; desteklemiyorsa `SFSpeechRecognizer` bu dilde cihazda
    /// tanıyabiliyor mu (Türkçe bugün bu yoldan; dikte dili telefonda yoksa tanıyamaz).
    func availability(for locale: Locale) async -> SpeechAvailability {
        if SpeechTranscriber.isAvailable, let supported = await SpeechTranscriber.supportedLocale(equivalentTo: locale) {
            let installed = await SpeechTranscriber.installedLocales
            let tag = supported.identifier(.bcp47)
            return installed.contains { $0.identifier(.bcp47) == tag } ? .ready : .needsDownload
        }
        if let recognizer = SFSpeechRecognizer(locale: locale), recognizer.supportsOnDeviceRecognition { return .ready }
        return .unsupported
    }

    /// Dilin `SpeechTranscriber` modelini indirir (yalnızca model; ses gönderilmez).
    func downloadModel(for locale: Locale, progress: @escaping @MainActor (Double) -> Void) async throws {
        guard let supported = await SpeechTranscriber.supportedLocale(equivalentTo: locale) else {
            throw SpeechInputError.unsupportedLanguage
        }
        let transcriber = SpeechTranscriber(locale: supported, transcriptionOptions: [], reportingOptions: [], attributeOptions: [])
        guard let request = try await AssetInventory.assetInstallationRequest(supporting: [transcriber]) else { return }
        let observation = request.progress.observe(\.fractionCompleted, options: [.initial, .new]) { observed, _ in
            let fraction = observed.fractionCompleted
            Task { @MainActor in progress(fraction) }
        }
        defer { observation.invalidate() }
        do {
            try await request.downloadAndInstall()
        } catch {
            Self.log.error("dil modeli indirilemedi: \(String(describing: error), privacy: .public)")
            throw SpeechInputError.unavailable
        }
    }

    /// Dilin yazıya dökücüsü: `SpeechTranscriber` destekliyorsa o, yoksa telefondaki `SFSpeechRecognizer`.
    static func makePipeline(locale: Locale,
                             continuation: AsyncStream<TranscriptEvent>.Continuation) async throws -> any TranscriptionPipeline {
        if SpeechTranscriber.isAvailable, let supported = await SpeechTranscriber.supportedLocale(equivalentTo: locale) {
            do {
                return try await AnalyzerPipeline.make(locale: supported, continuation: continuation)
            } catch {
                // Model indirilemedi ya da çözümleyici açılamadı: telefondaki tanıyıcı denenir.
                log.error("SpeechAnalyzer açılamadı: \(String(describing: error), privacy: .public)")
            }
        }
        guard let recognizer = SFSpeechRecognizer(locale: locale) else { throw SpeechInputError.unsupportedLanguage }
        // Ses telefondan çıkmasın: yalnızca cihazda tanıma.
        guard recognizer.supportsOnDeviceRecognition else { throw SpeechInputError.unsupportedLanguage }
        guard recognizer.isAvailable else { throw SpeechInputError.unavailable }
        return RecognizerPipeline(recognizer: recognizer, continuation: continuation)
    }
}

// MARK: - Boru hatları

/// Ses parçalarını metne çeviren iç hat (ses iş parçacığından beslenir).
nonisolated protocol TranscriptionPipeline: AnyObject, Sendable {
    func append(_ buffer: AVAudioPCMBuffer)
    /// Ses bitti: son metni bekler.
    func finish() async -> String
    func cancel()
}

/// `SFSpeechRecognizer`, yalnızca cihazda (`requiresOnDeviceRecognition`).
nonisolated final class RecognizerPipeline: TranscriptionPipeline, @unchecked Sendable {
    private let request = SFSpeechAudioBufferRecognitionRequest()
    private var task: SFSpeechRecognitionTask?
    private let continuation: AsyncStream<TranscriptEvent>.Continuation
    private let lock = NSLock()
    private var latest = ""
    private var done = false
    private var waiter: CheckedContinuation<String, Never>?

    init(recognizer: SFSpeechRecognizer, continuation: AsyncStream<TranscriptEvent>.Continuation) {
        self.continuation = continuation
        request.shouldReportPartialResults = true
        request.requiresOnDeviceRecognition = true
        request.addsPunctuation = true
        request.taskHint = .dictation
        task = recognizer.recognitionTask(with: request) { [weak self] result, error in
            self?.handle(result: result, error: error)
        }
    }

    /// Tanıyıcının son hatası (tanı ve testler için; metin yoksa neden).
    var failure: String? { lock.withLock { failureText } }
    private var failureText: String?

    private func handle(result: SFSpeechRecognitionResult?, error: (any Error)?) {
        let (text, resume): (String, CheckedContinuation<String, Never>?) = lock.withLock {
            if let result { latest = result.bestTranscription.formattedString }
            if let error { failureText = (error as NSError).domain + " " + String((error as NSError).code) + ": " + error.localizedDescription }
            var resume: CheckedContinuation<String, Never>?
            if error != nil || result?.isFinal == true {
                done = true
                resume = waiter
                waiter = nil
            }
            return (latest, resume)
        }
        if result != nil { continuation.yield(.text(text)) }
        resume?.resume(returning: text)
    }

    func append(_ buffer: AVAudioPCMBuffer) {
        request.append(buffer)
    }

    func finish() async -> String {
        request.endAudio()
        return await withCheckedContinuation { continuation in
            let ready: String? = lock.withLock {
                if done { return latest }
                waiter = continuation
                return nil
            }
            if let ready {
                continuation.resume(returning: ready)
                return
            }
            // Son sonuç gecikirse eldeki metinle bitir.
            DispatchQueue.global().asyncAfter(deadline: .now() + 2) { [weak self] in self?.timeOut() }
        }
    }

    private func timeOut() {
        let (text, resume) = lock.withLock { () -> (String, CheckedContinuation<String, Never>?) in
            let resume = waiter
            waiter = nil
            done = true
            return (latest, resume)
        }
        task?.finish()
        resume?.resume(returning: text)
    }

    func cancel() {
        task?.cancel()
        let (text, resume) = lock.withLock { () -> (String, CheckedContinuation<String, Never>?) in
            let resume = waiter
            waiter = nil
            done = true
            return (latest, resume)
        }
        resume?.resume(returning: text)
    }
}

/// iOS 26 `SpeechAnalyzer` + `SpeechTranscriber`. Mikrofon biçimi çözümleyicinin istediği biçime çevrilir.
nonisolated final class AnalyzerPipeline: TranscriptionPipeline, @unchecked Sendable {
    private let analyzer: SpeechAnalyzer
    private let inputs: AsyncStream<AnalyzerInput>.Continuation
    private let format: AVAudioFormat?
    private let lock = NSLock()
    private var converter: AVAudioConverter?
    private var finalized = ""
    private var volatile = ""
    private var resultsTask: Task<Void, Never>?

    private init(analyzer: SpeechAnalyzer, inputs: AsyncStream<AnalyzerInput>.Continuation, format: AVAudioFormat?) {
        self.analyzer = analyzer
        self.inputs = inputs
        self.format = format
    }

    static func make(locale: Locale, continuation: AsyncStream<TranscriptEvent>.Continuation) async throws -> AnalyzerPipeline {
        let transcriber = SpeechTranscriber(locale: locale, transcriptionOptions: [], reportingOptions: [.volatileResults],
                                            attributeOptions: [])
        // Dil modeli yoksa bir kez indirilir (yalnızca model; ses gönderilmez).
        if let request = try await AssetInventory.assetInstallationRequest(supporting: [transcriber]) {
            try await request.downloadAndInstall()
        }
        let format = await SpeechAnalyzer.bestAvailableAudioFormat(compatibleWith: [transcriber])
        let analyzer = SpeechAnalyzer(modules: [transcriber])
        let (stream, inputs) = AsyncStream.makeStream(of: AnalyzerInput.self)
        let pipeline = AnalyzerPipeline(analyzer: analyzer, inputs: inputs, format: format)
        pipeline.resultsTask = Task.detached { [weak pipeline] in
            do {
                for try await result in transcriber.results {
                    guard let pipeline else { return }
                    let full = pipeline.record(String(result.text.characters), isFinal: result.isFinal)
                    continuation.yield(.text(full))
                }
            } catch {}
        }
        try await analyzer.start(inputSequence: stream)
        return pipeline
    }

    /// Kesinleşen parçalar birikir; oynak parça son hâliyle yer değiştirir.
    private func record(_ text: String, isFinal: Bool) -> String {
        lock.withLock {
            if isFinal {
                finalized = Self.join(finalized, text)
                volatile = ""
            } else {
                volatile = text
            }
            return Self.join(finalized, volatile)
        }
    }

    private static func join(_ a: String, _ b: String) -> String {
        let a = a.trimmingCharacters(in: .whitespaces)
        let b = b.trimmingCharacters(in: .whitespaces)
        if a.isEmpty { return b }
        if b.isEmpty { return a }
        return a + " " + b
    }

    func append(_ buffer: AVAudioPCMBuffer) {
        guard let converted = convert(buffer) else { return }
        inputs.yield(AnalyzerInput(buffer: converted))
    }

    private func convert(_ buffer: AVAudioPCMBuffer) -> AVAudioPCMBuffer? {
        guard let format, buffer.format != format else { return buffer }
        let converter: AVAudioConverter? = lock.withLock {
            if self.converter == nil || self.converter?.inputFormat != buffer.format {
                self.converter = AVAudioConverter(from: buffer.format, to: format)
            }
            return self.converter
        }
        guard let converter else { return nil }
        let ratio = format.sampleRate / buffer.format.sampleRate
        let capacity = AVAudioFrameCount((Double(buffer.frameLength) * ratio).rounded(.up)) + 1
        guard let output = AVAudioPCMBuffer(pcmFormat: format, frameCapacity: capacity) else { return nil }
        var supplied = false
        var error: NSError?
        converter.convert(to: output, error: &error) { _, status in
            if supplied {
                status.pointee = .noDataNow
                return nil
            }
            supplied = true
            status.pointee = .haveData
            return buffer
        }
        return error == nil ? output : nil
    }

    func finish() async -> String {
        inputs.finish()
        try? await analyzer.finalizeAndFinishThroughEndOfInput()
        await resultsTask?.value
        return lock.withLock { Self.join(finalized, volatile) }
    }

    func cancel() {
        inputs.finish()
        resultsTask?.cancel()
        let analyzer = analyzer
        Task { await analyzer.cancelAndFinishNow() }
    }
}

// MARK: - Mikrofon

/// `AVAudioEngine` giriş dokunuşu: ses parçalarını yazıya dökücüye verir, düzeyi (0...1) ölçer.
nonisolated final class MicrophoneCapture: @unchecked Sendable {
    private let engine = AVAudioEngine()

    func start(onBuffer: @escaping @Sendable (AVAudioPCMBuffer) -> Void, onLevel: @escaping @Sendable (Float) -> Void) throws {
        let input = engine.inputNode
        let format = input.outputFormat(forBus: 0)
        guard format.sampleRate > 0, format.channelCount > 0 else { throw SpeechInputError.audio }
        input.removeTap(onBus: 0)
        input.installTap(onBus: 0, bufferSize: 1024, format: format) { buffer, _ in
            onBuffer(buffer)
            onLevel(MicrophoneCapture.level(of: buffer))
        }
        engine.prepare()
        try engine.start()
    }

    func stop() {
        engine.inputNode.removeTap(onBus: 0)
        engine.stop()
    }

    /// RMS düzeyi: −50 dB ve altı 0, 0 dB 1.
    static func level(of buffer: AVAudioPCMBuffer) -> Float {
        guard let samples = buffer.floatChannelData?[0], buffer.frameLength > 0 else { return 0 }
        let count = Int(buffer.frameLength)
        var sum: Float = 0
        for i in 0..<count { sum += samples[i] * samples[i] }
        let rms = (sum / Float(count)).squareRoot()
        let decibels = 20 * log10(max(rms, 1e-7))
        return max(0, min(1, (decibels + 50) / 50))
    }
}

// MARK: - Senaryolu yazıya dökme (testler ve DEBUG)

/// Önceden yazılmış konuşmayı kelime kelime "yazıya döker": her dinlemede sıradaki metin. Metin bitince sessizlik
/// (düşük düzey) sürer; `finish()` son metni verir. Testlerde ve DEBUG'da `-ybVoiceScript "metin|metin"` ile.
@MainActor
final class ScriptedSpeechTranscriber: SpeechTranscribing {
    var scripts: [String]
    var wordInterval: Duration
    var permission: SpeechPermission = .granted
    var permissionAfterRequest: SpeechPermission = .granted
    /// Dilin telefondaki durumu (testler: indirme ve desteklenmeyen dil sayfaları); indirme `ready` yapar.
    var availabilityResult: SpeechAvailability = .ready
    private(set) var downloadCount = 0
    private(set) var startCount = 0
    private(set) var isListening = false
    private var task: Task<Void, Never>?
    private var continuation: AsyncStream<TranscriptEvent>.Continuation?
    private var current = ""

    init(scripts: [String], wordInterval: Duration = .milliseconds(280)) {
        self.scripts = scripts
        self.wordInterval = wordInterval
    }

    func requestPermission() async -> SpeechPermission {
        permission = permissionAfterRequest
        return permission
    }

    func start(locale: Locale) async throws -> AsyncStream<TranscriptEvent> {
        cancel()
        guard permission == .granted else { throw SpeechInputError.permissionDenied }
        let script = startCount < scripts.count ? scripts[startCount] : ""
        startCount += 1
        isListening = true
        current = ""
        let (stream, continuation) = AsyncStream.makeStream(of: TranscriptEvent.self)
        self.continuation = continuation
        let interval = wordInterval
        task = Task { [weak self] in
            var words: [Substring] = []
            for word in script.split(separator: " ") {
                try? await Task.sleep(for: interval)
                guard let self, !Task.isCancelled else { return }
                words.append(word)
                self.current = words.joined(separator: " ")
                continuation.yield(.level(0.7))
                continuation.yield(.text(self.current))
            }
            while !Task.isCancelled {
                try? await Task.sleep(for: .milliseconds(50))
                continuation.yield(.level(0.02))
            }
        }
        return stream
    }

    func finish() async -> String {
        let text = current
        stop()
        return text
    }

    func cancel() { stop() }

    func availability(for locale: Locale) async -> SpeechAvailability { availabilityResult }

    func downloadModel(for locale: Locale, progress: @escaping @MainActor (Double) -> Void) async throws {
        downloadCount += 1
        progress(1)
        availabilityResult = .ready
    }

    private func stop() {
        task?.cancel()
        task = nil
        continuation?.finish()
        continuation = nil
        isListening = false
    }
}

// MARK: - Kurulum

enum VoiceServices {
    /// Canlıda telefondaki tanıyıcı. DEBUG'da `-ybVoiceScript "kahve 85 lira ekle|bütçem nasıl"` verilirse mikrofonsuz
    /// senaryo (simülatörde ekran görüntüsü ve deneme için); `-ybSpeechAvailability needsDownload|unsupported` dil
    /// sayfalarını açtırır.
    static func makeTranscriber() -> any SpeechTranscribing {
        #if DEBUG
        if let script = UserDefaults.standard.string(forKey: "ybVoiceScript"), !script.isEmpty {
            let scripted = ScriptedSpeechTranscriber(scripts: script.components(separatedBy: "|"))
            switch UserDefaults.standard.string(forKey: "ybSpeechAvailability") {
            case "needsDownload": scripted.availabilityResult = .needsDownload
            case "unsupported": scripted.availabilityResult = .unsupported
            default: break
            }
            return scripted
        }
        #endif
        return DeviceSpeechTranscriber()
    }
}
