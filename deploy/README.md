# yabidi sunucu kurulumu

Tek sunucuda API, MongoDB ve Caddy. Önce test sunucusu (`test.yabidi.com`, `APP_ENV=staging`), sonra aynı paketle canlı (`api.yabidi.com`, `APP_ENV=production`).

```
İnternet ──443/80──► Caddy (TLS, gizlilik kapısı) ──► api:8080 ──► mongo:27017
                     ağ: edge (172.30.0.0/24)          ağ: backend (dışarıya kapalı)
```

- Dışarıya yalnızca Caddy açılır (80, 443). API ve Mongo portu yayımlanmaz.
- Caddy sertifikayı Let's Encrypt'ten kendisi alır ve yeniler.
- Sunucu tarayıcılara, arama motorlarına ve yapay zekâ botlarına görünmez:
  - Yalnızca `X-Yabidi-Key` başlığı `CLIENT_KEY`'e eşit istekler API'ye gider; gerisi `404`.
  - `/robots.txt` her şeyi yasaklar.
  - Her yanıtta `X-Robots-Tag: noindex, …` vardır, `Server` başlığı yoktur.
  - Anahtar uygulamanın içindedir; bu gerçek bir kimlik doğrulaması değil, gizleme perdesidir. Asıl kimlik Bearer token'dır.
  - Tek istisna Apple'ın abonelik bildirimidir: `POST /v1/webhooks/appstore`, yalnızca Apple'ın bildirim ağından (`17.0.0.0/8`) anahtarsız geçer. Aynı yolun GET'i, başka bir yol ya da başka bir IP yine `404` alır. API bildirimin imzasını Apple'ın köküne zincirleyerek doğrular (14. adım).
- Veri Docker birimlerindedir: `yabidi_mongo-data` (veritabanı) ve `yabidi_caddy-data` (sertifikalar).
- Sunucuda dosya düzeni:
  - `/opt/yabidi/api` ve `/opt/yabidi/deploy`: `deploy.sh` gönderir.
  - `/opt/yabidi/deploy/.env`: sunucunun sırları, `0600`.
  - `/opt/yabidi/secrets`: Apple `.p8` anahtarı (APNs ve Sign in with Apple).
  - `/opt/yabidi/spec`: örnek veri setleri (inceleme hesabı); API'de salt okunur `/spec`.
  - `/var/backups/yabidi`: yedekler.

| Dosya | Ne işe yarar |
| --- | --- |
| `docker-compose.prod.yml` | `api` (`../api`'den derlenir), `mongo` (varsayılan `mongo:7.0`), `caddy:2`. Yeniden başlatma, sağlık kontrolü, günlük döndürme, iç ağlar. |
| `Caddyfile` | Alan adı, ters vekil (`flush_interval -1`: sohbet akışı beklemeden gider), güvenlik başlıkları, gövde sınırı (2 MiB; App Store bildiriminde 256 KiB), erişim günlüğü, kapı anahtarı ve App Store bildirimi istisnası (14. adım). |
| `.env.production.example` | Ortam dosyasının örneği: canlının sabit değerleri dolu, sırlar boş, açıklamalar Türkçe. `api/internal/config/deploy_test.go` compose listesiyle ve API'nin okuduklarıyla ayrışırsa kırılır. |
| `mongo-init/10-app-user.js` | API'nin Mongo hesabı: yalnızca `yabidi` veritabanında `readWrite` + `dbAdmin`. |
| `server-setup.sh` | Sunucunun ilk kurulumu. Tekrar çalıştırılabilir. |
| `deploy.sh` | Kurulum ve güncelleme (kendi bilgisayarından). |
| `backup.sh` | Günlük Mongo yedeği, 14 gün saklama. |

## 1. Sunucu (Hetzner Cloud) — kurucu

1. SSH anahtarı yoksa oluştur: `ssh-keygen -t ed25519 -f ~/.ssh/yabidi_hetzner -C yabidi-hetzner`. Hetzner Console › Security › SSH keys › `~/.ssh/yabidi_hetzner.pub` içeriğini ekle.
2. Hetzner Console › Add Server:
   - Konum: test için Helsinki (mevcut); canlı için **Ashburn, VA (US East)**: ilk pazar ABD ve Kanada (markets-and-localization §5).
   - İmaj: Ubuntu 26.04 ya da 24.04 (canlı için 24.04 LTS).
   - Tür: test için CX23; canlı için **CPX21 ya da CPX22** (4 GB RAM; ABD konumlarında yalnızca CPX ve CCX var).
   - SSH anahtarı: `yabidi_hetzner`. Parola verme.
   - Canlıda Backups açık (günlük sunucu görüntüsü, ücretin %20'si).
3. Sunucunun IPv4 adresini not et.

Test sunucusu: CX23, Helsinki, Ubuntu 26.04. Adresi ekipte; repoya yazılmaz.

**27 Eylül 2026 (kurucu kararı):** canlı (`api.yabidi.com`, `APP_ENV=production`) ayrı sunucu yerine bu sunucuda açıldı. Test ortamı durduruldu, silinmedi: verisi `yabidi_mongo-data` biriminde duruyor. Canlı kendi birimlerini kullanır (`MONGO_VOLUME=yabidi_prod_mongo-data`, `CADDY_VOLUME=yabidi_prod_caddy-data`). 80 ve 443'ü tek Caddy tuttuğu için iki ortam aynı anda çalışmaz. Test gerekirse ayrı bir küçük sunucuya kurulur ya da iki alan adını tek Caddy'de toplayan bir düzene geçilir. Canlının adım adım kurulumu: [docs/launch/production.md](../docs/launch/production.md).

**MongoDB sürümü:** MongoDB 8, Linux çekirdeği 6.19 ve üstünde açılmaz (SERVER-121912). Ubuntu 26.04'ün çekirdeği 7.0 olduğu için varsayılan `mongo:7.0`'dır. `mongo:8` yalnızca 6.19'dan eski çekirdekte (ör. Ubuntu 24.04) `MONGO_IMAGE=mongo:8` ile kullanılabilir. Sürüm yalnızca yükseltilir, düşürülmez.

## 2. DNS (Cloudflare) — kurucu

1. Cloudflare › yabidi.com › DNS › Records › Add record.
2. Type **A**, Name `test` (canlı: `api`), IPv4: sunucunun adresi, **Proxy status: DNS only** (gri bulut), TTL Auto. Kaydet.
3. Denetle: `dig +short test.yabidi.com` sunucunun adresini göstermeli (Cloudflare adresi değil; birkaç dakika sürebilir).

Vekil (turuncu bulut) açık olmamalı: sertifikayı Caddy alır, IP'ye göre hız sınırları gerçek istemci adresini ister, sohbet akışı tamponlanmamalı. `deploy.sh` alan adı Cloudflare'in adreslerine çözülürse durur.

AAAA (IPv6) kaydı ekleme. Docker ağında IPv6 kapalıdır. IPv6 ile gelen istemci Caddy'ye tek bir iç adresten görünür ve IP'ye göre hız sınırları herkesi tek kovada toplar.

## 3. İlk kurulum — bir kez, kendi bilgisayarından

```bash
ssh -i ~/.ssh/yabidi_hetzner root@<IP> 'bash -s' < deploy/server-setup.sh
```

Betik şunları yapar:
- paketleri günceller ve otomatik güvenlik güncellemelerini açar;
- ufw'yu açar: 22/tcp, 80/tcp, 443/tcp, 443/udp;
- SSH için fail2ban kurar;
- SSH'ı yalnızca anahtarla girişe çevirir (`/etc/ssh/sshd_config.d/10-yabidi.conf`, root yalnızca anahtarla);
- 2 GB takas alanı açar;
- Docker'ı compose ve buildx ile kurar. Kod adı Docker deposunda yoksa (26.04) Ubuntu arşivindeki `docker.io`'yu kullanır; kurulu Docker'a dokunmaz;
- `/opt/yabidi` düzenini kurar;
- günlük yedeği zamanlar.

Tekrar çalıştırmak güvenlidir: yapılmış adımı atlar, değiştirdiği dosyanın eskisini yanına `.bak` olarak koyar. İsteğe bağlı ayarlar:
- `AUTO_REBOOT=04:30`: güncelleme yeniden başlatma isterse bu saatte (UTC) yeniden başlatır.
- `SKIP_UPGRADE=1`: paket yükseltmesini atlar. Docker yükseltmesi çalışan konteynerleri kısa süre yeniden başlatır.

Örnek: `ssh … 'AUTO_REBOOT=04:30 bash -s' < deploy/server-setup.sh`.

## 4. Ortam dosyası

```bash
cp deploy/.env.production.example ~/yabidi-secrets/test/compose.env    # canlı: ~/yabidi-secrets/prod/compose.env
```

Ortam dosyası repo dışında, `~/yabidi-secrets` altında durur (`ios/scripts/testflight.sh` de oradan okur); repodaki `deploy/.env.*` de `.gitignore`'dadır. Değerleri tırnaksız yaz ve satır sonuna yorum koyma. Dosyayı kabukta açma (`source` yok); tek değer gerektiğinde `sed -n 's/^ANAHTAR=//p' dosya`.

Sırları şöyle üret:

| Değer | Komut |
| --- | --- |
| `CLIENT_KEY`, `MONGO_*_PASSWORD` | `openssl rand -hex 32` |
| `JWT_SECRET` | `openssl rand -base64 48` (dev dışında zayıf sırla API açılmaz) |
| `TOKEN_ENCRYPTION_KEY` | `openssl rand -base64 32` (bir kez; değiştirilmez) |
| `MONGO_ROOT_USER` | ör. `yonetici` |
| `MONGO_APP_USER` | ör. `yabidi` |
| `REVIEW_ACCOUNTS` | `cd api && go run ./cmd/review hmac -email review-us@yabidi.com -code -` (docs/launch/production.md §10) |

- **Zorunlu:** `DOMAIN`, `APP_ENV`, `CLIENT_KEY`, `MONGO_ROOT_USER`, `MONGO_ROOT_PASSWORD`, `MONGO_APP_USER`, `MONGO_APP_PASSWORD`, `JWT_SECRET`.
  - Mongo kullanıcı adları yalnızca harf, rakam ve `_` içerir.
  - Mongo parolaları en az 16 karakterdir; yalnızca harf, rakam ve `. _ ~ -` (API'nin bağlantı adresine girer).
- **Birlikte verilenler** (`deploy.sh` denetler): `APNS_KEY_ID` + `APNS_TEAM_ID` + `APNS_KEY_FILE`; `APPLE_SIWA_KEY_ID` + `APPLE_SIWA_KEY_FILE` (+ ekip kimliği) + `TOKEN_ENCRYPTION_KEY`; `REVIEW_LOGIN_ENABLED=true` + `REVIEW_ACCOUNTS`.
- **Test sunucusu:** `APP_ENV=staging`, `DOMAIN=test.yabidi.com`, `OTP_TEST_CODE=` 6 rakam (bkz. 6. adım).
- **`CLIENT_KEY`:** uygulamanın derlemesindeki `X-Yabidi-Key` değeriyle aynı olmalıdır; farklıysa her istek `404` alır.
- **Canlıda gerekenler** (boşsa `deploy.sh` uyarır, API ERROR "alert" yazar): `RESEND_API_KEY`, `APNS_*`, `APPLE_SIWA_*`, `ANTHROPIC_API_KEY`, `GOOGLE_CLIENT_IDS`, inceleme hesabı.
- **İsteğe bağlı:** `FREE_AI_MESSAGES_PER_MONTH` (10), `MIN_APP_VERSION` (1.0), `SUPPORT_URL`, `BACKUP_REMOTE`, `APPSTORE_*` (14. adım; canlıda `APPSTORE_APP_APPLE_ID` önerilir).

## 5. Kurulum ve güncelleme

```bash
deploy/deploy.sh ~/yabidi-secrets/test/compose.env     # canlı: ~/yabidi-secrets/prod/compose.env
```

Her güncellemede aynı komut çalışır. Betik sırayla:
1. ortam dosyasını denetler: zorunlu ve birlikte verilmesi gerekenler, canlıda test alan adı ya da `OTP_TEST_CODE`, canlıda eksik özellikler (uyarı);
2. alan adı Cloudflare vekilindeyse durur (kayıt DNS only olmalı);
3. ortamda yazılı `.p8` dosyası sunucunun `/opt/yabidi/secrets` klasöründe yoksa durur;
4. `api/`, `deploy/` ve örnek veri setlerini (`spec/mock-data*.json` → `/opt/yabidi/spec`, API'de `/spec`) `rsync` ile gönderir;
5. ortam dosyasını `/opt/yabidi/deploy/.env` olarak yükler;
6. Mongo'yu açıp API'nin Mongo hesabını eşitler;
7. `docker compose -f docker-compose.prod.yml up -d --build` çalıştırır;
8. `https://DOMAIN/healthz` yanıt verene kadar bekler (anahtarla), `/v1/config`'i ve API'nin son 15 dakikadaki canlı uyarılarını ("alert") yazar. Anahtarsız istek `404` dönmelidir.

İlk derleme birkaç dakika sürer. DNS henüz yayılmadıysa `DEPLOY_HOST=<IP> deploy/deploy.sh <ortam-dosyası>` ile IP'ye bağlanılır; sertifika için A kaydı yine gerekir.

### Ara kurulumdan bu pakete geçiş (bir kez)

Test sunucusunda `/opt/yabidi` altında elle kurulmuş bir ara kurulum var: `compose.yml`, `Caddyfile`, `.env`, `api.env`. Proje adı ve birimler aynıdır (`yabidi`, `yabidi_mongo-data`, `yabidi_caddy-data`), veri ve sertifikalar korunur.

1. `deploy/.env.test`'e `MONGO_ROOT_USER` ve `MONGO_ROOT_PASSWORD` olarak `/opt/yabidi/.env`'deki değerleri yaz. Birim bu hesapla kuruldu; farklı değerle yedek ve hesap eşitleme çalışmaz.
2. `CLIENT_KEY` uygulamanın derlemesindekiyle aynı olsun.
3. `deploy/deploy.sh deploy/.env.test` çalıştır. Betik:
   - Mongo'yu bu paketin ayarıyla yeniden açar;
   - API'nin ayrı hesabını açar (API bundan sonra root ile bağlanmaz);
   - API ile Caddy'yi değiştirir ve ara kurulumdan kalan konteynerleri siler (`--remove-orphans`).
4. Her şey çalışınca eski dosyaları sil: `ssh … 'rm /opt/yabidi/compose.yml /opt/yabidi/Caddyfile /opt/yabidi/.env /opt/yabidi/api.env'`.

İsteğe bağlı temizlik: telefon doğrulaması kaldırıldığı için artık kullanılmayan indeksi sil:
```bash
docker compose -f docker-compose.prod.yml exec mongo sh -c 'mongosh -u "$MONGO_INITDB_ROOT_USERNAME" -p "$MONGO_INITDB_ROOT_PASSWORD" --authenticationDatabase admin yabidi --eval "db.users.dropIndex(\"phone_verified_unique\")"'
```

## 6. Test sunucusunda giriş (`OTP_TEST_CODE`)

`APP_ENV=staging` ve `OTP_TEST_CODE=246810` gibi 6 rakam verildiyse:
- E-postayla girişte e-posta gitmez; her adres için kod `OTP_TEST_CODE`'dur.
- Önce "kod gönder" (`email/start`) gerekir. Bekleme süresi (60 sn), 5 deneme hakkı ve 10 dakikalık süre aynen geçerlidir.
- Günlükte adres kısaltılmış yazılır (`test modu: kod gönderilmedi … to=a***@ornek.com`); kod hiç yazılmaz.
- Apple ve Google ile giriş gerçek hesaplarla çalışır.
- `APP_ENV=production` iken `OTP_TEST_CODE` doluysa sunucu açılmaz.

## 7. Günlükler ve durum

```bash
ssh -i ~/.ssh/yabidi_hetzner root@<IP>
cd /opt/yabidi/deploy
docker compose -f docker-compose.prod.yml ps
docker compose -f docker-compose.prod.yml logs -f --tail=200 api      # API (JSON)
docker compose -f docker-compose.prod.yml logs -f --tail=200 caddy    # erişim günlüğü ve sertifika
docker compose -f docker-compose.prod.yml logs --tail=100 mongo
cat /opt/yabidi/deploys.log                                            # hangi sürüm ne zaman kuruldu
```

Dışarıdan sağlık:
```bash
curl -s -H "X-Yabidi-Key: <CLIENT_KEY>" https://test.yabidi.com/healthz
```
Beklenen yanıt: `{"status":"ok","mongo":"ok","ai":"configured"}`.

Günlükler Docker'da döner (hizmet başına en çok 5 × 10 MB). Caddy `Authorization`'ı ve kapı anahtarını günlüğe yazmaz.

## 8. Yedek ve geri yükleme

- **Zamanlama:** her gece 03:30 UTC'de `backup.sh` çalışır (`/etc/cron.d/yabidi-backup`).
- **Çıktı:** `/var/backups/yabidi/yabidi-<zaman>.archive.gz` (`mongodump --gzip --archive`, yalnızca `yabidi` veritabanı). 14 günden eskiler silinir.
- **Elle çalıştırma:** `/opt/yabidi/deploy/backup.sh`. Geçmiş: `journalctl -t yabidi-backup`.
- **Bilgisayara indirme:** `scp -i ~/.ssh/yabidi_hetzner root@<IP>:/var/backups/yabidi/yabidi-<zaman>.archive.gz .`
- **Sunucu dışı kopya (isteğe bağlı, canlıda önerilir):** ortam dosyasında `BACKUP_REMOTE` doluysa (ör. `r2-sifreli:`) yedek rclone ile oraya da kopyalanır, uzakta `BACKUP_REMOTE_RETENTION_DAYS` günden (30) eskiler silinir. Uzak depo Cloudflare R2 ya da Hetzner Storage Box, üstünde şifreleyen bir rclone `crypt` katmanı. Kurulum sunucuda bir kez yapılır (`apt-get install -y rclone`, `rclone config`); kimlik bilgileri `/root/.config/rclone/rclone.conf`'tadır, repoda değil. Adımlar: docs/launch/production.md §15. Boşsa yedek yalnızca sunucuda kalır; sunucu kaybında yedek de gider.

Geri yükleme `yabidi` veritabanındaki koleksiyonları yedektekiyle değiştirir. Önce API durdurulur:

```bash
cd /opt/yabidi/deploy
docker compose -f docker-compose.prod.yml stop api
docker compose -f docker-compose.prod.yml exec -T mongo sh -c 'exec mongorestore --username="$MONGO_INITDB_ROOT_USERNAME" --password="$MONGO_INITDB_ROOT_PASSWORD" --authenticationDatabase=admin --gzip --archive --drop --nsInclude="yabidi.*"' < /var/backups/yabidi/yabidi-<zaman>.archive.gz
docker compose -f docker-compose.prod.yml start api
```

Yeni bir sunucuya taşırken önce `deploy.sh` ile kur, sonra aynı komutla geri yükle. API'nin hesabı yedekte değildir, `deploy.sh` açar.

## 9. Sırları değiştirme

Değer ortam dosyasında (`~/yabidi-secrets/<test|prod>/compose.env`) değiştirilir, sonra `deploy/deploy.sh <dosya>` çalıştırılır.

| Sır | Ne olur |
| --- | --- |
| `JWT_SECRET` | Açık oturumların erişim token'ları geçersiz olur. Yenileme token'ları veritabanındadır ve çalışmaya devam eder. `REVIEW_ACCOUNTS`'taki `codeHMAC` değerleri bu sırdan türetilir: yenilerini üret (`go run ./cmd/review hmac`), yoksa inceleme hesabı giremez. |
| `TOKEN_ENCRYPTION_KEY` | **Değiştirme.** Saklanan Apple yenileme token'ları açılamaz; o hesaplar silinince Apple jetonu iptal edilemez (günlüğe "açılamadı" yazılır). Sızdıysa yenisini yaz: token'lar kullanıcıların sonraki Apple girişinde yeniden alınır. |
| İnceleme kodu | `go run ./cmd/review hmac` ile yeni `codeHMAC` üret, `REVIEW_ACCOUNTS`'a yaz, kur; App Store Connect'teki kodu da değiştir. |
| `CLIENT_KEY` | Uygulamanın yeni derlemesiyle birlikte değiştir; eski derlemeler `404` alır. |
| `ANTHROPIC_API_KEY`, `RESEND_API_KEY` | Sağlayıcı panelinde yeni anahtar oluştur, dosyaya yaz, kur, sonra eskisini iptal et. |
| `MONGO_APP_PASSWORD` | Yeni parolayı yazıp kurmak yeter; `deploy.sh` hesabın parolasını günceller. |
| `MONGO_ROOT_PASSWORD` | Önce Mongo'da değiştir, sonra dosyaya yazıp kur (komut aşağıda). Birim bu değeri ilk açılıştan sonra okumaz. |
| APNs ve Sign in with Apple anahtarı | Yeni `.p8` dosyasını 10. adımdaki gibi yükle; `APNS_KEY_ID`, `APNS_KEY_FILE`, `APPLE_SIWA_KEY_ID` ve `APPLE_SIWA_KEY_FILE` değerlerini değiştir, kur. Saklanan Apple token'ları yeni anahtarla da iptal edilir. |

Mongo yönetici parolasını değiştirme:

```bash
docker compose -f docker-compose.prod.yml exec mongo sh -c 'mongosh -u "$MONGO_INITDB_ROOT_USERNAME" -p "$MONGO_INITDB_ROOT_PASSWORD" --authenticationDatabase admin admin --eval "db.changeUserPassword(\"$MONGO_INITDB_ROOT_USERNAME\", \"<YENİ_PAROLA>\")"'
```

## 10. Apple anahtarı: APNs ve Sign in with Apple

Aynı `.p8` ("Yabidi APNs SIWA") hem anlık bildirimleri (Sandbox ve Production) hem Sign in with Apple token iptalini görür.

```bash
scp -i ~/.ssh/yabidi_hetzner AuthKey_XXXXXXXXXX.p8 root@<IP>:/tmp/
ssh -i ~/.ssh/yabidi_hetzner root@<IP> 'install -m 0440 -o root -g 65532 /tmp/AuthKey_XXXXXXXXXX.p8 /opt/yabidi/secrets/ && rm /tmp/AuthKey_XXXXXXXXXX.p8'
```

Ortam dosyasına şunları yaz, sonra kur:
- `APNS_KEY_ID=XXXXXXXXXX`, `APNS_TEAM_ID=…`, `APNS_KEY_FILE=/run/secrets/AuthKey_XXXXXXXXXX.p8`
- `APPLE_SIWA_KEY_ID=XXXXXXXXXX`, `APPLE_SIWA_KEY_FILE=/run/secrets/AuthKey_XXXXXXXXXX.p8` (ekip kimliği boşsa `APNS_TEAM_ID`)
- `TOKEN_ENCRYPTION_KEY=` (`openssl rand -base64 32`, bir kez)

`.p8` dosyası repoya girmez. Ortamda yazılı dosya sunucuda yoksa `deploy.sh` durur.

## 11. Canlıya geçiş: `api.yabidi.com`

Adım adım: **[docs/launch/production.md](../docs/launch/production.md)** (sunucu satın alma, Cloudflare DNS, Resend, SPF ve DMARC, Apple anahtarı, inceleme hesabı, iOS derlemesi, sunucu dışı yedek, lansman günü listesi). Özet:

1. Ayrı sunucu: Hetzner Ashburn (US East), CPX21 ya da CPX22, Ubuntu 24.04; test sunucusu testte kalır.
2. Cloudflare'de A kaydı `api` → sunucunun IP'si, DNS only.
3. `cp deploy/.env.production.example ~/yabidi-secrets/prod/compose.env`; bütün sırlar yeni üretilir.
4. `deploy/deploy.sh ~/yabidi-secrets/prod/compose.env`.
5. iOS: `ios/scripts/testflight.sh ~/yabidi-secrets/prod/compose.env` (`https://api.yabidi.com` ve canlının `CLIENT_KEY`'i).
6. App Store Connect'te Production Server URL'yi `https://api.yabidi.com/v1/webhooks/appstore` yap; `APPSTORE_APP_APPLE_ID`'yi doldur (14. adım).
7. Test verisi canlıya taşınmaz.

## 11a. İnceleme hesabı (App Review)

`REVIEW_LOGIN_ENABLED=true` ve `REVIEW_ACCOUNTS` (docs/launch/app-review.md §4). Sunucu ilk inceleme girişinde örnek veriyi (`/spec/mock-data.<dataset>.json`) yükler. Elle yükleme, sıfırlama ve kilit açma API konteynerindeki araçla:

```bash
cd /opt/yabidi/deploy
docker compose -f docker-compose.prod.yml exec -T api /review seed -email review-us@yabidi.com -reset
docker compose -f docker-compose.prod.yml exec -T api /review unlock -email review-us@yabidi.com
```

Denetim kaydı Mongo'da `reviewLogins`'tedir; günlükte `"msg":"review login"` satırları (kod ve tam adres yazılmaz).

MongoDB Atlas'a (Frankfurt) geçiş ayrı bir iştir: `docker-compose.prod.yml`'deki `MONGO_URI` Atlas adresine çevrilir, `mongo` hizmeti kaldırılır.

## 12. Güvenlik notları

- Docker'ın yayımladığı portlar ufw kurallarını aşar. Bu yüzden `docker-compose.prod.yml`'de yalnızca Caddy'nin 80 ve 443 portları yayımlanır; Mongo'ya ya da API'ye port ekleme.
- API konteyneri salt okunur dosya sistemiyle, bütün Linux yetkileri kapalı ve root olmayan kullanıcıyla çalışır. Caddy'de yalnızca düşük port açma yetkisi vardır.
- IP'ye göre hız sınırları gerçek istemci adresini kullanır: API yalnızca Caddy'nin ağından gelen `X-Forwarded-For`'a güvenir (`TRUSTED_PROXIES`), Caddy de istemcinin gönderdiğini siler.
- SSH yalnızca anahtarla girer; fail2ban 10 dakikada 5 hatalı denemede 1 saat yasaklar. Güvenlik güncellemeleri kendiliğinden kurulur.

## 13. Sorun giderme

- **`healthz` yanıt vermiyor:**
  - `dig +short <DOMAIN>` sunucuyu göstermeli.
  - `docker compose … logs caddy`'de sertifika hatası var mı bak.
  - `docker compose … ps` ile API'nin `healthy` olduğunu denetle.
- **Her istek `404`:** `X-Yabidi-Key` ile `CLIENT_KEY` aynı değil.
- **API açılmıyor:** `docker compose … logs api`. Sık nedenler: zayıf `JWT_SECRET`, SIWA varken `TOKEN_ENCRYPTION_KEY` yok, `REVIEW_ACCOUNTS` bozuk ya da zayıf kodlu, veri seti yok (`/opt/yabidi/spec`), `.p8` okunamıyor, canlıda `OTP_TEST_CODE`.
- **Uygulama e-posta girişini göstermiyor:** `/v1/config` `email:false` → `RESEND_API_KEY` boş.
- **İnceleme girişi 429:** 15 dakikada 5 yanlış kod ya da günde 20 yanlışla kilit; `/review unlock`.
- **Mongo `Authentication failed`:** `MONGO_ROOT_*` birimi kuran değerlerle aynı değil (bkz. ara kurulumdan geçiş).
- **Mongo açılmıyor, günlükte çekirdek uyarısı var:** `MONGO_IMAGE`'i boş bırak (mongo:7.0). MongoDB 8 çekirdek 6.19+ ile çalışmaz.
- **`port is already allocated`:** 80 ya da 443'ü başka bir konteyner tutuyor. `docker ps` ile bul ve durdur.
- **Derleme hatası (`buildx`):** `server-setup.sh`'ı yeniden çalıştır (buildx kurar). `deploy.sh`, buildx yoksa compose'un kendi derleyicisini kullanır.

## 14. App Store abonelik bildirimleri

Abonelikler StoreKit 2 ve kendi sunucumuzla yürür (RevenueCat yok; `docs/decisions/pricing-and-subscriptions.md`). Uygulama satın alınca imzalı işlemi `POST /v1/billing/transactions`'a (anahtarla, oturumla) gönderir. Yenileme, iptal, iade ve ödeme sorunlarını Apple `POST /v1/webhooks/appstore`'a bildirir (App Store Server Notifications V2).

App Store Connect › Uygulama › Uygulama Bilgileri › App Store Server Notifications:
- **Sandbox Server URL:** `https://test.yabidi.com/v1/webhooks/appstore`
- **Production Server URL:** `https://api.yabidi.com/v1/webhooks/appstore` (canlı sunucu açılınca; o zamana kadar boş)
- **Sürüm:** Version 2

App Review ve canlıya bağlı TestFlight derlemeleri sandbox'ta satın alır. Bu işlemler canlıya uygulamadan gelir (`POST /v1/billing/transactions`) ve Premium hemen açılır; bildirimleri ise Sandbox adresine (test sunucusu) gider. Canlının sandbox bildirimlerini de alması istenirse Sandbox Server URL canlının adresi yapılır (Apple iki ortamda aynı adrese izin verir); o zaman test sunucusu bildirim almaz.

Caddy bu yolu anahtarsız geçirir, ama yalnızca `POST` ve yalnızca `17.0.0.0/8`'den (Apple'ın belgelediği blok; sandbox ve production için aynı). Apple bloğu değiştirirse `Caddyfile`'daki `@appstore` eşleyicisinin `remote_ip` satırı güncellenir. API şunları denetler:
- imza zinciri gömülü Apple Root CA - G3'e (`api/internal/billing/certs`) ve Apple'ın uzantıları;
- bundle kimliği (`com.yabidi.app`), ortam (`APPSTORE_ENVIRONMENTS`) ve doluysa uygulama kimliği (`APPSTORE_APP_APPLE_ID`);
- `notificationUUID`: aynı bildirim ikinci kez işlenmez.

Ortam değişkenleri (ortam dosyasında, hepsi isteğe bağlı):

| Değişken | Varsayılan | Açıklama |
| --- | --- | --- |
| `APPSTORE_ENVIRONMENTS` | `Production,Sandbox` | Kabul edilen ortamlar. App Review ve TestFlight satın alımları canlı uygulamada da Sandbox imzalıdır, bu yüzden canlıda da Sandbox açık kalır. `Xcode` yalnızca `APP_ENV=dev`'dedir. |
| `APPSTORE_APP_APPLE_ID` | boş | App Store Connect'teki sayısal Apple ID. Doluysa Production bildirimlerinde denetlenir. |
| `APPSTORE_BUNDLE_ID` | `APPLE_BUNDLE_ID` | İmzalı işlemdeki bundle kimliği. |

Deneme bildirimi: App Store Connect API'sinin "Request a Test Notification" ucu ya da App Store Connect'teki düğme. Günlükte şu satır görünür: `app store bildirimi result=test type=TEST … environment=Sandbox`.

Günlükte `result` alanı şu değerleri alır:
- `processed`: işlendi.
- `duplicate`: daha önce işlenmişti.
- `ignored`: ortam kabul edilmiyor ya da ürün bizim değil.
- `test`: deneme bildirimi.

İmzası geçmeyen bildirim `400 invalid_notification` alır. Kayıt yazılamazsa `500` döner. Apple production'da beş kez yeniden dener (1, 12, 24, 48 ve 72 saat arayla); sandbox'ta yeniden denemez.

Sorun giderme:
- **Bildirim gelmiyor:** Caddy günlüğünde `/v1/webhooks/appstore` isteğine bak. `404` ise istek Apple ağından gelmemiş ya da yöntem `POST` değildir.
- **`400`:** API günlüğündeki `app store bildirimi reddedildi` satırının `err` alanı nedeni söyler; örneğin başka bir bundle ya da imza zinciri.
