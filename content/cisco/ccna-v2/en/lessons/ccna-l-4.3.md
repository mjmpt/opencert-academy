---
id: ccna-l-4.3
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-4.3]
lang: en
title: "NAT and PAT on IOS XE: static, dynamic and overload"
summary: "Inside and outside, local and global addresses, configuring static NAT, dynamic NAT and PAT on IOS XE, reading the translation table, and the common reasons translation fails."
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-25
  - url: https://www.rfc-editor.org/rfc/rfc3022
    title: "RFC 3022, Traditional IP Network Address Translator (IETF)"
    checked: 2026-11-25
    expect: ["Network Address Port Translation"]
  - url: https://www.rfc-editor.org/rfc/rfc1918
    title: "RFC 1918, Address Allocation for Private Internets (IETF)"
    checked: 2026-11-25
    expect: ["10.0.0.0"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Edge Router Swap Incident: Only One PC Can Browse at a Time and Customer HTTPS Is Down
After replacing an edge router over the weekend for an 80-PC office (`192.168.1.0/24`) with one WAN IP (`203.0.113.5`) plus one spare public IP (`203.0.113.6`) for the web server (`192.168.1.10`), browsing works for only one workstation at a time and external customers cannot reach the web server at all. Correcting `ip nat inside`/`outside`, adding **`overload`** for PAT, and configuring Static NAT resolves all three failures cleanly.
:::

## The four Cisco NAT address terms (memorize exact meanings)

| NAT Term | Perspective & Exact Definition | Concrete Example |
|---|---|---|
| **Inside Local** | Real RFC 1918 private IP of an internal host (seen from inside) | `192.168.1.25` |
| **Inside Global** | Public IP representing that internal host on the Internet (seen from outside) | `203.0.113.5` |
| **Outside Local** | IP by which internal hosts reach an external destination (normally equals Outside Global) | `93.184.216.34` |
| **Outside Global** | Real public IP of the external Internet host | `93.184.216.34` |

Memory shortcut: **Inside / Outside** tells you *whose device* it is (yours vs the Internet's); **Local / Global** tells you *which side of the NAT router* you are looking from (inside private view vs outside public view).

## Tracing PAT (NAT Overload) and ACL order of operations

```oca-walkthrough
{
  "id": "ccna-l-4-3-nat-pat-flow",
  "mode": "flow",
  "title": "PAT (NAT Overload) Translation and Inbound ACL Order of Operations",
  "caption": "Watch two private PCs share one public IP (203.0.113.5) via unique source TCP ports, and notice which IP an inside vs outside ACL evaluates.",
  "trademark": "Original OpenCert Academy instructional diagram based on RFC 3022 NAPT and Cisco IOS XE NAT architecture. Cisco and CCNA are registered trademarks of Cisco Systems, Inc.",
  "nodes": [
    { "id": "pc", "label": "Inside Hosts (LAN)", "sub": "192.168.1.25 & .31 (Inside Local)" },
    { "id": "in", "label": "Gi0/0/1 (ip nat inside)", "sub": "Inbound ACL sees PRIVATE IP" },
    { "id": "nat", "label": "IOS XE PAT Table", "sub": "192.168.1.25:51000 <-> 203.0.113.5:1025" },
    { "id": "out", "label": "Gi0/0/0 (ip nat outside)", "sub": "Outbound ACL sees PUBLIC IP" },
    { "id": "web", "label": "Internet Server", "sub": "93.184.216.34:443 (Outside Global)" }
  ],
  "edges": [
    { "from": "pc", "to": "in" },
    { "from": "in", "to": "nat" },
    { "from": "nat", "to": "out" },
    { "from": "out", "to": "web" }
  ],
  "steps": [
    {
      "active": ["pc", "in"],
      "label": "Step 1: Private packet enters Gi0/0/1 (ip nat inside)",
      "note": "PC1 sends src 192.168.1.25:51000 -> dst 93.184.216.34:443. On inside-to-outside traffic, an inbound ACL on Gi0/0/1 runs BEFORE NAT and must match private IP 192.168.1.25."
    },
    {
      "active": ["nat"],
      "label": "Step 2: PAT translates source IP AND assigns a unique source port",
      "note": "ACL 1 permits 192.168.1.0/24. With 'overload', IOS XE rewrites PC1 to 203.0.113.5:1025 and PC2 (192.168.1.31:49822) to 203.0.113.5:1026, allowing thousands of sessions per public IP."
    },
    {
      "active": ["out", "web"],
      "label": "Step 3: Translated packet exits Gi0/0/0 (ip nat outside)",
      "note": "The Internet server sees source 203.0.113.5:1025 (Inside Global) and sends replies back to 203.0.113.5:1025."
    },
    {
      "active": ["nat", "pc"],
      "label": "Step 4: Return reply matches PAT table and translates back to PC1",
      "note": "On outside-to-inside return traffic, NAT reverses 203.0.113.5:1025 back to 192.168.1.25:51000 and forwards onto the LAN. Dynamic entries expire automatically after idle timeouts; static entries persist permanently."
    }
  ]
}
```

## Comparing Static NAT, Static PAT, Dynamic NAT, and PAT (Overload)

| NAT Variant | IOS XE Configuration | Ratio & Direction | Best Fit |
|---|---|---|---|
| **Static NAT** | `ip nat inside source static 192.168.1.10 203.0.113.6` | 1:1 permanent, bidirectional | Public web/mail servers needing dedicated IP |
| **Static PAT (Port Forward)** | `ip nat inside source static tcp 192.168.1.10 443 203.0.113.5 443` | 1:1 per TCP/UDP port | Publish one service sharing the router WAN IP |
| **Dynamic NAT (Pool)** | `ip nat inside source list 1 pool PUB` | 1:1 temporary from pool (exhausts quickly!) | Legacy; fails once active hosts exceed pool size |
| **PAT (NAT Overload)** | `ip nat inside source list 1 interface Gi0/0/0 overload` (or `pool PUB overload`) | Many:1 tracked by TCP/UDP port | **Standard enterprise Internet access** |

## Fixing the edge router and reading `show ip nat translations`

Three bugs broke the weekend cutover: `ip nat inside` and `ip nat outside` were swapped on the LAN/WAN interfaces, the 1-IP dynamic pool omitted **`overload`** (limiting the whole office to 1 simultaneous user), and static NAT for `192.168.1.10` was missing:

```text
interface GigabitEthernet0/0/1
 description LAN
 ip nat inside
interface GigabitEthernet0/0/0
 description ISP
 ip nat outside
!
access-list 1 permit 192.168.1.0 0.0.0.255
ip nat inside source list 1 interface GigabitEthernet0/0/0 overload
ip nat inside source static 192.168.1.10 203.0.113.6
```

Verify active sessions and interface roles:

```text
Router# show ip nat translations
Pro  Inside global       Inside local         Outside local       Outside global
---  203.0.113.6         192.168.1.10         ---                 ---
tcp  203.0.113.6:443     192.168.1.10:443     198.51.100.7:52114  198.51.100.7:52114
tcp  203.0.113.5:1025    192.168.1.25:51000   93.184.216.34:443   93.184.216.34:443
tcp  203.0.113.5:1026    192.168.1.31:49822   93.184.216.34:443   93.184.216.34:443
```

- Row 1 (`---`) is the permanent **Static NAT** entry (never times out). Even when zero traffic is flowing, static NAT stays anchored in the translation table so unsolicited external HTTPS connections to `203.0.113.6:443` always map straight to `192.168.1.10:443`. Notice in Row 2 how the `Outside local` and `Outside global` columns both show `198.51.100.7:52114`: because the router is not translating external Internet addresses, `Outside local` equals `Outside global`.
- Rows 3 and 4 prove **PAT (`overload`)**: two private PCs (`.25` and `.31`) share `203.0.113.5` simultaneously on unique translated source ports `1025` and `1026`. If two hosts happen to pick the same original ephemeral port (for example `51000`), PAT assigns distinct Inside Global ports (`1025` vs `1026`) so return packets never collide.
- Run **`show ip nat statistics`** to verify `Outside interfaces`, `Inside interfaces`, active translations, hits, **misses** (new flows creating dynamic entries), and pool exhaustion (`allocated: 5 (100%)` on a non-overloaded pool). If you modify a NAT rule or ACL during troubleshooting, existing dynamic sessions keep using old table entries until idle timeout expires unless you clear them with **`clear ip nat translation *`** (be aware this drops active user TCP sessions immediately, so schedule it carefully during business hours).

## Dynamic pool exhaustion, routing prerequisites, and VPN NAT exemption

Three subtle operational traps often break NAT deployments even when the base `ip nat inside source` syntax looks right:

1. **Dynamic NAT pool exhaustion without `overload`**: configuring `ip nat pool PUB 203.0.113.10 203.0.113.14 netmask 255.255.255.248` with `ip nat inside source list 1 pool PUB` provides only 5 public IPs. Once 5 internal hosts open sessions, the 6th host receives zero translations until an earlier entry times out. Appending **`overload`** converts the pool into PAT so each IP supports tens of thousands of simultaneous ports.
2. **Routing and ARP prerequisites on the ISP side**: NAT rewrites addresses **after** routing for outbound traffic (or before routing for inbound return traffic). The ISP must still route `203.0.113.6` (static NAT) toward `Gi0/0/0`, and the internal LAN switches must point their default gateway to `Gi0/0/1` (`192.168.1.1`). If `203.0.113.6` sits directly inside the connected ISP WAN subnet, IOS XE relies on proxy ARP on `Gi0/0/0` by default unless `no ip proxy-arp` was mistakenly configured.
3. **NAT exemption for Site-to-Site IPsec VPNs**: if the office also runs a VPN tunnel to `10.50.0.0/16` at HQ, a broad `access-list 1 permit 192.168.1.0 0.0.0.255` will translate VPN-bound traffic to `203.0.113.5` before crypto matching occurs, breaking tunnel traffic. Insert a `deny` ACE above the permit (`ip access-list extended NAT-ACL` -> `10 deny ip 192.168.1.0 0.0.0.255 10.50.0.0 0.0.255.255`, followed by `20 permit ip 192.168.1.0 0.0.0.255 any`) so LAN-to-HQ packets skip NAT cleanly.

### Exam-option differentiation: NAT types, columns, and ACL placement

- **Question gives `show ip nat translations` and asks for the internal host's real private IP**: read **`Inside local`** (second column), never `Inside global` (first column, public IP).
- **Only 1 user (or N users matching pool size) can reach the Internet**: missing **`overload`** on `ip nat inside source ...`.
- **External users cannot initiate sessions to an internal server behind PAT**: add **Static NAT** (`1:1` dedicated IP) or **Static PAT** (`tcp` / `udp` port forwarding).
- **Troubleshooting an empty NAT table**: verify **`ip nat inside`** and **`ip nat outside`** placement in `show ip nat statistics` and confirm the matching ACL actually permits the private source subnet.

Checking `show ip nat statistics` shows `Outside interfaces: Gi0/0/1` (LAN) and `Inside interfaces: Gi0/0/0` (ISP).

:::predict Diagnose before checking: why does `show ip nat translations` stay completely empty even though ACL 1 matches `192.168.1.0/24` and `overload` is configured?
**`ip nat inside` and `ip nat outside` are reversed**. IOS XE only evaluates `ip nat inside source ...` rules on packets crossing from an **`ip nat inside`** interface to an **`ip nat outside`** interface.
:::

:::warning Common NAT and PAT pitfalls on CCNA 200-301 v2.0
- **Omitting the `overload` keyword**: turns PAT into 1:1 Dynamic NAT, exhausting a small pool and breaking browsing for all subsequent users.
- **Reversing `ip nat inside` and `ip nat outside`**: produces zero translations; always verify interface roles in `show ip nat statistics`.
- **Confusing Inside Local vs Inside Global in `show ip nat translations`**: **Inside Global** is the **public** IP (printed first!); **Inside Local** is the **private** RFC 1918 IP (printed second!).
- **Writing an ACL on the wrong side of NAT**: an inbound ACL on the inside interface sees **Inside Local** (private) IPs; an outbound/inbound ACL on the outside interface sees **Inside Global** (public) IPs.
- **Forgetting that PAT alone cannot accept unsolicited inbound sessions**: publish internal servers with Static NAT or Static PAT (port forwarding).
:::

:::exam-lens CCNA 200-301 v2.0 objective 4.3 NAT & PAT checklist
- Define Inside Local, Inside Global, Outside Local, and Outside Global accurately and identify each column in `show ip nat translations`.
- Configure Static NAT, Static PAT, Dynamic NAT pools, and PAT (`overload`) on IOS XE with proper `ip nat inside` / `ip nat outside` markings and wildcard matching ACLs.
- Troubleshoot empty translation tables, pool exhaustion, reversed interface roles (`show ip nat statistics`), and NAT/ACL order of operations.
:::
