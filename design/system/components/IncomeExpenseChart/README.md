# IncomeExpenseChart

Son aylarda gelir ve gideri yan yana çubuklarla karşılaştırır.

## Kurallar
- Gelir `positive`, gider `chart-neutral`; tek eksen, sıfırdan başlar.
- Çubuklar ince, üst uçları 4 pt yuvarlak, taban düz. Çiftler arasında 2 pt boşluk.
- Lejant her zaman var. Seçili ay `surface-2` şeritle vurgulanır ve ipucu değerleri gösterir.
- Dokun/sürükle: ay ay ipucu. VoiceOver için Audio Graphs (`accessibilityChartDescriptor`).

## SwiftUI
- Swift Charts `BarMark` + `.position(by:)`.
