import SwiftUI

/// İlk açılış: üç katman alttan üste düşüp istiflenir, işaret logoya dönüşür, logo karşılama ekranındaki yerine
/// kayar, giriş butonları alttan gelir, tanıtım belirir (toplam 2,9 sn). Handoff zaman çizelgesi birebir uygulanır.
/// Gerçek veride giriş burada yapılır (Apple, Google, e-postayla kod); oturum açılınca RootView yüklemeye geçer.
struct LaunchView: View {
    /// Örnek veride giriş seçildiğinde (Apple, Google, e-posta).
    var onContinue: () -> Void

    @Environment(AppStore.self) private var store
    @Environment(\.accessibilityReduceMotion) private var reduceMotion

    /// 0: zemin · 1–3: katmanlar · 4: logo · 6: logo yerine · 7: butonlar · 8: tanıtım
    @State private var phase = 0
    @State private var slide = 0
    @State private var userSwiped = false
    @State private var timers: [Task<Void, Never>] = []
    @State private var finished = false
    /// Süren giriş (gerçek veri): düğmesinde gösterge döner, diğerleri kapanır.
    @State private var signingIn: SignInMethod?
    @State private var signInError: String?
    /// E-postayla giriş sayfası (gerçek veri).
    @State private var emailSignIn = false

    private enum SignInMethod { case apple, google }

    private let slides = IntroSlide.all

    var body: some View {
        GeometryReader { geo in
            let size = geo.size
            ZStack(alignment: .topLeading) {
                Color.ybBg.ignoresSafeArea()

                // Tanıtım: güvenli alanın 96 pt altında, 12 pt aşağıdan belirir.
                carousel(width: size.width)
                    .frame(width: size.width, height: 380)
                    .offset(y: phase >= 8 ? 96 : 108)
                    .opacity(phase >= 8 ? 1 : 0)
                    .animation(reduceMotion ? .linear(duration: 0.2) : .timingCurve(0.2, 0.8, 0.2, 1, duration: 0.5), value: phase >= 8)

                pageDots
                    .frame(width: size.width)
                    .offset(y: 494)
                    .opacity(phase >= 8 ? 1 : 0)
                    .animation(.easeOut(duration: 0.42), value: phase >= 8)

                VStack(spacing: 0) {
                    Spacer(minLength: 0)
                    authButtons
                        .padding(.horizontal, YBSpace.s4)
                        .offset(y: phase >= 7 ? 0 : 320)
                        .animation(reduceMotion ? .linear(duration: 0.2) : .timingCurve(0.32, 0.72, 0, 1, duration: 0.56), value: phase >= 7)
                }
                .frame(width: size.width, height: size.height)

                LaunchLockup(phase: phase, size: size)
            }
            .contentShape(Rectangle())
            .onTapGesture { skipToEnd() }
        }
        .onAppear {
            play()
            #if DEBUG
            // Yerel API testi: `-ybDevToken <token>` ile düğmesiz giriş (süreçte bir kez; çıkıştan sonra değil).
            if store.mode == .live { AuthService.shared.signInWithLaunchDevTokenIfNeeded() }
            #endif
        }
        .onDisappear { timers.forEach { $0.cancel() } }
        .sheet(isPresented: $emailSignIn) {
            EmailSignInView()
        }
    }

    // MARK: Tanıtım

    private func carousel(width: CGFloat) -> some View {
        TabView(selection: $slide) {
            ForEach(slides.indices, id: \.self) { i in
                IntroSlideView(slide: slides[i])
                    .tag(i)
            }
        }
        .tabViewStyle(.page(indexDisplayMode: .never))
        .simultaneousGesture(DragGesture(minimumDistance: 40).onChanged { _ in userSwiped = true })
    }

    private var pageDots: some View {
        HStack(spacing: 6) {
            ForEach(slides.indices, id: \.self) { i in
                Capsule()
                    .fill(i == slide ? Color.ybPrimary : Color.ybBorderStrong)
                    .opacity(i == slide ? 1 : 0.5)
                    .frame(width: i == slide ? 20 : 7, height: 7)
                    .animation(.easeInOut(duration: 0.3), value: slide)
            }
        }
        .accessibilityHidden(true)
    }

    // MARK: Giriş butonları

    private var authButtons: some View {
        VStack(spacing: 10) {
            Button { signIn(.apple) } label: {
                Label(.launchSignInApple, systemImage: "apple.logo")
                    .font(.headline)
                    .opacity(signingIn == .apple ? 0 : 1)
                    .frame(maxWidth: .infinity, minHeight: 50)
                    .overlay {
                        if signingIn == .apple { ProgressView().tint(.ybBg) }
                    }
                    .foregroundStyle(.ybBg)
                    .background(.ybText, in: RoundedRectangle(cornerRadius: YBRadius.md, style: .continuous))
            }
            .buttonStyle(.plain)
            .disabled(signingIn != nil)
            .opacity(isWaiting(for: .apple) ? 0.5 : 1)
            .accessibilityValue(signingIn == .apple ? Text(.launchSignInInProgress) : Text(verbatim: ""))

            Button { signIn(.google) } label: {
                HStack(spacing: 10) {
                    Text("G").font(.system(size: 17, weight: .bold, design: .rounded))
                    Text(.launchSignInGoogle).font(.headline)
                }
                .opacity(signingIn == .google ? 0 : 1)
                .frame(maxWidth: .infinity, minHeight: 50)
                .overlay {
                    if signingIn == .google { ProgressView().tint(.ybText) }
                }
                .foregroundStyle(.ybText)
                .background(.ybSurface, in: RoundedRectangle(cornerRadius: YBRadius.md, style: .continuous))
                .overlay(RoundedRectangle(cornerRadius: YBRadius.md, style: .continuous).strokeBorder(.ybBorderStrong, lineWidth: 1))
            }
            .buttonStyle(.plain)
            .disabled(signingIn != nil)
            .opacity(isWaiting(for: .google) ? 0.5 : 1)
            .accessibilityValue(signingIn == .google ? Text(.launchSignInInProgress) : Text(verbatim: ""))

            // Gerçek veride 6 haneli kodla giriş sayfası açılır; örnek veride doğrudan devam.
            Button(.launchSignInEmail, action: continueWithEmail)
                .buttonStyle(.yb(.text))
                .disabled(signingIn != nil)

            if let signInError {
                Label(signInError, systemImage: "exclamationmark.circle.fill")
                    .font(.footnote)
                    .foregroundStyle(.ybNegative)
                    .multilineTextAlignment(.center)
            }

            // Koşullar ve Gizlilik web sitesine bağlantıdır (metindeki Markdown bağlantıları; dokununca tarayıcıda açılır).
            Text(AttributedString(localized: .launchLegalAgreement))
                .font(.footnote)
                .foregroundStyle(.ybTextSecondary)
                .multilineTextAlignment(.center)
                .tint(.ybPrimary)
        }
        .allowsHitTesting(phase >= 7)
    }

    /// Başka bir düğmeyle giriş sürüyor (bu düğme kapalı görünür).
    private func isWaiting(for method: SignInMethod) -> Bool {
        signingIn != nil && signingIn != method
    }

    private func continueWithEmail() {
        guard store.mode == .live else { return onContinue() }
        signInError = nil
        emailSignIn = true
    }

    /// Gerçek veride Apple ya da Google ile giriş; örnek veride doğrudan devam. İptal sessizdir, diğer hatalar
    /// düğmelerin altında kısa bir metinle söylenir.
    private func signIn(_ method: SignInMethod) {
        guard store.mode == .live else { return onContinue() }
        guard signingIn == nil else { return }
        signingIn = method
        signInError = nil
        Task {
            do {
                switch method {
                case .apple: try await AuthService.shared.signInWithApple()
                case .google: try await AuthService.shared.signInWithGoogle()
                }
            } catch APIError.cancelled {
                // Kullanıcı vazgeçti.
            } catch {
                let message = (error as? APIError)?.errorDescription ?? String(localized: .errorAuthSignInFailed)
                signInError = message
                UIAccessibility.post(notification: .announcement, argument: message)
            }
            signingIn = nil
        }
    }

    // MARK: Zaman çizelgesi

    private func play() {
        guard !finished else { return }
        if reduceMotion {
            phase = 8
            return
        }
        schedule(200) { phase = 1 }
        schedule(380) { phase = 2 }
        schedule(560) { phase = 3 }
        schedule(1250) { phase = 4 }
        schedule(2300) { phase = 6 }
        schedule(2460) { phase = 7 }
        schedule(2660) { phase = 8; finished = true }
        // Tanıtım 6060 ms'de 2. sayfaya, sonra her 3,4 sn'de bir kayar; kullanıcı kaydırınca durur.
        var t = 6060
        for i in 1..<(slides.count * 4) {
            let target = i % slides.count
            schedule(t) {
                guard !userSwiped else { return }
                withAnimation(.timingCurve(0.32, 0.72, 0, 1, duration: 0.56)) { slide = target }
            }
            t += 3400
        }
    }

    private func schedule(_ ms: Int, _ action: @escaping @MainActor () -> Void) {
        let task = Task { @MainActor in
            try? await Task.sleep(for: .milliseconds(ms))
            guard !Task.isCancelled else { return }
            action()
        }
        timers.append(task)
    }

    /// Ekrana dokunmak animasyonu son kareye atlatır.
    private func skipToEnd() {
        guard phase < 8 else { return }
        withAnimation(.easeOut(duration: 0.2)) { phase = 8 }
        finished = true
    }
}

// MARK: - Logo (işaret + yazı)

/// Açılış logosu, zaman çizelgesinin fazına göre: 1–3 katmanlar düşüp istiflenir, 4 işaret logoya dönüşür,
/// 6 logo karşılama ekranındaki yerine (sol üst) kayar. İlk açılış (`LaunchView`) ve oturumu açık açılış
/// (`LaunchSplashView`) aynı animasyonu bu görünümle oynatır.
struct LaunchLockup: View {
    let phase: Int
    let size: CGSize

    @Environment(\.accessibilityReduceMotion) private var reduceMotion

    var body: some View {
        // Kilitli logo 252 × 64, ekranın ortasında. Son yer: sol üst, 112 pt genişlik (%44).
        let lockupW: CGFloat = 252.13, lockupH: CGFloat = 64
        let centerStart = CGPoint(x: size.width / 2, y: size.height / 2)
        let finalScale: CGFloat = 112 / lockupW
        let centerEnd = CGPoint(x: YBSpace.s4 + 112 / 2, y: 28 + (lockupH * finalScale) / 2)
        let moved = phase >= 6
        let formed = phase >= 4

        ZStack(alignment: .topLeading) {
            // İşaret: üç katman ayrı çizilir.
            ZStack {
                layer("markBottom", on: phase >= 1)
                layer("markMiddle", on: phase >= 2)
                layer("markTop", on: phase >= 3)
            }
            .frame(width: 64, height: 64)
            .scaleEffect(formed ? 1 : 1.5)
            .offset(x: formed ? 0 : 94)
            .animation(reduceMotion ? nil : .spring(response: 0.5, dampingFraction: 0.82), value: formed)

            Image("wordmark")
                .resizable()
                .renderingMode(.template)
                .foregroundStyle(.ybPrimary)
                .frame(width: 172.37, height: 54.6)
                .offset(x: 79.76 + (formed ? 0 : 24), y: 4.7)
                .animation(reduceMotion ? nil : .spring(response: 0.5, dampingFraction: 0.82), value: formed)
                .opacity(formed ? 1 : 0)
                .animation(reduceMotion ? nil : .easeOut(duration: 0.36).delay(0.14), value: formed)
        }
        .frame(width: lockupW, height: lockupH, alignment: .topLeading)
        .scaleEffect(moved ? finalScale : 1)
        .position(moved ? centerEnd : centerStart)
        .animation(reduceMotion ? nil : .spring(response: 0.5, dampingFraction: 0.9), value: moved)
        .accessibilityElement()
        .accessibilityLabel(.appBrandName)
    }

    private func layer(_ name: String, on: Bool) -> some View {
        Image(name)
            .resizable()
            .renderingMode(.template)
            .foregroundStyle(.ybPrimary)
            .frame(width: 64, height: 64)
            .offset(y: on ? 0 : -18)
            .opacity(on ? 1 : 0)
            .animation(reduceMotion ? nil : .spring(response: 0.45, dampingFraction: 0.7), value: on)
    }
}

// MARK: - Tanıtım sayfaları

struct IntroSlide {
    let title: LocalizedStringResource
    let body: LocalizedStringResource
    let kind: Int

    static let all: [IntroSlide] = [
        IntroSlide(title: .launchIntroChatTitle, body: .launchIntroChatBody, kind: 0),
        IntroSlide(title: .launchIntroBudgetTitle, body: .launchIntroBudgetBody, kind: 1),
        IntroSlide(title: .launchIntroDebtTitle, body: .launchIntroDebtBody, kind: 2),
    ]
}

private struct IntroSlideView: View {
    let slide: IntroSlide

    var body: some View {
        VStack(spacing: 22) {
            illustration
                .frame(width: 326 - 2 * YBSpace.s4, height: 176 - 2 * YBSpace.s4)
                .ybCard(padding: YBSpace.s4)
                .frame(width: 326)
                .accessibilityHidden(true)
            VStack(spacing: YBSpace.s2) {
                Text(slide.title).font(.ybTitle1).foregroundStyle(.ybText).multilineTextAlignment(.center)
                Text(slide.body).font(.body).foregroundStyle(.ybTextSecondary).multilineTextAlignment(.center)
            }
            .padding(.horizontal, YBSpace.s8)
            Spacer(minLength: 0)
        }
    }

    @ViewBuilder
    private var illustration: some View {
        switch slide.kind {
        case 0:
            VStack(spacing: 10) {
                HStack {
                    Spacer()
                    Text(.launchIntroChatSampleMessage)
                        .font(.body)
                        .foregroundStyle(.ybOnPrimary)
                        .padding(.horizontal, 14).padding(.vertical, 10)
                        .background(.ybPrimary, in: UnevenRoundedRectangle(topLeadingRadius: 20, bottomLeadingRadius: 20, bottomTrailingRadius: 6, topTrailingRadius: 20))
                }
                HStack(spacing: 10) {
                    YBCategoryBadge(category: .food)
                    Text(.launchIntroChatSampleTitle).font(.headline).foregroundStyle(.ybText)
                    Spacer()
                    // Örnek mesajdaki tutar (dilin örneği: tr 85, en 5), cihazın para birimiyle.
                    Text(Fmt.money(-(Decimal(string: String(localized: .launchIntroChatSampleAmount)) ?? 5)))
                        .ybAmountSmall().foregroundStyle(.ybText)
                }
                .ybInset(padding: 10)
                HStack {
                    Spacer()
                    YBBadge(text: .commonSaved, systemImage: "checkmark.circle.fill", tone: .positive)
                }
            }
        case 1:
            VStack(spacing: 14) {
                HStack(spacing: 14) {
                    YBRing(value: 0.85, state: .warning)
                    VStack(alignment: .leading, spacing: 2) {
                        Text(.launchIntroBudgetSampleName).font(.headline).foregroundStyle(.ybText)
                        Text(verbatim: budgetSampleAmounts).ybAmountSmall().foregroundStyle(.ybText)
                    }
                    Spacer()
                }
                VStack(spacing: 6) {
                    HStack {
                        Text(.launchIntroBudgetSampleGoal).font(.footnote).foregroundStyle(.ybText)
                        Spacer()
                        Text(.launchIntroBudgetSamplePercent).font(.footnote.weight(.semibold)).foregroundStyle(.ybText)
                    }
                    YBProgressBar(value: 0.42, state: .done)
                }
            }
        default:
            VStack(spacing: 12) {
                payoffBar(.launchIntroDebtSampleCard1, 0.14)
                payoffBar(.launchIntroDebtSampleCard2, 0.38)
                payoffBar(.launchIntroDebtSampleLoan, 0.92)
                Text(.launchIntroDebtSampleDebtFree).font(.footnote).foregroundStyle(.ybTextSecondary)
            }
        }
    }

    /// Örnek bütçe "harcanan / sınır", cihazın para biriminde (halkayla aynı %85): "31.860 / 37.500 ₺" (TRY; Türkçede
    /// simge bir kez), "$3,400 / $4,000" (en-US), "3 400 $ / 4 000 $" (fr-CA).
    private var budgetSampleAmounts: String {
        let (spent, limit): (Decimal, Decimal) = Fmt.defaultCurrency == "TRY" ? (31_860, 37_500) : (3_400, 4_000)
        let first = L10n.isTurkish ? Fmt.number(spent, fraction: 0) : Fmt.money(spent, decimals: false)
        return first + " / " + Fmt.money(limit, decimals: false)
    }

    private func payoffBar(_ label: LocalizedStringResource, _ fraction: CGFloat) -> some View {
        HStack(spacing: 10) {
            Text(label).font(.caption).foregroundStyle(.ybTextSecondary).lineLimit(1).minimumScaleFactor(0.8)
                .frame(width: 60, alignment: .trailing)
            GeometryReader { geo in
                ZStack(alignment: .leading) {
                    Capsule().fill(.ybSurface2).frame(height: 12)
                    Capsule().fill(.ybPrimary).frame(width: geo.size.width * fraction, height: 12)
                    Circle().fill(.ybPositive).frame(width: 14, height: 14).offset(x: geo.size.width * fraction - 7)
                }
                .frame(maxHeight: .infinity)
            }
            .frame(height: 14)
        }
    }
}

#Preview {
    LaunchView(onContinue: {}).environment(AppStore(mode: .demo))
}
