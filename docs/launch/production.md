# Canlı sunucu: api.yabidi.com (adım adım)

Bu belge canlı sunucunun ilk kurulumu ve lansman günüdür. Kurucu hesap açar, satın alır, DNS ve Apple işlerini yapar. Lider sırları üretir, kurar ve doğrular. Her adımın başında kimin yapacağı yazar.

- Test sunucusu (`test.yabidi.com`, Helsinki, `APP_ENV=staging`) olduğu gibi kalır; canlı ayrı bir sunucudur.
- Test verisi canlıya taşınmaz: canlı boş veritabanıyla açılır.
- Karar belgeleri: [markets-and-localization](../decisions/markets-and-localization.md) (§5 sunucunun yeri), [auth-and-notifications](../decisions/auth-and-notifications.md), [pricing-and-subscriptions](../decisions/pricing-and-subscriptions.md), [launch-v1](../decisions/launch-v1.md).
- İnceleme hesabı ve App Review notları: [app-review.md](app-review.md) §4 ve §5.
- Paket ayrıntısı: [deploy/README.md](../../deploy/README.md); API ayarları: [api/README.md](../../api/README.md).

**Sır kuralı.** Gerçek değerler yalnızca `~/yabidi-secrets` altında durur, repoya girmez. Ortam dosyası kabukta açılmaz (`source` ya da `.` yok). Tek bir değer gerektiğinde `sed -n 's/^ANAHTAR=//p' dosya` ile okunur ve komuta ortam değişkeni olarak verilir; ekrana, sohbete ya da günlüğe yazılmaz.

## Sıra

1. Sunucuyu satın al (kurucu)
2. SSH anahtarı (kurucu)
3. Cloudflare'de `api` kaydı, DNS only (kurucu)
4. Sunucu kurulumu: `server-setup.sh` (lider)
5. Ortam dosyası ve sırlar (lider)
6. Resend (kurucu, sonra lider)
7. SPF ve DMARC (kurucu)
8. Apple anahtarı: APNs ve Sign in with Apple (kurucu, sonra lider)
9. Anthropic anahtarı (kurucu)
10. İnceleme hesabı (kurucu ve lider)
11. Kurulum: `deploy.sh` (lider)
12. Doğrulama (lider)
13. App Store Server Notifications (kurucu)
14. iOS derlemesini canlıya çevirme (lider)
15. Sunucu dışı yedek (lider)
16. Lansman günü kontrol listesi

## 1. Sunucuyu satın al (kurucu)

**Öneri:** Hetzner Cloud, **Ashburn, VA (US East)**, paylaşımlı AMD vCPU, **CPX21 ya da yeni nesil karşılığı CPX22** (2–3 vCPU, 4 GB RAM, 80 GB NVMe), **Ubuntu 24.04**.

Neden:
- **ABD doğusu:** ilk pazar ABD ve Kanada. Uygulama her ekranda sunucuya gider, gecikme doğrudan hissedilir.
  - ABD ve Kanada'dan yaklaşık 10–40 ms; Türkiye'den 130–150 ms, kabul edilebilir.
  - Karar önerisi bu: markets-and-localization §5.
- **4 GB RAM:** MongoDB, API ve Caddy'ye yeter. Sunucuda Go derlemesi de yapılır (`docker compose up --build`); 2 GB'ta derleme sırasında sıkışır. `server-setup.sh` ayrıca 2 GB takas açar.
- **CPX (AMD, x86):** Hetzner'in ABD konumlarında yalnızca CPX ve CCX serileri var; CX ve ARM (CAX) yok. x86, imajlarda sürpriz çıkarmaz.
- **Ubuntu 24.04 LTS:** 2029'a kadar destek. `server-setup.sh` 24.04'te denenmiştir. MongoDB varsayılanı test sunucusundaki gibi `mongo:7.0` kalır: sürümler eşit olur, çekirdek güncellemesinde de açılır.
- **Fiyat:** Hetzner 15 Haziran 2026'da fiyatları artırdı; ABD konumları AB'den pahalı ve trafik payı daha az (birkaç TB, bize fazlasıyla yeter). Güncel aylık ücreti Console'da gör.

Hetzner Console:
1. Proje: test sunucusunun projesi (yabidi) ya da yeni bir proje.
2. **Add Server:**
   - Location: **Ashburn, VA**.
   - Image: **Ubuntu 24.04**.
   - Type: **Shared vCPU › x86 (AMD) › CPX21** (listede yoksa **CPX22**).
   - Networking: Public IPv4 ve IPv6 açık.
   - SSH keys: `yabidi_hetzner` (2. adım). Parola verme.
   - **Backups: açık.** Hetzner her gün sunucunun görüntüsünü alır, 7 gün saklar; ücret sunucu fiyatının %20'si. Kendi Mongo yedeğimize ek güvencedir (15. adım).
   - Name: `yabidi-prod-ash`.
3. Sunucunun **IPv4** adresini not et; lidere ilet (repoya yazılmaz).

## 2. SSH anahtarı (kurucu)

Test sunucusundaki anahtar (`~/.ssh/yabidi_hetzner`) canlıda da kullanılır; `deploy.sh` onu varsayılan alır.
- Anahtar Hetzner projesinde zaten varsa 1. adımda seçmen yeter.
- Yeni projede: Security › SSH keys › Add SSH key › `~/.ssh/yabidi_hetzner.pub` içeriği.
- Ayrı anahtar istenirse: `ssh-keygen -t ed25519 -f ~/.ssh/yabidi_prod -C yabidi-prod`. Bu durumda `deploy.sh` ve `ssh` komutlarının başına `SSH_KEY=~/.ssh/yabidi_prod` eklenir.

Deneme (sunucu açıldıktan bir dakika sonra):

```bash
ssh -i ~/.ssh/yabidi_hetzner root@<IP> 'uname -r && lsb_release -ds'
```

## 3. DNS: Cloudflare'de `api` kaydı (kurucu)

Cloudflare › yabidi.com › DNS › Records › **Add record**:

| Type | Name | IPv4 address | Proxy status | TTL |
|---|---|---|---|---|
| A | `api` | sunucunun IPv4'ü | **DNS only** (gri bulut) | Auto |

**Proxy status mutlaka DNS only olmalı.** Cloudflare yeni A kaydında turuncu bulutu (Proxied) varsayılan seçer; tıklayıp griye çevir. Nedenleri:
- Sertifikayı Caddy kendisi alır (Let's Encrypt); vekil araya girince doğrulama ve TLS bozulur.
- IP'ye göre hız sınırları (giriş, kod istekleri) gerçek istemci adresiyle çalışır. Vekilde herkes Cloudflare'in birkaç adresinden gelir ve sınırlar ortak kovaya düşer.
- Sohbet akışı (NDJSON) satır satır gider; vekil tamponlayabilir ve 100 saniyede keser.

`deploy.sh` alan adı Cloudflare'in adreslerine çözülürse durur ve bunu söyler.

- **AAAA (IPv6) kaydı ekleme.** Docker ağında IPv6 kapalı; IPv6 istemciler tek bir iç adresten görünür ve hız sınırları yine tek kovada toplanır.
- `test` kaydı da DNS only olmalı (Namecheap'ten Cloudflare'e taşınırken aynı ayar).

Denetim (birkaç dakika sürebilir):

```bash
dig +short api.yabidi.com        # sunucunun IPv4'ü; 104.x ya da 172.6x gibi Cloudflare adresi değil
```

## 4. Sunucu kurulumu (lider)

Repodan, bir kez:

```bash
ssh -i ~/.ssh/yabidi_hetzner root@<IP> 'AUTO_REBOOT=07:00 bash -s' < deploy/server-setup.sh
```

- Güncellemeler, otomatik güvenlik güncellemeleri, ufw (22, 80, 443), fail2ban, yalnızca anahtarla SSH, takas, Docker, `/opt/yabidi` düzeni ve gecelik yedek (03:30 UTC).
- `AUTO_REBOOT=07:00`: güncelleme yeniden başlatma isterse 07:00 UTC'de (New York 03:00, Los Angeles 00:00, İstanbul 10:00). Nadiren olur, yaklaşık bir dakika sürer.
- Tekrar çalıştırmak güvenlidir. Ayrıntı: deploy/README.md §3.

## 5. Ortam dosyası ve sırlar (lider)

Canlının ortam dosyası `~/yabidi-secrets/prod/compose.env`'dir (test sunucusununki `~/yabidi-secrets/test/compose.env`). Hem `deploy.sh` hem `ios/scripts/testflight.sh` bu dosyayı okur.

```bash
mkdir -p ~/yabidi-secrets/prod && chmod 700 ~/yabidi-secrets/prod
cp deploy/.env.production.example ~/yabidi-secrets/prod/compose.env
chmod 600 ~/yabidi-secrets/prod/compose.env
```

Örnek dosyada canlının sabit değerleri hazır: `DOMAIN=api.yabidi.com`, `APP_ENV=production`, `FREE_AI_MESSAGES_PER_MONTH=10`, `MIN_APP_VERSION=1.0`, `SUPPORT_URL=https://yabidi.com/support`. Sırları yeni üret; test sunucusunun hiçbir sırrını kullanma. Değeri üreten komutun çıktısını doğrudan dosyaya yazmak için metin düzenleyicide yapıştır; sohbete ya da ekran görüntüsüne koyma.

| Değişken | Nasıl | Not |
|---|---|---|
| `CLIENT_KEY` | `openssl rand -hex 32` | Canlı iOS derlemesine girer (14. adım). |
| `MONGO_ROOT_USER` | ör. `yonetici` | Harf, rakam, `_`. |
| `MONGO_ROOT_PASSWORD`, `MONGO_APP_PASSWORD` | `openssl rand -hex 32` | Ayrı değerler. |
| `MONGO_APP_USER` | ör. `yabidi` | |
| `JWT_SECRET` | `openssl rand -base64 48` | Zayıf sırla sunucu açılmaz. Değişirse `REVIEW_ACCOUNTS` yeniden üretilir. |
| `TOKEN_ENCRYPTION_KEY` | `openssl rand -base64 32` | Apple yenileme token'larını şifreler. **Bir kez üret, hiç değiştirme**: değişirse saklanan token'lar açılmaz, silinen hesapların Apple jetonu iptal edilemez. |
| `GOOGLE_CLIENT_IDS` | `api/.env.example`'daki değer | Gizli değil. |
| `OTP_TEST_CODE` | **boş** | Canlıda doluysa sunucu açılmaz. |

Geri kalanlar (Resend, Apple, Anthropic, inceleme hesabı) aşağıdaki adımlarda doldurulur.

## 6. E-posta: Resend (kurucu, sonra lider)

Giriş kodları Resend ile gider. Resend yoksa canlıda `/v1/config` `email:false` döner, uygulama e-postayla girişi gizler; **inceleme hesabı da e-postayla girdiği için App Review giremez.** Bu adım incelemeye göndermeden önce bitmeli.

1. **Hesap:** resend.com'da kurucunun Google Workspace adresiyle hesap aç.
2. **Alan adı:** Domains › **Add Domain**:
   - Domain: `yabidi.com`.
   - Region: **North Virginia (us-east-1)**; sunucu da ABD doğusunda.
   - Advanced options › Custom Return Path: **`send`** (varsayılan). Resend'in dönüş ve SPF kayıtları `send.yabidi.com`'da durur; kök alan adının Google Workspace SPF'ine dokunulmaz.
3. **Cloudflare'e Resend'in istediği kayıtlar** (Cloudflare › yabidi.com › DNS › Add record). Değerleri Resend ekranından birebir kopyala. Name alanına yalnızca aşağıdakini yaz; Cloudflare `.yabidi.com`'u kendisi ekler.

   | Type | Name | Content | Priority | Proxy |
   |---|---|---|---|---|
   | MX | `send` | `feedback-smtp.us-east-1.amazonses.com` (Resend'in gösterdiği) | 10 | DNS only (MX'te zaten yok) |
   | TXT | `send` | `v=spf1 include:amazonses.com ~all` | | DNS only |
   | TXT | `resend._domainkey` | `p=MIGf…` (Resend'in verdiği DKIM anahtarı, tek parça) | | DNS only |

   - Resend isteğe bağlı bir `_dmarc` kaydı da önerebilir; onu ekleme, DMARC'ı 7. adımda kök alan adı için kuruyoruz.
   - Gelen posta (inbound) kaydı gerekmez.
4. Resend › Domains › yabidi.com › **Verify DNS Records**. Durum **Verified** olmalı (dakikalar, en çok birkaç saat).
5. **API anahtarı:** API Keys › **Create API Key**:
   - Name `yabidi-api-prod`, Permission **Sending access**, Domain `yabidi.com`.
   - Anahtar bir kez gösterilir. Doğrudan `~/yabidi-secrets/prod/compose.env` dosyasına `RESEND_API_KEY=` satırına yapıştır; başka yere yazma.
6. **Gönderen:** `MAIL_FROM` boş kalabilir; varsayılanı `yabidi <notify@yabidi.com>`'dur. `notify@` için posta kutusu gerekmez. Yanıtları görmek istersen Google Workspace'te `notify@yabidi.com` takma adı aç.
7. Kurulumdan sonra deneme 12. adımda: kendi adresine giriş kodu iste; Gmail'de "Orijinali göster" SPF, DKIM ve DMARC için **PASS** göstermeli.

## 7. SPF ve DMARC: kök alan adı (kurucu)

Google Workspace postası çalışıyor, MX ve DKIM (`google._domainkey`) var; SPF ve DMARC eksik. İkisi de Cloudflare'de **TXT** kaydıdır (Cloudflare › yabidi.com › DNS › Add record, Type **TXT**, TTL Auto; TXT kayıtlarında vekil yoktur).

| Name | Content | Ne işe yarar |
|---|---|---|
| `@` (yabidi.com) | `v=spf1 include:_spf.google.com ~all` | yabidi.com adına posta göndermeye yetkili sunucular: Google Workspace. |
| `_dmarc` | `v=DMARC1; p=none; rua=mailto:dmarc@yabidi.com` | SPF ve DKIM sonuçlarının raporu `dmarc@yabidi.com`'a gelir; şimdilik hiçbir posta reddedilmez (`p=none`). |

- **SPF tek kayıttır.** `@` altında `v=spf1` ile başlayan başka bir TXT varsa ikincisini ekleme; mevcut kaydı yukarıdaki değerle düzenle. İki SPF kaydı ikisini de geçersiz kılar.
- Resend'in SPF'i `send.yabidi.com`'dadır (6. adım). Kök SPF'e `amazonses.com` ekleme; Resend postası DMARC'tan DKIM (`resend._domainkey.yabidi.com`) ve dönüş alan adının hizasıyla geçer.
- **`dmarc@yabidi.com`:** Google Admin › Users ya da Groups'ta bu adrese bir takma ad ya da grup aç (kurucunun kutusuna gelsin). Raporlar günlük XML'dir.
- 2–4 hafta raporlar temiz gelirse (Google ve Resend geçiyor, yabancı gönderen yok) sıkılaştır: `v=DMARC1; p=quarantine; rua=mailto:dmarc@yabidi.com`.

Denetim:

```bash
dig +short TXT yabidi.com | grep spf1         # "v=spf1 include:_spf.google.com ~all"
dig +short TXT _dmarc.yabidi.com              # "v=DMARC1; p=none; rua=mailto:dmarc@yabidi.com"
dig +short TXT send.yabidi.com                # Resend'in SPF'i
dig +short TXT resend._domainkey.yabidi.com   # Resend'in DKIM'i
```

## 8. Apple anahtarı: APNs ve Sign in with Apple (kurucu, sonra lider)

Canlı, test sunucusundaki **aynı .p8 anahtarını** kullanır ("Yabidi APNs SIWA", Key ID `7GR42Z63K6`, Team ID `8FX2KQ33T6`). Anahtar hem APNs'in **Sandbox ve Production** ortamlarını hem Sign in with Apple'ı görür; yeni anahtar gerekmez.
- **APNs:** anlık bildirimler (ödeme, bütçe, haftalık özet). App Store ve TestFlight derlemesinin cihazı kayıtta `production` bildirir; sunucu o cihaza `api.push.apple.com` üzerinden gönderir.
- **Sign in with Apple:** girişte uygulamanın gönderdiği kod Apple'da yenileme token'ına çevrilir, şifreli saklanır; hesap silinince Apple'da iptal edilir (App Store 5.1.1(v)). İptal başarısızsa sunucu artan aralıklarla yeniden dener.

Dosyayı sunucuya koy (dosya repoya girmez):

```bash
scp -i ~/.ssh/yabidi_hetzner AuthKey_7GR42Z63K6.p8 root@<IP>:/tmp/
ssh -i ~/.ssh/yabidi_hetzner root@<IP> 'install -m 0440 -o root -g 65532 /tmp/AuthKey_7GR42Z63K6.p8 /opt/yabidi/secrets/ && rm /tmp/AuthKey_7GR42Z63K6.p8'
```

`compose.env`:

```
APNS_KEY_ID=7GR42Z63K6
APNS_TEAM_ID=8FX2KQ33T6
APNS_KEY_FILE=/run/secrets/AuthKey_7GR42Z63K6.p8
APPLE_SIWA_KEY_ID=7GR42Z63K6
APPLE_SIWA_KEY_FILE=/run/secrets/AuthKey_7GR42Z63K6.p8
APPLE_SIWA_TEAM_ID=8FX2KQ33T6
```

Key ID ve Team ID sır değildir. `TOKEN_ENCRYPTION_KEY` 5. adımda üretildi; SIWA ayarları varken boşsa `deploy.sh` durur. Dosya sunucuda yoksa `deploy.sh` durur ve yükleme komutunu yazar.

## 9. Anthropic anahtarı (kurucu)

- Anthropic Console'da canlı için **ayrı bir anahtar** aç (test sunucusununki ayrı kalsın); aylık harcama sınırı koy.
- Anahtar bir çalışma alanına bağlıysa `ANTHROPIC_WORKSPACE_ID` boş kalır. Kuruluş düzeyi anahtarsa Console › Settings › Workspaces'taki kimliği (`wrkspc_…`) yaz.
- `ANTHROPIC_API_KEY=` satırına doğrudan dosyada yapıştır.

## 10. İnceleme hesabı (kurucu ve lider)

App Review sabit kodlu bir hesapla girer; hesap ABD örnek verisiyle (dolar, New York saati) dolu açılır, tarihler her zaman bugüne göredir. Kurallar ve App Review notları: [app-review.md](app-review.md) §4–§5.

1. **Adres (kurucu):** Google Workspace'te `review-us@yabidi.com` takma adını aç. Kod bu adrese hiç gönderilmez, ama adres bizim olmalı.
2. **Kod (kurucu):** parola yöneticisinde 6 rastgele rakam üret. Tekrar eden ve ardışık rakamlar (`000000`, `123456` gibi) reddedilir. Kodu `~/yabidi-secrets/prod/review-us.code` dosyasına da yaz (`chmod 600`).
3. **REVIEW_ACCOUNTS değeri (lider):** özet, canlının `JWT_SECRET`'ından türetilen anahtarla hesaplanır. Kod hiçbir yerde görünmez: araç kodu dosyadan okur, yalnızca kaydı yazar.

   ```bash
   cd api
   JWT_SECRET="$(sed -n 's/^JWT_SECRET=//p' ~/yabidi-secrets/prod/compose.env)" \
     go run ./cmd/review hmac -email review-us@yabidi.com -dataset us -code - < ~/yabidi-secrets/prod/review-us.code
   ```

   Çıktıdaki tek satırlık `[{…}]` dizisini `compose.env`'de `REVIEW_ACCOUNTS=` satırına yaz, `REVIEW_LOGIN_ENABLED=true` yap. İkinci adres (ör. `review-limit@`) aynı diziye virgülle eklenir; en çok 5 adres, hepsi `@yabidi.com`.
   - `-code` verilmezse araç kodu kendisi üretir ve bir kez ekrana yazar; bunu yalnızca kendi terminalinde yap, bir ajan oturumunda değil.
   - `JWT_SECRET` değişirse bu adım tekrarlanır (eski özet geçmez).
4. **Veri:** ilk inceleme girişinde sunucu `us` setini (spec/mock-data.us.json) yükler. Hesap sonradan silinirse (inceleyen hesap silmeyi dener) aynı kodla giriş hesabı yeniden kurar. Son yükleme 24 saatten eskiyse ve hesap 12 saattir kullanılmıyorsa girişte hesap yenilenir.
   Elle yüklemek ya da sıfırlamak için (kurulumdan sonra):

   ```bash
   ssh -i ~/.ssh/yabidi_hetzner root@api.yabidi.com \
     'cd /opt/yabidi/deploy && docker compose -f docker-compose.prod.yml exec -T api /review seed -email review-us@yabidi.com -reset'
   ```

5. **App Store Connect (kurucu):** App Review Information › Sign-in required:
   - User name: `review-us@yabidi.com`.
   - Password: 6 haneli kod.
   - Notes: app-review.md §5.
6. **Kilit:** bir günde 20 yanlış kodda adres kilitlenir, API günlüğüne ERROR "alert" yazar. Açmak için: `… exec -T api /review unlock -email review-us@yabidi.com`.

İnceleme hesapları ücretsiz plandadır, yalnızca sohbet kotasından muaftır (launch-v1 §10): kullanıcı kaydında `reviewAccount: true`. İnceleme ekibi hedef sınırını, kilitli borç planını ve ödeme ekranını görür; sandbox'ta satın alınca Premium olur.

## 11. Kurulum (lider)

```bash
deploy/deploy.sh ~/yabidi-secrets/prod/compose.env
```

DNS henüz yayılmadıysa: `DEPLOY_HOST=<IP> deploy/deploy.sh ~/yabidi-secrets/prod/compose.env` (sertifika için A kaydı yine gerekir).

Betik sırayla şunları yapar:
1. Ortam dosyasını denetler:
   - boş zorunlu değerler ve birlikte verilmesi gerekenler (APNs üçlüsü; SIWA ile `TOKEN_ENCRYPTION_KEY`; `REVIEW_ACCOUNTS`);
   - canlıda test alan adı ya da `OTP_TEST_CODE`;
   - eksik özellikler için uyarı.
2. Alan adı Cloudflare vekilindeyse durur.
3. `.p8` sunucuda yoksa durur.
4. `api/`, `deploy/` ve örnek veri setlerini gönderir.
5. Mongo'yu açar, API'nin Mongo hesabını kurar, imajı derler, her şeyi kaldırır.
6. `https://api.yabidi.com/healthz`'i bekler.

Sonunda şunlar görünmeli:

```
healthz: {"status":"ok","mongo":"ok","ai":"configured"}
config: {"signIn":{"apple":true,"google":true,"email":true},"minAppVersion":"1.0","supportUrl":"https://yabidi.com/support"}
anahtarsız istek: HTTP 404 (404 beklenir)
Kurulum tamam: https://api.yabidi.com (sürüm …)
```

"API uyarıları" başlığı çıkarsa her satır canlıda kapalı kalan bir özelliktir (ör. `RESEND_API_KEY boş`); lansmandan önce hepsi kapanmalı. API açılmazsa betik günlüğü gösterir. Sık nedenler:
- zayıf `JWT_SECRET`;
- `TOKEN_ENCRYPTION_KEY` yok;
- `REVIEW_ACCOUNTS` bozuk, zayıf kod ya da olmayan veri seti;
- `.p8` okunamıyor.

İlk kurulumda veri taşınmaz; güncellemelerde aynı komut çalışır.

## 12. Doğrulama (lider)

```bash
KEY="$(sed -n 's/^CLIENT_KEY=//p' ~/yabidi-secrets/prod/compose.env)"
curl -s -H "X-Yabidi-Key: $KEY" https://api.yabidi.com/healthz
curl -s -H "X-Yabidi-Key: $KEY" https://api.yabidi.com/v1/config
curl -s -o /dev/null -w '%{http_code}\n' https://api.yabidi.com/healthz                  # 404
curl -sv https://api.yabidi.com/ 2>&1 | grep -i 'issuer'                                 # Let's Encrypt

# İnceleme girişi: 204 ve 200 (token yazdırılmaz)
curl -s -o /dev/null -w '%{http_code}\n' -H "X-Yabidi-Key: $KEY" -H 'Content-Type: application/json' \
  -d '{"email":"review-us@yabidi.com"}' https://api.yabidi.com/v1/auth/email/start
curl -s -o /dev/null -w '%{http_code}\n' -H "X-Yabidi-Key: $KEY" -H 'Content-Type: application/json' \
  -d "{\"email\":\"review-us@yabidi.com\",\"code\":\"$(cat ~/yabidi-secrets/prod/review-us.code)\"}" \
  https://api.yabidi.com/v1/auth/email/verify
```

- **E-posta:** uygulamadan (ya da `email/start` ile) kendi adresine kod iste. Gmail › Orijinali göster: SPF, DKIM ve DMARC **PASS**.
- **Günlük:** `ssh … 'cd /opt/yabidi/deploy && docker compose -f docker-compose.prod.yml logs --since 1h api | grep -c "\"alert\":true"'` → `0`.
- **Yedek:** `ssh … /opt/yabidi/deploy/backup.sh` bir yedek dosyası yazmalı (15. adım kuruluysa sunucu dışı kopyayı da).
- **Apple:** canlı derlemede Apple ile gir, sonra hesabı sil. Günlükte `apple token iptal edildi` satırı görünmeli.

## 13. App Store Server Notifications (kurucu)

Abonelik bildirimlerinin (yenileme, iptal, iade, fatura sorunu) adresi:

**`https://api.yabidi.com/v1/webhooks/appstore`**

- App Store Connect › yabidi › General › App Information › **App Store Server Notifications**:
  - Production Server URL: bu adres.
  - Sandbox Server URL: `https://test.yabidi.com/v1/webhooks/appstore` (test sunucusu; deploy/README.md 14. adım).
  - Version: **Version 2**.
- Sunucu bildirimi Apple'ın imzasıyla (JWS) doğrular. Canlı sunucu sandbox işlemlerini ve bildirimlerini de kabul eder (`APPSTORE_ENVIRONMENTS` varsayılanı `Production,Sandbox`; app-review.md S5). App Review'un sandbox satın alımı canlıya uygulamadan gelir ve Premium hemen açılır; bunun için bildirim gerekmez.
- Caddy anahtar kapısını yalnızca bu yol, POST ve Apple'ın ağı (`17.0.0.0/8`) için açar (deploy/Caddyfile). Uç noktası canlıya çıkmadan gelen bildirim 404 alır; Apple production'da 72 saate kadar arayla beş kez yeniden dener.
- Uç nokta kurulunca App Store Connect'ten bir test bildirimi gönderip API günlüğünde gördüğünü doğrula (`result=test`).

## 14. iOS derlemesini canlıya çevirme (lider)

TestFlight betiği sunucu adresini ve anahtarı ortam dosyasından alır:

```bash
ios/scripts/testflight.sh ~/yabidi-secrets/prod/compose.env
```

- Derlemeye `YB_API_BASE_URL=https://api.yabidi.com` (`DOMAIN`'den) ve canlının `CLIENT_KEY`'i girer; değerler geçici bir xcconfig ile verilir, komut satırına yazılmaz.
- Betiği argümansız çalıştırmak test sunucusuna (`~/yabidi-secrets/test/compose.env`) giden derleme üretir. **İncelemeye yalnızca canlı dosyasıyla derlenen sürüm gönderilir** (app-review.md A9).
- Gönderilecek derlemenin aynısıyla dene:
  - Apple, Google ve e-postayla giriş;
  - inceleme hesabı;
  - bildirim izni ve gelen bir hatırlatma;
  - asistan;
  - hesap silme.

## 15. Sunucu dışı yedek (lider)

`backup.sh` her gece 03:30 UTC'de Mongo yedeğini `/var/backups/yabidi`'ye yazar, 14 gün saklar. Sunucu kaybolursa bu yedek de gider; Hetzner Backups (1. adım) aynı sağlayıcıdadır. `BACKUP_REMOTE` doluysa yedek rclone ile başka bir yere de kopyalanır, uzakta 30 gün saklanır. Kimlik bilgileri sunucudaki rclone ayarındadır, repoda değil.

İki seçenek:
- **Cloudflare R2** (öneri): hesap zaten Cloudflare'de. Az veri için ucuz, indirme ücretsiz.
  1. R2'de `yabidi-yedek` kovasını aç.
  2. Yalnızca bu kovaya "Object Read & Write" yetkili bir API token'ı oluştur.
- **Hetzner Storage Box:** Almanya ya da Finlandiya'da SFTP; sunucudan ayrı konumda ikinci kopya olur.

Sunucuda (root). Anahtarları ve şifre parolalarını `rclone config` sorduğunda yaz; ayrıca `~/yabidi-secrets/prod/`'a kaydet:

```bash
apt-get install -y rclone
rclone config   # 1) "r2": Storage=s3, provider=Cloudflare (listede yoksa Other), access_key_id, secret_access_key,
                #    endpoint=https://<hesap-kimliği>.r2.cloudflarestorage.com
                #    (Storage Box için: Storage=sftp, host=<kullanıcı>.your-storagebox.de, port=23)
                # 2) "r2-sifreli": Storage=crypt, remote=r2:yabidi-yedek, iki rastgele parola
rclone lsd r2:  # kova görünmeli
```

`compose.env`'e `BACKUP_REMOTE=r2-sifreli:` yaz, `deploy.sh` ile kur, sonra dene:

```bash
ssh -i ~/.ssh/yabidi_hetzner root@api.yabidi.com /opt/yabidi/deploy/backup.sh   # "sunucu dışı kopya: …" satırı
```

**Geri yükleme:**
1. `rclone copy r2-sifreli:yabidi-<zaman>.archive.gz /tmp/`
2. deploy/README.md §8'deki `mongorestore` komutu.

`crypt` parolaları kaybolursa uzak yedek açılmaz.

## 16. Lansman günü kontrol listesi

**Altyapı**
- [ ] `dig +short api.yabidi.com` sunucunun IPv4'ü (Cloudflare adresi değil); AAAA yok.
- [ ] `deploy.sh` çıktısı:
  - `healthz` ok;
  - `config` içinde `apple`, `google` ve `email` true;
  - anahtarsız istek 404;
  - "API uyarıları" yok.
- [ ] Sertifika Let's Encrypt; `https://api.yabidi.com` tarayıcıda 404 (anahtarsız), hata değil.
- [ ] Resend Verified. Test e-postası gelen kutusunda; SPF, DKIM ve DMARC PASS.
- [ ] `yabidi.com` SPF ve `_dmarc` kayıtları çözülüyor; `dmarc@yabidi.com` takma adı var.
- [ ] Gecelik yedek ve sunucu dışı kopya çalıştı; bir kez geri yükleme denendi (boş bir test veritabanına).
- [ ] Uptime izleme: `https://api.yabidi.com/healthz`, `X-Yabidi-Key` başlığıyla (ör. Better Stack ya da UptimeRobot başlık destekli denetim); düşerse kurucuya bildirim.
- [ ] Test sunucusu ayrı çalışıyor; canlının hiçbir sırrı test sunucusununkiyle aynı değil.

**Hesaplar ve anahtarlar**
- [ ] APNs ve Sign in with Apple anahtarı sunucuda; hesap silme denemesinde `apple token iptal edildi`.
- [ ] Google OAuth izin ekranı "In production" (yoksa App Review Google ile giremez).
- [ ] Anthropic canlı anahtarı ve harcama sınırı; asistan cevap veriyor.
- [ ] İnceleme hesabı:
  - `review-us@yabidi.com` ve kodla giriş canlı derlemede çalışıyor;
  - veri ABD'ye ait (dolar, bugünün tarihleri);
  - kod App Store Connect'tekiyle aynı.
- [ ] App Store Server Notifications URL'leri (Production ve Sandbox) girildi, test bildirimi günlükte (abonelik uç noktası kurulduysa).

**Uygulama ve gönderim**
- [ ] İncelemeye giden derleme `testflight.sh ~/yabidi-secrets/prod/compose.env` ile yapıldı. Ayarlar'da sunucu `api.yabidi.com`, test sunucusu değil.
- [ ] Derleme iOS 27 iPhone'da, iPad'de (uyumluluk kipi) ve NAT64 (IPv6) ağda denendi (app-review.md §10 madde 33).
- [ ] App Review Information: iletişim bilgisi, inceleme hesabı ve §5 notları.
- [ ] Sürüm yayını "Manual": onaydan sonra site ve uygulama birlikte açılır.

**Lansmandan sonra ilk gün**
- [ ] Günlükte `"alert":true` yok. Kontrol: `docker compose … logs --since 24h api | grep '"alert":true'`.
- [ ] `dmarc@` raporlarında beklenmeyen gönderen yok.
- [ ] Geri dönüş planı hazır:
  1. önceki sürümün commit'ine geç (`git checkout <sürüm>`);
  2. `deploy/deploy.sh ~/yabidi-secrets/prod/compose.env`.

  Veritabanı sürümle geri alınmaz.
