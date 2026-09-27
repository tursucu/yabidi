import SwiftUI

/// Kurulum (4 adım): `YbOnbGoals` → `YbOnbAccounts` → `YbOnbBudget` → `YbOnbNotify`. Gerçek veride sunucuda ad yoksa
/// (Apple'ın ikinci yetkilendirmesi, e-postayla giriş) önce `YbOnbName` adı sorar (5 adım; Google ve Apple'ın ilk girişinde
/// ad sunucudan gelir, sorulmaz).
/// Her adımda geri düğmesi, parçalı ilerleme çubuğu ve "Atla" (sonraki adıma geçer) vardır; adımlar yana kayarak
/// geçer (Hareketi Azalt açıkken 200 ms çapraz geçiş). "Elle ekle" hesap formunu bu akışın kendi yığınına push eder.
struct OnboardingFlow: View {
    var onFinish: () -> Void
    /// İlk adımda geri. Verilmezse (örnek veri) oturum durumu açılışa döner; gerçek veride çıkış yapılır.
    var onExit: (() -> Void)? = nil

    @Environment(AppStore.self) private var store
    @Environment(Router.self) private var router
    /// Kişinin profili (gerçek veride `FinanceSync` kurulumdan önce yükler; önizlemelerde yok).
    @Environment(ProfileService.self) private var profile: ProfileService?
    @Environment(\.accessibilityReduceMotion) private var reduceMotion
    @AppStorage("yb.session") private var sessionRaw = "onboarding"

    /// Görünen adım; nil ise akışın ilk adımı.
    @State private var current: OnbStep?
    /// Ad adımı var mı; akış açılınca sabitlenir (ad kaydedilince adım kaybolmasın).
    @State private var asksName: Bool?
    @State private var path: [OnbRoute] = []
    @State private var seeded = false
    // Ad adımı (yalnızca sunucuda ad yoksa).
    @State private var givenName = ""
    @State private var familyName = ""
    @State private var nameError: String?
    // Adımların seçimleri (geri dönünce korunur).
    @State private var goals: Set<Int> = [0, 1, 3]
    @State private var accounts: [OnbAccountItem] = []
    @State private var budget = 0
    /// Adımın seçimi sunucuya yazılıyor (hesaplar ya da bütçe); düğmede bekleme göstergesi.
    @State private var committing = false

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
                    AddAccountView { form in
                        accounts.append(OnbAccountItem(account: Account(draft: form), source: .manual, form: form))
                    }
                }
            }
        }
        .tint(.ybPrimary)
        .onAppear(perform: seed)
    }

    // MARK: Üst çubuk

    /// Akışın adımları: ad yoksa önce ad.
    private var steps: [OnbStep] {
        let withName = asksName ?? (store.mode == .live && profile?.needsName == true)
        return withName ? OnbStep.allCases : OnbStep.allCases.filter { $0 != .name }
    }

    private var step: OnbStep { current ?? steps[0] }
    private var index: Int { steps.firstIndex(of: step) ?? 0 }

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
            .accessibilityLabel(.onboardingBackA11y)

            OnbProgressBar(current: index + 1, total: steps.count)

            Button(.commonSkip, action: skip)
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
                    ForEach(steps) { s in
                        page(s)
                            .frame(width: geo.size.width, height: geo.size.height)
                            .accessibilityHidden(s != step)
                            .allowsHitTesting(s == step)
                    }
                }
                .offset(x: -CGFloat(index) * geo.size.width)
            }
        }
    }

    @ViewBuilder
    private func page(_ s: OnbStep) -> some View {
        switch s {
        case .name:
            OnbNameStep(given: $givenName, family: $familyName, busy: committing, error: nameError,
                        onContinue: { commit(saveName) })
        case .goals:
            OnbGoalsStep(selection: $goals, onContinue: next)
        case .accounts:
            OnbAccountsStep(items: $accounts,
                            busy: committing,
                            onAddManually: { path.append(.addAccount) },
                            onContinue: { commit(commitAccounts) })
        case .budget:
            OnbBudgetStep(amount: $budget, busy: committing, onContinue: {
                let total = budget
                commit { await applyBudget(total) }
            })
        case .notify:
            OnbNotifyStep(onFinish: onFinish)
        }
    }

    // MARK: Gezinme

    private func go(to target: OnbStep) {
        acctHideKeyboard()
        withAnimation(reduceMotion ? .easeInOut(duration: 0.2) : .smooth(duration: 0.4)) { current = target }
        Task {
            try? await Task.sleep(for: .milliseconds(450))
            UIAccessibility.post(notification: .screenChanged, argument: nil)
        }
    }

    private func next() {
        if index + 1 < steps.count { go(to: steps[index + 1]) } else { onFinish() }
    }

    /// "Atla": adımın seçimini uygulamadan sonrakine geçer (elle eklenen hesaplar korunur); son adımda bitirir.
    private func skip() {
        guard !committing else { return }
        if step == .accounts {
            commit(commitAccounts)
        } else {
            next()
        }
    }

    /// Adımın seçimini sunucuya yazar, başarılıysa sonraki adıma geçer. Sunucu reddi ve bağlantı sorunları
    /// `FinanceSync` tarafından bildirilir; kullanıcı aynı adımda kalır. Örnek veride kayıt yoktur, akış ilerler.
    private func commit(_ work: @escaping () async -> Bool) {
        guard !committing else { return }
        guard store.mode == .live else {
            next()
            return
        }
        committing = true
        Task {
            let done = await work()
            committing = false
            if done { next() }
        }
    }

    /// İlk adımda geri: karşılama ekranına (oturum kapanır, açılış yeniden oynar).
    private func back() {
        if index > 0 {
            go(to: steps[index - 1])
        } else if let onExit {
            onExit()
        } else {
            withAnimation(.smooth(duration: 0.35)) { sessionRaw = "signedOut" }
        }
    }

    // MARK: Veri

    /// "Eklenenler" listesinin başlangıcı: belgeden bulunmuş gibi ilk banka hesabı, kart ve nakit (yalnızca örnek
    /// veride; gerçek veride kurulum boş hesapla başlar). Bütçe adımının başlangıcı sunucunun önerisidir.
    private func seed() {
        guard !seeded else { return }
        seeded = true
        asksName = store.mode == .live && profile?.needsName == true
        budget = NSDecimalNumber(decimal: store.budgetStart.suggestedTotal).intValue
        let picks: [(AccountKind, OnbAccountItem.Source)] = [(.bank, .document), (.creditCard, .statement), (.cash, .manual)]
        accounts = picks.compactMap { kind, source in
            store.activeAccounts.first { $0.kind == kind }.map { OnbAccountItem(account: $0, source: source) }
        }
        #if DEBUG
        // Ekran görüntüleri için adım: `-ybOnboardingStep budget` (name, goals, accounts, budget, notify).
        if let raw = UserDefaults.standard.string(forKey: "ybOnboardingStep"),
           let start = OnbStep.allCases.first(where: { "\($0)" == raw }) {
            if start == .name { asksName = true }
            current = start
        }
        #endif
    }

    /// Ad sunucuya yazılır (`updateMyName`); selamlama adı sunucuda bu adı izler ve sonraki işlemlerin görünümüyle gelir.
    /// Hata adımın altında yazılır (kurulumda bant yok); kullanıcı yeniden dener ya da "Atla"yla geçer.
    private func saveName() async -> Bool {
        guard let profile else { return true }
        nameError = nil
        do {
            try await profile.updateName(given: givenName, family: familyName)
            return true
        } catch let error as FinanceOperationError {
            nameError = error.message
        } catch {
            nameError = String(localized: .onboardingNameSaveFailed)
        }
        return false
    }

    /// Elle eklenen ve işaretli hesaplar sunucuya eklenir; işareti kaldırılanlar silinir (henüz hareketleri yoktur).
    /// Belgeden bulunanlar örnek veride zaten kayıtlı; işaretleri yalnızca sayımı etkiler.
    private func commitAccounts() async -> Bool {
        let store = store
        for item in accounts {
            guard let form = item.form else { continue }
            let stored = store.account(item.id) != nil
            if item.isOn && !stored {
                guard await router.perform({ try await store.perform(.addAccount(form)) }) else { return false }
            } else if !item.isOn && stored {
                guard await router.perform({ try await store.perform(.deleteAccount(item.id)) }) else { return false }
            }
        }
        return true
    }

    /// Hiç bütçe yoksa toplam kategorilere bölünür; varsa yeni toplama göre yeniden dağıtılır (kira gibi sabitler
    /// korunur). İkisini de sunucu yapar.
    private func applyBudget(_ total: Int) async -> Bool {
        let target = Decimal(total)
        let store = store
        guard target > 0 else { return true }
        if store.budgets.isEmpty {
            return await router.perform { try await store.perform(.createDefaultBudgets(total: target)) }
        }
        guard target != store.budgetLimitTotal else { return true }
        return await router.perform { try await store.perform(.rescaleBudgets(total: target)) }
    }
}

// MARK: - Türler

/// Kurulum adımları; `name` yalnızca sunucuda ad yoksa (bkz. `OnboardingFlow.steps`).
private enum OnbStep: Int, CaseIterable, Identifiable {
    case name, goals, accounts, budget, notify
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

    /// Listede görünen hâl: kayıtlı hesap ya da elle eklenenin yazılanları.
    var account: Account
    var source: Source
    var isOn = true
    /// Kurulumda elle eklendi: "Devam"da sunucuya gönderilecek form.
    var form: AccountForm? = nil
    var id: UUID { account.id }
}

extension Account {
    /// Kurulumda henüz kaydedilmemiş hesabın listede görünen hâli: yalnızca kullanıcının yazdıkları (ad, tür, kurum,
    /// bakiye, para birimi). Türetilen değerleri kayıttan sonra sunucu hesaplar.
    init(draft form: AccountForm) {
        self.init(id: form.id, name: form.name, institution: form.institution ?? "", kind: form.kind, balance: form.balance)
        currency = form.currency ?? Fmt.defaultCurrency
        note = form.note
    }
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
        .accessibilityLabel(.onboardingProgressA11yLabel)
        .accessibilityValue(.onboardingProgressA11yValue(current: current, total: total))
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
        .environment(AppStore(mode: .demo))
        .environment(Router())
}
