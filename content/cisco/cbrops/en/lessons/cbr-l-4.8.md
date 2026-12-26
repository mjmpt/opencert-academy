---
id: cbr-l-4.8
exam: cbrops
exam_version: "v1.2 (200-201 CCNACBR)"
objective_ids: [cbr-4.8]
lang: en
title: "Protocol header fields for intrusion analysis"
summary: "The header fields of Ethernet, ARP, IPv4, IPv6, TCP, UDP, ICMP, DNS, HTTP and mail protocols that reveal scans, spoofing, tunneling and exploitation, and how to read them in a capture."
origin: ai-draft
sources:
  - url: https://datatracker.ietf.org/doc/html/rfc791
    title: "RFC 791, Internet Protocol (IETF)"
    checked: 2026-11-25
    expect: ["internet protocol"]
  - url: https://datatracker.ietf.org/doc/html/rfc9293
    title: "RFC 9293, Transmission Control Protocol (IETF)"
    checked: 2026-11-25
    expect: ["transmission control protocol"]
  - url: https://datatracker.ietf.org/doc/html/rfc768
    title: "RFC 768, User Datagram Protocol (IETF)"
    checked: 2026-11-25
    expect: ["user datagram protocol"]
  - url: https://datatracker.ietf.org/doc/html/rfc826
    title: "RFC 826, An Ethernet Address Resolution Protocol (IETF)"
    checked: 2026-11-25
    expect: ["address resolution"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A SOC analyst at a regional logistics company receives an IDS alert titled "possible ARP spoofing" from the warehouse network, followed twenty minutes later by an alert for "suspicious DNS TXT responses" from the same subnet. The senior analyst asks for a short note before the shift change that answers three questions: is a device on the warehouse VLAN pretending to be the default gateway, is someone moving data out through DNS, and are the two alerts connected? The only evidence is a 15-minute packet capture from a SPAN port and the IDS alert text. Every answer has to come from header fields, because the payloads are mostly encrypted.
:::

## What you need to know

### Why headers matter

Headers are the part of every packet that the network itself must read, so attackers can only hide so much in them. Even when the payload is encrypted, the headers show who talked to whom, with which protocol, in what order and with which flags. Many attacks leave a signature in headers: scans have unusual flag combinations, spoofing shows inconsistent addresses, and tunneling shows protocols carrying far more data than normal. An analyst who knows the normal value of each important field can spot the abnormal one quickly.

### Ethernet and ARP

The Ethernet header carries the destination MAC, the source MAC and the EtherType, which says what comes next (0x0800 for IPv4, 0x86DD for IPv6, 0x0806 for ARP). ARP maps an IPv4 address to a MAC address on the local segment. Its fields include the operation (1 for request, 2 for reply), the sender MAC and IP, and the target MAC and IP. ARP has no authentication, so any host can send a reply claiming that the gateway IP belongs to its own MAC. Signs of ARP spoofing are unsolicited replies (gratuitous ARP) for the gateway address, two different MAC addresses claiming the same IP in a short time, and a single MAC claiming many IP addresses.

### IPv4 and IPv6

Key IPv4 fields are version, header length, total length, identification, flags and fragment offset, time to live (TTL), protocol (6 for TCP, 17 for UDP, 1 for ICMP), header checksum, and source and destination addresses. Useful clues:

- **TTL.** Operating systems start at typical values (64 for Linux and macOS, 128 for Windows, 255 for many network devices). A reply from a "Windows server" arriving with a TTL near 64 may come from a different device in the path, such as a spoofing host.
- **Fragmentation.** Tiny or overlapping fragments can be used to evade inspection. Fragments with offsets that overlap deserve a closer look.
- **Source address.** Private or reserved addresses arriving from the internet side point to spoofing or misconfiguration.

IPv6 has a simpler fixed header with version, traffic class, flow label, payload length, next header, hop limit and the 128-bit addresses. Extension headers follow the fixed header and can be chained, which some attacks abuse to hide the real upper-layer protocol from simple filters. Router advertisements (ICMPv6 type 134) from a host that is not a router are the IPv6 equivalent of ARP spoofing.

### TCP

TCP headers carry source and destination ports, sequence and acknowledgment numbers, header length, flags, window size, checksum, urgent pointer and options. The flags tell most of the story:

- **SYN** starts a connection, **SYN ACK** answers it, **ACK** completes the three-way handshake.
- **FIN** closes gracefully, **RST** aborts.
- **PSH** asks the receiver to pass data up at once; **URG** marks urgent data.

Abnormal patterns include many SYN packets to many ports with no completed handshakes (a SYN scan), packets with no flags set (a NULL scan), FIN, PSH and URG set together (an Xmas scan), and a flood of SYN packets to one port from many sources (a SYN flood). Sequence numbers that jump unexpectedly in the middle of a session can point to session hijacking or injection.

### UDP and ICMP

UDP has only four fields: source port, destination port, length and checksum. Because it has no handshake, spoofed UDP is easy, which is why amplification attacks use UDP services such as DNS, NTP and memcached. ICMP carries a type and code. Type 8 is echo request and type 0 is echo reply; type 3 is destination unreachable; type 11 is time exceeded, which traceroute uses. Echo packets with large, varying payloads, or a steady stream of ICMP between one internal host and one external host, can indicate an ICMP tunnel.

### DNS

DNS headers include a transaction ID, flags (query or response, recursion desired, response code) and counts of questions and answers. The question section carries the name and record type. Clues for tunneling and exfiltration are very long query names, many unique subdomains under one parent domain, a high share of TXT or NULL record types, and high query volume from one host to one domain. A response code of NXDOMAIN repeated thousands of times can indicate malware trying algorithmically generated domains.

### HTTP and mail headers

For HTTP, analysts look at the method, URI, Host, User-Agent, Referer, Content-Type, Content-Length and status code. Odd user agents, POST requests to a static image path, and very long URIs with encoded characters are common signs of attack tools or web shells. For email, the Received chain shows the path the message took, while From, Return-Path, Reply-To and the Authentication-Results header (SPF, DKIM and DMARC verdicts) help spot spoofed senders. A Reply-To that differs from the From domain is a classic business email compromise clue.

## How it works in practice

### Answering the three questions

The analyst opens the capture and filters for ARP first.

```text
Filter: arp.opcode == 2 && arp.src.proto_ipv4 == 10.20.0.1
Frame 112  10.20.0.1 is at 00:1a:2b:3c:4d:5e   (gateway, known MAC)
Frame 830  10.20.0.1 is at a4:83:e7:11:22:33   (unsolicited reply)
Frame 831  10.20.0.1 is at a4:83:e7:11:22:33   (repeats every 2 s)
```

Two MAC addresses claim the gateway IP, and the second sends replies nobody asked for. The asset inventory maps a4:83:e7:11:22:33 to a warehouse handheld scanner that should never answer for the gateway. That answers the first question: yes, the scanner is poisoning ARP caches.

Next, the analyst checks DNS from the same subnet.

```text
Filter: dns && ip.src == 10.20.0.0/24 && dns.qry.type == 16
Queries: 2,340 TXT queries in 15 min from 10.20.0.57
Sample name: 4f6a2b9c0e1d7a3b5c.data.example-cdn.net
Average query name length: 61 characters (normal on this VLAN: 22)
```

Host 10.20.0.57 is the scanner's own IP. Long random labels under one parent domain, almost all TXT records, at a high rate: this is DNS tunneling. The two alerts are connected. The scanner positioned itself as a man in the middle and is sending data out through DNS.

### Writing the note

The note lists the evidence by frame number, the two MAC addresses, the tunnel domain, query counts and times in UTC. It recommends isolating the scanner at the switch port, blocking the domain at the DNS resolver, and checking the ARP caches of other warehouse devices. It also records what headers cannot show: what data left, since the payload is encoded.

:::warning Common pitfalls
- **Ignoring the EtherType.** It tells you whether you are looking at ARP, IPv4 or IPv6 before you read anything else.
- **Trusting a single field.** TTL and user agent can be faked. Look for consistency across several fields.
- **Reading flags without context.** A single RST is normal; thousands to many ports are not.
- **Missing IPv6.** Many networks run IPv6 by default, and rogue router advertisements are easy to overlook.
- **Treating DNS as harmless.** It is one of the most common channels for covert exfiltration.
:::

:::exam-lens Exam focus
- Name the key fields of Ethernet, ARP, IPv4, IPv6, TCP, UDP, ICMP, DNS, HTTP and SMTP headers.
- Recognize scans from TCP flag combinations: SYN, NULL, FIN and Xmas.
- Recognize ARP spoofing from duplicate or unsolicited replies.
- Spot DNS tunneling from query length, record types and volume.
- Use HTTP and email header fields to identify suspicious clients and spoofed senders.
:::

## Case review: evidence, alternatives, and resolution

The repeated SYNs across ports support scan-like discovery, not proof of compromise. A reset indicates the observed connection did not complete; it does not identify who initiated the activity or why. Compare source ownership, timing, TCP flags, destination pattern, DNS context, and endpoint process telemetry. A misconfigured health check can also fan out, so the analyst should test that explanation against its configured targets and schedule. IP source addresses can be spoofed in some settings, and NAT can make a host appear shared. Correlate timestamps and flow direction before assigning an endpoint. DNS query and response fields can show whether a name resolved to the contacted address, but cached answers and split-horizon DNS complicate a single lookup. HTTP host and request fields may identify a virtual service, yet encrypted payloads limit what a passive sensor can see. Treat the capture as a bounded observation. Preserve the packet timestamp, sensor location, interface, filter, and clock basis. Ask whether the sensor saw both directions; missing return traffic can make a healthy exchange look incomplete. The defensible disposition is a scan-like pattern requiring endpoint and change context, not a declaration that the workstation was breached. Escalate if endpoint evidence, authentication logs, or successful application activity establishes follow-on behavior.

## Summary

- Headers stay visible even when payloads are encrypted.
- ARP has no authentication, so duplicate gateway replies are a strong spoofing sign.
- TCP flags and sequence numbers reveal scans, floods and hijacking.
- DNS query length, type and rate expose tunneling.
- HTTP and mail headers identify unusual clients and forged senders.

:::predict In a support ticket, a sensor records repeated TCP connections to a service that normally receives few requests. The capture shows SYN packets from one workstation to many destination ports, followed by resets, while application logs show no successful sessions. Is this evidence of a completed compromise, a port scan, or a broken client? Explain which header fields support the strongest conclusion and what additional evidence would change it.
The capture supports scan-like discovery, not proof of compromise. Verify the source endpoint and its expected health-check behavior, then correlate with endpoint and application logs. Revisit the evidence before escalating the conclusion.
:::
