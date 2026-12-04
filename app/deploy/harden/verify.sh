#!/bin/sh
# Collects evidence for the launch checklist (S1 to S9, D1) on the VM.
# Usage: sudo sh verify.sh /path/to/evidence-dir
# Copy the resulting folder into docs/security/evidence/<date>/ in the repository.
set -u
OUT="${1:-/root/oca-evidence-$(date +%Y-%m-%d)}"
mkdir -p "$OUT"
run() { name="$1"; shift; echo "== $name"; { echo "\$ $*"; "$@"; echo "exit=$?"; } > "$OUT/$name.txt" 2>&1; }

run S1-sshd-effective sh -c "sshd -T | grep -Ei '^(permitrootlogin|passwordauthentication|kbdinteractiveauthentication|authenticationmethods|allowusers|maxauthtries)'"
run S2-S3-nftables nft list ruleset
run S4-unattended systemctl is-enabled unattended-upgrades
run S4-unattended-dryrun unattended-upgrade --dry-run --debug
run S5-fail2ban fail2ban-client status sshd
run S6-auditd auditctl -l
run S6-timesync timedatectl show -p NTPSynchronized -p Timezone
run S7-unit-security systemd-analyze security oca.service
run S7-process sh -c "ps -o user,pid,cmd -C oca"
run S8-env-perms stat -c '%a %U:%G %n' /etc/oca/oca.env
run S9-lynis lynis audit system --quick --no-colors
run D1-litestream systemctl status litestream --no-pager
run P1-log-retention sh -c "systemd-analyze cat-config systemd/journald.conf | grep -E '^(MaxRetentionSec|SystemMaxUse|Storage)'; journalctl --disk-usage"
run P2-app-maintenance sh -c "journalctl -u oca --since -2d --no-pager | grep -c 'maintenance run' || true"
run R1-release sh -c "readlink /opt/oca/current; ls -1dt /opt/oca/releases/oca-*; curl -fsS http://127.0.0.1:8080/healthz"
run ports ss -tlnp
echo "evidence written to $OUT"
