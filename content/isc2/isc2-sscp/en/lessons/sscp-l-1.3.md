---
id: sscp-l-1.3
exam: isc2-sscp
exam_version: "exam outline effective October 1, 2025 (English PDF labeled MAR-EXAMS-SSCP-Exam_Outline-English---10012025---FINAL)"
objective_ids: [sscp-1.3]
lang: en
title: "Security controls: categories, types and selection"
summary: "Controls are selected to reduce risk to an acceptable level for a specific asset. Categories describe purpose: preventive, detective, corrective, deterrent, recovery and compensating. Types describe implementation: technical, administrative, physical and logical. A compensating control offsets a missing control while a permanent fix is built. Control selection weighs effectiveness, cost, usability and coverage of the attack path."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "NIST SP 800-53 Rev. 5, Security and Privacy Controls (NIST)"
    checked: 2026-12-10
    expect: ["Security and Privacy Controls for Information Systems and Organizations"]
  - url: https://csrc.nist.gov/projects/cybersecurity-framework
    title: "NIST Cybersecurity Framework (NIST)"
    checked: 2026-12-10
    expect: ["Cybersecurity Framework"]
  - url: https://csrc.nist.gov/glossary/term/access_control
    title: "NIST glossary, access control (NIST)"
    checked: 2026-12-10
    expect: ["access control"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A small retailer must protect card payment data on a computer that also runs the shop inventory system. The payment software vendor forbids changes to that computer, so the usual patching and monitoring tools cannot be installed on it. The owner asks the practitioner to choose controls that still reduce risk, document why each control was chosen, and tell the assessor which gaps remain open. This lesson covers the vocabulary assessors use, preventive, detective, corrective, deterrent, recovery and compensating controls, across technical, administrative and physical types, so the retailer can build a defensible set rather than buying a single product.
:::

## What you need to know

### Categories by purpose

Control categories describe what the control does in the life of an incident. Preventive controls stop the attempt, such as authentication before access or a firewall rule that blocks a port. Detective controls reveal the attempt or the breach, such as log monitoring, intrusion detection or a reconciliation check. Corrective controls repair damage after detection, such as restoring a file from backup or fixing a permission error. Deterrent controls discourage the attempt, such as warning banners, lighting and visible cameras, though they rarely stop a determined actor alone. Recovery controls restore service and data after a serious event. Compensating controls offset a missing or impractical control, for example network isolation and transaction monitoring around a machine that cannot accept the standard agent. Strong designs combine categories in sequence: prevent what you can, detect what gets through, correct quickly, and recover fully. Exam stems often ask which category a named measure belongs to, so anchor each example to its verb: stop, reveal, repair, discourage or restore.

### Types by implementation

Control types describe how the measure is implemented. Technical controls use systems and software: firewalls, encryption, access lists, authentication and automatic patching. Administrative controls use people and process: policies, standards, training, background checks and incident procedures. Physical controls use the built environment: locks, badges, fences, guards and cameras. A single goal usually needs all three types. Card data protection needs a technical rule for network paths, an administrative rule for who may handle cards and how incidents are reported, and physical control of the room holding the payment computer. Exam writers exploit type confusion by offering a technical fix for a people problem, such as buying filtering software when staff are sharing passwords. The reverse error also appears: writing a policy when an automated technical block would reliably stop the harmful action. Match the type to the failure mode. Human error and misuse need process and training plus technical guardrails, while network probes need technical rules plus monitoring.

### Selecting controls against risk

Control selection starts from assets and risk, not from a product catalogue. List the valuable assets, the credible threats against them, and the weaknesses an attacker or accident could use. Then choose controls that break the likely paths, in priority order, at a cost the organisation can sustain. A web server exposed to the internet needs patching, hardened configuration, input validation in the application, logging and a tested restore, because each layer covers a different path. An internal projector needs far less. Effectiveness matters more than fashion: a simple permission fix that removes write access from students beats an expensive monitoring platform that only watches the damage happen. Cost includes staff time, false alarms, user friction and maintenance, not only licence price. Review ratings help compare options, but the practitioner must still ask whether the control covers this asset, this threat and this weakness. When resources force a choice, fund the control that removes the highest ranked path first, and record the remaining risk honestly.

### Compensating controls and residual risk

A compensating control reduces risk when the preferred control cannot be applied directly. The retailer payment computer cannot take the monitoring agent, so isolation on its own network segment, strict firewall rules to the payment processor only, physical room control and daily transaction reconciliation together offset part of the gap. Compensating controls are judged by whether they address the same risk, not by whether they look similar to the missing control. They also need an owner, a review date and a plan to fix the root limitation where possible. After controls are applied, some risk remains. That remainder is residual risk, and a named authority must accept it knowingly or fund more work. Accepting risk silently by ignoring a finding is not the same act. In exam stems, look for who accepted the risk and whether the compensating set covers the same path. An answer that claims no risk remains after compensating controls, or that accepts risk without authority, should lose.

## How it works in practice

The practitioner builds a one page control matrix for the payment computer. Each row names the path, the control category and type, and the evidence the assessor can inspect.

```text
Control matrix extract, shop payment computer
Path: internet to payment computer
  Preventive technical: firewall allows traffic from processor address only
  Detective administrative: daily transaction totals reconciled by owner
Path: staff misuse or theft of card data
  Preventive administrative: handling procedure, no card numbers on paper
  Physical: payment room locked, key list reviewed monthly
  Deterrent: sign at door states customer area is monitored
Path: malware on payment computer
  Compensating: isolated segment, no general web browsing, vendor patch window monthly
  Corrective: restore image kept offline, tested quarterly
Residual risk accepted by owner: agent cannot run on this host, review in 6 months
```

The matrix shows why category and type both matter. Firewall rules prevent, reconciliation detects, the restore image corrects, and signage deters, while locks and procedures cover the people side that software cannot reach. The compensating rows are honest about the missing agent and pair isolation with process checks, which is exactly what an assessor wants to see. Notice the review date on residual risk. Compensating arrangements drift as networks and software change, so acceptance without a date becomes forgotten risk. For the exam, sort each option by verb and by implementation before judging it. Then ask whether the set covers the whole path in the stem, including detection and recovery, and whether any remaining risk has a named owner.

### Comparison

| Category | Verb | Shop example |
| --- | --- | --- |
| Preventive | Stop the attempt | Firewall rule permits processor traffic only |
| Detective | Reveal the attempt or breach | Daily transaction reconciliation by the owner |
| Corrective | Repair the damage | Offline restore image after a bad update |
| Deterrent | Discourage the attempt | Door sign and visible camera at the entrance |
| Compensating | Offset a missing control | Isolated segment where the standard agent cannot run |
| Recovery | Restore service and data | Tested backup restore to a spare computer |

Sort by verb first, then by implementation. A policy that reveals misuse is detective and administrative, while a camera that discourages theft is deterrent and physical.

:::predict A door sensor sends an alert after entry. The assessor asks for a control that stops admission without a valid badge. Does the existing sensor meet that requirement?
The sensor detects entry. The requirement concerns prevention at the door, so verify how the badge reader and lock enforce admission. Retain the alert as a separate means of detecting unexpected entry.
:::

:::warning Common pitfalls
- Calling every control preventive when logging and monitoring are detective by purpose.
- Offering a technical product for a training or staffing problem, or the reverse.
- Claiming compensating controls remove risk entirely instead of reducing a named residual.
- Accepting residual risk by silence, with no authority, owner or review date.
- Funding the most visible control while the highest ranked attack path stays open.
:::

:::exam-lens Exam focus
- Classify controls by purpose using the verbs stop, reveal, repair, discourage and restore.
- Classify controls as technical, administrative or physical implementation types.
- Select controls from asset value, threat and weakness, weighing cost and usability.
- Judge compensating controls by whether they cover the same risk path.
- Distinguish formal risk acceptance with an owner from ignoring a finding.
:::

## Summary

- Controls are selected to reduce risk to an acceptable level for a specific asset.
- Categories describe purpose: preventive, detective, corrective, deterrent, recovery and compensating.
- Types describe implementation: technical, administrative, physical and logical.
- A compensating control offsets a missing control while a permanent fix is built.
- Control selection weighs effectiveness, cost, usability and coverage of the attack path.
