import SwiftUI
import UIKit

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
    static func money(_ value: Decimal, in store: AppStore, sign: SignDisplay = .auto) -> String {
        store.money(value, sign: sign, decimals: hasFraction(value))
    }

    /// "4.210 / 6.000 ₺"
    static func pair(_ part: Decimal, _ whole: Decimal, hidden: Bool) -> String {
        guard !hidden else { return Fmt.hidden + " / " + Fmt.hidden }
        return number(part) + " / " + Fmt.money(whole, decimals: hasFraction(whole))
    }

    /// Aylık faiz: "%4,25", "%3"
    static func rate(_ percent: Decimal) -> String {
        "%" + Fmt.number(percent, fraction: hasFraction(percent) ? 2 : 0)
    }

    /// Tutar alanına yazılacak metin: "150.000" ya da "1.250,50".
    static func inputString(_ value: Decimal) -> String { number(value) }

    /// "1.250,50", "1250,5", "1250.50", "150.000" gibi girişleri çözer.
    static func parseAmount(_ raw: String) -> Decimal? {
        var s = raw.replacingOccurrences(of: "₺", with: "")
            .replacingOccurrences(of: " ", with: "")
            .replacingOccurrences(of: Fmt.nbsp, with: "")
        guard !s.isEmpty else { return nil }
        if s.contains(",") {
            s = s.replacingOccurrences(of: ".", with: "").replacingOccurrences(of: ",", with: ".")
        } else if s.filter({ $0 == "." }).count > 1 {
            s = s.replacingOccurrences(of: ".", with: "")
        } else if let dot = s.lastIndex(of: "."), s.distance(from: dot, to: s.endIndex) == 4 {
            s.remove(at: dot) // "1.250" → binlik ayırıcı
        }
        guard s.allSatisfy({ $0.isASCII && ($0.isNumber || $0 == ".") }),
              let value = Decimal(string: s, locale: Locale(identifier: "en_US_POSIX")) else { return nil }
        return value.rounded(2)
    }

    /// Adımın katına yukarı yuvarlar (3.240 → 3.500).
    static func roundUp(_ value: Decimal, step: Decimal) -> Decimal {
        guard step > 0 else { return value }
        var quotient = value / step
        var result = Decimal()
        NSDecimalRound(&result, &quotient, 0, .up)
        return result * step
    }

    /// Ayın kesim günü ("Kesim 30 Eyl"); gün ayın son gününü aşarsa son güne çekilir.
    static func statementDate(day: Int, in month: Date) -> Date {
        let cal = AppClock.calendar
        let start = AppClock.startOfMonth(month)
        let days = cal.range(of: .day, in: .month, for: start)?.count ?? 28
        var comps = cal.dateComponents([.year, .month], from: start)
        comps.day = min(max(day, 1), days)
        comps.hour = 12
        return cal.date(from: comps) ?? start
    }

    // MARK: Türkçe ekler (ünlü uyumu ve ünsüz benzeşmesi)

    private static let frontVowels: Set<Character> = ["e", "i", "ö", "ü"]
    private static let backVowels: Set<Character> = ["a", "ı", "o", "u"]
    private static let voiceless: Set<Character> = ["ç", "f", "h", "k", "p", "s", "ş", "t"]

    private static func lastToken(_ text: String) -> String {
        let trimmed = text.trimmingCharacters(in: .whitespaces)
        return trimmed.split(separator: " ").last.map(String.init) ?? trimmed
    }

    private static func isNumeric(_ token: String) -> Bool {
        !token.isEmpty && token.allSatisfy { $0.isNumber || $0 == "." }
    }

    /// Sayının okunuşundaki son kelime (2027 → "yedi", 30 → "otuz").
    private static func numberWord(_ n: Int) -> String {
        let ones = ["", "bir", "iki", "üç", "dört", "beş", "altı", "yedi", "sekiz", "dokuz"]
        let tens = ["", "on", "yirmi", "otuz", "kırk", "elli", "altmış", "yetmiş", "seksen", "doksan"]
        let n = abs(n)
        if n == 0 { return "sıfır" }
        if n % 10 != 0 { return ones[n % 10] }
        if n % 100 != 0 { return tens[(n / 10) % 10] }
        if n % 1000 != 0 { return "yüz" }
        if n % 1_000_000 != 0 { return "bin" }
        return "milyon"
    }

    /// Ekin bağlanacağı kelimenin okunuşu (küçük harf).
    private static func spokenTail(_ text: String) -> String {
        let token = lastToken(text)
        if isNumeric(token), let n = Int(token.filter(\.isNumber)) { return numberWord(n) }
        return token.lowercased(with: Fmt.locale)
    }

    private static func lastVowel(_ word: String) -> Character? {
        word.last { frontVowels.contains($0) || backVowels.contains($0) }
    }

    private static func isFront(_ word: String) -> Bool { lastVowel(word).map { frontVowels.contains($0) } ?? false }
    private static func endsWithVowel(_ word: String) -> Bool {
        word.last.map { frontVowels.contains($0) || backVowels.contains($0) } ?? false
    }
    private static func endsVoiceless(_ word: String) -> Bool { word.last.map { voiceless.contains($0) } ?? false }

    /// Bulunma hâli, kesme işaretiyle: "Eki’de", "Kas’ta", "Mayıs 2027’de", "Ağu 2026’da".
    static func locative(_ text: String) -> String {
        let word = spokenTail(text)
        return text + "’" + (endsVoiceless(word) ? "t" : "d") + (isFront(word) ? "e" : "a")
    }

    /// Yönelme hâli (özel ad): "Ablam’a", "Ayşe’ye".
    static func dative(_ name: String) -> String {
        let word = spokenTail(name)
        return name + "’" + (endsWithVowel(word) ? "y" : "") + (isFront(word) ? "e" : "a")
    }

    /// Sayıya iyelik eki: "1’i", "2’si", "30’u".
    static func possessive(_ n: Int) -> String {
        let word = numberWord(n)
        let vowel: String
        switch lastVowel(word) ?? "ü" {
        case "a", "ı": vowel = "ı"
        case "e", "i": vowel = "i"
        case "o", "u": vowel = "u"
        default: vowel = "ü"
        }
        return "\(n)’" + (endsWithVowel(word) ? "s" : "") + vowel
    }

    /// Ayrılma hâli (hesap adı): "Maaş hesabından", "Cüzdandan", "Nakitten".
    static func ablative(_ name: String) -> String {
        let token = lastToken(name)
        let word = spokenTail(name)
        let vowel = isFront(word) ? "e" : "a"
        if isNumeric(token) {
            return name + "’" + (endsVoiceless(word) ? "t" : "d") + vowel + "n"
        }
        let compound = name.split(separator: " ").count > 1 && ["ı", "i", "u", "ü"].contains(word.last ?? " ")
        if compound { return name + "nd" + vowel + "n" }
        return name + (endsVoiceless(word) ? "t" : "d") + vowel + "n"
    }
}

// MARK: - Borç yardımcıları

enum PlanDebtInfo {
    /// Aylık faiz yüzdesi (faizsizse 0).
    static func rate(_ account: Account) -> Decimal { account.monthlyInterestPercent ?? 0 }

    /// Bu ay işleyecek yaklaşık faiz.
    static func monthlyInterest(_ account: Account) -> Decimal {
        (max(account.balance, 0) * rate(account) / 100).rounded(2)
    }

    /// Son ödeme rozeti: "16 gün" (30 gün içindeyse uyarı), "Gecikti", "Kapandı", "Tarih yok".
    static func dueBadge(_ account: Account) -> (text: String, symbol: String, tone: YBBadgeTone) {
        if account.balance <= 0 { return ("Kapandı", "checkmark.circle.fill", .positive) }
        guard let due = account.nextPaymentDate else { return ("Tarih yok", "calendar", .neutral) }
        let days = AppClock.daysBetween(AppClock.today, due)
        if days < 0 { return ("Gecikti", "exclamationmark.circle.fill", .negative) }
        if days == 0 { return ("Bugün", "calendar", .warning) }
        if days == 1 { return ("Yarın", "calendar", .warning) }
        return ("\(days) gün", "calendar", days <= 30 ? .warning : .neutral)
    }

    /// "Kart kapanır", "Kredi kapanır", "Borç kapanır"
    static func closesText(_ account: Account) -> String {
        switch account.kind {
        case .creditCard: "Kart kapanır"
        case .loan: "Kredi kapanır"
        default: "Borç kapanır"
        }
    }

    /// Kutlama metnindeki yer: "Bu karttaki", "Bu kredideki", "Bu kişiye olan"
    static func ownerPhrase(_ account: Account) -> String {
        switch account.kind {
        case .creditCard: "Bu karttaki"
        case .loan: "Bu kredideki"
        case .person: "Bu kişiye olan"
        default: "Bu hesaptaki"
        }
    }
}

// MARK: - Tutar girişi (`yb-amount-input`, `amount-md`)

/// Ortalanmış büyük tutar alanı: `surface-2` kutu, köşe 24, `.decimalPad`. Odak bırakılınca "150.000,00" gibi biçimlenir.
struct PlanAmountField: View {
    @Binding var text: String
    var placeholder = "0,00"
    var error: String?
    var accessibilityTitle = "Tutar"
    /// Göründüğünde klavyeyi aç (ör. "Başka tutar" seçilince).
    var autoFocus = false
    @FocusState private var focused: Bool

    var body: some View {
        VStack(alignment: .leading, spacing: YBSpace.s2) {
            HStack(alignment: .firstTextBaseline, spacing: 6) {
                TextField(placeholder, text: $text)
                    .keyboardType(.decimalPad)
                    .focused($focused)
                    .fixedSize()
                    .ybAmountMedium()
                    .foregroundStyle(.ybText)
                    .accessibilityLabel(accessibilityTitle)
                Text("₺")
                    .ybAmountMedium()
                    .foregroundStyle(text.isEmpty ? Color.ybTextTertiary : Color.ybText)
                    .accessibilityHidden(true)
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
}

// MARK: - Sheet görünümü

extension View {
    /// Planlar sheet'leri: köşe 32, `surface` zemin, klavyede "Bitti".
    func planSheetStyle(detents: Set<PresentationDetent> = [.large]) -> some View {
        self
            .presentationDetents(detents)
            .presentationCornerRadius(YBRadius.sheet)
            .presentationBackground(Color.ybSurface)
            .presentationDragIndicator(.visible)
    }

    /// `.decimalPad` gibi dönüş tuşu olmayan klavyeler için "Bitti".
    func planKeyboardDoneButton() -> some View {
        toolbar {
            ToolbarItemGroup(placement: .keyboard) {
                Spacer()
                Button("Bitti") {
                    UIApplication.shared.sendAction(#selector(UIResponder.resignFirstResponder), to: nil, from: nil, for: nil)
                }
                .fontWeight(.semibold)
            }
        }
    }

    /// Kaydedilmemiş veri varken aşağı çekmeyi kapatır ve "Vazgeç"te onay sorar.
    func planDiscardGuard(isDirty: Bool, isAsking: Binding<Bool>, onDiscard: @escaping () -> Void) -> some View {
        self
            .interactiveDismissDisabled(isDirty)
            .confirmationDialog("Değişiklikler kaydedilmedi", isPresented: isAsking, titleVisibility: .visible) {
                Button("Değişiklikleri at", role: .destructive, action: onDiscard)
                Button("Düzenlemeye devam et", role: .cancel) {}
            } message: {
                Text("Çıkarsan girdiğin bilgiler silinir.")
            }
    }
}

// MARK: - Küçük parçalar

/// İkonlu durum satırı (`yb-footnote` + 12 pt ikon): "Sabit gider, ödendi", "%82 · 540 ₺ kaldı".
struct PlanStatusLine: View {
    let symbol: String
    let text: String
    var color: Color = .ybTextSecondary

    var body: some View {
        HStack(alignment: .firstTextBaseline, spacing: YBSpace.s1) {
            Image(systemName: symbol).font(.system(size: 11, weight: .bold))
            Text(text)
        }
        .font(.footnote)
        .foregroundStyle(color)
    }
}

/// 1 pt ayraç (`yb-divider`).
struct PlanDivider: View {
    var body: some View {
        Rectangle().fill(.ybBorder).frame(height: 1).accessibilityHidden(true)
    }
}
