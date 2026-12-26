---
id: jn-l-1.1
exam: jncia-junos
exam_version: "Junos OS 21.2"
objective_ids: [jn-1.1]
lang: en
title: "Networking fundamentals: collision and broadcast domains, Ethernet, ARP, class of service and transport protocols"
summary: "The Layer 1 to Layer 4 base the JNCIA exam assumes: how switches and routers split a network, how Ethernet and ARP deliver frames, why class of service exists, and how TCP and UDP differ."
origin: ai-draft
sources:
  - url: https://learningportal.juniper.net/juniper/user_activity_info.aspx?id=14354
    title: "Junos, Associate (JNCIA-Junos) certification overview (Juniper)"
    checked: 2026-11-24
    expect: ["collision domains and broadcast domains", "longest match routing"]
  - url: https://www.rfc-editor.org/rfc/rfc826
    title: "RFC 826, An Ethernet Address Resolution Protocol (IETF)"
    checked: 2026-11-24
    expect: ["Address Resolution Protocol"]
  - url: https://www.rfc-editor.org/rfc/rfc9293
    title: "RFC 9293, Transmission Control Protocol (IETF)"
    checked: 2026-11-24
    expect: ["Transmission Control Protocol"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A small manufacturing company still runs its shop floor on two old hubs joined to one flat office switch. Every afternoon, when the label printers and the PLC monitoring PCs are busiest, users report that the file server "freezes" and that VoIP calls to suppliers break up. A ticket reaches the network team: "Find out why the floor network is slow and propose a design before the summer shutdown." The new junior engineer has never worked with hubs and asks the senior engineer to explain, step by step, what is happening on the wire and what a router would change. This lesson covers the answers: collision and broadcast domains, how switches and routers forward, how Ethernet and ARP work together, and why class of service and the choice of TCP or UDP matter for the voice calls.
:::

## What you need to know

### The layered model in one paragraph

Network functions are described in layers. Layer 1 is the physical signal on copper, fiber or radio. Layer 2 (data link) moves frames between devices on the same link, using MAC addresses. Layer 3 (network) moves packets between networks, using IP addresses. Layer 4 (transport) moves data between applications, using ports, with TCP or UDP. Each device works mainly at one layer: a hub at Layer 1, a switch at Layer 2, a router at Layer 3. Knowing the layer tells you what the device can and cannot see.

### Collision domains

A **collision domain** is the part of a network where two frames sent at the same time collide and must be sent again. On a hub, every port shares one collision domain, because a hub repeats every bit out of every port. Half-duplex Ethernet uses CSMA/CD to detect collisions and back off. As more devices talk, more time is lost to collisions and retries. That is the first problem on the shop floor.

A **switch** gives each port its own collision domain. With full-duplex links between a switch port and a host, there are no collisions at all, because each direction has its own path.

### Broadcast domains

A **broadcast domain** is the set of devices that receive a broadcast frame (destination MAC `ff:ff:ff:ff:ff:ff`). A switch floods broadcasts out of every port in the same VLAN, so one switch, or one VLAN, is one broadcast domain. ARP requests, DHCP discovery and some discovery protocols are broadcasts. In a large flat network, every host spends CPU time on broadcasts that are not meant for it.

**Routers separate broadcast domains.** A router does not forward Layer 2 broadcasts from one interface to another. Each router interface, or each VLAN with its own Layer 3 interface, is its own broadcast domain.

### Switches and routers

- A **switch** forwards frames by destination MAC address. It learns source MAC addresses into a MAC table (bridge table) and floods frames for unknown destinations within the VLAN.
- A **router** forwards packets by destination IP address. It looks up the routing table, picks the best matching route, rewrites the Layer 2 header for the next link and decrements the TTL.

Juniper builds both kinds of devices (EX switches, MX and ACX routers, SRX firewalls that also route), and Junos OS runs on all of them.

### Ethernet frames and MAC addresses

An Ethernet MAC address has 48 bits, written as six hexadecimal pairs, for example `00:05:85:1a:2b:3c`. The first 24 bits are the organizationally unique identifier (OUI) of the manufacturer. A frame carries destination MAC, source MAC, an EtherType (such as 0x0800 for IPv4 or 0x86DD for IPv6), the payload and a frame check sequence (FCS). The receiver recalculates the FCS. A mismatch is counted as a CRC error and the frame is dropped.

### ARP: from IP address to MAC address

To send an IPv4 packet on Ethernet, a host needs the MAC address of the next hop: the destination itself if it is on the same subnet, otherwise the default gateway. The **Address Resolution Protocol** (RFC 826) sends a broadcast request ("who has 10.1.1.1?") and the owner answers with a unicast reply. Both sides cache the result. IPv6 does not use ARP. It uses Neighbor Discovery messages carried in ICMPv6, sent to multicast addresses instead of broadcast.

### Class of service

**Class of service (CoS)** treats traffic types differently when a link is congested. Packets are classified (for example by DSCP marking), placed in forwarding classes and queues, and scheduled so that voice and network control traffic leave first while bulk transfers wait. CoS does not create bandwidth. It decides who waits when there is not enough. On Junos, CoS is applied in the Packet Forwarding Engine, at line rate.

### Connection-oriented and connectionless transport

| Property | TCP (connection-oriented) | UDP (connectionless) |
|---|---|---|
| Setup | Three-way handshake (SYN, SYN-ACK, ACK) | None |
| Reliability | Sequence numbers, acknowledgments, retransmission | None; the application handles loss |
| Ordering | Delivers bytes in order | Datagrams may arrive out of order |
| Flow control | Window based | None |
| Typical uses | SSH, HTTPS, BGP (port 179), file transfer | DNS queries, NTP, SNMP, syslog, voice and video media |

TCP's reliability adds delay when packets are lost, because it waits and resends. Voice prefers UDP: a late packet is useless, so it is better to skip it than to wait.

## How it works in practice

### Reading the shop floor problem

The senior engineer draws the current network and the target design:

```text
Today:   PCs, printers, PLC monitors -> hub A -> hub B -> office switch -> file server
         one collision domain per hub, one broadcast domain for everything

Target:  floor VLAN 20 (switch ports, full duplex)  \
                                                     -> router or Layer 3 switch -> server VLAN 30
         office VLAN 10 (switch ports, full duplex) /
         each port its own collision domain, each VLAN its own broadcast domain
```

### What changes, step by step

1. Replacing the hubs with switch ports removes collisions. Each host gets a full-duplex link.
2. Splitting floor, office and servers into VLANs with a Layer 3 interface each limits broadcasts to their own VLAN.
3. Traffic between VLANs is routed. The router answers ARP for its own interface address in each VLAN, and hosts send off-subnet traffic to it.
4. A CoS policy on the uplinks puts voice in a priority queue, so calls stay clear when the file server is busy.

### What you see on a Junos device

On a Junos router or Layer 3 switch, `show arp` lists the IPv4 to MAC entries the device learned, with the interface for each. On a switch, `show ethernet-switching table` lists learned MAC addresses per VLAN (the exact command depends on the platform and software style). `show interfaces ge-0/0/1 extensive` shows CRC and framing errors, which point to Layer 1 problems such as a bad cable or a duplex mismatch.

### A comparison to remember

| Device | Layer | Collision domains | Broadcast domains |
|---|---|---|---|
| Hub | 1 | One for all ports | One |
| Switch | 2 | One per port | One per VLAN |
| Router | 3 | One per port | One per interface |

:::predict After the two hubs are replaced with full-duplex switch ports, CRC errors fall and collisions disappear, but ARP broadcasts still reach every device in VLAN 10. Which part of the design improved, and what boundary is still missing?

**Answer:** The switched full-duplex links removed the shared collision domain and collision problem. VLAN 10 remains one broadcast domain, so a Layer 3 interface or router boundary is still needed to keep its broadcasts from other VLANs.
:::

:::warning Common pitfalls
- **Thinking a switch stops broadcasts.** It does not. A switch floods broadcasts within a VLAN. Only a router, or a Layer 3 boundary between VLANs, separates broadcast domains.
- **Confusing collision and broadcast domains.** Collisions are a Layer 1 and half-duplex problem. Broadcasts are a Layer 2 scope question. A full-duplex switch port can have zero collisions and still be in a huge broadcast domain.
- **Expecting ARP for remote hosts.** A host never ARPs for a destination on another subnet. It ARPs for its default gateway and sends the packet there.
- **Treating CoS as extra bandwidth.** CoS only reorders and drops during congestion. If a link is always full, upgrade it.
- **Assuming UDP is unreliable and therefore bad.** Many important protocols, such as DNS and NTP, run over UDP because they need speed and simplicity, not because the designers ignored reliability.
- **Forgetting IPv6 has no ARP.** Neighbor Discovery replaces it, using ICMPv6 and multicast.
:::

:::exam-lens Exam focus
- Decide how many collision and broadcast domains a drawing with hubs, switches and routers contains.
- Say which device forwards by MAC address and which by IP address.
- Explain what ARP resolves and when a host sends an ARP request.
- Explain the purpose of class of service in plain terms.
- Classify a protocol or application as connection-oriented or connectionless.
:::

## Summary

- Hubs share one collision domain; each switch port is its own collision domain.
- Switches and VLANs define broadcast domains; routers separate them.
- Switches forward by MAC address, routers by IP address and routing table.
- ARP maps an IPv4 address to a MAC address on the local link; IPv6 uses Neighbor Discovery.
- CoS classifies and queues traffic so critical traffic goes first during congestion.
- TCP sets up a session and retransmits; UDP sends datagrams with no setup or delivery guarantee.
