import SwiftUI

// MARK: - İzin ön ekranı (`PermissionPrimer`)

/// `PermissionPrimer`: sistem izin isteminden (ya da yapay zeka onayından) önce gösterilen ön ekran. İzin neden
/// gerekli, en fazla üç somut faydayla anlatılır. Birincil düğme sistem istemini açar; "Şimdi değil" istemi hiç
/// göstermez, sonra yeniden sorulabilir. Kurulumdaki bildirim adımı ve kilit ekranı bugün kendi kopyasını kullanıyor
/// (kayıtta "tekleştirilecek"); sohbetin mikrofon izni ve yapay zeka onayı bunu kullanır.
struct YBPermissionPrimer: View {
    struct Benefit: Hashable {
        let systemImage: String
        let text: String

        init(systemImage: String, text: LocalizedStringResource) {
            self.systemImage = systemImage
            self.text = String(localized: text)
        }

        /// Olduğu gibi gösterilen metinle.
        @_disfavoredOverload
        init(systemImage: String, text: String) {
            self.systemImage = systemImage
            self.text = text
        }
    }

    let systemImage: String
    let title: Text
    let message: Text
    var benefits: [Benefit] = []
    let primaryTitle: Text
    var secondaryTitle: Text? = Text(.commonNotNow)
    var footnote: Text?
    var busy = false
    let onPrimary: () -> Void
    var onSecondary: () -> Void = {}

    var body: some View {
        VStack(spacing: YBSpace.s5) {
            VStack(spacing: YBSpace.s3) {
                Image(systemName: systemImage)
                    .font(.system(size: 32, weight: .semibold))
                    .foregroundStyle(.ybPrimary)
                    .frame(width: 80, height: 80)
                    .background(.ybPrimarySoft, in: Circle())
                    .accessibilityHidden(true)
                title
                    .font(.ybTitle2)
                    .foregroundStyle(.ybText)
                    .accessibilityAddTraits(.isHeader)
                message
                    .font(.body)
                    .foregroundStyle(.ybTextSecondary)
            }
            .multilineTextAlignment(.center)
            .fixedSize(horizontal: false, vertical: true)

            if !benefits.isEmpty {
                VStack(alignment: .leading, spacing: YBSpace.s3) {
                    ForEach(benefits, id: \.self) { benefit in
                        YBBenefitRow(systemImage: benefit.systemImage, text: Text(benefit.text))
                    }
                }
            }

            VStack(spacing: YBSpace.s2) {
                Button(action: onPrimary) {
                    primaryTitle.ybBusy(busy)
                }
                .buttonStyle(.yb(.primary, size: .block))
                .disabled(busy)
                if let secondaryTitle {
                    Button(action: onSecondary) { secondaryTitle }
                        .buttonStyle(.yb(.text))
                        .disabled(busy)
                }
                if let footnote {
                    footnote
                        .font(.footnote)
                        .foregroundStyle(.ybTextSecondary)
                        .multilineTextAlignment(.center)
                        .fixedSize(horizontal: false, vertical: true)
                }
            }
        }
        .padding(.horizontal, YBSpace.s5)
        .padding(.top, YBSpace.s8)
        .padding(.bottom, YBSpace.s3)
    }
}

// MARK: - İçeriğe uyan sayfa

/// Alttan açılan, yüksekliği içeriğe uyan sayfa; büyük yazı boyutunda kaydırılır (`ConfirmDialog` ile aynı düzen).
struct YBFittedSheet<Content: View>: View {
    @ViewBuilder var content: Content
    @State private var height: CGFloat = 440

    var body: some View {
        ScrollView {
            content
                .onGeometryChange(for: CGFloat.self) { $0.size.height } action: { height = ceil($0) }
        }
        .scrollBounceBehavior(.basedOnSize)
        .ybSheet(detents: [.height(height)])
    }
}
