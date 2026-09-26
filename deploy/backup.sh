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
# TODO: sunucu dışı kopya (ör. Hetzner Storage Box ya da S3 uyumlu depo, age ile
# şifreli). Şimdilik yedekler yalnızca bu sunucuda; sunucu kaybında veri de gider.
set -euo pipefail

BACKUP_DIR=${BACKUP_DIR:-/var/backups/yabidi}
RETENTION_DAYS=${RETENTION_DAYS:-14}
DEPLOY_DIR=$(cd "$(dirname "$0")" && pwd)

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

# Saklama: RETENTION_DAYS günden eski yedekler silinir.
find "$BACKUP_DIR" -maxdepth 1 -type f -name 'yabidi-*.archive.gz' -mtime +"$((RETENTION_DAYS - 1))" -print -delete
