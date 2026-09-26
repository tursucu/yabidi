import Foundation

/// Kişi adının ekrandaki biçimi: tam ad ve avatarın baş harfleri. Ad sunucudadır (`me`: `givenName`, `familyName`,
/// `displayName`); telefon adı saklamaz, yalnızca biçimler (docs/decisions/auth-and-notifications.md §1).
enum PersonName {
    /// Ad ve soyadının her birinin en çok karakter sayısı (sunucu `store.MaxNameLen`).
    static let maxLength = 50

    /// "Ad Soyad"; boşluklar kırpılır. İkisi de boşsa nil.
    static func full(given: String?, family: String?) -> String? {
        let parts = [given, family].compactMap { clean($0) }.filter { !$0.isEmpty }
        return parts.isEmpty ? nil : parts.joined(separator: " ")
    }

    /// Sunucuya gidecek biçim: baş ve sondaki boşluk kırpılır, içteki boşluklar teke iner (sunucu kuralıyla aynı).
    static func clean(_ value: String?) -> String? {
        value.map { $0.split(whereSeparator: \.isWhitespace).joined(separator: " ") }
    }

    /// Avatarın baş harfleri (en çok iki, büyük harf):
    /// - Ad ya da soyadı varsa ilk kelimelerinin ilk harfi: "Mehmet" "Tursucu" → "MT", "Ayşe Nur" "Yılmaz" → "AY",
    ///   yalnızca ad → "M".
    /// - Ad yoksa e-postanın yerel kısmının ilk iki parçası: "mehmet.tursucu@…" → "MT", "ayse@…" → "A". Apple'ın gizli
    ///   adresleri (privaterelay.appleid.com) rastgele olduğu için kullanılmaz.
    /// - Hiçbiri yoksa nil: avatar kişi ikonu gösterir.
    static func initials(given: String?, family: String?, email: String?, locale: Locale = Fmt.locale) -> String? {
        func firstLetter<S: StringProtocol>(_ word: S?) -> String? {
            word?.first(where: \.isLetter).map { String($0).uppercased(with: locale) }
        }
        func firstWord(_ value: String?) -> Substring? {
            value?.split(whereSeparator: \.isWhitespace).first
        }
        let byName = [firstLetter(firstWord(given)), firstLetter(firstWord(family))].compactMap { $0 }
        if !byName.isEmpty { return byName.joined() }
        guard let email, let at = email.lastIndex(of: "@") else { return nil }
        guard email[email.index(after: at)...].lowercased() != "privaterelay.appleid.com" else { return nil }
        let parts = email[..<at].split(whereSeparator: { ".-_+".contains($0) }).compactMap { firstLetter($0) }
        return parts.isEmpty ? nil : parts.prefix(2).joined()
    }
}
