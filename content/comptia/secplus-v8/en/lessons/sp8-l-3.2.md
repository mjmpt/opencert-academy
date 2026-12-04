---
id: sp8-l-3.2
exam: secplus-v8
exam_version: "V8, launched 2026-11-17, retirement estimated 3 years after launch"
objective_ids: [sp8-3.2]
lang: en
title: "\"Securing the infrastructure: zones, Zero Trust, secure access, SSE and identity hygiene\""
summary: "Where to place devices, how Zero Trust decides access, how to give secure remote and administrative access, and how to manage service accounts and privilege creep."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/207/final
    title: "SP 800-207, Zero Trust Architecture (NIST)"
    checked: 2026-11-24
    expect: ["zero trust"]
  - url: https://learn.microsoft.com/en-us/entra/global-secure-access/overview-what-is-global-secure-access
    title: "What is Global Secure Access? (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["Security Service Edge"]
  - url: https://learn.microsoft.com/en-us/windows-server/identity/ad-ds/manage/group-managed-service-accounts/group-managed-service-accounts/group-managed-service-accounts-overview
    title: "Group Managed Service Accounts overview (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["group Managed Service Accounts"]
  - url: https://csrc.nist.gov/pubs/sp/800/46/r2/final
    title: "SP 800-46 Rev. 2, Guide to Enterprise Telework, Remote Access, and BYOD Security (NIST)"
    checked: 2026-11-24
    expect: ["telework"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A healthcare billing company passed a penetration test with one painful finding. The tester phished a single employee, used her VPN account to reach the flat internal network, found a service account whose password had not changed in six years, and used it to log in to the database server as an administrator. The report ends: "No segmentation, broad VPN access, unmanaged service accounts." The infrastructure manager has one quarter to redesign zones, remote access and service account handling.

## What you need to know

### Security zones and device placement

A **security zone** groups systems with similar trust and exposure. Typical zones: internet, **screened subnet** (DMZ) for public services, user networks, server networks, management network and restricted zones for sensitive data. Traffic between zones passes through an enforcement point that allows only what is needed.

Device placement follows the zones. A web application firewall sits in front of public web servers. An IPS sits inline at a zone boundary. A sensor or tap watches traffic where you need visibility. A **jump server** (bastion host) in the management zone is the only path to server consoles.

### Device attributes and failure modes

- **Active** devices act on traffic (block, change). **Passive** devices only observe.
- **Inline** devices sit in the traffic path. **Tap or monitor** devices receive a copy.
- **Fail-open**: if the device fails, traffic passes. Keeps availability, loses protection.
- **Fail-closed**: if the device fails, traffic stops. Keeps protection, loses availability.

Choose by what matters more for that link. A firewall in front of patient data usually fails closed. A monitoring sensor on a tap cannot block anything, so failure only loses visibility.

### Firewalls and appliances

| Device | Layer | Use it for |
|---|---|---|
| Packet filter / layer 4 firewall | Network, transport | Allow or deny by IP, port, protocol |
| Next-generation firewall (NGFW) | Up to application | App awareness, user identity, IPS features |
| Web application firewall (WAF) | Application (HTTP) | Block injection and other web attacks |
| Unified threat management (UTM) | Mixed | Several functions in one box, smaller sites |
| Proxy | Application | Inspect and control outbound web traffic |
| Load balancer | Transport, application | Spread load, terminate TLS, health checks |

### Port security

**IEEE 802.1X** controls access at the switch port or Wi-Fi association. The device (supplicant) authenticates through the switch (authenticator) to a RADIUS server using an **Extensible Authentication Protocol (EAP)** method, often with certificates. Unknown devices get no access or land in a guest VLAN.

### Zero Trust in the infrastructure

NIST SP 800-207 says access decisions should not depend on network location. In practice: every request is authenticated and authorized, sessions are granted per resource, and device health counts. A VPN that puts users onto the whole internal network is the opposite of this.

### Secure remote access

- **VPN**: an encrypted tunnel, using IPsec or TLS. Good for network-level access, but it often gives too much reach. NIST SP 800-46 covers telework and remote access security, including the risk of unmanaged home devices.
- **SD-WAN**: software-defined links between sites over several transports.
- **Secure access service edge (SASE)**: network and security services delivered from the cloud close to the user.
- **Security service edge (SSE)**: the security part of SASE: secure web gateway, cloud access security broker and Zero Trust network access. Microsoft's Global Secure Access is one example, described by Microsoft as its SSE solution.

**Zero Trust network access (ZTNA)** publishes one application at a time to an authenticated user on a healthy device, instead of the whole network.

### Identity hygiene for infrastructure

- **Service accounts** run applications and scheduled tasks. They are often over-privileged and their passwords never change. Windows **group Managed Service Accounts (gMSA)** let the domain manage and rotate the password automatically, so no human knows it.
- **Privilege creep**: users collect rights as they change roles and never lose the old ones. Access reviews and role-based groups stop it.
- **Administrative access** goes through a jump server or privileged access tool with MFA and session logging.

### Attack surface and connectivity

Every connection between zones is part of the attack surface. When a new system is added, ask three questions. Which zone does it belong in, based on the data it holds and who uses it? Which other zones must it talk to, on which ports? And what happens if it is compromised: which systems can it reach next? A design review that answers these questions before go-live is far cheaper than a redesign after a breach. Keep the answers in the network diagram and in the firewall rule comments, so the next engineer can see why each path exists and remove it when it is no longer needed.

## How it works in practice

The manager's redesign, as a change plan:

```text
Zones:
  Z1 Internet -> Z2 DMZ (portal, WAF) -> Z3 App servers -> Z4 DB (patient billing)
  Z5 Users (802.1X, EAP-TLS)   Z6 Management (jump server only)
Rules (default deny between zones):
  Z5 -> Z3 : HTTPS 443 only via ZTNA connector
  Z3 -> Z4 : SQL 1433 from app servers only
  Z6 -> Z3/Z4 : RDP/SSH from jump server only, MFA + session recording
Remote access:
  Replace full-tunnel VPN for staff with ZTNA per application
  VPN kept for 4 network engineers, admin group only
Service accounts:
  svc-billing -> gMSA, rights limited to billing DB, no interactive logon
  Quarterly access review for all admin and service accounts
```

### Replaying the pen test against the new design

The phished user now gets the billing web app only, through ZTNA, and no network path to the database zone. The old service account is gone. The gMSA password rotates automatically and the account cannot log in interactively. Each step the tester used is now blocked.

### Creating the gMSA

```text
New-ADServiceAccount -Name gmsa-billing -DNSHostName gmsa-billing.corp.example `
  -PrincipalsAllowedToRetrieveManagedPassword "BillingAppServers"
Install-ADServiceAccount -Identity gmsa-billing    (run on each app server)
```

## Common pitfalls

- **Flat networks behind a strong perimeter.** One foothold reaches everything. Segment by zone.
- **Full-tunnel VPN for everyone.** It extends the whole network to every home laptop. Publish applications instead.
- **Service accounts with static passwords and admin rights.** Use managed accounts and least privilege.
- **Choosing fail-open on a security boundary by default.** Decide per link, and document it.
- **Putting the WAF behind the web server.** It must sit in the traffic path in front of the application.

## Exam focus

- Place devices correctly: WAF in front of web apps, IPS inline at boundaries, sensors on taps, jump servers for admin access.
- Choose fail-open or fail-closed for a scenario.
- Compare firewall types and other appliances.
- Explain 802.1X with EAP and RADIUS for port security.
- Compare VPN, ZTNA, SD-WAN, SASE and SSE.
- Fix service account risk and privilege creep.

## Summary

- Zones group systems by trust. Traffic between zones goes through enforcement points.
- Inline active devices can block. Passive taps only watch.
- Fail-closed protects, fail-open keeps service running.
- 802.1X authenticates devices before they reach the network.
- ZTNA and SSE give per-application access instead of whole-network VPN.
- Managed service accounts and access reviews stop credential and privilege sprawl.
