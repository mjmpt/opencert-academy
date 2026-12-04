#!/bin/sh
# Server hardening for the OpenCert Academy VM (Debian 13 or Ubuntu 24.04 LTS).
# Covers launch checklist items S1 to S7 and S9 tooling, D1 (Litestream).
# Run as root on a fresh VM AFTER you can log in with an SSH key as a sudo user:
#   sudo sh harden.sh --admin-user <name> [--admin-cidr 203.0.113.10/32]
# It is idempotent: running it again re-applies the same settings.
# Nothing here is applied on this PC; it is written for the production VM.
set -eu

ADMIN_USER=""
ADMIN_CIDR=""
while [ $# -gt 0 ]; do
	case "$1" in
	--admin-user) ADMIN_USER="$2"; shift 2 ;;
	--admin-cidr) ADMIN_CIDR="$2"; shift 2 ;;
	*) echo "unknown option $1" >&2; exit 2 ;;
	esac
done
HERE=$(cd "$(dirname "$0")" && pwd)

[ "$(id -u)" = 0 ] || { echo "run as root" >&2; exit 1; }
[ -n "$ADMIN_USER" ] || { echo "--admin-user is required" >&2; exit 2; }

# Safety: refuse to turn off SSH passwords unless the admin user has a key.
KEYS="/home/$ADMIN_USER/.ssh/authorized_keys"
if [ ! -s "$KEYS" ]; then
	echo "no SSH key in $KEYS; add one first or you will lock yourself out" >&2
	exit 1
fi

echo "== packages"
export DEBIAN_FRONTEND=noninteractive
apt-get update -q
apt-get install -y -q nftables unattended-upgrades fail2ban auditd chrony lynis curl ca-certificates

echo "== S1: SSH keys only, no root login"
install -m 0644 "$HERE/sshd-oca.conf" /etc/ssh/sshd_config.d/10-oca.conf
sed -i "s/^AllowUsers .*/AllowUsers $ADMIN_USER/" /etc/ssh/sshd_config.d/10-oca.conf
sshd -t
systemctl reload ssh 2>/dev/null || systemctl reload sshd

echo "== S3 and S2: nftables (80/443 from Cloudflare only, SSH from admin range)"
install -m 0755 "$HERE/update-cloudflare-ips.sh" /usr/local/sbin/oca-update-cloudflare-ips
install -m 0644 "$HERE/nftables.conf" /etc/nftables.conf
if [ -n "$ADMIN_CIDR" ]; then
	sed -i "s|@ADMIN_CIDR@|$ADMIN_CIDR|" /etc/nftables.conf
else
	# Without an admin range, SSH stays open to all but only with keys and fail2ban.
	# Prefer Tailscale or WireGuard plus --admin-cidr for checklist S2.
	sed -i "s|ip saddr @ADMIN_CIDR@ tcp dport 22 accept|tcp dport 22 accept|" /etc/nftables.conf
fi
nft -c -f /etc/nftables.conf
systemctl enable --now nftables
/usr/local/sbin/oca-update-cloudflare-ips
install -m 0644 "$HERE/oca-cloudflare-ips.service" /etc/systemd/system/
install -m 0644 "$HERE/oca-cloudflare-ips.timer" /etc/systemd/system/
systemctl daemon-reload
systemctl enable --now oca-cloudflare-ips.timer

echo "== S4: automatic security updates"
install -m 0644 "$HERE/20auto-upgrades" /etc/apt/apt.conf.d/20auto-upgrades
systemctl enable --now unattended-upgrades

echo "== S5: fail2ban"
install -m 0644 "$HERE/jail-oca.local" /etc/fail2ban/jail.d/oca.local
systemctl enable --now fail2ban
systemctl restart fail2ban

echo "== S6: auditd and time sync"
install -m 0640 "$HERE/audit-oca.rules" /etc/audit/rules.d/oca.rules
augenrules --load || true
systemctl enable --now auditd chrony

echo "== S7: app user and directories"
id oca >/dev/null 2>&1 || useradd --system --home /var/lib/oca --shell /usr/sbin/nologin oca
install -d -m 0750 -o oca -g oca /var/lib/oca
install -d -m 0755 /opt/oca/releases
install -d -m 0700 /etc/oca

echo "== log retention (30 days, Privacy Notice)"
install -d -m 0755 /etc/systemd/journald.conf.d
install -m 0644 "$HERE/journald-oca.conf" /etc/systemd/journald.conf.d/90-oca.conf
systemctl restart systemd-journald

echo "== kernel and network settings"
install -m 0644 "$HERE/sysctl-oca.conf" /etc/sysctl.d/90-oca.conf
sysctl --system >/dev/null

echo "done. Next: sh install.sh <bundle.tar.gz> (docs/go-live.md), then run verify.sh"
