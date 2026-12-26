---
id: acnt-l-3.1
exam: hpe3-u01
exam_version: "Exam Preparation Guide Revision 6 (date shown as 'January 0001' in the PDF footer, to confirm)"
objective_ids: [u01-3.1]
lang: en
title: "Switches, routers, multilayer switches and access points"
summary: "Hubs repeat bits; switches forward frames by MAC. Routers forward packets by IP and stop broadcasts. Multilayer switches route between VLANs at speed. APs bridge wireless clients onto the wired LAN. Wireless routers add routing and NAT to an AP and switch."
origin: ai-draft
sources:
  - url: https://standards.ieee.org/ieee/802.3/6047/
    title: "IEEE 802.3, Ethernet (IEEE)"
    checked: 2026-12-09
    expect: ["Ethernet"]
  - url: https://www.rfc-editor.org/rfc/rfc791.txt
    title: "RFC 791, Internet Protocol (IETF)"
    checked: 2026-12-09
    expect: ["Internet Protocol"]
  - url: https://standards.ieee.org/ieee/802.11/7028/
    title: "IEEE 802.11, Wireless LAN (IEEE)"
    checked: 2026-12-09
    expect: ["Wireless LAN"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A small retailer network has a drawing with four identical box icons and no labels. One device connects the till PCs, one joins the shop network to the internet, one wireless device serves customer laptops, and the owner asks why the shop needs all of them. The technician labels each box by the layer it works at and the addresses it uses, then the drawing explains itself to the owner and to the next engineer.
:::

## What you need to know

### Layer 1 and layer 2 forwarding devices

A hub or repeater works at layer 1. It receives bits on one port and repeats them out every other port without reading addresses. Every device shares one collision domain and one bandwidth pool, which is why hubs vanished from serious designs. A switch works at layer 2. It reads source and destination MAC addresses, learns which port each source MAC lives on, and forwards frames only toward the destination port. Each switch port becomes its own collision domain, and full duplex links remove collisions entirely on modern Ethernet. Switches also filter, flood unknown destinations and broadcast frames inside a VLAN, and they can tag VLAN traffic on trunk ports. The exam distinction is address based. Hubs repeat bits blindly. Switches forward frames selectively by MAC. If a stem mentions MAC tables, port learning or flooding unknown unicast, the device is a switch. If it mentions one shared collision domain on a repeater, the answer is a hub.

### Layer 3 forwarding devices

A router works at layer 3. It connects different IP networks, reads destination IP addresses, consults a routing table built from connected routes, static routes and routing protocols, and forwards packets toward the next hop. Each router interface sits in its own broadcast domain, so broadcasts stop there. Routers also decrement TTL, rebuild layer 2 frames per hop and can apply policy such as access lists. A multilayer switch is a switch that also routes. It forwards frames by MAC within VLANs and packets by IP between VLANs, typically in hardware that keeps wire speed performance. Older teaching called some of this layer 2 switching plus layer 3 switching. Place it carefully in exam answers: a multilayer switch is correct when a stem needs inter VLAN routing close to the access layer, while a dedicated router is correct for WAN edges, provider handoffs and heavy policy. Both forward by IP between subnets; the difference is location and feature depth, not the forwarding principle.

### Wireless access points and wireless routers

A wireless access point (AP) attaches wireless clients to a wired LAN. Clients associate to the AP over IEEE 802.11 radio, and the AP bridges their frames onto its Ethernet uplink, usually a switch port supplying Power over Ethernet. A standalone AP extends one LAN segment through the air. A wireless router combines an AP, a small switch and a router in one home or small office box, typically adding a WAN port for the internet connection, DHCP and NAT for the attached LAN. Enterprise APs may be managed by a controller or a cloud platform that sets channels, power and security centrally, while the AP still does the local bridging. Exam traps confuse the names. An AP alone does not route between IP subnets and does not face the internet. A wireless router does both because its router half does. If a stem says battery laptops join the office LAN through one ceiling device on a PoE cable, think AP. If it says the box gets the ISP handoff and hands out private addresses, think wireless router.

### Choosing the right box for the boundary

Every device choice is a boundary choice. Same broadcast domain, MAC forwarding, many endpoint ports: choose a switch. Different IP networks, path selection, broadcast stop: choose a router. Both jobs in one campus closet with VLAN routing at speed: choose a multilayer switch. Wireless clients joining a wired LAN: choose an AP on an uplink switch port. Small site internet edge with wireless in one box: choose a wireless router. Repeaters and hubs appear only as historical or trap options now. Firewalls add policy on a path and often combine with routing at edges, but their exam role is permit or deny decisions rather than basic forwarding. Product names change faster than roles, so answer by role. State the layer, the address type used and the boundary crossed. A stem that gives you a MAC table wants layer 2. A stem that gives you a routing table wants layer 3. A stem that gives you clients associating to a radio cell wants an AP.

## How it works in practice

The retailer drawing is relabelled by boundary. Each label states the layer, the address used and what stops there.

```text
Retailer device labels
 Till PCs and printers (one VLAN)
   -> access switch: MAC forwarding, PoE not needed
 Customer laptops (same LAN via radio)
   -> ceiling AP on switch port: bridges 802.11 to Ethernet
 Shop LAN -> office VLAN -> guest VLAN
   -> multilayer switch: routes between VLANs by IP
 Shop network -> internet
   -> router at edge: routing table, NAT, default route
Boundary notes:
 broadcasts stop at router and at each VLAN boundary
 MAC tables live on switches; routing tables on L3 devices
```

The owner now sees why four boxes with similar shapes earn their keep. Removing the AP strands wireless clients. Removing the switch strands wired endpoints. Removing the multilayer switch merges the VLANs into one broadcast domain. Removing the edge router removes the internet path. Device labels by layer turn a parts list into a design argument, which is precisely what specification questions ask for.

### Comparison

| Device | Layer | Forwards by | Boundary created |
| --- | --- | --- | --- |
| Hub or repeater | 1 | Nothing, repeats bits | None, one collision domain |
| Switch | 2 | MAC address | Separates collision domains per port |
| Router | 3 | IP address and routing table | Separates broadcast domains |
| Multilayer switch | 2 and 3 | MAC within VLANs, IP between VLANs | Routes between local VLANs |
| Access point | 2 plus radio | Bridges WiFi frames to Ethernet | Extends LAN through the air |
| Wireless router | 3 plus radio and switch | IP routing plus bridging | Internet edge and local LAN |

Address type and boundary are twin tests. Either one usually identifies the device before product details matter.

### Evidence from a floor move
A retailer moves the checkout desk to a new room. The terminal associates with the nearby ceiling access point, and the access point reports a wired uplink. The terminal receives an address from the expected subnet, but cannot reach a printer in a different subnet. Staff suggest replacing the access point because the outage began after the move. Another explanation is a failed router because the printer is remote. Association and a valid lease show that the access layer and address service function for this client. A same-subnet test succeeds. The configured gateway does not answer, while other clients on the original floor still use that gateway successfully.

An AP normally bridges wireless client traffic onto the wired LAN. Its presence does not make it the device routing between checkout and printer VLANs. A switch can forward frames within a VLAN and may also provide inter-VLAN routing if it has the relevant interfaces and routes. A router forwards IP packets between networks and is the likely place to inspect the checkout VLAN gateway. A wireless router combines several roles, but that product label should not cause an administrator to assume every enterprise AP performs routing.

The technician compares the moved port VLAN with the old port, then checks the gateway interface and route state. The AP management address is reachable, and LLDP identifies the switch uplink. The port carrying the AP had been assigned to the guest VLAN during room preparation. The SSID still broadcasts, so association looked healthy, but client traffic entered the wrong broadcast domain. Restoring the documented access VLAN resolves the issue. Radio association, Ethernet bridging, IP assignment, and routing are separate operations. Verify each with evidence before replacing a device that may be doing its job correctly.

:::warning Common pitfalls
- Calling an access point a router because clients connect through it wirelessly.
- Expecting a layer 2 switch to route between VLANs without a layer 3 feature or gateway.
- Treating a hub as a small switch because the boxes look alike.
- Ignoring that a wireless router contains three devices in one enclosure.
- Answering with a brand or model when the stem asks for a device role.
:::

:::predict After a desk move, a laptop associates to the access point, receives the expected subnet address, reaches same-subnet hosts, but cannot reach its gateway; the AP uplink is assigned to the guest VLAN. Which device function and setting best explain the failure?
The switch port carrying the access point has the wrong VLAN assignment. The AP has established wireless association and bridged client traffic, while the client received addressing and reaches local peers. Correct the approved access VLAN on the AP uplink, then verify gateway reachability. Replacing the AP or changing routing would not address the demonstrated segmentation mismatch.
:::

:::exam-lens Exam focus
- Match device, layer, address type and boundary.
- Distinguish AP from wireless router clearly.
- Explain multilayer switching as layer 2 plus layer 3 in one platform.
- State what stops at each device: collisions, broadcasts or routes.
:::

## Summary

- Hubs repeat bits; switches forward frames by MAC.
- Routers forward packets by IP and stop broadcasts.
- Multilayer switches route between VLANs at speed.
- APs bridge wireless clients onto the wired LAN.
- Wireless routers add routing and NAT to an AP and switch.
