# Surfaces

Yüzey katmanları: `bg` → `surface` → `surface-2`; cam yalnızca sistem çubuklarında ve yüzen butonlarda.

## Kurallar
- Ekran zemini `bg`. Kart ve gruplu liste `surface` + 1 pt `border` çizgisi; gölge yok.
- Form alanı, segment izi ve ikincil dolgu `surface-2`.
- Köşeler eş merkezlidir: iç köşe = dış köşe − aradaki boşluk (16 pt kart, 8 pt boşluk → 8 pt).
- Cam (Liquid Glass) yalnızca sekme çubuğu, gezinme çubuğu düğmeleri ve yüzen butonlarda. Kartlarda, satırlarda, sheet içeriğinde cam yok.

## iOS 27
- Kullanıcı Ayarlar’daki Liquid Glass kaydırıcısıyla camı ultra şeffaftan tam renkliye çekebilir. Özel cam taklidi yapma; sistem `glassEffect` / `UIGlassEffect` kullan ki bu ayar ve Şeffaflığı Azalt otomatik uygulansın.
- Tasarımı iki uçta da kontrol et: `glass` (şeffaf uç) ve `glass-tinted` (renkli uç).

## SwiftUI
- `.background(Color("surface"))`, `.glassEffect(.regular, in: .capsule)`, `GlassEffectContainer` ile birlikte çizilen düğmeler.
