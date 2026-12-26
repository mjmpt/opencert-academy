---
id: ccna-l-2.4b
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-2.4]
lang: en
title: "ping, extended ping and traceroute: testing reachability and finding where a path breaks"
summary: "How to read ping and traceroute symbols, how to use extended ping to set the source, size and repeat count, and what ICMP and TTL tell you about the path."
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-23
  - url: https://www.rfc-editor.org/rfc/rfc792
    title: "RFC 792, Internet Control Message Protocol"
    checked: 2026-11-23
    expect: ["Internet Control Message Protocol"]
  - url: https://www.rfc-editor.org/rfc/rfc791
    title: "RFC 791, Internet Protocol"
    checked: 2026-11-23
    expect: ["Internet Protocol"]
  - url: https://www.rfc-editor.org/rfc/rfc4443
    title: "RFC 4443, ICMPv6"
    checked: 2026-11-23
    expect: ["Internet Control Message Protocol"]
  - url: https://www.rfc-editor.org/rfc/rfc1191
    title: "RFC 1191, Path MTU Discovery"
    checked: 2026-12-26
    expect: ["Path MTU Discovery"]
  - url: https://www.rfc-editor.org/rfc/rfc4861
    title: "RFC 4861, Neighbor Discovery for IP version 6"
    checked: 2026-12-26
    expect: ["Neighbor Discovery"]
  - url: https://www.rfc-editor.org/rfc/rfc9293
    title: "RFC 9293, Transmission Control Protocol"
    checked: 2026-12-26
    expect: ["Maximum Segment Size"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Post-Change Incident: Branch Router Pings HQ Server, Yet Every Branch User Fails
After a routing change, BR1 can ping the payroll server at `10.100.5.20`. Laptops on the branch LAN (`192.168.40.0/24`) cannot reach it. A second ticket reports that small pings cross a VPN tunnel while large file transfers stall. Start by choosing the source address that represents each ticket. Then vary one parameter at a time.
:::

## ICMP ping symbols and what a reply truly proves

`ping` sends **ICMP Echo Request** packets (RFC 792 for IPv4, RFC 4443 for ICMPv6) and waits for **Echo Replies**. On Cisco IOS XE, every probe prints one compact status character:

```text
Symbol  Meaning
  !     Echo Reply received
  .     No reply before the timeout
  U     ICMP Destination Unreachable received
  M     Fragmentation required but DF set
  &     TTL expired in transit
```

A successful ping proves **bidirectional Layer 3 routing** between that **specific source IP** and destination IP, plus that ICMP is permitted along the path. It does **not** guarantee that TCP 443 or an application daemon is listening.

## Why plain `ping` misleads and when to use Extended Ping

Running plain `ping 10.100.5.20` from a router automatically sources packets from the **egress WAN interface** (e.g., `172.16.0.1`), which HQ knows how to reach. It completely fails to test whether HQ has a return route back to the **branch LAN (`192.168.40.0/24`)** or whether an ACL filters branch LAN sources.

**Extended ping** (either interactive `ping` -> `Extended commands [n]: y` or one-line IOS XE syntax) provides four high-value overrides:

| Extended option | One-line IOS XE syntax | Diagnostic question answered |
|---|---|---|
| **Source IP / interface** | `ping 10.100.5.20 source 192.168.40.1` | Does return routing, NAT, and ACL policy work for the **LAN subnet**? |
| **Repeat count** | `ping 10.100.5.20 repeat 100` | Is there intermittent 2% packet loss hidden by 5 probes? |
| **Datagram size + DF bit** | `ping 10.100.5.20 size 1500 df-bit` | Can a 1500-byte IPv4 datagram cross this path without fragmentation? |
| **Sweep range** | Interactive `Sweep range of sizes: y` | Pinpoints the exact byte threshold where a GRE/IPsec tunnel drops frames |

## How `traceroute` maps each hop using IP TTL

`traceroute` (IOS/Linux/macOS; `tracert` on Windows) sends three probes with **`TTL = 1`**, then `TTL = 2`, `TTL = 3`, and so on:
- Each router decrements TTL by 1. The router reducing TTL to **`0`** drops the packet and returns **ICMP Time Exceeded**, revealing its IP address and round-trip latency.
- **Protocol difference**: Cisco IOS and Linux send **UDP probes** to high ports (`33434+`), so the final destination answers with **ICMP Port Unreachable**; Windows `tracert` sends **ICMP Echo Requests**, so the destination answers with **ICMP Echo Reply**.

| `traceroute` clue | Operational meaning |
|---|---|
| `* * *` at hop 2, replies resume at hop 3 | No timely reply from hop 2. Later probes reached a router farther along the path. |
| Same pair of router IPs alternating repeatedly | **Layer 3 routing loop** |
| Stops at hop 3 with `H` or `N` unreachable code | Hop 3 actively rejected the packet (no route or ACL block) |
| RTT jumps from 12 ms to 140 ms at hop 4 | Compare several traces and the final RTT. Reply processing and the return path also affect the measurement. |

## Diagnosing both branch incidents from `BR1`

### 1. Check the route back to the branch

```text
BR1# ping 10.100.5.20
!!!!!  Success rate is 100 percent (5/5)

BR1# ping 10.100.5.20 source 192.168.40.1 repeat 10
Packet sent with a source address of 192.168.40.1
..........  Success rate is 0 percent (0/10)

BR1# traceroute 10.100.5.20 source 192.168.40.1
  1 172.16.0.2 12 msec 11 msec 12 msec
  2 172.16.0.6 19 msec 19 msec 20 msec
  3 10.100.0.1 22 msec 22 msec 21 msec
  4  *  *  *
```

HQ-R1 at hop 3 replied to the LAN source. Its reply already demonstrates a way back to that address. Check the payroll server’s default gateway and the route from that gateway to `192.168.40.1`. In this ticket, the server uses a different gateway from HQ-R1. A route lookup on the server’s gateway finds no matching branch route or default. Confirm the expected next hop with the routing team before changing it.

### 2. Narrow down the tunnel MTU

```text
BR1# ping 10.100.5.20 size 1500 df-bit
Packet sent with the DF bit set
MMMMM
Success rate is 0 percent (0/5)
```

An `M` means the datagram needed fragmentation while DF prevented it. A successful 1400-byte test and an `M` at 1420 narrow the path MTU to **1400 through 1419 bytes** on a stable path. Keep the source, destination and route fixed. Try 1410, then narrow the interval until consecutive sizes give different results. A timeout alone cannot establish this boundary.

If 1400 succeeds repeatedly and 1401 requires fragmentation, record 1400 as the measured limit. For IPv4 with 20-byte IP and TCP headers, that leaves 1360 bytes of TCP data. An MSS adjustment affects new TCP connections. It cannot change the size of an ICMP probe or repair a missing route.

### Asymmetric routing, IPv6 traceroute, and TCP vs ICMP blind spots

- **Asymmetric routing and stateful firewalls**: if `BR1` sends traffic to `HQ` over fiber (`Gi0/0/0`) while `HQ` returns packets through a backup tunnel (`Tu1`), plain `ping` may succeed if routers forward statelessly, yet an inline stateful firewall drops the return TCP `SYN-ACK` because it never saw the outbound `SYN`. Running `traceroute 10.100.5.20 source 192.168.40.1` from `BR1` AND running `traceroute 192.168.40.50 source 10.100.5.20` from the HQ side exposes asymmetric hops immediately.
- **IPv6 neighbors**. On Ethernet, resolve the next hop using Neighbor Discovery. For an on-link destination this is the destination itself. For a remote server it is usually a router. A cached entry can avoid a new solicitation. Specify the outgoing interface for a link-local address. IPv6 routers cannot fragment transit traffic, so ICMPv6 Packet Too Big messages matter for path MTU discovery.
- **Testing L4 reachability when ICMP is blocked**: if a server firewall drops ICMP Echo (`. . . . .`), `ping` proves nothing about port 443. Check the next hop with `show ip arp` for IPv4 or `show ipv6 neighbors` for IPv6, verify routing (`show ip route <dest>`), or test from the router/server with `telnet <ip> 443` / `curl` / `Test-NetConnection` to prove TCP three-way handshake completion.

### Change-window verification and exam-option differentiation

After the approved route change, repeat the LAN-sourced test and check payroll access from a branch laptop. For the tunnel ticket, repeat the DF tests and start a fresh file transfer. Record both outcomes. If a probe returns an explicit fragmentation error, feedback is reaching the sender. A path MTU black hole is a different symptom. Oversized packets disappear and the sender receives no usable feedback.

:::predict Diagnose before checking: why does `traceroute` show `* * *` at hop 2 yet reach hop 5 cleanly in 24 ms?
The later replies show that some probes made it past hop 2. The router might limit ICMP replies, or a reply could be delayed or filtered. Test the application from the affected laptop before ruling out intermittent loss.
:::

:::warning Common `ping` and `traceroute` pitfalls on CCNA 200-301 v2.0
- **Testing only with plain `ping` from a router**: defaults to the router's egress WAN IP and hides missing return routes or ACL blocks affecting the user LAN subnet.
- **Testing without DF**. A router may fragment a large IPv4 datagram. The reply then tells you little about the largest unfragmented size.
- **Declaring a router dead because it prints `* * *` mid-traceroute**: inspect whether later hops still answer before suspecting packet loss.
- **Assuming failed `ping` proves the server is offline**: host firewalls frequently drop ICMP Echo while permitting TCP 443/22.
- **Forgetting IOS abort shortcut**: press **Ctrl+Shift+6** (`^^`) to cancel a hung DNS lookup or long `traceroute`.
:::

:::exam-lens CCNA 200-301 v2.0 objective 2.4 `ping` & `traceroute` checklist
- Interpret IOS ping reply characters (reply, `.` timeout, `U` unreachable, `M` could not fragment, `&` TTL exceeded) and explain what a passing ping does and does not prove.
- Construct extended ping tests overriding `source`, `repeat`, `size`, and `df-bit` to isolate missing return routes, ACL filters, and tunnel MTU blackholes (`ip tcp adjust-mss`).
- Explain TTL-increment `traceroute` mechanics (ICMP Time Exceeded per hop; UDP probes on IOS vs ICMP probes on Windows) and diagnose loops vs filtered hops.
:::
