---
id: cbr-l-2.3
exam: cbrops
exam_version: "v1.2 (200-201 CCNACBR)"
objective_ids: [cbr-2.3]
lang: en
title: "How ACLs, NAT, tunneling, TOR, encryption and P2P affect visibility"
summary: "How access control lists, NAT and PAT, tunneling, TOR, encryption, peer-to-peer traffic, encapsulation and load balancing each reduce or change what security monitoring can see, and how analysts compensate."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/network_address_translation
    title: "Network address translation (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["network address translation"]
  - url: https://attack.mitre.org/techniques/T1090/
    title: "Proxy, technique T1090 (MITRE ATT&CK)"
    checked: 2026-11-25
    expect: ["proxy"]
  - url: https://attack.mitre.org/techniques/T1572/
    title: "Protocol Tunneling, technique T1572 (MITRE ATT&CK)"
    checked: 2026-11-25
    expect: ["protocol tunneling"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A university's network sensor raised fewer alerts this year than last year, and the security committee asks whether that is good news. The SOC lead suspects not. Over the year, the campus moved most web traffic to HTTPS, added carrier-grade NAT for student Wi-Fi, allowed a research group to run peer-to-peer data sharing, and saw students using TOR and personal VPNs to bypass content filters. The SOC lead must explain to the committee how each of these changes affects what the SOC can see, and what it would take to restore visibility.
:::

## What you need to know

### Access control lists (ACLs)

**ACLs** on routers, switches and firewalls permit or deny traffic by address, port and protocol. They affect visibility in two ways. Traffic denied by an ACL never reaches sensors further along the path, so those sensors do not see the attempt, although the ACL device can log denies. And an ACL with logging disabled drops traffic silently, so scans and blocked attacks leave no trace. Enable logging on deny rules that matter, and expect sensors behind an ACL to see only permitted traffic.

### NAT and PAT

**Network address translation** maps private internal addresses to public addresses. With **PAT**, many internal hosts share one public address and are separated by source port. Effects:

- External logs and threat intelligence reports show only the public address.
- Sensors outside the NAT device cannot tell which internal host made a connection.
- Sensors inside see internal addresses but not the public mapping.

Analysts need NAT translation logs (inside and outside address and port, with time) to tie the two views together.

### Tunneling and encapsulation

**Tunneling** wraps one protocol inside another: VPNs (IPsec, TLS VPNs), GRE, and also covert tunnels such as data hidden in DNS queries or ICMP payloads. MITRE ATT&CK lists protocol tunneling as a command and control technique. Sensors see only the outer protocol: a DNS query, an ICMP echo, an encrypted VPN session. **Encapsulation** in data center and cloud networks (for example VXLAN overlays) also adds outer headers that tools must understand to see the inner traffic.

### TOR

**TOR** (The Onion Router) routes traffic through several volunteer relays, encrypting it in layers. The network sees a connection to a TOR entry node, but not the final destination; the destination sees a TOR exit node, not the real source. Inside the organization, TOR use hides where a user or malware is connecting. Inbound, attacks from TOR exits hide the attacker's location. Lists of known TOR nodes help detect its use.

### Encryption

**Encryption** (TLS, SSH, VPNs, encrypted DNS) protects confidentiality, which is good, but hides payloads from network inspection. IDS signatures that need payload content stop working; web filters see only the server name; file inspection cannot see downloaded files. What remains visible: IP addresses, ports, timing, sizes, certificate details, the server name indication (SNI) in many TLS handshakes, and TLS client fingerprints. Options to compensate: TLS inspection on proxies or NGFWs where policy and law allow, endpoint telemetry, and metadata analysis.

### Peer-to-peer (P2P)

**P2P** applications connect hosts directly to many other peers, often on dynamic ports and with encryption. They generate many connections to many addresses, which makes it hard to separate normal P2P from scanning or botnet traffic, and they can bypass central servers that would normally log transfers. P2P can also carry malware and leak data.

### Load balancing

**Load balancers** distribute connections across servers. A server behind one often logs the load balancer's address instead of the client's, unless the original address is passed in a header such as X-Forwarded-For or via proxy protocol. Traffic for one session can also be spread across servers, splitting the evidence.

#### Evidence review and competing explanations

During change CHG-882, the campus team compares three views of the same transfer. The inside sensor records 10.44.8.23, the edge firewall records a shared public address and source port, and the application server sees a load balancer address. None is automatically wrong. NAT translation logs map the internal tuple to the public tuple for the relevant minute; the load balancer request log maps its client header to the original workstation. This resolves the apparent disagreement without treating an address as a person. The service desk also reports that encrypted sessions increased after a browser update. Encryption explains why payload signatures fell, but it does not explain the separate loss of host attribution caused by missing translation records. A research system generated many peer connections during the same window. That can be normal distribution work or a source of unauthorized transfers, so compare its approved inventory, connection pattern, and owner confirmation rather than labeling all P2P traffic malicious. For tunneled traffic, record what the sensor can actually see: outer protocol, endpoints, timing, and volume. Do not infer the hidden inner destination from an encrypted wrapper. Restore useful visibility through logging at the translation and termination points and retain timestamps in a consistent time zone.

## Summary of effects

| Technology | What it hides or changes | How to compensate |
|---|---|---|
| ACL | Denied traffic never reaches later sensors | Log denies on the ACL device |
| NAT / PAT | Internal host identity outside the NAT | Keep NAT translation logs |
| Tunneling / encapsulation | Inner protocol and content | Decode overlays; watch DNS and ICMP volumes |
| TOR | Real destination or source | Detect TOR node connections; block by policy |
| Encryption | Payload and full URLs | TLS inspection where allowed, endpoint data, metadata |
| P2P | Central logging, clear patterns | Application identification, policy controls |
| Load balancing | Client address at the server | Pass and log client address headers |

## How it works in practice

The SOC lead prepares a visibility review for the security committee.

```text
Visibility review: campus network (SEC-COMM-2026-11)

Change this year                 Visibility effect                         Action proposed
HTTPS for 94% of web traffic     IDS payload signatures match far less     TLS metadata on sensors; EDR on staff PCs
Carrier-grade NAT for Wi-Fi      External reports map to 1 of 9 public IPs NAT logs kept 180 days, indexed in SIEM
Research P2P sharing             Thousands of peer connections per day     Separate VLAN, app identification, flow baseline
TOR and personal VPN use         Destinations hidden                       Detect TOR node and VPN endpoints; policy reminder
Web servers behind new LB        Server logs show LB address only          Enable X-Forwarded-For logging
Edge ACL changes                 Denied scans not logged                   Log deny on edge ACLs, send to SIEM

Conclusion: fewer alerts reflect less visibility, not less attack activity.
```

### A worked example: DNS tunneling under encryption

With web payloads hidden, the team looks at DNS metadata instead:

```text
Host 10.80.14.22, last 1 hour
  queries to *.cdn-sync[.]example: 4,812
  average query name length: 61 characters (campus average: 18)
  unique subdomains: 4,790 (random-looking strings)
```

Thousands of long, unique subdomains to one domain is typical of DNS tunneling. Encryption hid the web traffic, but the tunnel's own behavior gave it away. The host is isolated for investigation.

```oca-lab
{
  "id": "cbrops-2-3-map-visibility",
  "type": "branch",
  "title": "Map the campus visibility gap",
  "prompt": "A campus review finds a shared NAT address, encrypted research traffic, and a load balancer between clients and servers. Choose a safe way to restore attribution.",
  "start": "mapping",
  "nodes": {
    "mapping": {
      "prompt": "Which record best maps an external connection to its internal client?",
      "choices": [
        {
          "label": "Correlate the time-bounded NAT address and port translation record with the inside flow record.",
          "verdict": "best",
          "outcome": "The translation record ties the public connection to a time and port.",
          "explain": "The tuple and timestamp map the translated connection to the internal host while preserving the address seen at the edge.",
          "next": "retention"
        },
        {
          "label": "Assign the public address to the first workstation that reports slow access.",
          "verdict": "avoid",
          "outcome": "A shared address is incorrectly assigned to a single workstation.",
          "explain": "A shared translated address represents multiple clients. User reports do not replace the required time and port mapping."
        }
      ]
    },
    "retention": {
      "prompt": "After identifying the client host, what should the team add for future encrypted sessions?",
      "choices": [
        {
          "label": "Keep synchronized NAT and proxy or VPN termination logs, and document their retention and access controls.",
          "verdict": "best",
          "outcome": "Later reviews can correlate the same session across network boundaries.",
          "explain": "These records preserve client attribution at the points where identity is translated or traffic terminates, without claiming payload visibility."
        },
        {
          "label": "Enable broad TLS interception on every network segment immediately.",
          "verdict": "avoid",
          "outcome": "Unnecessary interception expands access to private traffic.",
          "explain": "Inspection can create privacy, policy, and operational issues and is not required to restore basic connection attribution. Use approved controls and scope."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Reading fewer alerts as less risk.** Lost visibility also lowers alert counts.
- **Forgetting NAT when using external reports.** A public IP may represent thousands of hosts.
- **Assuming encrypted means invisible.** Metadata, DNS and endpoint data still reveal a lot.
- **Missing denied traffic.** ACLs without logging hide scans and attack attempts.
- **Ignoring load balancer headers.** Without them, web logs lose the client's real address.
:::

:::predict At 14:06, an edge record shows public address 198.51.100.40, while the inside sensor shows 10.44.8.23 and the application log shows the load balancer. Translation and proxy logs align the times. Which identity should the incident record attribute as the originating host?
Attribute the observed client host 10.44.8.23, citing the NAT and load balancer mappings and their timestamps. Keep the public address as the externally observed translated address. The records support a host attribution, not a named-user attribution; confirm the logged-on user separately.
:::

:::exam-lens Exam focus
- Describe how ACLs, NAT and PAT, tunneling, TOR, encryption, P2P, encapsulation and load balancing affect data visibility.
- Identify what remains visible in each case.
- Suggest ways to restore visibility, such as NAT logs, TLS inspection, metadata analysis and endpoint telemetry.
:::

## Summary

- ACLs stop traffic before sensors see it; log the denies.
- NAT hides internal hosts from external views; NAT logs link them.
- Tunnels, encapsulation and TOR hide inner traffic, destinations or sources.
- Encryption hides payloads, but metadata and endpoints still tell a story.
- P2P and load balancing complicate attribution of connections to hosts and clients.
