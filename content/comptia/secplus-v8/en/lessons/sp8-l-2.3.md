---
id: sp8-l-2.3
exam: secplus-v8
exam_version: "V8, launched 2026-11-17, retirement estimated 3 years after launch"
objective_ids: [sp8-2.3]
lang: en
title: "Threat vectors and sources: messages, files, browsers, networks, supply chain, people and devices"
summary: "The paths attackers use to get in, from phishing texts and QR codes to managed service providers, USB drives, IoT devices and building access."
origin: ai-draft
sources:
  - url: https://attack.mitre.org/techniques/T1566/
    title: "Phishing, Technique T1566 (MITRE ATT&CK)"
    checked: 2026-11-24
    expect: ["Phishing"]
  - url: https://csrc.nist.gov/pubs/sp/800/161/r1/upd1/final
    title: "SP 800-161 Rev. 1, Cybersecurity Supply Chain Risk Management (NIST)"
    checked: 2026-11-24
    expect: ["supply chain"]
  - url: https://www.cisa.gov/topics/industrial-control-systems
    title: "Industrial Control Systems (CISA)"
    checked: 2026-11-24
    expect: ["industrial control systems"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Four different entry paths inside one hotel chain
During its monthly review, a hotel chain's SOC uncovers four distinct incidents across separate properties. A front-desk clerk received a phone call from someone claiming to be "IT support" requesting a password reset. A guest lobby kiosk was discovered running an end-of-life operating system. A marketing coordinator scanned a QR code on a counterfeit parking notice and entered her corporate email credentials. Most concerning of all, the managed service provider (MSP) with persistent remote access to every property reported its own security breach. The CISO asks for one unified map linking every entry vector to the controls required to close it.
:::

## Threat vectors versus the total attack surface

A **threat vector** is the specific route or mechanism an adversary uses to deliver an attack or gain access, such as a phishing attachment, a rogue access point, or an exposed remote-desktop port. The **attack surface** is the combined sum of every reachable vector across people, software, networks, vendors, and physical spaces. Attack surface management is a continuous cycle: discover what is exposed (domains, public IPs, SaaS tenants, open ports, vendor tunnels), remove what is unnecessary, harden what remains, and rescan on a schedule because cloud deployments and new branch devices recreate exposure constantly.

## Message, file, and human-targeted vectors

Adversaries favor messaging paths because people must open links, files, and chats to do their jobs:

- **Email phishing**: deceptive links, spoofed sender addresses, or malicious attachments. MITRE ATT&CK tracks this under technique **T1566** (spearphishing attachment, spearphishing link, and spearphishing via service).
- **SMS phishing (smishing)**: fraudulent text messages urging recipients to tap a fake parcel, payroll, or MFA alert link.
- **Instant messaging and collaboration chat**: impersonating executives or IT staff inside Slack, Teams, or external chat channels.
- **Image-based lures (including QR codes / "quishing")**: embedding phishing URLs inside PNG or PDF images so automated email URL scanners miss the destination link until a user scans it on an unmanaged phone.
- **File-based delivery**: macro-enabled Office documents, weaponized PDFs, disk images (ISO/IMG), and password-protected ZIP archives containing scripts.
- **Voice phishing (vishing)**: live or AI-cloned phone calls impersonating help desk staff, banks, or executives to extract credentials or reset MFA.

Human **social engineering** exploits urgency, authority, scarcity, or familiarity:

- **Impersonation and pretexting**: inventing a plausible backstory ("I am calling from the external PCI audit team") to justify bypassing verification steps.
- **Business email compromise (BEC)**: taking over or spoofing a vendor or executive mailbox to redirect wire transfers or payroll deposits.
- **Watering hole**: compromising a niche website that employees in a target industry visit regularly, waiting for them to browse into it.
- **Brand impersonation and typosquatting**: registering look-alike domains (for example `hoteI-example.com` substituting an uppercase `I` for a lowercase `l`) to host fake login portals.
- **Misinformation and disinformation**: spreading false stories or manipulated announcements to disrupt operations or erode customer trust.

:::predict A hotel guest scans a QR code posted on a lobby flyer and hits a fake login portal. Why did corporate email link filtering fail to catch this attack?
First, the flyer bypassed email completely; second, even when QR codes **are** emailed, URL scanners frequently inspect text hyperlinks rather than decoding embedded raster images. Stopping quishing requires **phishing-resistant MFA** (bound to the real origin domain), DNS filtering on mobile/corporate networks, and awareness training for QR prompts.
:::

## Device, software, network, and physical vectors

Beyond messaging, attackers probe technical exposure on endpoints, networks, and buildings:

| Vector family | Common examples | Primary preventive control |
|---|---|---|
| Removable media | Dropped USB drives, infected flash storage, HID attack cables | Block unauthorized USB mass storage; train staff not to plug in found devices |
| Vulnerable software | Unpatched servers, outdated libraries, unhardened browsers | Agent-based and agentless vulnerability scanning paired with scheduled patching |
| Unsupported / EOL systems | Lobby kiosks, legacy printers, unmaintained appliances | Replace on lifecycle schedule; isolate behind strict VLAN/firewall rules |
| Default credentials | Factory passwords left on IP cameras, switches, or routers | Mandatory build checklist changes and configuration baseline audits |
| Open service ports | Internet-exposed RDP, SSH, SMB, or database listeners | Close unused ports; place management planes behind VPN or jump hosts |
| Wireless & Bluetooth | Evil twins, rogue APs, weak encryption, discoverable devices | WPA3-Enterprise (802.1X), wireless IDS, disable unused Bluetooth |
| Wired & physical | Live lobby Ethernet jacks, tailgating, stolen badges | 802.1X NAC, port security, badge controls, locked wiring closets |
| OT and ICS | Building HVAC, badge controllers, industrial PLCs | Network segmentation between IT and OT following CISA ICS guidance |

## Supply chain vectors and trusted third parties

Attackers increasingly bypass strong corporate perimeters by compromising someone you already trust. **NIST SP 800-161 Rev. 1** outlines cybersecurity supply chain risk management across three primary relationships:

- **Managed service providers (MSPs)**: hold privileged remote access across dozens or hundreds of customer environments. One breached MSP portal hands attackers keys to every tenant.
- **Software and hardware vendors**: tainted updates, tampered source dependencies, or compromised firmware distributed through legitimate vendor signing channels.
- **Sub-tier suppliers**: smaller logistics, HVAC, or billing contractors with weaker controls who connect directly into corporate portals or VPNs.

When assessing supply chain exposure, security teams map both **logical connectivity** (federated accounts, API tokens, site-to-site VPNs, remote management agents) and **physical access** (escorted maintenance visits, delivery docks, vendor-installed network hardware). Applying least privilege to third-party accounts prevents a breach at a small regional contractor from cascading directly into core production databases or multi-property management consoles.

## Recognizing physical and wireless entry points in practice

Physical controls fail quietly when staff prioritize convenience over verification. **Tailgating** (following an authorized employee through a badge-controlled door) and **piggybacking** (asking an employee to hold the door open under a polite pretext) let outsiders reach unsecured lobby Ethernet jacks or server closets without cracking a single password. Inside buildings, open wiring closets expose patch panels where an attacker can attach a small rogue wireless bridge or packet-capture tap. Pairing **802.1X port security** with physical badge rules and locked IDF cabinets forces an intruder to overcome both physical and technical layers simultaneously.

## Closing the hotel chain's four active vectors

The SOC maps each recent incident to concrete remediation tickets rather than relying solely on user awareness:

```text
Vector              Observed incident                 Controls implemented or queued
------------------  --------------------------------  --------------------------------------
Voice (vishing)     Fake IT call to front desk        Mandatory callback directory; ticketed
                                                      reset workflow; no verbal MFA resets
Image (QR code)     Fake parking notice -> cred page  Phishing-resistant MFA; DNS filtering;
                                                      QR awareness briefing for staff
Unsupported OS      Lobby kiosk on EOL platform       Hardware replacement; isolated VLAN
Supply chain (MSP)  Provider reported active breach   Standing VPN revoked; migrate to JIT
                                                      PAM with MFA and session recording
Default creds       4 property IP cameras unchanged   Rotated passwords; added to checklist
Open ports          RDP exposed on branch router      Blocked externally; VPN-only access
```

For the MSP breach, engineering immediately suspends the provider's standing VPN accounts, requests the MSP's formal incident report and IOC list, reviews firewall and authentication logs for anomalous sessions, and transitions all future vendor support to **just-in-time (JIT)** privileged access with mandatory MFA and full session recording.

:::warning Awareness training alone cannot stop social engineering
Even well-trained staff make mistakes during busy shifts. Pair training with hard **process controls** such as out-of-band callbacks for password resets, dual approval for wire-transfer bank changes, and phishing-resistant MFA that refuses to complete on look-alike domains.
:::

:::exam-lens What SY0-801 tests on sp8-2.3
Identify the exact **threat vector** in short scenarios: message-based (email, SMS, chat, image/QR), voice (`vishing`), removable media, vulnerable/unsupported software, default credentials, open ports, wireless/wired networks, physical access, or **supply chain** (MSP/vendor). Know how **agent-based** versus **agentless** scanning uncovers software vectors and remember that supply chain risks require technical isolation and least privilege, not just contract language.
:::
