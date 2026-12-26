---
id: sscp-l-4.2
exam: isc2-sscp
exam_version: "exam outline effective October 1, 2025 (English PDF labeled MAR-EXAMS-SSCP-Exam_Outline-English---10012025---FINAL)"
objective_ids: [sscp-4.2]
lang: en
title: "Forensic investigations and evidence handling"
summary: "Forensics preserves evidence so findings survive legal, HR and insurance scrutiny. Order of volatility decides what is captured first, from memory before disk images. Chain of custody records every handler, action and transfer of evidence items. Hash verification proves copies match originals when checks are recorded. Analysis separates proven facts from inference and states limits clearly."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/86/final
    title: "NIST SP 800-86, Guide to Integrating Forensic Techniques into Incident Response (NIST)"
    checked: 2026-12-10
    expect: ["Guide to Integrating Forensic Techniques into Incident Response"]
  - url: https://csrc.nist.gov/pubs/sp/800/61/r2/final
    title: "NIST SP 800-61 Rev. 2, Computer Security Incident Handling Guide (NIST)"
    checked: 2026-12-10
    expect: ["Computer Security Incident Handling Guide"]
  - url: https://csrc.nist.gov/pubs/sp/800/92/final
    title: "NIST SP 800-92, Guide to Computer Security Log Management (NIST)"
    checked: 2026-12-10
    expect: ["Guide to Computer Security Log Management"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A workstation used by a dismissed contractor must be examined after finance finds unauthorised payment changes. The manager wants the machine wiped and reissued by Friday, while HR and legal need to know what the contractor accessed and whether customer data was taken. The examiner must protect evidence, answer factual questions within authority, and produce a report both sides can rely on. This lesson covers forensic principles that keep an internal investigation credible: volatility order, custody records, verification hashes and careful reporting.
:::

## What you need to know

### Purpose, authority and scope

Forensic investigation answers defined questions about past events using preserved evidence. Authority comes from employment policy, contracts, court orders or consent, and scope limits which systems, accounts and data may be examined. Modern forensic practice integrates with incident response, so responders capture volatile evidence before containment destroys it. Legal privilege and employee privacy rules shape what may be collected and who may see results, especially across jurisdictions. The examiner role is neutral: establish facts, preserve originals, document methods so another examiner could repeat the work, and state limits where evidence was unavailable or altered. Internal investigations often support HR processes, insurance claims or regulator questions without becoming criminal cases. Exam stems test scope discipline with requests to search personal accounts, read unrelated files or hand raw images to managers. Correct answers hold the agreed scope, protect unrelated private material encountered incidentally, and route legal questions to counsel.

### Order of volatility and acquisition

Evidence decays at different rates, called order of volatility. Network connections, memory contents and running processes vanish on reboot or power loss. Disk files persist longer but change as systems write logs and temp data. The examiner captures the most volatile items first: live memory and network state where lawful and safe, then disk images through write blockers or verified imaging methods, then logs already preserved centrally. Photographing screens, noting running processes and recording system time offsets help later correlation. Working copies are made from originals, and analysis happens on copies so originals stay pristine. Hashing at acquisition and at each verification point proves copies match originals, with values recorded in custody notes. Practitioners who reboot a suspect machine to install tools have destroyed the first layer of evidence. Exam options should respect volatility order and acquisition verification. Speed matters, but captured speedily in the right order beats a perfect image of a rebooted empty memory.

### Chain of custody and handling

Chain of custody is the documented life of an evidence item from seizure or receipt through storage, analysis and return or disposal. Each entry records item identifiers, hash values where applicable, who held the item, when, why they accessed it and where it was stored. Tamper evident packaging, locked storage and access logs support the paper trail. Breaks in custody do not always destroy an investigation, but they invite challenge that evidence was altered or swapped, weakening HR, legal and insurance outcomes. Digital handling mirrors physical discipline: central log preservation before rotation, read only analysis copies, time synchronisation notes, and tool versions recorded in the report. Personal data in evidence needs minimisation, access limits and retention under legal guidance. Exam stems plant custody gaps casually, such as a drive passed hand to hand over a weekend with no record. The fix is a custody log started at collection, not reconstructed from memory later.

### Analysis and reporting

Analysis examines copies for artefacts relevant to the agreed questions: account use, file access and creation, program execution, network connections, deleted item recovery where tools allow, and timeline reconstruction across sources. Examiners distinguish observation from inference. A log line showing a successful sign in is an observation. The claim that a particular person was at the keyboard is an inference needing corroboration such as badge records or camera footage. Reports state methods, tools, scope, findings tied to exhibit references, alternative explanations considered and limitations. Negative findings matter: no evidence of exfiltration in examined sources is not proof none occurred elsewhere. Findings feed incident eradication, HR decisions through authorised channels, and control fixes. Sharing beyond need to know recipients violates privacy and scope. Exam answers should report facts within scope, label inference, preserve originals for re examination, and avoid conclusive legal claims that belong to counsel or courts.

## How it works in practice

The examiner preserves the contractor workstation under a custody record. The extract below shows acquisition steps and hash verification.

```text
Acquisition log extract, workstation WS-4471
Authority: HR and legal request INV-88, scope company workstation and accounts only
Volatility capture first:
  Screen photographed, system time offset noted as +42 seconds against NTP
  Running processes and network connections listed from live memory capture
  Memory image captured to evidence drive, sha256 recorded in custody log
Disk acquisition:
  Drive removed after shutdown by examiner, write blocker connected
  Disk image created on analysis copy, sha256 matched at start and finish
  Original drive sealed, labelled and stored in locked evidence cabinet
Custody entries: examiner, digital evidence lead, storage location, dates and reasons
Analysis on copies only, originals untouched, unrelated personal files not opened
```

Volatility order drove the sequence: memory and live state before shutdown, disk image through a write blocker, hashes at each stage, and analysis confined to copies. The custody log began at collection and the scope exclusions protected material the investigation had no authority to open. Time offset notation prevents false timeline conflicts later. For the exam, ask four questions of any forensic stem. Was authority and scope defined. Was volatile evidence captured in order. Can custody and hashes prove integrity. Does the report separate fact from inference within limits. Missing any one weakens the whole investigation.

### Comparison

| Evidence layer | Volatility | Handling rule |
| --- | --- | --- |
| Network connections and memory | Lost on reboot or power loss | Capture live first where lawful and safe |
| Running processes and screens | Change within minutes | Photograph and list before shutdown |
| Disk images | Persist but mutate with system writes | Write blocker, hash originals and copies |
| Central logs | Rotate on schedule | Preserve exports before retention deletes them |
| Paper and physical items | Can be lost or swapped | Sealed packaging with custody entries |

Capture in volatility order, verify with hashes, and analyse copies. A fast reboot destroys the most fragile evidence first.

:::predict An evidence transfer has a signed receipt and matching file size, but the receiving custodian records a different integrity digest. What should the custodian do before analysis?
Keep the received copy separate and document the discrepancy. Confirm the algorithm, file identity and recorded values with the sender. Follow the evidence procedure to verify or obtain a documented replacement copy. File size and a receipt cannot establish that the contents are identical.
:::

:::warning Common pitfalls
- Rebooting a live suspect machine before memory and network state are captured.
- Analysing original evidence instead of verified working copies.
- Passing drives hand to hand with no custody entries, dates or reasons.
- Searching beyond the authorised scope into unrelated personal material.
- Reporting inference about a person as proven fact from a single log line.
:::

:::exam-lens Exam focus
- Define authority, scope and neutral examiner duties before collecting evidence.
- Capture evidence in order of volatility from live state to disk images.
- Maintain chain of custody with handlers, reasons, storage and hash values.
- Verify copies against originals and analyse only working copies.
- Report observations, inferences, alternatives and limits within scope.
:::

## Summary

- Forensics preserves evidence so findings survive legal, HR and insurance scrutiny.
- Order of volatility decides what is captured first, from memory before disk images.
- Chain of custody records every handler, action and transfer of evidence items.
- Hash verification proves copies match originals when checks are recorded.
- Analysis separates proven facts from inference and states limits clearly.
