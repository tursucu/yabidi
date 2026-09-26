# SearchField

Hareket, kategori ve para birimi listelerinde kapsül arama alanı.

## Kurallar
- Placeholder neyin aranacağını söyler: "Hareketlerde ara". Sağda dikte (mikrofon) ikonu.
- Odakta temizle düğmesi ve "Vazgeç". Sonuç yoksa liste yerine boş durum şablonu.
- iOS 27’de arama yeniden gezinme sekmeleriyle birlikte; yabidi’de ayrı arama sekmesi yok, arama ilgili listenin üstünde.

## Durumlar
- Boş, odakta, aranıyor (spinner), hata, pasif.

## SwiftUI
- `.searchable(text:placement:)`.
