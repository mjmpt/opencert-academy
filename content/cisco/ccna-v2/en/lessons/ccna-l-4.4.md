---
id: ccna-l-4.4
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-4.4]
lang: en
title: "Diagnosing DNS records: A, AAAA, CNAME, MX, NS and PTR"
summary: "What each DNS record type does, how resolution works, how lookups fail after a change, and how to test name resolution from Windows, macOS, Linux and IOS devices."
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-25
  - url: https://www.rfc-editor.org/rfc/rfc1035
    title: "RFC 1035, Domain Names: Implementation and Specification (IETF)"
    checked: 2026-11-25
    expect: ["MX", "PTR", "CNAME"]
  - url: https://www.rfc-editor.org/rfc/rfc3596
    title: "RFC 3596, DNS Extensions to Support IP Version 6 (IETF)"
    checked: 2026-11-25
    expect: ["AAAA"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Hosting Cutover Incident: Four Post-Migration DNS Outages Hit Simultaneously
After migrating a web store to a new hosting provider on Saturday, Monday morning brings four separate tickets: (1) some IPv4 shoppers still hit the old server, (2) IPv6 shoppers cannot load the site at all, (3) order-confirmation emails bounce, and (4) firewall logs display bare IPs instead of server names. Checking **A, AAAA, CNAME, MX, NS, and PTR** records against both recursive caches and authoritative servers resolves every ticket systematically.
:::

## Core DNS record types and strict protocol rules

| Record Type | Maps | Concrete Example | Critical Exam Constraint |
|---|---|---|---|
| **`A`** | Hostname -> **IPv4** (32-bit) | `shop.example. A 203.0.113.80` | Standard forward IPv4 lookup |
| **`AAAA`** | Hostname -> **IPv6** (128-bit) | `shop.example. AAAA 2001:db8::80` | Dual-stack clients prefer AAAA; stale AAAA breaks IPv6 users even when `A` is updated |
| **`CNAME`** | Alias -> **Canonical hostname** | `www.shop.example. CNAME shop.example.` | **Cannot exist at zone apex** (`shop.example`) because apex holds `NS` and `SOA` |
| **`MX`** | Domain -> **Mail server name** + preference | `shop.example. MX 10 mail.shop.example.` | **Lower preference = higher priority**; must point to a **hostname** (with `A`/`AAAA`), never a bare IP or `CNAME` |
| **`NS`** | Zone -> **Authoritative name servers** | `shop.example. NS ns1.newhost.example.` | Must match between registrar parent delegation and zone file |
| **`PTR`** | **IP -> Hostname** (reverse lookup) | `80.113.0.203.in-addr.arpa. PTR shop.example.` | Lives in `in-addr.arpa` (reversed IPv4 octets) or `ip6.arpa` (reversed IPv6 nibbles); owned by IP block holder |

## Recursive caching, TTLs, and authoritative verification

When a client queries a name, its configured **recursive resolver** checks local cache first; on a miss it walks **Root -> TLD -> Authoritative (`NS`)** using iterative queries and caches the reply for **`TTL`** seconds:
- **Non-authoritative answer** (`nslookup` prints `Non-authoritative answer`; `dig` omits the **`aa`** flag): returned from a recursive cache, possibly stale up to the old TTL (e.g., `86400 s` = 24 hours). Even negative answers (`NXDOMAIN`) are cached for the zone's `SOA` minimum/negative TTL, which explains why testing a new hostname *before* creating its DNS record can leave resolvers returning `NXDOMAIN` after the record is added.
- **Authoritative answer** (`dig @ns1.newhost.example ...` shows the **`aa`** flag): comes directly from the zone's source of truth, bypassing every intermediate cache.
- **UDP 53 vs TCP 53 transport rule**: standard DNS queries and replies run over **UDP port `53`** for speed; DNS switches to **TCP port `53`** when a response exceeds the UDP payload limit (truncation flag `TC=1`, common with large `TXT`/DNSSEC replies) and for **zone transfers (`AXFR`/`IXFR`)** between primary and secondary name servers.
- **Migration best practice**: lower record TTLs to `300 s` (5 minutes) **at least 24 hours before** a cutover so cached answers expire rapidly on migration day, and confirm **`NS` glue/delegation records** at the domain registrar match the new authoritative provider before retiring the old DNS servers.

### Diagnosing all four migration failures via `dig`

```text
$ dig shop.example A +short
198.51.100.40                     # Stale cached A record (old 86,400 s TTL still expiring)

$ dig @ns1.newhost.example shop.example A +short
203.0.113.80                      # Authoritative server already serves new IPv4 cleanly

$ dig shop.example AAAA +short
2001:db8:40::40                   # Forgotten AAAA record -> IPv6 shoppers hit dead old host

$ dig shop.example MX +short
10 mail.oldhost.example.          # Stale MX -> inbound store emails bounce

$ dig -x 203.0.113.80 +short
                                  # Empty -> hosting provider must add PTR in in-addr.arpa
```

## Cross-platform DNS tools and Cisco IOS XE DNS behavior

| Platform | Query & Cache Commands |
|---|---|
| **Windows** | `nslookup`, `Resolve-DnsName`, `ipconfig /displaydns`, `ipconfig /flushdns` |
| **Linux / macOS** | `dig`, `dig -x <ip>` (reverse PTR), `host`, `nslookup` |
| **Cisco IOS XE** | `ip domain lookup`, `ip name-server 10.0.0.53`, `ip host <name> <ip>`, `no ip domain lookup` (stops typos triggering 30 s broadcast DNS hangs) |

Also remember **DNS search domains (suffixes)** and **Cisco IOS XE lookup behavior**:
- When a user types a short hostname (`fileserver`), the OS appends its configured search suffix (`fileserver.corp.example`). If FQDN lookups succeed while short names fail, inspect DHCP **Option 15** (`domain-name`) or the host's DNS suffix search list, and check DHCP **Option 6** (`dns-server`) to confirm clients point to the intended resolvers.
- On Cisco IOS XE, `ip domain lookup` is enabled by default. If an engineer mistypes an EXEC command without `ip name-server` configured, IOS broadcasts DNS queries to `255.255.255.255` and freezes the console for ~30 seconds while waiting for timeouts; production templates either configure reachable internal servers (`ip name-server 10.0.0.53 10.0.0.54`) or disable interactive CLI DNS resolution with **`no ip domain lookup`**. Inspect locally cached or static `ip host` mappings via **`show hosts`**.

### Step-by-step post-cutover verification and exam-option differentiation

During a hosting migration, separate **local cache**, **recursive resolver**, **authoritative server**, and **reverse IP ownership** cleanly before opening a vendor escalation:
1. Run `ipconfig /flushdns` (Windows) or query directly with `dig @ns1.newhost.example <record>` to prove whether the authoritative zone file is already correct (`aa` flag set).
2. Check both **`A`** and **`AAAA`** whenever clients run dual-stack; an un-updated `AAAA` record causes Happy Eyeballs browsers to hang or connect to the legacy host even when `A` looks right.
3. Verify **`MX`** targets point to an **`A`/`AAAA` hostname** (never a bare IP or `CNAME`) and remember lower preference numbers (`10`) take priority over higher backups (`20`).
4. Escalate missing **`PTR`** records to the **IP block owner** (ISP or cloud/hosting provider managing the `in-addr.arpa` / `ip6.arpa` delegation), because editing your forward domain zone will never populate reverse DNS.

### Split-horizon DNS and encrypted browser DNS traps

Enterprise networks frequently deploy **split-horizon (split-view) DNS**: internal Active Directory or Infoblox DNS servers return RFC 1918 private addresses (`10.1.50.80`) for `intranet.corp.example` or internal app endpoints, whereas external public authoritative servers either omit those internal records or return the DMZ NAT IP (`203.0.113.80`). When only remote VPN users or specific browser clients fail to reach an internal service after a migration, check two hidden culprits:
- **View mismatch / misconfigured forwarders**: confirm internal clients query the internal corporate DNS server (`Option 6`) rather than a public resolver (`8.8.8.8` / `1.1.1.1`), which receives only the external public view.
- **DNS over HTTPS (DoH) / DNS over TLS (DoT)**: modern browsers can bypass DHCP-assigned internal resolvers and send encrypted port 443 DoH queries straight to external providers, breaking internal split-horizon names until DoH bypass is disabled by enterprise browser policy.

:::predict Diagnose before checking: why does `mail.shop.example` reject inbound email after an admin sets `shop.example. MX 10 203.0.113.80`?
An **MX record must point to a domain name (hostname), never directly to an IP address** (and never to a CNAME alias). Replace the bare IP with `10 mail.shop.example.` and ensure `mail.shop.example.` has a valid `A` (and/or `AAAA`) record pointing to `203.0.113.80`.
:::

:::warning Common DNS record and migration pitfalls on CCNA 200-301 v2.0
- **Updating `A` while forgetting `AAAA`**: dual-stack IPv6 clients prioritize `AAAA` and fail even when IPv4 users succeed.
- **Placing a `CNAME` at the zone apex (`shop.example`)**: violates RFC 1035 because a `CNAME` cannot coexist with the mandatory `SOA` and `NS` records.
- **Confusing MX preference order**: **lower** numeric preference (`10`) is tried **first**; higher preference (`20`, `50`) is backup.
- **Trying to fix missing reverse PTR entries in your forward DNS zone**: `PTR` records live in `in-addr.arpa` / `ip6.arpa`, normally managed by the ISP or hosting provider owning the IP block.
- **Forgetting to lower TTL before a cutover**: changing TTL *during* the cutover does not clear resolvers that already cached yesterday's 24-hour TTL.
:::

:::exam-lens CCNA 200-301 v2.0 objective 4.4 DNS checklist
- Match `A`, `AAAA`, `CNAME`, `MX`, `NS`, and `PTR` records to their exact purpose, syntax rules (no apex CNAME, MX points to hostname with lower preference first, reversed `in-addr.arpa`/`ip6.arpa` PTR zones).
- Distinguish authoritative vs cached non-authoritative responses (`aa` flag), explain TTL caching effects during migrations, and troubleshoot DNS across Windows (`nslookup`, `ipconfig /flushdns`), Linux/macOS (`dig`), and IOS XE (`ip domain lookup`, `ip name-server`).
:::
