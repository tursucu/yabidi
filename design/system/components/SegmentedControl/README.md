# SegmentedControl

Aynı içeriğin iki-dört görünümü arasında geçiş için kapsül bölüm seçici.

## Kurallar
- İz `surface-2`, seçili parça `control-thumb`, yazı `text-primary`. Seçili bölüm 600 ağırlık.
- En fazla 4 bölüm; etiketler tek kelime, isim. Uzun çevirilerde satır kaydırılır.
- Filtre gibi çoklu seçim gerekiyorsa çip kullan.

## Durumlar
- Normal, seçili, basılı, pasif. Yükleniyor ve hata yok; içerik kendi durumunu gösterir.

## SwiftUI
- `Picker(...).pickerStyle(.segmented)`.
