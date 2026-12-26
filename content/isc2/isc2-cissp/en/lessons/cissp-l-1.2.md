---
id: cissp-l-1.2
exam: isc2-cissp
exam_version: "Exam outline effective 2024-04-15"
objective_ids: [cissp-1.2]
lang: en
title: "Security concepts: confidentiality, integrity, availability, authenticity and nonrepudiation"
summary: "The CIA triad and its extensions, the controls that protect each property, and how to tell which property an incident hurt."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/12/r1/final
    title: "SP 800-12 Rev. 1, An Introduction to Information Security (NIST)"
    checked: 2026-11-23
    expect: ["information security"]
  - url: https://csrc.nist.gov/glossary/term/non_repudiation
    title: "Non-repudiation, glossary (NIST CSRC)"
    checked: 2026-11-23
    expect: ["non-repudiation"]
  - url: https://csrc.nist.gov/glossary/term/confidentiality
    title: "Confidentiality (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["confidentiality"]
  - url: https://csrc.nist.gov/glossary/term/availability
    title: "Availability (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["availability"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A regional hospital group suffers three separate events in one quarter. A nurse looks up the records of a neighbor out of curiosity. A billing script silently rounds dosage units in a report used by the pharmacy. A ransomware attack takes the patient scheduling system offline for nine hours. The board asks the new security manager one question: "What exactly did we lose each time?" Answering requires clean vocabulary. The first event hurt confidentiality, the second integrity, the third availability, and the audit trail that proves who looked at what is a question of accountability and nonrepudiation.
:::

## What you need to know

### The CIA triad

The three classic security objectives are the base of every CISSP question.

- **Confidentiality**: information is disclosed only to those authorized to see it. Tools include encryption, access control lists, classification labels, need to know and data masking.
- **Integrity**: information and systems are changed only in authorized ways, and changes can be detected. Tools include hashing, digital signatures, version control, input validation, change control and write protection. Integrity covers data integrity (the values are right) and system integrity (the system works as intended).
- **Availability**: authorized users can reach information and services when needed. Tools include redundancy, backups, load balancing, capacity planning, patching, DDoS protection and tested recovery.

The triad is a way to ask what a control is for. A firewall rule serves confidentiality and availability. A hot standby serves availability. A checksum serves integrity. Most controls touch more than one objective, and a few trade one off against another: very strict access control can reduce availability, and heavy redundancy increases the number of copies that must stay confidential.

### Extending the triad

Practitioners and standards add more properties because the three alone do not cover every need.

| Property | Meaning | Typical control |
|---|---|---|
| Authenticity | The source or identity of data or a person is genuine | Digital signatures, certificates, strong authentication |
| Nonrepudiation | A party cannot credibly deny an action it took | Digital signatures with protected keys, tamper-evident logs, timestamps |
| Accountability | Actions trace to an individual or process | Unique IDs, audit logging, no shared accounts |
| Privacy | Personal data is handled under lawful, fair terms | Minimization, consent, purpose limits |
| Safety | Systems do not harm people or the physical world | Fail-safe design, safety instrumented systems, human override |

Nonrepudiation deserves attention. It depends on proof of origin and proof of integrity combined. A hash alone shows the content changed or not, but not who produced it. A shared password cannot give nonrepudiation, because several people could have used it. Signatures made with a private key that only one person controls can.

### The opposite of CIA

Some textbooks name the failures as the DAD triad: disclosure, alteration, destruction (or denial). Mapping an incident to disclosure, alteration or destruction is the quickest route to the right objective.

### Related ideas the exam mixes in

- **Identification, authentication, authorization, accounting (AAA)**: who you claim to be, proof of the claim, what you may do, and the record of what you did.
- **Defense in depth**: layered controls so that no single failure breaks protection.
- **Least privilege and need to know**: give only the access required for the job.
- **Security versus usability and cost**: controls are selected to match the value of assets and the risk appetite, not to maximize protection in every case.
- **Assurance**: the confidence that controls work as intended, gained through testing and evaluation.

### Mapping controls to objectives

A good manager can look at any control and say what it protects. Full disk encryption protects confidentiality on lost laptops. File integrity monitoring detects unauthorized change to configuration. A UPS and generator keep power available. Separation of duties reduces the chance of fraud, which is mostly an integrity concern. Change management protects both integrity and availability by preventing untested changes.

## How it works in practice

### Classifying an incident by objective

Take the three hospital events and classify them.

| Event | What failed | Objective | Likely response |
|---|---|---|---|
| Nurse reads a neighbor's chart | Access beyond need to know | Confidentiality (and accountability) | Review access logs, apply sanctions per policy, add alerting on lookups of known contacts, retrain |
| Script rounds dosage values | Unauthorized or erroneous alteration | Integrity | Restore from verified data, add validation and review of report logic, move the change through change control |
| Ransomware takes scheduling offline | Service unavailable for nine hours | Availability | Activate incident and recovery plans, restore from offline backups, review segmentation and recovery time objectives |

### Scoring impact with the triad

Many organizations rate each asset with a low, moderate or high impact for each objective, which is the method used in US federal categorization. A system's overall level is the highest of the three. For the scheduling system, a record might look like this.

```
System:           Patient scheduling
Confidentiality:  Moderate  (names, appointment types)
Integrity:        Moderate  (wrong slot causes missed care)
Availability:     High      (clinics cannot run without it)
Overall:          High
```

The high availability rating justifies a failover node, tested restores and a four-hour recovery target. The same reasoning is used on a larger scale when choosing controls in later domains.

### Choosing between competing objectives

Suppose a research lab wants unrestricted file sharing for speed (availability, usability) and the legal team wants strict access control (confidentiality). The manager does not pick one by instinct. She asks what the data is, what the law requires, what the loss would cost, and proposes a design: open sharing for public datasets, a controlled enclave with logging for regulated data. The exam rewards answers that tie the control to the value of the asset and the stated requirement.

:::predict Evidence: a hospital nurse opened a neighbor’s chart without a care relationship, a pharmacy report contains silently rounded dosage units, and scheduling was unavailable for nine hours. Which security objective failed in each event?
The chart access is a confidentiality failure because information reached someone without a work need. The dosage change is an integrity failure because values used for care are no longer dependable. The outage is an availability failure because authorized staff could not use scheduling when needed. The team should preserve relevant records and assess each event against its own impact. One incident can affect more than one objective, so the first classification should identify the clearest harm rather than force every consequence into a single category. For example, unauthorized access also raises accountability questions, while an outage may create integrity concerns if transactions were left incomplete.
:::

:::warning Common pitfalls
- **Calling every data problem a confidentiality problem.** Corrupted or altered data is integrity. A service outage is availability.
- **Assuming encryption gives integrity.** Plain encryption hides content. Without a MAC or authenticated mode, an attacker may still change ciphertext in ways that go unnoticed.
- **Thinking a hash gives nonrepudiation.** It shows change, not origin. Proof of who needs a signature tied to a controlled key.
- **Ignoring the cost of availability.** Redundancy, testing and staffing cost money. The right level depends on business impact.
- **Treating the triad as a checklist for every asset.** Weight the three objectives per asset. A public marketing page needs integrity and availability far more than confidentiality.
- **Forgetting safety.** In operational technology, human safety outranks every other objective.
:::

:::exam-lens Exam focus
- Map a described incident or control to confidentiality, integrity, availability, authenticity, nonrepudiation or accountability.
- Explain why nonrepudiation needs digital signatures or equivalent proof, not shared credentials.
- Weigh the trade-offs between objectives and pick the control that matches business impact, not the strongest control in the abstract.
- Recognize that human life safety is the first priority in conflicts.
- Use CIA and DAD vocabulary to describe the effect of an attack accurately.
:::

## Summary

- Confidentiality, integrity and availability are the core objectives, and DAD describes their failures.
- Authenticity, nonrepudiation, accountability, privacy and safety extend the model.
- Nonrepudiation needs proof of origin and integrity, usually signatures over a protected private key.
- Rate impact per objective and let the highest rating drive control strength.
- Controls often serve several objectives and sometimes trade one against another.
- The exam asks you to choose the answer that fits the business need, not the strongest technical measure.
