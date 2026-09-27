# yabidi iOS (mock prototip)

SwiftUI, iOS 26+. Tüm ekranlar mock veriyle çalışır; backend yok.

## Çalıştırma

```bash
open Yabidi.xcodeproj
```

Xcode'da `Yabidi` şemasını seçip bir iPhone simülatöründe çalıştır. Komut satırından:

```bash
xcodebuild -project Yabidi.xcodeproj -scheme Yabidi -destination 'platform=iOS Simulator,name=iPhone 17 Pro' build
```

Açılış animasyonu yalnızca oturum kapalıyken oynar. Tekrar görmek için Ayarlar > Çıkış yap, ya da uygulamayı `-ybResetSession` argümanıyla başlat.

## Yapı

| Klasör | İçerik |
| --- | --- |
| `Shared/Model` | Modeller, mock veri (26 Eylül 2026'ya sabit), `AppStore`, borç simülasyonu, biçimlendirme. Uygulama ve widget ortak kullanır |
| `Shared/DesignSystem` | Renk, boşluk ve yazı tipi tokenları; bütçe durum renkleri |
| `Shared/Tokens.xcassets` | Renkler (Any + Dark) ve logo katmanları |
| `Yabidi/App` | Giriş noktası, oturum akışı (açılış → kurulum → uygulama → kilit), sekmeler, rota tablosu, derin bağlantılar (`yabidi://…`), Siri kısayolu |
| `Yabidi/DesignSystem` | Bileşenler (kart, düğme, rozet, satır, bant, boş durum…) |
| `Yabidi/Navigation` | `Router`: sekme, push rotaları, sheet'ler, bant ("Kaydedildi · Geri al") |
| `Yabidi/Features` | Ekranlar: Launch, Onboarding, Lock, Home, Transactions, Assistant, Plans, Accounts |
| `Shared/Keychain` | `KeychainStore` ve widget token'ı (`WidgetCredential`). Uygulama ve widget ortak derler |
| `YabidiWidgets` | `YabidiWidgetsExtension` hedefi: ana ekran (Bugün, Bütçe, Net değer) ve kilit ekranı widget'ları, Kontrol Merkezi kontrolleri. Özeti sunucudan kendisi okur (`GET /v1/widget/summary`) |

Widget'lar uygulamanın ortak Keychain grubuna (`$(AppIdentifierPrefix)com.yabidi.shared`, iki hedefin entitlements'ında) yazdığı salt okunur token'la sunucudan okur; App Group yok, diske veri yazılmaz (docs/decisions/data-on-server.md › Widget'lar). Uygulamanın entitlements'ında kendi grubu (`…com.yabidi.app`) ilk sırada kalmalı: grup verilmeden yazılan oturum öğesi (yenileme token'ı) oraya gider ve widget'a görünmez. Widget'ın sunucusu `YB_API_BASE_URL` ve `YB_API_CLIENT_KEY` derleme ayarlarından gelir (Widgets-Info.plist); DEBUG'da uygulama `-ybAPIBaseURL` ile başka sunucuya bağlıysa widget da token'ı aldığı sunucuya gider.

`Shared` klasörü iki hedefe de bağlı. Uygulama hedefi varsayılan olarak `MainActor` izolasyonunda derlenir, widget hedefi izolasyonsuz; bu yüzden `Shared` içindeki kod yalnızca Foundation ve SwiftUI kullanır, UIKit'e ya da uygulamaya özgü türlere bağlanmaz.

## Kurallar

- Renk, boşluk ve yazı tipi her zaman token adıyla kullanılır (`.ybPrimary`, `YBSpace.s4`, `.ybTitle1`); değer yazılmaz.
- Para, tarih ve yüzde `Fmt` üzerinden biçimlenir: `1.250,50 ₺`, gerçek eksi (U+2212).
- Asistan hiçbir kaydı onaysız yazmaz; borç ve hedef projeksiyonlarının yanında "Simülasyondur, tavsiye değildir." durur.
- Rakamlar AI'dan değil `DebtPlanner` ve `AppStore` hesaplarından gelir.
