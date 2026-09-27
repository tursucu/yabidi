import SwiftUI

// MARK: - Bant (toast): "Kaydedildi · Geri al"

/// Alttaki geçici bant (`yb-toast`): ikon, mesaj ve isteğe bağlı "Geri al"; dokununca kapanır.
struct YBToast: View {
    let toast: ToastData
    var onUndo: () -> Void
    var onDismiss: () -> Void

    var body: some View {
        HStack(spacing: YBSpace.s3) {
            if let systemImage = toast.systemImage {
                Image(systemName: systemImage).foregroundStyle(.ybPositive)
            }
            Text(toast.message).font(.subheadline).foregroundStyle(.ybOnInverse).frame(maxWidth: .infinity, alignment: .leading)
            if toast.undo != nil {
                Button(.commonUndo, action: onUndo)
                    .font(.subheadline.weight(.semibold))
                    .foregroundStyle(.ybOnInverseAccent)
                    .padding(.horizontal, 10)
                    .frame(minHeight: 32)
            }
        }
        .padding(.leading, YBSpace.s4)
        .padding(.trailing, 10)
        .frame(minHeight: 48)
        .background(.ybSurfaceInverse, in: Capsule())
        .shadow(color: .black.opacity(0.35), radius: 16, y: 8)
        .padding(.horizontal, YBSpace.s4)
        .onTapGesture(perform: onDismiss)
        .accessibilityElement(children: .contain)
    }
}

// MARK: - Kalıcı bant (`yb-banner`)

struct YBBanner: View {
    /// `info`: bilgi (ör. kaydedilen hareket başka ayda), `warning` ve `negative`: sorun.
    enum Tone { case info, warning, negative }
    let tone: Tone
    let text: Text
    var actionTitle: Text?
    var action: (() -> Void)?

    init(tone: Tone, text: LocalizedStringResource, actionTitle: LocalizedStringResource? = nil, action: (() -> Void)? = nil) {
        self.tone = tone
        self.text = Text(text)
        self.actionTitle = actionTitle.map { Text($0) }
        self.action = action
    }

    /// Olduğu gibi gösterilen metinlerle (sunucunun ya da ağ katmanının hata metni).
    @_disfavoredOverload
    init(tone: Tone, text: String, actionTitle: String? = nil, action: (() -> Void)? = nil) {
        self.tone = tone
        self.text = Text(text)
        self.actionTitle = actionTitle.map { Text($0) }
        self.action = action
    }

    var body: some View {
        HStack(alignment: .top, spacing: YBSpace.s2) {
            Image(systemName: icon)
                .foregroundStyle(iconColor)
                .padding(.top, 1)
                .accessibilityHidden(true)
            VStack(alignment: .leading, spacing: 2) {
                text.font(.subheadline).foregroundStyle(.ybText)
                if let actionTitle, let action {
                    Button(action: action) { actionTitle }.font(.subheadline.weight(.semibold)).foregroundStyle(.ybPrimary)
                }
            }
            Spacer(minLength: 0)
        }
        .padding(.horizontal, YBSpace.s4)
        .padding(.vertical, 10)
        .background(background, in: RoundedRectangle(cornerRadius: YBRadius.md, style: .continuous))
    }

    private var icon: String {
        switch tone {
        case .info: "info.circle.fill"
        case .warning: "exclamationmark.triangle.fill"
        case .negative: "exclamationmark.circle.fill"
        }
    }

    private var iconColor: Color {
        switch tone {
        case .info: .ybPrimary
        case .warning: .ybWarning
        case .negative: .ybNegative
        }
    }

    private var background: Color {
        switch tone {
        case .info: .ybPrimarySoft
        case .warning: .ybWarningSoft
        case .negative: .ybNegativeSoft
        }
    }
}

// MARK: - Boş durum

struct YBEmptyState: View {
    let systemImage: String
    let title: Text
    let message: Text
    var actionTitle: Text?
    var action: (() -> Void)?

    init(systemImage: String, title: LocalizedStringResource, message: LocalizedStringResource,
         actionTitle: LocalizedStringResource? = nil, action: (() -> Void)? = nil) {
        self.systemImage = systemImage
        self.title = Text(title)
        self.message = Text(message)
        self.actionTitle = actionTitle.map { Text($0) }
        self.action = action
    }

    /// Olduğu gibi gösterilen metinlerle.
    @_disfavoredOverload
    init(systemImage: String, title: String, message: String, actionTitle: String? = nil, action: (() -> Void)? = nil) {
        self.systemImage = systemImage
        self.title = Text(title)
        self.message = Text(message)
        self.actionTitle = actionTitle.map { Text($0) }
        self.action = action
    }

    var body: some View {
        VStack(spacing: YBSpace.s3) {
            Image(systemName: systemImage)
                .font(.system(size: 26, weight: .semibold))
                .foregroundStyle(.ybTextSecondary)
                .frame(width: 64, height: 64)
                .background(.ybSurface2, in: Circle())
            title.font(.title3.weight(.semibold)).foregroundStyle(.ybText).padding(.top, 4)
            message.font(.subheadline).foregroundStyle(.ybTextSecondary).multilineTextAlignment(.center).frame(maxWidth: 280)
            if let actionTitle, let action {
                Button(action: action) { actionTitle }.buttonStyle(.yb(.primary)).padding(.top, 4)
            }
        }
        .frame(maxWidth: .infinity)
        .padding(.vertical, YBSpace.s8)
        .padding(.horizontal, YBSpace.s6)
    }
}

// MARK: - İskelet

/// Yavaş nabızlı iskelet blok (Hareketi Azalt açıkken sabit). Zemin varsayılan `surface-2`;
/// `surface-2` bir kutunun içinde `fill: .ybBorder` verilir.
struct YBSkeleton: View {
    var width: CGFloat? = nil
    var height: CGFloat = 14
    var radius: CGFloat = 6
    var fill: Color = .ybSurface2
    @Environment(\.accessibilityReduceMotion) private var reduceMotion
    @State private var dim = false

    var body: some View {
        RoundedRectangle(cornerRadius: radius, style: .continuous)
            .fill(fill)
            .frame(width: width, height: height)
            .opacity(dim ? 0.55 : 1)
            .onAppear {
                guard !reduceMotion else { return }
                withAnimation(.easeInOut(duration: 0.7).repeatForever(autoreverses: true)) { dim = true }
            }
            .accessibilityHidden(true)
    }
}

// MARK: - Kutlama (genişleyen iki halka, konfeti yok)

struct CelebrationBurst: View {
    var systemImage = "checkmark"
    @Environment(\.accessibilityReduceMotion) private var reduceMotion
    @State private var animate = false
    @State private var pop = false

    var body: some View {
        ZStack {
            if !reduceMotion {
                ForEach(0..<2) { i in
                    Circle()
                        .strokeBorder(.ybPositive, lineWidth: 2)
                        .scaleEffect(animate ? 1.35 : 0.6)
                        .opacity(animate ? 0 : 1)
                        .animation(.easeOut(duration: 1.6).repeatForever(autoreverses: false).delay(Double(i) * 0.5), value: animate)
                }
            }
            Image(systemName: systemImage)
                .font(.system(size: 34, weight: .bold))
                .foregroundStyle(.ybPositive)
                .frame(width: 80, height: 80)
                .background(.ybPositiveSoft, in: Circle())
                .scaleEffect(pop ? 1 : 0.7)
        }
        .frame(width: 112, height: 112)
        .onAppear {
            animate = true
            withAnimation(.spring(response: 0.45, dampingFraction: 0.55)) { pop = true }
        }
        .accessibilityHidden(true)
    }
}

// MARK: - Yazıyor göstergesi

struct TypingIndicator: View {
    @Environment(\.accessibilityReduceMotion) private var reduceMotion
    @State private var phase = 0.0

    var body: some View {
        TimelineView(.animation(minimumInterval: 1 / 30, paused: reduceMotion)) { context in
            let t = context.date.timeIntervalSinceReferenceDate
            HStack(spacing: 4) {
                ForEach(0..<3) { i in
                    let p = (sin((t * 5.2) - Double(i) * 0.9) + 1) / 2
                    Circle()
                        .fill(.ybTextSecondary)
                        .frame(width: 7, height: 7)
                        .opacity(reduceMotion ? 0.6 : 0.35 + 0.65 * p)
                        .offset(y: reduceMotion ? 0 : -2 * p)
                }
            }
            .frame(height: 22)
        }
        .accessibilityLabel(.dsTypingIndicatorAccessibilityLabel)
    }
}
