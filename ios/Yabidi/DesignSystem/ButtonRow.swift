import SwiftUI

/// Buton sırası: butonlar tek satır etiketle yan yana sığıyorsa yan yana, sığmıyorsa alt alta ve tam genişlikte.
/// Böylece bir etiket iki satıra kırılıp butonların yükseklikleri farklılaşmaz; uzun çevirilerde (Almanca)
/// ve büyük yazı boyutlarında da düzen bozulmaz.
struct YBButtonRow<Content: View>: View {
    var spacing: CGFloat = YBSpace.s3
    @ViewBuilder var content: Content

    var body: some View {
        ViewThatFits(in: .horizontal) {
            HStack(spacing: spacing) { content }
                .lineLimit(1)
            VStack(spacing: spacing) { content }
        }
    }
}
