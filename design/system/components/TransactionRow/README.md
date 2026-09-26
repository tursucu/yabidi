# TransactionRow

Tek bir gelir veya gider hareketi.

## Kurallar
- Sol: 32 pt kategori rozeti. Orta: başlık (`body`), alt satır kategori · hesap (`footnote`). Sağ: tutar (`amount-sm`, tabular) ve saat.
- Gider tutarı `text-primary` ve "−" ile; gelir "+" ile ve `positive`. Kırmızı kullanma.
- Farklı para biriminde altında "≈ karşılığı".
- Rozetler alt satırda: AI ile eklendi, Ekstreden, Tekrarlayan, Taksit 2/6.
- Kontrol bekleyen hareket `warning` rozetiyle; dokununca düzenleme açılır.

## Etkileşim
- Dokun: detay. Basılı tut: bağlam menüsü. Sola kaydır: Sil (onaylı), sağa kaydır: Kategori.

## Erişilebilirlik
- VoiceOver tek öğe okur: "Mahalle Market, eksi 642 lira 50 kuruş, Market, Garanti Bonus, 14.32".
