# AmountField

Büyük tutar girişi: 44 pt SF Pro Rounded, para birimi seçici, cihazın yerel ondalık ayracı.

## Kurallar
- Tutar `amount-lg`, tabular rakam. Para birimi simgesi dile göre önde veya arkada: "1.250,50 ₺" (TR), "₺1,250.50" (EN).
- Klavye `.decimalPad`; ayraç yerel ayardan gelir, kullanıcıya elle nokta/virgül seçtirme.
- Farklı para biriminde altında "≈ karşılığı" ve kur tarihi.
- Gelir/gider ayrımı işaretle değil, üstteki segment ile yapılır; alan her zaman pozitif sayı alır.

## Durumlar
- Boş (0,00 `text-tertiary`), giriliyor, hata ("Tutar 0’dan büyük olmalı."), pasif (ekstreden gelen tutar).

## SwiftUI
- `TextField(value:format: .currency(code:))` + `.font(.system(size: 44, weight: .semibold, design: .rounded)).monospacedDigit()`.
