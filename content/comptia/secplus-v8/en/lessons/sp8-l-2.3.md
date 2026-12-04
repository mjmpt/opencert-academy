---
id: sp8-l-2.3
exam: secplus-v8
exam_version: "V8, launched 2026-11-17, retirement estimated 3 years after launch"
objective_ids: [sp8-2.3]
lang: en
title: "\"Threat vectors and sources: messages, files, browsers, networks, supply chain, people and devices\""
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

## Scenario

A hotel chain's SOC reviews a bad month. The front desk at one property got a call from "IT support" asking for a password reset. A guest-facing kiosk was found running an unsupported operating system. A marketing employee scanned a QR code on a fake parking notice and entered her email password on the page it opened. And the chain's managed service provider, which has remote access to every property's network, reported its own breach. The CISO asks for a single map of how attackers can reach the company and which controls cover each path.

## What you need to know

### Vector and surface

A **threat vector** is the path or method an attacker uses to deliver an attack, such as an email or an open port. The **attack surface** is the total of all such paths into an organization. Reducing the surface means closing paths you do not need and protecting the ones you keep.

### Message-based vectors

- **Email**: phishing links, malicious attachments and fake invoices. MITRE ATT&CK lists phishing as technique T1566, with sub-techniques for attachments, links and phishing through services.
- **SMS (smishing)**: text messages with links to fake delivery, bank or payroll pages.
- **Instant messaging**: chat apps and collaboration tools, where attackers impersonate colleagues.
- **Image-based**: malicious content in images, including QR codes that lead to credential pages ("quishing"). QR codes bypass email link scanners because the link is inside a picture.
- **File-based**: documents with macros, PDFs with embedded links, archives with scripts.
- **Voice call (vishing)**: phone calls pretending to be IT, a bank or an executive. AI voice cloning makes these more convincing.

### Device and software vectors

- **Removable devices**: USB drives left in parking lots or sent by mail. They can carry malware or act as a keyboard that types commands.
- **Vulnerable software**: software with known flaws. Scanning can be **client-based** (an agent on each host) or **agentless** (scanning from the network). Both find missing patches.
- **Unsupported systems and applications**: end-of-life products get no more security fixes, like the hotel's kiosk.
- **Default credentials**: devices shipped with known usernames and passwords that nobody changed.
- **Open service ports**: every listening service is a door. Unused ones should be closed.

### Network vectors

- **Wireless**: rogue access points, evil twins and weak encryption on guest networks.
- **Wired**: an open network jack in a lobby or meeting room.
- **Bluetooth**: attacks on discoverable devices nearby.
- **Unsecure networks** in general: public Wi-Fi where traffic can be intercepted.

### Supply chain vectors

Attackers reach a target through someone the target trusts. NIST SP 800-161 covers how organizations manage these risks.

- **Managed service providers (MSPs)**: they often have privileged remote access to many customers. A breach at the MSP can reach all of them.
- **Vendors**: software updates or hardware that arrive already compromised.
- **Suppliers**: smaller partners with weaker security that connect to your systems.

### Human vectors and social engineering

- **Phishing, vishing and smishing**: deceptive messages by email, phone or text.
- **Impersonation and pretexting**: a made-up story ("I'm the new auditor") that gives a reason for the request.
- **Business email compromise (BEC)**: a real or spoofed executive or supplier account asks for a payment or bank detail change.
- **Watering hole**: compromising a website the target group visits often.
- **Brand impersonation and typosquatting**: look-alike domains such as `hoteI-example.com` with a capital I.
- **Misinformation and disinformation**: false information spread to mislead staff or customers.

### Shrinking the attack surface

Attack surface reduction is a repeatable process, not a one-off project. First, build an inventory of what faces the internet: domains, public IP ranges, cloud services, remote access gateways. External scans and certificate transparency logs often find forgotten hosts. Second, remove what is not needed: old marketing sites, test servers, unused ports, dormant accounts. Third, harden what remains: patch it, require MFA, put a web application firewall in front of web apps, and restrict management interfaces to a VPN or a jump host. Finally, repeat on a schedule, because new services appear every month. Each removed path is one less thing to watch.

### Physical and OT vectors

Tailgating through a door, a stolen badge or a wiring closet left open are vectors too. Industrial control systems and building systems, which CISA covers in its ICS guidance, are increasingly connected and often run old software.

## How it works in practice

The SOC builds the CISO's map as a table of vectors, recent events and controls.

```text
Vector              Recent event                      Controls in place / to add
------------------  --------------------------------  ----------------------------------
Voice (vishing)     Fake IT call to front desk        Callback procedure, reset only via
                                                      verified ticket, training
Image (QR code)     Fake parking notice -> cred page  Phishing-resistant MFA, awareness
                                                      on QR codes, DNS filtering
Unsupported system  Kiosk on end-of-life OS           Replace, isolate on its own VLAN
Supply chain (MSP)  Provider breach reported          Review MSP access, require MFA and
                                                      just-in-time access, log all sessions
Removable media     (none this month)                 Block USB storage by policy on POS
Default credentials Found on 4 property cameras       Change, add to build checklist
Open ports          RDP open on one property router   Close, VPN only
```

### Responding to the MSP breach

The MSP has a standing VPN into every property. The SOC disables the account, then asks the provider for its incident report and the list of systems it touched. The new rule: MSP access is granted per session through a privileged access system, with MFA and session recording.

### Testing the human vectors

The awareness team runs a phishing simulation that includes a QR code poster in a staff room. The click rate shows where training is needed, without blaming the people who fell for it.

## Common pitfalls

- **Focusing only on email.** Texts, calls, chat, QR codes and USB drives reach the same people.
- **Trusting providers by default.** An MSP's access is your attack surface too.
- **Leaving default passwords on "small" devices** such as cameras, printers and kiosks.
- **Forgetting unsupported systems** because they still work. No patches means growing risk.
- **Treating social engineering as a user failure only.** Process controls such as callbacks and payment verification stop it even when someone is fooled.

## Exam focus

- Identify a threat vector from a scenario: message, image, file, voice, removable device, network, supply chain, human.
- Recognize social engineering forms: phishing, vishing, smishing, pretexting, BEC, watering hole, typosquatting.
- Explain why MSPs and vendors are supply chain vectors.
- Pick controls that reduce the attack surface: closing ports, changing defaults, replacing unsupported systems.

## Summary

- A threat vector is a path in. The attack surface is all the paths together.
- Message vectors include email, SMS, chat, images such as QR codes, files and voice calls.
- Device vectors include USB drives, vulnerable or unsupported software, default credentials and open ports.
- Supply chain vectors run through MSPs, vendors and suppliers.
- Social engineering exploits people, so add process controls as well as training.
