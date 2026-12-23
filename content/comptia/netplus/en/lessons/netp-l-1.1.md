---
id: netp-l-1.1
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-1.1]
lang: en
title: "The OSI model, layer by layer"
summary: "What each of the seven layers does, which devices and protocols live there, and how to use the model to locate a fault."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc791
    title: "RFC 791, Internet Protocol (IETF)"
    checked: 2026-11-23
    expect: ["internet protocol"]
  - url: https://www.rfc-editor.org/rfc/rfc826
    title: "RFC 826, An Ethernet Address Resolution Protocol (IETF)"
    checked: 2026-11-23
    expect: ["ethernet"]
  - url: https://www.rfc-editor.org/rfc/rfc9293
    title: "RFC 9293, Transmission Control Protocol (IETF)"
    checked: 2026-11-23
    expect: ["transmission control protocol"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Ticket: File transfers time out despite green link lights
At 09:10 a branch office reports that "the internet is down". The help desk has three claims to sort out. One user sees no link light on the laptop. Another can open `https://10.20.0.5` but not `https://intranet`. A third can ping the gateway but a web app times out. Three different symptoms, three different layers. The Open Systems Interconnection (OSI) reference model gives the team a shared vocabulary so they can say "that is a Layer 1 problem" or "that sounds like Layer 7" and move to the right tool within a minute.
:::

## Trace responsibilities across all seven OSI layers

### Why a layered model exists

A network has to move bits over copper, glass or radio, address devices, pick paths, deliver data reliably and present it to an application. No single piece of software does all of that. The OSI model splits the work into seven layers. Each layer talks to the layer above and below it and to the same layer on the other host. A layer only needs to know the interface to its neighbours, so you can swap Wi-Fi for Ethernet at Layer 1 and 2 without changing a web browser at Layer 7.

The model is a teaching and troubleshooting reference. Real stacks, such as TCP/IP, do not match it exactly, but the exam and every vendor still use OSI layer numbers.

### The seven layers

| Layer | Name | Job | Data unit (PDU) | Typical examples |
|---|---|---|---|---|
| 7 | Application | Network services used by applications | Data | HTTP, DNS, SMTP, SSH |
| 6 | Presentation | Encoding, compression, encryption format | Data | TLS formatting, JPEG, ASCII/Unicode |
| 5 | Session | Open, manage and close dialogues | Data | RPC, NetBIOS sessions, SQL sessions |
| 4 | Transport | End-to-end delivery, ports, reliability | Segment (TCP) / Datagram (UDP) | TCP, UDP |
| 3 | Network | Logical addressing and routing | Packet | IPv4, IPv6, ICMP, routers |
| 2 | Data link | Local delivery by MAC address, framing, error detection | Frame | Ethernet, 802.11, switches, ARP |
| 1 | Physical | Signals on the medium | Bits | Cables, fiber, radio, hubs, connectors |

A common memory aid, from the bottom up, is "Please Do Not Throw Sausage Pizza Away". From the top down you can use "All People Seem To Need Data Processing". Use whichever sticks, but be able to say the numbers as well as the names.

### Layer 1: Physical

Layer 1 defines voltages, light pulses, radio frequencies, pin-outs, connectors and cable lengths. It does not understand addresses or data. Hubs, repeaters, media converters, patch panels and cabling are Layer 1. Faults here are the most basic: a cable is unplugged, a fiber is bent too tightly, a port has no power. The symptom is almost always "no link".

### Layer 2: Data link

Layer 2 moves frames between devices on the same local network. It uses Media Access Control (MAC) addresses, 48 bits written as `00:1A:2B:3C:4D:5E`. Ethernet (IEEE 802.3) and Wi-Fi (IEEE 802.11) both work here. Layer 2 adds a header with source and destination MAC and a trailer with a frame check sequence (FCS) to detect corruption. Switches and bridges are Layer 2 devices. The Address Resolution Protocol (ARP, RFC 826) glues Layer 3 to Layer 2: it asks "who has 192.168.1.1?" and learns the MAC address that answers.

The data link layer is often split into two sublayers: Logical Link Control (LLC) toward the network layer and Media Access Control (MAC) toward the medium.

### Layer 3: Network

Layer 3 gives every host a logical address and chooses a path across many networks. IPv4 (RFC 791) and IPv6 use addresses that can be summarized into networks. Routers forward packets between networks using a routing table. ICMP, the protocol behind `ping` and `traceroute`, also sits here. Multilayer switches that route are Layer 3 devices.

### Layer 4: Transport

Layer 4 delivers data between applications on two hosts. Port numbers identify the application. TCP (RFC 9293) is connection-oriented: a three-way handshake, sequence numbers, acknowledgements, retransmission and flow control. UDP is connectionless and cheap, used for DNS queries, voice and video. A firewall that filters by port works at Layer 4.

### Layers 5, 6 and 7

Layer 5 sets up, keeps and tears down sessions, including checkpoints. Layer 6 translates between the application's data format and what goes on the wire: character encoding, compression and the encryption format (for example the TLS record format). Layer 7 is where network services meet the user's software: HTTP for web, SMTP for mail, DNS for names, SSH for remote shells. Layer 7 does not mean "the application itself"; it means the protocol the application uses to talk over the network.

In practice the top three layers are often treated as one block. The exam still expects you to place protocols, so remember that TLS is usually described at Layer 6 (and sometimes 5), and that DNS and HTTP are Layer 7.

### Peer communication and the PDU

A layer on the sender builds a protocol data unit (PDU) and the peer layer on the receiver reads it. The Layer 4 PDU is a segment (TCP) or datagram (UDP); at Layer 3 it is a packet; at Layer 2 a frame; at Layer 1 bits. The next lesson covers how headers are added and removed (encapsulation and de-encapsulation).

```oca-walkthrough
{
  "id": "netp-l-1-1-osi-encap",
  "mode": "flow",
  "platform": "OSI 7-Layer Stack",
  "title": "Encapsulation from application data to physical bits",
  "caption": "Each layer wraps the upper-layer payload with its own header (and trailer at Layer 2) before transmission.",
  "trademark": "Illustrative schematic aligned to the CompTIA Network+ (N10-009) exam domain topics. CompTIA and Network+ are registered trademarks of CompTIA, Inc. OpenCert Academy is not affiliated with CompTIA.",
  "nodes": [
    {
      "id": "l7",
      "label": "L7 to L5 Data",
      "sub": "HTTP / DNS payload"
    },
    {
      "id": "l4",
      "label": "L4 Segment",
      "sub": "TCP / UDP ports"
    },
    {
      "id": "l3",
      "label": "L3 Packet",
      "sub": "Src / Dst IP"
    },
    {
      "id": "l2",
      "label": "L2 Frame",
      "sub": "MAC + FCS"
    },
    {
      "id": "l1",
      "label": "L1 Bits",
      "sub": "Copper / Fiber / RF"
    }
  ],
  "steps": [
    {
      "label": "1. Create application payload",
      "note": "Application, Presentation, and Session layers prepare user data for transport.",
      "activeNodes": [
        "l7"
      ]
    },
    {
      "label": "2. Add L4 transport header",
      "note": "TCP or UDP wraps the data into a segment or datagram with source and destination ports.",
      "activeNodes": [
        "l4"
      ]
    },
    {
      "label": "3. Add L3 IP header",
      "note": "Network layer adds logical source and destination IP addresses for end-to-end routing.",
      "activeNodes": [
        "l3"
      ]
    },
    {
      "label": "4. Frame for local link",
      "note": "Data Link layer adds next-hop MAC addresses, VLAN tag if trunked, and an FCS checksum.",
      "activeNodes": [
        "l2"
      ]
    },
    {
      "label": "5. Transmit as signals",
      "note": "Physical layer encodes frame bits as electrical pulses, light, or radio waves.",
      "activeNodes": [
        "l1"
      ]
    }
  ]
}
```

## Isolate faults layer by layer during an outage

Use the model as a bottom-up checklist. Start with the branch office from the scenario.

1. **User 1: no link light.** Check Layer 1. Swap the patch cable, try another wall port, look at the switch port LED. A replaced cable restores link.
2. **User 2: `https://10.20.0.5` works, `https://intranet` does not.** The IP path (Layers 1 to 4) clearly works, because the page loads by address. The failure is name resolution at Layer 7. Confirm with:

```
C:\> nslookup intranet
Server:  UnKnown
Address:  10.20.0.2

*** UnKnown can't find intranet: Non-existent domain
```

The internal DNS server has no record, or the client has the wrong DNS suffix. The fix is a DNS record, not a cable.

3. **User 3: can ping the gateway, web app times out.** Layers 1 to 3 work as far as the gateway. Test the transport port directly:

```
PS C:\> Test-NetConnection app.example.internal -Port 443
ComputerName     : app.example.internal
RemoteAddress    : 10.30.4.20
RemotePort       : 443
TcpTestSucceeded : False
```

`TcpTestSucceeded : False` points to Layer 4: a firewall rule or a service that is not listening. You have separated the three tickets into three layers without guessing.

A second habit is to read the layer from the tool that reports the error. "Destination host unreachable" from a local router is Layer 3. "Connection refused" means a Layer 4 reset from a host with no listener. An HTTP 503 is Layer 7, and the network is working well enough to deliver a server error.

### Devices by layer

| Device | Layer | Decides based on |
|---|---|---|
| Hub, repeater, media converter | 1 | Nothing (copies signal) |
| Bridge, Layer 2 switch, wireless access point | 2 | Destination MAC |
| Router, Layer 3 switch | 3 | Destination IP |
| Stateful firewall, load balancer (port based) | 4 | IP and port |
| Proxy, web application firewall, content filter | 7 | URL, headers, content |

During incident bridges, cite both the layer number and the protocol data unit (bits, frames, packets, segments, data) so cabling teams and application teams isolate responsibility without talking past each other.

:::predict A switch drops frames because a port is on the wrong VLAN. Which OSI layer owns that decision?
Layer 2 (Data Link) owns Ethernet framing, MAC addresses, and 802.1Q VLAN tags.
:::

:::warning Avoid confusing transport ports with network addresses
- **Confusing the OSI model with the TCP/IP model.** OSI has seven layers, TCP/IP has four or five. On the exam, "Layer 3" always means OSI numbering.
- **Placing a switch at Layer 3.** A basic switch forwards on MAC addresses and is Layer 2. Only a multilayer (Layer 3) switch routes.
- **Treating "the application" as Layer 7.** The browser is not Layer 7. The HTTP protocol it speaks is.
- **Skipping Layer 1.** A large share of real outages are cables, SFPs and power. Check the physical path before changing configuration.
- **Mixing up PDU names.** A TCP segment sits inside an IP packet, which sits inside an Ethernet frame. Do not call everything a packet when the question asks for the Layer 2 unit.
- **Blaming the network for a Layer 7 error.** If you receive an HTTP error code, packets are flowing. Look at the server or application.
:::

:::exam-lens Map symptoms, PDUs, and devices to exact OSI layers
- Name each layer's number, its job and its PDU.
- Place a device (hub, switch, router, firewall, proxy) or protocol (ARP, IP, ICMP, TCP, UDP, TLS, HTTP) at the right layer.
- Decide from a symptom which layer is the likeliest location of a fault.
- Distinguish a MAC address (Layer 2) from an IP address (Layer 3) from a port (Layer 4).
- Know that encapsulation moves down the stack on the sender and de-encapsulation moves up on the receiver.

Key takeaways:

- OSI has seven layers: Physical, Data link, Network, Transport, Session, Presentation, Application.
- Layer 1 handles signals, Layer 2 local frames and MAC addresses, Layer 3 IP addressing and routing, Layer 4 ports and reliability.
- PDUs are bits, frames, packets, segments or datagrams, then data.
- Hubs are Layer 1, switches Layer 2, routers Layer 3, and proxies and web firewalls Layer 7.
- Troubleshoot bottom up or by symptom, and let the error message name the layer.
:::
