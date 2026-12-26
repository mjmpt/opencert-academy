---
id: sscp-l-1.2
exam: isc2-sscp
exam_version: "exam outline effective October 1, 2025 (English PDF labeled MAR-EXAMS-SSCP-Exam_Outline-English---10012025---FINAL)"
objective_ids: [sscp-1.2]
lang: en
title: "Core security concepts: CIA, threats and defense in depth"
summary: "Confidentiality, integrity and availability describe what a control must protect. Threats exploit vulnerabilities, and risk combines likelihood with impact. Defense in depth layers independent controls so one failure does not open the path. Least privilege and separation of duties limit what any one identity can do. Security decisions balance protection against usability, cost and legitimate work."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/confidentiality
    title: "NIST glossary, confidentiality (NIST)"
    checked: 2026-12-10
    expect: ["confidentiality"]
  - url: https://csrc.nist.gov/glossary/term/integrity
    title: "NIST glossary, integrity (NIST)"
    checked: 2026-12-10
    expect: ["integrity"]
  - url: https://csrc.nist.gov/glossary/term/availability
    title: "NIST glossary, availability (NIST)"
    checked: 2026-12-10
    expect: ["availability"]
  - url: https://csrc.nist.gov/projects/cybersecurity-framework
    title: "NIST Cybersecurity Framework (NIST)"
    checked: 2026-12-10
    expect: ["Cybersecurity Framework"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A district school finds that report card grades stored on a file server were changed by a student account, while the same server also holds payroll files that staff cannot reach during the incident response. The principal asks whether this is one problem or three, and the technician must explain why a single incident can harm confidentiality, integrity and availability at the same time. Parents ask about privacy, teachers ask when grades can be trusted again, and payroll staff simply need access restored. This lesson gives the vocabulary and the layered thinking needed to answer all three groups without confusing one goal with another.
:::

## What you need to know

### Confidentiality, integrity and availability

Confidentiality means controlling who can read information. Encryption, access control and careful handling of copies serve confidentiality, and a breach occurs when unauthorized eyes gain access, even if nothing is altered. Integrity means information and systems can be trusted to match what authorized users intended. Hash checks, strict write permissions, signed updates and change control serve integrity, and the school grades case is primarily an integrity failure because records were changed without authority. Availability means authorized users can reach systems and data when needed. Redundancy, backups, capacity planning and denial of service protection serve availability, and the locked out payroll staff experienced an availability problem. A single event can strike all three goals, or only one. Ransomware usually harms availability first and may threaten confidentiality if data is stolen. A stolen password harms confidentiality first and may lead to integrity loss later. Naming the goal harmed tells you which control family to reach for, which is why exam stems mention read, alter or reach language so deliberately.

### Threats, vulnerabilities and risk

A threat is a potential cause of harm, such as a criminal group, a disgruntled insider, a flood or a software flaw combined with an attacker who can use it. A vulnerability is a weakness that a threat can exploit, for example an unpatched service, a weak password rule or an open server room. Risk joins the two ideas with consequence: it estimates how likely a threat is to exploit a vulnerability and how much harm would follow. That is why two systems with the same flaw can carry different risk. An internet facing payment server and an isolated training laptop may run the same outdated software, but exposure and impact differ sharply. Practitioners rarely calculate perfect numbers. They sort assets by value, list credible threats, note weaknesses, and rank combinations so effort goes to the worst credible outcomes first. The exam uses the same sorting logic. Look for asset value, exposure and impact clues in the stem, then choose the answer that reduces the highest ranked risk rather than the most fashionable control.

### Defense in depth and layered controls

Defense in depth means layering independent controls so that a single failure does not expose the asset. A perimeter firewall, host firewall, strong authentication, patching, application permissions and monitoring each stop different failure modes. If one layer is misconfigured, the next layer may still block or detect the attack. Layers should differ in kind, not merely repeat the same check. Two filters with the same wrong rule add little, while a technical control plus a procedural check plus monitoring adds real depth. The concept also explains why good incidents rarely have a single root cause. The school case needed student account limits, file permission reviews, alerting on grade changes and a tested restore process together. Exam options that offer one miracle control for a complex path are usually wrong. Choose the layered answer that covers prevention, detection and recovery, and be suspicious of any stem answer that claims a single product removes the need for the others.

### Least privilege, separation of duties and usability

Least privilege grants each identity only the access needed for its current duties, for the shortest useful time. A billing clerk needs invoice screens, not payroll exports. A student needs read access to personal grades, not write access to the grade database. Separation of duties splits sensitive steps so no one person can complete a harmful action alone: one person creates a vendor, another approves payment. These principles limit damage from stolen accounts and honest mistakes alike. They carry a cost, namely friction. Too little access slows legitimate work and pushes users toward shared accounts, which destroys accountability. Good design therefore pairs restriction with a clear request path, prompt provisioning and periodic review of rights that are no longer needed. When an exam stem praises a control that blocks all work or a control that grants broad rights for convenience, test it against least privilege and usability together. The defensible answer usually restricts the sensitive path while keeping the normal path fast and well supervised.

## How it works in practice

The technician writes three short impact lines on the incident ticket, one per security goal, then lists the layered controls that map to each line. The extract below shows the working notes.

```text
Incident notes, grade server
Confidentiality impact: grades readable by staff roles only, no evidence of outside disclosure
Integrity impact: 14 grade records altered by a student level account (high concern)
Availability impact: payroll share locked during response, restored from backup at 15:40
Control layers added after review:
  1. File permissions: students read own records only, no write to grade store
  2. Separate duties: grade changes need teacher role plus change log entry
  3. Detection: alert on bulk writes to grade store outside school hours
  4. Recovery: nightly backup tested by restore to isolated folder weekly
```

The three impact lines stop the common argument about whether confidentiality or availability matters more. Each goal gets its own evidence and its own remedy. Permission changes protect integrity, the restore process protects availability, and access review protects confidentiality. Notice also the usability balance: teachers keep a normal path to enter grades, with a log entry as the friction, while the student path that caused harm is removed entirely. That pattern recurs across this course. Restrict the dangerous capability, keep the legitimate workflow usable, add detection for the path that remains, and test recovery before you need it. In exam stems, options that mention only one layer for a multi step attack path should lose to options that layer prevention, detection and recovery.

### Comparison

| Goal harmed | Typical symptom in a stem | Control family to reach for |
| --- | --- | --- |
| Confidentiality | Unauthorized reading, disclosure or theft of data | Encryption, access control, data handling rules |
| Integrity | Records, code or logs altered without authority | Write limits, hashing, signed updates, change control |
| Availability | Users cannot reach a needed system or service | Redundancy, backups, capacity and denial of service protection |
| All three | Ransomware on a server holding sensitive records | Layered prevention, detection, backup and restore testing |
| None yet, risk only | Known flaw on an exposed asset with valuable data | Patch, isolate or add monitoring before exploitation |

A stem clue about reading points to confidentiality, altering points to integrity, and reaching points to availability. Multi goal incidents need layered controls, not a single product claim.

:::predict A billing portal stays online and nobody outside the team has accessed it. A failed import silently doubles every adjustment. Which security objective should the incident lead address first?
Address integrity. Stop further incorrect adjustments, retain the input and reconcile affected balances against an authoritative record. Successful access tests say nothing about whether the balances are correct.
:::

```oca-lab
{
  "id": "sscp-1.2-review",
  "type": "branch",
  "title": "Reconcile a billing import",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "The import log reports success, but the control total is twice the signed batch total. What should the operator do?",
      "choices": [
        {
          "label": "Publish the batch because every row passed format validation.",
          "verdict": "avoid",
          "outcome": "Customers may receive incorrect balances.",
          "explain": "Two valid rows can represent the same adjustment."
        },
        {
          "label": "Hold posting and compare batch IDs and line totals with the source.",
          "verdict": "best",
          "outcome": "The disputed batch is isolated.",
          "explain": "A job can complete successfully while applying the same input twice.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "A duplicate batch is confirmed. An approved reversal restores the total. What verifies the correction?",
      "choices": [
        {
          "label": "Match each account and adjustment ID against the source.",
          "verdict": "best",
          "outcome": "The check tests individual balances.",
          "explain": "Offsetting errors can leave the aggregate unchanged."
        },
        {
          "label": "Close the ticket when the portal responds to a health check.",
          "verdict": "avoid",
          "outcome": "The balances remain unverified.",
          "explain": "A response confirms availability without checking individual amounts."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Using confidentiality, integrity and availability as interchangeable words for general safety.
- Treating a vulnerability list as a risk ranking without weighing exposure or impact.
- Repeating the same control twice and calling it defense in depth.
- Applying least privilege so harshly that staff share accounts to get work done.
- Choosing one powerful control when the attack path needs prevention, detection and recovery together.
:::

:::exam-lens Exam focus
- Match read, alter and reach symptoms to confidentiality, integrity and availability.
- Combine threat, vulnerability, likelihood and impact to judge relative risk.
- Select layered controls that differ in kind across prevention, detection and recovery.
- Apply least privilege and separation of duties without breaking legitimate workflows.
- Explain why one incident can harm several security goals at once.
:::

## Summary

- Confidentiality, integrity and availability describe what a control must protect.
- Threats exploit vulnerabilities, and risk combines likelihood with impact.
- Defense in depth layers independent controls so one failure does not open the path.
- Least privilege and separation of duties limit what any one identity can do.
- Security decisions balance protection against usability, cost and legitimate work.
