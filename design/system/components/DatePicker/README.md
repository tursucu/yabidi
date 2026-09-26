# DatePicker

Hareket tarihi seçimi: form satırı, hızlı çipler ve takvim.

## Kurallar
- Varsayılan bugün. "Bugün" ve "Dün" çipleri çoğu durumu tek dokunuşla çözer.
- Tarih biçimi yerel: "26 Eyl 2026", "Sep 26, 2026". Hafta başı yerel ayardan (TR: Pazartesi).
- Seçili gün `primary` daire + `on-primary`; bugün `primary` metin.
- Hata, geçerli aralığı söyler (ekstre dönemi gibi).

## SwiftUI
- `DatePicker(... displayedComponents: .date).datePickerStyle(.compact)`; takvim için `.graphical`.
