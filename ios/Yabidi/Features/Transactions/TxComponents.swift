import SwiftUI

// Hareketler grubunun ortak yardımcıları. Grup dışına açık her şey `Tx` önekini taşır.

// MARK: - Gezinme

extension Router {
    /// Seçili sekmenin yığınına push eder. Hareket detayı hangi sekmede açıldıysa (Özet, Hesaplar…) orada kalır.
    func txPush(_ route: Route) {
        switch tab {
        case .home: homePath.append(route)
        case .transactions: transactionsPath.append(route)
        case .assistant: assistantPath.append(route)
        case .plans: plansPath.append(route)
        case .accounts: accountsPath.append(route)
        }
    }
}

/// Arama ekranını bir sorguyla açmak için tek seferlik tohum ("Mahalle Market’teki diğer hareketler").
enum TxSearchSeed {
    static var pending: String?

    static func take() -> String? {
        defer { pending = nil }
        return pending
    }
}

// MARK: - Gruplu kart satırları (native `List` içinde `yb-list` görünümü)

/// Satırın bölüm kartı içindeki yeri; köşe yuvarlaması ve çerçeve buna göre çizilir.
enum TxRowPosition {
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

/// `listRowBackground` için: `surface` dolgu, 1 pt `border` çerçeve parçası ve 60 pt girintili ayraç. Kenarlarda 16 pt boşluk bırakır.
struct TxCardRowBackground: View {
    var position: TxRowPosition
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
                Rectangle().fill(Color.ybBorder).frame(height: 1).padding(.leading, separatorInset)
            }
        }
        .clipped()
        .padding(.horizontal, horizontalInset)
    }
}

/// `surface-2` zeminli gruplu liste (sheet içi formlar, `yb-list is-inset-0`). Satırlar arasına ayraç koyar.
struct TxInsetList<Content: View>: View {
    var separatorInset: CGFloat = YBSpace.s4
    var fill: Color = .ybSurface2
    @ViewBuilder var content: Content

    var body: some View {
        VStack(spacing: 0) {
            Group(subviews: content) { subviews in
                ForEach(Array(subviews.enumerated()), id: \.element.id) { index, subview in
                    if index > 0 {
                        Rectangle().fill(Color.ybBorder).frame(height: 1).padding(.leading, separatorInset)
                    }
                    subview
                }
            }
        }
        .background(fill, in: RoundedRectangle(cornerRadius: YBRadius.lg, style: .continuous))
        .clipShape(RoundedRectangle(cornerRadius: YBRadius.lg, style: .continuous))
    }
}

/// Dokunulabilir kart (`yb-card` + basılı `surface-pressed`).
struct TxCardButtonStyle: ButtonStyle {
    func makeBody(configuration: Configuration) -> some View {
        configuration.label
            .padding(YBSpace.s4)
            .frame(maxWidth: .infinity, alignment: .leading)
            .background(configuration.isPressed ? Color.ybSurfacePressed : Color.ybSurface,
                        in: RoundedRectangle(cornerRadius: YBRadius.lg, style: .continuous))
            .overlay {
                RoundedRectangle(cornerRadius: YBRadius.lg, style: .continuous).strokeBorder(Color.ybBorder, lineWidth: 1)
            }
            .contentShape(RoundedRectangle(cornerRadius: YBRadius.lg, style: .continuous))
    }
}

// MARK: - Çip görünümü (Menu etiketi ve özel çipler için)

/// `yb-chip` görünümü; `YBChip` bir buton olduğundan `Menu` etiketi ya da özel çip içinde bu kullanılır.
struct TxChipLabel: View {
    let title: String
    var systemImage: String?
    var trailingSymbol: String?
    var isSelected = false
    /// Kategori çipinde baştaki 22 pt mini rozet.
    var category: Category?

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
            Text(title)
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

/// Satır sonuna sığmayan öğeleri alta kaydıran basit akış yerleşimi (çipler, rozetler).
struct TxFlowLayout: Layout {
    var spacing: CGFloat = YBSpace.s2
    var lineSpacing: CGFloat = YBSpace.s2
    var centered = false

    func sizeThatFits(proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) -> CGSize {
        let lines = arrange(subviews, maxWidth: proposal.width ?? .infinity)
        let width = lines.map(\.width).max() ?? 0
        let height = lines.reduce(0) { $0 + $1.height } + lineSpacing * CGFloat(max(0, lines.count - 1))
        return CGSize(width: proposal.width ?? width, height: height)
    }

    func placeSubviews(in bounds: CGRect, proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) {
        let lines = arrange(subviews, maxWidth: bounds.width)
        var y = bounds.minY
        for line in lines {
            var x = bounds.minX + (centered ? (bounds.width - line.width) / 2 : 0)
            for item in line.items {
                subviews[item.index].place(at: CGPoint(x: x, y: y + (line.height - item.size.height) / 2),
                                           proposal: ProposedViewSize(item.size))
                x += item.size.width + spacing
            }
            y += line.height + lineSpacing
        }
    }

    private struct Line {
        var items: [(index: Int, size: CGSize)] = []
        var width: CGFloat = 0
        var height: CGFloat = 0
    }

    private func arrange(_ subviews: Subviews, maxWidth: CGFloat) -> [Line] {
        var lines: [Line] = []
        var current = Line()
        for index in subviews.indices {
            var size = subviews[index].sizeThatFits(.unspecified)
            if size.width > maxWidth { size = subviews[index].sizeThatFits(ProposedViewSize(width: maxWidth, height: nil)) }
            let needed = current.items.isEmpty ? size.width : current.width + spacing + size.width
            if !current.items.isEmpty && needed > maxWidth {
                lines.append(current)
                current = Line()
            }
            current.width = current.items.isEmpty ? size.width : current.width + spacing + size.width
            current.height = max(current.height, size.height)
            current.items.append((index, size))
        }
        if !current.items.isEmpty { lines.append(current) }
        return lines
    }
}

// MARK: - Hareket rozeti

/// Hareketin önündeki rozet: gider kategori rozeti, gelir `positive` ok, transfer nötr ok.
struct TxTransactionBadge: View {
    let transaction: Transaction
    var large = false

    var body: some View {
        switch transaction.kind {
        case .income:
            IconBadge(systemImage: "arrow.down.left", fg: .ybPositive, bg: .ybPositiveSoft, large: large)
                .accessibilityLabel("Gelir")
        case .transfer:
            IconBadge(systemImage: "arrow.right", large: large)
                .accessibilityLabel("Transfer")
        case .expense:
            CategoryBadge(category: transaction.category, large: large)
        }
    }
}

// MARK: - Tutar girişi

/// Türkçe tutar girişi: "1.250,50" gibi yazılır, `Decimal`'a çevrilir.
enum TxAmountFormat {
    /// Yazılan metni Türkçe gruplamaya çevirir (binlik ".", ondalık ","; en fazla 2 kuruş hanesi).
    /// Nokta ondalık tuşu olan klavyede sona yazılan "." virgül sayılır.
    static func normalize(_ new: String, previous: String) -> String {
        var s = new
        if s.count == previous.count + 1, s.hasSuffix("."), s.hasPrefix(previous), !previous.contains(",") {
            s = String(s.dropLast()) + ","
        }
        s = s.filter { $0.isASCII && ($0.isNumber || $0 == "," || $0 == ".") }
        var intPart: String
        var fracPart: String?
        if let comma = s.firstIndex(of: ",") {
            intPart = String(s[..<comma]).replacingOccurrences(of: ".", with: "")
            fracPart = String(String(s[s.index(after: comma)...]).filter(\.isNumber).prefix(2))
        } else {
            intPart = s.replacingOccurrences(of: ".", with: "")
        }
        while intPart.count > 1 && intPart.hasPrefix("0") { intPart.removeFirst() }
        if intPart.isEmpty && fracPart != nil { intPart = "0" }
        intPart = String(intPart.prefix(9))
        let grouped = group(intPart)
        if let fracPart { return grouped + "," + fracPart }
        return grouped
    }

    /// "1.250,50" → 1250.50
    static func parse(_ text: String) -> Decimal? {
        let plain = text.replacingOccurrences(of: ".", with: "").replacingOccurrences(of: ",", with: ".")
        guard !plain.isEmpty, plain != "." else { return nil }
        return Decimal(string: plain, locale: Locale(identifier: "en_US_POSIX"))
    }

    /// Kayıtlı tutarın düzenleme metni ("642,50").
    static func text(for value: Decimal) -> String { Fmt.number(value) }

    private static func group(_ digits: String) -> String {
        guard digits.count > 3 else { return digits }
        var out = ""
        for (i, c) in digits.enumerated() {
            if i > 0 && (digits.count - i) % 3 == 0 { out.append(".") }
            out.append(c)
        }
        return out
    }
}

/// Döviz hareketleri için sabit (mock) kur: 26 Eyl kuru.
enum TxFX {
    static let currencies = ["TRY", "USD", "EUR"]

    static func rate(_ currency: String) -> Decimal? {
        switch currency {
        case "USD": Decimal(4620) / 100
        case "EUR": Decimal(5010) / 100
        default: nil
        }
    }

    static func approxTRY(_ amount: Decimal, currency: String) -> Decimal? {
        rate(currency).map { (amount * $0).rounded(2) }
    }

    /// "26 Eyl kuru"
    static var rateDateText: String { Fmt.dayMonth(AppClock.today) + " kuru" }

    static func name(_ currency: String) -> String {
        switch currency {
        case "USD": "ABD doları"
        case "EUR": "Euro"
        default: "Türk lirası"
        }
    }
}

// MARK: - Tekrarlayan bağlantısı

/// Hareketlerle `store.recurring` kayıtlarını eşler: "Elektrik faturası" ↔ "Elektrik", "Kira" ↔ "Kira".
enum TxRecurring {
    static func key(_ s: String) -> String {
        s.lowercased(with: Fmt.locale).trimmingCharacters(in: .whitespacesAndNewlines)
    }

    static func matches(_ r: RecurringPayment, _ tx: Transaction) -> Bool {
        guard tx.kind != .transfer, (tx.kind == .income) == r.isIncome else { return false }
        if !r.isIncome && tx.category != r.category { return false }
        let a = key(r.title), b = key(tx.title)
        guard a.count >= 3, b.count >= 3 else { return a == b && !a.isEmpty }
        return b.hasPrefix(a) || a.hasPrefix(b)
    }

    static func payment(for tx: Transaction, in store: AppStore) -> RecurringPayment? {
        store.recurring.first { matches($0, tx) }
    }

    /// Bu ay (ya da verilen ayda) ödemeye karşılık gelen en son hareket.
    static func latestTransaction(for r: RecurringPayment, in month: Date?, store: AppStore) -> Transaction? {
        let pool = month.map { store.transactions(in: $0) } ?? store.transactions
        return pool.filter { matches(r, $0) }.max { $0.date < $1.date }
    }

    /// Hareketin `isRecurring` durumuna göre tekrarlayan listesini günceller (ekler ya da kaldırır).
    /// `original`: düzenlemeden önceki hali; adı değişse de aynı seri bulunur, kopya seri açılmaz.
    static func sync(_ tx: Transaction, original: Transaction?, in store: AppStore) {
        guard tx.kind != .transfer else { return }
        let existing = payment(for: tx, in: store) ?? original.flatMap { payment(for: $0, in: store) }
        if tx.isRecurring {
            guard existing == nil else { return }
            store.recurring.append(RecurringPayment(id: UUID(), title: tx.title, amount: tx.amount, category: tx.category,
                                                    accountID: tx.accountID, frequency: .monthly,
                                                    nextDate: nextMonthly(after: tx.date), isIncome: tx.kind == .income))
        } else if original?.isRecurring == true, let existing {
            store.recurring.removeAll { $0.id == existing.id }
        }
    }

    /// "Tekrarlayan yap / kaldır". Geri alma kapanışını döner.
    @discardableResult
    static func set(_ isOn: Bool, for id: UUID, in store: AppStore) -> (() -> Void)? {
        guard let original = store.transaction(id), original.isRecurring != isOn else { return nil }
        let recurringBefore = store.recurring
        var tx = original
        tx.isRecurring = isOn
        store.update(tx)
        sync(tx, original: original, in: store)
        return {
            store.update(original)
            store.recurring = recurringBefore
        }
    }

    private static func nextMonthly(after date: Date) -> Date {
        var next = AppClock.addMonths(1, to: date)
        while next <= AppClock.today { next = AppClock.addMonths(1, to: next) }
        return next
    }
}

// MARK: - Türkçe ekler

enum TxTurkish {
    /// Sayıdan sonraki belirtme/iyelik eki: 1’i, 12’si, 9’u, 26’sı, %35’i.
    static func accusative(_ number: Int) -> String {
        let n = abs(number)
        if n == 0 { return "’ı" }
        let ones = n % 10
        if ones != 0 { return ["", "’i", "’si", "’ü", "’ü", "’i", "’sı", "’si", "’i", "’u"][ones] }
        let tens = (n / 10) % 10
        if tens != 0 { return ["", "’u", "’si", "’u", "’ı", "’si", "’ı", "’i", "’i", "’ı"][tens] }
        if (n / 100) % 10 != 0 { return "’ü" }
        if (n / 1000) % 1000 != 0 { return "’i" }
        return "’u"
    }

    /// Bulunma eki + "ki": "Market’teki", "Kira’daki", "Eczane’deki", "Akaryakıt’taki".
    static func locativeKi(_ word: String) -> String {
        let lower = word.lowercased(with: Fmt.locale)
        let back: Set<Character> = ["a", "ı", "o", "u"]
        let front: Set<Character> = ["e", "i", "ö", "ü"]
        let lastVowel = lower.last { back.contains($0) || front.contains($0) }
        let vowel = (lastVowel.map { back.contains($0) } ?? false) ? "a" : "e"
        let voiceless: Set<Character> = ["f", "s", "t", "k", "ç", "ş", "h", "p"]
        let lastLetter = lower.last { $0.isLetter || $0.isNumber }
        let consonant = (lastLetter.map { voiceless.contains($0) } ?? false) ? "t" : "d"
        return "’" + consonant + vowel + "ki"
    }
}

// MARK: - Metinler

enum TxCopy {
    /// Listede ve onay diyaloğunda gösterilen işaretli tutar (gider −, gelir +, transfer işaretsiz).
    static func signedText(_ tx: Transaction, store: AppStore) -> String {
        switch tx.kind {
        case .expense: store.money(-tx.amount, currency: tx.currency)
        case .income: store.money(tx.amount, currency: tx.currency, sign: .always)
        case .transfer: store.money(tx.amount, currency: tx.currency)
        }
    }

    /// `YbDeleteConfirm`: "Mahalle Market · −642,50 ₺ kalıcı olarak silinecek. Bağlı fiş de kaldırılır."
    static func deleteMessage(_ tx: Transaction, store: AppStore) -> String {
        var text = tx.title + " · " + signedText(tx, store: store) + " kalıcı olarak silinecek."
        if tx.source == .receipt || tx.receiptMatched { text += " Bağlı fiş de kaldırılır." }
        return text
    }
}

// MARK: - Filtre seçenekleri

enum TxFilterOptions {
    /// Bu aydan geriye `count` ay.
    static func recentMonths(_ count: Int = 6) -> [Date] {
        let current = AppClock.startOfMonth(AppClock.today)
        return (0..<count).map { AppClock.addMonths(-$0, to: current) }
    }

    /// "Eylül"; başka yıldaysa "Kasım 2025".
    static func monthTitle(_ month: Date) -> String {
        let cal = AppClock.calendar
        return cal.component(.year, from: month) == cal.component(.year, from: AppClock.today)
            ? Fmt.monthName(month) : Fmt.monthYear(month)
    }

    /// Hareketi olan hesaplar (filtre ve hesap menüsünde) ve filtrede zaten seçili olanlar.
    static func accounts(_ store: AppStore, including selected: Set<UUID> = []) -> [Account] {
        let used = Set(store.transactions.flatMap { [$0.accountID, $0.toAccountID].compactMap { $0 } })
        return store.accounts.filter { used.contains($0.id) || selected.contains($0.id) }
    }
}
