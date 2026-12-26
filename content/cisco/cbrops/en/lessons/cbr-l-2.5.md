---
id: cbr-l-2.5
exam: cbrops
exam_version: "v1.2 (200-201 CCNACBR)"
objective_ids: [cbr-2.5]
lang: en
title: "Network attacks: protocol-based, DoS, DDoS and man-in-the-middle"
summary: "How protocol-based attacks (ARP spoofing, DNS poisoning, TCP SYN floods, IP spoofing), denial of service, distributed denial of service and man-in-the-middle (adversary-in-the-middle) attacks work, what they look like in logs and traffic, and how they are mitigated."
origin: ai-draft
sources:
  - url: https://attack.mitre.org/techniques/T1498/
    title: "Network Denial of Service, technique T1498 (MITRE ATT&CK)"
    checked: 2026-11-25
    expect: ["denial of service"]
  - url: https://attack.mitre.org/techniques/T1557/
    title: "Adversary-in-the-Middle, technique T1557 (MITRE ATT&CK)"
    checked: 2026-11-25
    expect: ["adversary-in-the-middle"]
  - url: https://csrc.nist.gov/glossary/term/denial_of_service
    title: "Denial of service (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["denial"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
On a Friday afternoon, an online ticket seller is about to open sales for a popular concert. At 15:58, the website slows to a crawl. The network team sees the internet link saturated with UDP traffic from tens of thousands of addresses. While that is going on, a branch office reports that users get certificate warnings when they open the internal HR portal, and a help desk technician notices that the branch router's MAC address appears to have changed twice in an hour. The SOC must work out which of these are attacks, what kind, and what to do first.
:::

## What you need to know

### Protocol-based attacks

Many network protocols were designed for cooperative networks and trust what they receive. Protocol-based attacks abuse that trust.

- **ARP spoofing (ARP poisoning)**: ARP maps IP addresses to MAC addresses on a local segment and has no authentication. An attacker sends forged ARP replies claiming that the gateway's IP address belongs to the attacker's MAC. Hosts then send their traffic to the attacker, who can read or change it before forwarding it. Sign: one IP address mapped to a changing or duplicate MAC address.
- **DNS spoofing and cache poisoning**: forged DNS answers send users to an attacker-controlled address. Sign: DNS answers for well-known names that point to unexpected addresses.
- **IP spoofing**: forging the source IP address of packets, used in floods and reflection attacks so replies go to a victim, and to hide the attacker.
- **TCP SYN flood**: the attacker sends many SYN packets, often with spoofed sources, and never completes the handshake. The server keeps half-open connections until its table is full and cannot accept real clients. Sign: many SYN, few ACKs, many half-open connections.
- **DHCP starvation and rogue DHCP**: exhausting the address pool, or answering DHCP requests with a fake gateway or DNS server.
- **ICMP abuse**: floods, and redirects that change routing on hosts.

### Denial of service (DoS)

A **denial of service** attack prevents authorized access to resources or delays time-critical operations: it targets **availability**. Types:

- **Volumetric**: fill the network link with traffic (UDP floods, ICMP floods).
- **Protocol (state exhaustion)**: exhaust connection tables in servers, firewalls or load balancers (SYN floods).
- **Application layer**: send expensive but valid-looking requests (many searches, logins or large downloads) to exhaust the application or database, often at low volume.

### Distributed denial of service (DDoS)

A **DDoS** uses many sources at once, typically a botnet of compromised computers, routers, cameras and other IoT devices. **Reflection and amplification** attacks send small requests with the victim's spoofed source address to open services (such as DNS resolvers, NTP or memcached servers) that send much larger replies to the victim. The sheer number of sources makes blocking by IP address impractical.

### Man-in-the-middle (adversary-in-the-middle)

In a **man-in-the-middle (MitM)** attack, which MITRE ATT&CK calls **adversary-in-the-middle**, the attacker positions themselves between two parties to intercept, read or modify traffic. Methods include ARP spoofing on a LAN, rogue Wi-Fi access points (evil twins), DNS spoofing, malicious proxies, and phishing proxies that sit between a user and a real login page to steal session cookies even when MFA is used. Encryption with certificate validation defeats many MitM attacks; certificate warnings are a common sign that something is in the middle.

### Signs and mitigations

| Attack | What you see | Mitigation |
|---|---|---|
| ARP spoofing | Gateway IP with changing MAC, duplicate IP warnings | Dynamic ARP inspection, DHCP snooping, port security |
| DNS poisoning | Unexpected answers for known names | DNSSEC validation, trusted resolvers, encrypted DNS |
| SYN flood | High SYN rate, few completed handshakes | SYN cookies, rate limits, firewall or provider protection |
| Volumetric DDoS | Link saturated, many sources, UDP or reflection ports | Upstream scrubbing service, provider filtering |
| Application DDoS | Many costly HTTP requests, normal link usage | WAF rules, rate limiting, CAPTCHA, caching |
| MitM | Certificate warnings, changed MAC, unknown access points | TLS with validation, HSTS, 802.1X, wireless IDS |

## How it works in practice

The SOC handles the ticket seller's three issues in parallel.

```text
Issue 1: website slow, link saturated (15:58)
  Flow data at edge: 9.4 Gbps inbound on a 10 Gbps link
  Top sources: 38,000 unique IPs; source port 123 (NTP) and 11211 (memcached)
  Destination: web front end 198.51.100.10, UDP
  Classification: volumetric DDoS, reflection/amplification
  Action: activate upstream DDoS scrubbing with ISP; drop inbound UDP 123 and 11211 to web tier

Issue 2: certificate warnings at branch office, HR portal
  User browser: certificate issued by "Corp-Proxy-CA" (not the company's real CA)
  Issue 3: branch router MAC changes
  Switch log:
    15:12 ARP gateway 10.60.0.1 is-at 00:1b:54:aa:01:02 (router)
    15:13 ARP gateway 10.60.0.1 is-at 7c:2a:31:9f:44:10 (port Gi1/0/22)
    15:40 ARP gateway 10.60.0.1 is-at 7c:2a:31:9f:44:10
  Classification: ARP spoofing enabling man-in-the-middle with a fake certificate
  Action: shut port Gi1/0/22, locate device, enable dynamic ARP inspection on branch VLANs
```

### Linking issues 2 and 3

The forged ARP replies made branch PCs send gateway traffic to the device on port Gi1/0/22. That device tried to intercept HTTPS by presenting its own certificate, which is why users saw warnings. Because users were warned and the HR portal uses HSTS, most sessions failed rather than leaked. The SOC still resets passwords for users who clicked through the warning.

### After the DDoS

Once the scrubbing service filters the reflected traffic, the site recovers. The SOC reviews whether any application-layer requests are still hitting the site at unusual rates, because attackers sometimes combine a loud volumetric attack with a quieter application attack or with an intrusion attempt elsewhere.

:::warning Common pitfalls
- **Blocking source IPs in a DDoS.** Sources are many and often spoofed; mitigate upstream and by traffic pattern.
- **Missing application-layer DoS.** Low bandwidth can still exhaust an application.
- **Clicking through certificate warnings.** They are often the only visible sign of interception.
- **Ignoring layer 2.** ARP and DHCP attacks work inside the LAN, behind the perimeter firewall.
- **Treating every traffic spike as an attack.** A sale opening can look like a flood; compare with expected demand.
:::

:::predict AL-311 joins a valid contractor VPN session to a file read outside the approved share list, but the collectors differ by four minutes. What should the analyst establish before asserting that the session caused the read?
Normalize and compare the original event timestamps, verify collector delay and time zones, then inspect the file audit identity and process context. The valid VPN login alone does not prove causation. The out-of-scope share read remains a separate, supportable finding until the event chain is corroborated.
:::

:::exam-lens Exam focus
- Describe protocol-based attacks such as ARP spoofing, DNS poisoning, IP spoofing and SYN floods.
- Distinguish DoS from DDoS, and volumetric, protocol and application-layer attacks.
- Explain reflection and amplification.
- Describe man-in-the-middle attacks and their signs and defenses.
:::

### Evidence review and competing explanations

A regional operations center reviews alert AL-311 after a contractor account signs in from a new location. The SIEM correlation links a VPN login, a file server read event, and a proxy connection, but the timestamps differ by several minutes. Before treating the sequence as a single chain, the analyst checks time zone settings, clock synchronization status, and the original event times at each source. A delayed collector can make unrelated events appear adjacent. The identity team confirms that the account was active for a scheduled maintenance window, yet the file read was outside the approved share list. This evidence defeats the simple explanation that all activity was authorized because the login itself was expected. A second possibility is that the file event came from a service process acting under the contractor's delegated token. Process and audit records resolve that question by showing the interactive session and accessed share. Correlation is useful when it preserves links to the underlying records and exposes the time window used. It is weak when it hides source quality, clock drift, or the logic that joined events. The analyst records the query, source names, event identifiers, and uncertainty. The resulting ticket can be reproduced by another shift and updated when the identity owner supplies more evidence.

## Summary

- Protocol-based attacks abuse trusting protocols such as ARP, DNS and TCP.
- DoS attacks target availability; DDoS uses many sources, often botnets and reflection.
- SYN floods exhaust connection state; volumetric floods fill links; application attacks exhaust servers.
- Man-in-the-middle attacks intercept or alter traffic between two parties.
- Mitigate with layer 2 protections, upstream DDoS filtering, rate limits and validated encryption.
