---
id: cissp-l-4.2
exam: isc2-cissp
exam_version: "Exam outline effective 2024-04-15"
objective_ids: [cissp-4.2]
lang: en
title: "Secure network components"
summary: "Operating network hardware securely, choosing and protecting transmission media, network access control with 802.1X and posture, endpoint security, and the role and placement of network security devices."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/network_access_control
    title: "Network access control (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["network access control"]
  - url: https://csrc.nist.gov/pubs/sp/800/41/r1/final
    title: "SP 800-41 Rev. 1, Guidelines on Firewalls and Firewall Policy (NIST)"
    checked: 2026-11-25
    expect: ["firewall"]
  - url: https://csrc.nist.gov/pubs/sp/800/94/final
    title: "SP 800-94, Guide to Intrusion Detection and Prevention Systems (NIST)"
    checked: 2026-11-25
    expect: ["intrusion detection"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A visitor waiting for a meeting plugs a laptop into a network port in the conference room. The laptop gets an address on the finance VLAN at once and can browse the accounting file share. Nobody notices until a penetration tester, hired for the annual test, does the same thing on purpose and puts it in the report as a high finding. The report also notes that core switches are managed over Telnet from user PCs, one firewall has had no firmware update in four years, and the copper cabling between two buildings runs through a shared public duct. The network manager must address all of it in the next quarter. This lesson covers the components involved and how to secure each one.
:::

## What you need to know

### Operating hardware securely

Network devices are systems in their own right and need the same care as servers.

- **Redundant power**: dual power supplies on different circuits, UPS protection, and generator backup for core devices.
- **Warranty and support**: support contracts with replacement times that match the business need, and spare parts for critical links.
- **Firmware and software updates**: track vendor advisories and patch on a schedule, with emergency updates for critical flaws.
- **Secure management**: manage devices over a separate **out-of-band** or dedicated management network, with SSH and SNMPv3, centralized authentication (AAA with RADIUS or TACACS+), named accounts and command logging.
- **Configuration management**: baseline configurations, backups, and change control.

### Transmission media

| Medium | Main risks | Protections |
|---|---|---|
| Copper twisted pair | Electromagnetic emanations, tapping, crosstalk, interference | Shielded cable, protected conduits, short runs |
| Coaxial | Tapping, interference | Physical protection |
| Fiber optic | Hard to tap without detection; damage by bending or cutting | Protected routes, diverse paths |
| Wireless | Broadcast signal; anyone in range can receive it | Strong encryption, authentication, signal planning |

Fiber is immune to electromagnetic interference and much harder to tap, which makes it the usual choice between buildings and for long or sensitive runs. All cabling needs physical protection: locked patch rooms, protected ducts, and labels that help staff without helping attackers.

### Network access control

**Network access control (NAC)** decides whether a device may join the network and where it lands. It typically combines:

- **Authentication** with IEEE 802.1X: the switch or access point (authenticator) passes the device's credentials, often certificates, to a RADIUS server (authentication server).
- **Posture assessment**: the device's health is checked, such as patch level, disk encryption, running EDR and firewall status.
- **Enforcement**: compliant devices get their normal VLAN or policy; unknown devices go to a guest network; non-compliant devices go to a remediation network until fixed.

NAC can act **pre-admission**, before the device gets access, and **post-admission**, watching behavior after it joins. Devices that cannot do 802.1X, such as printers or cameras, can be allowed by MAC address with profiling, placed in a restricted segment, because MAC addresses are easy to spoof.

### Endpoint security

Endpoints are where users work and where most attacks start. Network security depends on them being hardened: secure configuration baselines, EDR, host firewalls, full-disk encryption, patching, application control and limited local admin rights. NAC posture checks tie endpoint health to network access.

### Network security devices

| Device | What it does | Typical placement |
|---|---|---|
| Packet-filtering firewall | Allows or denies by addresses, ports, protocol | Routers, simple boundaries |
| Stateful firewall | Tracks connections; allows return traffic | Perimeter and between zones |
| Application proxy | Terminates and inspects application sessions | Controlled outbound access |
| Next-generation firewall | Adds application awareness, user identity, IPS | Perimeter and internal segmentation |
| Web application firewall | Inspects HTTP for attacks such as injection | In front of web applications |
| IDS | Detects and alerts | On span ports or taps |
| IPS | Detects and blocks inline | Inline at boundaries |
| Proxy and secure web gateway | Filters web traffic, enforces policy | Between users and internet |
| Email security gateway | Filters spam, phishing and malware | In front of mail servers |
| Load balancer | Spreads load, can terminate TLS | In front of server pools |
| VPN concentrator | Terminates remote access and site tunnels | Perimeter |

NIST SP 800-41 covers firewall types and policy, and NIST SP 800-94 covers intrusion detection and prevention. Placement follows the zone model: devices sit where traffic crosses trust boundaries, such as internet to DMZ, DMZ to internal, and between internal zones.

## How it works in practice

### The quarterly remediation plan

```text
Finding                                    Fix
Visitor gets finance VLAN from any port    802.1X on all access ports; unknown devices
                                           -> guest VLAN; non-compliant -> remediation VLAN;
                                           printers and cameras -> profiled IoT VLAN
Telnet management from user PCs            Disable Telnet; SSH only from management
                                           network; TACACS+ with named accounts and
                                           command logging
Firewall firmware four years old           Vendor support renewed; upgrade in change
                                           window; quarterly advisory review
Copper between buildings in public duct    Replace with fiber on a protected route;
                                           second diverse path for resilience
```

### Rolling out 802.1X safely

The team starts in **monitor mode**: ports authenticate but still allow access, while logs show which devices would fail. After two weeks, they fix certificates and profile the devices that cannot authenticate, then switch building by building to enforcement. A fallback guest VLAN avoids locking out real users during the change.

:::predict Evidence: any conference-room port assigns a visitor laptop to finance, management uses Telnet from user PCs, and the interbuilding copper route is exposed in a shared duct. What should the network manager do first?
First stop visitor ports from placing unknown devices on finance: move them to restricted access and roll out 802.1X with a monitored remediation path. Then restrict management to a protected network and disable Telnet. Plan protected fiber for the exposed interbuilding route. Verify each boundary change and keep a rollback path for legitimate devices.
:::

### Evidence for component controls

Close each remediation item with evidence from the component and the boundary it protects. A switch configuration export can show that 802.1X is enabled, but a test device should also demonstrate the expected guest or remediation placement. A management network diagram should be paired with a test that a user workstation cannot reach administrative services. Firmware records should identify the device model, approved version, change window, and post-change health check. For transmission routes, retain the survey or installation record showing the protected path and any diversity claim. These checks turn configuration intent into observable behavior. Schedule periodic review because port profiles, firewall rules, and hardware support status can drift after the initial project closes.



:::warning Common pitfalls
- **Trusting the port because it is inside the building.** Physical access is not authentication; use NAC.
- **Relying on MAC addresses alone.** They are easy to spoof; combine with profiling and restricted segments.
- **Managing devices from the user network.** Management traffic needs its own protected path.
- **Letting device firmware age.** Network devices are frequent targets of published exploits.
- **Choosing copper for long or exposed runs.** Fiber resists tapping and interference.
- **Placing an IDS where it cannot see the traffic.** Plan taps and span ports at the right boundaries.
:::

:::exam-lens Exam focus
- Explain how NAC uses 802.1X authentication and posture checks to place devices.
- Compare transmission media and their security properties.
- Describe secure operation of network hardware: power, support, updates, management.
- Match firewall types, IDS, IPS, WAF and proxies to their purpose and placement.
:::

## Summary

- Network devices need redundancy, support, patching and secure out-of-band management.
- Fiber resists tapping and interference; copper and wireless need extra protection.
- NAC combines 802.1X authentication with posture checks and places devices by result.
- Endpoints are part of network security; NAC ties their health to access.
- Firewalls, IDS, IPS, WAF, proxies and gateways sit at trust boundaries.
- Roll out 802.1X in monitor mode first, then enforce.
