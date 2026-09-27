/// Hangi özelliklerin açık olduğu.
enum Capabilities {
    /// Fiş, ekstre ve döküm okuma. v1'de her yerde kapalı (docs/decisions/launch-v1.md §6): örnek veri modu mağaza
    /// görüntülerinde ve incelemede de kullanıldığı için sahte okuma orada da gösterilmez. API'deki yapay zeka okuması
    /// gelince açılır.
    static var documentReading: Bool { false }

    /// Belgeden hesap bulma (kurulumdaki "Belge yükle" ve hesap eklemedeki "Belgeden ekle"; boş ana ekranda "Ekstre
    /// yükle"). Asistan belgeden yalnızca hareket önerir, hesap açmaz: bu girişler gizli kalır, sahte okuma gösterilmez.
    static var accountsFromDocuments: Bool { false }
}
