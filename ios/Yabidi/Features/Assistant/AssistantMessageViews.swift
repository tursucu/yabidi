import SwiftUI

// MARK: - Ölçüler

enum AsstMetrics {
    /// Avatar (28) + boşluk (8): asistan balonu dışındaki öğelerin girintisi.
    static let indent: CGFloat = 36

    /// Balon en fazla sohbet genişliğinin %82'si (`.yb-bubble { max-width: 82% }`).
    static func bubbleWidth(_ container: CGFloat, fraction: CGFloat = 0.82) -> CGFloat {
        max(0, (container - 2 * YBSpace.s4) * fraction)
    }
}

enum AsstBubbleShape {
    /// Asistan balonu: köşe 20, kuyruk (alt-baş) 6.
    static let assistant = UnevenRoundedRectangle(topLeadingRadius: 20, bottomLeadingRadius: 6, bottomTrailingRadius: 20,
                                                  topTrailingRadius: 20, style: .continuous)
    /// Kullanıcı balonu: köşe 20, kuyruk (alt-son) 6.
    static let user = UnevenRoundedRectangle(topLeadingRadius: 20, bottomLeadingRadius: 20, bottomTrailingRadius: 6,
                                             topTrailingRadius: 20, style: .continuous)
    /// Fotoğraf eki (`.app-photo`): köşe 18, kuyruk 6.
    static let photo = UnevenRoundedRectangle(topLeadingRadius: 18, bottomLeadingRadius: 18, bottomTrailingRadius: 6,
                                              topTrailingRadius: 18, style: .continuous)
}

// MARK: - Mesaj

/// Tek sohbet öğesini çizer.
struct AsstMessageView: View {
    let message: AsstMessage
    @Environment(AppStore.self) private var store
    @Environment(AssistantModel.self) private var model

    var body: some View {
        switch message.body {
        case .greeting:
            AsstAssistantBubble {
                Text(store.userName.isEmpty
                     ? String(localized: .assistantGreetingGeneric)
                     : String(localized: .assistantGreetingNamed(userName: store.userName)))
            }
        case .legal:
            Text(.assistantLegalNote)
                .font(.footnote)
                .foregroundStyle(.ybTextSecondary)
                .fixedSize(horizontal: false, vertical: true)
                .padding(.leading, AsstMetrics.indent)
                .frame(maxWidth: .infinity, alignment: .leading)
        case .notice(let text):
            HStack(alignment: .firstTextBaseline, spacing: YBSpace.s1) {
                Image(systemName: "info.circle")
                    .font(.caption)
                    .accessibilityHidden(true)
                Text(text)
                    .fixedSize(horizontal: false, vertical: true)
            }
            .font(.footnote)
            .foregroundStyle(.ybTextSecondary)
            .padding(.leading, AsstMetrics.indent)
            .frame(maxWidth: .infinity, alignment: .leading)
        case .failure(let failure):
            let canRetry = failure.retryText != nil && !failure.retried && model.canSend(store)
            YBBanner(tone: .warning, text: failure.message,
                     actionTitle: canRetry ? String(localized: .commonRetry) : nil) {
                model.retry(message.id, store: store)
            }
            .padding(.leading, AsstMetrics.indent)
        case .simulationNote:
            AsstNoteLine()
                .padding(.leading, AsstMetrics.indent)
                .frame(maxWidth: .infinity, alignment: .leading)
        case .userText(let text):
            AsstUserMessage(date: message.date) { AsstUserBubble(text: text) }
        case .userPhoto(let photo):
            AsstUserMessage(date: message.date) { AsstPhotoAttachment(photo: photo) }
        case .userFile(let file):
            AsstUserMessage(date: message.date) { AsstFileAttachment(file: file) }
        case .text(let source):
            VStack(alignment: .leading, spacing: 0) {
                AsstAssistantBubble { AsstRichText(source: source, streaming: message.streaming) }
                    // Uzun basınca "Kopyala" ve "Bildir" (App Store 1.2 ve 4.7.1: yapay zeka içeriği bildirilebilir).
                    .contextMenu {
                        Button {
                            UIPasteboard.general.string = AsstText.plain(AsstText.resolve(source, hidden: store.amountsHidden))
                        } label: {
                            Label(.assistantMessageCopy, systemImage: "doc.on.doc")
                        }
                        Button {
                            model.sheet = .report(message.id)
                        } label: {
                            Label(.assistantReportAction, systemImage: "flag")
                        }
                    }
                    .accessibilityAction(named: Text(.assistantReportAction)) { model.sheet = .report(message.id) }
                // Görünür "Bildir": yapay zekanın her cevabının (turun son balonu) altında.
                if model.showsReportButton(for: message) {
                    AsstReportButton { model.sheet = .report(message.id) }
                        .padding(.leading, AsstMetrics.indent)
                }
            }
        case .chips(let set):
            if set.persistent || !set.used {
                AsstChipRow(set: set, messageID: message.id)
                    .padding(.leading, AsstMetrics.indent)
            }
        case .limit(let limit):
            AsstLimitMessage(limit: limit, messageID: message.id)
        case .card(let card):
            AsstCardView(card: card, messageID: message.id)
        }
    }
}

/// Cevabın altındaki görünür "Bildir" (App Store 1.2 ve 4.7.1): bayrak ve kısa etiket; bildirim formunu açar.
struct AsstReportButton: View {
    let action: () -> Void

    var body: some View {
        Button(action: action) {
            Label(.assistantReportAction, systemImage: "flag")
                .labelStyle(.titleAndIcon)
                .font(.caption)
                .foregroundStyle(.ybTextSecondary)
                .padding(.vertical, YBSpace.s2)
                .padding(.trailing, YBSpace.s3)
                .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityLabel(.assistantReportA11yLabel)
        .accessibilityHint(.assistantReportA11yHint)
    }
}

// MARK: - Balonlar

/// Asistan balonu satırı: 28 pt avatar + `surface` balon, 1 pt `border`.
struct AsstAssistantBubble<Content: View>: View {
    @ViewBuilder var content: Content

    var body: some View {
        HStack(alignment: .bottom, spacing: YBSpace.s2) {
            AssistantAvatar()
            content
                .font(.body)
                .foregroundStyle(.ybText)
                .padding(.horizontal, 14)
                .padding(.vertical, 10)
                .background(.ybSurface, in: AsstBubbleShape.assistant)
                .overlay { AsstBubbleShape.assistant.strokeBorder(.ybBorder, lineWidth: 1) }
                .containerRelativeFrame(.horizontal, alignment: .leading) { length, _ in AsstMetrics.bubbleWidth(length) }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .accessibilityElement(children: .combine)
    }
}

/// Kullanıcı mesajı: sağa yaslı içerik ve altında saat (`yb-msg-meta`).
struct AsstUserMessage<Content: View>: View {
    let date: Date
    @ViewBuilder var content: Content

    var body: some View {
        VStack(alignment: .trailing, spacing: YBSpace.s1) {
            content
            Text(Fmt.time(date))
                .font(.caption)
                .monospacedDigit()
                .foregroundStyle(.ybTextSecondary)
                .padding(.horizontal, YBSpace.s1)
        }
        .frame(maxWidth: .infinity, alignment: .trailing)
        .accessibilityElement(children: .combine)
    }
}

/// Kullanıcı balonu: `primary` zemin, `on-primary` yazı.
struct AsstUserBubble: View {
    let text: String

    var body: some View {
        Text(text)
            .font(.body)
            .foregroundStyle(.ybOnPrimary)
            .padding(.horizontal, 14)
            .padding(.vertical, 10)
            .background(.ybPrimary, in: AsstBubbleShape.user)
            .containerRelativeFrame(.horizontal, alignment: .trailing) { length, _ in AsstMetrics.bubbleWidth(length) }
    }
}

/// Fiş/belge fotoğrafı eki (180 × 220). Okunamayan fotoğraf soluk görünür.
struct AsstPhotoAttachment: View {
    let photo: AsstPhoto

    var body: some View {
        ZStack {
            Color.ybSurface2
            if let image = photo.image {
                Image(uiImage: image)
                    .resizable()
                    .scaledToFill()
                    .frame(width: 180, height: 220)
                    .blur(radius: photo.isBlurry ? 3 : 0)
            } else {
                VStack(spacing: YBSpace.s2) {
                    Image(systemName: photo.kind == .receipt ? "photo" : "doc.text.image")
                        .font(.system(size: 30, weight: .regular))
                    if photo.kind == .receipt {
                        Text(.assistantAttachmentReceiptPhoto).font(.footnote)
                    } else {
                        Text(.assistantAttachmentDocumentPhoto).font(.footnote)
                    }
                }
                .foregroundStyle(.ybTextSecondary)
            }
        }
        .frame(width: 180, height: 220)
        .clipShape(AsstBubbleShape.photo)
        .overlay { AsstBubbleShape.photo.strokeBorder(.ybBorder, lineWidth: 1) }
        .opacity(photo.isBlurry ? 0.6 : 1)
        .accessibilityElement(children: .ignore)
        .accessibilityLabel(accessibilityText)
        .accessibilityAddTraits(.isImage)
    }

    private var accessibilityText: Text {
        switch (photo.kind, photo.isBlurry) {
        case (.receipt, false): Text(.assistantAttachmentReceiptPhoto)
        case (.receipt, true): Text(.assistantAttachmentReceiptPhotoBlurry)
        case (.document, false): Text(.assistantAttachmentDocumentPhoto)
        case (.document, true): Text(.assistantAttachmentDocumentPhotoBlurry)
        }
    }
}

/// PDF eki (`yb-attach-chip`).
struct AsstFileAttachment: View {
    let file: AsstFile

    var body: some View {
        HStack(spacing: YBSpace.s2) {
            IconTile(systemImage: "doc.text", size: 28)
            VStack(alignment: .leading, spacing: 0) {
                Text(file.name)
                    .fontWeight(.semibold)
                    .foregroundStyle(.ybText)
                    .truncationMode(.middle)
                if !file.detail.isEmpty {
                    Text(file.detail).foregroundStyle(.ybTextSecondary)
                }
            }
            .font(.footnote)
            .lineLimit(1)
        }
        .padding(.leading, 6)
        .padding(.trailing, 10)
        .padding(.vertical, 6)
        .background(.ybSurface2, in: RoundedRectangle(cornerRadius: YBRadius.md, style: .continuous))
        .containerRelativeFrame(.horizontal, alignment: .trailing) { length, _ in AsstMetrics.bubbleWidth(length) }
        .accessibilityElement(children: .combine)
    }
}

/// "yazıyor" balonu.
struct AsstTypingRow: View {
    var body: some View {
        HStack(alignment: .bottom, spacing: YBSpace.s2) {
            AssistantAvatar()
            TypingIndicator()
                .padding(.horizontal, 14)
                .padding(.vertical, 10)
                .background(.ybSurface, in: AsstBubbleShape.assistant)
                .overlay { AsstBubbleShape.assistant.strokeBorder(.ybBorder, lineWidth: 1) }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
    }
}

/// Bilgi ikonu + "Simülasyondur, tavsiye değildir." (`yb-ai-foot`).
struct AsstNoteLine: View {
    var body: some View {
        HStack(alignment: .firstTextBaseline, spacing: YBSpace.s1) {
            Image(systemName: "info.circle")
                .font(.caption)
                .foregroundStyle(.ybTextSecondary)
                .accessibilityHidden(true)
            SimulationNote()
        }
    }
}

// MARK: - Çipler

/// AI öneri çipleri (`yb-chips`, satıra sığmayan alta iner).
struct AsstChipRow: View {
    let set: AsstChipSet
    let messageID: UUID
    @Environment(AppStore.self) private var store
    @Environment(Router.self) private var router
    @Environment(AssistantModel.self) private var model

    var body: some View {
        YBFlowLayout {
            ForEach(set.chips) { chip in
                if chip.action.needsQuota && !model.canSend(store) {
                    // Mesaj hakkı dolunca pasif çip (`yb-chip-ai.is-disabled`).
                    YBAIChip(title: chip.title, systemImage: chip.systemImage)
                        .disabled(true)
                        .accessibilityValue(Text(.assistantChipQuotaReachedA11yValue))
                } else {
                    YBAIChip(title: chip.title, systemImage: chip.systemImage) {
                        model.tap(chip, in: messageID, store: store, router: router)
                    }
                }
            }
        }
    }
}

// MARK: - Sınır mesajı

/// "Yatırım tavsiyesi veremem": ne yapılamadığı + alternatif çipleri (`yb-limit`).
struct AsstLimitMessage: View {
    let limit: AsstLimit
    let messageID: UUID

    var body: some View {
        HStack(alignment: .bottom, spacing: YBSpace.s2) {
            AssistantAvatar()
            VStack(alignment: .leading, spacing: YBSpace.s2) {
                HStack(alignment: .top, spacing: YBSpace.s3) {
                    Image(systemName: "info.circle")
                        .font(.body)
                        .foregroundStyle(.ybTextSecondary)
                        .padding(.top, 1)
                        .accessibilityHidden(true)
                    VStack(alignment: .leading, spacing: YBSpace.s1) {
                        title.font(.headline).foregroundStyle(.ybText)
                        message.font(.subheadline).foregroundStyle(.ybTextSecondary)
                    }
                    .fixedSize(horizontal: false, vertical: true)
                }
                .padding(.vertical, YBSpace.s3)
                .padding(.horizontal, YBSpace.s4)
                .frame(maxWidth: .infinity, alignment: .leading)
                .background(.ybSurface2, in: RoundedRectangle(cornerRadius: YBRadius.lg, style: .continuous))
                .accessibilityElement(children: .combine)

                if !limit.chips.used && !limit.chips.chips.isEmpty {
                    AsstChipRow(set: limit.chips, messageID: messageID)
                }
            }
            .containerRelativeFrame(.horizontal, alignment: .leading) { length, _ in
                AsstMetrics.bubbleWidth(length, fraction: 0.86)
            }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
    }

    private var title: Text { Text(limit.topic.title) }

    private var message: Text { Text(limit.topic.message) }
}
