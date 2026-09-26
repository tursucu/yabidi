#!/usr/bin/env bash
# yabidi API'sini sunucuya kurar ya da günceller (kendi bilgisayarından çalıştır).
#
#   deploy/deploy.sh deploy/.env.test
#   DEPLOY_HOST=<IP> deploy/deploy.sh deploy/.env.test   # alan adı yerine IP'ye bağlan
#
# 1. Ortam dosyasını denetler (boş zorunlu değer, biçim, yasak ayar).
# 2. api/ ve deploy/ klasörlerini rsync ile /opt/yabidi'ye gönderir; ortam dosyası
#    sunucuda /opt/yabidi/deploy/.env olur (0600, yalnızca root).
# 3. Sunucuda Mongo'yu açar, API'nin Mongo hesabını eşitler (mongo-init/10-app-user.js),
#    sonra docker compose -f docker-compose.prod.yml up -d --build ile her şeyi kaldırır.
# 4. https://DOMAIN/healthz yanıt verene kadar bekler (X-Yabidi-Key ile) ve sonucu yazar.
#
# Ayarlar: SSH_KEY (varsayılan ~/.ssh/yabidi_hetzner), SSH_USER (root), DEPLOY_HOST (DOMAIN).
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
ssh_run "install -d -m 0750 $REMOTE $REMOTE/api $REMOTE/deploy"
rsync "${RSYNC_OPTS[@]}" --exclude tmp/ --exclude bin/ --exclude '*.log' --exclude coverage.out \
	"$ROOT/api/" "$SSH_USER@$HOST:$REMOTE/api/"
rsync "${RSYNC_OPTS[@]}" --exclude secrets/ --exclude '*.p8' \
	"$ROOT/deploy/" "$SSH_USER@$HOST:$REMOTE/deploy/"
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
ssh_run "echo '$(date -u +%Y-%m-%dT%H:%M:%SZ) $REV $APP_ENV' >> $REMOTE/deploys.log"
echo "healthz: $body"
echo "anahtarsız istek: HTTP $hidden (404 beklenir)"
echo "Kurulum tamam: https://$DOMAIN (sürüm $REV)"
