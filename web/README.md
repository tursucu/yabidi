# yabidi.com

yabidi'nin web sitesi: tanıtım sayfası, gizlilik politikası, kullanım koşulları, destek ve hesap silme sayfaları.
Astro 7 ile statik site; istemci JavaScript'i, çerez, analitik ve üçüncü taraf kaynak yok. Çıktı `dist/`,
Cloudflare Pages'e yüklenir.

| Sayfa | İngilizce (kök) | Türkçe |
| --- | --- | --- |
| Ana sayfa | `/` | `/tr/` |
| Gizlilik politikası | `/privacy` | `/tr/privacy` |
| Kullanım koşulları | `/terms` | `/tr/terms` |
| Destek | `/support` | `/tr/support` |
| Hesap silme | `/delete-account` | `/tr/delete-account` |
| 404 | `/404.html` | `/tr/404.html` |
| Site haritası, robots | `/sitemap.xml`, `/robots.txt` | |

## Çalıştırma

Node 22.12 veya üstü gerekir (Astro 7). Sürüm `.node-version` dosyasında; fnm/nvm bunu okur.

```bash
cd web
npm ci
npm run dev        # http://localhost:4321
npm run build      # dist/
npm run preview    # dist/'i yerelde sunar
```

| Komut | Ne yapar |
| --- | --- |
| `npm run check` | TypeScript ve Astro tür denetimi (`astro check`). |
| `npm run tokens` | Tasarım tokenlarından `src/styles/tokens.css`'i yeniden üretir (`design/scripts/tokens.mjs --web`). |
| `npm run tokens:check` | Web ve iOS token çıktıları güncel mi (yazmadan denetler). |
| `npm run icons` | Favicon ve dokunma ikonlarını `ios/Yabidi/Assets.xcassets/AppIcon.appiconset/AppIcon.png`'den üretir. |
| `npm run og` | Paylaşım görselini (`public/og.png`) logodan üretir. |
| `npm run shots` | `dist/`'ten ana sayfanın tam sayfa ekran görüntüleri → `screenshots/`. |
| `npm run a11y` | axe-core erişilebilirlik denetimi (bütün sayfalar, iki dil, masaüstü/mobil, açık/koyu). |
| `npm run qr` | `APP_STORE_LIVE=true` ile `dist-live/` derler, QR kodunu Apple Vision ile okur (yalnızca macOS). |

`shots`, `a11y` ve `qr` Playwright'ın Chromium'unu kullanır; yoksa yüklü Google Chrome'a düşer
(`npx playwright-core install chromium`). Sunucuya gerek yok: `scripts/serve.mjs` `dist/`'i Cloudflare Pages gibi
sunar (`/privacy` → `privacy.html`, en yakın `404.html`, `public/_headers` başlıkları dahil CSP).

## Ayarlar

| Değişken | Varsayılan | Anlamı |
| --- | --- | --- |
| `APP_STORE_LIVE` | `false` | `false`: rozet, App Store bağlantısı ve QR yok; yerine "Coming soon to the App Store". `true`: Apple'ın resmi rozeti, masaüstünde QR, başlıkta "Get the app" ve sondaki "View yabidi on the App Store". Derleme anında okunur (`astro.config.mjs` › `env.schema`). |

Sabitler `src/config.ts`'te: site adresi, App Store kimliği (`6816498040`), ürün sayfası
(`https://apps.apple.com/app/id6816498040`), e-posta adresleri, hukuk metinlerinin tarihi, en düşük iOS sürümü.

## Yapı

```
web/
  astro.config.mjs        site, build.format 'preserve', compressHTML, APP_STORE_LIVE şeması
  public/                 favicon, ikonlar, og.png, robots.txt, site.webmanifest, _headers, badges/
  src/
    config.ts             site sabitleri
    i18n/                 locales.ts (dil listesi), <dil>.json (metinler), index.ts, routes.ts (adresler, hreflang)
    content/legal/<dil>/  privacy.md, terms.md (hukuk metinleri, Markdown; en ve tr)
    assets/screens/       uygulama ekran görüntüleri: en/ (İngilizce, ABD verisi), tr/ (Türkçe); bkz. README
    data/screens.ts       hangi ekran nerede
    components/           Header, Footer, LanguagePicker, AppStoreCta, QrCode, PhoneScreen, Logo, Icon
    views/                HomePage, LegalPage, SupportPage, DeleteAccountPage, NotFoundPage
    pages/                İngilizce rotalar; [locale]/ diğer diller; sitemap.xml.ts
    styles/               tokens.css (üretilir), global.css
  scripts/                icons, og, serve, screenshots, a11y, qr-check, qr-verify.swift
  screenshots/            ana sayfanın ekran görüntüleri (inceleme için)
```

### Tasarım tokenları

Renk, köşe, boşluk ve yazı ailesi tasarım sisteminden gelir: `design/scripts/tokens.mjs --web` aynı tokenlardan
`src/styles/tokens.css`'i üretir. iOS ve önizleme çıktıları (`design/tokens.css`, colorset'ler, Swift) bu bayraktan
etkilenmez; `node design/scripts/tokens.mjs --check` öncesi ve sonrası aynı (60 dosya, bayt bayt).

- Tema sistemi izler (`prefers-color-scheme`), varsayılan açık. `data-theme="light|dark"` bir öğeyi ve altını zorlar.
- Yazı: sistem fontu (Apple cihazlarda SF Pro / SF Pro Rounded, diğerlerinde Inter, Noto Sans ya da sistem). Web fontu
  indirilmez.
- Tasarım sisteminin kuralları uygulandı: gradyan ve dekoratif renk lekesi yok, kartlar `surface` + 1 px `border`,
  gölge yalnızca yüzen katmanda (dil menüsü, telefon), ekran başına tek birincil düğme, `negative` yalnızca silme için.
- İkonlar `design/system/components/bundle.js` sprite'ından birebir (`src/components/icons.ts`); logo
  `design/system/assets/Logo` ile aynı çizim, renkler tokenlardan.

### Diller

- İngilizce kökte, diğer diller `/<dil>/` altında. Dil listesi ve durumları `src/i18n/locales.ts`'te:
  en ve tr yayında; fr, de, es, it, nl hazır ama kapalı (`enabled: false`).
- Her dilin metni `src/i18n/<dil>.json`. Kaynak `en.json`; yayındaki bir dilde eksik anahtar varsa derleme durur.
- **Yeni dil:** `en.json`'u `<dil>.json` olarak çevir → `locales.ts`'te `enabled: true` → Apple'ın o dildeki rozetini
  `public/badges/app-store-black-<dil-ülke>.svg` olarak ekle ve `AppStoreCta.astro` › `BADGES`'e genişliğini yaz.
  Sayfalar (`src/pages/[locale]/`), dil seçici, hreflang ve site haritası kendiliğinden güncellenir.
- Hukuk metinleri Markdown: `src/content/legal/<dil>/<belge>.md`; İngilizce ve Türkçe hazır. Çevrilmemiş dilde sayfa
  İngilizce metni gösterir, üstünde dilin kendi notu durur (`legal.untranslatedText`), kanonik adresi İngilizce sayfadır
  ve site haritasına girmez. Çevirince `src/i18n/routes.ts` › `LEGAL_TRANSLATIONS`'a dili ekle: sayfa kendi kanonik
  adresini alır, hreflang ve site haritasına girer.
- Türkçe hukuk metinleri resmî "siz" hitabıyla yazılır (hukuk ve KVKK metinlerinin alışılmış dili); sitenin geri kalanı
  "sen" der. İngilizce metin değişince Türkçesi aynı commit'te güncellenir; ikisi aynı `SITE.legalUpdated` tarihini
  gösterir.
- Repo kökündeki `i18n/` (uygulama çevirileri) gelince bu JSON dosyaları aynı çeviri akışına alınabilir; biçim düz
  anahtar-değer, `{minIOS}` gibi yer tutucular çevrilmez.

### Görseller

- **App Store rozeti:** Apple'ın resmi "Download on the App Store" siyah rozeti; İngilizce (`en-us`) ve Türkçe (`tr-tr`)
  SVG. Kaynak: Apple Marketing Tools, `https://toolbox.marketingtools.apple.com/api/v2/badges/download-on-the-app-store/black/<dil-ülke>`
  (26 Eylül 2026'da indirildi; `https://toolbox.marketingtools.apple.com/app-store/`). Dosyalar değiştirilmedi.
  Uyulan kurallar (App Store Marketing Guidelines): yalnızca resmi çizim, değiştirilmez, döndürülmez, canlandırılmaz;
  tercih edilen siyah rozet; ekranda 54 px (en az 40 px); çevresinde yüksekliğinin dörtte biri kadar boşluk; sayfada tek
  rozet (başlıktaki ve sondaki bağlantılar yazıdır); "App Store" çevrilmez; Apple markaları için alt bilgide ibare
  (credit line). Rozet lisansı yalnızca App Store'da indirilebilen uygulama için geçerli olduğundan `APP_STORE_LIVE=false`
  iken rozet ve QR hiç gösterilmez. Ön sipariş açılırsa Apple'ın "Pre-order on the App Store" rozeti ayrıca indirilir.
- **QR kodu:** derleme anında satır içi SVG (`uqr`, MIT, bağımlılıksız): `https://apps.apple.com/app/id6816498040`,
  sürüm 3, hata düzeltme M, 4 modül sessiz alan, beyaz zemin üzerinde koyu modül (koyu temada da), modül başına 4 px.
  `npm run qr` bu kodu sayfanın ekran görüntüsünden Apple Vision ile okur (iPhone kamerasının algılayıcı ailesi):
  İngilizce ve Türkçe, açık ve koyu temada ✓.
- **Uygulama ekranları:** sayfa diline göre iki set: İngilizce sayfada İngilizce arayüz ve ABD örnek verisi, Türkçe
  sayfada Türkçe arayüz ve Türkiye örnek verisi (`src/data/screens.ts`). Ekranlar sekme çubuğunun üstünden kesilir;
  telefonun alt kenarı yoktur, CSS maskesiyle alta doğru solar (renk gradyanı değil, saydamlık). Nasıl çekildikleri,
  para birimi denetimi ve yeniden üretme `src/assets/screens/README.md`'de (`ios/scripts/appstore-shots.sh … --web`).
- **İkonlar:** `apple-touch-icon.png` (180), `icon-192/512.png` (manifest), `favicon.ico` (16/32/48) ve `favicon-32.png`
  uygulama ikonundan (`AppIcon.png`) üretilir; favicon köşeleri yuvarlatılmış, dokunma ikonu köşesiz (iOS yuvarlar).
- **Paylaşım görseli:** `public/og.png` 1200 × 630, `primary` zemin üstünde beyaz logo; yazı yok (yazı tipi lisansı ve
  dil farkı derdi olmasın). Bütün diller aynı görseli kullanır.

### SEO ve paylaşım

Her sayfada başlık, açıklama, kanonik adres, hreflang (en, tr, x-default), Open Graph ve Twitter kartı,
`<meta name="apple-itunes-app" content="app-id=6816498040">` (Safari Smart App Banner; uygulama kullanıcının App Store
ülkesinde yayında değilse Safari göstermez), favicon, dokunma ikonu ve manifest var. `robots.txt` her şeye izin verir ve
`sitemap.xml`'i gösterir; 404 sayfaları `noindex`.

## Doğrulama (26–27 Eylül 2026)

- **Derleme:** `npm run build` uyarısız; 12 sayfa + `sitemap.xml`. `npm run check`: 0 hata, 0 uyarı. Görseller AVIF ve WebP, 300/600/900 px; ilk ekranın
  telefonu 600 px WebP ≈ 41 kB (AVIF ≈ 33 kB). HTML'de satır içi stil ve betik yok; CSP (`public/_headers`) ihlali yok.
- **Ekran görüntüleri:** `screenshots/home-{desktop,mobile}-{light,dark}.png` (bugünkü "Coming soon" hali) ve
  `screenshots/home-desktop-{light,dark}-live.png` (`APP_STORE_LIVE=true`: rozet + QR). Masaüstü 1440 px (1x), mobil
  375 px (2x).
- **Yatay taşma:** 320, 375, 414, 768 ve 1024 px genişlikte hiçbir sayfada yatay kaydırma yok.
- **QR:** Apple Vision dört durumda da `https://apps.apple.com/app/id6816498040` okudu.
- **Erişilebilirlik (axe-core 4.13, WCAG 2.0/2.1/2.2 A ve AA + best-practice):** 12 sayfa × masaüstü/mobil × açık/koyu
  = 48 denetim, **0 ihlal**. SSS cevapları açılarak denetlendi.
  - "Elle bak" (incomplete) olarak yalnızca mobil ana sayfada galerinin ekran dışına kaymış 4 alt yazısı kaldı (axe
    zemin rengini hesaplayamıyor). Aynı renk çifti (`text-secondary` / `bg`) açıkta 5,77:1, koyuda 7,87:1 — geçer.
  - Token kontrastları (açık / koyu): metin/zemin 16,74 / 16,14; ikincil metin/zemin 5,77 / 7,87; ikincil metin/kart
    6,13 / 7,30; bağlantı (`primary`)/zemin 5,08 / 7,11; düğme yazısı/`primary` 5,40 / 7,11; `primary`/`primary-soft`
    4,65 / 5,40. Hepsi AA (4,5:1) üstü.
  - Elle: her sayfada `header`, `nav` (etiketli), `main`, `footer` bölgeleri; "Skip to content" bağlantısı; sayfa başına
    tek `h1` ve sıralı başlıklar; `lang` (çevrilmemiş bir dilde gösterilen İngilizce hukuk metni `lang="en"`); görünür
    odak halkası; SSS ve dil menüsü klavyeyle açılan `<details>`; yatay kayan galeri klavyeyle odaklanır;
    `prefers-reduced-motion`'da geçişler ve yumuşak kaydırma kapanır; dokunma alanları en az 44 px; renk tek başına anlam
    taşımaz.
- **27 Eylül 2026, hukuk metinleri:** taslak bandı kaldırıldı, Türkçe gizlilik politikası ve kullanım koşulları eklendi
  (`/tr/privacy`, `/tr/terms`: kanonik adres kendisi, hreflang en/tr/x-default, site haritasında). `npm run build` 12
  sayfa, `npm run check` 0 hata, `npm run a11y` 48 denetim 0 ihlal; `dist/`'te "Draft", "pending legal", "taslak",
  "hukuk incelemesi" geçmiyor.

## Yayına alma: Cloudflare Workers (yeni arayüz, tercih edilen)

Cloudflare'in "Import a repository" akışı artık Workers'a (statik dosyalar) kurar. Ayarlar `wrangler.jsonc`'de:
dist/ yayınlanır, `/privacy` → `privacy.html`, bulunamayan sayfa → `404.html`, `_headers` geçerlidir.

- Project name: `yabidi` (wrangler.jsonc'deki `name` ile aynı olmalı)
- Advanced settings › Path (kök klasör): `web`
- Build command: `npm ci && npm run build`
- Deploy command: `npx wrangler deploy` (varsayılan); önizleme: `npx wrangler versions upload` (varsayılan)
- Build variables: `NODE_VERSION` = `22`, `APP_STORE_LIVE` = `false`
- API token: "Create new token" (otomatik)
- Alan adı: Worker › Settings › Domains & Routes › Add › Custom domain › `yabidi.com` ve `www.yabidi.com`
  (bölge Cloudflare'de olmalı, aşağıdaki DNS adımı).

## Yayına alma: Cloudflare Pages

Hesap kurucu tarafından açılır; bu depo hiçbir şey dağıtmaz.

1. **Cloudflare hesabı:** dash.cloudflare.com'da hesap aç (Free plan yeter).
2. **Pages projesi:** Workers & Pages › Create › Pages › Connect to Git › GitHub'da `tursucu/yabidi`
   (Cloudflare GitHub uygulamasına yalnızca bu depoyu ver).
   - Production branch: `main`
   - Framework preset: Astro
   - Root directory: `web`
   - Build command: `npm run build`
   - Build output directory: `dist`
   - Environment variables (Production ve Preview): `NODE_VERSION` = `22` (`.node-version` da var), `APP_STORE_LIVE` =
     `false`. Uygulama yayına girince Production'da `true` yapıp yeniden dağıt; `npm run qr` ile yerelde denetle.
   - Build watch paths › Include: `web/*` (iOS ve API commit'leri siteyi yeniden derlemesin).
   - `public/_headers` güvenlik başlıklarını ve `/_astro/*` önbelleğini, `404.html` dosyaları bulunamayan sayfaları
     Cloudflare'de kendiliğinden ayarlar. Pages `/privacy.html`'i `/privacy`'ye yönlendirir; sitedeki bütün bağlantılar
     zaten uzantısız.
3. **Alan adı:** Pages projesi › Custom domains › `yabidi.com` ve `www.yabidi.com`. Kök alan adı (apex) için
   `yabidi.com` bölgesinin Cloudflare'de olması (ad sunucularının Cloudflare'e taşınması) gerekir; aşağıdaki DNS adımına
   bak. `www` → `yabidi.com` 301 yönlendirmesi: Rules › Redirect Rules.
4. SSL/TLS › Edge Certificates: "Always Use HTTPS" açık. Cloudflare Web Analytics açılırsa CSP ve gizlilik politikası
   güncellenmeli (bugün analitik yok).

### DNS'i Namecheap'ten Cloudflare'e taşıma

Bugün `yabidi.com` DNS'i Namecheap'te; e-posta Google Workspace'te, `test.yabidi.com` Hetzner test sunucusunda.
Ad sunucusu değişince Namecheap'teki kayıtlar geçersiz olur; **önce her kayıt Cloudflare'e kopyalanır, sonra ad
sunucusu değiştirilir.**

1. Namecheap › Domain List › yabidi.com › Advanced DNS'teki bütün kayıtların listesini al (ekran görüntüsü yeter).
2. Cloudflare › Add a site › `yabidi.com`. Cloudflare kayıtları tarar; listeyi Namecheap'tekiyle tek tek karşılaştır,
   eksikleri elle ekle:
   - **MX (Google Workspace):** Namecheap'te ne varsa aynen (yeni kurulumda genelde tek kayıt: `@` → `smtp.google.com`,
     öncelik 1; eski kurulumda `ASPMX.L.GOOGLE.COM` 1, `ALT1/ALT2` 5, `ALT3/ALT4` 10).
   - **SPF (TXT, `@`):** ör. `v=spf1 include:_spf.google.com ~all`. Tek SPF kaydı olmalı; Resend eklenince kendi
     alt alan adında (`send`) ayrı SPF kullanır, kök kayda dokunmaz.
   - **DKIM (TXT):** `google._domainkey` (Google Admin › Apps › Gmail › Authenticate email'deki değer). Resend
     açılınca `resend._domainkey` ve `send` kayıtları da (`api/README.md` › Resend).
   - **DMARC (TXT, `_dmarc`)**, **Google site doğrulama (TXT)** ve varsa **CAA** kayıtları aynen. CAA varsa Let's Encrypt
     (Caddy) ve Cloudflare'in sertifika sağlayıcılarına izin vermeli.
   - **`test` (A):** Hetzner test sunucusunun IPv4'ü (Namecheap'teki değer; IP repoya yazılmaz). **Proxy kapalı
     ("DNS only", gri bulut) olmalı:** Caddy sertifikasını kendisi alır, uygulama `X-Yabidi-Key` başlığıyla doğrudan
     konuşur ve API hız sınırları istemcinin gerçek IP'sini görmelidir. Canlıda `api` kaydı da aynı şekilde DNS only.
   - AAAA ekleme (`deploy/README.md` › DNS). Namecheap'in park ya da URL yönlendirme kayıtları taşınmaz.
3. Namecheap'te DNSSEC açıksa önce kapat.
4. Namecheap › Nameservers › Custom DNS › Cloudflare'in verdiği iki ad sunucusu. Yayılma birkaç saati bulabilir.
5. Denetle: `dig MX yabidi.com +short`, `dig TXT yabidi.com +short`, `dig +short test.yabidi.com`; bir dış adresten
   e-posta gönder ve al; `curl -s -H "X-Yabidi-Key: …" https://test.yabidi.com/healthz`.
6. İstersen Cloudflare'de DNSSEC'i açıp DS kaydını Namecheap'e gir.

### App Store Connect

| Alan | Değer |
| --- | --- |
| App Privacy › Privacy Policy URL (zorunlu) | `https://yabidi.com/privacy` |
| App Privacy › User Privacy Choices URL (isteğe bağlı) | `https://yabidi.com/delete-account` |
| Version › Support URL (zorunlu) | `https://yabidi.com/support` |
| Version › Marketing URL (isteğe bağlı) | `https://yabidi.com` |
| Türkçe yerelleştirme | `https://yabidi.com/tr/support`, `https://yabidi.com/tr/privacy`, `https://yabidi.com/tr/` |

- Abonelik olan uygulamalar açıklamada ya da metadata'da gizlilik politikası ve kullanım koşulları (EULA) bağlantısı
  ister (kural 3.1.2): Terms of Use bağlantısı `https://yabidi.com/terms`. Özel EULA kullanılmayacaksa Apple'ın standart
  EULA'sı da seçilebilir; `/terms` Apple'ın istediği asgari maddeleri (bölüm "Apple") içerir.
- Hesap silme uygulamada (kural 5.1.1(v)); `https://yabidi.com/delete-account` App Review notlarında ve ileride Google
  Play'in "hesap silme bağlantısı" alanında kullanılabilir.

## Founder TODO / legal review

27 Eylül 2026'dan beri sayfalarda taslak bandı ve inceleme notu yok (kurucu: "şu an engel yok"); metinler bir avukata
gösterilmedi. Sayfada sarı `TODO(…)` işaretiyle görünen tek boşluk veri sorumlusu ve sözleşme tarafının adı: gizlilik ›
Who we are / Biz kimiz ve koşulların ilk paragrafı, iki dilde (4 yer). Kimlik kararı kurucudan koordinatör aracılığıyla
geldi; kişisel ad ve e-postanın herkese açık metne yazılması kurucunun kendi onayını bekliyor. Posta adresi yazılmadı,
uygulanacak hukuk maddesi yalnızca tüketici korumasını söylüyor; ikisi de sayfada işaretsiz ve aşağıda açık. Diğer
maddeler sayfada görünmez; kapandıkça iki dilde de güncellenir.

**E-posta**
- [ ] `support@yabidi.com` ve `privacy@yabidi.com`'u Google Workspace'te takma ad olarak aç (Admin › Users ›
  mehmet.tursucu › Alternate email addresses). Gelen kutusuna düştüğünü dene; istenirse Gmail'de "Send mail as" ile bu
  adreslerden cevap ver.
- [ ] Apple ile girişte "E-postamı Gizle" seçenlerin relay adreslerine destekten yazılacaksa gönderen adresleri Apple
  Developer › Sign in with Apple for Email Communication'a kaydet.

**Kurucu kararları**
- [x] En düşük yaş 18 (docs/decisions/launch-v1.md §3; gizlilik › Children, koşullar › Who can use). App Store yaş
  derecelendirmesi 18+.
- [ ] Şirket: kurucunun kararı (27 Eylül, koordinatör aracılığıyla) şirket yok, bireysel geliştirici. Metinlerdeki veri
  sorumlusu ve sözleşme tarafı adı kurucu onaylayınca yazılır (docs/decisions/markets-and-localization.md › Hukuk ve
  mağaza).
- [ ] "Reklam yok, veri satışı yok": ana sayfa (Your data, your call) ve gizlilik politikası bunu söylüyor; uygulamanın
  kendi gizlilik metni de aynı şeyi söylüyor. Sayfadaki "confirm" işareti kaldırıldı (uygulamada reklam ve üçüncü taraf
  SDK'sı yok); onayla.
- [ ] Fiyatlar: sitede fiyat yok; SSS "fiyatı App Store'da görürsün" diyor. Fiyat eklenirse ülkelere göre App Store
  fiyatlarıyla eş tutulmalı.
- [ ] Planlar: SSS ücretli Bireysel planın "daha çok asistan mesajı" verdiğini söylüyor (ücretsiz planda aylık sınır var,
  `FREE_AI_MESSAGES_PER_MONTH`). Plan içeriği değişirse güncelle.
- [ ] Saklama süreleri. Politika bugün şunu söylüyor: sohbet geçmişi kullanıcı silene kadar; sunucu günlükleri
  "otomatik döner, kısa süre saklanır" (`deploy/docker-compose.prod.yml`: 10 MB × 5 dosya, boyuta göre); destek
  e-postaları "talebi cevaplamak ve takip etmek için gerektiği süre". Sabit süre istenirse iki dilde de güncelle.
- [ ] Belge ekleri: politika "maskelenmiş belge metni sunucularda en geç 24 saat sonra silinir, gecelik yedeklerde en
  çok 30 gün kalabilir; asistanın cevapları ve belgeden önerdiği hareketler sohbet geçmişinde kalır" diyor (iki dil).
  Sunucudaki silme işi saatte bir çalışıyor (metin en geç ~25 saatte gider); "24 saat" sözü tam tutsun istenirse işin
  eşiği 23 saate çekilir. Silme işi canlıda çalışmadan site yayına alınmamalı.

**Sitenin söylediği, yayından önce uygulamada doğrulanması gerekenler**
- [ ] Asistan başlığında "yapay zeka" etiketi, ilk mesajdan önce onay ekranı, her cevapta "Bildir" (docs/README.md ›
  Sohbet politikası; `main`'deki iOS'ta henüz görmedim).
- [ ] Uygulamada asistan hafızasını görme/silme ve sohbet geçmişini silme ekranı (API'de var, iOS arayüzünde henüz yok).
- [ ] "Finans verin telefonunda saklanmaz" (docs/decisions/data-on-server.md): canlı sürümde yalnızca giriş token'ı.
- [ ] Hatırlatmaların uygulama kapalıyken gelmesi: canlıda APNs anahtarı gerekir.
- [ ] Hesap silme adımlarının İngilizce düğme adları (sayfada "isimler küçük farklılık gösterebilir" notu var; İngilizce
  arayüz gelince kaldır).
- [ ] Apple ile girişte hesap silinince Apple token iptali (App Store bunu ister; `api/README.md` › Açık konular).
- [ ] Profil fotoğrafı: gizlilik politikası "eklersen profil fotoğrafı" diyor; özellik yoksa ya da farklıysa güncelle.
- [ ] Belge ekleri: politikadaki maskeleme listesi (kart numarası son 4 hane kalır, IBAN ülke kodu ve son 4 karakter
  kalır, T.C. kimlik, SSN, SIN, e-posta, profildeki ad soyad) `spec/document-masking.json` ile aynı kalmalı. ABD ve
  Kanada banka hesap numaraları (IBAN değil), adresler ve telefonlar maskelenmez; politika bunu söylüyor.

**Hukuk (`src/content/legal/en/`, `tr/`)**
- [x] Taslak bandı kaldırıldı (`legal.draftTitle/draftText` ve `LegalPage.astro`), tarih 27 Eylül 2026, Türkçe gizlilik
  politikası ve kullanım koşulları eklendi (27 Eylül 2026).
- [x] Asistana belge ekleme (fiş ve ekstre okuma): iki belge, iki dil ve ana sayfa SSS'si güncellendi (27 Eylül 2026).
- [ ] Veri sorumlusu ve sözleşme tarafının adı (iki belgede, iki dilde; sayfada işaretli). Şirket yoksa "Who we are"
  paragrafı kişiye göre yazılır (veri sorumlusu gerçek kişi; Kanada'da "organization" yerine kişi) ve gizlilik
  iletişim adresi netleşir (bugün `privacy@yabidi.com`, `SITE.email.privacy`).
- [ ] Posta adresi: yazılmadı. KVKK başvurusu için yazılı yol ve GDPR md. 13 iletişim bilgisi açısından gerekip
  gerekmediğine bak.
- [ ] AB temsilcisi (GDPR md. 27), Birleşik Krallık temsilcisi, Türkiye'de veri sorumlusu temsilcisi (KVKK/VERBİS),
  Quebec'te kişisel bilgilerden sorumlu kişi: gerekiyorsa "Who we are" / "Biz kimiz" bölümüne eklenir (sayfadaki not
  kaldırıldı; kimlik kararına bağlı).
- [ ] İşleyenler: politika barındırma, e-posta gönderimi ve web sitesi barındırmayı kategoriyle anıyor (adı ve yeri
  yazılmadı; bugünkü plan Hetzner, Resend, Cloudflare). Abonelik Apple satırında; ayrı abonelik sağlayıcısı satırı
  kaldırıldı (RevenueCat kullanılmıyor, docs/decisions/pricing-and-subscriptions.md). Anthropic: politika "veri işleme
  sözleşmesi kapsamında" diyor; ticari koşullarla doğrula (DPA, modeli eğitmeme, saklama süresi, aktarım dayanağı).
- [ ] Yurt dışına aktarım dayanakları (SCC, UK IDTA, KVKK standart sözleşme ve Kurum'a bildirim) sağlayıcı başına.
  Politika KVKK için hem "hukukun gerektirdiği yerde açık rıza" hem "Kurum'a bildirilen standart sözleşme" diyor;
  hangisine dayanılacağı netleşmeli. VERBİS kaydı gerekiyor mu.
- [ ] Hukuki dayanak tablosu, ABD eyalet hakları bölümü (CCPA eşikleri), Kanada ve Quebec bölümleri. Quebec için
  Fransızca hukuk metinleri (fr-CA mağazası var, sitenin Fransızcası kapalı).
- [x] Yedek saklama: politika ve hesap silme sayfası "yedeklerdeki kopyalar en geç 30 gün içinde silinir" diyor
  (27 Eylül 2026; sunucuda 14 gün `deploy/backup.sh` › `RETENTION_DAYS`, sunucu dışı kopya 30 gün
  `BACKUP_REMOTE_RETENTION_DAYS`, Hetzner görüntüleri 7 gün). Süreler değişirse iki dilde politikayı ve
  `DeleteAccountPage.astro` › `BACKUP_DAYS`'i güncelle.
- [ ] Koşullar: uygulanacak hukuk ve yetkili mahkeme/tahkim, toplu dava feragati (sayfadaki işaret kaldırıldı; madde
  bugün yalnızca tüketicinin kendi ülkesinin emredici hukukunu ve mahkemelerini söylüyor); sorumluluk üst sınırı ("son
  12 ayda ödenen tutar", sayfadaki işaret kaldırıldı).
- [ ] Banka bağlantısı gelince iki belgeyi, iki dilde, ve ana sayfa SSS'sini güncelle.

**Görseller**
- [x] İngilizce sayfada İngilizce arayüz ve ABD örnek verisi, Türkçe sayfada Türkçe arayüz ve Türkiye verisi
  (27 Eylül 2026, `src/assets/screens/en/`, `tr/`).
- [ ] Örnek verideki gerçek banka ve marka adları için hukuk görüşü ya da kurgusal adlar.
- [ ] Uygulama yayına girince `APP_STORE_LIVE=true` (Cloudflare) ve yeniden dağıt.

**Cloudflare ve DNS**
- [ ] Cloudflare hesabı, Pages projesi, alan adları, DNS taşıma: yukarıdaki adımlar.

## Tasarım için kurucuya sorular

1. **Başlık:** "See where your money goes. Decide where it goes next." / "Paranın nereye gittiğini gör. Nereye
   gideceğine sen karar ver." Kararın kullanıcıda olduğunu (tavsiye yok) vurguluyor. Başka bir cümle ister misin?
2. **Hero görseli:** tek telefon (Özet ekranı). İki telefon üst üste (ör. Özet + Asistan) daha canlı durur ama daha
   kalabalık.
3. **Rozet rengi:** Apple'ın tercih ettiği siyah rozet iki temada da kullanılıyor; koyu temada beyaz rozet de kurallara
   uygun (sayfada tek rozet olduğu için).
4. **QR:** yalnızca geniş ekranda (≥ 1024 px) ve yalnızca uygulama yayındayken rozetin yanında. Yayından önce QR yok.
5. **Galeri:** Hareketler, Bütçe, Hedefler, Borçlar, Rapor. Hesaplar ekranı örnek veride "banka bağlantısı koptu" bandı
   gösterdiği için alınmadı; İngilizce görüntülerde eklenebilir.
6. **Tema:** site telefonun/bilgisayarın temasını izliyor, elle tema düğmesi yok. İstersen eklenir (küçük bir betik
   gerekir).
7. **Yazı tipi:** web fontu yok (hız ve gizlilik). Apple dışı cihazlarda Inter yüklüyse Inter, değilse sistem fontu
   görünür; her yerde aynı görünsün istenirse Inter siteye gömülebilir (~100 kB).
8. **Bekleme listesi:** "Coming soon" döneminde e-posta toplama yok (sunucu ve ek gizlilik yükü gerekir). İstenirse
   eklenebilir.
9. **Paylaşım görseli:** mavi zemin üzerinde logo; ekran görüntüsü ya da slogan eklenebilir.
