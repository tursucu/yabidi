import SwiftUI

/// Kurulum (4 adım): `YbOnbGoals` → `YbOnbAccounts` → `YbOnbBudget` → `YbOnbNotify`.
/// Her adımda geri düğmesi, 4 parçalı ilerleme çubuğu ve "Atla" (sonraki adıma geçer) vardır; adımlar yana kayarak
/// geçer (Hareketi Azalt açıkken 200 ms çapraz geçiş). "Elle ekle" hesap formunu bu akışın kendi yığınına push eder.
struct OnboardingFlow: View {
    var onFinish: () -> Void

    @Environment(AppStore.self) private var store
    @Environment(\.accessibilityReduceMotion) private var reduceMotion
    @AppStorage("yb.session") private var sessionRaw = "onboarding"

    @State private var step: OnbStep = .goals
    @State private var path: [OnbRoute] = []
    @State private var seeded = false
    // Adımların seçimleri (geri dönünce korunur).
    @State private var goals: Set<Int> = [0, 1, 3]
    @State private var accounts: [OnbAccountItem] = []
    @State private var budget = 0

    var body: some View {
        NavigationStack(path: $path) {
            VStack(spacing: 0) {
                header
                pages
            }
            .background(Color.ybBg.ignoresSafeArea())
            .toolbar(.hidden, for: .navigationBar)
            .navigationDestination(for: OnbRoute.self) { route in
                switch route {
                case .addAccount:
                    AddAccountView { account in
                        accounts.append(OnbAccountItem(account: account, source: .manual, isNew: true))
                    }
                }
            }
        }
        .tint(.ybPrimary)
        .onAppear(perform: seed)
    }

    // MARK: Üst çubuk

    private var header: some View {
        HStack(spacing: YBSpace.s3) {
            Button(action: back) {
                Image(systemName: "chevron.left")
                    .font(.system(size: 17, weight: .semibold))
                    .foregroundStyle(.ybText)
                    .frame(width: YBSize.touchMin, height: YBSize.touchMin)
                    .contentShape(Circle())
            }
            .buttonStyle(.plain)
            .glassEffect(.regular.interactive(), in: .circle)
            .accessibilityLabel("Geri")

            OnbProgressBar(current: step.rawValue + 1, total: OnbStep.allCases.count)

            Button("Atla", action: skip)
                .buttonStyle(.yb(.text, size: .compact))
        }
        .padding(.horizontal, YBSpace.s4)
        .padding(.top, YBSpace.s1)
    }

    // MARK: Adımlar

    @ViewBuilder
    private var pages: some View {
        if reduceMotion {
            ZStack {
                page(step)
                    .id(step)
                    .transition(.opacity)
            }
            .frame(maxWidth: .infinity, maxHeight: .infinity)
        } else {
            // Yatay sayfalar: ileri giderken sola, geri gelirken sağa kayar; seçimler korunur.
            GeometryReader { geo in
                HStack(spacing: 0) {
                    ForEach(OnbStep.allCases) { s in
                        page(s)
                            .frame(width: geo.size.width, height: geo.size.height)
                            .accessibilityHidden(s != step)
                            .allowsHitTesting(s == step)
                    }
                }
                .offset(x: -CGFloat(step.rawValue) * geo.size.width)
            }
        }
    }

    @ViewBuilder
    private func page(_ s: OnbStep) -> some View {
        switch s {
        case .goals:
            OnbGoalsStep(selection: $goals, onContinue: next)
        case .accounts:
            OnbAccountsStep(items: $accounts,
                            onAddManually: { path.append(.addAccount) },
                            onContinue: {
                                commitAccounts()
                                next()
                            })
        case .budget:
            OnbBudgetStep(amount: $budget, onContinue: {
                applyBudget(budget)
                next()
            })
        case .notify:
            OnbNotifyStep(onFinish: onFinish)
        }
    }

    // MARK: Gezinme

    private func go(to target: OnbStep) {
        acctHideKeyboard()
        withAnimation(reduceMotion ? .easeInOut(duration: 0.2) : .smooth(duration: 0.4)) { step = target }
        Task {
            try? await Task.sleep(for: .milliseconds(450))
            UIAccessibility.post(notification: .screenChanged, argument: nil)
        }
    }

    private func next() {
        if let n = OnbStep(rawValue: step.rawValue + 1) { go(to: n) } else { onFinish() }
    }

    /// "Atla": adımın seçimini uygulamadan sonrakine geçer (elle eklenen hesaplar korunur); son adımda bitirir.
    private func skip() {
        if step == .accounts { commitAccounts() }
        next()
    }

    /// İlk adımda geri: karşılama ekranına (oturum kapanır, açılış yeniden oynar).
    private func back() {
        if let previous = OnbStep(rawValue: step.rawValue - 1) {
            go(to: previous)
        } else {
            withAnimation(.smooth(duration: 0.35)) { sessionRaw = "signedOut" }
        }
    }

    // MARK: Veri

    /// "Eklenenler" listesinin başlangıcı: belgeden bulunmuş gibi ilk banka hesabı, kart ve nakit.
    private func seed() {
        guard !seeded else { return }
        seeded = true
        budget = NSDecimalNumber(decimal: store.budgetLimitTotal.rounded(0)).intValue
        let picks: [(AccountKind, OnbAccountItem.Source)] = [(.bank, .document), (.creditCard, .statement), (.cash, .manual)]
        accounts = picks.compactMap { kind, source in
            store.activeAccounts.first { $0.kind == kind }.map { OnbAccountItem(account: $0, source: source) }
        }
    }

    /// Elle eklenen ve işaretli hesaplar mağazaya eklenir; işareti kaldırılanlar çıkarılır.
    /// (Belgeden bulunanlar örnek veride zaten kayıtlı; işaretleri yalnızca sayımı etkiler.)
    private func commitAccounts() {
        for item in accounts where item.isNew {
            let stored = store.account(item.id) != nil
            if item.isOn && !stored {
                store.addAccount(item.account)
            } else if !item.isOn && stored {
                store.accounts.removeAll { $0.id == item.id }
            }
        }
    }

    /// Toplam değişirse kategori bütçeleri eski paylarına göre yeniden dağıtılır (kira gibi sabitler korunur).
    private func applyBudget(_ total: Int) {
        let target = Decimal(total)
        let current = store.budgetLimitTotal
        guard target > 0, current > 0, target != current else { return }
        let fixedTotal = store.budgets.filter(\.isFixed).reduce(Decimal(0)) { $0 + $1.limit }
        let scaleAll = target <= fixedTotal || fixedTotal >= current
        let scaled = store.budgets.filter { scaleAll || !$0.isFixed }
        let base = scaleAll ? current : current - fixedTotal
        let goal = scaleAll ? target : target - fixedTotal
        guard base > 0 else { return }
        var limits = scaled.map { (category: $0.category, limit: ($0.limit * goal / base / 10).rounded(0) * 10) }
        let remainder = goal - limits.reduce(Decimal(0)) { $0 + $1.limit }
        if let i = limits.indices.max(by: { limits[$0].limit < limits[$1].limit }) {
            limits[i].limit += remainder
        }
        for item in limits {
            store.setBudget(item.category, limit: max(0, item.limit))
        }
    }
}

// MARK: - Türler

private enum OnbStep: Int, CaseIterable, Identifiable {
    case goals, accounts, budget, notify
    var id: Int { rawValue }
}

private enum OnbRoute: Hashable {
    case addAccount
}

/// Kurulumda "Eklenenler" listesindeki hesap.
struct OnbAccountItem: Identifiable, Equatable {
    enum Source: Equatable {
        /// Hesap dökümünden okundu.
        case document
        /// Kart ekstresinden okundu.
        case statement
        /// Elle girildi.
        case manual
    }

    var account: Account
    var source: Source
    var isOn = true
    /// Kurulumda elle eklendi (henüz mağazada değil).
    var isNew = false
    var id: UUID { account.id }
}

// MARK: - Ortak parçalar

/// 4 parçalı ilerleme çubuğu (`app-progress`): 4 pt yükseklik, 4 pt ara; tamamlanan parçalar `primary`.
struct OnbProgressBar: View {
    let current: Int
    let total: Int

    var body: some View {
        HStack(spacing: YBSpace.s1) {
            ForEach(0..<total, id: \.self) { i in
                Capsule()
                    .fill(i < current ? Color.ybPrimary : Color.ybSurface2)
                    .frame(height: 4)
            }
        }
        .frame(maxWidth: .infinity)
        .animation(.smooth(duration: 0.3), value: current)
        .accessibilityElement()
        .accessibilityLabel("Kurulum")
        .accessibilityValue("Adım \(current) / \(total)")
    }
}

/// Adım sayfası: kaydırılabilir içerik (16 pt kenar, 20 pt ara) ve altta sabit eylem alanı.
struct OnbStepPage<Content: View, Dock: View>: View {
    var spacing: CGFloat = YBSpace.s5
    var topPadding: CGFloat = YBSpace.s4
    @ViewBuilder var content: Content
    @ViewBuilder var dock: Dock

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: spacing) { content }
                .frame(maxWidth: .infinity, alignment: .leading)
                .padding(.horizontal, YBSpace.s4)
                .padding(.top, topPadding)
                .padding(.bottom, YBSpace.s6)
        }
        .scrollBounceBehavior(.basedOnSize)
        .scrollDismissesKeyboard(.interactively)
        .safeAreaBar(edge: .bottom) {
            VStack(spacing: 6) { dock }
                .padding(.horizontal, YBSpace.s4)
                .padding(.vertical, YBSpace.s2)
        }
    }
}

/// Adım başlığı (`title-1`) ve açıklaması (`body`, ikincil).
struct OnbTitleBlock: View {
    let title: Text
    let message: Text

    var body: some View {
        VStack(alignment: .leading, spacing: YBSpace.s2) {
            title
                .font(.ybTitle1)
                .foregroundStyle(.ybText)
                .accessibilityAddTraits(.isHeader)
            message
                .font(.body)
                .foregroundStyle(.ybTextSecondary)
        }
        .frame(maxWidth: .infinity, alignment: .leading)
    }
}

/// Seçim kartı (`app-choice`): `surface` + 1 pt çizgi; seçiliyken `primary-soft` + 2 pt `primary`.
struct OnbChoiceBackground: ViewModifier {
    let isSelected: Bool

    func body(content: Content) -> some View {
        content
            .background(isSelected ? Color.ybPrimarySoft : Color.ybSurface,
                        in: RoundedRectangle(cornerRadius: YBRadius.lg, style: .continuous))
            .overlay {
                RoundedRectangle(cornerRadius: YBRadius.lg, style: .continuous)
                    .strokeBorder(isSelected ? Color.ybPrimary : Color.ybBorder, lineWidth: isSelected ? 2 : 1)
            }
            .contentShape(RoundedRectangle(cornerRadius: YBRadius.lg, style: .continuous))
    }
}

/// Seçim kartlarının basılı hâli: hafif küçülme (Hareketi Azalt açıkken yalnızca opaklık).
struct OnbPressStyle: ButtonStyle {
    @Environment(\.accessibilityReduceMotion) private var reduceMotion

    func makeBody(configuration: Configuration) -> some View {
        configuration.label
            .scaleEffect(configuration.isPressed && !reduceMotion ? 0.98 : 1)
            .opacity(configuration.isPressed ? 0.88 : 1)
            .animation(.easeOut(duration: 0.12), value: configuration.isPressed)
    }
}

#Preview {
    OnboardingFlow(onFinish: {})
        .environment(AppStore())
        .environment(Router())
}
