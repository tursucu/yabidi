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
                .accessibilityLabel("Sesli sohbeti kapat")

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
        case .off, .starting: String(localized: "Mikrofon açılıyor")
        case .listening: String(localized: "Dinliyorum")
        case .sending: String(localized: "Gönderildi")
        case .speaking: String(localized: "Konuşuyorum")
        case .waitingForCard: String(localized: "Kartı onayla ya da vazgeç")
        case .paused(.quota): String(localized: "Mesaj hakkın doldu")
        case .paused(.consent): String(localized: "Onayın gerekiyor")
        case .paused(.error): String(localized: "Ses tanınamadı")
        case .paused(.idle): String(localized: "Dinlemeyi durdurdum")
        case .paused(.interrupted), .paused(.route): String(localized: "Duraklatıldı")
        }
    }

    private var detail: String? {
        switch voice.phase {
        case .listening:
            voice.transcript.isEmpty ? String(localized: "Konuş; susunca gönderirim.") : voice.transcript
        case .sending:
            voice.transcript.isEmpty ? nil : voice.transcript
        case .speaking:
            String(localized: "Araya girmek için dokun.")
        case .waitingForCard:
            String(localized: "Sonra dinlemeye devam ederim.")
        case .paused(.quota):
            String(localized: "Premium ile sınırsız konuşabilirsin.")
        case .paused(.consent):
            String(localized: "Onay sayfasından devam et.")
        case .paused(.error(let message)):
            message
        case .paused:
            String(localized: "Devam etmek için mikrofona dokun.")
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
        case .listening: Text("Şimdi gönder")
        case .speaking: Text("Okumayı durdur ve dinle")
        case .starting, .sending: Text("Bekleniyor")
        default: Text("Dinlemeye başla")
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

/// Asistan ekranının alttan açılan sayfaları: yapay zeka onayı, mikrofon izni, izin kapalı, bildir.
struct AsstSheetContent: View {
    let sheet: AsstSheet
    /// Sayfa kapandıktan sonra çalışacak iş (sistem izin istemi, dinlemeye başlama).
    let after: (@escaping () -> Void) -> Void
    let dictation: VoiceDictation
    let voice: VoiceConversation
    @Environment(AssistantModel.self) private var model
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
                    title: voiceMode ? Text("Sesli sohbet") : Text("Sesle yaz"),
                    message: Text("Konuşmanı telefonunda yazıya dökerim. Ses kaydın telefondan çıkmaz."),
                    benefits: Self.microphoneBenefits(voiceMode: voiceMode),
                    primaryTitle: Text("Mikrofona izin ver"),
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
                    title: Text("Mikrofon izni kapalı"),
                    message: Text("Sesle yazmak ve sesli sohbet için Ayarlar’da yabidi’ye mikrofon ve konuşma tanıma izni ver."),
                    primaryTitle: Text("Ayarları aç"),
                    secondaryTitle: Text("Vazgeç"),
                    onPrimary: {
                        model.sheet = nil
                        if let url = URL(string: UIApplication.openSettingsURLString) { openURL(url) }
                    },
                    onSecondary: { model.sheet = nil })
            }
        case .report(let messageID):
            YBFittedSheet {
                AsstReportForm(messageID: messageID)
            }
        }
    }

    private static func microphoneBenefits(voiceMode: Bool) -> [YBPermissionPrimer.Benefit] {
        let privacy = YBPermissionPrimer.Benefit(systemImage: "lock",
                                                 text: String(localized: "Yalnızca yazıya dönen metin gönderilir."))
        if voiceMode {
            return [
                YBPermissionPrimer.Benefit(systemImage: "waveform",
                                           text: String(localized: "Susunca söylediğini gönderir, cevabı sesli okurum.")),
                YBPermissionPrimer.Benefit(systemImage: "hand.tap",
                                           text: String(localized: "Okurken dokunursan susarım ve seni dinlerim.")),
                privacy,
            ]
        }
        return [
            YBPermissionPrimer.Benefit(systemImage: "text.cursor",
                                       text: String(localized: "Söylediğin gönderilmeden önce yazı olarak görünür; düzeltebilirsin.")),
            privacy,
        ]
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
            title: Text("Asistan yapay zekayla çalışır"),
            message: Text("Cevap verebilmem için mesajın, sohbet geçmişin, hatırladığım kısa bilgiler ve finans özetin Anthropic’in Claude modeline gönderilir. Özette toplamlar, bütçeler, hedefler, borçlar, hesap adları ve harcama yaptığın yerlerin adları bulunur."),
            benefits: [
                .init(systemImage: "text.bubble", text: String(localized: "Yazdıklarının ve sesle söylediklerinin yalnızca metni gider; ses kaydı telefondan çıkmaz. E-posta adresin ve kart numaraların gönderilmez.")),
                .init(systemImage: "hand.raised", text: String(localized: "Tavsiye vermem; hiçbir kaydı onayın olmadan değiştirmem.")),
                .init(systemImage: "gearshape", text: String(localized: "Onayı, hafızamı ve sohbet geçmişini Profil › Asistan ve yapay zeka’dan yönetebilirsin.")),
            ],
            primaryTitle: Text("Kabul et ve devam et"),
            footnote: footnote,
            busy: busy,
            onPrimary: onAccept,
            onSecondary: onDecline)
    }

    private var footnote: Text {
        var link = AttributedString(localized: "Ayrıntılar [gizlilik politikasında](https://yabidi.com/privacy).")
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
        case .wrong: String(localized: "Yanlış ya da uydurma bilgi")
        case .advice: String(localized: "Tavsiye verdi")
        case .harmful: String(localized: "Uygunsuz ya da zararlı")
        case .other: String(localized: "Başka bir şey")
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
                Text("Bu cevabı bildir")
                    .font(.ybTitle3)
                    .foregroundStyle(.ybText)
                    .accessibilityAddTraits(.isHeader)
                Text("Bildirimin ekibimize gider; cevabı sohbet kaydından inceleriz.")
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
            YBTextField(label: String(localized: "Not (isteğe bağlı)"), text: $note,
                        placeholder: String(localized: "Kısaca ne oldu?"))
            VStack(spacing: YBSpace.s2) {
                Button("Bildir") {
                    guard let reason else { return }
                    model.report(messageID, reason: reason, note: note, store: store, router: router)
                }
                .buttonStyle(.yb(.primary, size: .block))
                .disabled(reason == nil)
                Button("Vazgeç") { model.sheet = nil }
                    .buttonStyle(.yb(.text))
            }
        }
        .padding(.horizontal, YBSpace.s5)
        .padding(.top, YBSpace.s6)
        .padding(.bottom, YBSpace.s3)
        .sensoryFeedback(.selection, trigger: reason)
    }
}
