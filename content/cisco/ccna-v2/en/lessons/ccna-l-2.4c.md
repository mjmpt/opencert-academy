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

## Scenario

A web application times out for some users. The server team insists the server is fine, and the firewall team insists the firewall is fine. You get a capture taken on the client side and another taken on the server side. Reading them shows that the SYN packets leave the client, arrive at the server, and the SYN-ACK never comes back through the firewall. The capture ends the argument with evidence.

## What you need to know

### Where and how to capture

A capture records the frames that pass one point. Options:

- **On a host**: Wireshark (graphical) or `tcpdump` (command line) on the PC or server.
- **On a switch**: use SPAN (a **monitor session**) to copy traffic from a port or VLAN to a port where an analyzer is connected: `monitor session 1 source interface Gi1/0/14 both`, `monitor session 1 destination interface Gi1/0/40`.
- **On a router or firewall**: some platforms have an embedded packet capture tool, which writes to a buffer you can export.

Always capture at two points if you can: before and after the suspect device. Differences show where packets are lost or changed.

### Capture filters and display filters

A **capture filter** limits what is recorded, to keep files small: `host 10.40.0.114 and port 443`. A **display filter** limits what is shown afterwards, such as `tcp.port == 443` or `dns` in Wireshark. Use capture filters on busy links.

### What to read in a frame

| Layer | Fields to check |
|---|---|
| Ethernet | Source and destination MAC, VLAN tag if present, type |
| IP | Source and destination address, TTL, protocol, fragment flags |
| TCP | Ports, flags (SYN, ACK, FIN, RST), sequence and acknowledgment numbers, window |
| UDP | Ports, length |
| Application | DNS query and answer, DHCP message type, HTTP request |

### Patterns worth recognizing

| Pattern | Meaning |
|---|---|
| ARP request broadcast, then ARP reply unicast | Normal address resolution (RFC 826). Requests without replies mean the host is absent or in another VLAN |
| DHCP Discover, Offer, Request, ACK | Normal lease. Discover only, repeated: no server reachable |
| TCP SYN, SYN-ACK, ACK | Normal three-way handshake. SYN repeated with no reply: the server or a firewall drops it |
| TCP RST in reply to SYN | Port closed or a device rejects the connection |
| Retransmissions with growing delay | Packet loss in the path |
| Duplicate ACKs | A packet was lost and later ones arrive |
| ICMP Destination Unreachable, fragmentation needed | MTU problem on the path |
| DNS query without response | DNS server unreachable or blocked |
| TCP zero window | The receiver is overloaded |

### Capturing on the device itself

When there is no free port for a laptop, many IOS XE switches and routers can capture packets themselves with Embedded Packet Capture. The general pattern is to define a capture point on an interface and direction, add a match filter, start it, stop it, and then view or export the buffer, for example `monitor capture CAP interface GigabitEthernet1/0/5 both`, `monitor capture CAP match any`, `monitor capture CAP start`, and later `show monitor capture CAP buffer brief`. The exact options differ between platforms and releases, so check the configuration guide for your device before relying on a specific keyword. The buffer can be exported as a pcap file and opened in Wireshark like any other capture.

## How it works in practice

The client side capture, in `tcpdump` style:

```
$ tcpdump -n -i eth0 host 10.40.0.114 and port 443
10:02:11.100 IP 10.40.0.114.51522 > 10.100.5.20.443: Flags [S], seq 1021, win 64240, length 0
10:02:12.101 IP 10.40.0.114.51522 > 10.100.5.20.443: Flags [S], seq 1021, win 64240, length 0
10:02:14.103 IP 10.40.0.114.51522 > 10.100.5.20.443: Flags [S], seq 1021, win 64240, length 0
```

The client sends the SYN three times with growing gaps and gets nothing back. Now the server side capture:

```
$ tcpdump -n -i ens192 port 443 and host 10.40.0.114
10:02:11.102 IP 10.40.0.114.51522 > 10.100.5.20.443: Flags [S], seq 1021, win 64240, length 0
10:02:11.102 IP 10.100.5.20.443 > 10.40.0.114.51522: Flags [S.], seq 7731, ack 1022, win 65535, length 0
10:02:12.103 IP 10.40.0.114.51522 > 10.100.5.20.443: Flags [S], seq 1021, win 64240, length 0
10:02:12.103 IP 10.100.5.20.443 > 10.40.0.114.51522: Flags [S.], seq 7731, ack 1022, win 65535, length 0
```

The server receives the SYN and answers with SYN-ACK (the `S.` flags), so the server is fine. The answer never reaches the client, so something between them drops it: a firewall rule, an asymmetric path or a missing return route. The next step is to capture on each firewall interface. If the SYN-ACK appears on the server-side interface and not on the client side, the firewall is dropping it, and the firewall logs and policy show why.

### Mirroring a port on a switch

To capture the printer traffic on a Catalyst switch:

```
SW-F3(config)# monitor session 1 source interface GigabitEthernet1/0/15 both
SW-F3(config)# monitor session 1 destination interface GigabitEthernet1/0/40
SW-F3# show monitor session 1
Session 1
---------
Type                   : Local Session
Source Ports           :
    Both               : Gi1/0/15
Destination Ports      : Gi1/0/40
```

The destination port no longer works as a normal port while the session runs. Remove the session afterwards with `no monitor session 1`.

### Reading a fragmentation problem

```
10:15:01.400 IP 10.40.0.114.51600 > 10.100.5.20.443: Flags [P.], length 1460
10:15:01.402 IP 172.16.0.2 > 10.40.0.114: ICMP 10.100.5.20 unreachable - need to frag (mtu 1400), length 556
```

The router in the path reports that the next link has an MTU of 1400. If this message is blocked by a firewall, the sender never learns the limit and the transfer hangs. The fix is a lower MSS or letting these ICMP messages pass.

## Common pitfalls

- **Capturing on one side only.** You see your packets leaving but not where they die.
- **Capturing with no filter on a busy link.** The file is huge and the tool drops packets.
- **Forgetting that SPAN copies only what the source port sees.** Traffic in another VLAN or on another port is missing.
- **Trusting timestamps from unsynchronized clocks.** Compare the order of packets, not the absolute time.
- **Capturing encrypted traffic and expecting content.** TLS shows handshake data and sizes, not the payload.
- **Leaving a monitor session in place.** It consumes the destination port and may add load.

## Exam focus

- Read basic packet capture output and name the protocol event: handshake, reset, retransmission, DHCP, ARP, DNS.
- Decide where to capture to localize a fault.
- Recognize a half-open connection (SYN with no reply) and an MTU problem from a capture.
- Know that SPAN mirrors traffic to an analyzer port.

## Summary

- A capture shows what really crossed one point of the network.
- Two captures, before and after a device, show where a packet is lost.
- A SYN with no SYN-ACK means the path or the server drops it.
- TCP flags, ARP, DHCP and DNS patterns identify the layer of a fault.
- SPAN copies traffic from a source port or VLAN to an analyzer port.
