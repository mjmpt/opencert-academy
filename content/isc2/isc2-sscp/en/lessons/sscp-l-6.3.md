---
id: sscp-l-6.3
exam: isc2-sscp
exam_version: "exam outline effective October 1, 2025 (English PDF labeled MAR-EXAMS-SSCP-Exam_Outline-English---10012025---FINAL)"
objective_ids: [sscp-6.3]
lang: en
title: "Network access control: ACLs, segmentation and admission"
summary: "Network access control decides which devices and users may communicate, where and when. ACLs filter traffic by address, port and protocol at defined enforcement points. Segmentation limits blast radius by separating zones with different trust levels. 802.1X style admission authenticates devices before granting network access. Rules need owners, reviews, logging and tests like any other security control."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/41/r1/final
    title: "NIST SP 800-41 Rev. 1, Guidelines on Firewalls and Firewall Policy (NIST)"
    checked: 2026-12-10
    expect: ["Guidelines on Firewalls and Firewall Policy"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "NIST SP 800-53 Rev. 5, Security and Privacy Controls (NIST)"
    checked: 2026-12-10
    expect: ["Security and Privacy Controls for Information Systems and Organizations"]
  - url: https://www.rfc-editor.org/rfc/rfc2865.txt
    title: "RFC 2865, RADIUS (IETF)"
    checked: 2026-12-10
    expect: ["Remote Authentication Dial In User Service (RADIUS)"]
  - url: https://www.rfc-editor.org/rfc/rfc3748.txt
    title: "RFC 3748, Extensible Authentication Protocol (IETF)"
    checked: 2026-12-10
    expect: ["Extensible Authentication Protocol (EAP)"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A school network lets every classroom laptop reach the finance server because they share one flat network, and a contractor plugs in a personal laptop in a corridor socket to test a printer. The network manager wants rules that keep teaching devices useful, keep finance isolated, and stop unknown devices from joining freely. This lesson covers access control at network scale: traffic filtering, segmentation, authenticated admission and the reviews that keep rules honest.
:::

## What you need to know

### Filtering with access control lists

Access control lists, usually shortened to ACLs, permit or deny packets by fields such as source and destination address, protocol and port. Stateless router ACLs judge each packet independently, while stateful firewalls track connections and admit return traffic for established sessions. Placement matters as much as syntax. Filters belong at trust boundaries: internet edge, zone crossings, server segments and remote access entry points. Last match deny behaviour means rule order decides outcomes, and broad permit lines placed early quietly nullify careful denies below. Logging ACL hits on deny rules reveals scans and misaddressed legitimate traffic, though verbose logging needs capacity planning. IPv6 filters must cover the same boundaries with equivalent discipline rather than assuming obscurity. Exam stems test rule order, placement and statefulness. A correct rule in the wrong place protects nothing, and a permitted return path that ignores connection state widens exposure. Name the boundary, the direction and the match logic before endorsing any rule set.

### Segmentation and zones

Segmentation divides networks into zones with different trust and rules, so compromise in one area cannot freely roam everywhere. Common zones separate internet, public services, user workstations, servers, management interfaces and sensitive data stores. VLANs provide layer two separation, firewalls enforce layer three and above policy between zones, and routing controls limit which zones can even attempt contact. Microsegmentation extends the idea toward individual workloads in cloud and data centre environments. Flat networks fail audits and incident containment alike because one infected laptop can probe every server. Segmentation design starts from data flows: who must talk to whom, on which ports, initiated from which side. Rules outside that map are closed by default. Management networks need the strictest paths, with jump hosts and recorded sessions. Exam stems describing printers reaching payroll servers or guests reaching databases point to missing segmentation. The remedy is zone design with default deny between zones, not broader monitoring of a flat network.

### Authenticated admission and NAC

Network admission control decides whether a device may join before worrying about traffic rules. Wired and wireless 802.1X authentication uses an authenticator switch or access point, a supplicant on the device, and a RADIUS authentication service applying policy. Successful authentication can place the device in the right VLAN, apply posture checks for patch state or encryption, and record identity for logs. Failed or absent authentication lands in a remediation or guest segment with minimal reachability, or no access at all. Certificates for device and user authentication resist credential sharing better than passwords alone. Exceptions for printers, phones and legacy devices need profiling, scoped segments and review dates, because exception ports become the favourite plug in point. Exam stems about unknown laptops gaining full access point to admission failure. Choose authenticated admission with quarantine paths over password protected network names, which authenticate nothing about the device.

### Rule lifecycle and review

Access rules decay as applications, staff and threats change. Each rule needs a business owner, a purpose tied to a data flow, creation and review dates, and logging to show real use. Periodic reviews remove rules with no hits, widened rules created during incidents, and temporary openings past expiry. Change testing uses representative traffic and denied case checks, because a rule can look right while return path state or an early permit defeats it. Documentation maps zones and flows for auditors and new administrators. Monitoring watches denied spikes that signal broken legitimate paths attackers hide behind, plus allowed traffic that should never cross zones. Exam answers should pair technical rules with lifecycle discipline: request, approval, implementation, test, log review and expiry. Static rule sets in changing organisations become archaeology with enforcement powers. The best network access design is boring, mapped, tested and pruned.

## How it works in practice

The school implements zones and admission. The extract below shows a router style filter pattern and the admission decisions recorded.

```text
Zone filter pattern, school network, illustrative router syntax
Zone map: internet -> web DMZ -> staff VLAN -> finance VLAN -> management jump host
Deny finance access from staff and classroom zones except through approved application server.
Allow outbound web from staff VLAN on tcp 443 only.
Deny inbound connections to finance VLAN from classroom zone on all ports.
Log denied attempts at zone boundaries for review each week.
Admission decisions from 802.1X style switch ports:
  Staff laptop with valid certificate: staff VLAN, normal rules
  Unknown laptop no certificate: quarantine VLAN, help desk ticket only
  Printer profile matched by vendor and port: printer VLAN, print ports only
  Corridor socket with moved staff laptop: certificate valid, staff VLAN, event logged
```

Zones bounded the blast radius before admission checked identity. Classroom devices lost any path to finance, staff gained only the flows their duties need, and unknown devices landed in quarantine where help is available without network reach. Rule review and deny logging close the lifecycle, showing which rules earn their keep. For the exam, start from data flows, place stateful filtering at boundaries, segment by trust, authenticate devices before admission, and prune rules with owners and expiry. A flat network with heroic monitoring is a containment failure waiting for its incident report.

### Comparison

| Mechanism | Decision point | School example |
| --- | --- | --- |
| ACL and firewall rules | Packets crossing a boundary | Classroom zone denied all paths to finance |
| Segmentation | Zone membership by function and trust | Staff, classroom, finance and management zones |
| 802.1X admission | Device joining wired or wireless network | Certificate device to staff, unknown to quarantine |
| Posture based access | Device health checks at admission | Unpatched device directed to remediation segment |
| Rule review | Periodic pruning by owner and use | Unused and expired openings removed quarterly |

Segment first by trust, filter at boundaries with stateful rules, and authenticate before admission. Every rule needs an owner, test evidence and a review date.

:::predict A guest device receives a valid address and can browse public sites. It can also open an internal payroll page. Which control should the operator verify?
Review the effective segmentation policy between the guest network and internal applications. Successful address assignment confirms connectivity, while the payroll result contradicts the intended access boundary.
:::

```oca-lab
{
  "id": "sscp-6.3-review",
  "type": "branch",
  "title": "Verify a guest network change",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "The approved design permits public browsing and denies internal application access. What should the acceptance test include?",
      "choices": [
        {
          "label": "Use an authorized guest test device to verify browsing and denial at a designated internal test service.",
          "verdict": "best",
          "outcome": "The test checks both requirements.",
          "explain": "A positive test alone cannot establish that the internal boundary holds.",
          "next": "second"
        },
        {
          "label": "Confirm only that the device receives an address.",
          "verdict": "avoid",
          "outcome": "The application boundary remains untested.",
          "explain": "Address assignment says nothing about the destination policy."
        }
      ]
    },
    "second": {
      "prompt": "The internal test is denied but the guest portal now fails. Can the change be signed off?",
      "choices": [
        {
          "label": "Approve the change because internal access is blocked.",
          "verdict": "avoid",
          "outcome": "Guests still cannot complete admission.",
          "explain": "The denial satisfies only one part of the design."
        },
        {
          "label": "Keep it open and review the portal dependency with the network owner.",
          "verdict": "best",
          "outcome": "The service regression is tracked.",
          "explain": "The guest workflow must still work under the approved restrictions."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Running one flat network where classroom devices can probe finance servers freely.
- Placing correct rules at the wrong boundary or after broad permits that match first.
- Letting unknown devices join by plugging into live ports without authentication.
- Creating permanent exception ports for printers and legacy devices with no scope.
- Keeping incident era openings forever because nobody reviews rule use and expiry.
:::

:::exam-lens Exam focus
- Place ACLs and stateful filtering at trust boundaries with correct order and logging.
- Design zones from data flows with default deny between different trust levels.
- Authenticate devices with 802.1X style admission and quarantine failures.
- Scope exception devices by profile to minimal segments with review dates.
- Review, test and prune rules by owner, purpose, hits and expiry.
:::

## Summary

- Network access control decides which devices and users may communicate, where and when.
- ACLs filter traffic by address, port and protocol at defined enforcement points.
- Segmentation limits blast radius by separating zones with different trust levels.
- 802.1X style admission authenticates devices before granting network access.
- Rules need owners, reviews, logging and tests like any other security control.
