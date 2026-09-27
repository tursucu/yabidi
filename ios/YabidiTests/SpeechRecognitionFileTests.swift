import AVFoundation
import Foundation
import Speech
import Testing
@testable import Yabidi

/// Gerçek tanıyıcıyla uçtan uca: cümle `AVSpeechSynthesizer.write` ile ses dosyasına yazılır, dosyanın ses parçaları
/// uygulamanın yazıya dökme hattına (mikrofon yerine) verilir ve çıkan metin sohbet mesajı olarak gönderilir.
/// Canlı mikrofon kullanılmaz. Konuşma tanıma izni ya da cihazda tanıma yoksa testler atlanır (nedeni yazılır).
@MainActor
@Suite(.serialized)
struct SpeechRecognitionFileTests {
    init() {
        AIConsent.markGranted()
        VoiceAudioSession.isEnabled = false
    }

    /// Türkçe cihaz içi tanıma: izin var ve bu cihazda Türkçe model var (simülatörde yok; gerçek telefonda koşar).
    nonisolated static var turkishOnDevice: Bool {
        SFSpeechRecognizer.authorizationStatus() == .authorized
            && SFSpeechRecognizer(locale: Locale(identifier: "tr-TR"))?.supportsOnDeviceRecognition == true
    }

    @Test(.enabled(if: turkishOnDevice, "Konuşma tanıma izni ya da cihazda Türkçe tanıma yok (simülatör)"))
    func turkishSpeechIsTranscribedOnDeviceAndSent() async throws {
        let locale = Locale(identifier: "tr-TR")
        let url = try await Self.synthesize("kahve seksen beş lira ekle", language: "tr-TR")
        defer { try? FileManager.default.removeItem(at: url) }
        let (events, continuation) = AsyncStream.makeStream(of: TranscriptEvent.self)
        // Türkçe SpeechTranscriber'da yoksa telefondaki SFSpeechRecognizer seçilir (yalnızca cihazda tanıma).
        let pipeline = try await DeviceSpeechTranscriber.makePipeline(locale: locale, continuation: continuation)
        #expect(pipeline is RecognizerPipeline || pipeline is AnalyzerPipeline)
        try Self.feed(url, into: pipeline)
        let text = await pipeline.finish()
        continuation.finish()
        var partials = 0
        for await event in events { if case .text = event { partials += 1 } }

        #expect(partials > 0)
        let folded = AsstParser.fold(text.lowercased(with: Locale(identifier: "tr_TR")))
        #expect(folded.contains("kahve"), "yazıya dökülen: \(text)")

        // Metin normal bir mesaj olarak gider (yerel motor: kart çıkar).
        let model = AssistantModel(engine: LocalAssistantEngine.instant())
        #expect(model.send(text, store: AppStore(mode: .demo)))
        #expect(await waitUntil { model.turnTick == 1 })
        #expect(model.userTexts == [text.trimmingCharacters(in: .whitespacesAndNewlines)])
    }

    @Test(.enabled(if: SpeechTranscriber.isAvailable, "SpeechTranscriber bu cihazda yok (simülatör)"))
    func englishSpeechIsTranscribedWithSpeechAnalyzer() async throws {
        guard let locale = await SpeechTranscriber.supportedLocale(equivalentTo: Locale(identifier: "en-US")) else {
            Issue.record("en-US SpeechTranscriber'da olmalı")
            return
        }
        let url = try await Self.synthesize("add coffee for eighty five dollars", language: "en-US")
        defer { try? FileManager.default.removeItem(at: url) }
        let (_, continuation) = AsyncStream.makeStream(of: TranscriptEvent.self)
        let pipeline: AnalyzerPipeline
        do {
            pipeline = try await AnalyzerPipeline.make(locale: locale, continuation: continuation)
        } catch {
            // Dil modeli bu ortamda indirilemedi (ağ yok); hat yine de SFSpeechRecognizer'a düşebilir.
            withKnownIssue("SpeechAnalyzer dil modeli yüklenemedi: \(error)") { throw error }
            return
        }
        try Self.feed(url, into: pipeline)
        let text = await pipeline.finish()
        continuation.finish()
        #expect(text.lowercased().contains("coffee"), "yazıya dökülen: \(text)")
    }

    // MARK: Yardımcılar

    /// Cümleyi sentezleyip PCM ses dosyasına yazar.
    static func synthesize(_ text: String, language: String) async throws -> URL {
        let synthesizer = AVSpeechSynthesizer()
        let utterance = AVSpeechUtterance(string: text)
        utterance.voice = AVSpeechSynthesisVoice(language: language)
        let url = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString + ".caf")
        let writer = BufferWriter(url: url)
        try await withCheckedThrowingContinuation { (continuation: CheckedContinuation<Void, any Error>) in
            synthesizer.write(utterance) { buffer in
                writer.handle(buffer, continuation)
            }
        }
        _ = synthesizer
        #expect(writer.frames > 0, "sentezlenen ses boş")
        return url
    }

    /// Dosyanın ses parçalarını mikrofon yerine hatta verir.
    static func feed(_ url: URL, into pipeline: any TranscriptionPipeline) throws {
        let file = try AVAudioFile(forReading: url)
        let format = file.processingFormat
        while file.framePosition < file.length {
            guard let buffer = AVAudioPCMBuffer(pcmFormat: format, frameCapacity: 4096) else { break }
            try file.read(into: buffer)
            if buffer.frameLength == 0 { break }
            pipeline.append(buffer)
        }
    }
}

/// `AVSpeechSynthesizer.write` parçalarını dosyaya yazar; boş parça bitişi gösterir.
private final class BufferWriter: @unchecked Sendable {
    private let url: URL
    private var file: AVAudioFile?
    private var done = false
    private(set) var frames: AVAudioFramePosition = 0

    init(url: URL) { self.url = url }

    func handle(_ buffer: AVAudioBuffer, _ continuation: CheckedContinuation<Void, any Error>) {
        guard !done else { return }
        guard let pcm = buffer as? AVAudioPCMBuffer else { return }
        if pcm.frameLength == 0 {
            done = true
            file = nil
            continuation.resume()
            return
        }
        do {
            if file == nil {
                file = try AVAudioFile(forWriting: url, settings: pcm.format.settings, commonFormat: pcm.format.commonFormat,
                                       interleaved: pcm.format.isInterleaved)
            }
            try file?.write(from: pcm)
            frames += AVAudioFramePosition(pcm.frameLength)
        } catch {
            done = true
            file = nil
            continuation.resume(throwing: error)
        }
    }
}

/// Tanıyıcı seçimi: cihazda tanıma yoksa sunucu tanımasına düşülmez (ses telefondan çıkmaz).
@MainActor
@Suite struct SpeechPipelineSelectionTests {
    @Test func languageWithoutOnDeviceRecognitionIsRefused() async throws {
        let locale = Locale(identifier: "tr-TR")
        // Yalnızca SpeechTranscriber'ın olmadığı ve Türkçenin cihazda tanınmadığı ortamda (simülatör) anlamlı.
        guard !SpeechTranscriber.isAvailable,
              SFSpeechRecognizer(locale: locale)?.supportsOnDeviceRecognition == false else { return }
        let (_, continuation) = AsyncStream.makeStream(of: TranscriptEvent.self)
        await #expect(throws: SpeechInputError.unsupportedLanguage) {
            _ = try await DeviceSpeechTranscriber.makePipeline(locale: locale, continuation: continuation)
        }
    }
}
