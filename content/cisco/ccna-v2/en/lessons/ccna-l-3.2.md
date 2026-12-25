---
id: ccna-l-3.2
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-3.2]
lang: en
title: "Troubleshooting IPv4 and IPv6 static routes: default, network, host and floating static"
summary: "Configuring each kind of static route on IOS for IPv4 and IPv6, the next hop forms and when each is needed, and the mistakes that make static routes fail silently, including a floating static that never takes over."
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-24
  - url: https://www.rfc-editor.org/rfc/rfc8200
    title: "RFC 8200, Internet Protocol, Version 6 (IPv6) Specification (IETF)"
    checked: 2026-11-24
    expect: ["IPv6"]
  - url: https://www.rfc-editor.org/rfc/rfc4632
    title: "RFC 4632, Classless Inter-domain Routing (CIDR) (IETF)"
    checked: 2026-11-24
    expect: ["Classless Inter-domain Routing"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Branch Failover Post-Mortem: Upstream Fiber Broke, Yet the Floating Static LTE Route Never Activated
A branch router runs a primary static default route via fiber ISP and a floating static default route (AD 5) via backup LTE. Last Tuesday the ISP suffered an upstream core failure beyond the branch demarc: the local fiber Ethernet port stayed `up/up`, so the primary static route never withdrew and the branch sat offline for three hours. Auditing the router also uncovered a wrong partner mask, an unreachable host-route next hop, and an invalid IPv6 link-local static route.
:::

## Four static route types across IPv4 and IPv6

IPv4 static routes take **dotted-decimal masks** (`255.255.0.0`); IPv6 static routes take **prefix-length notation** (`/48`), and IPv6 forwarding requires **`ipv6 unicast-routing`** globally:

| Route type | IPv4 IOS XE syntax | IPv6 IOS XE syntax | Typical use |
|---|---|---|---|
| **Default** | `ip route 0.0.0.0 0.0.0.0 203.0.113.1` | `ipv6 route ::/0 2001:db8:f::1` | Gateway of last resort toward ISP/core |
| **Network** | `ip route 10.80.0.0 255.255.0.0 10.1.1.2` | `ipv6 route 2001:db8:80::/48 2001:db8:1::2` | Reach a specific remote partner or stub subnet |
| **Host** | `ip route 10.9.9.9 255.255.255.255 10.1.1.2` | `ipv6 route 2001:db8:9::9/128 2001:db8:1::2` | Pin traffic for one exact server (`/32` or `/128`) |
| **Floating static** | `ip route 0.0.0.0 0.0.0.0 198.51.100.1 5` | `ipv6 route ::/0 2001:db8:e::1 5` | Backup route with higher AD than primary |

### Choosing the Administrative Distance for a floating static

A **floating static route** enters the RIB **only when the primary route disappears**. Its configured AD must strictly exceed the primary source's AD:
- Backing up a **primary static route (AD 1)** -> set floating AD to `5` or `10`.
- Backing up an **EIGRP route (AD 90)** -> set floating AD `> 90` (e.g., `100`).
- Backing up an **OSPF route (AD 110)** -> set floating AD `> 110` (e.g., `120` or `200`).

## Next-hop forms: recursive, directly attached, and fully specified

| Next-hop style | Example | Exact router behavior |
|---|---|---|
| **Next-hop IP only (recursive)** | `ip route 10.80.0.0 255.255.0.0 10.1.1.2` | Router resolves `10.1.1.2` via another route in the RIB; **silently not installed** if `10.1.1.2` is unreachable |
| **Exit interface only** | `ip route 10.80.0.0 255.255.0.0 Serial0/1/0` | Fine on point-to-point serial links; **avoid on Ethernet** (causes excessive Proxy ARP lookups for every destination IP) |
| **Fully specified (interface + next-hop IP)** | `ip route 10.80.0.0 255.255.0.0 Gi0/0/1 10.1.1.2` | Eliminates recursive lookup AND avoids Ethernet Proxy ARP; **MANDATORY for IPv6 `FE80::` link-local next hops** |

## Auditing four real static-route bugs on `Branch`

```text
Branch# show running-config | include ip route|ipv6 route
ip route 0.0.0.0 0.0.0.0 203.0.113.1
ip route 0.0.0.0 0.0.0.0 198.51.100.1 5
ip route 10.80.0.0 255.255.255.0 10.1.1.2
ip route 10.9.9.9 255.255.255.255 10.1.1.6
ipv6 route ::/0 fe80::1
```

Look closely at all four faults found in one audit:
1. **Untracked primary default route**: because the local Ethernet link to the fiber CPE stayed `up/up` during the ISP upstream outage, `203.0.113.1` stayed reachable on the connected subnet, so the primary static route never withdrew and the floating LTE route (`AD 5`) stayed idle. Tying the primary route to **IP SLA + `track 1`** removes the primary route automatically whenever ICMP probes to an upstream target fail.
2. **Wrong mask on partner route**: partner owns `10.80.0.0/16`, yet `255.255.255.0` covers only `10.80.0.0/24`; hosts in `10.80.1.x..10.80.255.x` fall through to the ISP default route.
3. **Unreachable next hop on host route**: `10.1.1.6` is not in any connected subnet, so `10.9.9.9/32` silently fails to install in `show ip route static`. Fix next hop to `10.1.1.2`.
4. **IPv6 link-local next hop missing exit interface**: `ipv6 route ::/0 fe80::1` is invalid because `fe80::1` can exist on every interface; must be **`ipv6 route ::/0 GigabitEthernet0/0/0 fe80::1`**.

```text
! Corrected config with IP SLA object tracking for real failover
ip sla 1
 icmp-echo 203.0.113.1 source-interface GigabitEthernet0/0/0
 frequency 10
ip sla schedule 1 life forever start-time now
track 1 ip sla 1 reachability

ip route 0.0.0.0 0.0.0.0 203.0.113.1 track 1
ip route 0.0.0.0 0.0.0.0 198.51.100.1 5
ip route 10.80.0.0 255.255.0.0 10.1.1.2
ip route 10.9.9.9 255.255.255.255 10.1.1.2
ipv6 route ::/0 GigabitEthernet0/0/0 fe80::1
```

Verify installation with `show ip route static`, `show ipv6 route static`, `show ip route 10.80.1.5`, and `show track 1`. Remember also that routing is **bidirectional**: a perfect static route from Branch to HQ still fails if HQ lacks a return route back to the branch LAN.

### Floating static failover timing, Proxy ARP hazards, and IPv6 details

Several subtle IOS XE behaviors separate reliable static backups from silent blackholes:
- **Why exit-interface-only static routes hurt Ethernet LANs**: writing `ip route 10.80.0.0 255.255.0.0 GigabitEthernet0/0/1` without a next-hop IP tells the router that **every IP inside `10.80.0.0/16`** is directly attached on that Ethernet segment. The router sends a separate ARP broadcast for every single remote server IP (`10.80.1.10`, `10.80.1.11`, ...), bloating the ARP table and relying on the upstream router having **Proxy ARP** enabled. Using a **next-hop IP** or **fully specified (`Gi0/0/1 10.1.1.2`)** static route resolves only one ARP entry for `10.1.1.2` and keeps routing crisp even when Proxy ARP is disabled.
- **Tuning IP SLA thresholds to avoid route flapping**: a single dropped ping over LTE/WAN should never flip a branch default route back and forth every 10 seconds. Production IP SLA templates combine `frequency 10` with `timeout 3000` and `track 1` `delay down 15 up 30` so three consecutive missed probes withdraw the primary route cleanly and the fiber link must stay healthy for 30 seconds before reclaiming traffic.
- **IPv6 static routes with Global Unicast vs Link-Local next hops**: `ipv6 route ::/0 2001:db8:f::1` works recursively when the ISP uses a stable GUA gateway, whereas ISP handoffs using `FE80::1` require **`ipv6 route ::/0 GigabitEthernet0/0/0 FE80::1`** (and always verify `ipv6 unicast-routing` is present globally, or IOS XE accepts the static route without forwarding transit packets).

### Change-window verification and exam-option differentiation

After applying the four static-route fixes on `Branch`, verify four outputs: `show track 1` must report `State is Up`, `show ip route static` must show `S* 0.0.0.0/0 [1/0] via 203.0.113.1` active (while the AD `5` LTE backup stays hidden in `running-config` until `track 1` goes `Down`), `show ip route 10.80.1.5` must resolve via `10.1.1.2`, and `show ipv6 route ::/0` must list `via FE80::1, GigabitEthernet0/0/0`. Then shut down the primary test condition during maintenance to prove `track 1` drops `Down` and `198.51.100.1 [5/0]` enters the RIB within seconds. On CCNA exam questions, rule out any answer using AD `<=` the primary protocol for a floating backup, omitting the exit interface on an `FE80::` next hop, or using an exit-interface-only static route over multi-access Ethernet without noting the Proxy ARP risk.

`R1` learns `172.20.0.0/16` via OSPF (`AD 110`). An engineer adds a "backup" floating static route: `ip route 172.20.0.0 255.255.0.0 198.51.100.2 95`.

:::predict Predict before checking: why does this floating static route immediately hijack primary OSPF traffic?
Because AD **`95`** is **lower** than OSPF's default AD **`110`**, IOS XE prefers the static route immediately and drops the OSPF route from the RIB. To float cleanly behind OSPF, configure an AD strictly greater than `110` (for example `120` or `200`).
:::

:::warning Common static route pitfalls on CCNA 200-301 v2.0
- **Setting a floating static AD `<=` primary AD**: replaces the primary route instead of acting as backup (`AD 5` beats OSPF `110`!).
- **Assuming a static route detects remote upstream outages automatically**: stays installed as long as the local exit interface is `up/up` or next hop is resolvable; requires **IP SLA tracking** for remote path detection.
- **Omitting the egress interface on an IPv6 `FE80::` link-local next hop**: `ipv6 route ::/0 fe80::1` fails; always specify `ipv6 route ::/0 Gi0/0/0 fe80::1`.
- **Typing an unreachable next-hop IP**: IOS XE accepts the command into `running-config` yet silently omits it from `show ip route`.
- **Forgetting the reverse return route on the remote router**: forward packets arrive cleanly while replies are dropped.
:::

:::exam-lens CCNA 200-301 v2.0 objective 3.2 static routing checklist
- Configure and verify IPv4 and IPv6 default, network, host (`/32`, `/128`), and floating static routes (choosing AD strictly higher than the primary protocol).
- Contrast recursive next-hop IP, exit-interface-only (Ethernet Proxy ARP caveat), and fully specified routes (mandatory for IPv6 `FE80::` next hops).
- Diagnose silent static-route failures (unreachable next hop, wrong mask, missing `ipv6 unicast-routing`, missing return route, and untracked upstream outages solved by IP SLA tracking).
:::
