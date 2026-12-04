---
id: ccna-l-2.1
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-2.1]
lang: en
title: "Layer 2 and Layer 3 interfaces: switchports, routed ports, SVIs and inter-VLAN routing on a multilayer switch"
summary: "The difference between switchports and routed ports, how an SVI gives a VLAN a gateway, and the commands to build and verify inter-VLAN routing."
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-23
  - url: https://standards.ieee.org/ieee/802.1Q/10323/
    title: "IEEE 802.1Q, Bridges and Bridged Networks"
    checked: 2026-11-23
    expect: ["Bridges and Bridged Networks"]
  - url: https://www.rfc-editor.org/rfc/rfc1812
    title: "RFC 1812, Requirements for IP Version 4 Routers"
    checked: 2026-11-23
    expect: ["Requirements for IP Version 4 Routers"]
  - url: https://www.rfc-editor.org/rfc/rfc791
    title: "RFC 791, Internet Protocol"
    checked: 2026-11-23
    expect: ["Internet Protocol"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A new office has VLAN 10 for staff and VLAN 20 for printers. A user in VLAN 10 cannot print because nothing routes between the VLANs. The distribution switch is a multilayer switch, and the link to the edge router is meant to be a plain routed link with no VLANs. You must create the gateways, enable routing, and make the router link a routed port.

## What you need to know

### Layer 2 port or Layer 3 port

On a Catalyst switch, every physical port is a **switchport** by default. It belongs to a VLAN, learns MAC addresses and carries no IP address. A **routed port** is a physical port converted to a Layer 3 interface with `no switchport`. It has an IP address, no VLAN membership, and it does not run spanning tree for that link.

| Feature | Switchport (Layer 2) | Routed port (Layer 3) |
|---|---|---|
| Configured with | `switchport` (default) | `no switchport` |
| IP address | None | Yes |
| VLANs | Access or trunk | None |
| Spanning tree | Yes | No |
| Typical use | Hosts, APs, links between switches in the same VLAN domain | Link to a router, a firewall or another L3 switch |

A routed link between a distribution switch and a core is normal in modern campus designs because it avoids spanning tree on that link and limits the broadcast domain.

### Switch virtual interfaces

An **SVI** (switch virtual interface) is a virtual Layer 3 interface for a VLAN, created with `interface vlan <id>`. It acts as the default gateway for hosts in that VLAN. For an SVI to be `up/up`, three things must be true:

1. The VLAN exists in the VLAN database.
2. At least one port in that VLAN is up, either an access port in the VLAN or a trunk that carries it.
3. The SVI is not shut down.

For the switch to route between SVIs it also needs `ip routing`. Without it the switch still has SVIs and can be pinged, but it does not forward traffic between them.

### Inter-VLAN routing options

| Method | How it works | When it is used |
|---|---|---|
| Legacy, one router interface per VLAN | One physical link per VLAN | Obsolete |
| **Router on a stick** | One trunk to a router with a subinterface per VLAN | Small branches. Covered in the next lesson |
| **Multilayer switch with SVIs** | The switch routes in hardware between SVIs | Campus distribution and core |

### Default gateway and traffic flow

A host sends a packet to its default gateway, the SVI address, when the destination is in another subnet. The switch looks up the route and forwards the frame into the destination VLAN. All of this happens inside one box, so the cost is low.

## How it works in practice

Build the gateways for VLANs 10 and 20 and a routed link to the edge router.

```
DS1(config)# ip routing
DS1(config)# vlan 10
DS1(config-vlan)# name STAFF
DS1(config-vlan)# vlan 20
DS1(config-vlan)# name PRINTERS
DS1(config-vlan)# exit
DS1(config)# interface Vlan10
DS1(config-if)# ip address 10.1.10.1 255.255.255.0
DS1(config-if)# no shutdown
DS1(config-if)# interface Vlan20
DS1(config-if)# ip address 10.1.20.1 255.255.255.0
DS1(config-if)# no shutdown
DS1(config-if)# interface GigabitEthernet1/0/48
DS1(config-if)# description ROUTED-TO-EDGE
DS1(config-if)# no switchport
DS1(config-if)# ip address 10.1.255.1 255.255.255.252
DS1(config-if)# no shutdown
DS1(config-if)# exit
DS1(config)# ip route 0.0.0.0 0.0.0.0 10.1.255.2
```

Verify:

```
DS1# show ip interface brief | exclude unassigned
Interface              IP-Address      OK? Method Status                Protocol
Vlan10                 10.1.10.1       YES manual up                    up
Vlan20                 10.1.20.1       YES manual up                    up
GigabitEthernet1/0/48  10.1.255.1      YES manual up                    up

DS1# show ip route
Gateway of last resort is 10.1.255.2 to network 0.0.0.0

S*    0.0.0.0/0 [1/0] via 10.1.255.2
      10.0.0.0/8 is variably subnetted, 7 subnets, 2 masks
C        10.1.10.0/24 is directly connected, Vlan10
L        10.1.10.1/32 is directly connected, Vlan10
C        10.1.20.0/24 is directly connected, Vlan20
L        10.1.20.1/32 is directly connected, Vlan20
C        10.1.255.0/30 is directly connected, GigabitEthernet1/0/48
L        10.1.255.1/32 is directly connected, GigabitEthernet1/0/48
```

C routes are directly connected networks and L routes are the local interface addresses (IOS XE). A user at 10.1.10.50 with gateway 10.1.10.1 can now reach the printer at 10.1.20.15.

### If an SVI is down/down

```
DS1# show interfaces Vlan20
Vlan20 is down, line protocol is down
DS1# show vlan brief | include 20
20   PRINTERS    active
```

The VLAN exists but has no active port. Plug in the printer switch, or add the VLAN to the trunk, and the SVI comes up. If `show vlan brief` lacks VLAN 20, create it. If the SVI is administratively down, `no shutdown`.

### Checking whether a port is a switchport

Use `show interfaces GigabitEthernet1/0/48 switchport` to confirm a port: it reports `Switchport: Disabled` for a routed port. If a configuration with `ip address` is rejected on a port, the port is still a switchport, and `no switchport` is the missing command.

### Tracing one packet through the switch

Walk a packet from 10.1.10.50 (VLAN 10) to the printer 10.1.20.15 (VLAN 20). The PC sees that 10.1.20.15 is outside 10.1.10.0/24, so it ARPs for its gateway 10.1.10.1 and sends the frame to the switch's MAC address on VLAN 10. The switch strips the Layer 2 header, looks up 10.1.20.0/24 in its routing table (a connected route on Vlan20), and ARPs for 10.1.20.15 inside VLAN 20. It then builds a new frame with the SVI Vlan20 MAC as source and the printer MAC as destination. Only the Layer 2 header changed. The IP header is the same except for the TTL, which went down by one. When a ticket says "ping to the gateway works, ping to the other VLAN fails", compare `show ip route` for the destination, `show ip arp` for the printer, and the access list on either SVI.

```
DS1# show ip arp vlan 20
Protocol  Address      Age (min)  Hardware Addr   Type   Interface
Internet  10.1.20.1           -   0050.56a0.0114  ARPA   Vlan20
Internet  10.1.20.15          3   0021.5a3c.7788  ARPA   Vlan20
```

An incomplete ARP entry for the printer means no reply arrives from VLAN 20, so check the printer port, its VLAN and any port security on it.

## Common pitfalls

- **Forgetting `ip routing`.** SVIs exist and ping from the switch, but the VLANs do not talk to each other.
- **SVI stays down because the VLAN has no active port.** Check the VLAN database and the trunk.
- **Applying `ip address` to a switchport.** Use `no switchport` first.
- **Forgetting the default route on the multilayer switch.** Users reach each other but not the Internet.
- **Putting a routed port next to a trunk with the same VLAN.** The routed port does not take part in VLANs, so mixing them in a design leads to missing reachability.
- **Using the same subnet on two SVIs.** IOS XE rejects the second address as overlapping.

## Exam focus

- Decide whether a link should be a switchport or a routed port and configure it.
- Configure an SVI and know the conditions that bring it up.
- Know that a multilayer switch needs `ip routing` and a route to the rest of the network.
- Read `show ip interface brief`, `show ip route` and `show interfaces switchport` to find a missing gateway or routing.

## Summary

- A switchport is Layer 2 and belongs to a VLAN. A routed port has an IP address and no VLAN.
- An SVI is the gateway of a VLAN. It needs the VLAN, an active port and no shutdown.
- `ip routing` makes a multilayer switch forward between SVIs.
- Routed links avoid spanning tree and shrink broadcast domains.
- C and L routes show connected networks and local addresses.
