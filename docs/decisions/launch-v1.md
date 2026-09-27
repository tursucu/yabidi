# v1 yayın kararları (ABD, Kanada, Türkiye)

**Bağlam:** 27 Eylül 2026 gecesi kurucu, lansman kararlarını "oto onay sende" diyerek lidere bıraktı. Kararlar docs/launch/app-review.md'deki önerilere göre verildi. Kurucu sabah gözden geçirir; değiştirmek isterse bu belge güncellenir.

## Verilen kararlar (lider, kurucu adına)
1. **App Store adı (AI önde):**
   - en-US ve en-CA: "yabidi: AI Money Manager"
   - tr: "yabidi: Yapay Zekâ ile Bütçe"
   - fr-CA: i18n/appstore/fr-CA.json taslağı
   - Alt başlık ve açıklama i18n/appstore/*.json'dan gelir.
2. **Kategori:** birincil Finance, ikincil Productivity.
3. **Yaş sınırı:** 18+. Hukuki metinler 18 yaşı varsayıyor; yaş derecelendirmesinde 18+ seçilir.
4. **Fiyat ve deneme:** pricing-and-subscriptions.md'deki gibi. Family Sharing kapalı.
5. **Örnek veri modu:** kullanıcıya açık "Örnek verilerle dene" girişi v1 sürüm derlemesinde gizlenir. Örnek veri yalnızca test ve ekran görüntüsü için açılış argümanıyla (`-ybDemoData`) çalışır. App Review için örnek verili bir inceleme hesabı verilir.
6. **"Yakında" olan hiçbir şey görünmez:**
   - banka bağlantısı satırı
   - asistanın "fiş okuma yakında" cevapları
   - Denetim Merkezi'ndeki "Fiş tara" düğmesi
   - işlevsiz iCloud anahtarı
   - ödeme ekranındaki olmayan özellikler

   Hepsi v1'den çıkar.
   - **Fiş ve belge okuma v1'de** (aşağıdaki Güncelleme, kurucu, 27 Eylül 2026 sabah). Asistanın "+" menüsü (Fotoğraf
     çek, Fotoğraf seç, Dosya seç) ile Hareketler, hesap ve borç ekranlarındaki "Fiş tara" ve "Ekstre yükle"
     girişleri gerçek akışa bağlıdır; asistanın "fiş tara" çipi belge tarayıcıyı açar. Örnek veri modunda kapalıdır
     (`ios/Yabidi/App/Capabilities.swift`).
   - Denetim Merkezi'ndeki "Fiş tara" düğmesi v1'de yine yok.
   - Belgeden hesap açma (kurulumdaki "Belge yükle", hesap eklemedeki "Belgeden ekle", boş Özet'teki "Ekstre yükle")
     v1'de yok; asistan belgeden yalnızca hareket önerir.
7. **Sesli mod ve widget'lar:** hazır ve kararlıysa v1'e girer.
   - Widget'lar sunucudan veri çekmiyorsa uzantı sürüm derlemesinden çıkarılır; yalnızca "yabidi'yi aç" diyen bir widget yayımlanmaz.
   - Sesli mod bitmemişse mikrofon klavyedeki dikte ipucu olarak kalır.
8. **Asistan ilk günden görünür (tasarım sonradan Claude Design'da inceltilir):**
   - karşılama slaytı: "Harcamanı yaz ya da söyle"
   - ilk açılışta bir öneri çipi
   - Ayarlar'da "Asistan ve yapay zeka" bölümü: onayı geri çekme, hafızayı ve geçmişi görme ve silme
   - görünür "Bildir" düğmesi

   Mevcut tasarım sistemi bileşenleriyle yapılır.
9. **Yapay zeka verisi onayı:**
   - Onay sayfası hafızayı, sohbet geçmişini ve işlem adlarını da söyler ve gizlilik bağlantısı taşır.
   - Onay sunucuda kaydedilir ve sunucuda uygulanır; kullanıcı istediği an geri çekebilir.
10. **Kota:** kurulumdaki ilk örnek mesaj ücretsiz kotadan düşmez. İnceleme hesapları ücretsiz plandadır ama sohbet kotasından muaftır (kurucu adına koordinatör, 27 Eylül 2026; önceki "Premium sayılır" kararının yerine geçer).
    - Neden: ücretsiz planın sınırları (1 açık hedef, tek borçlu borç planı; pricing-and-subscriptions.md) gelince Premium sayılan inceleme hesabı hiçbir satın alma ekranını görmüyordu; App Review "uygulama içi satın almayı bulamadık" diye reddedebilirdi.
    - Şimdi: inceleme hesabı örnek setteki iki açık hedef ve birden çok borç yüzünden "Yeni hedef"te ve Planlar › Borçlar'da ödeme ekranına ulaşır, Ayarlar'da yabidi Premium satırını görür ve sandbox'ta satın alabilir; satın alınca herkes gibi Premium olur.
    - Asistanda aylık 10 mesaj sınırına takılmaz (`me.aiQuota.limit` null, 402 yok); sunucu: `billing.Service.AIQuotaExempt`, `chat.Quota.IsExempt`.
11. **Hesap silme:** Sign in with Apple jetonu Apple'da iptal edilir. Bunun için "Yabidi APNs SIWA" anahtarı (Sign in with Apple yetkili) kullanılır.
12. **Diğer dillere düşüş:** uygulama ve sunucu, desteklemediği dillerde İngilizceye düşer, Türkçeye değil.

## Kurucuya kalan kararlar ve işler
- **Geliştirici hesabı:** bireysel mi, şirket mi (kural 5.1.1(ix) riski)? Taşımanın sonradan maliyeti yüksek. Öneri: yayından önce karar.
- **Hukuki kimlik:** gizlilik politikasında görünecek kimlik ve iletişim; öneri ad soyad ve privacy@yabidi.com. Teksas SB 2420 kontrolü.
  - 27 Eylül: kurucunun kararı koordinatör aracılığıyla geldi: şirket yok, uygulamayı bireysel geliştirici olarak kurucu işletir. Web sitesindeki hukuk metinlerinde taslak bandı ve inceleme notları kalktı; sayfada görünen tek boşluk işletenin adı. Ad ve hukuki iletişim adresi, kurucu kendisi onaylayınca yazılır (web/README.md › Founder TODO). Posta adresi yayımlanmıyor; uygulanacak hukuk maddesi yazılmadı.
- **Google OAuth onay ekranı:** "In production" durumuna alınmalı, yoksa App Review Google ile giriş yapamaz.
- **Canlı sunucu:** satın alınmalı (docs/launch/production.md hazırlanıyor).
- **Resend hesabı:** e-postayla giriş kodları için.
- **E-posta DNS kayıtları:** Cloudflare'de SPF ve DMARC eklenmeli.
- **App Store Connect sözleşmeleri:** Paid Apps sözleşmesi, vergi ve banka bilgileri.

## Güncelleme (kurucu, 27 Eylül 2026 sabah)
- **Asistana belge ekleme v1'e girdi.** "+" menüsünde Fotoğraf çek, Fotoğraf seç ve Dosya seç (PDF dahil) var.
  - Belge telefonda metne çevrilir: görselde Vision, PDF'te PDFKit, taranmış PDF'te sayfa sayfa OCR.
  - Kart numarası (son 4 hane kalır), IBAN, TC kimlik numarası, SSN ve kullanıcının kendi adı telefonda maskelenir. Görsel ve dosya telefondan çıkmaz; Claude'a yalnızca maskelenmiş metin gider.
  - Claude hareketleri onay kartı olarak önerir; kullanıcı onaylamadan hiçbir şey kaydedilmez.
  - **Belge içeriğini saklamayız (kurucu, 27 Eylül 2026):** belgenin maskelenmiş metni sunucuda mesajdan 24 saat sonra silinir (saatlik tur, en geç 25 saat). Bu sürede asistan "devam" deyince kalan satırları önerebilir; sonra belgenin yeniden eklenmesi gerekir. Sohbette belgenin yerinde "silindi" notu kalır. Ayrıntı: api/README.md › Ekler › Saklama.
  - Gecelik yedekler o an 24 saatini doldurmamış belge metinlerini yedeğin saklama süresince taşır (deploy/backup.sh: sunucuda 14 gün, sunucu dışında 30 gün; Hetzner görüntüsü 7 gün). Gizlilik metni buna göre yazılmalı ya da yedek belge metnini dışarıda bırakmalı.
  - Bu, §6'daki "fiş ve ekstre okuma v1'den çıkar" maddesinin yerine geçer. Banka bağlantısı hâlâ v1'de yok.
- **Sesli mod tamamen cihazda kalır** (kurucu). Claude'un ses API'si yok; bulut sesi denemesi iptal edildi.
  - Asistan dili Türkçe, İngilizce ya da Fransızcadır: "Asistan dili" ayarı tanımayı, okuma sesini ve cevap dilini birlikte belirler.
