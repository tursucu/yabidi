/// Hangi özelliklerin açık olduğu.
enum Capabilities {
    /// Fiş, ekstre ve döküm okuma (asistanın "+" menüsü ve diğer ekranlardaki "Ekstre yükle", "Fiş tara"): gerçek veride
    /// açık. Belge telefonda okunur ve maskelenir, yalnızca metni sunucudaki asistana gider; asistan hareketleri onay
    /// kartıyla önerir (api/README.md › Sohbet protokolü › Ekler). Örnek veri modunda kapalı: orada sunucu yok ve sahte
    /// okuma gösterilmez (mağaza görüntüleri, inceleme).
    static var documentReading: Bool { DataMode.current == .live }

    /// Belgeden hesap bulma (kurulumdaki "Belge yükle" ve hesap eklemedeki "Belgeden ekle"; boş ana ekrandaki "Ekstre
    /// yükle"). Asistan belgeden yalnızca hareket önerir, hesap açmaz: bu girişler gizli kalır, sahte okuma gösterilmez.
    static var accountsFromDocuments: Bool { false }
}
