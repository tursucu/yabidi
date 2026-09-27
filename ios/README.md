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

## Asistan

- `AssistantEngine` (`Features/Assistant/AssistantEngine.swift`): gerçek veride `RemoteAssistantEngine` sunucudaki Claude'la konuşur (`POST /v1/chat`, NDJSON akış; `api/README.md` › Sohbet protokolü); örnek veride (`-ybDemoData`) `LocalAssistantEngine` cihazdaki kural tabanlı Türkçe asistandır. Sunucuya ulaşılamazsa ya da asistan kapalıysa (`ai_unavailable`) Türkçede yerel asistan kısa bir notla cevaplar, diğer dillerde "Tekrar dene" çıkar. Hazır soru çipleri (`AsstQuestion`) niyetini taşır; yerel asistan onları arayüz dilinden bağımsız anlar.
- İsteğin `locale` alanı cihazın dilidir (`AsstLanguage`, BCP 47): sunucu `tr` ile Türkçe, diğer dillerde kullanıcının dilinde cevap verir.
- Tutarlar metinde belirteçle gelir (`⟪1748.46|n|1⟫`, TRY dışında `⟪1500|n|0|USD⟫`) ve balonda `Fmt` ile biçimlenir; gizli modda belirteçsiz ya da işaretsiz yazılmış tutarlar da gizlenir (`AsstText.resolve`).
- İlk mesajdan önce yapay zeka onayı (App Store 5.1.2(i)): kabul sunucuya yazılır (`AIConsentService`, `/v1/me/ai-consent`), sunucu onaysız sohbeti 403 ile geri çevirir ve sayfa yeniden açılır. Profil › "Asistan ve yapay zeka" (`AssistantSettingsView`): paylaşımı kapatma, hafıza ve sohbet geçmişi.
- Yapay zekanın her cevabının altında görünür "Bildir" (uzun basma menüsünde de; `POST /v1/chat/report`).
- Belge ekleri (gerçek veride; `Capabilities.documentReading`, örnek veride kapalı):
  - "+" menüsü: Fotoğraf çek (VisionKit belge tarayıcısı, `DocumentCameraView`/`CameraView`; kamera yoksa sorun sayfası), Fotoğraf seç (PhotosPicker), Dosya seç (PDF ya da görsel). Diğer ekranlardaki "Ekstre yükle" ve "Fiş tara" `Router.requestAttachment` ile aynı akışa gelir.
  - Okuma (`Services/DocumentReader.swift`): görselde Vision'ın iOS 26 belge tanıması (olmazsa metin tanıma; doğru mod, tr/en/fr), PDF'te PDFKit metni, taranmış sayfada sayfanın görüntüsüne metin tanıma. Parçalar konumlarına göre satırlara dizilir, eğik fotoğrafta eğim düzeltilir (fişte ürün ve tutar aynı satırda).
  - Maskeleme (`Services/DocumentMasker.swift`, `spec/document-masking.json`): kart numarası (Luhn, `•••• 1234`), IBAN, TCKN, SSN, SIN, e-posta ve profildeki ad soyad göndermeden önce.
  - Yazma alanının üstünde ek çipi (`AssistantAttachmentViews.swift`): "Okunuyor…", sonra "2 sayfa · 3 bilgi gizlendi" ve gizlilik notu, kaldırma düğmesi. İsteğe bağlı notla gönderilir; mesaj tek mesaj sayılır.
  - Okunamazsa (çok büyük, yazı yok, parolalı ya da bozuk dosya) alttan açılan sayfa nedeni ve sonraki adımı söyler (`AsstAttachmentIssueSheet`); hiçbir şey gönderilmez.
  - Görsel ve dosya telefondan çıkmaz, üst verisi okunmaz, diske yazılmaz; sohbete yalnızca maskelenmiş metin gider (`ChatAttachment`). Sınır: 10 sayfa, 30.000 karakter (`DocumentLimits`). Kamera izni metni `NSCameraUsageDescription` (i18n/strings.json › infoPlist).
  - Asistan hareketleri onay kartıyla önerir (fişte tek satır, ekstrede en çok 30'luk parçalar); emin olunmayan satır "Kontrol et" rozetiyle seçilmemiş gelir, kart hesabı son dört rakamdan eşlenir.
  - DEBUG: `-ybAsstAttach <yol>` bilgisayardaki dosyayı ek olarak okur (`-ybAsstAttachSource photo` galeriden gibi), `-ybAsstAttachSend YES` okununca gönderir (`-ybAsstAttachText "…"` notuyla).
- İlk açılışta "Kahve 85 ₺ ekle" çipi asistanla hareket eklemeyi gösterir; bu örnek mesaj kotadan bir kez düşmez (`intro`).
- Ses (`Features/Assistant/Voice`): yazma alanı boşken gönder düğmesinin yerindeki dalga düğmesi (`primary` daire) sesli sohbeti açar (susunca gönderir, cevabı `AVSpeechSynthesizer` ile okur, dokununca susar). Ayrı dikte mikrofonu ve başlıkta ses düğmesi yok; yazıya dökme klavyedeki dikteyle (`VoiceDictation` yalnızca `-ybVoiceAuto dictation` ile açılır). Tanıma cihazda yapılır: dil destekliyse `SpeechAnalyzer`/`SpeechTranscriber`, değilse cihazda çalışan `SFSpeechRecognizer`; ses kaydı telefondan çıkmaz. İzin metinleri `project.pbxproj`'da (`NSMicrophoneUsageDescription`, `NSSpeechRecognitionUsageDescription`). Simülatörde Türkçe cihaz içi tanıma yoktur; gerçek telefonda denenmeli. Ses tek anahtarla kapatılabilir: `AssistantView.voiceEnabled` (kapalıyken yazma alanında sesli sohbet düğmesi olmaz).
- DEBUG açılış argümanları: `-ybAsstSend "kahve 85 lira ekle|bütçem nasıl"` mesaj gönderir; `-ybVoiceScript "bütçem nasıl"` mikrofon yerine yazılı konuşma kullanır; `-ybVoiceAuto dictation|voice` sesle yazmayı ya da sesli sohbeti açar; `-ybDemoChat <spec/demo-chat.us.json yolu> -ybDemoChatPlay 1,2` örnek sohbeti gerçek sohbet motorundan oynatır (`App/DemoChat.swift`; mağaza görüntüleri, `scripts/appstore-shots.sh`); `-ybShowAttachButton YES` yazma alanındaki "+" düğmesini örnek veride de gösterir (yalnızca düğme; belge okuma açılmaz, seçenekler bir şey yapmaz; mağaza görüntüleri).

## Testler

`YabidiTests` birim testleri (Swift Testing) asistan motorunu sahte akışla, tutar belirteçlerinin okunuşunu, gizli modu ve sesli sohbet akışını dener:

```bash
xcodebuild -project Yabidi.xcodeproj -scheme Yabidi -destination 'platform=iOS Simulator,name=iPhone 17 Pro' test
```
