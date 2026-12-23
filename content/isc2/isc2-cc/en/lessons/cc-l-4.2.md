---
id: cc-l-4.2
exam: isc2-cc
exam_version: "exam outline effective 2026-09-01"
objective_ids: [cc-4.2]
lang: en
title: "Network security architecture: segmentation, DMZ, VLANs, zero trust and secure remote access"
summary: "How to design networks that limit damage: segmentation with subnets and VLANs, a DMZ for public services, micro-segmentation, network access control, zero trust principles and secure remote access, plus where IoT and OT devices belong."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/demilitarized_zone
    title: "Demilitarized zone (NIST CSRC glossary)"
    checked: 2026-12-23
    expect: ["demilitarized zone"]
  - url: https://csrc.nist.gov/pubs/sp/800/207/final
    title: "SP 800-207, Zero Trust Architecture (NIST)"
    checked: 2026-12-23
    expect: ["zero trust"]
  - url: https://csrc.nist.gov/pubs/sp/800/41/r1/final
    title: "SP 800-41 Rev. 1, Guidelines on Firewalls and Firewall Policy (NIST)"
    checked: 2026-12-23
    expect: ["firewall"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Flat office network lets malware reach the finance VLAN
A university runs one large flat network. Student laptops, staff PCs, lab instruments, building cameras, the payroll server and the public website all share the same address range. When a student's laptop is infected with a worm, it reaches the payroll server and two lab instruments within an hour. The incident review says the network design made a small infection a big one. The network security architect is asked to redesign the network so that one compromised device cannot reach everything.
:::

## Design segmentation, DMZs, VLANs, zero trust, and remote access

### Why architecture matters

A **flat network** lets any device talk to any other. If one device is compromised, the attacker can move freely, which is called **lateral movement**. Security architecture uses **segmentation** and controlled paths between zones to limit what each device can reach. This supports defense in depth and least privilege at the network level.

### Segmentation

**Network segmentation** divides a network into smaller zones with controls between them:

- **Subnets** split IP address ranges, and routers or firewalls control traffic between them.
- **VLANs (virtual LANs)** separate traffic logically on the same physical switches, at layer 2. Each VLAN is its own broadcast domain. Traffic between VLANs passes through a router or firewall, where rules apply.
- **Physical separation (air gap)** keeps critical networks completely disconnected. It is rare but used for some industrial and classified systems.

Typical zones: users, servers, management, guest, IoT, payment systems, development and production. Each zone gets rules based on what it needs.

### The DMZ

A **demilitarized zone (DMZ)**, also called a **screened subnet**, is a network segment between the internet and the internal network. It holds **public-facing services**, such as web servers, mail relays and DNS servers. Firewalls allow:

- Internet to DMZ: only the needed ports (such as 443 to the web server).
- DMZ to internal: very little, only specific connections (such as the web server to one database port).
- Internet to internal: nothing directly.

If a DMZ server is compromised, the attacker is still outside the internal network.

### Micro-segmentation

**Micro-segmentation** applies very fine-grained rules, down to individual workloads or applications, often using software-defined networking or host firewalls in data centres and clouds. Two servers on the same subnet can still be blocked from talking to each other unless a rule allows it.

### Network access control

**Network access control (NAC)** checks devices before they join the network. Using standards such as **802.1X**, it can authenticate the user or device, check health (patched, antivirus running) and place the device in the right VLAN, or in a quarantine VLAN if it fails.

### Zero trust

**Zero trust** assumes no implicit trust based on network location. NIST SP 800-207 describes zero trust architecture as moving defenses from static network perimeters to users, assets and resources. Key ideas:

- Every access request is authenticated and authorized, using identity, device health and context.
- Access is granted per session and per resource, with least privilege.
- The network is assumed hostile, so traffic is encrypted and monitored.
- A **policy decision point** decides, and a **policy enforcement point** allows or blocks.

Zero trust does not remove segmentation; it adds identity-based checks on every access.

### Secure remote access

Staff working from home or travelling need access to internal resources:

- **VPN** with MFA: an encrypted tunnel into the network. Traditional, but often gives broad network access.
- **Zero trust network access (ZTNA)**: gives access to specific applications only, after checking identity and device, without putting the device on the internal network.
- **Jump servers / bastion hosts**: hardened servers admins must go through to reach management interfaces, with logging.
- **Remote desktop gateways** rather than RDP open to the internet.

### IoT and OT devices

**Internet of Things (IoT)** devices (cameras, sensors, smart TVs) and **operational technology (OT)** such as building controls and lab instruments often cannot run antivirus, have weak default settings and get few updates. Put them in **dedicated segments** with strict rules, change default credentials, and monitor them.

### Embedded and cloud networks

The same ideas apply in the cloud: virtual networks, subnets, security groups and private endpoints. Cloud architecture can make segmentation easier because rules are defined in code.

### Documenting the design

Network diagrams and data flow maps must be kept current so responders know what can reach what.

```oca-walkthrough
{
  "id": "cc-l-4-2-segmentation-zones",
  "mode": "flow",
  "platform": "Network Security Architecture",
  "title": "Zone-based segmentation from internet to data tier",
  "caption": "Layered network zones restrict blast radius and force explicit inspection at every boundary.",
  "trademark": "Illustrative diagram aligned to the ISC2 Certified in Cybersecurity (CC) exam outline. ISC2 and Certified in Cybersecurity are trademarks of ISC2, Inc. OpenCert Academy is not affiliated with ISC2.",
  "nodes": [
    {
      "id": "inet",
      "label": "Untrusted Internet",
      "sub": "External callers"
    },
    {
      "id": "dmz",
      "label": "DMZ / Screened Subnet",
      "sub": "Public web proxies"
    },
    {
      "id": "app",
      "label": "Internal App Zone",
      "sub": "Segmented VLAN"
    },
    {
      "id": "data",
      "label": "Restricted Data Tier",
      "sub": "No direct internet"
    }
  ],
  "steps": [
    {
      "label": "1. External request arrives",
      "note": "Untrusted traffic enters only through approved perimeter defenses.",
      "activeNodes": [
        "inet"
      ]
    },
    {
      "label": "2. Terminate in DMZ",
      "note": "Public-facing servers sit in the DMZ so a breach there does not grant direct internal LAN access.",
      "activeNodes": [
        "dmz"
      ]
    },
    {
      "label": "3. Forward to app zone",
      "note": "Only explicitly permitted protocols cross into the internal application VLAN.",
      "activeNodes": [
        "app"
      ]
    },
    {
      "label": "4. Query restricted data",
      "note": "The data tier accepts connections only from authorized application identities.",
      "activeNodes": [
        "data"
      ]
    }
  ]
}
```

## Enforce explicit trust boundaries between zones

The architect's new design:

```text
Internet
  |
Edge firewall (deny by default)
  |-- DMZ: public website, mail relay       (443/25 in; web -> DB 5432 only)
  |
Core firewall between internal zones
  |-- VLAN 10 Staff PCs          -> servers on app ports only
  |-- VLAN 20 Student devices    -> internet only; library portal 443
  |-- VLAN 30 Servers (payroll)  <- from staff app subnet and admin jump host
  |-- VLAN 40 Lab instruments    <- from lab PCs only; no internet
  |-- VLAN 50 Cameras/IoT        -> video recorder only
  |-- VLAN 60 Management         <- admin jump host with MFA only
  |-- VLAN 99 Quarantine (NAC)   -> remediation server only
Remote access: ZTNA for staff apps; VPN + MFA for admins via jump host
NAC: 802.1X for staff and student Wi-Fi; unknown devices to quarantine
```

### Replaying the worm

With the new design, an infected student laptop sits in VLAN 20. It can reach the internet and the library portal, but the core firewall blocks it from the server and lab VLANs. The worm stays in one zone, and the IDS alerts on scanning attempts at the firewall.

### Rollout

The team migrates one zone per weekend change window, starting with cameras and lab instruments, which were easiest to isolate. Firewall rules are logged in "monitor" mode first, to find required flows before blocking.

Apply segmentation principles to modern hybrid workloads, including containers, API gateways, and hosted AI inference endpoints. Use explicit ingress and egress rules so a compromised web frontend cannot open arbitrary connections to internal databases or management interfaces. Require authenticated, encrypted channels for remote administration and verify device posture before granting access to sensitive corporate zones. Document the intended data flows between segments in a simple architecture diagram and review it whenever a major application change introduces a new external dependency or shared integration path.

Before a rule is approved, the network engineer records its source zone, destination, protocol and port, business owner, and reason. A rule such as “staff application subnet to payroll database on TCP 5432” is reviewable; “any internal network to any server” is not. The default remains deny, with exceptions tied to a ticket and an expiry or review date. During the change window, test a representative allowed flow and a prohibited one from each affected zone. Confirm the application still works, the firewall logs the expected decision, and rejected traffic does not have a different path through a second interface. Start in monitoring mode only when the platform supports it and the risk allows it, then enforce the approved rule and check the logs again. NIST firewall guidance emphasizes policy definition, testing, deployment, and ongoing management. Zero trust adds an identity and device check before access; an internal address alone is not proof of trust.

:::predict Why does a zero trust architecture still verify requests coming from inside the corporate office network?
Zero trust assumes no network location is inherently trustworthy and evaluates identity, device posture, and least privilege on every request.
:::

:::warning Avoid trusting traffic solely because it originates inside the LAN
- **Flat networks** where every device can reach every other.
- **VLANs without filtering between them.** Separation needs firewall or ACL rules.
- **Allowing the DMZ broad access** to the internal network.
- **Thinking zero trust is a single product.** It is an architecture and set of principles.
- **Putting IoT devices on the staff network** with default passwords.
:::

:::exam-lens Place public and internal assets in the right network zone
- Explain segmentation with subnets, VLANs and physical separation.
- Describe the purpose and rules of a DMZ.
- Describe micro-segmentation, NAC and zero trust.
- Choose secure remote access: VPN, ZTNA, jump hosts.
- Place IoT and OT devices in protected segments.

Key takeaways:

- Segmentation limits lateral movement after a compromise.
- VLANs and subnets separate zones; firewalls control traffic between them.
- A DMZ holds public services between the internet and internal network.
- Zero trust checks identity and device for every access, not network location.
- Isolate IoT and OT devices and use VPN, ZTNA or jump hosts for remote access.
:::
