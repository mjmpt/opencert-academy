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
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Post-Change Incident: Branch Router Pings HQ Server, Yet Every Branch User Fails
Following an overnight routing adjustment, `BR1` pings HQ payroll server `10.100.5.20` with 100% success, yet no laptop on the branch LAN (`192.168.40.0/24`) can reach it. Separately, a VPN tunnel passes small pings cleanly while large SMB file transfers hang indefinitely. Mastering **extended `ping`**, **DF-bit MTU probing**, and **TTL-driven `traceroute`** isolates asymmetric return-route failures and Path MTU blackholes within two minutes.
:::

## ICMP ping symbols and what a reply truly proves

`ping` sends **ICMP Echo Request** packets (RFC 792 for IPv4, RFC 4443 for ICMPv6) and waits for **Echo Replies**. On Cisco IOS XE, every probe prints one compact status character:

```text
Symbol  Meaning
------  --------------------------------------------------------------
  !     Echo Reply received (round-trip L3 connectivity succeeded)
  .     Timeout (packet dropped silently or ICMP blocked by firewall)
  U     ICMP Destination Unreachable returned by an intermediate router
  N     Network Unreachable
  P     Protocol / Port Unreachable
  M     Could not fragment (DF bit set and packet exceeds link MTU)
  &     TTL exceeded in transit (often a routing loop)
  ?     Unknown packet type
```

A successful ping proves **bidirectional Layer 3 routing** between that **specific source IP** and destination IP, plus that ICMP is permitted along the path. It does **not** guarantee that TCP 443 or an application daemon is listening.

## Why plain `ping` misleads and when to use Extended Ping

Running plain `ping 10.100.5.20` from a router automatically sources packets from the **egress WAN interface** (e.g., `172.16.0.1`), which HQ knows how to reach. It completely fails to test whether HQ has a return route back to the **branch LAN (`192.168.40.0/24`)** or whether an ACL filters branch LAN sources.

**Extended ping** (either interactive `ping` -> `Extended commands [n]: y` or one-line IOS XE syntax) provides four high-value overrides:

| Extended option | One-line IOS XE syntax | Diagnostic question answered |
|---|---|---|
| **Source IP / interface** | `ping 10.100.5.20 source 192.168.40.1` | Does return routing, NAT, and ACL policy work for the **LAN subnet**? |
| **Repeat count** | `ping 10.100.5.20 repeat 100` | Is there intermittent 2% packet loss hidden by 5 probes? |
| **Datagram size + DF bit** | `ping 10.100.5.20 size 1500 df-bit` | What is the exact **Path MTU** without router fragmentation? |
| **Sweep range** | Interactive `Sweep range of sizes: y` | Pinpoints the exact byte threshold where a GRE/IPsec tunnel drops frames |

## How `traceroute` maps each hop using IP TTL

`traceroute` (IOS/Linux/macOS; `tracert` on Windows) sends three probes with **`TTL = 1`**, then `TTL = 2`, `TTL = 3`, and so on:
- Each router decrements TTL by 1. The router reducing TTL to **`0`** drops the packet and returns **ICMP Time Exceeded**, revealing its IP address and round-trip latency.
- **Protocol difference**: Cisco IOS and Linux send **UDP probes** to high ports (`33434+`), so the final destination answers with **ICMP Port Unreachable**; Windows `tracert` sends **ICMP Echo Requests**, so the destination answers with **ICMP Echo Reply**.

| `traceroute` clue | Operational meaning |
|---|---|
| `* * *` on hop 2, replies resume on hop 3 | Hop 2 filters ICMP Time Exceeded; **NOT** a broken link |
| Same pair of router IPs alternating repeatedly | **Layer 3 routing loop** |
| Stops at hop 3 with `H` or `N` unreachable code | Hop 3 actively rejected the packet (no route or ACL block) |
| Latency jumps permanently from 12 ms to 140 ms at hop 4 | WAN congestion or long-haul geographic link starting at hop 4 |

## Diagnosing both branch incidents from `BR1`

### 1. Proving the missing HQ return route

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

Hop 3 (`HQ-R1` `10.100.0.1`) is the last router answering. Checking `HQ-R1# show ip route 192.168.40.0` immediately returns `% Network not in table`, confirming the missing return route to the branch LAN.

### 2. Exposing a GRE/IPsec tunnel MTU blackhole

```text
BR1# ping 10.100.5.20 size 1500 df-bit
Packet sent with the DF bit set
MMMMM
Success rate is 0 percent (0/5)
```

Receiving `M` proves a router along the path needs to fragment the 1500-byte frame over a lower-MTU tunnel (e.g., 1400 bytes) yet cannot because the **Don't Fragment (DF)** bit is set. Lowering the test size until probes succeed (for example `1400` succeeds, `1420` returns `M`) measures the exact Path MTU, which you remediate with tunnel `ip mtu 1400` and **`ip tcp adjust-mss 1360`**.

### Asymmetric routing, IPv6 traceroute, and TCP vs ICMP blind spots

Two subtleties separate junior guesswork from fast root-cause isolation with `ping` and `traceroute`:
- **Asymmetric routing and stateful firewalls**: if `BR1` sends traffic to `HQ` over fiber (`Gi0/0/0`) while `HQ` returns packets through a backup tunnel (`Tu1`), plain `ping` may succeed if routers forward statelessly, yet an inline stateful firewall drops the return TCP `SYN-ACK` because it never saw the outbound `SYN`. Running `traceroute 10.100.5.20 source 192.168.40.1` from `BR1` AND running `traceroute 192.168.40.50 source 10.100.5.20` from the HQ side exposes asymmetric hops immediately.
- **IPv6 ICMPv6 and link-local pings**: IPv6 has no separate ARP; `ping 2001:db8:acad:10::50` relies on ICMPv6 Neighbor Solicitation (`FF02::1:FF00:0050`). When pinging a directly connected router's **`FE80::` link-local address**, IOS XE prompts for `Output Interface:` because `FE80::/10` is valid on every interface. Moreover, **never block all ICMPv6** at edge ACLs: blocking ICMPv6 Type 2 (`Packet Too Big`) breaks IPv6 Path MTU Discovery completely because IPv6 routers **never fragment packets in transit**.
- **Testing L4 reachability when ICMP is blocked**: if a server firewall drops ICMP Echo (`. . . . .`), `ping` proves nothing about port 443. Verify ARP/ND first (`show ip arp`), verify routing (`show ip route <dest>`), or test from the router/server with `telnet <ip> 443` / `curl` / `Test-NetConnection` to prove TCP three-way handshake completion.

### Change-window verification and exam-option differentiation

After adding the missing HQ return route for `192.168.40.0/24` and setting `ip tcp adjust-mss 1360` on the GRE tunnel, validate from `BR1` using both `ping 10.100.5.20 source 192.168.40.1 repeat 20` (expect 100% `!`) and `ping 10.100.5.20 size 1400 df-bit` (expect `!`), then run `traceroute 10.100.5.20 source 192.168.40.1` to confirm the final hop answers and no `* * *` stalls remain past hop 3. On CCNA exam questions, discard choices that blame hop 2 for printing `* * *` when hops 3 and 4 respond cleanly, that claim a passing plain `ping` proves an application port (TCP 443) is open, or that test Path MTU without `df-bit`.

:::predict Diagnose before checking: why does `traceroute` show `* * *` at hop 2 yet reach hop 5 cleanly in 24 ms?
Hop 2 is typically a security firewall or hardened core router configured **not to generate ICMP Time Exceeded** messages (or rate-limiting them). Because hops 3, 4, and 5 all respond normally with low latency, **hop 2 is forwarding user traffic cleanly** and is not dropping packets.
:::

:::warning Common `ping` and `traceroute` pitfalls on CCNA 200-301 v2.0
- **Testing only with plain `ping` from a router**: defaults to the router's egress WAN IP and hides missing return routes or ACL blocks affecting the user LAN subnet.
- **Testing Path MTU without `df-bit`**: routers silently fragment large pings, hiding the exact MTU mismatch that stalls real TCP sessions (which set DF by default).
- **Declaring a router dead because it prints `* * *` mid-traceroute**: inspect whether later hops still answer before suspecting packet loss.
- **Assuming failed `ping` proves the server is offline**: host firewalls frequently drop ICMP Echo while permitting TCP 443/22.
- **Forgetting IOS abort shortcut**: press **Ctrl+Shift+6** (`^^`) to cancel a hung DNS lookup or long `traceroute`.
:::

:::exam-lens CCNA 200-301 v2.0 objective 2.4 `ping` & `traceroute` checklist
- Interpret IOS ping reply characters (reply, `.` timeout, `U` unreachable, `M` could not fragment, `&` TTL exceeded) and explain what a passing ping does and does not prove.
- Construct extended ping tests overriding `source`, `repeat`, `size`, and `df-bit` to isolate missing return routes, ACL filters, and tunnel MTU blackholes (`ip tcp adjust-mss`).
- Explain TTL-increment `traceroute` mechanics (ICMP Time Exceeded per hop; UDP probes on IOS vs ICMP probes on Windows) and diagnose loops vs filtered hops.
:::
