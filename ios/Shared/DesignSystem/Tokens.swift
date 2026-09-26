import SwiftUI

// MARK: - Renk tokenları
// Renk sabitleri (.ybBg, .ybText…) `Tokens.generated.swift` içinde; design/scripts/tokens.mjs üretir.

/// Kategori paleti renkleri (`cat-*` sembol, `cat-*-soft` zemin). Asset adları: catGreen, catGreenSoft…
extension CategoryTint {
    nonisolated var fg: Color { Color("cat" + rawValue.capitalized) }
    nonisolated var bg: Color { Color("cat" + rawValue.capitalized + "Soft") }
}

// MARK: - Boşluk, köşe, boyut

enum YBSpace {
    static let s1: CGFloat = 4
    static let s2: CGFloat = 8
    static let s3: CGFloat = 12
    static let s4: CGFloat = 16
    static let s5: CGFloat = 20
    static let s6: CGFloat = 24
    static let s8: CGFloat = 32
    static let s10: CGFloat = 40
    static let s12: CGFloat = 48
}

enum YBRadius {
    static let sm: CGFloat = 8
    static let md: CGFloat = 12
    static let lg: CGFloat = 16
    static let xl: CGFloat = 24
    static let sheet: CGFloat = 32
}

enum YBSize {
    static let controlSm: CGFloat = 32
    static let controlMd: CGFloat = 44
    static let controlLg: CGFloat = 50
    static let touchMin: CGFloat = 44
    static let badgeMd: CGFloat = 32
    static let badgeLg: CGFloat = 44
}

// MARK: - Tipografi

extension Font {
    /// `large-title`: SF Pro Rounded 34 / bold
    static let ybLargeTitle = Font.system(.largeTitle, design: .rounded, weight: .bold)
    /// `title-1`: SF Pro Rounded 28 / bold (onboarding, kutlama, boş durum)
    static let ybTitle1 = Font.system(.title, design: .rounded, weight: .bold)
    /// `amount-md`: SF Pro Rounded 28 / semibold
    static let ybAmountMD = Font.system(.title, design: .rounded, weight: .semibold)
    /// `amount-sm`: SF Pro Rounded 17 / semibold
    static let ybAmountSM = Font.system(.body, design: .rounded, weight: .semibold)
    /// `title-2`: 22 / semibold
    static let ybTitle2 = Font.title2.weight(.semibold)
    /// `title-3`: 20 / semibold
    static let ybTitle3 = Font.title3.weight(.semibold)
    static let ybHeadline = Font.headline
    static let ybBody = Font.body
    static let ybCallout = Font.callout
    static let ybSubheadline = Font.subheadline
    static let ybFootnote = Font.footnote
    static let ybCaption1 = Font.caption
    static let ybCaption2 = Font.caption2
}

/// `amount-lg`: SF Pro Rounded 44 / semibold, Dynamic Type ile ölçeklenir, tek satıra sığmazsa %80'e kadar küçülür.
struct AmountLargeModifier: ViewModifier {
    @ScaledMetric(relativeTo: .largeTitle) private var size: CGFloat = 44
    var base: CGFloat = 44

    func body(content: Content) -> some View {
        content
            .font(.system(size: size * base / 44, weight: .semibold, design: .rounded))
            .monospacedDigit()
            .lineLimit(1)
            .minimumScaleFactor(0.8)
    }
}

extension View {
    /// Ekranın tek büyük tutarı (`amount-lg`). `base` ile farklı taban boyutu verilebilir (ör. 36).
    func ybAmountLarge(base: CGFloat = 44) -> some View { modifier(AmountLargeModifier(base: base)) }
    /// Kart içi ana tutar (`amount-md`).
    func ybAmountMedium() -> some View { font(.ybAmountMD).monospacedDigit() }
    /// Satır tutarı (`amount-sm`).
    func ybAmountSmall() -> some View { font(.ybAmountSM).monospacedDigit() }
}
