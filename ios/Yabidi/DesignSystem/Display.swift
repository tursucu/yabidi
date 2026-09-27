import SwiftUI

// MARK: - Rozet (`yb-badge`)

enum YBBadgeTone {
    case neutral, ai, positive, warning, negative, premium

    var fg: Color {
        switch self {
        case .neutral: .ybTextSecondary
        case .ai: .ybPrimary
        case .positive: .ybPositive
        case .warning: .ybWarning
        case .negative: .ybNegative
        case .premium: .ybOnPrimary
        }
    }

    var bg: Color {
        switch self {
        case .neutral: .ybSurface2
        case .ai: .ybPrimarySoft
        case .positive: .ybPositiveSoft
        case .warning: .ybWarningSoft
        case .negative: .ybNegativeSoft
        case .premium: .ybPrimary
        }
    }
}

/// 22 pt kapsül rozet, `caption-1` 600.
struct YBBadge: View {
    let text: Text
    var systemImage: String?
    var tone: YBBadgeTone = .neutral

    init(text: LocalizedStringResource, systemImage: String? = nil, tone: YBBadgeTone = .neutral) {
        self.init(text: Text(text), systemImage: systemImage, tone: tone)
    }

    /// Olduğu gibi gösterilen metin (kategori adı, taksit metni).
    @_disfavoredOverload
    init(text: some StringProtocol, systemImage: String? = nil, tone: YBBadgeTone = .neutral) {
        self.init(text: Text(text), systemImage: systemImage, tone: tone)
    }

    init(text: Text, systemImage: String? = nil, tone: YBBadgeTone = .neutral) {
        self.text = text
        self.systemImage = systemImage
        self.tone = tone
    }

    var body: some View {
        HStack(spacing: 4) {
            if let systemImage { Image(systemName: systemImage).font(.system(size: 10, weight: .bold)) }
            text
        }
        .font(.caption.weight(.semibold))
        .lineLimit(1)
        .foregroundStyle(tone.fg)
        .padding(.horizontal, 8)
        .frame(minHeight: 22)
        .background(tone.bg, in: Capsule())
        .fixedSize()
    }
}

// MARK: - İkon rozetleri

/// Kategori rozeti: 32 pt (liste) ya da 44 pt (seçici, detay). Sembol + ad birlikte; rengi tek başına anlam taşımaz.
struct YBCategoryBadge: View {
    let category: Category
    var large = false

    var body: some View {
        YBIconBadge(systemImage: category.symbol,
                    fg: category.tint?.fg ?? .ybPositive,
                    bg: category.tint?.bg ?? .ybPositiveSoft,
                    large: large)
            .accessibilityLabel(category.title)
    }
}

/// Genel ikon rozeti (kategori, hesap, transfer).
struct YBIconBadge: View {
    let systemImage: String
    var fg: Color = .ybText
    var bg: Color = .ybSurface2
    var large = false

    var body: some View {
        Image(systemName: systemImage)
            .font(.system(size: large ? 20 : 15, weight: .semibold))
            .foregroundStyle(fg)
            .frame(width: large ? YBSize.badgeLg : YBSize.badgeMd, height: large ? YBSize.badgeLg : YBSize.badgeMd)
            .background(bg, in: RoundedRectangle(cornerRadius: large ? YBRadius.md : YBRadius.sm, style: .continuous))
    }
}

/// Hesap türü rozeti (nötr).
struct YBAccountBadge: View {
    let kind: AccountKind
    var large = false

    var body: some View {
        YBIconBadge(systemImage: kind.symbol, large: large).accessibilityLabel(kind.title)
    }
}

/// Kişi avatarı (`YBAvatar`; Android `YbAvatar`): fotoğraf varsa daire içinde fotoğraf; yoksa `primary-soft` daire üstünde
/// `primary` baş harfler (en çok iki, SF Pro Rounded kalın; `PersonName.initials`); o da yoksa kişi ikonu. Boylar: 64 pt
/// (profil başlığı), 96 pt (profil ekranı). Tasarım sisteminde henüz yok (design/open-questions.md 32). Süstür: ad yanında
/// yazılı olduğu için VoiceOver okumaz.
struct YBAvatar: View {
    var photo: Image?
    var initials: String?
    var size: CGFloat = 64

    var body: some View {
        ZStack {
            if let photo {
                photo
                    .resizable()
                    .scaledToFill()
            } else {
                Circle().fill(.ybPrimarySoft)
                if let initials, !initials.isEmpty {
                    Text(verbatim: initials)
                        .font(.system(size: size * 0.4, weight: .bold, design: .rounded))
                        .lineLimit(1)
                        .minimumScaleFactor(0.6)
                        .padding(.horizontal, size * 0.12)
                } else {
                    Image(systemName: "person.fill")
                        .font(.system(size: size * 0.375, weight: .semibold))
                }
            }
        }
        .foregroundStyle(.ybPrimary)
        .frame(width: size, height: size)
        .clipShape(Circle())
        .accessibilityHidden(true)
    }
}

/// 36 pt yuvarlak içgörü ikonu.
struct InsightIcon: View {
    let systemImage: String
    var fg: Color = .ybPrimary
    var bg: Color = .ybPrimarySoft

    var body: some View {
        Image(systemName: systemImage)
            .font(.system(size: 15, weight: .semibold))
            .foregroundStyle(fg)
            .frame(width: 36, height: 36)
            .background(bg, in: Circle())
            .accessibilityHidden(true)
    }
}

/// 30 pt kare ikon karosu (ayar satırı, avantaj listesi).
struct IconTile: View {
    let systemImage: String
    var primary = false
    var size: CGFloat = 30

    var body: some View {
        Image(systemName: systemImage)
            .font(.system(size: size * 0.5, weight: .semibold))
            .foregroundStyle(primary ? Color.ybPrimary : Color.ybText)
            .frame(width: size, height: size)
            .background(primary ? Color.ybPrimarySoft : Color.ybSurface2, in: RoundedRectangle(cornerRadius: YBRadius.sm, style: .continuous))
            .accessibilityHidden(true)
    }
}

/// Tarih karosu: gün numarası + kısa ay.
struct DateTile: View {
    let date: Date
    var tone: BudgetState = .normal
    var compact = false

    var body: some View {
        let fg: Color = tone == .warning ? .ybWarning : (tone == .over ? .ybNegative : .ybText)
        let sub: Color = tone == .warning ? .ybWarning : (tone == .over ? .ybNegative : .ybTextSecondary)
        let bg: Color = tone == .warning ? .ybWarningSoft : (tone == .over ? .ybNegativeSoft : .ybSurface2)
        VStack(spacing: 0) {
            Text(Fmt.day(date))
                .font(.system(size: compact ? 17 : 20, weight: .bold, design: .rounded))
                .monospacedDigit()
                .foregroundStyle(fg)
            Text(Fmt.monthShort(date).uppercased(with: Fmt.locale))
                .font(.system(size: 11, weight: .semibold))
                .foregroundStyle(sub)
        }
        .frame(width: compact ? 40 : 48)
        .padding(.vertical, compact ? 4 : 6)
        .background(bg, in: RoundedRectangle(cornerRadius: YBRadius.md, style: .continuous))
        .accessibilityElement(children: .combine)
    }
}

// MARK: - İlerleme

/// 8 pt ilerleme çubuğu. Aşımda tam dolu `negative`.
struct YBProgressBar: View {
    var value: Double
    var state: BudgetState = .normal
    var height: CGFloat = 8

    var body: some View {
        GeometryReader { geo in
            ZStack(alignment: .leading) {
                Capsule().fill(state.track)
                Capsule().fill(state.fill)
                    .frame(width: max(value > 0 ? height : 0, geo.size.width * CGFloat(state == .over ? 1 : min(max(value, 0), 1))))
            }
        }
        .frame(height: height)
        .accessibilityElement()
        .accessibilityValue(Fmt.percent(value * 100))
    }
}

/// Halka ilerleme: 64 pt ya da 96 pt.
struct YBRing<Label: View>: View {
    var value: Double
    var state: BudgetState = .normal
    var large = false
    @ViewBuilder var label: Label

    var body: some View {
        let size: CGFloat = large ? 96 : 64
        let line: CGFloat = large ? 8.5 : 7
        ZStack {
            Circle().stroke(state.track, lineWidth: line)
            Circle()
                .trim(from: 0, to: CGFloat(min(max(value, 0), 1)))
                .stroke(state.fill, style: StrokeStyle(lineWidth: line, lineCap: .round))
                .rotationEffect(.degrees(-90))
            label
                .font(.system(size: large ? 20 : 15, weight: .semibold, design: .rounded))
                .monospacedDigit()
                .foregroundStyle(.ybText)
        }
        .frame(width: size, height: size)
        .padding(line / 2)
        .accessibilityElement(children: .ignore)
        .accessibilityValue(Fmt.percent(value * 100))
    }
}

extension YBRing where Label == Text {
    /// Yüzde etiketli halka ("%85").
    init(value: Double, state: BudgetState = .normal, large: Bool = false) {
        self.value = value
        self.state = state
        self.large = large
        self.label = Text(Fmt.percent(value * 100))
    }
}

// MARK: - Bölüm başlığı, liste

/// `headline` başlık + sağda toplam ya da bağlantı. `trailing` biçimlenmiş değerdir, olduğu gibi yazılır.
struct YBSectionHeader: View {
    let title: Text
    var trailing: String?
    var trailingColor: Color = .ybTextSecondary
    /// Öğeler arası yatay aralık (nil: sistem aralığı).
    var spacing: CGFloat?
    var actionTitle: Text?
    var action: (() -> Void)?

    init(title: LocalizedStringResource, trailing: String? = nil, trailingColor: Color = .ybTextSecondary,
         spacing: CGFloat? = nil, actionTitle: LocalizedStringResource? = nil, action: (() -> Void)? = nil) {
        self.title = Text(title)
        self.trailing = trailing
        self.trailingColor = trailingColor
        self.spacing = spacing
        self.actionTitle = actionTitle.map { Text($0) }
        self.action = action
    }

    /// Olduğu gibi gösterilen başlık (ay adı, kategori adı).
    @_disfavoredOverload
    init(title: some StringProtocol, trailing: String? = nil, trailingColor: Color = .ybTextSecondary,
         spacing: CGFloat? = nil, actionTitle: LocalizedStringResource? = nil, action: (() -> Void)? = nil) {
        self.title = Text(title)
        self.trailing = trailing
        self.trailingColor = trailingColor
        self.spacing = spacing
        self.actionTitle = actionTitle.map { Text($0) }
        self.action = action
    }

    /// Olduğu gibi gösterilen başlık ve bağlantı metniyle (bağlantı yoksa nil).
    @_disfavoredOverload
    init(title: some StringProtocol, trailing: String? = nil, trailingColor: Color = .ybTextSecondary,
         spacing: CGFloat? = nil, actionTitle: String?, action: (() -> Void)? = nil) {
        self.title = Text(title)
        self.trailing = trailing
        self.trailingColor = trailingColor
        self.spacing = spacing
        self.actionTitle = actionTitle.map { Text($0) }
        self.action = action
    }

    var body: some View {
        HStack(alignment: .firstTextBaseline, spacing: spacing) {
            title.font(.headline).foregroundStyle(.ybText).accessibilityAddTraits(.isHeader)
            Spacer(minLength: YBSpace.s3)
            if let trailing {
                Text(trailing).font(.subheadline).monospacedDigit().foregroundStyle(trailingColor)
            }
            if let actionTitle, let action {
                Button(action: action) { actionTitle }
                    .font(.subheadline.weight(.semibold))
                    .foregroundStyle(.ybPrimary)
            }
        }
        .padding(.horizontal, YBSpace.s1)
        .padding(.top, YBSpace.s2)
    }
}

/// Gruplu liste (`yb-list`): satırlar arasına girintili 1 pt ayraç koyar, satırların basılı zeminini köşelere kırpar.
/// `.card`: `surface` zemin + 1 pt `border` çerçeve, ayraç 60 pt girintili (rozetli satırlar).
/// `.inset`: `surface-2` zemin, çerçevesiz, ayraç 16 pt girintili (sheet formları `is-inset-0`, AI kartı içi `yb-ai-inner`).
struct YBList<Content: View>: View {
    enum Style { case card, inset }

    let style: Style
    let separatorInset: CGFloat
    let radius: CGFloat
    let fill: Color
    /// Liste içinde üst ve alt boşluk (AI kartı içi: 4 pt).
    let verticalPadding: CGFloat
    let content: Content

    init(style: Style = .card, separatorInset: CGFloat? = nil, radius: CGFloat = YBRadius.lg, fill: Color? = nil,
         verticalPadding: CGFloat = 0, @ViewBuilder content: () -> Content) {
        self.style = style
        self.separatorInset = separatorInset ?? (style == .card ? 60 : YBSpace.s4)
        self.radius = radius
        self.fill = fill ?? (style == .card ? .ybSurface : .ybSurface2)
        self.verticalPadding = verticalPadding
        self.content = content()
    }

    var body: some View {
        let shape = RoundedRectangle(cornerRadius: radius, style: .continuous)
        VStack(spacing: 0) {
            Group(subviews: content) { subviews in
                ForEach(Array(subviews.enumerated()), id: \.element.id) { index, subview in
                    if index > 0 {
                        YBDivider().padding(.leading, separatorInset)
                    }
                    subview
                }
            }
        }
        .padding(.vertical, verticalPadding)
        .background(fill, in: shape)
        .clipShape(shape)
        .overlay {
            if style == .card {
                shape.strokeBorder(.ybBorder, lineWidth: 1)
            }
        }
    }
}

/// Satırın bölüm kartındaki yeri (native `List` satırları); köşe yuvarlaması ve çerçeve buna göre çizilir.
enum YBListRowPosition {
    case single, first, middle, last

    init(index: Int, count: Int) {
        if count <= 1 { self = .single }
        else if index == 0 { self = .first }
        else if index == count - 1 { self = .last }
        else { self = .middle }
    }

    var hasTopEdge: Bool { self == .single || self == .first }
    var hasBottomEdge: Bool { self == .single || self == .last }

    var shape: UnevenRoundedRectangle {
        let top: CGFloat = hasTopEdge ? YBRadius.lg : 0
        let bottom: CGFloat = hasBottomEdge ? YBRadius.lg : 0
        return UnevenRoundedRectangle(topLeadingRadius: top, bottomLeadingRadius: bottom,
                                      bottomTrailingRadius: bottom, topTrailingRadius: top, style: .continuous)
    }
}

/// Native `List` satırına `yb-list` kart görünümü veren `listRowBackground`: `surface` dolgu, 1 pt `border` çerçeve parçası
/// ve 60 pt girintili ayraç. Kenarlarda 16 pt boşluk bırakır.
struct YBListRowBackground: View {
    var position: YBListRowPosition
    var separatorInset: CGFloat = 60
    var horizontalInset: CGFloat = YBSpace.s4

    var body: some View {
        ZStack(alignment: .topLeading) {
            position.shape.fill(Color.ybSurface)
            // Komşu satıra devam eden kenarın çizgisi kırpılarak gizlenir; tek bir kart çerçevesi oluşur.
            position.shape
                .strokeBorder(Color.ybBorder, lineWidth: 1)
                .padding(.top, position.hasTopEdge ? 0 : -2)
                .padding(.bottom, position.hasBottomEdge ? 0 : -2)
            if !position.hasTopEdge {
                YBDivider().padding(.leading, separatorInset)
            }
        }
        .clipped()
        .padding(.horizontal, horizontalInset)
    }
}

/// Satır iskeleti (`yb-row`): önde rozet, ortada başlık/alt satır, sonda değer. En az 52 pt.
struct YBRow<Leading: View, Subtitle: View, Trailing: View>: View {
    let title: Text
    var strong = false
    var titleColor: Color = .ybText
    @ViewBuilder var leading: Leading
    @ViewBuilder var subtitle: Subtitle
    @ViewBuilder var trailing: Trailing

    init(title: LocalizedStringResource, strong: Bool = false, titleColor: Color = .ybText,
         @ViewBuilder leading: () -> Leading, @ViewBuilder subtitle: () -> Subtitle, @ViewBuilder trailing: () -> Trailing) {
        self.title = Text(title)
        self.strong = strong
        self.titleColor = titleColor
        self.leading = leading()
        self.subtitle = subtitle()
        self.trailing = trailing()
    }

    /// Olduğu gibi gösterilen başlık (hareket, hesap ya da kategori adı).
    @_disfavoredOverload
    init(title: some StringProtocol, strong: Bool = false, titleColor: Color = .ybText,
         @ViewBuilder leading: () -> Leading, @ViewBuilder subtitle: () -> Subtitle, @ViewBuilder trailing: () -> Trailing) {
        self.title = Text(title)
        self.strong = strong
        self.titleColor = titleColor
        self.leading = leading()
        self.subtitle = subtitle()
        self.trailing = trailing()
    }

    var body: some View {
        HStack(spacing: YBSpace.s3) {
            leading
            VStack(alignment: .leading, spacing: 2) {
                title
                    .font(.body.weight(strong ? .semibold : .regular))
                    .foregroundStyle(titleColor)
                    .lineLimit(2)
                subtitle
                    .font(.footnote)
                    .foregroundStyle(.ybTextSecondary)
            }
            .frame(maxWidth: .infinity, alignment: .leading)
            trailing
        }
        .padding(.horizontal, YBSpace.s4)
        .padding(.vertical, 10)
        .frame(minHeight: 52)
        .contentShape(Rectangle())
    }
}

/// Anahtar-değer satırı (ayar satırı gibi): sağda değer ve ok. `singleLine`: değer tek satırda kalır, sığmazsa önce biraz
/// küçülür sonra ortadan kısalır (e-posta adresi: satır kırılıp tire eklenmez, alan adı görünür kalır).
struct YBValueRow: View {
    let title: Text
    var value: String?
    var systemImage: String?
    var chevron = true
    var titleColor: Color = .ybText
    var singleLine = false

    init(title: LocalizedStringResource, value: String? = nil, systemImage: String? = nil, chevron: Bool = true,
         titleColor: Color = .ybText, singleLine: Bool = false) {
        self.init(title: Text(title), value: value, systemImage: systemImage, chevron: chevron, titleColor: titleColor,
                  singleLine: singleLine)
    }

    /// Olduğu gibi gösterilen başlık.
    @_disfavoredOverload
    init(title: some StringProtocol, value: String? = nil, systemImage: String? = nil, chevron: Bool = true,
         titleColor: Color = .ybText, singleLine: Bool = false) {
        self.init(title: Text(title), value: value, systemImage: systemImage, chevron: chevron, titleColor: titleColor,
                  singleLine: singleLine)
    }

    init(title: Text, value: String?, systemImage: String?, chevron: Bool, titleColor: Color, singleLine: Bool) {
        self.title = title
        self.value = value
        self.systemImage = systemImage
        self.chevron = chevron
        self.titleColor = titleColor
        self.singleLine = singleLine
    }

    var body: some View {
        HStack(spacing: YBSpace.s3) {
            if let systemImage { IconTile(systemImage: systemImage) }
            title.font(.body).foregroundStyle(titleColor)
                .fixedSize(horizontal: singleLine, vertical: false)
            Spacer(minLength: YBSpace.s3)
            if let value {
                if singleLine {
                    Text(verbatim: value).font(.body).foregroundStyle(.ybTextSecondary)
                        .lineLimit(1)
                        .minimumScaleFactor(0.85)
                        .truncationMode(.middle)
                        .layoutPriority(1)
                } else {
                    Text(value).font(.body).foregroundStyle(.ybTextSecondary).multilineTextAlignment(.trailing)
                }
            }
            if chevron { YBChevron() }
        }
        .padding(.horizontal, YBSpace.s4)
        .padding(.vertical, 10)
        .frame(minHeight: 52)
        .contentShape(Rectangle())
    }
}

/// Satır ve kart sonundaki ok (`yb-chev`): `footnote` yarı kalın, `text-tertiary`. Süs olduğu için VoiceOver okumaz.
/// `.menu`: seçim menüsü açan satırlardaki yukarı-aşağı ok.
struct YBChevron: View {
    enum Kind { case forward, menu }
    var kind: Kind

    init(_ kind: Kind = .forward) {
        self.kind = kind
    }

    var body: some View {
        Image(systemName: kind == .forward ? "chevron.right" : "chevron.up.chevron.down")
            .font(.footnote.weight(.semibold))
            .foregroundStyle(.ybTextTertiary)
            .accessibilityHidden(true)
    }
}

/// 1 pt ayraç (`yb-divider`).
struct YBDivider: View {
    var body: some View {
        Rectangle().fill(.ybBorder).frame(height: 1).accessibilityHidden(true)
    }
}

// MARK: - Tutar

enum AmountStyle {
    case large, medium, small, body
}

/// Gizli moda saygılı tutar. Gelir `+` ve `positive`, gider `−` ve `text-primary`. Para birimi verilmezse kullanıcının
/// temel para birimi.
struct YBAmount: View {
    @Environment(AppStore.self) private var store
    let value: Decimal
    /// Para birimi (nil: kullanıcının temel para birimi, `Fmt.defaultCurrency`).
    var currency: String?
    var sign: SignDisplay = .auto
    var decimals = true
    var style: AmountStyle = .small
    /// Pozitif değeri `positive` renkte göster.
    var colorPositive = false
    var color: Color?

    var body: some View {
        let text = Text(store.money(value, currency: currency, sign: sign, decimals: decimals))
        styled(text)
            .foregroundStyle(color ?? (colorPositive && value > 0 ? Color.ybPositive : Color.ybText))
            .accessibilityLabel(store.amountsHidden ? String(localized: .commonHiddenAmount)
                                : Fmt.money(value, currency: currency, sign: sign, decimals: decimals))
    }

    @ViewBuilder
    private func styled(_ text: Text) -> some View {
        switch style {
        case .large: text.ybAmountLarge()
        case .medium: text.ybAmountMedium().lineLimit(1).minimumScaleFactor(0.8)
        case .small: text.ybAmountSmall().lineLimit(1)
        case .body: text.font(.body).monospacedDigit()
        }
    }
}

/// Etiket + tutar (`yb-kv`). Değer biçimlenmiş metindir, olduğu gibi yazılır.
struct KVItem: View {
    let label: Text
    let value: String
    var valueColor: Color = .ybText
    var alignment: HorizontalAlignment = .leading

    init(label: LocalizedStringResource, value: String, valueColor: Color = .ybText, alignment: HorizontalAlignment = .leading) {
        self.init(label: Text(label), value: value, valueColor: valueColor, alignment: alignment)
    }

    /// Olduğu gibi gösterilen etiket.
    @_disfavoredOverload
    init(label: some StringProtocol, value: String, valueColor: Color = .ybText, alignment: HorizontalAlignment = .leading) {
        self.init(label: Text(label), value: value, valueColor: valueColor, alignment: alignment)
    }

    init(label: Text, value: String, valueColor: Color, alignment: HorizontalAlignment) {
        self.label = label
        self.value = value
        self.valueColor = valueColor
        self.alignment = alignment
    }

    var body: some View {
        VStack(alignment: alignment, spacing: 2) {
            label.font(.footnote).foregroundStyle(.ybTextSecondary)
            Text(value).font(.system(.body, design: .rounded, weight: .semibold)).monospacedDigit().foregroundStyle(valueColor)
        }
        .frame(maxWidth: .infinity, alignment: alignment == .leading ? .leading : .trailing)
        .accessibilityElement(children: .combine)
    }
}

/// Gelir/gider çubuk satırı (`yb-bar-row`). Etiket sütunu 56 pt; uzun dillerde ("Expenses", "Dépenses") yazı sığana
/// kadar küçülür, kesilmez.
struct BarRow: View {
    let label: Text
    let fraction: Double
    let value: String
    var isIncome = false
    /// Etiket sütununun genişliği; alt alta satırlar aynı değeri alır ki çubuklar hizalı başlasın.
    var labelWidth: CGFloat = 56

    init(label: LocalizedStringResource, fraction: Double, value: String, isIncome: Bool = false, labelWidth: CGFloat = 56) {
        self.init(label: Text(label), fraction: fraction, value: value, isIncome: isIncome, labelWidth: labelWidth)
    }

    /// Olduğu gibi gösterilen etiket (ay adı).
    @_disfavoredOverload
    init(label: some StringProtocol, fraction: Double, value: String, isIncome: Bool = false, labelWidth: CGFloat = 56) {
        self.init(label: Text(label), fraction: fraction, value: value, isIncome: isIncome, labelWidth: labelWidth)
    }

    init(label: Text, fraction: Double, value: String, isIncome: Bool, labelWidth: CGFloat = 56) {
        self.label = label
        self.fraction = fraction
        self.value = value
        self.isIncome = isIncome
        self.labelWidth = labelWidth
    }

    /// Etiket sütunu: en az 56 pt; çeviri daha uzunsa en uzun etiketin `subheadline` genişliği ("Dépenses").
    static func labelWidth(for labels: [String]) -> CGFloat {
        let font = UIFont.preferredFont(forTextStyle: .subheadline)
        let widest = labels.map { ($0 as NSString).size(withAttributes: [.font: font]).width }.max() ?? 0
        return max(56, ceil(widest))
    }

    var body: some View {
        HStack(spacing: YBSpace.s3) {
            label.font(.subheadline).foregroundStyle(.ybTextSecondary).lineLimit(1)
                .frame(width: labelWidth, alignment: .leading)
            GeometryReader { geo in
                UnevenRoundedRectangle(topLeadingRadius: 3, bottomLeadingRadius: 3, bottomTrailingRadius: 5, topTrailingRadius: 5)
                    .fill(isIncome ? Color.ybPositive : Color.ybChartNeutral)
                    .frame(width: max(6, geo.size.width * CGFloat(min(max(fraction, 0), 1))), height: 10)
                    .frame(maxHeight: .infinity, alignment: .center)
            }
            .frame(height: 20)
            Text(value).ybAmountSmall().foregroundStyle(.ybText).lineLimit(1)
        }
        .accessibilityElement(children: .combine)
    }
}

// MARK: - Durum satırı, avantaj satırı

/// İkonlu durum satırı (`yb-footnote` + 11 pt ikon): "Sabit gider, ödendi", "Kalan 5.639,60 ₺ · 4 gün".
/// İkon süstür (anlamı metin taşır); VoiceOver okumaz.
struct YBStatusLine: View {
    let symbol: String?
    let text: Text
    var color: Color = .ybTextSecondary
    /// İkon kalınlığı: Planlar'da kalın, Özet'in bütçe kartında yarı kalın.
    var symbolWeight: Font.Weight = .bold
    /// İkonun metne hizası: Planlar'da taban çizgisi, Özet'in bütçe kartında orta.
    var alignment: VerticalAlignment = .firstTextBaseline

    var body: some View {
        HStack(alignment: alignment, spacing: YBSpace.s1) {
            if let symbol {
                Image(systemName: symbol)
                    .font(.system(size: 11, weight: symbolWeight))
                    .accessibilityHidden(true)
            }
            text
        }
        .font(.footnote)
        .foregroundStyle(color)
    }
}

extension YBStatusLine {
    /// Düz metinli durum satırı (metin olduğu gibi gösterilir).
    init(symbol: String?, text: String, color: Color = .ybTextSecondary) {
        self.init(symbol: symbol, text: Text(text), color: color)
    }
}

/// Avantaj / ipucu satırı (`yb-benefits`): ikon karosu + `subheadline` metin, üstten hizalı.
struct YBBenefitRow: View {
    let systemImage: String
    let text: Text
    /// Karo `primary-soft` zeminde (Premium, izin ekranı); asistan kartlarında nötr.
    var primary = true
    /// Karo boyu; metnin üst boşluğu (6 pt) 32 pt karoya göre.
    var tileSize: CGFloat = 32

    var body: some View {
        HStack(alignment: .top, spacing: YBSpace.s3) {
            IconTile(systemImage: systemImage, primary: primary, size: tileSize)
            text
                .font(.subheadline)
                .foregroundStyle(.ybText)
                .padding(.top, 6)
                .frame(maxWidth: .infinity, alignment: .leading)
                .fixedSize(horizontal: false, vertical: true)
        }
        .accessibilityElement(children: .combine)
    }
}

// MARK: - Yardımcılar

/// Ekran zemini + kaydırılabilir dikey içerik (kenar boşluğu 16, öğeler arası 16).
struct YBPage<Content: View>: View {
    var spacing: CGFloat = YBSpace.s4
    @ViewBuilder var content: Content

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: spacing) { content }
                .padding(.horizontal, YBSpace.s4)
                .padding(.top, YBSpace.s2)
                .padding(.bottom, YBSpace.s8)
        }
        .background(Color.ybBg.ignoresSafeArea())
        .scrollDismissesKeyboard(.interactively)
    }
}

/// "Simulation, not advice." (tr "Simülasyondur, tavsiye değildir.") notu. Borç, hedef ve yatırım hesaplarının yanında
/// kaldırılamaz.
struct SimulationNote: View {
    var text: LocalizedStringResource = .commonSimulationNotAdvice
    var body: some View {
        Text(text).font(.footnote).foregroundStyle(.ybTextSecondary)
    }
}
