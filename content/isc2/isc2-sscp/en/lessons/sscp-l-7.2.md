---
id: sscp-l-7.2
exam: isc2-sscp
exam_version: "exam outline effective October 1, 2025 (English PDF labeled MAR-EXAMS-SSCP-Exam_Outline-English---10012025---FINAL)"
objective_ids: [sscp-7.2]
lang: en
title: "Endpoint device security: hardening, detection and control"
summary: "Endpoint security combines hardening, patching, anti malware, host firewall and encryption. Detection and response tooling observes process behaviour and supports isolation. Application control and least privilege reduce what endpoints can execute. Configuration baselines and compliance checks catch drift across fleets. Lost or stolen endpoints need remote lock, wipe and credential revocation paths."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/83/r1/final
    title: "NIST SP 800-83 Rev. 1, Guide to Malware Incident Prevention and Handling (NIST)"
    checked: 2026-12-10
    expect: ["Guide to Malware Incident Prevention and Handling for Desktops and Laptops"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "NIST SP 800-53 Rev. 5, Security and Privacy Controls (NIST)"
    checked: 2026-12-10
    expect: ["Security and Privacy Controls for Information Systems and Organizations"]
  - url: https://www.cisecurity.org/controls/v8
    title: "CIS Critical Security Controls Version 8 (CIS)"
    checked: 2026-12-10
    expect: ["CIS Critical Security Controls Version 8"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A field engineer laptop misses patching for four months, runs a local administrator account for convenience, and stores client exports without encryption. When the laptop is stolen from a vehicle, the firm cannot say whether data was encrypted, which accounts must rotate, or whether remote wipe will reach a powered off device. This lesson builds endpoint security as a managed lifecycle: baseline hardening at issue, continuous protection and detection during use, compliant checks throughout, and decisive loss procedures.
:::

## What you need to know

### Baseline hardening at issue

Endpoints should arrive hardened rather than repaired later. Standard images disable unused services, enforce disk encryption with managed recovery keys, configure host firewalls, require screen lock, remove standing local administrator rights where feasible, and apply current patches before first data touches the device. Unique device certificates support network admission, and inventory registration binds serial number to custodian. User training at issue covers reporting loss immediately, because MDM and EDR powers depend on fast notification. Baseline compliance checks verify settings continuously instead of trusting the build day. Exam stems about laptops accumulating years of convenience changes point back to image discipline. Issue right, record ownership, and let policy drift alerts catch later deviations. A trusted device is a maintained device, not a purchased one.

### Protective and detective endpoint controls

Layered endpoint controls guard different moments. Patching removes known flaws. Anti malware and endpoint detection platforms watch process behaviour, file writes and network connections, alerting and isolating suspect hosts. Application control restricts which programs may run, blunting loaders and living off trusted tools misuse. Host firewalls limit inbound and peer paths between laptops. Browser and script controls reduce attachment execution paths. Encryption protects data at rest if devices are lost. Central management makes fleet policy consistent and reports coverage gaps such as disabled sensors. Attackers target agents first, so tamper protection and health alerts matter. Exam answers layer prevention, detection and response on the endpoint rather than relying on gateway controls alone. Coverage metrics should show enrolled, healthy and compliant devices separately, because each gap tells a different story.

### Least privilege and user behaviour on endpoints

Users need enough rights to work and little enough to limit harm. Standard accounts with temporary elevation through approval replace permanent local administration. Script execution policies, macro settings and removable media rules shape daily risk without constant friction. Personal cloud storage and unmanaged sharing paths need sanctioned alternatives, or client data migrates to places monitoring cannot see. Usability still matters: controls that break field work teach bypass habits. Pilots with real users, clear elevation paths and fast help desk support keep policy alive. Training should teach concrete reporting steps for loss, phishing clicks and odd popups, rehearsing the minutes that decide containment. Exam stems mentioning shared local admin passwords or engineers storing exports locally point to privilege and data path design. Fix the working method, not only the user.

### Compliance, loss response and retirement

Compliance programmes compare fleets against baselines on schedules and after changes. Non compliant devices facing sensitive data move to restricted network segments until fixed. Patch ageing, encryption state, agent health and firewall status feed risk decisions. Loss response rehearses remote lock and selective wipe, credential revocation, session termination and physical recovery steps, with the honest limit that powered off devices cannot receive commands until they reconnect or check in under policy. Stolen device incidents rotate secrets the device held and review accessible systems by authentication logs. Retirement sanitises drives, removes certificates and licences, and closes inventory rows with evidence. Exam answers should sequence notification, containment, credential duties and data classification when a device disappears. A wipe button without revocation and inventory closure is theatre.

## How it works in practice

The firm audits the field fleet against the endpoint baseline. The extract below shows a compliance check pattern and the loss drill steps.

```text
Endpoint baseline check extract, field laptops
Checks from management console:
  Disk encryption on: 96 percent, 3 devices restricted until fixed
  Agent health reporting: 98 percent, silent devices assigned owners this week
  Patch age over 30 days on sensitive roles: list sent to team leads
  Local administrator standing rights: removed, elevation by ticket with expiry
Loss drill recorded steps:
  1. Custodian reports loss to duty desk, ticket opened with device and data class
  2. Account sessions revoked, VPN certificate suspended, remote lock queued
  3. Client data exposure assessed from classification and encryption state
  4. Replacement issued only after baseline checks pass, old record closed on return or wipe proof
```

Compliance turned anecdotes about one laptop into fleet facts with owners and actions. Restricting non compliant devices protected sensitive work without pretending perfect enforcement. The loss drill exposed the honest sequence: notification triggers revocation and data assessment, while wipe remains one tool among several and may wait for connectivity. For the exam, build endpoints from hardened images, layer prevention with detection and response, keep users on standard rights with usable elevation, monitor compliance continuously, and rehearse loss through revocation and classification. Device trust is a maintained state with evidence. Fleet reporting should separate enrolled devices from compliant and healthy devices, because each state needs a different owner action. A device can be enrolled yet unpatched, patched yet silent, or healthy yet carrying standing administrator rights. Splitting those states in the weekly report stops averages hiding the riskiest subgroup. Team leads receive device lists for their people, while platform owners fix sensor outages centrally. That division keeps accountability close to the user without asking supervisors to debug agents. Closure of each exception needs evidence of restored compliance, not a verbal assurance at a team meeting.

### Comparison

| Endpoint control | Moment it protects | Fleet evidence |
| --- | --- | --- |
| Hardened image and encryption | Issue and daily use | Baseline compliance percentage by device group |
| Patching and application control | Exploit and execution attempts | Patch age and blocked execution reports |
| Endpoint detection and response | Suspicious behaviour after arrival | Agent health, isolation actions and alert queues |
| Least privilege | Misuse and stolen sessions | Standing admin count trending toward zero |
| Loss procedures | Theft or disappearance | Drill timings for revocation, lock and wipe queue |

Endpoints are trusted through maintained baselines, layered protection, usable privilege paths and rehearsed loss response with revocation evidence.

:::predict A console reports a successful policy deployment to 400 laptops. Only 371 devices have checked in since the update. How many devices have confirmed the new settings?
At most 371 could have reported their effective settings since deployment. Inspect the actual values and policy revision in those reports. Treat the other 29 as unverified, assign follow-up and compare again after they reconnect. A successful distribution task is distinct from verified enforcement.
:::

```oca-lab
{
  "id": "sscp-7.2-review",
  "type": "branch",
  "title": "Review endpoint compliance",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A laptop reports yesterday’s policy version after its latest check-in. What should the administrator verify?",
      "choices": [
        {
          "label": "Compare its assigned group and effective policy with the approved rollout.",
          "verdict": "best",
          "outcome": "The review distinguishes targeting from delivery.",
          "explain": "A device can check in while receiving a different profile.",
          "next": "second"
        },
        {
          "label": "Mark the laptop compliant because it contacted the console.",
          "verdict": "avoid",
          "outcome": "The old policy remains in effect.",
          "explain": "Recent contact does not prove that the correct version applied."
        }
      ]
    },
    "second": {
      "prompt": "The assignment is corrected. Which evidence supports closure?",
      "choices": [
        {
          "label": "Use the assignment ticket alone.",
          "verdict": "avoid",
          "outcome": "The actual settings remain unknown.",
          "explain": "The ticket describes intent without verifying the result."
        },
        {
          "label": "Request a fresh report showing the approved revision and required settings.",
          "verdict": "best",
          "outcome": "The device confirms enforcement.",
          "explain": "The result comes from the endpoint after the change."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Issuing laptops with standing local administrator rights for convenience.
- Trusting encryption state from purchase records without continuous compliance checks.
- Letting silent endpoint agents stay uninvestigated across the fleet.
- Promising remote wipe as the whole loss response without revocation steps.
- Retiring devices without sanitisation, certificate removal and inventory closure.
:::

:::exam-lens Exam focus
- Issue endpoints from hardened encrypted images registered to custodians.
- Layer patching, anti malware, detection response, application control and host firewall.
- Replace standing administrator rights with approved temporary elevation paths.
- Monitor fleet compliance for encryption, patch age, agent health and drift.
- Rehearse loss response through notification, revocation, lock, wipe and assessment.
:::

## Summary

- Endpoint security combines hardening, patching, anti malware, host firewall and encryption.
- Detection and response tooling observes process behaviour and supports isolation.
- Application control and least privilege reduce what endpoints can execute.
- Configuration baselines and compliance checks catch drift across fleets.
- Lost or stolen endpoints need remote lock, wipe and credential revocation paths.
