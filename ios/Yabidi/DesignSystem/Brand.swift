import SwiftUI

/// yabidi işareti (üç katman). Asistan avatarı ve küçük alanlar için; en küçük 16 pt.
struct YBMark: View {
    var size: CGFloat = 64
    var color: Color = .ybPrimary

    var body: some View {
        Image("mark")
            .resizable()
            .renderingMode(.template)
            .scaledToFit()
            .foregroundStyle(color)
            .frame(width: size, height: size)
            .accessibilityHidden(true)
    }
}

/// Kilitli logo: işaret `primary`, "yabidi" yazısı `text-primary`. Oran 252,13 × 64.
struct YBLogo: View {
    var width: CGFloat = 112
    var markColor: Color = .ybPrimary
    var wordColor: Color = .ybText

    static let aspect: CGFloat = 252.13 / 64

    var body: some View {
        let s = width / 252.13
        ZStack(alignment: .topLeading) {
            Image("mark").resizable().renderingMode(.template).foregroundStyle(markColor)
                .frame(width: 64 * s, height: 64 * s)
            Image("wordmark").resizable().renderingMode(.template).foregroundStyle(wordColor)
                .frame(width: 172.37 * s, height: 54.6 * s)
                .offset(x: 79.76 * s, y: 4.7 * s)
        }
        .frame(width: width, height: 64 * s, alignment: .topLeading)
        .accessibilityElement()
        .accessibilityLabel(.appBrandName)
    }
}

/// Asistan avatarı: 28 pt `primary-soft` daire içinde işaret.
struct AssistantAvatar: View {
    var size: CGFloat = 28

    var body: some View {
        YBMark(size: size * 0.54)
            .frame(width: size, height: size)
            .background(.ybPrimarySoft, in: Circle())
            .accessibilityHidden(true)
    }
}
