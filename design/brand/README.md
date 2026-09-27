# brand

Tasarım sisteminin SVG'lerinden (`design/system/assets`) üretilen PNG'ler: SVG kabul etmeyen yerler için.

| Dosya | Ne | Nerede |
|---|---|---|
| `yabidi-icon-1024.png` | 1024 × 1024, mavi zemin (#2B5CF0), beyaz üç katmanlı işaret, köşesiz | Google Workspace ve hesap profil fotoğrafı (sistem daireye kırpar, işaret ortada kalır) |
| `api/internal/sender/email/yabidi-icon.png` | 168 × 168, iOS köşeli, şeffaf kenar | E-postaların üstündeki 56 pt ikon (3x); e-postaya gömülü gider |
| `yabidi-premium-monthly.png` (`.svg`) | 1024 × 1024, açık zemin, mavi işaret ve yapay zeka yıldızları | App Store Connect › Premium Monthly › tanıtım görseli |
| `yabidi-premium-yearly.png` (`.svg`) | 1024 × 1024, koyu lacivert zemin, açık mavi parlayan işaret, altın yıldızlar | App Store Connect › Premium Yearly › tanıtım görseli |

Yeniden üretmek için: `design/brand/render.sh` (Google Chrome ve Python 3 + Pillow gerekir). Kaynak `design/system/assets/AppIcon/app-icon-default.svg`; tasarım sistemi güncellenince betiği yeniden çalıştır.

Abonelik görselleri Apple'ın kurallarına göre çizildi: yazı yok, ekran görüntüsü değil, uygulama ikonuyla karışmaz (ikon mavi zeminde beyaz işarettir), sol alt köşe boş (App Store oraya uygulama ikonunu koyar), her abonelikte farklı. SVG'yi Chrome'la 1024 px PNG'ye çevirip (render.sh'taki gibi) alfa kanalsız kaydet.
