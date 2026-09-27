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

// MARK: - Seçilebilir kart (`app-choice`)

extension View {
    /// Seçilebilir kart ya da karo: seçiliyken `primary-soft` zemin ve 2 pt `primary` çerçeve; değilken `fill` zemin ve
    /// 1 pt `border` çerçeve (`border` nil ise çerçevesiz). Dokunma alanı kartın şeklidir.
    func ybSelectable(isSelected: Bool, radius: CGFloat = YBRadius.lg, fill: Color = .ybSurface,
                      border: Color? = .ybBorder) -> some View {
        let shape = RoundedRectangle(cornerRadius: radius, style: .continuous)
        return background(isSelected ? Color.ybPrimarySoft : fill, in: shape)
            .overlay {
                shape.strokeBorder(isSelected ? Color.ybPrimary : (border ?? Color.clear),
                                   lineWidth: isSelected || border == nil ? 2 : 1)
            }
            .contentShape(shape)
    }
}

// MARK: - Çip (`yb-chip`)

struct YBChip: View {
    let title: Text
    var systemImage: String?
    var trailingSymbol: String?
    var isSelected = false
    var action: () -> Void = {}

    init(title: LocalizedStringResource, systemImage: String? = nil, trailingSymbol: String? = nil, isSelected: Bool = false,
         action: @escaping () -> Void = {}) {
        self.init(title: Text(title), systemImage: systemImage, trailingSymbol: trailingSymbol, isSelected: isSelected,
                  action: action)
    }

    /// Olduğu gibi gösterilen başlık (kategori, hesap, tutar).
    @_disfavoredOverload
    init(title: some StringProtocol, systemImage: String? = nil, trailingSymbol: String? = nil, isSelected: Bool = false,
         action: @escaping () -> Void = {}) {
        self.init(title: Text(title), systemImage: systemImage, trailingSymbol: trailingSymbol, isSelected: isSelected,
                  action: action)
    }

    init(title: Text, systemImage: String?, trailingSymbol: String?, isSelected: Bool, action: @escaping () -> Void) {
        self.title = title
        self.systemImage = systemImage
        self.trailingSymbol = trailingSymbol
        self.isSelected = isSelected
        self.action = action
    }

    var body: some View {
        Button(action: action) {
            YBChipLabel(title: title, systemImage: systemImage, trailingSymbol: trailingSymbol, isSelected: isSelected)
        }
        .buttonStyle(.plain)
        .sensoryFeedback(.selection, trigger: isSelected)
        .accessibilityAddTraits(isSelected ? .isSelected : [])
    }
}

/// `yb-chip` görünümü (düğmesiz): `YBChip`'in içi; `Menu` etiketinde ya da özel çip düğmesinde doğrudan kullanılır.
struct YBChipLabel: View {
    let title: Text
    var systemImage: String?
    var trailingSymbol: String?
    var isSelected = false
    /// Kategori çipinde baştaki 22 pt mini rozet (varsa `systemImage` yerine).
    var category: Category?

    init(title: LocalizedStringResource, systemImage: String? = nil, trailingSymbol: String? = nil, isSelected: Bool = false,
         category: Category? = nil) {
        self.init(title: Text(title), systemImage: systemImage, trailingSymbol: trailingSymbol, isSelected: isSelected,
                  category: category)
    }

    /// Olduğu gibi gösterilen başlık.
    @_disfavoredOverload
    init(title: some StringProtocol, systemImage: String? = nil, trailingSymbol: String? = nil, isSelected: Bool = false,
         category: Category? = nil) {
        self.init(title: Text(title), systemImage: systemImage, trailingSymbol: trailingSymbol, isSelected: isSelected,
                  category: category)
    }

    init(title: Text, systemImage: String? = nil, trailingSymbol: String? = nil, isSelected: Bool = false,
         category: Category? = nil) {
        self.title = title
        self.systemImage = systemImage
        self.trailingSymbol = trailingSymbol
        self.isSelected = isSelected
        self.category = category
    }

    var body: some View {
        HStack(spacing: category == nil ? YBSpace.s1 : 6) {
            if let category {
                Image(systemName: category.symbol)
                    .font(.system(size: 11, weight: .semibold))
                    .foregroundStyle(category.tint?.fg ?? Color.ybPositive)
                    .frame(width: 22, height: 22)
                    .background(category.tint?.bg ?? Color.ybPositiveSoft, in: RoundedRectangle(cornerRadius: 6, style: .continuous))
            } else if let systemImage {
                Image(systemName: systemImage).font(.footnote.weight(.semibold))
            }
            title
            if let trailingSymbol {
                Image(systemName: trailingSymbol).font(.caption2.weight(.bold))
            }
        }
        .font(.subheadline.weight(isSelected ? .semibold : .medium))
        .lineLimit(1)
        .foregroundStyle(isSelected ? Color.ybPrimary : Color.ybText)
        .padding(.leading, category == nil ? 12 : 6)
        .padding(.trailing, 12)
        .frame(minHeight: YBSize.controlSm)
        .background(isSelected ? Color.ybPrimarySoft : Color.clear, in: Capsule())
        .overlay(Capsule().strokeBorder(isSelected ? Color.ybPrimary : Color.ybBorderStrong, lineWidth: 1))
        .frame(minHeight: YBSize.touchMin)
        .contentShape(Rectangle())
        .accessibilityAddTraits(isSelected ? .isSelected : [])
    }
}

/// AI öneri çipi (`yb-chip-ai`): `primary-soft` zemin, çok satırlı olabilir.
/// Pasifken (`.disabled`, ör. mesaj hakkı dolunca) `surface-2` zemin ve `text-disabled` yazı (`is-disabled`).
struct YBAIChip: View {
    let title: Text
    var systemImage: String? = "sparkles"
    var action: () -> Void = {}
    @Environment(\.isEnabled) private var isEnabled

    init(title: LocalizedStringResource, systemImage: String? = "sparkles", action: @escaping () -> Void = {}) {
        self.title = Text(title)
        self.systemImage = systemImage
        self.action = action
    }

    /// Olduğu gibi gösterilen öneri metni (asistandan gelen öneriler).
    @_disfavoredOverload
    init(title: some StringProtocol, systemImage: String? = "sparkles", action: @escaping () -> Void = {}) {
        self.title = Text(title)
        self.systemImage = systemImage
        self.action = action
    }

    var body: some View {
        Button(action: action) {
            HStack(alignment: .firstTextBaseline, spacing: YBSpace.s1) {
                if let systemImage { Image(systemName: systemImage).font(.footnote.weight(.semibold)) }
                title.multilineTextAlignment(.leading)
            }
            .font(.subheadline.weight(.semibold))
            .foregroundStyle(isEnabled ? Color.ybPrimary : Color.ybTextDisabled)
            .padding(.horizontal, 12)
            .padding(.vertical, 6)
            .frame(minHeight: YBSize.controlSm)
            .background(isEnabled ? Color.ybPrimarySoft : Color.ybSurface2, in: RoundedRectangle(cornerRadius: 16, style: .continuous))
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
    let label: Text
    @Binding var text: String
    var placeholder: Text?
    var help: Text?
    var error: Text?
    var keyboard: UIKeyboardType = .default
    /// Alanın yanındaki birim (para simgesi, "%"): olduğu gibi yazılır.
    var trailing: String?
    /// Birim alanın önünde mi ("$ 1,250"; yerel ayarın para biçimine göre, `Fmt.symbolLeads`).
    var leadingUnit = false
    @FocusState private var focused: Bool

    /// Yerelleştirilen etiketle. Hata metni doğrulamada kurulur (`String`), olduğu gibi yazılır.
    init(label: LocalizedStringResource, text: Binding<String>, placeholder: LocalizedStringResource? = nil,
         help: LocalizedStringResource? = nil, error: String? = nil, keyboard: UIKeyboardType = .default,
         trailing: String? = nil, leadingUnit: Bool = false) {
        self.label = Text(label)
        _text = text
        self.placeholder = placeholder.map { Text($0) }
        self.help = help.map { Text($0) }
        self.error = error.map { Text($0) }
        self.keyboard = keyboard
        self.trailing = trailing
        self.leadingUnit = leadingUnit
    }

    /// Olduğu gibi gösterilen metinlerle.
    @_disfavoredOverload
    init(label: String, text: Binding<String>, placeholder: String = "", help: String? = nil, error: String? = nil,
         keyboard: UIKeyboardType = .default, trailing: String? = nil, leadingUnit: Bool = false) {
        self.label = Text(label)
        _text = text
        self.placeholder = placeholder.isEmpty ? nil : Text(placeholder)
        self.help = help.map { Text($0) }
        self.error = error.map { Text($0) }
        self.keyboard = keyboard
        self.trailing = trailing
        self.leadingUnit = leadingUnit
    }

    var body: some View {
        VStack(alignment: .leading, spacing: YBSpace.s2) {
            label.font(.subheadline.weight(.medium)).foregroundStyle(.ybText)
            HStack(spacing: YBSpace.s2) {
                if leadingUnit, let trailing {
                    Text(trailing).font(.body).foregroundStyle(.ybTextSecondary)
                }
                // Etiket VoiceOver içindir; yer tutucu yoksa alanda etiket görünmesin diye boş metin verilir.
                TextField(text: $text, prompt: placeholder ?? Text(verbatim: "")) { label }
                    .font(.body)
                    .keyboardType(keyboard)
                    .focused($focused)
                    .foregroundStyle(.ybText)
                if !leadingUnit, let trailing {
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
                Label { error } icon: { Image(systemName: "exclamationmark.circle.fill") }
                    .font(.footnote).foregroundStyle(.ybNegative)
            } else if let help {
                help.font(.footnote).foregroundStyle(.ybTextSecondary)
            }
        }
    }
}

/// Sabit değer gösteren alan kutusu: üstte etiket, altta `surface-2` kutu.
/// Seçici biçiminde (`value` + `options`) kutuda seçili değer ve yukarı-aşağı ok durur; kutunun tamamı menüyü açar,
/// VoiceOver etiketi alan adı, değeri seçili değerdir.
struct YBFieldBox<Content: View, Options: View>: View {
    let label: Text
    private let value: String?
    private let content: Content
    private let options: Options?

    var body: some View {
        VStack(alignment: .leading, spacing: YBSpace.s2) {
            label.font(.subheadline.weight(.medium)).foregroundStyle(.ybText)
            if let options {
                Menu {
                    options
                } label: {
                    box.contentShape(Rectangle())
                }
                .accessibilityLabel(label)
                .accessibilityValue(value ?? "")
            } else {
                box
            }
        }
    }

    private var box: some View {
        HStack(spacing: YBSpace.s2) { content }
            .padding(.horizontal, YBSpace.s4)
            .frame(minHeight: YBSize.controlMd)
            .frame(maxWidth: .infinity, alignment: .leading)
            .background(.ybSurface2, in: RoundedRectangle(cornerRadius: YBRadius.md, style: .continuous))
    }
}

extension YBFieldBox where Options == EmptyView {
    /// Salt okunur alan: kutuda `content`.
    init(label: LocalizedStringResource, @ViewBuilder content: () -> Content) {
        self.label = Text(label)
        self.value = nil
        self.content = content()
        self.options = nil
    }

    /// Olduğu gibi gösterilen etiketle.
    @_disfavoredOverload
    init(label: some StringProtocol, @ViewBuilder content: () -> Content) {
        self.label = Text(label)
        self.value = nil
        self.content = content()
        self.options = nil
    }
}

extension YBFieldBox where Content == YBFieldBoxValue {
    /// Seçici alanı: kutuda `value` ve yukarı-aşağı ok; dokununca `options` (ör. `Picker`) menüsü açılır.
    init(label: LocalizedStringResource, value: String, @ViewBuilder options: () -> Options) {
        self.label = Text(label)
        self.value = value
        self.content = YBFieldBoxValue(text: value)
        self.options = options()
    }

    /// Olduğu gibi gösterilen etiketle.
    @_disfavoredOverload
    init(label: some StringProtocol, value: String, @ViewBuilder options: () -> Options) {
        self.label = Text(label)
        self.value = value
        self.content = YBFieldBoxValue(text: value)
        self.options = options()
    }
}

/// Seçici alanının kutu içeriği: tek satır değer, sonda menü oku.
struct YBFieldBoxValue: View {
    let text: String

    var body: some View {
        Text(text)
            .font(.body)
            .foregroundStyle(.ybText)
            .lineLimit(1)
        Spacer(minLength: 0)
        YBChevron(.menu)
    }
}
