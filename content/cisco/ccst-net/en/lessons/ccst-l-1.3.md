---
id: ccst-l-1.3
exam: ccst-net
exam_version: "objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)"
objective_ids: [ccst-1.3]
lang: en
title: "LAN, WAN, MAN, CAN, PAN, and WLAN scope"
summary: "Distinguish LAN, WAN, MAN, CAN, PAN, and WLAN by geography and ownership and match common physical and logical topologies."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc894.txt
    title: "Transmission of IP Datagrams over Ethernet Networks (RFC 894)"
    checked: 2026-12-09
    expect: ["Standard for the Transmission of IP Datagrams over Ethernet Networks", "Ethernet"]
  - url: https://man7.org/linux/man-pages/man8/ip.8.html
    title: "ip(8) Linux manual page"
    checked: 2026-12-09
    expect: ["network devices", "routing"]
  - url: https://www.kernel.org/doc/html/latest/networking/index.html
    title: "Networking (Linux Kernel Documentation)"
    checked: 2026-12-09
    expect: ["Networking", "Ethernet"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A small retailer has a till, a back office PC, and a card terminal in one shop. It also has a second shop across town on the same provider network and a warehouse server that staff reach through a VPN. A new starter calls everything the network and asks why the card terminal works during an internet outage while the warehouse server does not. Scope explains the difference. Local traffic inside the shop stays on local equipment. Remote traffic crosses provider or VPN paths. The exam expects precise scope words: PAN at the desk, LAN inside a building, CAN across a campus, MAN across a city, WAN across wide areas, and WLAN for wireless local coverage.
:::

## What you need to know

### Scope words by geography and control

A personal area network, or PAN, covers a few metres around one person, typically Bluetooth links between a phone, headset, watch, and laptop. A local area network, or LAN, covers one building or one contiguous site under one administration. A campus area network, or CAN, joins several buildings in one organisation, such as a university campus with its own fibre between buildings. A metropolitan area network, or MAN, spans a city, often built by a provider as a service to several customers. A wide area network, or WAN, spans regions or countries and commonly uses provider circuits, the internet, or VPN tunnels over them.

Scope is about reach and administration, not about a single technology. A LAN can be wired, wireless, or both. A home LAN uses the same forwarding ideas as an office LAN. A WAN link may be leased fibre, broadband internet, cellular data, or a satellite path. Ownership matters for troubleshooting. Inside a LAN the organisation owns switches, cabling, and addressing. Across a WAN the provider owns parts of the path, so evidence must be gathered at handoff points and tickets must name the circuit or service.

WLAN means wireless LAN. It is a LAN whose access layer uses radio, usually IEEE 802.11 Wi-Fi. The word WLAN does not mean wide area, despite containing the letter W. A WLAN inside one shop is still a LAN. Cellular mobile data is a wireless WAN service from a carrier. Bluetooth PAN, Wi-Fi WLAN, wired Ethernet LAN, and provider WAN are four different scopes that can all appear on one laptop at the same time.

### Physical topology versus logical topology

Physical topology describes how devices and cables are actually laid out. Logical topology describes how frames flow. A star physical topology connects every device to a central switch, which is the normal office and home pattern. A bus topology historically used one shared cable with terminators. A ring passes data around a loop. A mesh connects many devices with multiple paths. Physical and logical topology can differ: devices wired in a star to a switch still share one broadcast domain, so logically early Ethernet behaved like a shared medium even though the cabling looked like a star.

Point to point links carry traffic between exactly two endpoints, such as two routers joined by a leased circuit or two buildings joined by a fibre pair. Multipoint designs share a medium among many stations. Modern switched Ethernet is multipoint at LAN scale with a switch arbitrating frames, while each access link is logically point to point between host and switch. Exam options often test that distinction with drawings. Count the cables for physical shape. Follow the frame path for logical behaviour.

Topology choice trades cost, resilience, and simplicity. Star cabling is cheap to extend and one bad drop rarely harms other drops. Ring and mesh designs add path redundancy at higher cost and complexity. Daisy chains of small switches are common under desks but create single points of failure where one unplugged switch isolates everything downstream. In a ticket, a diagram that shows daisy chained desk switches explains intermittent whole row outages better than any single host setting.

### Devices and boundaries at each scope

Inside a LAN, layer 2 switches forward frames by MAC address and layer 3 devices route between subnets. Access points bridge Wi-Fi clients onto the wired LAN. Inside a CAN, building switches connect through backbone links and routing decides between campus subnets. Inside a MAN or WAN, provider routers and customer edge routers meet at a demarcation point. The customer controls equipment on the near side. The provider controls the service beyond the handoff. Knowing the boundary tells a technician what can be checked locally and what must be escalated with circuit details.

Addressing follows scope. A LAN uses private address ranges handed out by local DHCP. Each site in a WAN needs a routing plan so its subnets are reachable and non overlapping. Two branches that both use 192.168.1.0/24 cannot route to each other by IP alone without NAT gymnastics. VPN designs therefore assign distinct subnets per site. Renumbering pain during mergers usually comes from overlapping private ranges chosen independently at each site.

Cloud services blur geography without removing scope. A laptop in a shop LAN reaches a cloud application across a WAN or internet path. From the user seat it feels local. From the network seat it crosses the default gateway, a firewall, NAT, and a provider path. Scope words keep troubleshooting honest: state which scope each test covered, such as PAN pairing, WLAN association, LAN switching, or WAN routing.

## How it works in practice

Draw the retailer path in text below. The till reaches the local card terminal on the shop LAN. The back office PC reaches the warehouse server across the internet VPN.

```
Shop LAN
Till 192.168.20.11
Card terminal 192.168.20.12
Back office PC 192.168.20.20 /24
Default gateway 192.168.20.1

Across the WAN
Warehouse server 10.30.0.25 inside the VPN
Remote subnet 10.30.0.0/24
Tunnel peer at provider edge
```

The till and card terminal share one broadcast domain, so local frames need no router. The warehouse server sits in a different subnet behind a router and tunnel, so the PC sends packets to its default gateway. If the card terminal fails while the shop LAN switch shows link lights, test the local drop and switch port. If only the warehouse server fails, test the gateway, tunnel, firewall rules, and provider path. Scope labels turn one vague network complaint into separate LAN and WAN checks with different owners.

| Scope | Usual reach | Typical media | Control |
| --- | --- | --- | --- |
| PAN | Metres around one person | Bluetooth radio | Personal devices |
| LAN | One building or site | Ethernet, Wi-Fi | Site owner |
| CAN | Several nearby buildings | Fibre backbone | One organisation |
| MAN | City area | Provider fibre service | Provider and customer |
| WAN | Region, country, globe | Leased circuits, internet, VPN | Provider and customer |

### Worked ticket review: name the network scope before tracing it

The card terminal's continued operation during an internet outage is consistent with a local path that does not require the remote warehouse connection. The desk devices and local equipment belong to the shop's LAN; wireless coverage, if used, is WLAN. The second shop across town may connect over a provider-managed metropolitan path, while the warehouse reached through a VPN is part of a wider-area logical connection. These words describe scope and do not by themselves prove the physical route. Draw the physical devices and links separately from the logical tunnel and provider network. Then note which service is local to the shop and which depends on the provider or VPN. If the terminal's authorization also succeeds during the outage, capture whether it used a local transaction mode or another path rather than assuming it did. A useful support explanation tells the caller which boundary failed and which boundary remains available. It avoids claiming that all devices are on one network just because the same organization owns them. Scope labels help select the right team and identify where a later test should begin.

:::predict The card terminal continues to work during an internet outage, but a warehouse server reached through VPN is unavailable; what distinction should the technician explain?
The terminal can use a local shop path, while warehouse access depends on a remote VPN or provider path. Identify the LAN and wider-area logical connection separately, and document physical topology apart from the VPN overlay before assigning the fault boundary.
:::

:::warning Common pitfalls
- Calling every wireless service a WLAN, including cellular WAN data.
- Listening for the word star and answering logical bus without checking switch behaviour.
- Using overlapping subnets at two sites and then blaming the VPN tunnel.
- Escalating to the provider for a fault on a local drop before the handoff point.
- Treating a cloud application as LAN local because the icon sits on the desktop.
:::

:::exam-lens Exam focus
- PAN is personal range, LAN is one site, CAN is a campus, MAN is a metro area, and WAN is wide area.
- WLAN is a wireless LAN, limited to local coverage.
- Physical topology counts cabling, logical topology follows frame flow.
- Star wired Ethernet through a switch is the common modern LAN pattern.
- Subnet plans must stay unique per site for WAN routing.
:::

## Summary

- Geography, ownership, and addressing plan define scope.
- One laptop can use PAN, WLAN, LAN, and WAN paths at the same time.
- Reachability to the gateway tests the LAN. Reachability beyond it tests routing and WAN services.
- Point to point links join two endpoints, while switched LANs share a broadcast domain.
