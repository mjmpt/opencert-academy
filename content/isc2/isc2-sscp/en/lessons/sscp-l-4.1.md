---
id: sscp-l-4.1
exam: isc2-sscp
exam_version: "exam outline effective October 1, 2025 (English PDF labeled MAR-EXAMS-SSCP-Exam_Outline-English---10012025---FINAL)"
objective_ids: [sscp-4.1]
lang: en
title: "Incident response lifecycle: prepare, detect, contain, eradicate, recover"
summary: "Preparation decides roles, playbooks and evidence duties before the first incident. Detection and analysis turn alerts into a declared incident with severity and scope. Containment limits harm while preserving evidence needed for eradication. Eradication removes the cause, and recovery restores service with monitoring heightened. Lessons learned close the loop into controls, detections and training."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/61/r2/final
    title: "NIST SP 800-61 Rev. 2, Computer Security Incident Handling Guide (NIST)"
    checked: 2026-12-10
    expect: ["Computer Security Incident Handling Guide"]
  - url: https://csrc.nist.gov/pubs/sp/800/86/final
    title: "NIST SP 800-86, Guide to Integrating Forensic Techniques into Incident Response (NIST)"
    checked: 2026-12-10
    expect: ["Guide to Integrating Forensic Techniques into Incident Response"]
  - url: https://csrc.nist.gov/pubs/sp/800/184/final
    title: "NIST SP 800-184, Guide for Cybersecurity Event Recovery (NIST)"
    checked: 2026-12-10
    expect: ["Guide for Cybersecurity Event Recovery"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
At 09:10 the help desk reports that several staff cannot open shared files and filenames carry an unfamiliar suffix. By 09:25 the duty analyst suspects ransomware, executives ask for instant restoration, and a well meaning administrator proposes wiping the first infected server before anyone captures logs. The incident lead must sequence containment, evidence preservation, communication and recovery decisions under pressure. This lesson walks the lifecycle phases with that clock running, so speed never destroys the knowledge needed to recover safely.
:::

## What you need to know

### Preparation before anything breaks

Preparation is the phase organisations buy in calm weather. It assigns incident roles such as lead, communications, technical responders and legal liaison, with deputies for nights and holidays. Playbooks rehearse common scenarios: ransomware, account compromise, data leak, denial of service and lost device. Tooling prepares in parallel: log forwarding off hosts, endpoint isolation capability, out of band communication channels in case email is compromised, and offline backups whose restore has been tested. Contact lists, contract support numbers and evidence handling rules are printed where responders can reach them when networks are down. Exercises expose gaps while they are cheap. Exam stems about incidents starting in chaos usually point back to missing preparation. The correct investment is roles, rehearsed playbooks, tested backups and communication paths decided before the alert, because improvisation during harm spends the scarcest resource, which is clear thinking.

### Detection, analysis and declaration

Detection surfaces candidate events through monitoring, user reports and partner warnings. Analysis decides whether an event is an incident, how severe it is, and what scope evidence suggests. Declaration activates roles and authority: the lead can isolate systems, pause services, notify executives and engage legal counsel or regulators within defined clocks. Severity weighs impact on people, services and data, plus speed of spread. Ransomware spreading across file servers scores high even before encryption completes, because delay multiplies harm. Analysis also preserves the first evidence set: timestamps, affected hosts, accounts involved, indicators seen and actions already taken by well meaning staff. Good leads freeze the scene enough to learn, while containing spread enough to protect. Exam options that jump straight to rebuilding skip declaration authority and scope, so later decisions rest on guesses. Declare with a severity rationale, then act within the authority that declaration grants.

### Containment, eradication and recovery

Containment limits further harm while preserving evidence. Short term containment might isolate hosts, disable compromised accounts and block indicator addresses, accepting service pain. Long term containment keeps business running on clean segments while infected areas are rebuilt. Eradication removes the cause: malware cleared or hosts rebuilt, attacker accounts and persistence removed, vulnerable entry patched, and credentials rotated where exposure is suspected. Wiping before evidence capture destroys the knowledge eradication needs, including entry point and persistence mechanisms that survive a partial rebuild. Recovery restores service in stages, often to clean segments first, with heightened monitoring because attackers may return. Restoring from backups requires confidence the backups predate compromise and have been scanned. Each phase can loop: recovery monitoring that finds reinfection returns the incident to containment. Exam stems test sequencing ruthlessly. Evidence before wipe, cause removal before restore, and monitoring after restore are the order that survives scrutiny.

### Communication, lessons and closure

Incidents fail socially before they fail technically. Stakeholders need timely, honest updates: what is known, what is unknown, what services are affected and when the next update arrives. Legal and regulatory duties may impose notification clocks for personal data breaches, owned by counsel with technical facts from responders. Customers and staff receive guidance that prevents secondary harm, such as phishing warnings impersonating IT during the event. Closure requires eradication confirmation, recovery verification, evidence retention for investigation or insurance, and a lessons learned review that produces owned actions: patch process fixes, detection additions, training changes and playbook updates. Blameless review does not mean consequence free. It means facts first, system fixes assigned, and deliberate misconduct handled through proper channels. Exam answers should include communication cadence, notification ownership and a lessons loop. Technical heroics without stakeholder control recreate the confusion that slowed the response.

## How it works in practice

The ransomware response is logged by phase. The extract below shows the first two hours with evidence duties preserved.

```text
Incident timeline, shared file encryption reports
09:10 Detection: help desk reports locked files and renamed documents on shares
09:18 Analysis: 3 workstations show encryption behaviour, server shares affected
09:25 Declaration: severity 1, incident lead authorised isolation and comms
09:31 Containment: affected hosts isolated, compromised service account disabled
  Evidence preserved: memory notes, file lists, firewall and auth logs forwarded
09:47 Eradication planning: entry point hunt across VPN and email logs underway
  No hosts wiped yet, disk images started for the first infected workstation
10:05 Communication: staff told to avoid shares, executives briefed, next update 11:00
10:40 Recovery preparation: backup from two days earlier verified clean in lab
Lessons review scheduled within 5 working days, actions to be owned and dated
```

Sequence protected both service and knowledge. Isolation stopped spread within minutes of declaration, while imaging and log forwarding preserved the entry point evidence that a hasty wipe would have erased. Recovery preparation used an older verified backup, because the newest backup might contain encrypted or compromised data. Communication cadence replaced rumour with scheduled facts. For the exam, walk phases in order and refuse options that rebuild before eradication, restore before verifying backup cleanliness, or close without lessons and notifications. Speed matters inside the sequence, not instead of it.

### Comparison

| Phase | Decisions made | Evidence preserved |
| --- | --- | --- |
| Preparation | Roles, playbooks, backups and contacts ready | Exercise records and tested restore proof |
| Detection and analysis | Incident declared with severity and scope | First timestamps, hosts, accounts and indicators |
| Containment | Spread limited, business protected where possible | Isolation actions logged before wiping anything |
| Eradication | Cause removed, persistence and entry closed | Images and logs showing removal verification |
| Recovery | Service restored in stages with monitoring | Clean backup proof and post restore watch results |

Order is evidence, then containment, then cause removal, then staged recovery. Communication and lessons run through every phase, owned from the start.

:::predict A service has been restored from a clean image. The incident log contains no validation by the business owner and monitoring has been suspended during the rebuild. Is recovery complete?
Resume monitoring and verify the service with representative business transactions before closure. Confirm the original symptoms have stopped and the corrective action remains in place. Record the service owner’s acceptance and schedule a review of the response. A successful boot confirms only that the image starts.
:::

```oca-lab
{
  "id": "sscp-4.1-review",
  "type": "branch",
  "title": "Return a service to operation",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "The rebuilt application answers a health check, but a synthetic order fails at payment. Which decision is supported?",
      "choices": [
        {
          "label": "Keep recovery open and trace the payment dependency with its owner.",
          "verdict": "best",
          "outcome": "The failed transaction stays visible.",
          "explain": "Reachability does not establish that the business process works.",
          "next": "second"
        },
        {
          "label": "Declare full recovery based on the application health check.",
          "verdict": "avoid",
          "outcome": "The status report overstates service availability.",
          "explain": "Customers still cannot complete the transaction."
        }
      ]
    },
    "second": {
      "prompt": "An approved configuration correction restores payment. What belongs in the handoff?",
      "choices": [
        {
          "label": "Retain only the time the server restarted.",
          "verdict": "avoid",
          "outcome": "The recovery evidence is incomplete.",
          "explain": "The payment correction happened after the restart."
        },
        {
          "label": "Record the test order result, monitoring interval and owner acceptance.",
          "verdict": "best",
          "outcome": "The next shift can verify the recovery decision.",
          "explain": "The record links the correction to observed service behavior."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Wiping the first infected host before capturing logs, images or entry point evidence.
- Restoring from the newest backup without proving it predates compromise and is clean.
- Skipping declaration so isolation and notification decisions lack authority.
- Letting executives or rumour set the pace while responders improvise without phases.
- Closing after recovery with no lessons actions feeding controls and training.
:::

:::exam-lens Exam focus
- Prepare roles, playbooks, out of band comms and tested backups before incidents.
- Declare incidents with severity rationale granting containment authority.
- Contain spread while preserving evidence, then eradicate cause and persistence.
- Recover in stages from verified clean backups with heightened monitoring.
- Communicate on a cadence, meet notification duties and run lessons learned.
:::

## Summary

- Preparation decides roles, playbooks and evidence duties before the first incident.
- Detection and analysis turn alerts into a declared incident with severity and scope.
- Containment limits harm while preserving evidence needed for eradication.
- Eradication removes the cause, and recovery restores service with monitoring heightened.
- Lessons learned close the loop into controls, detections and training.
