# AppIcon

iOS 26/27 uygulama ikonu: varsayılan, koyu, şeffaf ve renklendirilmiş görünümler; Icon Composer için üç ayrı katman.

## Dosyalar (AppIcon grubu)
- `app-icon-default.svg` — `primary` zemin, beyaz işaret; katmanlar %100 / %82 / %64 opaklık.
- `app-icon-dark.svg` — koyu zemin (#111317), işaret koyu tema primary’si (#7A9CFF).
- `app-icon-clear.svg` — şeffaf zemin, beyaz işaret; sistem cam malzemesini kendisi ekler.
- `app-icon-tinted.svg` — gri tonlu kaynak; renklendirmeyi sistem kullanıcının seçtiği tonla yapar.
- `icon-layer-1-top`, `-2-middle`, `-3-bottom` — Icon Composer katmanları, 1024 × 1024, köşesiz.

## iOS 27
- İkonlar çok katmanlı Liquid Glass ile daha keskin çizilir. İşaretin üç katmanını ayrı cam katmanı olarak ver; kırılmayı (refraction) yalnızca üst katmanda aç.
- İşaret tuvalin yaklaşık %58’i; köşeyi sistem maskeler, dosyaya köşe çizme.

## Yapma
- İkona metin, rakam veya ₺ simgesi koyma.
- Gradyan ya da gölgeyi dosyaya gömme; derinliği sistem verir.
