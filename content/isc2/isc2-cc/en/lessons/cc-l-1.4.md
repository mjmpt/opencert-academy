---
id: cc-l-1.4
exam: isc2-cc
exam_version: "exam outline effective 2026-09-01"
objective_ids: [cc-1.4]
lang: en
title: "\"Security controls: technical, administrative and physical, and what each one does\""
summary: "How to classify any security control by category (technical, administrative, physical) and by function (preventive, detective, corrective, deterrent, compensating, recovery), and how to layer controls for defense in depth."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/security_control
    title: "Security control (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["security control"]
  - url: https://csrc.nist.gov/glossary/term/defense_in_depth
    title: "Defense-in-depth (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["defense"]
  - url: https://csrc.nist.gov/glossary/term/compensating_security_control
    title: "Compensating security control (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["compensating"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A university's research lab stores sensitive clinical trial data. After a laptop with unencrypted data was stolen from an office, the auditors list twelve "control gaps" in their report. The lab manager, a scientist with no security background, asks the IT security officer to explain what a "control" actually is, why the auditors keep using words like "detective" and "compensating", and how to decide which gaps to close first.

## What you need to know

### What a control is

A **security control** is a safeguard or countermeasure that protects the confidentiality, integrity or availability of a system and its information. Controls reduce risk by lowering likelihood, impact, or both. A lock, a password rule, a security camera, a backup and a training session are all controls.

Controls are described in two ways: by **category** (what kind of thing it is) and by **function** (what it does).

### Control categories

- **Technical (logical) controls**: implemented in hardware or software. Examples: encryption, firewalls, MFA, access control lists, antivirus, intrusion detection systems.
- **Administrative (managerial) controls**: policies, procedures and people-focused measures. Examples: security policies, background checks, security awareness training, separation of duties, risk assessments.
- **Physical controls**: protect buildings, rooms and equipment. Examples: locks, badge readers, fences, guards, cameras, cable locks for laptops, fire suppression.

Some frameworks also use **operational** controls for day-to-day procedures carried out by people, such as backups and incident handling. On the CC exam, the three categories above are the core.

### Control functions

- **Preventive**: stops an incident before it happens. A firewall rule, a locked door, MFA.
- **Detective**: identifies an incident during or after it happens. Logs, alarms, cameras reviewed by staff, intrusion detection.
- **Corrective**: fixes or limits damage after an incident. Restoring from backup, patching the exploited flaw, quarantining malware.
- **Deterrent**: discourages someone from trying. Warning banners, visible cameras, a "this area is monitored" sign.
- **Recovery**: restores normal operations after a major event. Disaster recovery sites, backups, rebuilt systems. Often grouped with corrective.
- **Compensating**: an alternative control used when the primary control is not possible or practical, giving similar protection. Example: an old lab machine cannot run full-disk encryption, so it is kept in a locked room, disconnected from the network and logged in a register.

One control can have more than one function. A visible camera is both deterrent and detective.

### Defense in depth

**Defense in depth** layers multiple controls of different types, so that if one fails, others still protect the asset. For the lab:

- Physical: badge access to the lab, cable locks on laptops.
- Technical: full-disk encryption, MFA, data stored on a secure server instead of laptops.
- Administrative: data handling policy, training, quarterly access review.

An attacker who steals a laptop (bypassing the physical control) still faces encryption (technical). A staff member who ignores policy (administrative failure) is caught by logs (technical, detective).

### Choosing and judging controls

Good controls are chosen based on risk: the most valuable assets and the highest risks get the strongest layers. Controls also have costs: money, time and inconvenience. A control that users routinely bypass, such as a password rule so complex everyone writes passwords on sticky notes, may give less protection than a simpler one. Controls also need checking, such as reviewing whether logs are actually read.

### AI-related controls

AI systems need controls too: technical (input filters and output checks on a chatbot, access limits on training data), administrative (an AI acceptable use policy, human review of AI decisions) and physical (protecting the servers that host models).

### Controls and their cost

Every control has a cost: purchase price, staff time, training, and friction for users. A useful question before adding one is "what risk does this reduce, and by how much?" A badge reader on a storeroom of printer paper is likely a poor use of money. The same reader on the server room is essential. Comparing the cost of the control with the expected loss it prevents keeps spending focused.

### Checking that controls work

A control that exists on paper may not work in practice. Logs that nobody reads detect nothing. A backup that was never restored may be empty. Good programs test controls regularly: review log alerts, run restore tests, check door alarms, sample access reviews. Auditors call this testing **operating effectiveness**, as opposed to just **design**. A well designed control that is not operating gives a false sense of safety.

## How it works in practice

The security officer turns the audit gaps into a table:

```text
Gap                                    Control                        Category       Function
Data on laptops unencrypted            Full-disk encryption           Technical      Preventive
No record of who opened trial files    File access logging + review   Technical      Detective
No data handling rules                 Data handling policy           Administrative Preventive/Deterrent
Lab door propped open                  Door alarm if held > 30 s      Physical       Detective
Old analyzer PC cannot be encrypted    Isolated, locked room, register Physical/Admin Compensating
No tested restore                      Quarterly restore test         Administrative Corrective/Recovery
Staff unaware of risks                 Annual training                Administrative Preventive
```

### Prioritizing

The officer ranks gaps by risk. Encryption comes first: it would have made the stolen laptop a hardware loss rather than a data breach. Logging and review come next, so the lab knows who accesses data. The compensating control for the old analyzer is documented and accepted by the lab manager, with a plan to replace the machine next year.

### Showing defense in depth

To the lab manager, the officer explains the layers with one example. If a laptop is stolen again: the door alarm may detect the intrusion, the encryption prevents data access, the policy means the data should not have been on the laptop, and the logs show what was there. Four layers, four chances to stop the damage.

## Common pitfalls

- **Mixing up category and function.** "Technical" is what it is; "preventive" is what it does.
- **Calling a camera preventive.** Cameras deter and detect; they do not physically prevent.
- **Using a compensating control without documenting it.** Auditors need to know why the primary control is missing.
- **Relying on one strong control** instead of layers.
- **Forgetting administrative controls** such as training and policies.

## Exam focus

- Classify controls as technical, administrative or physical.
- Classify controls as preventive, detective, corrective, deterrent, recovery or compensating.
- Explain defense in depth with layered controls.
- Recognize when a compensating control is appropriate.

## Summary

- Controls are safeguards that reduce risk to confidentiality, integrity and availability.
- Categories: technical, administrative, physical.
- Functions: preventive, detective, corrective, deterrent, recovery, compensating.
- Defense in depth layers different controls so one failure does not expose the asset.
- Choose controls by risk and check that they work in practice.
