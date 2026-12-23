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

When a client queries a name, its configured **recursive resolver** checks local cache first; on a miss it walks **Root -> TLD -> Authoritative (`NS`)** and caches the reply for **`TTL`** seconds:
- **Non-authoritative answer** (`nslookup` prints `Non-authoritative answer`; `dig` omits `aa` flag): returned from a recursive cache, possibly stale up to the old TTL (e.g., `86400 s` = 24 hours).
- **Authoritative answer** (`dig @ns1.newhost.example ...` shows the **`aa`** flag): comes directly from the zone's source of truth.
- **Migration best practice**: lower record TTLs to `300 s` (5 minutes) **at least 24 hours before** a cutover so cached answers expire rapidly on migration day.

### Diagnosing all four migration failures via `dig`

```text
$ dig shop.example A +short
198.51.100.40                     # Stale cached A record (old 86,400 s TTL still expiring)

$ dig @ns1.newhost.example shop.example A +short
203.0.113.80                      # Authoritative server already serves new IPv4 cleanly

$ dig shop.example AAAA +short
2001:db8:old::40                  # Forgotten AAAA record -> IPv6 shoppers hit dead old host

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

Also remember **DNS search domains (suffixes)**: when a user types a short hostname (`fileserver`), the OS appends its configured search suffix (`fileserver.corp.example`). If FQDN lookups succeed while short names fail, inspect the DHCP Option 15 domain name or client search-suffix list.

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
