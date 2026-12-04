---
id: cbr-l-1.1
exam: cbrops
exam_version: "v1.2 (200-201 CCNACBR)"
objective_ids: [cbr-1.1]
lang: en
title: "The CIA triad: confidentiality, integrity and availability"
summary: "What confidentiality, integrity and availability mean, which attacks hit each one, which controls protect it, and how a SOC analyst uses the triad to describe the impact of an incident."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/confidentiality
    title: "Confidentiality (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["confidentiality"]
  - url: https://csrc.nist.gov/glossary/term/integrity
    title: "Integrity (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["integrity"]
  - url: https://csrc.nist.gov/glossary/term/availability
    title: "Availability (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["availability"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

It is Monday morning in the security operations center (SOC) of a regional bank. Three alerts are waiting in the queue. The first says that a database export of customer records was copied to a personal cloud storage account. The second says that the hash of a payment configuration file changed overnight, outside any change window. The third says that the online banking portal is answering one request in five, because of a flood of traffic from thousands of addresses. The shift lead asks the junior analyst to write the first line of each ticket: which security goal was hit, and how badly. The analyst needs one simple model to describe all three. That model is the CIA triad.

## What you need to know

### The three goals

The CIA triad names the three basic goals of information security. NIST defines each of them in its glossary.

- **Confidentiality**: information is not disclosed to people, processes or devices that are not authorized to see it. It covers privacy and proprietary information.
- **Integrity**: information and systems are protected from improper change or destruction. It includes authenticity (the data really comes from who it claims) and non-repudiation (the sender cannot later deny sending it).
- **Availability**: authorized users can reach information and systems in a timely and reliable way when they need them.

Every security control exists to protect at least one of these goals. Every incident damages at least one of them.

### Attacks against each goal

| Goal | Typical attacks or failures | Example in the bank |
|---|---|---|
| Confidentiality | Data theft, exfiltration, eavesdropping, shoulder surfing, misconfigured storage, stolen credentials | Customer export copied to personal cloud storage |
| Integrity | Unauthorized changes, tampering in transit, malware that edits files, SQL injection that alters records, log deletion | Payment configuration file changed overnight |
| Availability | Denial of service (DoS), distributed DoS (DDoS), ransomware encrypting servers, hardware failure, power loss | Banking portal flooded with traffic |

Some attacks hit more than one goal. Ransomware encrypts files, which removes availability. Many ransomware groups also steal data first and threaten to publish it, which breaks confidentiality. When you classify an incident, list every goal that was affected, not only the most visible one.

### Controls for each goal

- **Confidentiality controls**: encryption at rest and in transit, access control and least privilege, multifactor authentication, data classification, data loss prevention (DLP), physical security.
- **Integrity controls**: hashing to detect change, digital signatures, file integrity monitoring, version control, change management, input validation, write-once log storage.
- **Availability controls**: redundancy (clusters, multiple links, multiple sites), backups and tested restores, DDoS protection, capacity planning, patching to avoid crashes, uninterruptible power.

### How hashing proves integrity

A hash function turns any input into a fixed-length value. If one bit of the input changes, the hash changes completely. To check integrity, you record the hash of a known good file and compare it later. A different hash means the file changed. A hash alone does not prove who changed it. A digital signature, which combines a hash with the signer's private key, also proves the origin.

### Balancing the three

The goals can pull against each other. Encrypting everything and requiring three approvals for every change raises confidentiality and integrity, but can slow work and hurt availability. A hospital may accept weaker confidentiality controls on an emergency workstation so that doctors can reach patient records in seconds. Security design is about the right balance for the business, not the maximum of each goal.

### Why the SOC uses the triad

The triad gives analysts a shared language for impact. "Confidentiality breach of customer PII, about 40,000 records" is clearer than "data incident". Impact on each goal also drives priority, notification duties and the response plan. A confidentiality breach of personal data may trigger legal notification; an availability incident on a payment system triggers business continuity steps.

## How it works in practice

The junior analyst opens the three tickets and writes the impact lines.

```text
INC-2201  Customer export copied to personal cloud storage
  Goal affected : Confidentiality
  Evidence      : proxy log, upload of crm_export.csv (182 MB) to a personal storage domain
  Impact        : about 40,000 customer records (names, account numbers)
  Next step     : confirm data content, disable account, start breach assessment

INC-2202  Payment configuration file changed outside change window
  Goal affected : Integrity
  Evidence      : file integrity monitoring alert
                  baseline SHA-256 3f9a...c41e, current SHA-256 b72d...09aa
  Impact        : possible change to payment routing
  Next step     : compare with last approved version, check who logged on, restore if unauthorized

INC-2203  Banking portal flooded with traffic
  Goal affected : Availability
  Evidence      : load balancer shows 40x normal requests from about 9,000 sources
  Impact        : about 80% of customer requests failing
  Next step     : engage DDoS mitigation, rate limits, inform business continuity
```

### Checking integrity by hand

To confirm the second alert, the analyst compares hashes on the server.

```text
$ sha256sum /etc/payments/routing.conf
b72d4e...09aa  /etc/payments/routing.conf
$ grep routing.conf /opt/baseline/approved_hashes.txt
3f9a11...c41e  /etc/payments/routing.conf
```

The hashes differ, so the file changed. The next question is whether the change was authorized, which the change management system answers.

### Ranking the three

The shift lead ranks the tickets. The availability incident is customer-facing right now, so it gets immediate mitigation. The confidentiality incident may involve legal notification deadlines, so it starts the breach process in parallel. The integrity incident could redirect payments, so the payment team checks the file before the next batch run. All three are high priority, for different reasons, and the triad made those reasons easy to state.

## Common pitfalls

- **Calling every incident a "breach".** A DDoS that takes a site offline is an availability incident; no data may have been disclosed.
- **Forgetting the second goal.** Ransomware with data theft hits both availability and confidentiality.
- **Treating encryption as the answer to everything.** Encryption protects confidentiality, but does not stop deletion or a DDoS.
- **Assuming a hash proves who made a change.** A hash shows that data changed; signatures and logs show who.
- **Maximizing one goal blindly.** Controls that stop people working damage availability.

## Exam focus

- Define confidentiality, integrity and availability in one sentence each.
- Classify an attack or incident by the goal or goals it affects.
- Match controls to goals: encryption and access control to confidentiality, hashing and signatures to integrity, redundancy and backups to availability.
- Recognize that some incidents affect more than one goal.

## Summary

- Confidentiality keeps data from unauthorized eyes.
- Integrity keeps data and systems from unauthorized change.
- Availability keeps systems and data usable when needed.
- Hashes detect changes; signatures also prove origin.
- Use the triad to describe impact clearly and to prioritize response.
