# TabBar

Beş sekmeli yüzen Liquid Glass sekme çubuğu: Özet, Hareketler, Asistan, Planlar, Hesaplar.

## Kurallar
- Sekmeler sabittir ve bu sırayla durur. Seçili sekmede SF Symbol’ün dolgulu varyantı, `primary` renk ve `primary-soft` seçim zemini.
- Semboller: Özet `chart.pie`, Hareketler `list.bullet.rectangle`, Asistan `sparkles`, Planlar `target`, Hesaplar `wallet.bifold`.
- Etiket `caption-2` 500. Uzun çevirilerde etiket kaydırılır, kesilmez; ikon boyutu değişmez.
- Rozet yalnızca kullanıcıdan eylem bekleyen durumda (ör. bağlantısı kopan hesap): 8 pt `negative` nokta.
- İçerik çubuğun altından akar; son satırın altına çubuk yüksekliği + 16 pt boşluk bırak.

## Durumlar
- Normal, seçili, basılı (`surface-pressed`), renkli uç (`glass-tinted`). Sekme çubuğunda pasif, yükleniyor ve hata durumu yoktur.

## SwiftUI
- `TabView` + `Tab(...)`; sistem çubuğunu kullan, kendin çizme. `.tabBarMinimizeBehavior(.onScrollDown)` ile kaydırırken küçülür.
