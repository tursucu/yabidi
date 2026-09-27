#!/usr/bin/env bash
# Günlük MongoDB yedeği (sunucuda root olarak). Mongo konteynerinde mongodump
# --gzip --archive çalışır; çıktı /var/backups/yabidi/yabidi-<UTC zaman>.archive.gz
# olur. RETENTION_DAYS günden (14) eski yedekler silinir.
#
# server-setup.sh her gece 03:30 UTC'de çalıştırır (/etc/cron.d/yabidi-backup):
#   30 3 * * * root [ -x /opt/yabidi/deploy/backup.sh ] && /opt/yabidi/deploy/backup.sh 2>&1 | logger -t yabidi-backup
# Elle: /opt/yabidi/deploy/backup.sh      Günlük: journalctl -t yabidi-backup
# Geri yükleme: deploy/README.md, "Yedek ve geri yükleme".
#
# Sunucu dışı kopya (isteğe bağlı): BACKUP_REMOTE doluysa (ör. r2-sifreli:yabidi-yedek)
# yedek rclone ile oraya da kopyalanır; uzakta BACKUP_REMOTE_RETENTION_DAYS günden (30)
# eskiler silinir. Değerler ortamdan ya da aynı klasördeki .env'den okunur. rclone ve uzak
# depo (Cloudflare R2 ya da Hetzner Storage Box, üstünde şifreleyen "crypt") sunucuda ayrıca
# kurulur; kimlik bilgileri /root/.config/rclone/rclone.conf'tadır, repoda değil
# (docs/launch/production.md, "Sunucu dışı yedek"). Boşsa yedek yalnızca bu sunucuda kalır.
set -euo pipefail

BACKUP_DIR=${BACKUP_DIR:-/var/backups/yabidi}
RETENTION_DAYS=${RETENTION_DAYS:-14}
DEPLOY_DIR=$(cd "$(dirname "$0")" && pwd)

# envfile_value ANAHTAR: .env'deki son değer (dosya kabukta açılmaz).
envfile_value() { grep -E "^$1=" "$DEPLOY_DIR/.env" 2>/dev/null | tail -n 1 | cut -d= -f2- || true; }
BACKUP_REMOTE=${BACKUP_REMOTE:-$(envfile_value BACKUP_REMOTE)}
REMOTE_RETENTION_DAYS=${BACKUP_REMOTE_RETENTION_DAYS:-$(envfile_value BACKUP_REMOTE_RETENTION_DAYS)}
REMOTE_RETENTION_DAYS=${REMOTE_RETENTION_DAYS:-30}

umask 077
mkdir -p "$BACKUP_DIR"
out="$BACKUP_DIR/yabidi-$(date -u +%Y%m%dT%H%M%SZ).archive.gz"
trap 'rm -f "$out.part"' EXIT

docker compose --project-directory "$DEPLOY_DIR" -f "$DEPLOY_DIR/docker-compose.prod.yml" exec -T mongo sh -c \
	'exec mongodump --quiet --username="$MONGO_INITDB_ROOT_USERNAME" --password="$MONGO_INITDB_ROOT_PASSWORD" --authenticationDatabase=admin --db=yabidi --gzip --archive' \
	>"$out.part"
[ -s "$out.part" ] || {
	echo "HATA: yedek boş" >&2
	exit 1
}
mv "$out.part" "$out"
echo "yedek: $out ($(du -h "$out" | cut -f1))"

# Sunucu dışı kopya: başarısızsa yerel yedek kalır, betik hata koduyla biter (günlükte görünür).
if [ -n "$BACKUP_REMOTE" ]; then
	if ! command -v rclone >/dev/null 2>&1; then
		echo "HATA: BACKUP_REMOTE=$BACKUP_REMOTE ama rclone kurulu değil (apt-get install -y rclone)" >&2
		exit 1
	fi
	rclone copy --no-traverse "$out" "$BACKUP_REMOTE"
	echo "sunucu dışı kopya: $BACKUP_REMOTE/$(basename "$out")"
	rclone delete --min-age "${REMOTE_RETENTION_DAYS}d" --include 'yabidi-*.archive.gz' "$BACKUP_REMOTE"
fi

# Saklama: RETENTION_DAYS günden eski yedekler silinir.
find "$BACKUP_DIR" -maxdepth 1 -type f -name 'yabidi-*.archive.gz' -mtime +"$((RETENTION_DAYS - 1))" -print -delete
