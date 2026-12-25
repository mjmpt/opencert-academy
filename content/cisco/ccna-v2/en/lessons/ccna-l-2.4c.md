---
id: ccna-l-2.4c
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-2.4]
lang: en
title: "Packet capture output: reading tcpdump and Wireshark data to confirm what the network does"
summary: "How to capture traffic at the right place, read frame, IP and TCP details, and recognize ARP, DHCP, DNS, TCP handshakes, resets and retransmissions."
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-23
  - url: https://www.rfc-editor.org/rfc/rfc9293
    title: "RFC 9293, Transmission Control Protocol (TCP)"
    checked: 2026-11-23
    expect: ["Transmission Control Protocol"]
  - url: https://www.rfc-editor.org/rfc/rfc826
    title: "RFC 826, An Ethernet Address Resolution Protocol"
    checked: 2026-11-23
    expect: ["Address Resolution"]
  - url: https://www.rfc-editor.org/rfc/rfc2131
    title: "RFC 2131, Dynamic Host Configuration Protocol"
    checked: 2026-11-23
    expect: ["DHCPDISCOVER"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Escalation Stalemate: Server Team Blames the Firewall, Firewall Team Blames the Server
Users report HTTPS timeouts to an internal portal (`10.100.5.20:443`). Both application and firewall teams insist their logs look clean. Taking **simultaneous packet captures** at the client and the server ends finger-pointing in minutes: the server capture proves TCP `SYN` arrives and `SYN-ACK` leaves cleanly, while the client capture shows zero `SYN-ACK` returning, pinning the drop strictly to the path in between.
:::

## Choosing where and how to capture packets

A packet capture records raw frames crossing a single observation point. Always capture **before and after** a suspected device (e.g., client + server, or inside + outside firewall interfaces) to prove exactly where packets vanish or mutate:

- **Endpoint capture**: **Wireshark** (GUI) or **`tcpdump`** (CLI) directly on a client or server NIC.
- **Catalyst switch port mirroring (SPAN)**: copies ingress (`rx`), egress (`tx`), or `both` directions from a source port or VLAN to a dedicated analyzer destination port:
  ```text
  SW-F3(config)# monitor session 1 source interface GigabitEthernet1/0/15 both
  SW-F3(config)# monitor session 1 destination interface GigabitEthernet1/0/40
  SW-F3# show monitor session 1
  ```
  While assigned as a SPAN destination, `Gi1/0/40` cannot carry normal host traffic; remove the session after triage (`no monitor session 1`).
- **IOS XE Embedded Packet Capture (EPC)**: captures directly into router/switch memory without needing a free SPAN port (`monitor capture CAP interface Gi1/0/5 both`, `match any`, `start`, `show monitor capture CAP buffer brief`, export as `.pcap` for Wireshark).

### Capture filters vs display filters

- **Capture filter** (BPF syntax, e.g., `host 10.40.0.114 and port 443`): applied **before writing to disk** so busy 10G links do not overflow buffers or drop packets.
- **Display filter** (Wireshark syntax, e.g., `tcp.port == 443 && tcp.flags.syn == 1`, `dns`, `arp`): filters what is shown **after** capture while preserving all recorded frames intact.

## High-frequency protocol signatures in Wireshark and `tcpdump`

| Captured packet pattern | Immediate diagnostic conclusion |
|---|---|
| **ARP Request broadcast repeating, no Reply** | Target IP is down, wrong subnet/VLAN, or blocked at Layer 2 |
| **DHCP Discover repeating, zero Offer** | Missing relay (`ip helper-address`), exhausted pool, or untrusted DHCP Snooping uplink |
| **TCP `SYN` -> `SYN-ACK` -> `ACK`** | Clean 3-way handshake completed (L1..L4 connectivity healthy) |
| **TCP `SYN` repeating (1 s, 2 s, 4 s backoff), no reply** | Silent drop by firewall/ACL, server down, or asymmetric return path |
| **TCP `RST` (`[R.]`) immediately after `SYN`** | Server is reachable, **TCP port is closed** (daemon stopped) or active firewall reject |
| **Duplicate ACKs + TCP Retransmissions** | Packet loss or congestion mid-path |
| **TCP `ZeroWindow`** | Receiver application buffer is full (server CPU/disk bottleneck, not network loss) |
| **ICMP Fragmentation Needed (`mtu 1400`)** | Path MTU smaller than sender's packet size (GRE/IPsec tunnel overhead) |
| **DNS query with zero response** | DNS server unreachable or UDP 53 blocked |

## Reading the client vs server `tcpdump` evidence

Client-side capture (`10.40.0.114`):
```text
$ tcpdump -n -i eth0 host 10.40.0.114 and port 443
10:02:11.100 IP 10.40.0.114.51522 > 10.100.5.20.443: Flags [S], seq 1021, win 64240, length 0
10:02:12.101 IP 10.40.0.114.51522 > 10.100.5.20.443: Flags [S], seq 1021, win 64240, length 0
10:02:14.103 IP 10.40.0.114.51522 > 10.100.5.20.443: Flags [S], seq 1021, win 64240, length 0
```

Server-side capture (`10.100.5.20`):
```text
$ tcpdump -n -i ens192 port 443 and host 10.40.0.114
10:02:11.102 IP 10.40.0.114.51522 > 10.100.5.20.443: Flags [S], seq 1021, win 64240, length 0
10:02:11.102 IP 10.100.5.20.443 > 10.40.0.114.51522: Flags [S.], seq 7731, ack 1022, win 65535, length 0
```

Notice `tcpdump` flag shorthand: `[S]` = `SYN`, `[S.]` = `SYN-ACK` (`.` means `ACK`), `[.]` = `ACK`, `[P.]` = `PSH-ACK`, `[F.]` = `FIN-ACK`, `[R]` = `RST`. Because the server receives `SYN` and emits `SYN-ACK` (`seq 7731, ack 1022`) within 0 ms yet the client never sees it, the server is exonerated completely: next capture the firewall's inside and outside interfaces to catch the exact policy drop or asymmetric route.

Also recognize an **MTU blackhole** in `tcpdump`: a client sends a 1460-byte TCP segment (`Flags [P.], length 1460`), and router `172.16.0.2` answers with an ICMP Fragmentation Needed message (`need to frag, mtu 1400`). If a firewall strips that ICMP error, Path MTU Discovery breaks and TLS/file transfers freeze right after the handshake.

### Identifying DHCP, DNS, and duplicate-ACK patterns in Wireshark

Knowing the exact frame sequence of common infrastructure protocols lets you read any capture excerpt in seconds:
- **DHCP DORA (`udp.port == 67 || udp.port == 68`)**: client sends broadcast `DHCP Discover` (`0.0.0.0 -> 255.255.255.255`), relay or server replies `DHCP Offer` (`yiaddr` proposed IP), client broadcasts `DHCP Request`, and server confirms `DHCP Ack`. If the server capture shows `Discover` arriving via the relay (`giaddr = 10.30.0.1`) and `Offer` leaving unicast to `10.30.0.1`, while the client capture shows zero `Offer`, an ACL or untrusted DHCP Snooping switchport (`ip dhcp snooping trust` missing on uplink) dropped the `Offer` on the return leg.
- **DNS resolution (`dns`)**: a healthy client emits a UDP port `53` `Standard query A portal.corp.local` and receives `Standard query response A 10.100.5.20` within a few milliseconds. Repeating queries with zero reply point to an unreachable DNS server or blocked UDP/TCP 53, whereas `No such name (NXDOMAIN)` proves DNS works cleanly and points to a typo or missing zone record.
- **Duplicate ACKs and Fast Retransmission (`tcp.analysis.duplicate_ack`)**: when segment `seq 1001` drops mid-path while segments `2461` and `3921` arrive, the receiver emits three consecutive `ACK 1001` frames, triggering a sender Fast Retransmission (`seq 1001`) before any 1-second RTO timer expires. Contrast that with `TCP ZeroWindow`, where the server explicitly advertises `win 0` because its local socket buffer is full.

### Capture hygiene, SPAN limits, and exam-option differentiation

Before starting a Catalyst SPAN session (`monitor session 1`), verify that the analyzer port is dedicated (no production hosts plugged in), keep `monitor session` temporary during the ticket, and remove it immediately afterward (`no monitor session 1`) so switch backplane CPU/ASIC resources stay clean. When running IOS XE Embedded Packet Capture (`EPC`), apply a strict ACL filter (`match access-list EPC-FILTER`) and cap the buffer size so a 10 Gbps link never exhausts router memory. On CCNA exam questions, reject answers that confuse BPF capture filters (`host ... and port ...`) with Wireshark display filters (`ip.addr == ...`), claim Wireshark decrypts TLS payloads automatically without private/session keys, or interpret a `SYN` followed immediately by `RST` as a silent Layer 3 route drop.

:::predict Diagnose before checking: what does this single capture exchange prove?
Client `10.10.1.50.54102 > 10.20.5.10.22: Flags [S]` followed 1 ms later by `10.20.5.10.22 > 10.10.1.50.54102: Flags [R.], ack 1`.
Layer 3 routing works cleanly in both directions (the reply returned in 1 ms!), yet **TCP port 22 is closed** on `10.20.5.10` (for example `sshd` is stopped or listening on another port) or an inline firewall actively sent a TCP Reset (`RST`). Unlike silent drops (`SYN` repeating), `RST` confirms the packet reached an active stack.
:::

:::warning Common packet capture pitfalls on CCNA 200-301 v2.0
- **Capturing at only one endpoint**: proves packets left the client, not whether the server received them or whether the reply died mid-path.
- **Running unfiltered captures on busy uplinks**: overwhelms CPU/disk and drops the exact frames you need; apply a BPF capture filter (`host ... and port ...`).
- **Forgetting a SPAN destination port stops forwarding normal host traffic**: always clean up with `no monitor session 1`.
- **Expecting Wireshark to display plaintext HTTP inside TLS (HTTPS)**: encrypted sessions expose TCP handshake, SNI/certificates, packet sizes, and timing, not decrypted application payloads without session keys.
- **Comparing absolute timestamps across unsynchronized hosts**: compare relative sequence numbers and inter-packet deltas unless NTP is synchronized.
:::

:::exam-lens CCNA 200-301 v2.0 objective 2.4 packet capture checklist
- Differentiate capture filters (pre-storage BPF) from display filters (Wireshark post-capture), and explain local SPAN (`monitor session`) and Embedded Packet Capture.
- Interpret `tcpdump`/Wireshark traces for TCP handshakes (`[S]`, `[S.]`, `[.]`), port-closed resets (`[R]`), retransmissions, `ZeroWindow`, ARP, DHCP DORA, DNS, and ICMP Fragmentation Needed.
- Design two-point captures (before and after a firewall/router) to isolate silent drops and asymmetric return paths definitively.
:::
