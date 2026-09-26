import SwiftUI

// MARK: - Kart (`yb-card`)

struct CardModifier: ViewModifier {
    var large = false
    var padding: CGFloat?
    var spacingFill = true

    func body(content: Content) -> some View {
        let radius = large ? YBRadius.xl : YBRadius.lg
        content
            .padding(padding ?? (large ? YBSpace.s5 : YBSpace.s4))
            .frame(maxWidth: .infinity, alignment: .leading)
            .background(.ybSurface, in: RoundedRectangle(cornerRadius: radius, style: .continuous))
            .overlay {
                RoundedRectangle(cornerRadius: radius, style: .continuous).strokeBorder(.ybBorder, lineWidth: 1)
            }
    }
}

extension View {
    /// `surface` zemin, 1 pt `border`, köşe 16 (büyük 24), iç boşluk 16 (büyük 20). Gölgesiz.
    func ybCard(large: Bool = false, padding: CGFloat? = nil) -> some View {
        modifier(CardModifier(large: large, padding: padding))
    }

    /// İkincil yüzey kutusu (`surface-2`, köşe 12).
    func ybInset(padding: CGFloat = 12, radius: CGFloat = YBRadius.md) -> some View {
        self.padding(padding)
            .frame(maxWidth: .infinity, alignment: .leading)
            .background(.ybSurface2, in: RoundedRectangle(cornerRadius: radius, style: .continuous))
    }
}

// MARK: - Buton (`yb-btn`)

enum YBButtonKind {
    case primary, secondary, text, destructive, destructiveText, neutral
}

enum YBButtonSize {
    /// 44 pt
    case regular
    /// Tam genişlik 50 pt
    case block
    /// 32 pt (dokunma alanı 44)
    case compact
}

struct YBButtonStyle: ButtonStyle {
    var kind: YBButtonKind = .primary
    var size: YBButtonSize = .regular
    @Environment(\.isEnabled) private var isEnabled

    func makeBody(configuration: Configuration) -> some View {
        let pressed = configuration.isPressed
        configuration.label
            .font(size == .compact ? Font.subheadline.weight(.semibold) : .headline)
            .multilineTextAlignment(.center)
            .foregroundStyle(foreground)
            .padding(.horizontal, size == .compact ? YBSpace.s3 : YBSpace.s5)
            .padding(.vertical, size == .compact ? 6 : 11)
            .frame(minHeight: height)
            .frame(maxWidth: size == .block ? .infinity : nil)
            .background(background(pressed), in: RoundedRectangle(cornerRadius: YBRadius.md, style: .continuous))
            .opacity(kind == .destructive && pressed ? 0.82 : 1)
            .contentShape(Rectangle())
            .frame(minHeight: YBSize.touchMin)
            .animation(.easeOut(duration: 0.12), value: pressed)
    }

    private var height: CGFloat {
        switch size {
        case .regular: YBSize.controlMd
        case .block: YBSize.controlLg
        case .compact: YBSize.controlSm
        }
    }

    private var foreground: Color {
        guard isEnabled else { return .ybTextDisabled }
        switch kind {
        case .primary: return .ybOnPrimary
        case .secondary, .text: return .ybPrimary
        case .destructive: return .ybOnPrimary
        case .destructiveText: return .ybNegative
        case .neutral: return .ybText
        }
    }

    private func background(_ pressed: Bool) -> Color {
        guard isEnabled else {
            return (kind == .text || kind == .destructiveText) ? .clear : .ybSurface2
        }
        switch kind {
        case .primary: return pressed ? .ybPrimaryPressed : .ybPrimary
        case .secondary: return pressed ? .ybPrimarySoftPressed : .ybPrimarySoft
        case .text: return pressed ? .ybPrimarySoft : .clear
        case .destructive: return .ybNegative
        case .destructiveText: return pressed ? .ybNegativeSoft : .clear
        case .neutral: return pressed ? .ybSurfacePressed : .ybSurface2
        }
    }
}

extension ButtonStyle where Self == YBButtonStyle {
    /// yabidi butonu: `.buttonStyle(.yb(.primary, size: .block))`
    static func yb(_ kind: YBButtonKind = .primary, size: YBButtonSize = .regular) -> YBButtonStyle {
        YBButtonStyle(kind: kind, size: size)
    }
}

/// Basılınca `surface-pressed` veren satır/kart butonu stili.
struct PressableRowStyle: ButtonStyle {
    var radius: CGFloat = 0
    func makeBody(configuration: Configuration) -> some View {
        configuration.label
            .background(configuration.isPressed ? Color.ybSurfacePressed : Color.clear,
                        in: RoundedRectangle(cornerRadius: radius, style: .continuous))
            .contentShape(Rectangle())
    }
}

extension ButtonStyle where Self == PressableRowStyle {
    static var ybRow: PressableRowStyle { PressableRowStyle() }
    static func ybPressable(radius: CGFloat) -> PressableRowStyle { PressableRowStyle(radius: radius) }
}

// MARK: - Çip (`yb-chip`)

struct YBChip: View {
    let title: String
    var systemImage: String?
    var trailingSymbol: String?
    var isSelected = false
    var action: () -> Void = {}

    var body: some View {
        Button(action: action) {
            HStack(spacing: YBSpace.s1) {
                if let systemImage {
                    Image(systemName: systemImage).font(.footnote.weight(.semibold))
                }
                Text(title)
                if let trailingSymbol {
                    Image(systemName: trailingSymbol).font(.caption2.weight(.bold))
                }
            }
            .font(.subheadline.weight(isSelected ? .semibold : .medium))
            .lineLimit(1)
            .foregroundStyle(isSelected ? Color.ybPrimary : Color.ybText)
            .padding(.horizontal, 12)
            .frame(minHeight: YBSize.controlSm)
            .background(isSelected ? Color.ybPrimarySoft : Color.clear, in: Capsule())
            .overlay(Capsule().strokeBorder(isSelected ? Color.ybPrimary : Color.ybBorderStrong, lineWidth: 1))
            .frame(minHeight: YBSize.touchMin)
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .sensoryFeedback(.selection, trigger: isSelected)
        .accessibilityAddTraits(isSelected ? .isSelected : [])
    }
}

/// AI öneri çipi (`yb-chip-ai`): `primary-soft` zemin, çok satırlı olabilir.
struct YBAIChip: View {
    let title: String
    var systemImage: String? = "sparkles"
    var action: () -> Void = {}

    var body: some View {
        Button(action: action) {
            HStack(alignment: .firstTextBaseline, spacing: YBSpace.s1) {
                if let systemImage { Image(systemName: systemImage).font(.footnote.weight(.semibold)) }
                Text(title).multilineTextAlignment(.leading)
            }
            .font(.subheadline.weight(.semibold))
            .foregroundStyle(.ybPrimary)
            .padding(.horizontal, 12)
            .padding(.vertical, 6)
            .frame(minHeight: YBSize.controlSm)
            .background(.ybPrimarySoft, in: RoundedRectangle(cornerRadius: 16, style: .continuous))
            .contentShape(Rectangle())
        }
        .buttonStyle(.ybPressable(radius: 16))
    }
}

// MARK: - Seçim göstergeleri

/// Yuvarlak onay kutusu (22 pt).
struct YBCheckbox: View {
    let isOn: Bool

    var body: some View {
        ZStack {
            Circle().fill(isOn ? Color.ybPrimary : Color.clear)
            if isOn {
                Image(systemName: "checkmark").font(.system(size: 11, weight: .bold)).foregroundStyle(.ybOnPrimary)
            } else {
                Circle().strokeBorder(.ybBorderStrong, lineWidth: 1.5)
            }
        }
        .frame(width: 22, height: 22)
        .accessibilityHidden(true)
    }
}

/// Radyo (22 pt; seçiliyken 7 pt `primary` halka).
struct YBRadio: View {
    let isOn: Bool

    var body: some View {
        Circle()
            .strokeBorder(isOn ? Color.ybPrimary : Color.ybBorderStrong, lineWidth: isOn ? 7 : 1.5)
            .frame(width: 22, height: 22)
            .accessibilityHidden(true)
    }
}

// MARK: - Form alanı (`yb-field`)

struct YBTextField: View {
    let label: String
    @Binding var text: String
    var placeholder: String = ""
    var help: String?
    var error: String?
    var keyboard: UIKeyboardType = .default
    var trailing: String?
    @FocusState private var focused: Bool

    var body: some View {
        VStack(alignment: .leading, spacing: YBSpace.s2) {
            Text(label).font(.subheadline.weight(.medium)).foregroundStyle(.ybText)
            HStack(spacing: YBSpace.s2) {
                TextField(placeholder, text: $text)
                    .font(.body)
                    .keyboardType(keyboard)
                    .focused($focused)
                    .foregroundStyle(.ybText)
                if let trailing {
                    Text(trailing).font(.body).foregroundStyle(.ybTextSecondary)
                }
            }
            .padding(.horizontal, YBSpace.s4)
            .frame(minHeight: YBSize.controlMd)
            .background(.ybSurface2, in: RoundedRectangle(cornerRadius: YBRadius.md, style: .continuous))
            .overlay {
                RoundedRectangle(cornerRadius: YBRadius.md, style: .continuous)
                    .strokeBorder(error != nil ? Color.ybNegative : (focused ? Color.ybPrimary : Color.clear), lineWidth: 2)
            }
            if let error {
                Label(error, systemImage: "exclamationmark.circle.fill")
                    .font(.footnote).foregroundStyle(.ybNegative)
            } else if let help {
                Text(help).font(.footnote).foregroundStyle(.ybTextSecondary)
            }
        }
    }
}

/// Sabit değer gösteren alan kutusu (seçici tetikleyici olarak da kullanılır).
struct YBFieldBox<Content: View>: View {
    let label: String
    @ViewBuilder var content: Content

    var body: some View {
        VStack(alignment: .leading, spacing: YBSpace.s2) {
            Text(label).font(.subheadline.weight(.medium)).foregroundStyle(.ybText)
            HStack(spacing: YBSpace.s2) { content }
                .padding(.horizontal, YBSpace.s4)
                .frame(minHeight: YBSize.controlMd)
                .frame(maxWidth: .infinity, alignment: .leading)
                .background(.ybSurface2, in: RoundedRectangle(cornerRadius: YBRadius.md, style: .continuous))
        }
    }
}
