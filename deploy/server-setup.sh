#!/usr/bin/env bash
# yabidi sunucusunun kurulumu: Ubuntu 24.04 ya da 26.04, root olarak, SSH üzerinden.
#
#   ssh -i ~/.ssh/yabidi_hetzner root@<IP> 'bash -s' < deploy/server-setup.sh
#
# Tekrar çalıştırılabilir: yapılmış adımı atlar, değişecek dosyanın eskisini
# yanına .bak olarak saklar. İsteğe bağlı ayarlar (komutun başına yazılır):
#   AUTO_REBOOT=04:30  güvenlik güncellemesi yeniden başlatma isterse bu saatte (UTC) yeniden başlat
#   SKIP_UPGRADE=1     paket yükseltmesini atla (Docker yükseltmesi konteynerleri yeniden başlatır)
#   ör. ssh ... 'AUTO_REBOOT=04:30 bash -s' < deploy/server-setup.sh
#
# Yapılanlar: paket güncelleme, otomatik güvenlik güncellemeleri, ufw (22, 80, 443
# tcp ve udp), fail2ban (sshd), SSH yalnızca anahtarla, 2 GB takas, Docker +
# compose + buildx, /opt/yabidi düzeni ve günlük yedek zamanlaması.
set -euo pipefail

log() { printf '\n==> %s\n' "$*"; }
warn() { printf 'UYARI: %s\n' "$*" >&2; }
die() {
	printf 'HATA: %s\n' "$*" >&2
	exit 1
}

[ "$(id -u)" -eq 0 ] || die "root olarak çalıştır"
# shellcheck disable=SC1091
. /etc/os-release
[ "${ID:-}" = ubuntu ] || die "yalnızca Ubuntu desteklenir (bu: ${PRETTY_NAME:-bilinmiyor})"
case "${VERSION_ID:-}" in
24.04 | 26.04) ;;
*) warn "denenmiş sürümler 24.04 ve 26.04; bu sunucu ${VERSION_ID:-?}" ;;
esac
CODENAME=${UBUNTU_CODENAME:-${VERSION_CODENAME:-}}
[ -n "$CODENAME" ] || die "Ubuntu kod adı okunamadı"

export DEBIAN_FRONTEND=noninteractive NEEDRESTART_MODE=l
APT_OPTS=(-y -q -o Dpkg::Options::=--force-confdef -o Dpkg::Options::=--force-confold)

# write_file YOL KİP < içerik: dosya aynıysa dokunmaz (1 döner); değişecekse
# eskisini YOL.<zaman>.bak olarak saklar, yenisini yazar (0 döner). BACKUP son yedektir.
BACKUP=""
write_file() {
	local path=$1 mode=$2 tmp
	tmp=$(mktemp)
	cat >"$tmp"
	BACKUP=""
	if [ -f "$path" ] && cmp -s "$tmp" "$path"; then
		rm -f "$tmp"
		return 1
	fi
	if [ -f "$path" ]; then
		BACKUP="$path.$(date +%Y%m%d%H%M%S).bak"
		cp -p "$path" "$BACKUP"
	fi
	install -m "$mode" "$tmp" "$path"
	rm -f "$tmp"
	return 0
}

log "Paketler"
apt-get update -q
if [ -z "${SKIP_UPGRADE:-}" ]; then
	apt-get "${APT_OPTS[@]}" full-upgrade
fi
apt-get "${APT_OPTS[@]}" install ca-certificates curl rsync cron ufw fail2ban python3-systemd unattended-upgrades

log "Otomatik güvenlik güncellemeleri"
APT_DUMP=$(apt-config dump)
if grep -q '^APT::Periodic::Unattended-Upgrade "1";' <<<"$APT_DUMP" &&
	grep -q '^APT::Periodic::Update-Package-Lists "1";' <<<"$APT_DUMP"; then
	echo "zaten açık"
else
	write_file /etc/apt/apt.conf.d/20auto-upgrades 0644 <<'EOF' || true
APT::Periodic::Update-Package-Lists "1";
APT::Periodic::Unattended-Upgrade "1";
EOF
	echo "açıldı"
fi
if [ -n "${AUTO_REBOOT:-}" ]; then
	printf '%s' "$AUTO_REBOOT" | grep -Eq '^([01][0-9]|2[0-3]):[0-5][0-9]$' || die "AUTO_REBOOT SS:DD olmalı (ör. 04:30)"
	if write_file /etc/apt/apt.conf.d/52yabidi-reboot 0644 <<EOF; then
// yabidi (server-setup.sh): güncelleme yeniden başlatma isterse bu saatte (sunucu saati, UTC).
Unattended-Upgrade::Automatic-Reboot "true";
Unattended-Upgrade::Automatic-Reboot-Time "$AUTO_REBOOT";
EOF
		echo "gerekirse her gün $AUTO_REBOOT'te yeniden başlar"
	fi
fi

log "Güvenlik duvarı (ufw): 22/tcp, 80/tcp, 443/tcp, 443/udp"
ufw default deny incoming >/dev/null
ufw default allow outgoing >/dev/null
for rule in 22/tcp 80/tcp 443/tcp 443/udp; do
	ufw allow "$rule" >/dev/null
done
ufw --force enable >/dev/null
ufw status | sed -n '1,20p'

log "fail2ban (sshd)"
if write_file /etc/fail2ban/jail.d/yabidi.local 0644 <<'EOF'; then
# yabidi (server-setup.sh): SSH'ta 10 dakikada 5 hatalı girişe 1 saat yasak.
[sshd]
enabled = true
backend = systemd
maxretry = 5
findtime = 10m
bantime = 1h
EOF
	fail2ban-client -t >/dev/null || die "fail2ban yapılandırması geçersiz (/etc/fail2ban/jail.d/yabidi.local)"
	systemctl restart fail2ban
fi
systemctl enable --now fail2ban >/dev/null 2>&1
fail2ban-client status sshd 2>/dev/null | sed -n '1,4p' || warn "fail2ban sshd hapsi okunamadı"

log "SSH: yalnızca anahtarla giriş"
[ -s /root/.ssh/authorized_keys ] || die "/root/.ssh/authorized_keys boş: anahtar eklemeden parola girişi kapatılmaz"
SSHD_CONF=/etc/ssh/sshd_config.d/10-yabidi.conf
if write_file "$SSHD_CONF" 0644 <<'EOF'; then
# yabidi (server-setup.sh): yalnızca anahtarla giriş; root yalnızca anahtarla.
PubkeyAuthentication yes
PasswordAuthentication no
KbdInteractiveAuthentication no
PermitEmptyPasswords no
PermitRootLogin prohibit-password
X11Forwarding no
EOF
	mkdir -p /run/sshd
	if ! sshd -t; then
		if [ -n "$BACKUP" ]; then cp -p "$BACKUP" "$SSHD_CONF"; else rm -f "$SSHD_CONF"; fi
		die "sshd yapılandırması geçersiz; $SSHD_CONF eski hâline döndü"
	fi
	systemctl reload ssh 2>/dev/null || systemctl reload sshd 2>/dev/null ||
		warn "ssh yeniden yüklenemedi; yeni ayar bir sonraki açılışta geçerli olur"
fi
sshd -T 2>/dev/null | grep -Ei '^(pubkeyauthentication|passwordauthentication|kbdinteractiveauthentication|permitrootlogin) ' || true

log "Takas (2 GB)"
if [ -n "$(swapon --show --noheadings)" ]; then
	swapon --show --noheadings
else
	if [ ! -f /swapfile ]; then
		fallocate -l 2G /swapfile || dd if=/dev/zero of=/swapfile bs=1M count=2048 status=none
		chmod 600 /swapfile
		mkswap /swapfile >/dev/null
	fi
	swapon /swapfile
	grep -Eq '^[[:space:]]*/swapfile[[:space:]]' /etc/fstab || echo '/swapfile none swap sw 0 0' >>/etc/fstab
	echo "/swapfile açıldı"
fi
if write_file /etc/sysctl.d/60-yabidi.conf 0644 <<'EOF'; then
# yabidi (server-setup.sh): takası az kullan; HTTP/3 (QUIC) için UDP arabellekleri.
vm.swappiness = 10
net.core.rmem_max = 7500000
net.core.wmem_max = 7500000
EOF
	sysctl -q -p /etc/sysctl.d/60-yabidi.conf
fi

log "Docker"
if command -v docker >/dev/null 2>&1; then
	# Kurulu Docker'ın kaynağı değiştirilmez (ör. Ubuntu arşivindeki docker.io); eksik eklenti aynı kaynaktan.
	if dpkg -s docker-ce >/dev/null 2>&1; then SRC=docker; else SRC=ubuntu; fi
	echo "kurulu: $(docker --version) (kaynak: $SRC)"
elif curl -fsSL -o /dev/null "https://download.docker.com/linux/ubuntu/dists/$CODENAME/Release"; then
	SRC=docker
	for pkg in docker.io docker-doc docker-compose docker-compose-v2 podman-docker containerd runc; do
		if dpkg -s "$pkg" >/dev/null 2>&1; then apt-get "${APT_OPTS[@]}" remove "$pkg"; fi
	done
	install -m 0755 -d /etc/apt/keyrings
	curl -fsSL https://download.docker.com/linux/ubuntu/gpg -o /etc/apt/keyrings/docker.asc
	chmod a+r /etc/apt/keyrings/docker.asc
	write_file /etc/apt/sources.list.d/docker.sources 0644 <<EOF || true
Types: deb
URIs: https://download.docker.com/linux/ubuntu
Suites: $CODENAME
Components: stable
Signed-By: /etc/apt/keyrings/docker.asc
EOF
	apt-get update -q
	apt-get "${APT_OPTS[@]}" install docker-ce docker-ce-cli containerd.io docker-buildx-plugin docker-compose-plugin
else
	SRC=ubuntu
	echo "Docker deposunda '$CODENAME' yok; Ubuntu arşivinden docker.io kuruluyor"
	apt-get "${APT_OPTS[@]}" install docker.io docker-compose-v2
fi
if ! docker compose version >/dev/null 2>&1; then
	if [ "$SRC" = docker ]; then pkg=docker-compose-plugin; else pkg=docker-compose-v2; fi
	apt-get "${APT_OPTS[@]}" install "$pkg"
fi
if ! docker buildx version >/dev/null 2>&1; then
	if [ "$SRC" = docker ]; then pkg=docker-buildx-plugin; else pkg=docker-buildx; fi
	if apt-cache show "$pkg" >/dev/null 2>&1; then
		apt-get "${APT_OPTS[@]}" install "$pkg"
	else
		warn "$pkg paketi yok; deploy.sh compose'un kendi derleyicisini kullanır (COMPOSE_BAKE=false)"
	fi
fi
systemctl enable --now docker >/dev/null 2>&1
docker compose version
docker buildx version 2>/dev/null || true

log "Klasörler"
install -d -m 0750 /opt/yabidi
# APNs anahtarı: API konteyneri root olmayan kullanıcıyla (uid/gid 65532) okur.
install -d -m 0750 -o root -g 65532 /opt/yabidi/secrets
install -d -m 0700 /var/backups/yabidi
ls -ld /opt/yabidi /opt/yabidi/secrets /var/backups/yabidi

log "Günlük yedek (03:30 UTC, deploy/backup.sh)"
if write_file /etc/cron.d/yabidi-backup 0644 <<'EOF'; then
# yabidi (server-setup.sh): günlük MongoDB yedeği; çıktı: journalctl -t yabidi-backup
SHELL=/bin/bash
PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin
30 3 * * * root [ -x /opt/yabidi/deploy/backup.sh ] && /opt/yabidi/deploy/backup.sh 2>&1 | logger -t yabidi-backup
EOF
	echo "zamanlandı"
else
	echo "zaten zamanlı"
fi

log "Bitti"
if [ -f /var/run/reboot-required ]; then
	warn "güncellemeler yeniden başlatma istiyor; uygun bir anda: reboot"
fi
echo "Sonraki adım (kendi bilgisayarından): deploy/deploy.sh deploy/.env.test"
