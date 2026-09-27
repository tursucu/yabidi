# brand

Tasarım sisteminin SVG'lerinden (`design/system/assets`) üretilen PNG'ler: SVG kabul etmeyen yerler için.

| Dosya | Ne | Nerede |
|---|---|---|
| `yabidi-icon-1024.png` | 1024 × 1024, mavi zemin (#2B5CF0), beyaz üç katmanlı işaret, köşesiz | Google Workspace ve hesap profil fotoğrafı (sistem daireye kırpar, işaret ortada kalır) |
| `api/internal/sender/email/yabidi-icon.png` | 168 × 168, iOS köşeli, şeffaf kenar | E-postaların üstündeki 56 pt ikon (3x); e-postaya gömülü gider |

Yeniden üretmek için: `design/brand/render.sh` (Google Chrome ve Python 3 + Pillow gerekir). Kaynak `design/system/assets/AppIcon/app-icon-default.svg`; tasarım sistemi güncellenince betiği yeniden çalıştır.
