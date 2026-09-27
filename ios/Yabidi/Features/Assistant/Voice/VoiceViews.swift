import SwiftUI

// MARK: - Ses düzeyi

/// Dört çubuklu ses düzeyi göstergesi (dinlerken mikrofon düzeyi, okurken hafif nabız). Hareketi Azalt açıkken sabit.
/// Süstür; durumu metin anlatır, VoiceOver okumaz.
struct AsstVoiceLevel: View {
    var level: Float
    var speaking = false
    var tint: Color = .ybPrimary
    @Environment(\.accessibilityReduceMotion) private var reduceMotion

    var body: some View {
        TimelineView(.animation(minimumInterval: 1 / 20, paused: reduceMotion || !speaking)) { context in
            let t = context.date.timeIntervalSinceReferenceDate
            HStack(alignment: .center, spacing: 3) {
                ForEach(0..<4, id: \.self) { index in
                    Capsule()
                        .fill(tint)
                        .frame(width: 3, height: height(index, time: t))
                }
            }
            .frame(width: 21, height: 18)
            .animation(reduceMotion ? nil : .easeOut(duration: 0.12), value: level)
        }
        .accessibilityHidden(true)
    }

    private func height(_ index: Int, time: TimeInterval) -> CGFloat {
        let weights: [CGFloat] = [0.55, 1, 0.8, 0.45]
        let value: CGFloat
        if reduceMotion {
            value = speaking ? 0.6 : CGFloat(min(max(level, 0), 1))
        } else if speaking {
            value = 0.35 + 0.35 * CGFloat((sin(time * 6 + Double(index) * 1.3) + 1) / 2)
        } else {
            value = CGFloat(min(max(level, 0), 1))
        }
        return max(4, 18 * value * weights[index])
    }
}

// MARK: - Sesli sohbet paneli

/// Sesli sohbet açıkken giriş çubuğunun yerindeki cam panel: çıkış (X), durum ve canlı metin, ana düğme.
/// Ana düğme dinlerken hemen gönderir, okurken keser, duraklamışken dinler. Okurken panelin kendisine dokunmak da keser.
struct AsstVoicePanel: View {
    let voice: VoiceConversation

    var body: some View {
        GlassEffectContainer(spacing: YBSpace.s2) {
            HStack(alignment: .center, spacing: YBSpace.s2) {
                Button {
                    voice.stop()
                } label: {
                    Image(systemName: "xmark")
                        .font(.system(size: 16, weight: .semibold))
                        .foregroundStyle(.ybText)
                        .frame(width: YBSize.touchMin, height: YBSize.touchMin)
                        .contentShape(Circle())
                }
                .buttonStyle(.plain)
                .glassEffect(.regular.interactive(), in: .circle)
                .accessibilityLabel(.voiceClose)

                HStack(alignment: .center, spacing: YBSpace.s3) {
                    AsstVoiceLevel(level: voice.level, speaking: voice.phase == .speaking,
                                   tint: isAttention ? .ybWarning : .ybPrimary)
                    VStack(alignment: .leading, spacing: 2) {
                        Text(title)
                            .font(.subheadline.weight(.semibold))
                            .foregroundStyle(.ybText)
                        if let detail {
                            Text(detail)
                                .font(.footnote)
                                .foregroundStyle(.ybTextSecondary)
                                .lineLimit(3)
                                .truncationMode(.head)
                        }
                    }
                    .frame(maxWidth: .infinity, alignment: .leading)
                    primaryButton
                }
                .padding(.leading, YBSpace.s4)
                .padding(.trailing, 6)
                .padding(.vertical, 6)
                .frame(minHeight: YBSize.controlMd + 12)
                .contentShape(RoundedRectangle(cornerRadius: 26, style: .continuous))
                .onTapGesture { if voice.phase == .speaking { voice.primaryAction() } }
                .glassEffect(.regular, in: RoundedRectangle(cornerRadius: 26, style: .continuous))
                .accessibilityElement(children: .contain)
            }
        }
    }

    private var primaryButton: some View {
        Button {
            voice.primaryAction()
        } label: {
            ZStack {
                Circle().fill(primaryEnabled ? Color.ybPrimary : Color.ybSurface2)
                if voice.phase == .starting || voice.phase == .sending {
                    ProgressView().tint(.ybOnPrimary)
                } else {
                    Image(systemName: primarySymbol)
                        .font(.system(size: 16, weight: .bold))
                        .foregroundStyle(primaryEnabled ? Color.ybOnPrimary : Color.ybTextDisabled)
                }
            }
            .frame(width: 40, height: 40)
            .frame(width: YBSize.touchMin, height: YBSize.touchMin)
            .contentShape(Circle())
        }
        .buttonStyle(.plain)
        .disabled(!primaryEnabled)
        .accessibilityLabel(primaryLabel)
    }

    private var isAttention: Bool {
        if case .paused = voice.phase { return true }
        return voice.phase == .waitingForCard
    }

    private var title: String {
        switch voice.phase {
        case .off, .starting: String(localized: .voiceStatusStarting)
        case .listening: String(localized: .voiceStatusListening)
        case .sending: String(localized: .voiceStatusSent)
        case .speaking: String(localized: .voiceStatusSpeaking)
        case .waitingForCard: String(localized: .voiceStatusWaitingForCard)
        case .paused(.quota): String(localized: .assistantChipQuotaReachedA11yValue)
        case .paused(.consent): String(localized: .voiceStatusConsent)
        case .paused(.error): String(localized: .voiceStatusError)
        case .paused(.idle): String(localized: .voiceStatusIdle)
        case .paused(.interrupted), .paused(.route): String(localized: .recurringSectionPaused)
        }
    }

    private var detail: String? {
        switch voice.phase {
        case .listening:
            voice.transcript.isEmpty ? String(localized: .voiceDetailListening) : voice.transcript
        case .sending:
            voice.transcript.isEmpty ? nil : voice.transcript
        case .speaking:
            String(localized: .voiceDetailSpeaking)
        case .waitingForCard:
            String(localized: .voiceDetailWaitingForCard)
        case .paused(.quota):
            String(localized: .voiceDetailQuota)
        case .paused(.consent):
            String(localized: .voiceDetailConsent)
        case .paused(.error(let message)):
            message
        case .paused:
            String(localized: .voiceDetailPaused)
        case .off, .starting:
            nil
        }
    }

    private var primarySymbol: String {
        switch voice.phase {
        case .listening: "arrow.up"
        case .speaking: "stop.fill"
        default: "mic.fill"
        }
    }

    private var primaryLabel: Text {
        switch voice.phase {
        case .listening: Text(.voiceActionSendNow)
        case .speaking: Text(.voiceActionStopSpeaking)
        case .starting, .sending: Text(.voiceActionWaiting)
        default: Text(.voiceActionStartListening)
        }
    }

    private var primaryEnabled: Bool {
        switch voice.phase {
        case .listening, .speaking, .waitingForCard: true
        case .paused(let reason): reason != .quota
        case .off, .starting, .sending: false
        }
    }
}

// MARK: - Alt sayfalar

/// Asistan ekranının alttan açılan sayfaları: yapay zeka onayı, mikrofon izni, izin kapalı, konuşma tanıma dili,
/// belge sorunu, bildir.
struct AsstSheetContent: View {
    let sheet: AsstSheet
    /// Sayfa kapandıktan sonra çalışacak iş (sistem izin istemi, dinlemeye başlama).
    let after: (@escaping () -> Void) -> Void
    let dictation: VoiceDictation
    let voice: VoiceConversation
    @Environment(AppStore.self) private var store
    @Environment(AssistantModel.self) private var model
    @Environment(Router.self) private var router
    @Environment(\.openURL) private var openURL

    var body: some View {
        switch sheet {
        case .consent:
            YBFittedSheet {
                AsstConsentPrimer(busy: model.consentBusy, error: model.consentError,
                                  onAccept: { model.answerConsent(true) }, onDecline: { model.answerConsent(false) })
            }
        case .microphone(let voiceMode):
            YBFittedSheet {
                YBPermissionPrimer(
                    systemImage: voiceMode ? "waveform" : "mic",
                    title: voiceMode ? Text(.assistantVoiceToggleLabel) : Text(.assistantComposerDictateA11yLabel),
                    message: Text(.voicePermissionMessage),
                    benefits: Self.microphoneBenefits(voiceMode: voiceMode),
                    primaryTitle: Text(.voicePermissionAllow),
                    onPrimary: {
                        after {
                            Task {
                                if voiceMode {
                                    await voice.requestPermissionAndStart()
                                } else {
                                    await dictation.requestPermissionAndStart(model: model)
                                }
                            }
                        }
                        model.sheet = nil
                    },
                    onSecondary: { model.sheet = nil })
            }
        case .microphoneDenied:
            YBFittedSheet {
                YBPermissionPrimer(
                    systemImage: "mic.slash",
                    title: Text(.voicePermissionDeniedTitle),
                    message: Text(.voicePermissionDeniedMessage),
                    primaryTitle: Text(.voicePermissionOpenSettings),
                    secondaryTitle: Text(.commonCancel),
                    onPrimary: {
                        model.sheet = nil
                        if let url = URL(string: UIApplication.openSettingsURLString) { openURL(url) }
                    },
                    onSecondary: { model.sheet = nil })
            }
        case .speechLanguage(let issue):
            YBFittedSheet {
                AsstSpeechLanguageSheet(
                    issue: issue,
                    transcriber: issue.voiceMode ? voice.transcriber : dictation.transcriber,
                    onReady: {
                        // Dil hazır: sayfa kapanınca dinleme ya da sesli sohbet başlar.
                        after {
                            if issue.voiceMode {
                                voice.start(model: model, store: store)
                            } else {
                                dictation.begin(model: model)
                            }
                        }
                        model.sheet = nil
                    },
                    onClose: { model.sheet = nil })
            }
        case .attachmentIssue(let issue):
            YBFittedSheet {
                AsstAttachmentIssueSheet(issue: issue, onRetry: {
                    // Sayfa kapanınca aynı yoldan yeniden: kamera, galeri ya da Dosyalar (kamera yoksa galeri).
                    let retry: AttachRequest = switch (issue.kind, issue.source) {
                    case (.camera, _): .photo
                    case (_, .camera): .camera
                    case (_, .photo): .photo
                    case (_, .file): .file
                    }
                    after { router.requestAttachment(retry) }
                    model.sheet = nil
                }, onManual: {
                    after { router.present(.addTransaction()) }
                    model.sheet = nil
                }, onClose: { model.sheet = nil })
            }
        case .report(let messageID):
            YBFittedSheet {
                AsstReportForm(messageID: messageID)
            }
        }
    }

    private static func microphoneBenefits(voiceMode: Bool) -> [YBPermissionPrimer.Benefit] {
        let privacy = YBPermissionPrimer.Benefit(systemImage: "lock",
                                                 text: String(localized: .voiceBenefitTextOnly))
        if voiceMode {
            return [
                YBPermissionPrimer.Benefit(systemImage: "waveform",
                                           text: String(localized: .voiceBenefitAutoSend)),
                YBPermissionPrimer.Benefit(systemImage: "hand.tap",
                                           text: String(localized: .voiceBenefitInterrupt)),
                privacy,
            ]
        }
        return [
            YBPermissionPrimer.Benefit(systemImage: "text.cursor",
                                       text: String(localized: .voiceBenefitEditBeforeSend)),
            privacy,
        ]
    }
}

// MARK: - Belge sorunu

/// Belge okunamadı ya da kamera açılamadı: neden ve sonraki adım. Hiçbir şey gönderilmedi, mesaj sayılmadı.
/// - Çok büyük dosya ve açılamayan dosya: "Dosya seç" (ya da aynı yol: yeniden çek, başka fotoğraf).
/// - Yazı bulunamadı: fotoğraf ipuçları, "Tekrar çek" / "Fotoğraf seç" ve "Elle gir".
/// - Kamera yok: "Fotoğraf seç".
struct AsstAttachmentIssueSheet: View {
    let issue: AsstAttachmentIssue
    let onRetry: () -> Void
    let onManual: () -> Void
    let onClose: () -> Void

    var body: some View {
        YBPermissionPrimer(
            systemImage: symbol,
            title: title,
            message: Text(issue.message),
            benefits: issue.kind == .noText ? Self.photoTips : [],
            primaryTitle: retryTitle,
            secondaryTitle: issue.kind == .noText ? Text(.assistantActionEnterManually) : Text(.commonClose),
            onPrimary: onRetry,
            onSecondary: issue.kind == .noText ? onManual : onClose)
    }

    private var symbol: String {
        switch issue.kind {
        case .tooBig: "doc.badge.ellipsis"
        case .noText: "text.viewfinder"
        case .cantOpen: "doc.badge.gearshape"
        case .camera: "camera"
        }
    }

    private var title: Text {
        switch issue.kind {
        case .tooBig: Text(.assistantAttachmentErrorTooBigTitle)
        case .noText: Text(.assistantAttachmentErrorNoTextTitle)
        case .cantOpen: Text(.assistantAttachmentErrorCantOpenTitle)
        case .camera: Text(.assistantAttachmentErrorCameraTitle)
        }
    }

    /// Aynı yoldan yeniden: kamerayla çekildiyse "Tekrar çek", galeriden "Fotoğraf seç", dosyadan "Dosya seç".
    private var retryTitle: Text {
        if issue.kind == .camera { return Text(.assistantAttachChoosePhoto) }
        return switch issue.source {
        case .camera: Text(.assistantCardReceiptErrorRetake)
        case .photo: Text(.assistantAttachChoosePhoto)
        case .file: Text(.assistantAttachChooseFile)
        }
    }

    private static var photoTips: [YBPermissionPrimer.Benefit] {
        [
            YBPermissionPrimer.Benefit(systemImage: "rectangle.portrait", text: .assistantCardReceiptErrorTipFlat),
            YBPermissionPrimer.Benefit(systemImage: "sun.max", text: .assistantCardReceiptErrorTipLight),
            YBPermissionPrimer.Benefit(systemImage: "viewfinder", text: .assistantCardReceiptErrorTipFrame),
        ]
    }
}

// MARK: - Konuşma tanıma dili

/// Asistan dilinde telefondaki konuşma tanıma hazır değil. Model indirilecekse "İndir" (ilerlemesiyle); o dilde tanıma
/// yoksa sonraki adım (klavye ve dikte ya da başka dil). Her iki durumda asistan dili buradan değiştirilebilir; yeni dil
/// hazırsa dinleme başlar. Kapatınca dinlenmez, yazarak devam edilir.
struct AsstSpeechLanguageSheet: View {
    let issue: AsstSpeechIssue
    let transcriber: any SpeechTranscribing
    let onReady: () -> Void
    let onClose: () -> Void

    @State private var kind: AsstSpeechIssue.Kind
    @State private var language = AsstLanguage.current
    @State private var downloading = false
    @State private var progress: Double = 0
    @State private var failed = false

    init(issue: AsstSpeechIssue, transcriber: any SpeechTranscribing, onReady: @escaping () -> Void, onClose: @escaping () -> Void) {
        self.issue = issue
        self.transcriber = transcriber
        self.onReady = onReady
        self.onClose = onClose
        _kind = State(initialValue: issue.kind)
    }

    var body: some View {
        let name = AsstLanguage.displayName(language)
        VStack(spacing: YBSpace.s5) {
            VStack(spacing: YBSpace.s3) {
                Image(systemName: kind == .needsDownload ? "arrow.down.circle" : "mic.slash")
                    .font(.system(size: 32, weight: .semibold))
                    .foregroundStyle(.ybPrimary)
                    .frame(width: 80, height: 80)
                    .background(.ybPrimarySoft, in: Circle())
                    .accessibilityHidden(true)
                Text(kind == .needsDownload ? .assistantSpeechDownloadTitle(languageName: name)
                                            : .assistantSpeechUnsupportedTitle(languageName: name))
                    .font(.ybTitle2)
                    .foregroundStyle(.ybText)
                    .accessibilityAddTraits(.isHeader)
                Text(kind == .needsDownload ? .assistantSpeechDownloadMessage : .assistantSpeechUnsupportedMessage)
                    .font(.body)
                    .foregroundStyle(.ybTextSecondary)
            }
            .multilineTextAlignment(.center)
            .fixedSize(horizontal: false, vertical: true)

            VStack(spacing: YBSpace.s2) {
                if kind == .needsDownload {
                    Button(action: download) {
                        Text(.assistantSpeechDownloadAction).ybBusy(downloading)
                    }
                    .buttonStyle(.yb(.primary, size: .block))
                    .disabled(downloading)
                }
                Menu {
                    Picker(selection: choiceBinding) {
                        ForEach(AsstLanguage.Choice.allCases) { choice in
                            Text(verbatim: choice.title).tag(choice)
                        }
                    } label: {
                        Text(.assistantSpeechChangeLanguage)
                    }
                } label: {
                    Text(.assistantSpeechChangeLanguage)
                        .frame(maxWidth: .infinity)
                }
                .buttonStyle(.yb(kind == .needsDownload ? .text : .primary, size: kind == .needsDownload ? .regular : .block))
                .disabled(downloading)
                Button(action: onClose) { Text(.commonNotNow) }
                    .buttonStyle(.yb(.text))
                    .disabled(downloading)
                if downloading || failed {
                    Group {
                        if failed {
                            Text(.assistantSpeechDownloadFailed).foregroundStyle(.ybNegative)
                        } else {
                            Text(.assistantSpeechDownloadProgress(percent: Fmt.percent(progress * 100)))
                                .foregroundStyle(.ybTextSecondary)
                                .monospacedDigit()
                        }
                    }
                    .font(.footnote)
                    .multilineTextAlignment(.center)
                    .fixedSize(horizontal: false, vertical: true)
                }
            }
        }
        .padding(.horizontal, YBSpace.s5)
        .padding(.top, YBSpace.s8)
        .padding(.bottom, YBSpace.s3)
        .sensoryFeedback(.success, trigger: downloading == false && progress >= 1)
    }

    private var choiceBinding: Binding<AsstLanguage.Choice> {
        Binding(get: { AsstLanguage.choice }, set: { choice in
            AsstLanguage.choice = choice
            Task { await recheck() }
        })
    }

    /// Dil değişti: yeni dil hazırsa dinleme başlar, değilse sayfa yeni dile göre yazılır.
    private func recheck() async {
        language = AsstLanguage.current
        failed = false
        guard let next = AsstSpeechIssue(await transcriber.availability(for: AsstLanguage.locale), voiceMode: issue.voiceMode) else {
            onReady()
            return
        }
        kind = next.kind
    }

    private func download() {
        downloading = true
        failed = false
        progress = 0
        Task {
            do {
                try await transcriber.downloadModel(for: AsstLanguage.locale) { progress = $0 }
                downloading = false
                onReady()
            } catch {
                downloading = false
                failed = true
            }
        }
    }
}

extension AsstLanguage.Choice {
    /// Seçeneğin adı: Otomatik arayüzün dilinde, diller kendi dillerinde ("Türkçe", "English", "Français").
    var title: String {
        switch self {
        case .automatic: String(localized: .assistantSettingsLanguageAutomatic)
        case .turkish: AsstLanguage.endonym(.tr)
        case .english: AsstLanguage.endonym(.en)
        case .french: AsstLanguage.endonym(.fr)
        }
    }
}

// MARK: - Daha iyi ses ipucu

/// Sesli sohbet açıkken, asistan dilinde yalnızca temel ses yüklüyse bir kez: daha kaliteli sesin nereden indirileceği.
struct AsstVoiceQualityHint: View {
    let onClose: () -> Void

    var body: some View {
        HStack(alignment: .top, spacing: YBSpace.s3) {
            Image(systemName: "speaker.wave.2")
                .font(.system(size: 16, weight: .semibold))
                .foregroundStyle(.ybPrimary)
                .padding(.top, 2)
                .accessibilityHidden(true)
            VStack(alignment: .leading, spacing: 2) {
                Text(.voiceQualityHintTitle)
                    .font(.subheadline.weight(.semibold))
                    .foregroundStyle(.ybText)
                Text(.voiceQualityHintMessage(languageName: AsstLanguage.displayName(AsstLanguage.current)))
                    .font(.footnote)
                    .foregroundStyle(.ybTextSecondary)
                    .fixedSize(horizontal: false, vertical: true)
            }
            .frame(maxWidth: .infinity, alignment: .leading)
            .accessibilityElement(children: .combine)
            Button(action: onClose) {
                Image(systemName: "xmark")
                    .font(.system(size: 13, weight: .semibold))
                    .foregroundStyle(.ybTextSecondary)
                    .frame(width: YBSize.touchMin, height: YBSize.touchMin)
                    .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .accessibilityLabel(.commonClose)
            .padding(.top, -12)
            .padding(.trailing, -10)
        }
        .padding(.leading, YBSpace.s4)
        .padding(.trailing, YBSpace.s2)
        .padding(.vertical, YBSpace.s3)
        .glassEffect(.regular, in: RoundedRectangle(cornerRadius: 22, style: .continuous))
    }
}

/// Yapay zeka onay sayfası (App Store 5.1.2(i); docs/decisions/launch-v1.md §9): hangi veri kime gider, ses kaydı
/// çıkmaz, onay nereden yönetilir; gizlilik politikası bağlantısı. Kabul sunucuya yazılır (`AIConsentService`).
struct AsstConsentPrimer: View {
    var busy = false
    /// Onay sunucuya yazılamadı.
    var error: String?
    let onAccept: () -> Void
    let onDecline: () -> Void

    static let privacyURL = URL(string: "https://yabidi.com/privacy")!

    var body: some View {
        YBPermissionPrimer(
            systemImage: "sparkles",
            title: Text(.assistantConsentTitle),
            message: Text(.assistantConsentMessage),
            benefits: [
                .init(systemImage: "text.bubble", text: String(localized: .assistantConsentBenefitTextOnly)),
                .init(systemImage: "hand.raised", text: String(localized: .assistantConsentBenefitNoAdvice)),
                .init(systemImage: "gearshape", text: String(localized: .assistantConsentBenefitManage)),
            ],
            primaryTitle: Text(.assistantConsentAccept),
            footnote: footnote,
            busy: busy,
            onPrimary: onAccept,
            onSecondary: onDecline)
    }

    private var footnote: Text {
        var link = AttributedString(localized: .assistantConsentDetails)
        guard let error else { return Text(link) }
        var message = AttributedString(error + "\n")
        message.foregroundColor = .ybNegative
        link = message + link
        return Text(link)
    }
}

extension ChatReport.Reason {
    var title: String {
        switch self {
        case .wrong: String(localized: .assistantReportReasonWrong)
        case .advice: String(localized: .assistantReportReasonAdvice)
        case .harmful: String(localized: .assistantReportReasonHarmful)
        case .other: String(localized: .assistantReportReasonOther)
        }
    }
}

/// "Bildir": neden seçilir, isteğe bağlı kısa not yazılır. Cevabın metni gönderilmez; sunucu kendi kaydından okur.
struct AsstReportForm: View {
    let messageID: UUID
    @Environment(AppStore.self) private var store
    @Environment(Router.self) private var router
    @Environment(AssistantModel.self) private var model
    @State private var reason: ChatReport.Reason?
    @State private var note = ""

    var body: some View {
        VStack(alignment: .leading, spacing: YBSpace.s4) {
            VStack(alignment: .leading, spacing: YBSpace.s2) {
                Text(.assistantReportA11yLabel)
                    .font(.ybTitle3)
                    .foregroundStyle(.ybText)
                    .accessibilityAddTraits(.isHeader)
                Text(.assistantReportMessage)
                    .font(.subheadline)
                    .foregroundStyle(.ybTextSecondary)
                    .fixedSize(horizontal: false, vertical: true)
            }
            YBList {
                ForEach(ChatReport.Reason.allCases) { option in
                    Button {
                        reason = option
                    } label: {
                        HStack(spacing: YBSpace.s3) {
                            YBRadio(isOn: reason == option)
                            Text(option.title)
                                .font(.body)
                                .foregroundStyle(.ybText)
                                .frame(maxWidth: .infinity, alignment: .leading)
                        }
                        .padding(.horizontal, YBSpace.s4)
                        .frame(minHeight: 48)
                    }
                    .buttonStyle(.ybRow)
                    .accessibilityAddTraits(reason == option ? [.isSelected] : [])
                }
            }
            YBTextField(label: String(localized: .assistantReportNoteLabel), text: $note,
                        placeholder: String(localized: .assistantReportNotePlaceholder))
            VStack(spacing: YBSpace.s2) {
                Button(.assistantReportAction) {
                    guard let reason else { return }
                    model.report(messageID, reason: reason, note: note, store: store, router: router)
                }
                .buttonStyle(.yb(.primary, size: .block))
                .disabled(reason == nil)
                Button(.commonCancel) { model.sheet = nil }
                    .buttonStyle(.yb(.text))
            }
        }
        .padding(.horizontal, YBSpace.s5)
        .padding(.top, YBSpace.s6)
        .padding(.bottom, YBSpace.s3)
        .sensoryFeedback(.selection, trigger: reason)
    }
}
