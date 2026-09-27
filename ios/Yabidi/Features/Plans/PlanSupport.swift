import SwiftUI

// MARK: - Metin yardımcıları (Planlar grubu)

/// Planlar ekranlarının ortak biçim yardımcıları: akıllı kuruş, "a / b ₺" çifti, tutar girişi ve Türkçe ekler.
enum PlanText {
    /// Kuruşu olan tutar mı? (4.210 → hayır, 1.130,40 → evet)
    static func hasFraction(_ value: Decimal) -> Bool { value.rounded(0) != value }

    /// "4.210" ya da "1.130,40" (para birimi yok).
    static func number(_ value: Decimal) -> String {
        Fmt.number(value, fraction: hasFraction(value) ? 2 : 0)
    }

    /// Tam tutarda kuruşsuz, kuruşluda kuruşlu; gizli modda "••••".
    static func money(_ value: Decimal, in store: AppStore, sign: SignDisplay = .auto, currency: String? = nil) -> String {
        store.money(value, currency: currency, sign: sign, decimals: hasFraction(value))
    }

    /// "4.210 / 6.000 ₺" (Türkçe simgeyi bir kez yazar), "$4,210 / $6,000".
    static func pair(_ part: Decimal, _ whole: Decimal, hidden: Bool) -> String {
        guard !hidden else { return Fmt.hidden + " / " + Fmt.hidden }
        let first = L10n.isTurkish ? number(part) : Fmt.money(part, decimals: hasFraction(part))
        return first + " / " + Fmt.money(whole, decimals: hasFraction(whole))
    }

    /// Aylık faiz: "%4,25", "%3" (tr); "4.25%", "3%" (en).
    static func rate(_ percent: Decimal) -> String {
        let fraction = hasFraction(percent) ? 2 : 0
        if L10n.isTurkish { return "%" + Fmt.number(percent, fraction: fraction) }
        return (percent / 100).formatted(.percent.precision(.fractionLength(fraction)).locale(Fmt.locale))
    }

    /// Tutar alanına yazılacak metin: "150.000" ya da "1.250,50".
    static func inputString(_ value: Decimal) -> String { number(value) }

    /// "1.250,50", "1250,5", "1250.50", "150.000" gibi girişleri çözer (kuruşa yuvarlanır).
    static func parseAmount(_ raw: String) -> Decimal? {
        AmountParser.parse(raw).map { $0.rounded(2) }
    }

    // MARK: Türkçe ekler (TurkishSuffix; spec/turkish-suffix.json)
    // Ekler yalnızca arayüz Türkçeyken eklenir; diğer dillerde sözcük olduğu gibi kalır (metin kalıbı dili taşır:
    // tr "%@ kapanır" + "Eki’de", en "paid off in %@" + "Oct").

    /// Bulunma hâli, kesme işaretiyle: "Eki’de", "Kas’ta", "Mayıs 2027’de", "Ağu 2026’da".
    static func locative(_ text: String) -> String { L10n.isTurkish ? TurkishSuffix.locative(text) : text }

    /// Yönelme hâli (özel ad): "Ablam’a", "Ayşe’ye".
    static func dative(_ name: String) -> String { L10n.isTurkish ? TurkishSuffix.dative(name) : name }

    /// Sayıya iyelik eki: "1’i", "2’si", "30’u"; diğer dillerde yalnızca sayı.
    static func possessive(_ n: Int) -> String {
        L10n.isTurkish ? TurkishSuffix.possessive(n) : Fmt.number(Decimal(n), fraction: 0)
    }

    /// Ayrılma hâli (hesap adı): "Maaş hesabından", "Cüzdandan", "Nakitten".
    static func ablative(_ name: String) -> String { L10n.isTurkish ? TurkishSuffix.ablativeNoun(name) : name }
}

// MARK: - Borç yardımcıları

enum PlanDebtInfo {
    /// Aylık faiz yüzdesi (faizsizse 0).
    static func rate(_ account: Account) -> Decimal { account.monthlyInterestPercent ?? 0 }

    /// Son ödeme rozeti: "16 gün" (sunucunun 30 günlük penceresinde uyarı), "Gecikti", "Kapandı", "Tarih yok".
    static func dueBadge(_ account: Account, status: DebtStatus?) -> (text: String, symbol: String, tone: YBBadgeTone) {
        if status?.isClosed ?? (account.balance <= 0) { return (String(localized: .debtsStatusPaidOff), "checkmark.circle.fill", .positive) }
        guard let days = status?.dueDaysLeft else { return (String(localized: .debtsDueBadgeNoDate), "calendar", .neutral) }
        return (DueRule.text(daysLeft: days), DueRule.symbol(daysLeft: days), tone(status?.dueTone))
    }

    /// Sunucunun vade tonu rozet tonuna.
    static func tone(_ due: DueTone?) -> YBBadgeTone {
        switch due {
        case .negative: .negative
        case .warning: .warning
        case .neutral, nil: .neutral
        }
    }

    /// "Kart kapanır", "Kredi kapanır", "Borç kapanır"
    static func closesText(_ account: Account) -> String {
        switch account.kind {
        case .creditCard: String(localized: .paymentOptionFullSubtitleCard)
        case .loan: String(localized: .paymentOptionFullSubtitleLoan)
        default: String(localized: .paymentOptionFullSubtitleOther)
        }
    }

    /// Kutlama metni: "Güzel iş. Bu karttaki 8.742,30 ₺ borcun bitti." ("Nice work. You paid off $8,742.30 on this card.")
    static func paidOffMessage(_ account: Account, clearedAmount: String) -> String {
        switch account.kind {
        case .creditCard: String(localized: .celebrationPaidOffMessageCard(clearedAmount: clearedAmount))
        case .loan: String(localized: .celebrationPaidOffMessageLoan(clearedAmount: clearedAmount))
        case .person: String(localized: .celebrationPaidOffMessagePerson(clearedAmount: clearedAmount))
        default: String(localized: .celebrationPaidOffMessageOtherAccount(clearedAmount: clearedAmount))
        }
    }
}

// MARK: - Tutar girişi (`yb-amount-input`, `amount-md`)

/// Ortalanmış büyük tutar alanı: `surface-2` kutu, köşe 24, `.decimalPad`. Odak bırakılınca "150.000,00" gibi biçimlenir.
struct PlanAmountField: View {
    @Binding var text: String
    var placeholder = Fmt.number(0)
    var error: String?
    var accessibilityTitle = String(localized: .plansAmountFieldAccessibilityLabelDefault)
    /// Göründüğünde klavyeyi aç (ör. "Başka tutar" seçilince).
    var autoFocus = false
    /// Tutarın para birimi (nil: kullanıcının temel para birimi).
    var currency: String? = nil
    @FocusState private var focused: Bool

    private var code: String { currency ?? Fmt.defaultCurrency }

    var body: some View {
        VStack(alignment: .leading, spacing: YBSpace.s2) {
            HStack(alignment: .firstTextBaseline, spacing: 6) {
                if Fmt.symbolLeads(code) { symbol }
                TextField(placeholder, text: $text)
                    .keyboardType(.decimalPad)
                    .focused($focused)
                    .fixedSize()
                    .ybAmountMedium()
                    .foregroundStyle(.ybText)
                    .accessibilityLabel(accessibilityTitle)
                if !Fmt.symbolLeads(code) { symbol }
            }
            .frame(maxWidth: .infinity)
            .padding(14)
            .background(.ybSurface2, in: RoundedRectangle(cornerRadius: YBRadius.xl, style: .continuous))
            .overlay {
                RoundedRectangle(cornerRadius: YBRadius.xl, style: .continuous)
                    .strokeBorder(error != nil ? Color.ybNegative : (focused ? Color.ybPrimary : Color.clear), lineWidth: 2)
            }
            .contentShape(Rectangle())
            .onTapGesture { focused = true }

            if let error {
                Label(error, systemImage: "exclamationmark.circle.fill")
                    .font(.footnote)
                    .foregroundStyle(.ybNegative)
            }
        }
        .task {
            guard autoFocus else { return }
            try? await Task.sleep(for: .milliseconds(250))
            focused = true
        }
        .onChange(of: focused) { _, isFocused in
            if !isFocused, let value = PlanText.parseAmount(text), value > 0 {
                text = Fmt.number(value, fraction: 2)
            }
        }
    }

    /// Para simgesi: "₺" tutarın sonunda, "$" başında (yerel ayara göre).
    private var symbol: some View {
        Text(verbatim: Fmt.symbol(for: code))
            .ybAmountMedium()
            .foregroundStyle(text.isEmpty ? Color.ybTextTertiary : Color.ybText)
            .accessibilityHidden(true)
    }
}
