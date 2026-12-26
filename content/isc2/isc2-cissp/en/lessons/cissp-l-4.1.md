---
id: cissp-l-4.1
exam: isc2-cissp
exam_version: "Exam outline effective 2024-04-15"
objective_ids: [cissp-4.1]
lang: en
title: "Secure design principles in network architectures"
summary: "OSI and TCP/IP models, IPv4 and IPv6, secure protocols, segmentation and micro-segmentation, SDN and SD-WAN, wireless and cellular, CDNs and converged protocols, applied to a real redesign."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/215/final
    title: "SP 800-215, Guide to a Secure Enterprise Network Landscape (NIST)"
    checked: 2026-11-25
    expect: ["enterprise network"]
  - url: https://csrc.nist.gov/glossary/term/software_defined_networking
    title: "Software-defined networking (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["software"]
  - url: https://csrc.nist.gov/pubs/sp/800/153/final
    title: "SP 800-153, Guidelines for Securing Wireless Local Area Networks (NIST)"
    checked: 2026-11-25
    expect: ["wireless"]
  - url: https://datatracker.ietf.org/doc/html/rfc8200
    title: "RFC 8200, Internet Protocol, Version 6 (IPv6) Specification (IETF)"
    checked: 2026-11-25
    expect: ["ipv6"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A manufacturer runs one flat network. Office PCs, IP cameras, building controls, factory PLCs and the ERP database all share one VLAN and one address range. A contractor connects an infected laptop in a meeting room, and within an hour a worm has spread to every Windows host, including the HMI stations on the production line. The plant stops for two days. The board approves a network redesign with one instruction: "Make sure one infected device can never again reach everything." The security architect must design an architecture that separates traffic by trust and purpose, uses secure protocols and accounts for wireless, cloud and remote sites.
:::

## What you need to know

### Network models

The **OSI model** has seven layers: physical, data link, network, transport, session, presentation and application. The **TCP/IP model** has four: link, internet, transport and application. Security staff use the models to place protocols, attacks and controls:

| Layer (OSI) | Examples | Typical attacks | Typical controls |
|---|---|---|---|
| 1 Physical | Cables, radio | Tapping, jamming | Physical protection, fiber |
| 2 Data link | Ethernet, Wi-Fi, ARP | ARP spoofing, MAC flooding | Port security, 802.1X, dynamic ARP inspection |
| 3 Network | IP, ICMP, routing | IP spoofing, route hijack | Filtering, uRPF, IPsec |
| 4 Transport | TCP, UDP | SYN flood, port scans | Stateful firewalls, SYN cookies |
| 5 to 7 | TLS, HTTP, DNS, SQL | Injection, session hijack | WAF, secure coding, TLS |

### IPv4 and IPv6

IPv4 uses 32-bit addresses, with private ranges (10.0.0.0/8, 172.16.0.0/12, 192.168.0.0/16) and NAT. IPv6 uses 128-bit addresses (RFC 8200), has a vast address space, replaces ARP with Neighbor Discovery and was designed with IPsec support. Security risks with IPv6 are mostly operational: hosts with IPv6 enabled by default that nobody monitors, transition tunnels that carry IPv6 inside IPv4 past filters, and rogue router advertisements. The rule is simple: manage IPv6 deliberately, or disable it where it is not used, but never ignore it.

### Secure protocols

Replace clear-text protocols with protected ones: Telnet with SSH, FTP with SFTP or FTPS, HTTP with HTTPS, SNMPv1 and v2c with SNMPv3, LDAP with LDAPS or LDAP with StartTLS, and plain DNS with DNSSEC for integrity, plus encrypted DNS transports where policy allows. **IPsec** protects traffic at the network layer, and **TLS** at the transport and application layers.

### Segmentation

Segmentation limits how far an attacker or worm can move.

| Technique | How | Strength | Typical use |
|---|---|---|---|
| Physical segmentation | Separate switches and cables | Strong; costly | High-security or OT networks |
| Logical segmentation | VLANs, VRFs, subnets with firewalls between them | Flexible; depends on correct filtering | Enterprise zones |
| Micro-segmentation | Policy per workload, often in host or hypervisor software | Fine-grained; limits east-west movement | Data centers, cloud |
| Air gap | No network connection at all | Strongest; operational burden | Very critical systems |

A **zone** model groups systems by trust and function, such as user, server, management, guest, IoT and OT. Traffic between zones passes through enforcement points with explicit rules. Zero trust ideas push this further: no implicit trust because of network location.

### Converged protocols

Many services that used separate networks now run over IP: storage (iSCSI, FCoE), voice and video (VoIP), building controls and industrial protocols. Convergence saves money but puts critical traffic next to ordinary traffic. Give converged traffic its own segments, quality of service, and monitoring that understands those protocols.

### Software-defined networking and SD-WAN

**SDN** separates the control plane from the data plane. A central controller decides how traffic flows and programs the switches through APIs. Benefits are central policy and fast change. The main risk is concentration: whoever controls the controller controls the network. Protect it with strong authentication, a separate management network, API security and change control.

**SD-WAN** steers traffic across several WAN links, such as broadband, MPLS and LTE, under central policy. It is often combined with cloud-delivered security in a **SASE** model. Cloud **virtual private clouds** apply the same segmentation ideas with subnets, route tables and security groups.

### Wireless, cellular and content delivery

Wi-Fi should use WPA3 or at least WPA2 with enterprise authentication (802.1X with EAP), separate SSIDs and segments for guests and IoT, and monitoring for rogue access points, as described in NIST SP 800-153. Other wireless technologies, such as Bluetooth, Zigbee, satellite links and private 4G or 5G networks, each need their own risk review. **Content distribution networks** cache content close to users and absorb large DDoS attacks before they reach the origin.

## How it works in practice

### The manufacturer's redesign

```text
Zone            Contents                         Allowed to reach
USER            office PCs, printers             SERVER (app ports), INTERNET via proxy
SERVER          ERP, file, mail servers          DB on database ports only
DB              ERP database                     nothing outbound except backups
MGMT            jump hosts, monitoring           all zones on management ports
OT              PLCs, HMIs, historian            OT-DMZ only
OT-DMZ          historian replica, patch relay   SERVER (reports), OT (patches, by schedule)
IOT             cameras, building controls       their controller only
GUEST           visitor Wi-Fi                    INTERNET only
```

Each zone is a VLAN and subnet. A firewall enforces the rules between zones, with default deny. The OT zone never talks directly to the office network. Server workloads in the data center get micro-segmentation so that one compromised server cannot scan its neighbors.

### Results to check

- A test laptop in the USER zone cannot reach any OT address.
- Management protocols (SSH, SNMPv3) work only from the MGMT zone.
- IPv6 is either fully managed with the same rules or disabled on segments that do not use it.

:::predict Evidence: a contractor laptop entered a shared VLAN, and factory HMIs were reachable from that network. What design change best limits a repeat?
Place contractor devices in a restricted segment and remove routes from that segment to factory HMIs. Enforce only documented flows through a controlled OT boundary, then apply and test equivalent IPv6 policy or disable IPv6 where unused. Verify reachability from contractor, user, management, and wireless zones; a VLAN label alone does not prove isolation. Have the factory owner confirm that the approved maintenance path still works while the contractor network remains isolated from production equipment.
:::
```oca-lab
{
  "id": "cissp-4-1-network-zones-v1",
  "type": "branch",
  "title": "Review a network boundary",
  "start": "contractor",
  "nodes": {
    "contractor": {
      "prompt": "A contractor laptop needs internet access for a meeting, while the plant HMI network must remain protected. Where should it connect?",
      "choices": [
        {
          "label": "Connect it to the shared office and plant VLAN for convenience.",
          "verdict": "avoid",
          "outcome": "The laptop receives unnecessary reachability to critical systems.",
          "explain": "A shared segment removes the boundary the redesign needs."
        },
        {
          "label": "Place it in a restricted guest segment with internet-only access.",
          "verdict": "best",
          "outcome": "The laptop can work online without a route to plant systems.",
          "explain": "Access follows the device's limited trust and business need.",
          "next": "ipv6"
        }
      ]
    },
    "ipv6": {
      "prompt": "The IPv4 firewall blocks user traffic to OT, but IPv6 is enabled and has no reviewed rules. What should the team do?",
      "choices": [
        {
          "label": "Apply equivalent IPv6 policy and test it, or disable IPv6 where it is not used.",
          "verdict": "best",
          "outcome": "The boundary has an explicit, verifiable policy for enabled traffic.",
          "explain": "Managed coverage closes the gap without relying on assumptions."
        },
        {
          "label": "Assume the IPv4 rules also cover IPv6 automatically.",
          "verdict": "avoid",
          "outcome": "The team leaves an unverified path outside its policy review.",
          "explain": "Address families need deliberate, tested control coverage."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Segmenting without filtering.** VLANs alone do not stop traffic if routing between them is open.
- **Ignoring east-west traffic.** Most worm spread is inside the network; micro-segmentation addresses it.
- **Leaving IPv6 unmanaged.** Default-enabled IPv6 and tunnels can bypass IPv4 controls.
- **Putting the SDN controller on a user network.** It is a high-value target and needs its own protected zone.
- **Mixing IoT and OT with office systems.** Weak devices become entry points; isolate them.
- **Keeping clear-text management protocols.** Telnet and SNMPv1 expose credentials.
:::

:::exam-lens Exam focus
- Map protocols, attacks and controls to OSI and TCP/IP layers.
- Explain IPv6 security considerations.
- Choose secure replacements for clear-text protocols.
- Compare physical, logical and micro-segmentation and air gaps.
- Describe SDN, SD-WAN, wireless and CDN security considerations.
:::

## Summary

- The OSI and TCP/IP models help place attacks and controls.
- IPv6 must be managed deliberately; unmonitored IPv6 bypasses controls.
- Use SSH, SFTP, HTTPS, SNMPv3, LDAPS, IPsec, TLS and DNSSEC instead of clear-text protocols.
- Segment by trust and function; micro-segmentation stops east-west spread.
- Protect SDN controllers and isolate converged, IoT and OT traffic.
- Secure Wi-Fi with WPA3 or enterprise WPA2 and use CDNs to absorb DDoS.
