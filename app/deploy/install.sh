#!/bin/sh
# Install or update OpenCert Academy on the VM from a release bundle made by
# deploy/package.sh. Run as root AFTER deploy/harden/harden.sh:
#   sh install.sh /root/oca-YYYYMMDD-HHMMSS.tar.gz
# Steps: verify checksum, unpack to /opt/oca/releases/<name>, check the content
# with the new binary, install unit and Caddyfile, switch /opt/oca/current,
# restart, wait for /healthz, and roll back to the previous release if the new
# one does not answer. Keeps the last 3 releases.
set -eu
[ "$(id -u)" = 0 ] || { echo "run as root" >&2; exit 1; }
[ $# -eq 1 ] || { echo "usage: sh install.sh <bundle.tar.gz>" >&2; exit 2; }
TAR=$(readlink -f "$1")
NAME=$(basename "$TAR" .tar.gz)
DIR=$(dirname "$TAR")

echo "== checksum"
if [ -f "$TAR.sha256" ]; then
	(cd "$DIR" && sha256sum -c "$NAME.tar.gz.sha256")
else
	echo "no $TAR.sha256 next to the bundle; refusing" >&2
	exit 1
fi

echo "== unpack"
install -d -m 0755 /opt/oca/releases
REL="/opt/oca/releases/$NAME"
rm -rf "$REL"
tar -C /opt/oca/releases -xzf "$TAR"
chown -R root:root "$REL"
chmod -R go-w "$REL"

echo "== content rules with the new binary"
OCA_ROOT="$REL/site" "$REL/bin/oca" check

echo "== settings"
install -d -m 0700 /etc/oca
install -d -m 0750 -o oca -g oca /var/lib/oca
if [ ! -f /etc/oca/oca.env ]; then
	install -m 0600 "$REL/deploy/oca.env.example" /etc/oca/oca.env
	SECRET=$(od -An -tx1 -N32 /dev/urandom | tr -d ' \n')
	sed -i "s/^OCA_SECRET=.*/OCA_SECRET=$SECRET/" /etc/oca/oca.env
	echo "Created /etc/oca/oca.env with a new OCA_SECRET."
	echo "Edit it now (OCA_BASE_URL, OCA_ALLOWLIST, OCA_ADMINS, SMTP), then run this script again."
	exit 0
fi
if grep -q '^OCA_SECRET=$' /etc/oca/oca.env; then
	echo "OCA_SECRET is empty in /etc/oca/oca.env" >&2
	exit 1
fi

echo "== systemd unit"
install -m 0644 "$REL/deploy/oca.service" /etc/systemd/system/oca.service
systemctl daemon-reload
systemctl enable oca >/dev/null

echo "== Caddy"
if ! command -v caddy >/dev/null 2>&1; then
	apt-get install -y -q caddy
fi
install -d -m 0755 -o caddy -g caddy /var/log/caddy
install -m 0644 "$REL/deploy/Caddyfile" /etc/caddy/Caddyfile.new
caddy validate --adapter caddyfile --config /etc/caddy/Caddyfile.new >/dev/null
mv /etc/caddy/Caddyfile.new /etc/caddy/Caddyfile

echo "== switch release"
PREV=$(readlink /opt/oca/current 2>/dev/null || true)
ln -sfn "$REL" /opt/oca/current.new
mv -T /opt/oca/current.new /opt/oca/current
systemctl restart oca

ADDR=$(sed -n 's/^OCA_ADDR=//p' /etc/oca/oca.env)
[ -n "$ADDR" ] || ADDR=127.0.0.1:8080
ok=0
for i in $(seq 1 30); do
	if curl -fsS "http://$ADDR/healthz" >/dev/null 2>&1; then ok=1; break; fi
	sleep 1
done
if [ "$ok" != 1 ]; then
	echo "new release did not answer on /healthz" >&2
	journalctl -u oca -n 30 --no-pager >&2 || true
	if [ -n "$PREV" ] && [ -d "$PREV" ]; then
		echo "rolling back to $PREV" >&2
		ln -sfn "$PREV" /opt/oca/current.new
		mv -T /opt/oca/current.new /opt/oca/current
		systemctl restart oca
	fi
	exit 1
fi
systemctl reload caddy 2>/dev/null || systemctl restart caddy

echo "== Litestream (only when /etc/oca/litestream.env exists)"
if [ -f /etc/oca/litestream.env ]; then
	if command -v litestream >/dev/null 2>&1; then
		install -m 0644 "$REL/deploy/litestream.yml" /etc/litestream.yml
		install -d /etc/systemd/system/litestream.service.d
		printf '[Service]\nEnvironmentFile=/etc/oca/litestream.env\n' > /etc/systemd/system/litestream.service.d/oca.conf
		systemctl daemon-reload
		systemctl enable --now litestream
		systemctl restart litestream
	else
		echo "litestream is not installed: see docs/go-live.md step 6" >&2
	fi
fi

echo "== keep the last 3 releases"
ls -1dt /opt/oca/releases/oca-* | tail -n +4 | while read -r old; do
	[ "$old" = "$REL" ] || rm -rf "$old"
done

echo "done: $NAME is live (previous: ${PREV:-none})"
