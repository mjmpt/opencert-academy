---
id: sp8-l-1.1
exam: secplus-v8
exam_version: "V8, launched 2026-11-17, retirement estimated 3 years after launch"
objective_ids: [sp8-1.1]
lang: en
title: "Security concepts and controls: CIA, AAA, Zero Trust, and control categories and types"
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

:::brief Audit finding: controls without goals or fallback layers
A regional insurance company failed part of an external audit. The auditor's finding reads: "Controls are listed by product name only. The organization cannot show which risks each control addresses or what happens if one fails." The new security manager opens ticket `SEC-1042`: rebuild the control inventory so every control has a category, a type, and a goal from the CIA triad, and propose how the company moves from a flat office network toward Zero Trust. She has three weeks before the follow-up review.
:::

## Core properties: CIA triad, non-repudiation, and AAA

Security decisions become much easier when you tie every tool and policy back to the property it protects. Most operational goals fall under three properties known as the **CIA triad**:

- **Confidentiality**: only authorized people and systems can read the data. Encryption, access control, and data classification protect it. If a claims adjuster accidentally emails an unencrypted spreadsheet of policyholder records to the wrong domain, confidentiality fails.
- **Integrity**: data and systems are not changed without authorization, and unauthorized changes can be detected. Hashing, digital signatures, database constraints, and change control protect it. If an attacker alters an account number inside a payment batch without triggering an alert, integrity fails.
- **Availability**: systems and data are accessible when authorized users need them. Redundancy, backups, load balancing, and capacity planning protect it. If a misconfigured firewall rule blocks claims processing for four hours during peak hours, availability fails.

**Non-repudiation** adds a fourth property that auditors ask for directly: someone who performed an action cannot credibly deny doing it. NIST defines it as protection against an individual falsely denying having performed a particular action. A digital signature created with a private key that only one person controls provides non-repudiation. A shared administrator password does not, because anyone who knows that password could have run the command.

Alongside CIA sits **AAA**, which structures how systems handle identity and accountability:

- **Authentication** proves identity. A user enters a password and approves a phishing-resistant passkey prompt. A managed laptop presents a device certificate.
- **Authorization** decides what the authenticated identity is allowed to do. A claims adjuster can read claim files but cannot raise payout limits or export the full database.
- **Accounting** records what happened: who logged in, from which device and IP address, when the session began, and which objects changed. Logs make audits, chargebacks, and incident investigations possible.

AAA applies to machine identities as well as humans. A network switch authenticates users via 802.1X against a RADIUS server, while administrators authenticating to network hardware often rely on TACACS+ for command-level authorization and accounting. Service accounts authenticate with certificates or short-lived tokens rather than static passwords whenever the platform supports them.

## Measuring gaps and moving to Zero Trust

A **gap analysis** compares the current security posture against a target state, usually a framework such as NIST SP 800-53 or an internal policy standard. Every missing, weak, or undocumented control becomes a gap recorded with an owner, a priority, and a remediation timeline. The regional insurer's audit finding is a textbook trigger for a formal gap analysis because management knows what products it bought, not whether they cover required outcomes.

**Zero Trust** replaces the old assumption that anything inside the corporate LAN deserves implicit trust. As described in NIST SP 800-207, every access request to a resource is evaluated dynamically, and access is granted per session with least privilege. Being plugged into an office Ethernet jack or connected over a legacy VPN grants zero standing trust.

The NIST SP 800-207 logical architecture separates decision-making from traffic forwarding across two planes:

| Plane | Component | Responsibility |
|---|---|---|
| Control plane | Policy engine (PE) | Evaluates identity, device posture, threat intelligence, and policy to decide allow or deny |
| Control plane | Policy administrator (PA) | Establishes or terminates the communication path based on the PE decision (PE and PA form the PDP) |
| Data plane | Policy enforcement point (PEP) | Sits in the traffic path, forwarding allowed sessions and blocking unauthorized requests |

Three supporting concepts keep Zero Trust practical in day-to-day operations: **adaptive identity** (requiring stronger authentication or blocking access when risk signals rise), **threat scope reduction** (shrinking network and identity blast radius so a single compromised endpoint cannot move freely), and **policy-driven access control** (centralizing rules rather than scattering exceptions across dozens of appliances).

:::predict Before reading the control table, classify these two items
A physical turnstile at the data center entrance requires a badge scan and stops tailgating. A written Acceptable Use Policy forbids employees from connecting personal USB drives to workstations. For each one, identify its **category** (technical, managerial, operational, physical) and its **type** (preventive, deterrent, detective, corrective, compensating, directive).

Turnstile: **Physical** category, **preventive** type (stops unauthorized physical entry). Acceptable Use Policy: **Managerial** category, **directive** type (tells staff what behavior is expected). A policy document is never a technical control; the endpoint software that blocks USB storage is the technical control.
:::

## Classifying controls: category versus type

Auditors get frustrated when teams confuse **how** a control is implemented (its category) with **what** it does relative to an incident (its type). Separating the two axes lets you prove you have layered coverage, or **defense in depth**, so the failure of a single mechanism does not expose the asset.

| Category | How it is implemented | Concrete examples |
|---|---|---|
| Technical | Enforced automatically by hardware, firmware, or software | Firewall rules, MFA, full-disk encryption, EDR |
| Managerial | Driven by governance, risk decisions, and leadership oversight | Risk assessments, security policies, vendor reviews |
| Operational | Executed by people in recurring day-to-day procedures | Guard patrols, log triage, quarterly access reviews |
| Physical | Protects buildings, rooms, cabling, and physical assets | Bollards, fences, access control vestibules, badge readers |

Control **types** describe the timing and purpose of the control:

- **Preventive**: stops an event before it succeeds (firewall block rule, lock, least-privilege IAM policy).
- **Deterrent**: discourages an attempt without physically stopping it (warning banner, visible camera, security signage).
- **Detective**: identifies an event during or after it occurs (IDS alert, SIEM correlation rule, badge audit log).
- **Corrective**: limits damage and restores normal state (restoring an immutable backup, reimaging an infected host, killing a malicious process).
- **Compensating**: substitutes an alternative safeguard when the preferred control is impractical (isolating an unpatchable legacy server on its own VLAN behind a jump host with MFA).
- **Directive**: states rules and guides human behavior (written policy, standard operating procedure, "Authorized personnel only" sign).

One control often serves multiple types. A visible lobby camera acts as a deterrent to casual intruders and a detective control during an investigation.

Physical security and deception tools round out the defense-in-depth toolkit. **Bollards** stop vehicle impacts, **access control vestibules** (mantraps) restrict entry to one person at a time, and **sensors** (infrared, pressure, microwave, ultrasonic) detect motion inside secured zones. Inside the network, deception technology lures attackers so defenders spot them early: a **honeypot** mimics a tempting target host, a **honeynet** links multiple decoys together, a **honeyfile** is a decoy document that alerts when opened, and a **honeytoken** is a fake credential or API key that has no legitimate use, meaning any attempt to authenticate with it signals compromise immediately.

## Rebuilding the insurer's control inventory

The security manager maps every major control into a single reviewable table so the auditor can trace each product to its category, type, CIA objective, and backup layer:

```text
Control                           Category     Type                  Protects  Backup layer
--------------------------------  -----------  --------------------  --------  -------------------------
Badge readers on server room      Physical     Preventive            C, I, A   CCTV + guard rounds
CCTV in main lobby                Physical     Deterrent, detective  C, A      Signed visitor log
EDR agent on corporate laptops    Technical    Detective, corrective C, I      Network IDS sensor
Acceptable use policy             Managerial   Directive             C, I      Annual awareness training
Quarterly user access review      Operational  Detective             C         Automated offboarding
Isolated VLAN for legacy claims   Technical    Compensating          C, I      MFA-enforced jump host
Nightly immutable backup          Technical    Corrective            A, I      Offline offsite replica
```

That final column answers the auditor's core question: what happens when one layer fails? If the badge reader fails open during a power fault, the camera feed and guard patrol still record who entered.

To kick off the Zero Trust transition without breaking production claims processing, the team sequences three concrete steps:

1. Place the claims web application behind an identity-aware access proxy that serves as the **policy enforcement point (PEP)**.
2. Configure the **policy engine** to evaluate MFA status, EDR device health posture, and risk score before allowing a session. Unmanaged devices are denied access to claims data.
3. Retire the legacy firewall rule that permits any device on the office VLAN direct access to application servers. Network location no longer substitutes for identity and posture checks.

Finally, she deploys a **honeytoken** service account named to resemble real batch accounts, with zero permissions and a high-severity SIEM alert on any logon attempt. Because no real workflow references it, a single hit reliably flags credential harvesting or lateral movement.

:::warning Avoid these classification mistakes during audits
Do not label a written policy as a technical control: the document is managerial and directive, while the directory setting enforcing it is technical. Do not treat compensating controls as permanent fixes; document the accepted residual risk, assign an owner, and set a review date. Above all, eliminate shared administrator accounts because they destroy both accounting and non-repudiation.
:::

:::exam-lens What SY0-801 tests on sp8-1.1
Expect short scenarios asking you to classify a single safeguard by **both** category and type, pick which CIA or non-repudiation property was violated, or distinguish authentication, authorization, and accounting. Know the three NIST SP 800-207 Zero Trust roles (policy engine, policy administrator, policy enforcement point) and remember that Zero Trust is an architecture, not a single vendor appliance.
:::
