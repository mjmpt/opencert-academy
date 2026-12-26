---
id: cissp-l-1.5
exam: isc2-cissp
exam_version: "Exam outline effective 2024-04-15"
objective_ids: [cissp-1.5]
lang: en
title: "Investigation types: administrative, criminal, civil, regulatory and industry standards"
summary: "The five investigation types, their burden of proof, who runs them and how the type changes evidence handling."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/86/final
    title: "SP 800-86, Integrating Forensic Techniques into Incident Response (NIST)"
    checked: 2026-11-23
    expect: ["forensic"]
  - url: https://csrc.nist.gov/glossary/term/chain_of_custody
    title: "Chain of custody, glossary (NIST CSRC)"
    checked: 2026-11-23
    expect: ["chain of custody"]
  - url: https://csrc.nist.gov/glossary/term/digital_forensics
    title: "Digital forensics (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["forensics"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A finance manager at a manufacturing company is suspected of approving payments to a shell supplier. The CFO wants answers by Friday. HR wants to know whether to suspend him. The internal auditor wants his mailbox. The general counsel warns that if the company wants to sue, or hand the case to police, anything collected carelessly may be thrown out. Meanwhile an unrelated regulator has asked for logs on a different system under a formal request. Four different investigations, four different standards of proof, four different audiences. The security manager has to know which kind of investigation she is supporting before anyone touches a keyboard.
:::

## What you need to know

### Why the type of investigation matters

The type decides who leads, what authority is needed, what standard of proof applies, how strict evidence handling must be and what the outcome can be. Security staff usually support the investigation with technical work. They rarely lead it.

### The main types

| Type | Led by | Purpose | Standard of proof | Typical outcome |
|---|---|---|---|---|
| Administrative (internal) | HR, management, internal audit | Enforce policy and employment rules | Reasonable belief, usually the lowest bar | Warning, termination, policy change |
| Criminal | Law enforcement, prosecutors | Prove a crime | Beyond a reasonable doubt | Prosecution, fines, prison |
| Civil | Parties and their lawyers | Resolve disputes, claim damages | Preponderance of the evidence (more likely than not) | Damages, injunction |
| Regulatory | A regulator or supervisory authority | Check compliance with a law or rule | Set by the regulation | Fines, orders, audits |
| Industry standards | Standards body or card brand assessor | Check conformance to a standard such as PCI DSS | Set by the standard and contract | Loss of certification, penalties, fees |

Evidence rules grow stricter as the stakes rise. A criminal case needs the tightest handling, because liberty is at stake.

### Electronic discovery

In civil litigation, each side may have to find and hand over relevant electronic information. This is called eDiscovery. A typical process identifies sources, preserves them, collects, processes, reviews and produces them. A **legal hold** suspends normal deletion for data that may be relevant. Security managers help by freezing retention jobs, preserving backups and logs, and documenting what was kept.

### Evidence principles

Good digital evidence is:

- **Authentic**: it is what it claims to be.
- **Accurate and complete**: it has not been altered and tells the whole story, not a selected slice.
- **Reliable and admissible**: collected in a way a court or tribunal accepts.
- **Relevant**: it bears on the matter.

Handling steps follow a pattern: identify, preserve, collect, examine, analyze and report. Preservation comes first. Work on forensic copies, not originals, and verify copies by hashing. Keep a **chain of custody** record that shows who held the evidence, when, where it was stored and what was done to it. Gaps in the chain damage credibility.

### Order of volatility

Collect the most fragile evidence first: CPU registers and cache, memory (RAM), network state and running processes, then disk, then logs and backups, then archives. Pulling the plug may destroy memory contents, while leaving a compromised system running may allow further harm, so the decision is made with the incident lead and legal.

### Rules about who may collect and where

- Employees may have limited privacy at work. A warning banner and a signed acceptable use policy make monitoring and search legitimate.
- Search of personal devices (BYOD) is more sensitive and needs a clear policy and often consent.
- Outside the US, privacy and works council rules may limit what you can examine without notice.
- Seizing evidence for criminal cases is done by law enforcement under warrant or lawful process. Security staff preserve and hand over.

### Roles in an investigation

Counsel directs the legal strategy, which can place work under privilege. The investigator or forensic examiner collects and analyzes. HR handles employment decisions. Management receives results. Keep the circle small and keep the facts confidential.

## How it works in practice

### Deciding the type for the finance manager case

1. Start with an administrative investigation under HR and legal direction, because policy violations are suspected.
2. Preserve everything that could later matter in a criminal or civil case. The first collection should already meet the stricter standard, because you cannot redo it later.
3. When fraud indicators appear, counsel decides whether to refer to police. Law enforcement may take over the criminal side.
4. If the company plans to recover funds, a civil action uses the same evidence under a lower proof standard.

### A minimal evidence handling record

```
Evidence ID:     EV-2026-0412-03
Description:     Laptop SN 8H2K1, finance manager, power on, locked
Collected by:    A. Rivera (forensics), witness: M. Chen (HR)
Collected at:    2026-11-20 14:05 UTC, Room 3.14
Action:          Memory capture, then full disk image to write-blocked drive
Hash (SHA-256):  recorded in case file before and after imaging
Storage:         Evidence safe 2, key held by case manager
Transfers:       2026-11-20 16:30 to forensic lab (signed by L. Okoye)
```

The hash recorded at collection lets anyone later show that the image has not changed. The signed transfers form the chain of custody.

### Collection discipline checklist

- Photograph the scene and record serial numbers.
- Capture volatile data first, using trusted tools and documenting each command.
- Use write blockers for disks.
- Hash originals and copies, and repeat hashes at each transfer.
- Never analyze the original. Work on a copy.
- Log every action with date, time and person.

### Handling the regulator request

A regulatory request has a deadline and a defined scope. Confirm authority with counsel, collect only what is in scope, produce in the requested format and keep a copy of what was produced. Do not volunteer unrelated data.

### Applying the evidence boundary

The finance manager asks the analyst to copy an entire mailbox before counsel has defined the relevant dates or custodians. The analyst should preserve the mailbox against routine deletion, note the preservation time and source, and ask counsel to approve a scoped collection. A contemporaneous record should identify who collected the data, the method, any transfer, and each person who accessed the working copy. HR can receive the material selected for its policy inquiry, while a regulator receives only records responsive to its formal request. If the criminal referral proceeds, the company should coordinate with counsel and investigators rather than let several teams alter the same original. This sequence protects availability and traceability while keeping each inquiry within its authority.

:::predict The regulator requests mailbox records while HR is considering discipline. Who should lead each inquiry, and how should the security analyst respond?
The regulator's authorized team leads the regulatory inquiry, while HR leads the employment review. The analyst confirms the request's scope and authority with counsel, preserves relevant records, documents collection and access, and provides only approved material. The analyst does not merge the inquiries or make a finding about guilt.
:::

:::warning Common pitfalls
- **Starting before knowing the investigation type.** The type controls authority, evidence standards and who may know.
- **Examining original media.** Booting a seized laptop changes timestamps and may destroy evidence.
- **Weak chain of custody.** An unlogged handoff can make good evidence useless.
- **Collecting too late.** Auto-deletion and log rotation erase data. Apply a legal hold early.
- **Ignoring privacy rules.** Reading personal mail or searching a personal phone without authority can create liability.
- **Treating security staff as police.** Staff preserve and support. Law enforcement conducts criminal investigations and seizures.
:::

:::exam-lens Exam focus
- Choose the right investigation type and the standard of proof from a scenario.
- Know that criminal cases need the strictest evidence handling and the highest proof standard.
- Apply forensic basics: preserve first, work from copies, hash, chain of custody, order of volatility.
- Recognize legal holds and eDiscovery as civil litigation tasks.
- Pick answers that involve legal counsel and HR and that protect admissibility.
:::

## Summary

- Administrative, criminal, civil, regulatory and industry standard investigations differ in lead, proof standard and outcome.
- Handle every collection as if it may reach court, because you cannot redo it.
- Use write blockers, hashes, copies and a documented chain of custody.
- Collect volatile data first and follow the order of volatility.
- Legal holds stop normal deletion when litigation is likely.
- Counsel and HR direct the investigation. Security supports it.
