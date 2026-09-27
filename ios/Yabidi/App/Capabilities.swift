/// Hangi özelliklerin açık olduğu.
enum Capabilities {
    /// Fiş, ekstre ve döküm okuma. v1'de her yerde kapalı (docs/decisions/launch-v1.md §6): örnek veri modu mağaza
    /// görüntülerinde ve incelemede de kullanıldığı için sahte okuma orada da gösterilmez. API'deki yapay zeka okuması
    /// gelince açılır.
    static var documentReading: Bool { false }
}
