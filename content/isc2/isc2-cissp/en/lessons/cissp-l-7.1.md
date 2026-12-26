---
id: cissp-l-7.1
exam: isc2-cissp
exam_version: "Exam outline effective 2024-04-15"
objective_ids: [cissp-7.1]
lang: en
title: "Understand and comply with investigations"
summary: "How to collect and handle evidence so it stays usable, the forensic process from collection to reporting, order of volatility, chain of custody, investigative techniques, forensic tools and common digital artifacts."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/86/final
    title: "SP 800-86, Guide to Integrating Forensic Techniques into Incident Response (NIST)"
    checked: 2026-11-25
    expect: ["forensic"]
  - url: https://csrc.nist.gov/glossary/term/chain_of_custody
    title: "Chain of custody (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["chain of custody"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
On a Friday afternoon, the finance director reports that a senior accountant may have copied customer bank details to a personal cloud account before resigning. HR wants to dismiss the employee immediately, legal says the case could end in court, and an eager IT technician has already logged in to the employee's laptop "to have a look". The CISO stops all further access and calls the incident lead. The investigation must establish what happened while keeping every piece of evidence usable, whether the case ends as an internal disciplinary matter, a civil claim or a criminal complaint.
:::

## What you need to know

### Investigation types and standards of proof

The kind of investigation decides how rigorous evidence handling must be. Administrative investigations look at internal policy breaches. Civil cases need a **preponderance of evidence**. Criminal cases need proof **beyond a reasonable doubt**. Regulatory investigations follow the regulator's rules. Because an internal case can turn into a legal one, the safe practice is to handle evidence from the start as if it may be used in court.

### The forensic process

NIST SP 800-86 describes four phases:

| Phase | Goal | Examples |
|---|---|---|
| Collection | Identify, label, record and acquire data while preserving integrity | Disk images, memory capture, log exports, photographs |
| Examination | Process large amounts of data to find relevant items | Filtering, keyword searches, file recovery, decoding |
| Analysis | Draw conclusions from the examined data | Timelines, correlation of events, attribution of actions |
| Reporting | Present results, methods and limits | Written report, expert testimony |

### Collection principles

- **Do not change the original.** Work on forensic copies, not the original media. Use **write blockers** when imaging disks.
- **Order of volatility**: collect the most volatile data first, because it disappears soonest: CPU registers and cache, then memory, running processes and network connections, then temporary files, then disk, then remote logs and backups.
- **Hash everything**: calculate a cryptographic hash (such as SHA-256) of each image at acquisition and verify it later to show nothing changed.
- **Document everything**: who, what, when, where and how, with photographs of the scene and screens.
- **Live versus dead acquisition**: pulling the power preserves the disk but loses memory; capturing memory first preserves running processes, encryption keys and network connections. The choice depends on the case.

### Chain of custody

The **chain of custody** is the documented, unbroken record of who handled each item of evidence, when, why and what they did with it, from collection to court. Gaps or unexplained handling can make evidence inadmissible or less credible. Practical controls: evidence bags with tamper-evident seals, unique item numbers, a custody log signed at every transfer and locked storage with restricted access.

### Evidence types and rules

- **Real evidence**: physical objects, such as a laptop or USB drive.
- **Documentary evidence**: records, logs, emails and files.
- **Testimonial evidence**: statements of witnesses, including expert witnesses.
- **Demonstrative evidence**: charts and timelines that help explain other evidence.

Evidence must be **relevant**, **authentic** (shown to be what it claims to be) and **reliable**, and obtained lawfully. Logs created in the normal course of business are generally stronger than records created after the fact.

### Investigative techniques

Investigators build **timelines** from many sources, correlate events across systems, interview people, and consider **motive, opportunity and means**. **Locard's exchange principle** says every contact leaves a trace, which in digital terms means actions leave artifacts somewhere. Investigators stay objective: they look for evidence that disproves the theory as well as evidence that supports it.

### Forensic tools and artifacts

Tools include disk imaging tools, write blockers, memory acquisition tools, forensic suites for file system analysis, network capture tools and log analysis platforms. Tools should be tested and accepted in the field, and their versions recorded.

Common **artifacts**:

| Source | Artifacts |
|---|---|
| Endpoint | File system timestamps, browser history, recent files lists, prefetch and execution traces, USB device history, deleted files, memory contents |
| Network | Proxy and firewall logs, DNS queries, NetFlow, packet captures |
| Cloud and SaaS | Sign-in logs, file sharing and download audit logs, admin activity logs |
| Mobile | Messages, app data, location history |

### Reporting and legal coordination

Investigations involve legal counsel early, especially where privacy laws, employee rights or law enforcement are involved. Reports state facts, methods, tools, findings and limits, without speculation. Some cases must be reported to regulators or law enforcement within set deadlines.

## How it works in practice

### Handling the accountant case

```text
1. Stop: no further logins to the laptop; IT technician writes down exactly what he did
   and when (his actions are now part of the record).
2. Legal and HR agree the investigation scope; legal hold on the user's mailbox,
   cloud files and logs.
3. Collect (in order of volatility): laptop is still on -> capture memory, then shut
   down and image the disk with a write blocker; SHA-256 hashes recorded.
4. Export logs: proxy and DNS logs, cloud sign-in and download audit logs, DLP alerts,
   badge records for the last 30 days.
5. Chain of custody: laptop bagged and sealed, item numbers, custody log signed,
   locked evidence storage.
6. Examine and analyze on copies: timeline shows a large export from the finance
   system, a browser upload to a personal cloud domain, and USB insertion the same day.
7. Report to legal and HR with facts, methods and limits; legal decides next steps.
```

### Why the technician's login matters

His login changed timestamps and may have overwritten deleted data. It does not destroy the case, but it must be documented honestly so that the defense cannot claim hidden tampering.

### Resolve an evidence conflict without guessing

The accountant's laptop image has a verified acquisition hash. The cloud audit export shows a large download at 16:42, while the proxy record shows a browser connection to a personal storage domain at 16:47. The employee says the files were moved for approved work. A witness recalls seeing a removable drive but cannot identify its owner. The investigator records each source and its limits, then builds a timeline using the original timestamps and documented time zones. The five-minute sequence supports a question for further examination, but it does not by itself prove who initiated the transfer or what the files contained. The team checks the approved work request, relevant file access records and device history on forensic copies. It documents the technician's earlier login because that action may affect endpoint timestamps. Legal and HR review the authorized scope before interviews or additional collection. The report separates directly observed events from interpretations and notes any missing records. This approach gives decision makers a traceable account without treating a plausible explanation as established fact.

:::predict The cloud audit log records a large download at 16:42, and the proxy log records a personal storage connection five minutes later. A witness only recalls seeing a removable drive. What can the investigator conclude now?
The records support a sequence of events that warrants examination, but they do not establish who moved which files or why. Preserve and correlate the authorized records, examine forensic copies, document the witness statement and its limits, and report observations separately from conclusions.
:::

:::warning Common pitfalls
- **Investigating on the original device.** Every action changes evidence; work on verified copies.
- **Pulling the plug by reflex.** Memory evidence is lost; decide based on the case.
- **Gaps in the chain of custody.** Undocumented handling weakens or destroys evidence value.
- **Forgetting cloud and SaaS logs.** Retention periods are short; preserve them quickly.
- **Speculating in reports.** State facts, methods and limits.
- **Leaving legal out.** Privacy, employment and criminal law shape what can be collected and how.
:::

:::exam-lens Exam focus
- Describe the collection, examination, analysis and reporting phases.
- Apply order of volatility, write blockers and hashing to evidence collection.
- Explain chain of custody and what breaks it.
- Distinguish evidence types and the standards of proof for different investigations.
- Identify forensic artifacts on endpoints, networks and cloud services.
:::

## Summary

- Treat every investigation as if evidence may go to court.
- Collect volatile data first, use write blockers and verify with hashes.
- Chain of custody records every handling of every item.
- Evidence must be relevant, authentic, reliable and lawfully obtained.
- Timelines from endpoint, network and cloud artifacts show what happened.
- Reports state facts, methods and limits; legal counsel guides the process.
