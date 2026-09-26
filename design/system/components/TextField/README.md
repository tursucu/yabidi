# TextField

Etiketli tek satır metin alanı; `surface-2` dolgu, 12 pt köşe, çizgisiz.

## Kurallar
- Etiket her zaman görünür (`subheadline` 500); placeholder yalnızca örnek verir (`text-tertiary`).
- Odak: 2 pt `primary` iç çizgi. Hata: 2 pt `negative` + altında ikonlu hata metni.
- Hata metni sorunu ve çözümü söyler: "Geçerli bir e-posta adresi yaz. Örn. ad@ornek.com".
- Doğrulama sürerken sağda küçük spinner ve "Kontrol ediliyor".

## Durumlar
- Boş, odakta, dolu, hata, yükleniyor, pasif (kilit ikonu + neden).

## SwiftUI
- `TextField` + `.textFieldStyle(.plain)` + `surface-2` arka plan; `.textContentType`, `.keyboardType` doğru ayarlanır.
