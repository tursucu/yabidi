# UpcomingPaymentCard

Son ödeme günü yaklaşan kredi, kart veya fatura.

## Kurallar
- Tarih karosu: normal `surface-2`, 7 gün ve altı `warning-soft`, geciken `negative-soft`.
- Rozet kalan günü metinle söyler: "5 gün", "Gecikti · 2 gün".
- "Ödendi say" hareketle eşleştirmeyi başlatır; otomatik ödenenler "Ödendi" rozetiyle.
