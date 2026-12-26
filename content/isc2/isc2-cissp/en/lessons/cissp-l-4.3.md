---
id: cissp-l-4.3
exam: isc2-cissp
exam_version: "Exam outline effective 2024-04-15"
objective_ids: [cissp-4.3]
lang: en
title: "Implement secure communication channels"
summary: "Securing voice, video and collaboration, remote access with VPN, ZTNA and bastions, data communications with TLS and IPsec, third-party connectivity, and virtualized and cloud networks."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc4303.html
    title: "RFC 4303, IP Encapsulating Security Payload (IETF)"
    checked: 2026-12-12
    expect: ["inner IP header"]
  - url: https://www.rfc-editor.org/rfc/rfc4302.html
    title: "RFC 4302, IP Authentication Header (IETF)"
    checked: 2026-12-12
    expect: ["origin authentication"]
  - url: https://csrc.nist.gov/pubs/sp/800/52/r2/final
    title: "SP 800-52 Rev. 2, Guidelines for TLS Implementations (NIST)"
    checked: 2026-11-25
    expect: ["transport layer security"]
  - url: https://csrc.nist.gov/pubs/sp/800/77/r1/final
    title: "SP 800-77 Rev. 1, Guide to IPsec VPNs (NIST)"
    checked: 2026-11-25
    expect: ["ipsec"]
  - url: https://csrc.nist.gov/pubs/sp/800/46/r2/final
    title: "SP 800-46 Rev. 2, Enterprise Telework, Remote Access and BYOD Security (NIST)"
    checked: 2026-11-25
    expect: ["telework"]
  - url: https://csrc.nist.gov/pubs/sp/800/58/final
    title: "SP 800-58, Security Considerations for Voice Over IP Systems (NIST)"
    checked: 2026-11-25
    expect: ["voice over ip"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A logistics company reviews its communication channels after a near miss. A maintenance vendor reaches the warehouse conveyor controllers through a permanent site-to-site VPN that gives it access to the whole internal network. Remote staff use an old SSL VPN appliance with a known vulnerability. Board meetings run on a video service that nobody in security has reviewed, and the call center's VoIP traffic shares a flat network with user PCs. The CISO asks the security architect for one design document that covers each channel: who uses it, what it protects and which controls it needs.
:::

## What you need to know

### Channels are designed per use

There is no single "secure channel". Each use has its own users, data, risks and performance needs. The design questions are always the same: who connects, to what, with which data, from which devices, and how is the channel authenticated, encrypted, limited and monitored?

### Voice, video and collaboration

Voice over IP uses a **signaling** protocol, commonly SIP, to set up calls and a **media** protocol, RTP, to carry audio and video. NIST SP 800-58 discusses VoIP risks. Controls:

- encrypt signaling (SIP over TLS) and media (SRTP);
- place phones and voice servers in a separate voice VLAN with quality of service;
- harden call servers and gateways, and protect against **toll fraud**, where attackers use the system to place expensive calls;
- keep emergency calling working during outages.

Video conferencing and collaboration platforms need meeting controls (passcodes, waiting rooms, host controls), encryption appropriate to the content, end-to-end encryption for sensitive meetings where available, retention and recording settings, external sharing rules and a review of where data is stored.

### Remote access

| Method | What it gives | Main controls |
|---|---|---|
| IPsec remote access VPN | Network-level access from a client | MFA, device certificates, posture checks, split tunnel policy |
| TLS-based VPN | Network or application access through a browser or client | Patched appliance, MFA, posture checks |
| Zero trust network access (ZTNA) | Access to specific applications, not the network | Identity and device checks per request, least privilege |
| Remote desktop gateway | Remote desktop sessions through a gateway | MFA, no direct exposure of remote desktop to the internet |
| Bastion or jump host | Administrative access to sensitive systems | MFA, session recording, just-in-time access |

NIST SP 800-46 covers telework and remote access, including the risk of unmanaged personal devices. The trend is away from full network access and toward **per-application access** with continuous checks of identity and device health.

### Data communications

**TLS** protects data in transit for web, mail, APIs and many other protocols. NIST SP 800-52 Rev. 2 guides configuration: use TLS 1.2 at minimum, support TLS 1.3, use approved cipher suites with forward secrecy, and manage certificates carefully.

**IPsec**, described in NIST SP 800-77, protects IP traffic between hosts and networks:

| Element | Function |
|---|---|
| Authentication Header (AH) | Integrity and origin authentication; no confidentiality |
| Encapsulating Security Payload (ESP) | Can encrypt and authenticate traffic, depending on the selected algorithms |
| Transport mode | Protects the payload; used host to host |
| Tunnel mode | Encapsulates the whole packet; used gateway to gateway and for VPNs |
| IKE | Negotiates keys and security associations |

**SSH** secures administrative sessions and file transfer (SFTP). Secure file transfer services replace FTP and email attachments for bulk data exchange.

### Third-party connectivity

Vendors, partners and suppliers often need access. Controls:

- a contract and an interconnection security agreement that defines what is connected, who is responsible and how incidents are reported;
- access limited to the specific systems and ports needed, through a dedicated zone;
- strong authentication for each individual, not shared vendor accounts;
- time-limited access, enabled for the maintenance window and disabled afterward;
- logging, session recording for administrative access, and periodic review.

### Virtualized and cloud networks

Virtual switches, overlay networks such as VXLAN, software-defined networks and cloud virtual private clouds carry traffic that never touches a physical firewall. The same principles apply: segmentation with security groups and network policies, encryption for traffic between sites and clouds, flow logs for visibility, and change control for network configuration written as code.

## How it works in practice

### The channel design document

```text
Channel: vendor maintenance of conveyor controllers
  Before: permanent site-to-site VPN, full internal access
  After:  vendor engineers use ZTNA or a bastion in the OT-DMZ, individual
          accounts with MFA, access enabled per approved ticket for 8 hours,
          sessions recorded, only controller management ports allowed

Channel: staff remote access
  Before: old SSL VPN appliance with known vulnerability
  After:  appliance patched now; migrate to ZTNA for business apps within 6 months;
          device certificate + MFA; posture check for disk encryption and EDR

Channel: board video meetings
  After:  approved platform, SSO + MFA, waiting room, end-to-end encryption for
          board sessions, recording off by default, retention per legal policy

Channel: call center VoIP
  After:  voice VLAN with QoS, SIP over TLS and SRTP, call server hardened,
          alerts on unusual international call volume (toll fraud)
```

### Checking a TLS endpoint

The team scans its public endpoints and fixes any that offer TLS 1.0 or 1.1, weak ciphers or expiring certificates, and adds certificate expiry to monitoring. Internal services are checked too, because attackers who get inside often find old protocols on management interfaces and internal APIs that nobody scanned. Each finding gets an owner and a date in the remediation tracker, and the scan is repeated every quarter so that new services do not drift back to weak settings.

:::predict A vendor maintenance ticket requests access to one conveyor controller for a four-hour window, while the current VPN grants the vendor a route to office systems too. Which channel should the architect approve?
Approve a time-limited application path through a bastion or ZTNA gateway in the OT-DMZ. Name each vendor engineer, require MFA, allow only the controller management service, and record the administrative session. The ticket should identify the system owner, maintenance window, permitted task, and contact who can stop access. At the end of the window, the gateway should remove the grant automatically. A permanent broad VPN route is not justified by a single maintenance task. If the controller cannot support an application proxy, keep the VPN but place it in a dedicated zone and filter its destination and ports. Review the route and logs after the work. This design applies least privilege at the connection boundary and leaves evidence that access matched the approved work.
:::

:::warning Common pitfalls
- **Giving vendors permanent, network-wide VPN access.** Limit them to specific systems and time windows.
- **Assuming AH encrypts.** AH checks integrity and origin. For confidentiality, configure ESP with encryption.
- **Exposing remote desktop directly to the internet.** Use a gateway with MFA.
- **Leaving VPN appliances unpatched.** They face the internet and are common targets.
- **Ignoring collaboration settings.** Recording, retention and external sharing defaults leak data.
- **Forgetting virtual networks.** Traffic between virtual machines needs segmentation and logging too.
:::

:::exam-lens Exam focus
- Choose controls for VoIP, video and collaboration channels.
- Compare remote access methods: VPN, ZTNA, remote desktop gateways and bastions.
- Know IPsec components and modes and TLS configuration principles.
- Design least-privilege, time-limited, monitored third-party access.
- Apply segmentation and encryption to virtualized and cloud networks.
:::

## Summary

- Design each channel for its users, data and risks.
- Protect VoIP signaling with SIP over TLS and media with SRTP; segment voice traffic.
- Prefer per-application access (ZTNA) and bastions with MFA over full network VPNs.
- ESP with encryption protects confidentiality. AH does not encrypt. Tunnel mode encapsulates the entire original IP packet.
- Third parties get individual, least-privilege, time-limited, logged access.
- Virtual and cloud networks need the same segmentation and monitoring as physical ones.
