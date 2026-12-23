---
id: netp-l-4.2
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-4.2]
lang: en
title: "Network attacks and their impact"
summary: "The attacks a network administrator must recognize: DoS and DDoS, on-path attacks, ARP and DNS poisoning, VLAN hopping, MAC flooding, rogue DHCP and access points, evil twins, phishing and other social engineering, and malware."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/denial_of_service
    title: "Denial of service (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["denial"]
  - url: https://csrc.nist.gov/glossary/term/man_in_the_middle_attack
    title: "Man-in-the-middle attack (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["attack"]
  - url: https://csrc.nist.gov/glossary/term/spoofing
    title: "Spoofing (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["spoofing"]
  - url: https://csrc.nist.gov/glossary/term/social_engineering
    title: "Social engineering (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["social engineering"]
  - url: https://www.rfc-editor.org/rfc/rfc826
    title: "RFC 826, An Ethernet Address Resolution Protocol"
    checked: 2026-11-24
    expect: ["address resolution protocol"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Arp spoofing intercepts traffic on an unprotected guest floor
On the same Tuesday, three tickets reach the network team of a university. The library says students on Wi-Fi are seeing certificate warnings on the student portal. The finance office reports that the switch in their wing "went slow" and someone noticed traffic from finance PCs on a student's laptop. And the public website is unreachable because it is receiving several gigabits per second of junk traffic. Each ticket is a different attack. This lesson covers the network attacks you must recognize, what they do and what stops them.
:::

## Recognize DDoS, ARP/DNS poisoning, VLAN hopping, and phishing

### Availability attacks

- **Denial of service (DoS)**: one source overwhelms a service with traffic or requests, or exploits a flaw to crash it.
- **Distributed denial of service (DDoS)**: many sources (often a **botnet** of compromised devices) attack at once. Types include volumetric floods (UDP, ICMP), protocol attacks (SYN floods that exhaust connection tables) and application-layer floods (many HTTP requests). **Amplification and reflection** attacks send small spoofed requests to services such as open DNS resolvers or NTP servers, which send large replies to the victim.
- Defenses: provider or cloud DDoS protection and scrubbing, rate limiting, SYN cookies, and not running open resolvers or reflectors yourself.

### On-path (man-in-the-middle) attacks

The attacker places themselves between two parties to read or change traffic.

- **ARP spoofing or poisoning**: ARP has no authentication, so an attacker sends fake ARP replies claiming the gateway's IP address with the attacker's MAC address. Traffic then flows through the attacker. Defense: **dynamic ARP inspection** on switches, with DHCP snooping data.
- **DNS poisoning or spoofing**: the attacker places false records in a resolver's cache, or answers queries before the real server, sending users to fake sites. Defenses: DNSSEC validation, secure resolvers, encrypted DNS.
- **Rogue DHCP server**: hands out the attacker's address as the gateway or DNS server. Defense: **DHCP snooping**, which trusts DHCP offers only on uplink ports.
- **Evil twin**: a fake access point with the same SSID as a real one. Clients connect and their traffic passes through the attacker. Defenses: 802.1X with server certificate validation, wireless intrusion prevention, user training to respect certificate warnings.
- **Rogue access point**: an unauthorized AP plugged into the wired network, which creates an open back door. Defense: wireless scanning and 802.1X on switch ports.

### Switch attacks

- **MAC flooding**: the attacker sends frames with many fake source MACs to fill the MAC table. Some switches then flood all traffic like a hub, so the attacker sees other users' frames. Defense: **port security** limiting MACs per port.
- **VLAN hopping**: by **switch spoofing** (negotiating a trunk with a switch port that auto-negotiates trunking) or **double tagging** (abusing the native VLAN), the attacker sends traffic into VLANs they should not reach. Defenses: disable auto trunking on access ports, set access ports explicitly, use an unused native VLAN and tag it.

### Credential and social attacks

- **Phishing** (email), **smishing** (SMS), **vishing** (voice), **spear phishing** (targeted), **whaling** (executives).
- **Tailgating** and **piggybacking**: following someone through a secure door.
- **Shoulder surfing** and **dumpster diving**.
- **Password attacks**: brute force, dictionary, password spraying (one common password against many accounts), credential stuffing (reusing leaked passwords).

### Malware

Viruses, worms (self-spreading over the network), trojans, ransomware, spyware, rootkits and botnet agents. Worms and ransomware use the network to spread, which is why segmentation limits the damage.

### Attack to defense map

| Attack | Main network defense |
|---|---|
| DDoS | DDoS protection service, rate limiting, upstream filtering |
| ARP poisoning | Dynamic ARP inspection |
| Rogue DHCP | DHCP snooping |
| MAC flooding | Port security |
| VLAN hopping | Static access ports, no auto trunking, unused tagged native VLAN |
| Evil twin, rogue AP | 802.1X with certificate validation, wireless IPS |
| DNS poisoning | DNSSEC validation, secure resolvers |
| Phishing | Email filtering, MFA, training |

### Reading the evidence

Most attacks leave traces in the tools you already have: switch logs for port security violations and MAC moves, DHCP snooping and ARP inspection drop counters, wireless controller rogue AP reports, firewall and flow logs for floods, and DNS logs for unusual queries.

## Map each attack vector to its OSI layer and impact

The university team works the three tickets:

1. **Library certificate warnings**: a wireless scan finds a second AP broadcasting the student SSID at high power in the reading room, connected to a laptop. It is an **evil twin**. The team removes it, turns on rogue AP detection and containment in the wireless controller, and reminds students never to accept certificate warnings.
2. **Finance switch**: the switch logs show thousands of new MAC addresses on one port in a minute. This is **MAC flooding**, which made the switch flood finance traffic to all ports. The team configures port security and DHCP snooping with dynamic ARP inspection:

```
ip dhcp snooping
ip dhcp snooping vlan 10,20
ip arp inspection vlan 10,20
interface range GigabitEthernet1/0/1 - 46
 switchport mode access
 switchport port-security
 switchport port-security maximum 3
 switchport port-security violation restrict
interface GigabitEthernet1/0/48
 ip dhcp snooping trust
 ip arp inspection trust
```

3. **Website DDoS**: flow data shows UDP traffic from thousands of sources on port 123, an **NTP amplification** attack. The team activates the provider's DDoS scrubbing service and moves the site behind a CDN with DDoS protection.

Each incident is written up with the attack name, the evidence and the control added.

Combine DHCP snooping, Dynamic ARP Inspection, and port security on access switches while monitoring DNS query logs and edge flow data for volumetric anomalies.

:::predict Which switch feature mitigates ARP spoofing by validating IP-to-MAC bindings against DHCP snooping?
Dynamic ARP Inspection (DAI) drops forged ARP packets that do not match the trusted DHCP snooping binding table.
:::

:::warning Avoid leaving DHCP snooping disabled on user-facing access switches
- **Ignoring certificate warnings.** They are often the only visible sign of an on-path attack.
- **Access ports left in dynamic trunk mode.** It enables switch spoofing. Configure access mode explicitly.
- **No DHCP snooping.** Any device can become a DHCP server. Enable it and trust only uplinks.
- **Running open DNS resolvers or NTP servers.** They are used to amplify attacks on others. Restrict them.
- **Treating phishing as only a user problem.** Add filtering and MFA so one click does not compromise the network.
- **Flat networks.** Worms and ransomware spread everywhere. Segment.
:::

:::exam-lens Identify attack signatures, layer targets, and first mitigations
- Identify DoS, DDoS, amplification and reflection attacks and their defenses.
- Recognize on-path attacks: ARP poisoning, DNS poisoning, rogue DHCP, evil twin, rogue AP.
- Explain MAC flooding and VLAN hopping and the switch features that stop them.
- Identify social engineering and password attacks, and the impact of malware on networks.

Key takeaways:

- DDoS attacks exhaust bandwidth, connection tables or applications; use upstream protection.
- On-path attacks abuse ARP, DNS, DHCP and Wi-Fi trust; switch and wireless features block them.
- MAC flooding and VLAN hopping target switches; port security and strict port modes stop them.
- Social engineering and password attacks target people; MFA and training reduce the risk.
- Segmentation limits how far malware can spread.
:::
