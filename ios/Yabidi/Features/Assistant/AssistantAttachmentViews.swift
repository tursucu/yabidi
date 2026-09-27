import SwiftUI

/// Yazma alanının üstündeki ek (`yb-attach-chip`): fiş fotoğrafı ya da dosya. Okunurken "Okunuyor…", okununca sayfa ve
/// gizlenen bilgi sayısı; sağda kaldırma düğmesi. Gönderilene kadar hiçbir şey telefondan çıkmaz; okununca altında
/// yalnızca maskelenmiş yazının gideceği söylenir.
struct AsstComposerAttachment: View {
    let attachment: AsstAttachment
    var onRemove: () -> Void

    var body: some View {
        VStack(alignment: .leading, spacing: YBSpace.s1) {
            HStack(spacing: YBSpace.s2) {
                preview
                VStack(alignment: .leading, spacing: 2) {
                    Text(attachment.title)
                        .font(.footnote.weight(.semibold))
                        .foregroundStyle(.ybText)
                        .lineLimit(1)
                        .truncationMode(.middle)
                    status
                }
                .frame(maxWidth: .infinity, alignment: .leading)
                .accessibilityElement(children: .combine)
                Button(action: onRemove) {
                    Image(systemName: "xmark.circle.fill")
                        .font(.system(size: 20))
                        .symbolRenderingMode(.hierarchical)
                        .foregroundStyle(.ybTextSecondary)
                        .frame(width: YBSize.touchMin, height: YBSize.touchMin)
                        .contentShape(Rectangle())
                }
                .buttonStyle(.plain)
                .accessibilityLabel(.assistantAttachmentRemoveA11yLabel)
            }
            .padding(.leading, 6)
            .padding(.vertical, 2)
            .background(.ybSurface2, in: RoundedRectangle(cornerRadius: YBRadius.md, style: .continuous))
            .overlay {
                RoundedRectangle(cornerRadius: YBRadius.md, style: .continuous).strokeBorder(.ybBorder, lineWidth: 1)
            }
            if attachment.document != nil {
                Label(.assistantAttachmentPrivacyNote, systemImage: "lock")
                    .font(.caption)
                    .foregroundStyle(.ybTextSecondary)
                    .padding(.horizontal, YBSpace.s1)
                    .fixedSize(horizontal: false, vertical: true)
            }
        }
    }

    @ViewBuilder
    private var preview: some View {
        if let image = attachment.thumbnail {
            Image(uiImage: image)
                .resizable()
                .scaledToFill()
                .frame(width: 36, height: 36)
                .clipShape(RoundedRectangle(cornerRadius: YBRadius.sm, style: .continuous))
                .accessibilityHidden(true)
        } else {
            IconTile(systemImage: attachment.source == .file ? "doc.text" : "doc.text.image", size: 36)
                .accessibilityHidden(true)
        }
    }

    @ViewBuilder
    private var status: some View {
        switch attachment.phase {
        case .reading:
            HStack(spacing: 6) {
                ProgressView().controlSize(.mini)
                Text(.assistantAttachmentReading)
            }
            .font(.caption)
            .foregroundStyle(.ybTextSecondary)
            .accessibilityAddTraits(.updatesFrequently)
        case .ready(let document):
            Text(AsstAttachment.detail(for: document))
                .font(.caption)
                .foregroundStyle(.ybTextSecondary)
        }
    }
}
