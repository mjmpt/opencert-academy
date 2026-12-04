#!/bin/sh
# Refreshes the nftables Cloudflare sets from Cloudflare's published lists.
# Keeps the old sets if a download fails or looks wrong, so the site never
# loses its only allowed source of web traffic.
set -eu
TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT
curl -fsS --max-time 20 https://www.cloudflare.com/ips-v4 -o "$TMP/v4"
curl -fsS --max-time 20 https://www.cloudflare.com/ips-v6 -o "$TMP/v6"
# Sanity check: expect at least 10 IPv4 and 5 IPv6 prefixes, nothing else.
[ "$(grep -cE '^[0-9.]+/[0-9]+$' "$TMP/v4")" -ge 10 ] || { echo "unexpected ips-v4 content" >&2; exit 1; }
[ "$(grep -cE '^[0-9a-f:]+/[0-9]+$' "$TMP/v6")" -ge 5 ] || { echo "unexpected ips-v6 content" >&2; exit 1; }
v4=$(grep -E '^[0-9.]+/[0-9]+$' "$TMP/v4" | paste -sd, -)
v6=$(grep -E '^[0-9a-f:]+/[0-9]+$' "$TMP/v6" | paste -sd, -)
nft -f - <<EOF
flush set inet filter cloudflare_v4
flush set inet filter cloudflare_v6
add element inet filter cloudflare_v4 { $v4 }
add element inet filter cloudflare_v6 { $v6 }
EOF
echo "cloudflare sets updated"
