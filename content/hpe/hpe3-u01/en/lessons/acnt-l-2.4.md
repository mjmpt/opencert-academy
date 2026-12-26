---
id: acnt-l-2.4
exam: hpe3-u01
exam_version: "Exam Preparation Guide Revision 6 (date shown as 'January 0001' in the PDF footer, to confirm)"
objective_ids: [u01-2.4]
lang: en
title: "Common protocols from layer 2 to layer 7"
summary: "Layer 2 frames data locally with MAC addresses. Layer 3 addresses and routes packets with IP. Layer 4 transports conversations with TCP or UDP ports. Layer 7 protocols deliver named user services. Placement clues appear in every protocol stem first."
origin: ai-draft
sources:
  - url: https://standards.ieee.org/ieee/802.3/6047/
    title: "IEEE 802.3, Ethernet (IEEE)"
    checked: 2026-12-09
    expect: ["Ethernet"]
  - url: https://standards.ieee.org/ieee/802.11/7028/
    title: "IEEE 802.11, Wireless LAN (IEEE)"
    checked: 2026-12-09
    expect: ["Wireless LAN"]
  - url: https://www.rfc-editor.org/rfc/rfc791.txt
    title: "RFC 791, Internet Protocol (IETF)"
    checked: 2026-12-09
    expect: ["Internet Protocol"]
  - url: https://www.rfc-editor.org/rfc/rfc793.txt
    title: "RFC 793, Transmission Control Protocol (IETF)"
    checked: 2026-12-09
    expect: ["Transmission Control Protocol"]
  - url: https://www.rfc-editor.org/rfc/rfc768.txt
    title: "RFC 768, User Datagram Protocol (IETF)"
    checked: 2026-12-09
    expect: ["User Datagram Protocol"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A new technician inherits a small office and a capture file full of unfamiliar protocol names. The senior asks for a one line job description for each protocol in the capture and the layer where it works. Without that map, every later troubleshooting step is guesswork. The technician builds the map protocol by protocol, from the Ethernet frame on the wire up to the HTTP request the user actually cares about.
:::

## What you need to know

### Layer 2 link protocols

At layer 2, Ethernet (IEEE 802.3) frames data for wired links with MAC addressing, EtherType identification and a frame check sequence, and switches forward those frames inside VLANs. WiFi (IEEE 802.11) frames data for radio links between clients and access points, with its own header, acknowledgements and contention rules, then bridges frames onto the wired LAN. Spanning tree protocols (802.1D family) run between switches to block redundant paths and prevent loops. LLDP (802.1AB) runs between neighbouring devices to advertise identity, port and capabilities. VLAN tagging under 802.1Q marks frames with a virtual network identifier so one physical link can carry several logical LANs. Exam stems place each of these at layer 2 by asking about MAC addresses, switch ports, broadcast domains or frames. The key contrast is scope: layer 2 protocols deliver within one link or one broadcast domain, and a router boundary ends their reach. If a question mentions frames, MAC tables or trunk ports, think layer 2 first.

### Layer 3 network protocols

IPv4 (RFC 791) supplies logical addressing, the packet header with TTL and protocol fields, and fragmentation when links demand it. IPv6 (RFC 8200) supplies 128 bit addressing with a fixed header, extension headers and no broadcast. ICMP in IPv4 and ICMPv6 in IPv6 carry errors and diagnostics: echo request and echo reply for ping, destination unreachable messages, and time exceeded notices. ARP resolves IPv4 addresses to MAC addresses on the local link, while IPv6 uses Neighbor Discovery messages instead. Routing protocols such as OSPF and BGP exchange path information between routers at layer 3, even though modern versions ride over layer 4 transports for their adjacency traffic in some cases. The exam habit is to tie each protocol to its address type. MAC questions belong to layer 2, IP questions to layer 3, and ICMP questions to diagnostics and error signalling. A ping failure with a working link points at layer 3 addressing or routing, and the ICMP error message, when one arrives, names the failing hop or condition.

### Layer 4 transport protocols

TCP (RFC 793) is the reliable transport: connection setup with the three way handshake, sequencing, acknowledgement, retransmission, flow control by window, and congestion behaviour. Applications that cannot lose or reorder data, such as web browsing, file transfer, email and remote administration, ride on TCP. UDP (RFC 768) is the minimal transport: ports, length and checksum, with no connection, no ordering and no retransmission. Streaming media, VoIP, DNS queries and online games favour UDP because late data is useless data and lower delay matters more than perfection. Port numbers bind both protocols to applications, with well known ports such as 443 for HTTPS over TCP and 53 for DNS over UDP or TCP. Exam stems cue the transport by consequence. Lost data that must arrive complete points to TCP. Real time media that tolerates loss points to UDP. A question naming ports without reliability language still needs the protocol field or port context to decide which transport a service uses.

### Layer 7 application protocols

Application protocols deliver the service itself. HTTP and HTTPS carry web pages and API traffic, with HTTPS adding TLS encryption. DNS resolves names to addresses. DHCP assigns addresses and options. FTP transfers files with separate control and data connections. SSH provides encrypted remote administration and tunnelling. SMTP, IMAP and POP3 move mail. SNMP monitors and manages devices. NTP synchronises time. LLDP sits at layer 2 for neighbour discovery despite its management flavour, a favourite placement trap. The layer 7 habit is to ask what the user would say is broken. Cannot reach a site by name but can by IP address is a DNS statement. No address at all is a DHCP statement. A certificate warning is a TLS and presentation statement wrapped around HTTP. Naming the application protocol and its usual transport and port together, for example DNS over UDP port 53 or SSH over TCP port 22, answers placement and port questions in one move.

## How it works in practice

The technician builds the capture map in four rows, one per layer group. Each row takes the protocol, its job in five words or fewer, and its layer.

```text
Protocol map from the capture
 L2: Ethernet frames, WiFi frames, STP, LLDP, VLAN tags
 L3: IPv4 and IPv6 packets, ICMP errors, ARP, ND
 L4: TCP reliable streams, UDP low delay datagrams
 L7: HTTP/HTTPS, DNS, DHCP, FTP, SSH, SMTP, SNMP, NTP

Placement checks used in the map:
 frames and MACs        -> layer 2
 IP addresses and TTL   -> layer 3
 ports and reliability  -> layer 4
 named service or user symptom -> layer 7
```

With the map written, the capture stops being noise. A row of ARP frames explains one address resolution, the ICMP destination unreachable explains the ping failure, and the TCP segments to port 443 explain the browser session. The ticket that started the exercise needed no protocol changes at all, only correct names for what was already on the wire. That naming step is exactly what layer placement questions test.

### Comparison

| Protocol | Layer | Job in brief | Usual transport and port |
| --- | --- | --- | --- |
| Ethernet and WiFi | 2 | Frame data on one link | Link itself |
| IPv4, IPv6, ICMP | 3 | Address and route packets, report errors | Payload of layer 2 frames |
| TCP | 4 | Reliable ordered streams | Ports per application |
| UDP | 4 | Fast unordered datagrams | Ports per application |
| DNS, DHCP, HTTP, SSH | 7 | Name, address and web services | UDP 53, UDP 67/68, TCP 443, TCP 22 |

Carrier, address, transport and service form the four placement tests. Answer all four and the layer is rarely in doubt.

### Ticket evidence: separate name, path, and transport failures
A help desk ticket says a workstation can open a web portal by numeric address, but the normal name fails. A packet capture shows DNS queries leaving on UDP port 53 with no response, while an HTTPS connection to the numeric address completes over TCP port 443. The first tempting explanation is that the web service is down. The completed TCP session contradicts that claim. The second is that the switch is dropping frames. The capture shows the host exchanging frames with its gateway, and the same host reaches the destination address. The remaining evidence points to name resolution, an application service carried over UDP, rather than Ethernet, IP reachability, or TCP setup.

A single user report can cross several layers. The browser asks for a name through DNS. DNS returns an address. IP routes packets toward it. TCP establishes a reliable byte stream for HTTPS, and Ethernet carries each next-hop frame. A failure at one stage can make a page unavailable while leaving other stages healthy. A technician should record which stage has direct evidence, then test the next boundary. A successful ping to a numeric address alone does not prove HTTPS works. A successful TCP handshake does not prove the server returned a useful HTTP response. Layer labels help narrow the question; they do not replace checking the application result.

For this ticket, compare a query to the configured resolver with a query to an approved working resolver only where policy permits. Check the client DNS setting and resolver logs. Keep the successful numeric-address test as evidence that the route and TCP service are available. Do not change VLAN membership or replace a switch based on a name lookup symptom. The repair belongs at the service that failed to answer DNS, and should preserve the independently verified path and web service.

:::warning Common pitfalls
- Placing LLDP at layer 7 because it sounds like management software.
- Describing ARP as a routing protocol instead of a local address resolver.
- Assigning reliable delivery to UDP because a service feels important.
- Forgetting ICMP carries errors and diagnostics, not user data streams.
- Naming a protocol without its layer, transport or port context.
:::

:::predict A laptop reaches a web server by numeric address, completes TCP on port 443, but cannot resolve the service name; the capture shows unanswered DNS queries to its configured resolver. Which layer 7 service should the administrator investigate first?
Investigate DNS resolution at the configured resolver and verify the requested name and record. The working numeric-address route and completed HTTPS TCP session show that Ethernet forwarding, IP reachability, and TCP setup are available for this test. They do not prove the web application response, but the observed failed step is name resolution.
:::

:::exam-lens Exam focus
- Place Ethernet, WiFi, IP, ICMP, ARP, TCP and UDP by layer.
- Match each application protocol to its transport and well known port.
- Use frames, addresses, ports and services as placement clues.
- Explain TCP reliability versus UDP speed trade offs.
:::

## Summary

- Layer 2 frames data locally with MAC addresses.
- Layer 3 addresses and routes packets with IP.
- Layer 4 transports conversations with TCP or UDP ports.
- Layer 7 protocols deliver named user services.
- Placement clues appear in every protocol stem first.
