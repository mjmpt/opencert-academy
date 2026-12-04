---
id: sp8-l-1.1
exam: secplus-v8
exam_version: "V8, launched 2026-11-17, retirement estimated 3 years after launch"
objective_ids: [sp8-1.1]
lang: en
title: "\"Security concepts and controls: CIA, AAA, Zero Trust, and control categories and types\""
summary: "The core ideas every later objective builds on, and how to classify a control by category and by what it does."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/defense_in_depth
    title: "Defense-in-depth (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["defense"]
  - url: https://csrc.nist.gov/glossary/term/non_repudiation
    title: "Non-repudiation (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["non-repudiation"]
  - url: https://csrc.nist.gov/pubs/sp/800/207/final
    title: "SP 800-207, Zero Trust Architecture (NIST)"
    checked: 2026-11-24
    expect: ["zero trust"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "SP 800-53 Rev. 5, Security and Privacy Controls (NIST)"
    checked: 2026-11-24
    expect: ["controls"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A regional insurance company failed part of an external audit. The auditor's finding reads: "Controls are listed by product name only. The organization cannot show which risks each control addresses or what happens if one fails." The new security manager gets a ticket: rebuild the control inventory so every control has a category, a type and a goal from the CIA triad, and propose how the company moves from a flat office network toward Zero Trust. She has three weeks before the follow-up review.

## What you need to know

### The CIA triad and non-repudiation

Most security goals fall under three properties.

- **Confidentiality**: only authorized people and systems can read the data. Encryption, access control and data classification serve it.
- **Integrity**: data and systems are not changed without authorization, and changes can be detected. Hashing, digital signatures and change control serve it.
- **Availability**: systems and data are there when authorized users need them. Redundancy, backups and capacity planning serve it.

**Non-repudiation** adds a fourth idea: someone who performed an action cannot credibly deny it. NIST describes it as protection against an individual falsely denying having performed a particular action. A digital signature made with a private key that only one person controls gives non-repudiation. A shared password does not, because anyone who knows it could have acted.

### Authentication, authorization and accounting (AAA)

- **Authentication** proves identity. A user types a password and approves a push prompt. A server presents a certificate.
- **Authorization** decides what the authenticated identity may do. A claims adjuster can read claim files but not change payment limits.
- **Accounting** records what happened: who logged in, from where, and what they changed. Logs make audits and investigations possible.

AAA applies to people and to systems. A device can authenticate to the network with a certificate, and a service account can be authorized for one database. RADIUS and TACACS+ servers are classic AAA servers for network access.

### Gap analysis

A **gap analysis** compares the current state with a target state, usually a framework or a policy. The insurance company's target might be a set of controls from NIST SP 800-53. Each missing or weak control is a gap, and the result is a prioritized plan. The audit finding above is a typical trigger for one.

### Zero Trust

Zero Trust assumes no implicit trust based on network location. Being on the office LAN does not make a request safe. NIST SP 800-207 describes an architecture where every access request to a resource is evaluated, and access is granted per session with least privilege.

The model splits into two planes:

- **Control plane**: the **policy engine** decides whether to grant access, using identity, device health, threat intelligence and other signals. The **policy administrator** carries out the decision by setting up or tearing down the session. Together they form the policy decision point.
- **Data plane**: the **policy enforcement point** sits in the traffic path and allows, monitors and ends connections as the control plane instructs.

Related ideas: **adaptive identity** (stronger checks when the risk is higher), **threat scope reduction** (small zones so a breach reaches little), and **policy-driven access control**.

### Physical security and deception

Physical controls protect buildings and hardware: **bollards** stop vehicles, **access control vestibules** (mantraps) allow one person through at a time, **fencing**, **lighting**, **security guards**, **video surveillance**, **access badges**, and **sensors** (infrared, pressure, microwave, ultrasonic).

Deception and disruption technology lures attackers so you can detect them: a **honeypot** (a fake system), a **honeynet** (a network of them), a **honeyfile** (a tempting fake document that alerts when opened) and a **honeytoken** (fake credentials or records that should never be used, so any use is an alert).

### Control categories

The category says **how** a control is implemented.

| Category | What it is | Examples |
|---|---|---|
| Technical | Enforced by hardware or software | Firewall rule, MFA, disk encryption |
| Managerial | Decisions and oversight | Risk assessment, security policy, vendor review |
| Operational | Carried out by people day to day | Security guard rounds, awareness training, log review |
| Physical | Protects the physical environment | Fences, locks, badge readers, bollards |

### Control types

The type says **what the control does** relative to an incident.

- **Preventive**: stops the event. A firewall blocks a port.
- **Deterrent**: discourages the attempt. A warning banner or a visible camera.
- **Detective**: finds the event during or after it. An IDS alert or a log review.
- **Corrective**: limits damage and restores. Restoring from backup, reimaging a laptop.
- **Compensating**: an alternative when the preferred control is not possible. Network isolation for a legacy system that cannot be patched.
- **Directive**: tells people what to do. A policy or a sign that says "badge required".

One control can have more than one type. A camera deters and detects. Defense in depth, as NIST describes it, layers several controls so that the failure of one does not expose the asset.

## How it works in practice

The security manager rebuilds the inventory as a table. Each row gets a category, a type, the CIA property it protects, and what backs it up.

```text
Control                         Category     Type          Protects  Backup layer
------------------------------  -----------  ------------  --------  ------------------------
Badge readers on server room    Physical     Preventive    C, I, A   Camera + guard rounds
CCTV in lobby                   Physical     Deterrent,    C, A      Visitor log
                                             detective
EDR agent on laptops            Technical    Detective,    C, I      Network IDS
                                             corrective
Acceptable use policy           Managerial   Directive     C, I      Annual training
Quarterly access review         Operational  Detective     C         Automatic deprovisioning
Isolated VLAN for legacy claims Technical    Compensating  C, I      Jump host with MFA
  server (cannot be patched)
Nightly immutable backup        Technical    Corrective    A, I      Offsite copy
```

### Mapping to the audit finding

The auditor asked what happens if one control fails. The "Backup layer" column answers it. If the badge reader fails open, the camera and the guard still detect entry. That is defense in depth in a form an auditor can check.

### Planning the move to Zero Trust

The manager writes a three-step plan:

1. Put the claims application behind an identity-aware access proxy. The proxy is the policy enforcement point.
2. Feed the policy engine with identity (MFA status), device health from the EDR agent, and location. Unknown devices get no access to claims data.
3. Remove the rule that trusts any device on the office VLAN. Being inside the building no longer grants access by itself.

### Placing a honeytoken

She also creates a fake service account named like the real ones, with no legitimate use, and adds an alert for any logon attempt with it. Any hit means someone is harvesting and testing credentials.

## Common pitfalls

- **Mixing up category and type.** "Physical" is a category. "Preventive" is a type. A badge reader is both a physical control and a preventive control.
- **Calling a policy a technical control.** A password policy document is managerial or directive. The setting that enforces password length in the directory is technical.
- **Treating compensating controls as permanent.** They cover a gap. Record the risk and a review date.
- **Thinking Zero Trust is a product.** It is an architecture and a set of principles. Products implement parts of it.
- **Forgetting that shared accounts break non-repudiation and accounting.** Use named accounts so actions trace to one person.

## Exam focus

- Classify a control by category (technical, managerial, operational, physical) and by type (preventive, deterrent, detective, corrective, compensating, directive).
- Explain confidentiality, integrity, availability and non-repudiation, and pick the control that serves each.
- Distinguish authentication, authorization and accounting in a scenario.
- Identify the Zero Trust components: policy engine, policy administrator, policy enforcement point.
- Recognize physical controls and deception tools such as honeypots and honeytokens.

## Summary

- CIA is confidentiality, integrity and availability. Non-repudiation stops credible denial of an action.
- AAA is authentication, authorization and accounting.
- Gap analysis compares the current state with a target framework and drives a plan.
- Zero Trust removes trust based on location and checks each request through a policy decision point and an enforcement point.
- Categories describe how a control works. Types describe what it does.
- Defense in depth layers controls so one failure does not expose the asset.
