# Button

Kullanıcının başlattığı işi yapar: birincil, ikincil, metin ve yıkıcı; tam genişlik ve kompakt.

## Ne zaman
- Birincil (`primary` / `on-primary`): ekranın asıl işi, ekran başına bir tane. Koyu temada açık mavi üstünde koyu yazı.
- İkincil (`primary-soft` / `primary`): önemli ama ikinci sıradaki eylem.
- Metin: vazgeç, atla, daha fazla.
- Yıkıcı (`negative` / `on-negative`): silme, hesabı kaldırma. Her zaman onay diyaloğuyla.

## Boyutlar
- Varsayılan 44 pt, köşe 12. Tam genişlik 50 pt, ekran altında. Kompakt 32 pt, dokunma alanı 44’e tamamlanır.

## Durumlar
- Basılı: `primary-pressed`, `primary-soft-pressed`. Pasif: `surface-2` + `text-disabled`. Yükleniyor: spinner + fiil ("Kaydediliyor"); buton genişliği değişmez. Hata: butonun altında `footnote` + ikon, ne olduğunu ve nasıl düzeltileceğini söyler.

## Metin
- Fiille başlar, kısa: "Kaydet", "Ödeme kaydet". Ünlem yok. Etiket %40 uzayabilir; sabit genişlik verme.

## Haptik
- Kayıt onayında `.success`, silmede `.warning`.
