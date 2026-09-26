# Toast

Kısa geri bildirim bantları: "Kaydedildi · Geri al", hata ve çevrimdışı.

## Kurallar
- Toast `surface-inverse` üzerinde `on-inverse`; eylem `on-inverse-accent`. 4 sn sonra kaybolur, eylem varsa 6 sn.
- Başarıda `.success` haptik; "Geri al" silme ve toplu işlemlerde her zaman var.
- Çevrimdışı ve bağlantı hatası kalıcı bant (`warning-soft`, `negative-soft`), içeriğin üstünde.
- VoiceOver toast’ı duyurur.
