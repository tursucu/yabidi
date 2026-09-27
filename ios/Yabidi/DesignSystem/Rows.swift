import SwiftUI

// MARK: - Ayar satırı (`yb-row`, ayarlar düzeni)

/// Ayar satırı: isteğe bağlı 30 pt ikon karosu, başlık (ve alt satır), sağda tek satırlık `text-secondary` değer ve
/// sonda eşlikçi (ok, menü oku, anahtar ya da hiçbiri). En az 52 pt; anahtar açıkken `primary`.
struct YBSettingsRow: View {
    enum Accessory {
        /// Başka ekrana gider.
        case chevron
        /// Seçim menüsü açar.
        case menu
        /// Anahtar; başlık anahtarın etiketi olur.
        case toggle(Binding<Bool>)
        case none
    }

    let title: Text
    var subtitle: Text?
    var systemImage: String?
    var value: String?
    var titleColor: Color = .ybText
    var accessory: Accessory = .chevron

    var body: some View {
        if case .toggle(let isOn) = accessory {
            HStack(spacing: YBSpace.s3) {
                tile
                Toggle(isOn: isOn) { labels }
                    .tint(.ybPrimary)
            }
            .padding(.horizontal, YBSpace.s4)
            .padding(.vertical, 10)
            .frame(minHeight: 52)
        } else {
            HStack(spacing: YBSpace.s3) {
                tile
                labels
                    .frame(maxWidth: .infinity, alignment: .leading)
                if let value {
                    Text(verbatim: value)
                        .font(.body)
                        .foregroundStyle(.ybTextSecondary)
                        .lineLimit(1)
                }
                switch accessory {
                case .chevron: YBChevron()
                case .menu: YBChevron(.menu)
                case .toggle, .none: EmptyView()
                }
            }
            .padding(.horizontal, YBSpace.s4)
            .padding(.vertical, 10)
            .frame(minHeight: 52)
            .contentShape(Rectangle())
        }
    }

    @ViewBuilder
    private var tile: some View {
        if let systemImage { IconTile(systemImage: systemImage) }
    }

    private var labels: some View {
        VStack(alignment: .leading, spacing: 2) {
            title
                .font(.body)
                .foregroundStyle(titleColor)
            if let subtitle {
                subtitle
                    .font(.footnote)
                    .foregroundStyle(.ybTextSecondary)
            }
        }
    }
}

extension YBSettingsRow {
    /// Yerelleştirilen başlık ve alt satırla (`YBSettingsRow(.settingsLanguage, value: …)`). Değer biçimlenmiş metindir.
    init(_ title: LocalizedStringResource, subtitle: LocalizedStringResource? = nil, systemImage: String? = nil,
         value: String? = nil, titleColor: Color = .ybText, accessory: Accessory = .chevron) {
        self.init(title: Text(title), subtitle: subtitle.map { Text($0) }, systemImage: systemImage, value: value,
                  titleColor: titleColor, accessory: accessory)
    }
}
