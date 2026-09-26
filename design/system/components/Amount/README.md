# Amount

Tutar gösterimi: büyük / orta / küçük, işaret, kur karşılığı ve gizli mod.

## Kurallar
- Tutarlar SF Pro Rounded, semibold, tabular: `amount-lg` 44, `amount-md` 28, `amount-sm` 17.
- Gider `text-primary` ve "−" (U+2212); gelir "+" ve `positive`. Renk tek başına anlam taşımaz.
- Biçim dile ve bölgeye göre: "1.250,50 ₺" (TR), "₺1,250.50" (EN), "1.250,50 €" (DE), "1 250,50 €" (FR). Her zaman `FormatStyle` ile üret.
- Farklı para birimi: asıl tutar + altında "≈ 5.760,00 ₺" ve kur tarihi.
- Gizli mod: rakamlar "••••", para birimi simgesi kalır. VoiceOver "gizli tutar" okur.
