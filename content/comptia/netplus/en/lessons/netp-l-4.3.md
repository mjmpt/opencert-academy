---
id: netp-l-4.3
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-4.3]
lang: en
title: "Network security features and defense techniques"
summary: "How to apply network defenses: device hardening, ACLs and firewall rules, NAC and 802.1X, port security, screened subnets, IDS and IPS, content filtering, VPN and wireless security, and secure management."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/hardening
    title: "Hardening (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["hardening"]
  - url: https://csrc.nist.gov/pubs/sp/800/41/r1/final
    title: "NIST SP 800-41 Rev. 1, Guidelines on Firewalls and Firewall Policy"
    checked: 2026-11-24
    expect: ["firewall"]
  - url: https://csrc.nist.gov/glossary/term/network_access_control
    title: "Network access control (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["network access control"]
  - url: https://www.ieee802.org/1/pages/802.1x-2010.html
    title: "IEEE 802.1X Port-Based Network Access Control (IEEE 802.1 WG)"
    checked: 2026-11-24
    expect: ["port-based network access control"]
  - url: https://csrc.nist.gov/pubs/sp/800/94/final
    title: "NIST SP 800-94, Guide to Intrusion Detection and Prevention Systems"
    checked: 2026-11-24
    expect: ["intrusion detection"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief ACL rule ordering accidentally blocks HTTPS before the permit line
A medical practice group with four clinics passed a risk assessment with a list of findings: switches still use default passwords and run unused services, any device plugged into a wall port gets network access, the public patient portal server sits on the internal network, there is no intrusion detection, and staff can browse any site. The IT provider must turn these findings into concrete defenses without disrupting clinics.
:::

## Apply firewalls, ACLs, IDS/IPS, NAC, VPNs, and honeypots

### Device hardening

- Change **default credentials**, use individual accounts with central AAA (RADIUS or TACACS+), and enforce strong passwords and MFA where supported.
- **Disable unused services and ports**: Telnet, HTTP management, unused protocols; shut down unused switch ports and put them in an unused VLAN.
- **Patch firmware** and track vendor advisories.
- Use **secure protocols**: SSH, HTTPS, SNMPv3, SFTP.
- Set a **login banner**, session timeouts and logging to a central server.
- Keep a **hardened baseline configuration** and compare devices against it.

### Access control lists and firewall rules

An **ACL** is an ordered list of permit and deny statements applied to an interface or a VLAN. Rules are checked top to bottom, the first match wins, and an **implicit deny** at the end drops anything not permitted. Firewalls add **stateful inspection** (they track connections and allow replies automatically), application awareness in **next-generation firewalls (NGFW)**, user identity and threat feeds. Write rules from specific to general, document each rule's purpose, and review them regularly.

### Network access control

**NAC** checks devices and users before giving network access:

- **IEEE 802.1X** port-based access control: the **supplicant** (device) authenticates to the **authenticator** (switch or AP), which passes credentials to an **authentication server** (RADIUS). Until authentication succeeds, the port passes only authentication traffic.
- **MAC authentication bypass (MAB)** for devices that cannot do 802.1X (printers, some medical devices), with care because MACs can be spoofed.
- **Posture assessment** checks patch level, antivirus and encryption, and can place non-compliant devices in a quarantine VLAN.
- **Port security** limits how many and which MACs may use a port.

### Zones and screened subnets

A **screened subnet** (historically called DMZ) holds services that must be reachable from the internet, such as a web portal or mail gateway, between the outside and the internal network. Firewall rules let the internet reach only those services, and let the screened subnet reach the internal network only for specific needs. **Segmentation** and **micro-segmentation** apply the same idea inside the network.

### Detection and prevention

- An **IDS** (intrusion detection system) watches traffic and alerts; an **IPS** (intrusion prevention system) sits in-line and can block. Detection methods are **signature-based** (known patterns) and **anomaly-based** (unusual behavior). Network-based (NIDS/NIPS) or host-based (HIDS/HIPS).
- **Honeypots** detect attackers who probe where no legitimate user goes.

### Content filtering and other controls

- **URL and DNS filtering** blocks malicious and inappropriate categories.
- **Email security gateways** filter phishing and malware.
- **Data loss prevention (DLP)** detects sensitive data leaving the network.
- **Geofencing** restricts access by location.

### Wireless and VPN security

WPA3 or WPA2-Enterprise with 802.1X, guest isolation, rogue AP detection; VPNs with strong encryption and MFA (see the remote access lesson).

| Finding | Control |
|---|---|
| Default passwords, unused services | Hardening baseline, AAA, disable services |
| Any device gets access | 802.1X with MAB for exceptions, posture checks |
| Public server on internal network | Screened subnet with strict firewall rules |
| No detection | IDS/IPS and central logging |
| Unrestricted browsing | DNS or URL filtering |

### Rule review and least privilege

Firewall rule bases grow over the years. Review them at least yearly: remove rules with zero hits, replace broad rules (any source, any port) with specific ones, check that each rule has an owner and a ticket reference, and confirm that logging is on for denied traffic. Apply least privilege to management access too: engineers get the minimum role they need on each device class.

```oca-lab
{
  "id": "netp-l-4-3-acl-first-match",
  "type": "policy",
  "evaluation": "first-match",
  "title": "Fix ACL first-match shadowing on the DMZ boundary",
  "prompt": "Ensure external users can reach HTTPS (TCP 443) on dmz/web while blocking SSH (TCP 22) and database traffic (TCP 5432).",
  "trademark": "Simulated browser lab aligned to the CompTIA Network+ (N10-009) exam domain topics. CompTIA and Network+ are registered trademarks of CompTIA, Inc. OpenCert Academy is not affiliated with CompTIA.",
  "rules": [
    {
      "id": "deny-all-shadow",
      "effect": "DENY",
      "subject": "internet",
      "action": "*",
      "resource": "dmz/web",
      "enabled": true
    },
    {
      "id": "allow-web-https",
      "effect": "ALLOW",
      "subject": "internet",
      "action": "tcp:443",
      "resource": "dmz/web",
      "enabled": true
    },
    {
      "id": "deny-ssh-dmz",
      "effect": "DENY",
      "subject": "internet",
      "action": "tcp:22",
      "resource": "dmz/web",
      "enabled": true
    },
    {
      "id": "deny-db-direct",
      "effect": "DENY",
      "subject": "internet",
      "action": "tcp:5432",
      "resource": "internal/db",
      "enabled": true
    }
  ],
  "requests": [
    {
      "label": "Internet user hits HTTPS on dmz/web",
      "subject": "internet",
      "action": "tcp:443",
      "resource": "dmz/web",
      "expect": "ALLOW",
      "explain": "Disable deny-all-shadow above allow-web-https so first-match reaches the HTTPS permit rule."
    },
    {
      "label": "Internet user tries SSH on dmz/web",
      "subject": "internet",
      "action": "tcp:22",
      "resource": "dmz/web",
      "expect": "DENY",
      "explain": "SSH from the internet stays blocked by deny-ssh-dmz."
    },
    {
      "label": "Internet user tries PostgreSQL on internal/db",
      "subject": "internet",
      "action": "tcp:5432",
      "resource": "internal/db",
      "expect": "DENY",
      "explain": "Direct database exposure stays blocked by deny-db-direct."
    }
  ]
}
```

## Evaluate first-match rules and explicit deny placement

The provider's rollout, clinic by clinic:

1. **Hardening**: new baseline for switches and firewalls, local admin accounts removed except one emergency account in a vault, TACACS+ for engineers, SSH only, SNMPv3, unused ports shut and moved to VLAN 999.
2. **802.1X on wall ports** with RADIUS, in **monitor mode** for two weeks to see which devices fail, then enforcement. Medical devices that cannot do 802.1X use MAB with profiling and land in a restricted VLAN.

```
aaa new-model
aaa authentication dot1x default group radius
dot1x system-auth-control
interface range GigabitEthernet1/0/1 - 40
 switchport mode access
 authentication port-control auto
 mab
 dot1x pae authenticator
```

3. **Screened subnet**: the patient portal moves to a separate firewall zone. Rules:

```
Allow  INTERNET -> PORTAL     TCP 443
Allow  PORTAL   -> APP-DB     TCP 5432 (one database host only)
Deny   PORTAL   -> INTERNAL   any (log)
Deny   INTERNET -> INTERNAL   any (log)
```

4. **IPS** enabled on the NGFW for traffic to and from the portal, with alerts sent to the SIEM.
5. **DNS filtering** for all clinics, blocking malware, phishing and adult categories, with a request process for exceptions.

The follow-up assessment closes all five findings.

Always order ACL entries from most specific to most general, log unexpected denies at the bottom, and test policy changes from an isolated client before closing the change ticket.

:::predict In a standard top-down ACL, what happens if a broad `DENY ANY` rule sits above a narrower `PERMIT HTTPS` rule?
Because ACLs stop at the first match, the broad DENY drops all traffic before the engine ever evaluates the narrower PERMIT line below it.
:::

:::warning Avoid placing broad deny statements before specific allow exceptions
- **Enforcing 802.1X on day one.** Printers and medical devices lose access. Start in monitor mode and build exceptions.
- **ACLs with the deny rule above the permits.** The first match wins, so traffic is blocked unexpectedly. Order rules carefully.
- **"Any any" temporary rules.** They become permanent. Use specific rules with expiry and review.
- **Screened subnet hosts with broad access inward.** A compromised portal reaches everything. Allow only required flows.
- **IPS in blocking mode without tuning.** False positives block clinic systems. Tune in detection mode first.
- **Hardening once and never again.** Devices drift. Compare against the baseline continuously.
- **Trusting MAC authentication bypass too much.** MAC addresses are easy to copy. Put MAB devices in restricted VLANs with only the access they need, and use device profiling to spot a laptop pretending to be a printer.
:::

:::exam-lens Order ACL rules correctly and pick layered defense technologies
- Apply device hardening: credentials, services, patching, secure protocols.
- Read and order ACL and firewall rules, including the implicit deny.
- Explain NAC, 802.1X roles, MAB, posture checks and port security.
- Design screened subnets and segmentation.
- Choose IDS or IPS, signature or anomaly detection, and content filtering.

Key takeaways:

- Hardened devices have no defaults, no unused services and only secure protocols.
- ACLs and firewalls filter traffic in order with an implicit deny.
- 802.1X and NAC decide which devices and users get access.
- Screened subnets isolate public services from internal networks.
- IDS, IPS and content filtering detect and block threats.
:::
