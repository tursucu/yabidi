import Foundation

/// Kategori paleti (`cat-*`). Kategori rengi metin rengi değildir; her zaman sembol ve adla birlikte kullanılır.
/// Renkleri (`fg`, `bg`) `DesignSystem/Tokens.swift` içinde; bu dosya SwiftUI'sız modelde kalsın diye ayrı.
enum CategoryTint: String, CaseIterable, Sendable {
    case green, orange, sky, indigo, ochre, teal, pink, plum, brown, gray
}
