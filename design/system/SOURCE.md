# Kaynak

Bu klasör, Claude Design'daki yabidi tasarım sisteminin birebir kopyasıdır. Elle düzenlenmez.

- Artifact: https://claude.ai/artifact/1xczyvK5tZBX89Lqrw5q5V
- Sürüm: `1790400230-c897` (son değişiklik 25 Eylül 2026, 22:33 UTC)
- Kopyalanma: 26 Eylül 2026

## İçerik

| Yol | Ne |
| --- | --- |
| `README.md` | Marka, ses, renk, tipografi, boşluk, iOS kuralları, erişilebilirlik |
| `tokens.json` | Tasarım tokenları (Claude Design biçimi: her renk `{dark, light}`) |
| `design-system.json` | Varlık grupları ve sürüm bilgisi |
| `components/<Ad>/README.md` | 56 bileşenin kuralları |
| `components/<Ad>/preview.html` | Önizleme (koyu ve açık yan yana) |
| `components/bundle.css`, `bundle.js` | Önizlemelerin ortak stili ve SF Symbols benzeri ikon seti |
| `assets/Logo`, `assets/Icon`, `assets/AppIcon` | Logo, işaret ve uygulama ikonu SVG'leri |

Orijinal siyah logo dosyaları `design/` klasörünün kökünde duruyor.

## Güncelleme

Tasarımda değişiklik olunca Claude'a "tasarım sistemini güncelle" demek yeter. Kopya yenilenir, değişen dosyalar ve token farkları raporlanır, sonra `node design/scripts/tokens.mjs` ile uygulama renkleri yeniden üretilir.

Önizlemelerdeki renk değişkenleri (`--bg`, `--primary`…) Claude Design tarafından verilir. Yerelde açmak için `design/tokens.css` üretilir (token üreticinin web çıktısı).
