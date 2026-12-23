---
id: netp-l-1.1b
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-1.1]
lang: en
title: "TCP/IP model, encapsulation and the wire format"
summary: "How data is wrapped as it goes down the stack, how the TCP/IP model maps to OSI, and what the headers on a captured frame contain."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc791
    title: "RFC 791, Internet Protocol (IETF)"
    checked: 2026-11-23
    expect: ["fragment"]
  - url: https://www.rfc-editor.org/rfc/rfc768
    title: "RFC 768, User Datagram Protocol (IETF)"
    checked: 2026-11-23
    expect: ["datagram"]
  - url: https://www.rfc-editor.org/rfc/rfc9293
    title: "RFC 9293, Transmission Control Protocol (IETF)"
    checked: 2026-11-23
    expect: ["handshake"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Packet capture reveals MTU fragmentation and reset flags
A security engineer asks a junior technician why a firewall rule that blocks "port 445" also seems to affect traffic the technician thought was "just IP". The technician opens a packet capture and sees an Ethernet frame holding an IPv4 packet holding a TCP segment holding an SMB message. To explain the firewall behaviour, the technician has to read the nesting from the outside in. This lesson shows how that nesting is built and how the TCP/IP model relates to the seven OSI layers.
:::

## Follow encapsulation down the four-layer TCP/IP stack

### The TCP/IP model

TCP/IP was designed before OSI was finished, and it is what the Internet runs. It is usually shown with four layers (some books split the bottom one to get five).

| TCP/IP layer | OSI layers covered | Examples |
|---|---|---|
| Application | 5, 6, 7 | HTTP, DNS, SMTP, SSH, DHCP |
| Transport | 4 | TCP, UDP |
| Internet | 3 | IPv4, IPv6, ICMP |
| Link (network access) | 1, 2 | Ethernet, Wi-Fi, ARP |

When a question says "Internet layer" it means OSI Layer 3. When it says "link layer", it means Layers 1 and 2 together.

### Encapsulation

When an application sends data, each layer adds its own header (and sometimes a trailer) around what it received from above. This is encapsulation.

1. The application produces data, for example an HTTP request.
2. TCP adds a header with source and destination ports, a sequence number, acknowledgement number, flags and window. Data plus TCP header is a **segment**.
3. IP adds a header with source and destination IP addresses, TTL and protocol number. The result is a **packet**.
4. Ethernet adds a header with destination and source MAC addresses and an EtherType, and a trailer with the frame check sequence. The result is a **frame**.
5. The physical layer sends the frame as **bits**.

The receiver reverses the process (de-encapsulation): it checks the FCS, removes the Ethernet header, reads the IP header, removes it, reads the TCP header and hands the data to the application on the right port.

### The headers that matter

**Ethernet II frame**

| Field | Size | Purpose |
|---|---|---|
| Destination MAC | 6 bytes | Next hop on the local link |
| Source MAC | 6 bytes | Sender of this frame |
| EtherType | 2 bytes | Payload type: 0x0800 IPv4, 0x86DD IPv6, 0x0806 ARP |
| Payload | 46 to 1500 bytes | The packet |
| FCS | 4 bytes | Detects corruption |

The standard Ethernet maximum payload is 1500 bytes. That value is the Maximum Transmission Unit (MTU).

**IPv4 header** (RFC 791) is at least 20 bytes. Fields you should recognize: version, header length, DSCP/ECN (priority), total length, identification, flags and fragment offset (used when a packet is split), TTL, protocol (1 ICMP, 6 TCP, 17 UDP), header checksum, source and destination address.

**TCP header** (RFC 9293) is at least 20 bytes: source port, destination port, sequence number, acknowledgement number, flags (SYN, ACK, FIN, RST, PSH, URG), window size and checksum. **UDP** (RFC 768) has only 8 bytes: source port, destination port, length and checksum.

### MAC addresses change per hop, IP addresses do not

When a host sends a packet to a destination on another network, the destination IP address stays the same across the whole path. The destination MAC changes at every router: the host first addresses the frame to its default gateway's MAC, the gateway re-frames it for the next link, and so on. This is why a switch only needs to learn local MACs and a router only needs to know networks.

### Fragmentation and MTU

If a packet is larger than the link MTU, IPv4 may fragment it (RFC 791 defines the fragment offset and "don't fragment" flag). IPv6 does not let routers fragment; the sender must size packets by path MTU. Tunnels such as VPNs add headers, so the effective MTU shrinks. A common symptom of a too-large MTU is that small pings work and large file transfers hang.

### The three-way handshake

TCP starts a connection with SYN, SYN-ACK, ACK. The client sends SYN with an initial sequence number. The server replies SYN-ACK. The client sends ACK and data can flow. Connection teardown uses FIN and ACK from each side, and a RST abruptly resets. UDP has no handshake.

```oca-walkthrough
{
  "id": "netp-l-1-1b-tcp-handshake",
  "mode": "flow",
  "platform": "TCP/IP Transport Layer",
  "title": "TCP three-way handshake before data transfer",
  "caption": "Synchronizing sequence numbers ensures reliable, ordered delivery before application bytes flow.",
  "trademark": "Illustrative schematic aligned to the CompTIA Network+ (N10-009) exam domain topics. CompTIA and Network+ are registered trademarks of CompTIA, Inc. OpenCert Academy is not affiliated with CompTIA.",
  "nodes": [
    {
      "id": "syn",
      "label": "1. SYN",
      "sub": "Client -> Server"
    },
    {
      "id": "synack",
      "label": "2. SYN-ACK",
      "sub": "Server -> Client"
    },
    {
      "id": "ack",
      "label": "3. ACK",
      "sub": "Client -> Server"
    },
    {
      "id": "est",
      "label": "ESTABLISHED",
      "sub": "Data flows"
    }
  ],
  "steps": [
    {
      "label": "1. Client sends SYN",
      "note": "Client requests a connection and proposes its initial sequence number (ISN).",
      "activeNodes": [
        "syn"
      ]
    },
    {
      "label": "2. Server replies SYN-ACK",
      "note": "Server acknowledges client ISN+1 and proposes its own sequence number.",
      "activeNodes": [
        "synack"
      ]
    },
    {
      "label": "3. Client sends ACK",
      "note": "Client acknowledges server ISN+1, completing the three-way handshake.",
      "activeNodes": [
        "ack"
      ]
    },
    {
      "label": "4. Session ESTABLISHED",
      "note": "Both endpoints track bytes, window sizes, and retransmissions.",
      "activeNodes": [
        "est"
      ]
    }
  ]
}
```

## Inspect headers, flags, and MTU boundaries on the wire

Here is a simplified capture of a client opening a web page, shown the way a tool such as `tcpdump` prints it:

```
10:02:11.104 IP 192.168.1.50.51514 > 93.184.216.34.443: Flags [S],  seq 1000, win 64240, length 0
10:02:11.131 IP 93.184.216.34.443 > 192.168.1.50.51514: Flags [S.], seq 7000, ack 1001, win 65535, length 0
10:02:11.131 IP 192.168.1.50.51514 > 93.184.216.34.443: Flags [.],  ack 7001, win 64240, length 0
```

Reading it: the client uses an ephemeral source port (51514) and the well-known destination port 443. `[S]` is SYN, `[S.]` is SYN-ACK and `[.]` is ACK. The client's ACK number is the server's sequence number plus one.

To see the encapsulation on a Windows host you can use `pktmon`, or in Wireshark expand the packet tree. It lists Frame, Ethernet II, Internet Protocol Version 4, Transmission Control Protocol and then the application protocol, exactly in encapsulation order.

To check the MTU on the path, use a do-not-fragment ping. On Windows the payload is 28 bytes smaller than the MTU (20 IP plus 8 ICMP):

```
C:\> ping -f -l 1472 www.example.com
Pinging www.example.com [93.184.216.34] with 1472 bytes of data:
Reply from 93.184.216.34: bytes=1472 time=24ms TTL=56
C:\> ping -f -l 1473 www.example.com
Packet needs to be fragmented but DF set.
```

So the path MTU is 1500 (1472 + 28). On Linux the equivalent is `ping -M do -s 1472 www.example.com`.

### OSI versus TCP/IP at a glance

| Question | OSI | TCP/IP |
|---|---|---|
| Layers | 7 | 4 (or 5) |
| Origin | ISO reference model | Internet protocols in use |
| Session and presentation | Separate layers | Part of application |
| Used for | Teaching, naming layers | Actual protocol suite |

When troubleshooting intermittent slowness across VPN tunnels, inspect the IP Don't Fragment bit and ICMP Packet Too Big messages; tunnel headers shrink effective payload MTU and cause silent stalls when blocked.

:::predict During a TCP three-way handshake, which flags travel from server back to client on packet 2?
The server replies with SYN and ACK set (SYN-ACK), acknowledging the client sequence number plus one and sending its own initial sequence number.
:::

:::warning Avoid mixing up TCP reliability with UDP low overhead
- **Expecting the destination MAC to match the destination host.** For remote hosts, the frame's MAC is the gateway's.
- **Forgetting header overhead.** A 1500 byte MTU leaves 1480 for IP payload and 1460 for TCP data with 20-byte headers. VPN and tunnel headers shrink this further.
- **Calling every unit a packet.** The exam may ask for "segment", "frame" or "datagram" specifically.
- **Believing UDP is unusable.** DNS, DHCP, voice, NTP and streaming rely on it. It is fast and the application handles loss.
- **Reading the ACK number as the last byte received.** It is the next byte the receiver expects.
- **Dropping ICMP everywhere.** Blocking ICMP "fragmentation needed" messages breaks path MTU discovery and causes hangs.
:::

:::exam-lens Trace encapsulation, header fields, and handshake state
- Map OSI layers onto the four TCP/IP layers.
- Describe encapsulation and name the PDU at each step.
- Identify which header field holds MAC, IP and port information, and which change hop by hop.
- Explain the TCP three-way handshake and the difference from UDP.
- Recognize an MTU problem from its symptoms.

Key takeaways:

- TCP/IP has Application, Transport, Internet and Link layers that fold the seven OSI layers.
- Data is wrapped as segment, packet, frame and bits on the way down, and unwrapped on the way up.
- MAC addresses are rewritten at each router hop, while the IP addresses stay the same end to end.
- Ethernet's standard MTU is 1500 bytes, and tunnels and VPNs reduce the usable size.
- TCP uses SYN, SYN-ACK, ACK to start, UDP has no handshake and only an 8-byte header.
:::
