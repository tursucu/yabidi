#!/usr/bin/env bash
# yabidi API'sini sunucuya kurar ya da günceller (kendi bilgisayarından çalıştır).
#
#   deploy/deploy.sh deploy/.env.test
#   DEPLOY_HOST=<IP> deploy/deploy.sh deploy/.env.test   # alan adı yerine IP'ye bağlan
#
# 1. Ortam dosyasını denetler (boş zorunlu değer, biçim, yasak ayar, birlikte verilmesi
#    gerekenler; canlıda eksik özellikler için uyarı). Alan adı Cloudflare vekilindeyse durur.
# 2. api/, deploy/ ve örnek veri setlerini (spec/mock-data*.json) rsync ile /opt/yabidi'ye
#    gönderir; ortam dosyası sunucuda /opt/yabidi/deploy/.env olur (0600, yalnızca root).
#    .p8 anahtarı ortamda yazılıysa sunucuda /opt/yabidi/secrets altında olmalı.
# 3. Sunucuda Mongo'yu açar, API'nin Mongo hesabını eşitler (mongo-init/10-app-user.js),
#    sonra docker compose -f docker-compose.prod.yml up -d --build ile her şeyi kaldırır.
# 4. https://DOMAIN/healthz yanıt verene kadar bekler (X-Yabidi-Key ile), /v1/config'i ve
#    API'nin canlı uyarılarını ("alert") yazar.
#
# Ayarlar: SSH_KEY (varsayılan ~/.ssh/yabidi_hetzner), SSH_USER (root), DEPLOY_HOST (DOMAIN).
# Ortam dosyası kabukta açılmaz (source edilmez); değerler tek tek okunur ve yazdırılmaz.
set -euo pipefail

step() { printf '\n==> %s\n' "$*"; }
warn() { printf 'UYARI: %s\n' "$*" >&2; }
die() {
	printf 'HATA: %s\n' "$*" >&2
	exit 1
}

[ $# -eq 1 ] || die "kullanım: $0 <ortam-dosyası>   (ör. deploy/.env.test; örnek: deploy/.env.production.example)"
ENV_FILE=$1
[ -f "$ENV_FILE" ] || die "ortam dosyası yok: $ENV_FILE"
ROOT=$(cd "$(dirname "$0")/.." && pwd)
SSH_KEY=${SSH_KEY:-$HOME/.ssh/yabidi_hetzner}
SSH_USER=${SSH_USER:-root}
REMOTE=/opt/yabidi
[ -f "$SSH_KEY" ] || die "SSH anahtarı yok: $SSH_KEY"
for cmd in ssh rsync curl; do
	command -v "$cmd" >/dev/null 2>&1 || die "$cmd gerekli"
done

# envval ANAHTAR: ortam dosyasındaki son değer (tırnaksız yazılmış olmalı).
envval() {
	local line
	line=$(grep -E "^$1=" "$ENV_FILE" | tail -n 1 || true)
	line=${line#*=}
	printf '%s' "${line%$'\r'}"
}
# matches DEĞER DÜZENLİ-İFADE
matches() { printf '%s' "$1" | grep -Eq "$2"; }

step "Ortam dosyası denetleniyor: $ENV_FILE"
missing=""
for key in DOMAIN APP_ENV CLIENT_KEY MONGO_ROOT_USER MONGO_ROOT_PASSWORD MONGO_APP_USER MONGO_APP_PASSWORD JWT_SECRET; do
	[ -n "$(envval "$key")" ] || missing="$missing $key"
done
[ -z "$missing" ] || die "boş zorunlu değer:$missing"
DOMAIN=$(envval DOMAIN)
APP_ENV=$(envval APP_ENV)
CLIENT_KEY=$(envval CLIENT_KEY)
JWT_SECRET=$(envval JWT_SECRET)
case "$APP_ENV" in
staging | production) ;;
*) die "APP_ENV staging ya da production olmalı (şu an: $APP_ENV)" ;;
esac
if [ -n "$(envval OTP_TEST_CODE)" ] && [ "$APP_ENV" != staging ]; then
	die "OTP_TEST_CODE yalnızca APP_ENV=staging iken kullanılabilir; production'da sunucu açılmaz"
fi
matches "$DOMAIN" '^[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)+$' ||
	die "DOMAIN geçerli bir alan adı değil: $DOMAIN"
matches "$CLIENT_KEY" '^[A-Za-z0-9_-]{32,}$' ||
	die "CLIENT_KEY en az 32 karakter olmalı; yalnızca harf, rakam, - ve _ (openssl rand -hex 32)"
[ ${#JWT_SECRET} -ge 32 ] || die "JWT_SECRET en az 32 karakter olmalı"
for key in MONGO_ROOT_USER MONGO_APP_USER; do
	matches "$(envval "$key")" '^[A-Za-z0-9_]+$' || die "$key yalnızca harf, rakam ve _ olmalı"
done
for key in MONGO_ROOT_PASSWORD MONGO_APP_PASSWORD; do
	matches "$(envval "$key")" '^[A-Za-z0-9._~-]{16,}$' ||
		die "$key en az 16 karakter; yalnızca harf, rakam ve . _ ~ - (openssl rand -hex 32)"
done

# Birlikte verilmesi gerekenler (API de denetler; burada kurulumdan önce yakalanır).
set_count() {
	local n=0 key
	for key in "$@"; do [ -n "$(envval "$key")" ] && n=$((n + 1)); done
	echo "$n"
}
case "$(set_count APNS_KEY_ID APNS_TEAM_ID APNS_KEY_FILE)" in
0 | 3) ;;
*) die "APNS_KEY_ID, APNS_TEAM_ID ve APNS_KEY_FILE birlikte verilmeli" ;;
esac
case "$(set_count APPLE_SIWA_KEY_ID APPLE_SIWA_KEY_FILE)" in
0) ;;
2)
	[ -n "$(envval APPLE_SIWA_TEAM_ID)$(envval APNS_TEAM_ID)" ] || die "APPLE_SIWA_TEAM_ID (ya da APNS_TEAM_ID) gerekli"
	matches "$(envval TOKEN_ENCRYPTION_KEY)" '^[A-Za-z0-9+/_-]{43}=?$' ||
		die "APPLE_SIWA_* verildiğinde TOKEN_ENCRYPTION_KEY gerekli: 32 baytın base64'ü (openssl rand -base64 32)"
	;;
*) die "APPLE_SIWA_KEY_ID ve APPLE_SIWA_KEY_FILE birlikte verilmeli" ;;
esac
for key in APNS_KEY_FILE APPLE_SIWA_KEY_FILE; do
	v=$(envval "$key")
	[ -z "$v" ] || matches "$v" '^/run/secrets/[A-Za-z0-9._-]+\.p8$' ||
		die "$key /run/secrets/<dosya>.p8 olmalı (sunucuda /opt/yabidi/secrets/<dosya>.p8)"
done
REVIEW_ON=$(envval REVIEW_LOGIN_ENABLED | tr '[:upper:]' '[:lower:]')
case "$REVIEW_ON" in
true | 1)
	REVIEW_ON=true
	matches "$(envval REVIEW_ACCOUNTS)" '^\[\{.*\}\]$' ||
		die "REVIEW_LOGIN_ENABLED=true iken REVIEW_ACCOUNTS tek satır JSON dizisi olmalı (cd api && go run ./cmd/review hmac)"
	;;
"" | false | 0) REVIEW_ON=false ;;
*) die "REVIEW_LOGIN_ENABLED true ya da false olmalı" ;;
esac
if [ "$APP_ENV" = production ]; then
	[ "$DOMAIN" != test.yabidi.com ] || die "APP_ENV=production test.yabidi.com'a kurulmaz (canlı: api.yabidi.com)"
	# Canlıda bir özelliği kapatan eksikler: kurulum sürer, uyarılır (API de ERROR "alert" yazar).
	[ -n "$(envval RESEND_API_KEY)" ] || warn "RESEND_API_KEY boş: e-postayla giriş kapalı (/v1/config email=false), uygulama e-posta girişini gizler"
	[ -n "$(envval APNS_KEY_ID)" ] || warn "APNS_* boş: anlık bildirim gönderilmez"
	[ -n "$(envval ANTHROPIC_API_KEY)" ] || warn "ANTHROPIC_API_KEY boş: asistan çalışmaz"
	[ -n "$(envval APPLE_SIWA_KEY_ID)" ] || warn "APPLE_SIWA_* boş: hesap silinince Apple jetonu iptal edilmez (App Store 5.1.1(v))"
	[ -n "$(envval GOOGLE_CLIENT_IDS)" ] || warn "GOOGLE_CLIENT_IDS boş: Google ile giriş kapalı"
	[ "$REVIEW_ON" = true ] || warn "REVIEW_LOGIN_ENABLED kapalı: App Review için inceleme hesabı yok"
	if [ "$REVIEW_ON" = true ] && [ -z "$(envval RESEND_API_KEY)" ]; then
		warn "inceleme hesabı açık ama RESEND_API_KEY boş: uygulama e-posta girişini gizler, App Review giremez"
	fi
fi

# ip_in_cidr IP CIDR: IPv4 adresi bloğun içindeyse 0 döner.
ip_to_int() {
	local a b c d
	IFS=. read -r a b c d <<<"$1"
	echo $(((a << 24) + (b << 16) + (c << 8) + d))
}
ip_in_cidr() {
	local ip=$1 net=${2%/*} bits=${2#*/} mask
	mask=$(((0xFFFFFFFF << (32 - bits)) & 0xFFFFFFFF))
	[ $(($(ip_to_int "$ip") & mask)) -eq $(($(ip_to_int "$net") & mask)) ]
}
# Cloudflare'in IPv4 blokları (https://www.cloudflare.com/ips-v4). API kaydı vekilsiz ("DNS only")
# olmalı: vekil, Caddy'nin sertifikasını, IP'ye göre hız sınırlarını ve sohbet akışını bozar.
CLOUDFLARE_V4="173.245.48.0/20 103.21.244.0/22 103.22.200.0/22 103.31.4.0/22 141.101.64.0/18 108.162.192.0/18
190.93.240.0/20 188.114.96.0/20 197.234.240.0/22 198.41.128.0/17 162.158.0.0/15 104.16.0.0/13 104.24.0.0/14
172.64.0.0/13 131.0.72.0/22"

HOST=${DEPLOY_HOST:-$DOMAIN}
RESOLVED=""
if command -v dig >/dev/null 2>&1; then
	RESOLVED=$(dig +short A "$DOMAIN" 2>/dev/null | tail -n 1 || true)
fi
if [ -z "$RESOLVED" ]; then
	warn "$DOMAIN çözülemedi: DNS A kaydı yoksa Caddy sertifika alamaz"
elif [ -n "${DEPLOY_HOST:-}" ] && [ "$RESOLVED" != "$DEPLOY_HOST" ]; then
	warn "$DOMAIN → $RESOLVED, ama kurulum $DEPLOY_HOST'a gidiyor; DNS kaydını denetle"
fi
if [ -n "$RESOLVED" ] && matches "$RESOLVED" '^[0-9]+(\.[0-9]+){3}$'; then
	for cidr in $CLOUDFLARE_V4; do
		if ip_in_cidr "$RESOLVED" "$cidr"; then
			die "$DOMAIN Cloudflare vekilinde ($RESOLVED, turuncu bulut). Cloudflare › DNS › $DOMAIN kaydında Proxy status: DNS only (gri bulut) yap"
		fi
	done
fi
REV=$(git -C "$ROOT" rev-parse --short HEAD 2>/dev/null || echo "?")
if [ -n "$(git -C "$ROOT" status --porcelain -- api deploy 2>/dev/null)" ]; then
	REV="$REV+yerel"
	warn "api/ ya da deploy/ altında commit edilmemiş değişiklik var; onlar da gider"
fi

SSH_OPTS=(-i "$SSH_KEY" -o IdentitiesOnly=yes -o StrictHostKeyChecking=accept-new -o BatchMode=yes -o ConnectTimeout=15)
# Komutlar burada bilinen değerlerle (REMOTE, sürüm) kurulur; yerelde açılmaları bilerek.
# shellcheck disable=SC2029
ssh_run() { ssh "${SSH_OPTS[@]}" "$SSH_USER@$HOST" "$@"; }
# macOS'un rsync'i (openrsync) -e değerini boşluktan böler, tırnağı tanımaz.
case "$SSH_KEY" in *[[:space:]]*) die "SSH_KEY yolunda boşluk olmamalı: $SSH_KEY" ;; esac
RSYNC_OPTS=(-rlptz --delete --exclude .DS_Store --exclude .env --exclude '.env.*'
	-e "ssh -i $SSH_KEY -o IdentitiesOnly=yes -o StrictHostKeyChecking=accept-new -o BatchMode=yes -o ConnectTimeout=15")

step "Dosyalar gönderiliyor: $SSH_USER@$HOST:$REMOTE (sürüm $REV, $APP_ENV)"
ssh_run true || die "sunucuya bağlanılamadı: $SSH_USER@$HOST (anahtar: $SSH_KEY)"
ssh_run "command -v docker >/dev/null && command -v rsync >/dev/null" ||
	die "sunucuda docker ya da rsync yok: önce deploy/server-setup.sh"
ssh_run "install -d -m 0750 $REMOTE $REMOTE/api $REMOTE/deploy && install -d -m 0755 $REMOTE/spec"
# .p8 anahtarı ortamda yazılıysa sunucuda olmalı; yoksa API açılmaz (docs/launch/production.md, APNs).
for key in APNS_KEY_FILE APPLE_SIWA_KEY_FILE; do
	v=$(envval "$key")
	[ -n "$v" ] || continue
	ssh_run "test -r $REMOTE/secrets/${v##*/}" ||
		die "$key: sunucuda $REMOTE/secrets/${v##*/} yok. Yükle: scp ${v##*/} $SSH_USER@$HOST:/tmp/ && ssh ... 'install -m 0440 -o root -g 65532 /tmp/${v##*/} $REMOTE/secrets/ && rm /tmp/${v##*/}'"
done
rsync "${RSYNC_OPTS[@]}" --exclude tmp/ --exclude bin/ --exclude '*.log' --exclude coverage.out \
	"$ROOT/api/" "$SSH_USER@$HOST:$REMOTE/api/"
rsync "${RSYNC_OPTS[@]}" --exclude secrets/ --exclude '*.p8' \
	"$ROOT/deploy/" "$SSH_USER@$HOST:$REMOTE/deploy/"
# Örnek veri setleri: API konteynerinde /spec (inceleme hesabı ve /review aracı).
rsync "${RSYNC_OPTS[@]}" --include 'mock-data*.json' --include 'demo/' --include 'demo/*.json' --exclude '*' \
	"$ROOT/spec/" "$SSH_USER@$HOST:$REMOTE/spec/"
ssh_run "umask 077 && cat > $REMOTE/deploy/.env.tmp && mv $REMOTE/deploy/.env.tmp $REMOTE/deploy/.env" <"$ENV_FILE"

step "Sunucuda kuruluyor (imaj derlemesi birkaç dakika sürebilir)"
ssh_run "bash -s" <<'REMOTE_SCRIPT'
set -euo pipefail
cd /opt/yabidi/deploy
compose() { docker compose -f docker-compose.prod.yml "$@"; }
# buildx eklentisi yoksa compose kendi derleyicisini kullanır.
if ! docker buildx version >/dev/null 2>&1; then export COMPOSE_BAKE=false; fi
# 443'ü "yabidi" dışında bir compose projesi tutuyorsa Caddy açılamaz.
others=$(docker ps --filter publish=443 --format '{{.Label "com.docker.compose.project"}}' | grep -vx yabidi || true)
if [ -n "$others" ]; then
	echo "HATA: 443'ü başka bir proje kullanıyor: $others (önce onu durdur)" >&2
	exit 1
fi
compose config --quiet
# Çalışan bir Mongo varsa yeni yönetici hesabı onda geçmeli (birimi kuran değerler);
# yoksa Mongo'yu yeniden oluşturmadan dur.
running=$(docker ps --filter label=com.docker.compose.project=yabidi --filter label=com.docker.compose.service=mongo --format '{{.Names}}' | head -n 1)
if [ -n "$running" ]; then
	root_user=$(grep -E '^MONGO_ROOT_USER=' .env | tail -n 1 | cut -d= -f2-)
	root_pass=$(grep -E '^MONGO_ROOT_PASSWORD=' .env | tail -n 1 | cut -d= -f2-)
	if ! docker exec "$running" mongosh --quiet --username "$root_user" --password "$root_pass" \
		--authenticationDatabase admin --eval 'db.adminCommand({ping: 1}).ok' >/dev/null 2>&1; then
		echo "HATA: MONGO_ROOT_USER/MONGO_ROOT_PASSWORD çalışan Mongo'da geçmiyor; birimi kuran değerleri yaz" >&2
		exit 1
	fi
fi
echo "--- Mongo"
compose up -d --wait --wait-timeout 180 mongo
# </dev/null: betik bash'e stdin'den geliyor; compose exec stdin'i okursa betiğin geri kalanını yutar.
compose exec -T mongo sh -c 'mongosh --quiet --username "$MONGO_INITDB_ROOT_USERNAME" --password "$MONGO_INITDB_ROOT_PASSWORD" --authenticationDatabase admin admin /docker-entrypoint-initdb.d/10-app-user.js' </dev/null
echo "--- API ve Caddy"
if ! compose up -d --build --remove-orphans --wait --wait-timeout 300; then
	compose ps
	compose logs --tail=80 api caddy
	exit 1
fi
# Caddyfile tek dosya olarak bağlı: rsync yeni dosyayı yeniden adlandırarak yazar, çalışan
# konteyner eskisini görmeye devam eder. İçerik farklıysa Caddy yeniden oluşturulur.
if ! compose exec -T caddy cat /etc/caddy/Caddyfile </dev/null | cmp -s - Caddyfile; then
	echo "--- Caddyfile değişti: Caddy yeniden oluşturuluyor"
	compose up -d --force-recreate --wait --wait-timeout 120 caddy
fi
compose ps
docker image prune -f >/dev/null
REMOTE_SCRIPT

step "https://$DOMAIN/healthz bekleniyor"
RESOLVE=()
if matches "$HOST" '^[0-9]+(\.[0-9]+){3}$'; then
	RESOLVE=(--resolve "$DOMAIN:443:$HOST")
fi
body=""
for _ in $(seq 1 36); do
	if body=$(curl -fsS --max-time 5 ${RESOLVE[@]+"${RESOLVE[@]}"} -H "X-Yabidi-Key: $CLIENT_KEY" "https://$DOMAIN/healthz" 2>/dev/null); then
		break
	fi
	body=""
	sleep 5
done
if [ -z "$body" ]; then
	warn "https://$DOMAIN/healthz 3 dakikada yanıt vermedi"
	echo "DNS: $DOMAIN → ${RESOLVED:-?} (sunucu: $HOST). Sertifika için A kaydı sunucuyu göstermeli."
	echo "Günlükler: ssh -i $SSH_KEY $SSH_USER@$HOST 'cd $REMOTE/deploy && docker compose -f docker-compose.prod.yml logs --tail=100 caddy api'"
	exit 1
fi
hidden=$(curl -s -o /dev/null -w '%{http_code}' --max-time 5 ${RESOLVE[@]+"${RESOLVE[@]}"} "https://$DOMAIN/healthz" || true)
client_config=$(curl -fsS --max-time 5 ${RESOLVE[@]+"${RESOLVE[@]}"} -H "X-Yabidi-Key: $CLIENT_KEY" "https://$DOMAIN/v1/config" 2>/dev/null || echo "?")
ssh_run "echo '$(date -u +%Y-%m-%dT%H:%M:%SZ) $REV $APP_ENV' >> $REMOTE/deploys.log"
echo "healthz: $body"
echo "config: $client_config"
echo "anahtarsız istek: HTTP $hidden (404 beklenir)"
# API'nin açılışta yazdığı canlı uyarıları (eksik Resend, APNs, Anthropic, Sign in with Apple…).
alerts=$(ssh_run "cd $REMOTE/deploy && docker compose -f docker-compose.prod.yml logs --no-log-prefix --since 15m api 2>/dev/null | grep '\"alert\":true' | grep -o '\"msg\":\"[^\"]*\"' | sort -u" || true)
if [ -n "$alerts" ]; then
	echo "API uyarıları:"
	printf '%s\n' "$alerts" | sed 's/^"msg":"/  - /; s/"$//'
fi
echo "Kurulum tamam: https://$DOMAIN (sürüm $REV)"
