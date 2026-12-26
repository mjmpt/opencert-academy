---
id: acnt-l-2.2
exam: hpe3-u01
exam_version: "Exam Preparation Guide Revision 6 (date shown as 'January 0001' in the PDF footer, to confirm)"
objective_ids: [u01-2.2]
lang: en
title: "Encapsulation and headers"
summary: "Senders add headers downward; receivers remove them upward. Ethernet carries MACs and EtherType; IP carries addresses and protocol. TCP and UDP carry ports; TCP adds sequence and flags. Routers rebuild layer 2 frames and decrement TTL. Overhead bytes explain MTU behaviour."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc793.txt
    title: "RFC 793, Transmission Control Protocol (IETF)"
    checked: 2026-12-09
    expect: ["Transmission Control Protocol"]
  - url: https://www.rfc-editor.org/rfc/rfc791.txt
    title: "RFC 791, Internet Protocol (IETF)"
    checked: 2026-12-09
    expect: ["Internet Protocol"]
  - url: https://standards.ieee.org/ieee/802.3/6047/
    title: "IEEE 802.3, Ethernet (IEEE)"
    checked: 2026-12-09
    expect: ["Ethernet"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A packet capture exercise lands on the trainee desk: one HTTP request shown as raw bytes, and the task is to explain why the message grows by a header at every layer on the sender and sheds them in reverse on the receiver. The same messages appear on an exam style capture with IP header, TCP header and Ethernet trailer questions. Understanding who adds what, and in which order, converts a confusing byte dump into a labelled diagram.
:::

## What you need to know

### Encapsulation on the sender

Encapsulation is the sender wrapping data at each layer it passes down. The application produces data. The transport layer wraps it in a segment or datagram header with source and destination ports, giving TCP header plus data or UDP header plus data. The network layer wraps that in a packet header with source and destination IP addresses and a protocol field naming the layer 4 protocol. The data link layer wraps the packet in a frame with MAC addresses and a trailer holding the frame check sequence. The physical layer sends the resulting bitstream on the medium. The mnemonic order when reading a capture from the outside in is frame, packet, segment, data. Header fields answer specific questions. Ports say which application conversation. IP addresses say which networks. MAC addresses say which devices on this one link. The trailer check at layer 2 detects corruption on that link only. Each wrapper is added by a different layer, and each receiving layer removes exactly its own wrapper.

### Decapsulation on the receiver

Decapsulation is the reverse walk. The receiver physical layer turns bits back into a frame. Layer 2 checks the frame check sequence, reads the destination MAC and passes the payload upward if the frame is for it or a broadcast or multicast group it joined. Layer 3 reads the IP header, checks that the destination IP is its own or a forwarded address, and passes the payload to the layer 4 protocol named in the header. Layer 4 demultiplexes by port to the right application process and, for TCP, reassembles order and requests retransmission of gaps. Layers 5 to 7 then handle session, format and the application service. Two exam traps live here. First, headers are stripped as data rises, so by the time the application sees the message only payload remains. Second, a router performs a partial decapsulation: it removes the incoming layer 2 frame, reads layer 3, chooses a next hop, then builds a brand new layer 2 frame for the outgoing link with new MAC addresses.

### What each header carries

The Ethernet header and trailer carry destination and source MAC addresses, an EtherType field naming the payload protocol such as IPv4, IPv6 or ARP, and a frame check sequence computed over the frame. The IPv4 header carries version, header length, total length, TTL, protocol number (6 for TCP, 17 for UDP, 1 for ICMP), header checksum, and the source and destination IP addresses. The IPv6 header is simpler and fixed size, carrying version, payload length, next header, hop limit and the two 128 bit addresses. The TCP header carries source and destination ports, sequence and acknowledgement numbers, flags such as SYN, ACK and FIN, a window size and its own checksum. The UDP header is minimal: ports, length and checksum. Knowing field ownership answers capture questions instantly. A question asking which field changes at every router wants the MAC addresses and the TTL or hop limit. A question asking which fields stay from end to end wants the IP addresses and ports.

### Overhead and MTU in practice

Every header and trailer adds overhead bytes that carry no user data. An Ethernet frame adds 18 bytes including trailer, IPv4 adds at least 20 bytes of header, and TCP adds at least 20 more. A 1500 byte payload therefore travels as about 1540 bytes on the wire before preamble details. The Maximum Transmission Unit, usually 1500 bytes on Ethernet, caps the IP packet size for a link. When a packet exceeds the next link MTU, IPv4 routers may fragment it or drop it and signal the sender, while IPv6 forbids router fragmentation and relies on path MTU discovery. Encapsulation also explains tunnelling: a whole original packet can become the payload inside a new header, adding another full set of wrappers. For the exam, the core facts are order, ownership and change. Headers are added top down on send and removed bottom up on receive. MAC addresses change per hop. IP addresses stay unless NAT intervenes. Ports identify the application conversation from end to end.

## How it works in practice

The trainee labels one web request at each layer. The byte counts below are the standard Ethernet and IP values used in exam captures.

```text
Sender wrap order (top to bottom)
 Application data (HTTP request)
 + TCP header: ports 52341 -> 443, flags, sequence  (segment)
 + IP header: 192.168.1.10 -> 203.0.113.5, protocol 6 (packet)
 + Ethernet header/trailer: MACs, EtherType 0x0800, FCS (frame)
 -> bits on the wire

Receiver unwrap order (bottom to top)
 frame check -> pass payload up
 IP header -> deliver to protocol 6
 TCP header -> deliver to port 443 process
 payload -> HTTP service

Router change list: new MACs, TTL minus one,
same IP addresses (unless NAT)
```

Once the capture is labelled, the exam style questions answer themselves. The EtherType field identifies IPv4 inside the frame. The protocol field value 6 identifies TCP inside the packet. The destination port 443 identifies the HTTPS service. A router screenshot that shows different MAC addresses on each side is normal encapsulation behaviour, not corruption. Labelling first and judging second is the habit this objective rewards.

### Comparison

| Wrapper | Added by | Key fields | Changes per hop? |
| --- | --- | --- | --- |
| Segment header | Transport (TCP or UDP) | Ports, sequence numbers, flags | No, end to end |
| Packet header | Network (IP) | Source and destination IPs, TTL | TTL changes; IPs stay |
| Frame header and trailer | Data link (Ethernet) | MAC addresses, EtherType, FCS | Yes, rebuilt each hop |
| Payload | Application | HTTP, DNS, file data | Unchanged by routers |

Per hop change is the favourite exam discriminator. MAC fields and TTL change; IP and port fields normally do not.

:::warning Common pitfalls
- Reversing the order and unwrapping the TCP header before the Ethernet frame.
- Expecting MAC addresses to survive a router unchanged.
- Forgetting the frame check sequence sits in the trailer after the payload.
- Confusing the IP protocol field with a port number when identifying TCP or UDP.
- Ignoring overhead when judging whether a packet fits a link MTU.
:::

:::exam-lens Exam focus
- State the wrap order from application data to bits on the wire.
- Name the key fields in Ethernet, IP, TCP and UDP headers.
- Explain which fields a router rewrites and which it preserves.
- Use EtherType and protocol fields to identify payload types in a capture.
:::

### Case review: follow the fields across a routed path

A branch user reports intermittent uploads to a file service. The capture from the laptop shows an Ethernet frame with the laptop MAC as source, the local gateway MAC as destination, an IPv4 packet addressed to the file server, and a TCP segment addressed to the service port. At the branch router’s other interface, the source and destination MAC addresses differ, while the IP source and destination remain the same and TTL is one lower. That is expected forwarding behavior. It is not evidence that the router substituted the wrong endpoint.

A competing explanation is that the changing MAC address proves a man-in-the-middle condition. The two captures do not support that claim: the branch router is the next hop on one link and builds a new frame for the next link. Confirm the router interface identities and compare the packet fields at the same point in the route. Another explanation is an MTU mismatch. Here, small requests succeed while larger uploads stall, which raises that possibility. Compare packet sizes, fragmentation indicators, retransmissions, and any path MTU messages. If the TCP handshake succeeds but larger packets repeatedly fail at a specific size, the evidence points toward a path-size issue. If no TCP connection opens at all, focus first on service reachability and policy rather than payload overhead.

The frame check sequence protects the frame on its local link. It is recalculated when a new frame is built, so it should not be compared as an end-to-end identifier. The IP header provides network-layer addressing and protocol identification; the transport header identifies the conversation using ports and, for TCP, sequence and acknowledgement fields. A capture tool may display a checksum warning because of network-interface checksum offload, where hardware fills the checksum after the capture point. Before declaring corruption, compare a capture taken at a suitable point or inspect receiver counters. Evidence must account for where the observation was made.

A reliable field-reading routine is to name the wrapper, identify the field owner, and then ask whether a router should change it. MAC addresses are link-local and normally change at each routed hop. TTL or hop limit decreases as the packet is forwarded. IP addresses and transport ports ordinarily remain end to end, except when an explicitly configured translation function changes them. The protocol or next-header field indicates what follows at the network layer. This sequence prevents a common support error: treating every changing value as a fault, or every stable value as proof that the entire path is healthy.

```oca-lab
{
  "type": "branch",
  "id": "hpe3u01-22-header-path-branch",
  "title": "Read the routed capture pair",
  "prompt": "Compare captures from adjacent interfaces and identify expected forwarding changes.",
  "start": "compare",
  "nodes": {
    "compare": {
      "prompt": "At the client, the frame is source MAC A to gateway MAC B, IP source 10.20.4.8 to 10.40.8.9, TTL 64. At the router egress, MACs are C to D and TTL is 63. What is the best interpretation?",
      "choices": [
        {
          "label": "The router rebuilt the layer 2 frame and decremented TTL while forwarding the packet.",
          "verdict": "best",
          "next": "size",
          "outcome": "The observations match normal routed forwarding",
          "explain": "MAC addresses identify the local link and are replaced for the next link. IPv4 TTL decreases as a router forwards the packet."
        },
        {
          "label": "The changed MAC addresses prove the destination IP was rewritten by the router.",
          "verdict": "avoid",
          "outcome": "Link addressing is confused with network addressing",
          "explain": "A MAC change is expected at a routed hop and does not show IP translation. Compare source and destination IP fields directly; they remain unchanged in the supplied evidence."
        }
      ]
    },
    "size": {
      "prompt": "A small TCP request completes, but a large transfer stalls. A capture shows repeated retransmissions near the path MTU and no smaller-segment retry. What evidence should guide the next administrative check?",
      "choices": [
        {
          "label": "Treat the TCP port as closed because any transfer stall means no listener exists.",
          "verdict": "avoid",
          "outcome": "Successful connection evidence is discarded",
          "explain": "The completed request indicates a TCP connection existed. A size-dependent stall points toward packet sizing or path handling, so inspect MTU settings, fragmentation evidence, and path MTU messages."
        },
        {
          "label": "Compare packet sizes and MTU configuration at each approved path boundary, and inspect fragmentation and path MTU signals before changing settings.",
          "verdict": "best",
          "outcome": "The size-dependent symptom is tested at the relevant layer",
          "explain": "Small traffic succeeds while larger packets fail, which makes a path MTU issue plausible. Captures and interface configuration can confirm the cause before a controlled change."
        }
      ]
    }
  }
}
```

:::predict A router-side capture shows new Ethernet MAC addresses and an IPv4 TTL reduced by one, while source and destination IP addresses stay the same. Is this expected, and which layer rebuilt the frame?
Yes. A router forwards the IP packet and builds a new layer 2 frame for the outgoing link, so MAC addresses change and TTL decreases.
:::

## Summary

- Senders add headers downward; receivers remove them upward.
- Ethernet carries MACs and EtherType; IP carries addresses and protocol.
- TCP and UDP carry ports; TCP adds sequence and flags.
- Routers rebuild layer 2 frames and decrement TTL.
- Overhead bytes explain MTU behaviour.
