# NavigationBar

Büyük başlıklı gezinme çubuğu; kaydırınca iOS 27’nin tekdüze üst çubuğuna geçer.

## Kurallar
- Kök ekranlarda büyük başlık (`large-title`, SF Pro Rounded). Detay ekranlarında satır içi başlık (`headline`).
- Eylemler cam düğmelerde: en fazla iki ikon düğmesi bir kapsülde + bir birincil (`primary`) düğme.
- Kaydırıldığında başlık küçülür ve üstte `glass-tinted` zeminli tekdüze çubuk belirir (iOS 27 okunabilirlik iyileştirmesi).
- Eşitleme sürerken alt başlık yerine küçük spinner + "Eşitleniyor".

## Yapma
- Başlığı kesme; uzun çeviriler iki satıra iner.
- Çubuğa üçten fazla eylem koyma; fazlası bağlam menüsüne.

## SwiftUI
- `.navigationTitle` + `.navigationBarTitleDisplayMode(.large)`, `.toolbar { ToolbarItemGroup }`. Cam düğmeleri sistem çizer.
