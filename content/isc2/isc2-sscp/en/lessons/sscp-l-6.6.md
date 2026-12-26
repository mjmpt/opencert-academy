---
id: sscp-l-6.6
exam: isc2-sscp
exam_version: "exam outline effective October 1, 2025 (English PDF labeled MAR-EXAMS-SSCP-Exam_Outline-English---10012025---FINAL)"
objective_ids: [sscp-6.6]
lang: en
title: "Securing wireless communications"
summary: "Wireless security authenticates users and devices before granting network access. WPA3 style protections and enterprise authentication replace shared passphrase weakness. Radio coverage extends beyond walls, so placement and power shape exposure. Rogue access points and evil twin networks mimic trusted signals. Wireless segmentation keeps guests, devices and sensitive systems apart."
origin: ai-draft
sources:
  - url: https://standards.ieee.org/ieee/802.11/7028/
    title: "IEEE 802.11, Wireless LAN (IEEE)"
    checked: 2026-12-10
    expect: ["802.11"]
  - url: https://www.rfc-editor.org/rfc/rfc3748.txt
    title: "RFC 3748, Extensible Authentication Protocol (IETF)"
    checked: 2026-12-10
    expect: ["Extensible Authentication Protocol (EAP)"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "NIST SP 800-53 Rev. 5, Security and Privacy Controls (NIST)"
    checked: 2026-12-10
    expect: ["Security and Privacy Controls for Information Systems and Organizations"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A clinic waiting room guest network can reach the appointment system because both use the same wireless passphrase printed at reception. A contractor also reports a second clinic network name with stronger signal in the car park, operated by nobody on staff. The manager asks whether wireless encryption alone solves both problems. This lesson covers wireless authentication, radio reality, rogue detection and segmentation so guest convenience never becomes a path to clinical systems.
:::

## What you need to know

### Wireless authentication models

Wireless networks authenticate endpoints before encryption keys protect traffic. Personal modes protect a shared passphrase, convenient for homes and small guest networks, yet every holder shares one secret that leaks and resists revocation. Enterprise modes authenticate each user or device through 802.1X with a RADIUS service, assigning individual credentials, certificates and authorisation results into VLANs. WPA3 personal improves offline guessing resistance with simultaneous authentication of equals, and enterprise variants strengthen key exchange further. Management frame protection defends against forged disconnect actions. The clinic passphrase printed for guests is not a control for staff systems, because possession by any visitor equals possession by an attacker. Exam stems contrast shared passphrases with per user certificates and point toward enterprise authentication for organisational networks. Encryption without individual authentication and authorisation solves only part of the wireless problem.

### Radio reality and coverage

Radio waves ignore walls and property lines. Access points placed for interior coverage also serve car parks, neighbouring buildings and patient waiting areas. Attackers need only be within range to associate with open or weakly protected networks, probe clients, or operate rogue equipment. Site surveys map signal at boundaries, antenna choices and transmit power tune cell sizes, and sensitive areas avoid wireless entirely where cabling is practical. Client isolation stops guest devices talking directly to each other. Band and channel planning reduces interference excuses for disabling security features. Physical protection matters because a ceiling mounted access point can be unplugged and taken. Exam clues mentioning stronger signal outside, reception printed passphrases or waiting room reachability point to coverage and segmentation failures. Design radio reach as a security boundary, because physics will not respect the floor plan.

### Rogue points and evil twins

Rogue access points are unauthorised radios inside the environment, plugged in by helpful staff for convenience or attached to live ports by attackers. Evil twin networks impersonate trusted names from attacker equipment, harvesting credentials from clients that auto join familiar identifiers. Detection compares authorised inventory with observed radios, looks for unexpected wired uplinks, monitors client association anomalies and watches for duplicate names with unfamiliar hardware. Wireless intrusion prevention can attempt containment, though radio jamming neighbours raises legal and operational concerns in many places. Prevention combines switch port authentication, physical inspections, staff education against personal hotspots for sensitive work, and client settings that prefer authenticated enterprise networks. Exam stems with mystery clinic networks or stronger car park signals point here. Inventory, wired port control and authenticated client policy answer together. A name alone never proves a network is yours.

### Guest, device and sensitive segmentation

Wireless segmentation mirrors wired zones. Guest networks reach the internet only, with client isolation and captive terms where appropriate. Staff networks authenticate people and devices into role zones. Medical, payment or industrial device networks use dedicated identifiers, certificates and strict east west rules. Voice networks prioritise traffic without inheriting data network rights. Moving between networks should require fresh authentication, not password sharing at reception. Monitoring ties wireless associations to identity logs, so incidents can attribute devices and users. Controller policies can quarantine misbehaving clients and alert on new device enrolments. Exam answers should separate guest convenience from organisational trust by authentication strength and reachable zones. One passphrase for patients and clinicians is a flat network broadcast over radio, with predictable consequences.

## How it works in practice

The clinic separates guest access and hunts the mystery network. The extract below shows the new wireless design recorded after a site survey.

```text
Wireless design extract, clinic
Networks after redesign:
  ClinicGuest: internet only, client isolation on, no path to staff systems
  ClinicStaff: enterprise authentication with certificates, staff VLAN only
  ClinicDevices: certificate devices for approved medical equipment segment
Radio findings:
  Car park survey found rogue network Clinic with stronger signal
  Rogue tracer found switch port in waiting area wall, device removed, port disabled
  Staff access point power reduced near windows, coverage inside retained
Client policy:
  Staff devices refuse open networks and unknown Clinic lookalikes
  Guest passphrase rotates daily and grants no internal reachability
Monitoring: new radio and new device alerts reviewed each week by IT duty lead
```

Separation fixed what encryption alone could not. Guests kept convenient internet access with no internal paths, staff authenticated individually into limited zones, and devices joined a scoped segment. The rogue investigation followed the wired uplink, because radios used for convenience usually plug into something. Power reduction shrank the outside footprint without breaking clinical coverage. For the exam, authenticate per identity for organisational access, treat radio coverage as a boundary, hunt rogue uplinks, and segment guests and devices by reachability. Shared passphrases crossing trust levels fail every time the secret is printed. Reception procedures deserve the same audit attention as controller settings. Printed daily guest codes should never be reused for staff changeover, and old codes must stop working when the welcome sheet changes. Staff who need visitor help can direct guests to the guest network by name without surrendering credentials of their own. Periodic checks should confirm guest clients still cannot resolve internal host names or reach staff segments. Those small reception habits close gaps that technical redesign alone would leave open.

### Comparison

| Wireless population | Authentication strength | Reachable zones |
| --- | --- | --- |
| Guests | Rotating passphrase or portal terms | Internet only with client isolation |
| Staff users | Enterprise certificates per user and device | Role VLANs with application rights only |
| Approved devices | Device certificates and profile checks | Scoped device segment with minimal flows |
| Unknown device | No valid authentication | Quarantine or no association, alert raised |
| Rogue access point | Unauthorised radio on a wired uplink | Remove device, disable port, review logs |

Radio reach crosses walls, so authentication and segmentation must do the work walls cannot. Guest access should never share trust with staff systems.

:::predict Employees authenticate to the corporate wireless network successfully, yet one floor places them in the guest segment. What should the wireless team compare across floors?
Compare the affected access points’ assigned profiles and the role or network assignment returned after authentication. Use a known authorized device and compare the resulting address and permitted services. Successful sign-in does not guarantee correct placement.
:::

:::warning Common pitfalls
- Printing one reception passphrase that also opens staff wireless access.
- Assuming building walls contain radio coverage attackers in car parks can use.
- Ignoring rogue access points plugged into live wall ports for convenience.
- Letting staff devices auto join lookalike evil twin network names.
- Encrypting a flat guest and staff network while leaving reachability unchanged.
:::

:::exam-lens Exam focus
- Use enterprise per identity authentication for organisational wireless networks.
- Survey radio coverage and power treating exterior spill as exposure.
- Detect rogue radios and follow wired uplinks to ports and owners.
- Stop clients auto joining unauthenticated lookalike networks.
- Segment guests, staff and devices by authentication strength and reachable zones.
:::

## Summary

- Wireless security authenticates users and devices before granting network access.
- WPA3 style protections and enterprise authentication replace shared passphrase weakness.
- Radio coverage extends beyond walls, so placement and power shape exposure.
- Rogue access points and evil twin networks mimic trusted signals.
- Wireless segmentation keeps guests, devices and sensitive systems apart.
