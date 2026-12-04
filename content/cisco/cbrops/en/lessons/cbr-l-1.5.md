---
id: cbr-l-1.5
exam: cbrops
exam_version: "v1.2 (200-201 CCNACBR)"
objective_ids: [cbr-1.5]
lang: en
title: "Defense in depth"
summary: "The principles of a layered defense strategy, the layers from policy and people to data, how layers compensate for each other's failures, and how a SOC uses defense in depth to catch an attack at a later layer."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/defense_in_depth
    title: "Defense-in-depth (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["defense-in-depth"]
  - url: https://csrc.nist.gov/glossary/term/least_privilege
    title: "Least privilege (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["least privilege"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A law firm suffered a near miss. An attacker sent a convincing phishing email to a paralegal, who entered her password on a fake login page. The attacker tried to sign in to the firm's email, but multifactor authentication blocked the attempt. The managing partner is relieved but asks the security team: "We spent money on an email filter, and it still let the email through. Why do we pay for so many products if one of them can fail?" The SOC lead uses the incident to explain defense in depth.

## What you need to know

### What defense in depth means

**Defense in depth** is a strategy that places multiple, independent layers of security controls so that if one layer fails, others still protect the asset. NIST describes it as integrating people, technology and operations to establish barriers across multiple layers and dimensions. No single control is perfect: filters miss new phishing, users click, patches lag, and software has unknown flaws. Layers turn a single failure into a contained event instead of a breach.

### The layers

A common way to picture the layers, from the outside in:

| Layer | Example controls |
|---|---|
| Policies, procedures and awareness | Security policy, acceptable use, user training, phishing simulations |
| Physical | Badge access, locked server rooms, cameras |
| Perimeter | Internet firewall, email filter, web proxy, DDoS protection |
| Network | Segmentation, internal firewalls, IPS, network access control |
| Host (endpoint) | Hardening, patching, EDR, host firewall, application allow lists |
| Application | Secure coding, input validation, WAF, authentication and authorization |
| Data | Encryption, classification, DLP, backups, access control lists |

Identity controls such as multifactor authentication (MFA) and least privilege run through all the layers.

### Principles behind the layers

- **Diversity of controls**: use different kinds of controls (technical, administrative, physical) and, where sensible, different vendors, so one weakness does not defeat several layers at once.
- **Prevent, detect, respond**: some controls block attacks, others detect what got through, others help recover. A layered design includes all three.
- **Least privilege**: each user and process has only the access it needs, so a compromised account or host can reach less.
- **Segmentation**: divide networks so that an attacker on one segment cannot freely reach others.
- **Assume breach**: design as if an outer layer has already failed; ask what stops the attacker next.
- **Monitoring at every layer**: logs from each layer let the SOC see where an attack was stopped or slowed.

### Defense in depth and the attack chain

Attackers must succeed at several steps: deliver, exploit, install, communicate, move laterally, and act on objectives. Each layer is a chance to break the chain. The phishing email got past the perimeter, and the user layer failed when the paralegal entered her password, but the identity layer (MFA) stopped the sign-in. Even if MFA had failed, conditional access, mailbox auditing and data controls could still have limited the damage.

### Controls by type

| Type | Purpose | Examples |
|---|---|---|
| Administrative | Rules and processes | Policies, training, background checks |
| Technical | Enforced by systems | Firewalls, encryption, MFA, EDR |
| Physical | Protect facilities and hardware | Locks, guards, cameras |

### Measuring the layers

A layered design is only useful if you know which layers work. After each incident or exercise, record which control stopped, detected or missed each step, as in the table below. Over a quarter, patterns appear: perhaps the email filter misses most new phishing domains, while MFA and sign-in risk detection catch nearly all credential use. That evidence tells management where to invest and which layers are carrying the load. Red team exercises and phishing simulations give the same evidence without waiting for a real attack.

### Layers in the cloud

Defense in depth applies to cloud services too, with different layers. The provider secures the physical data centers and the underlying platform. The customer still owns identity (MFA, least privilege roles), network rules (security groups, private endpoints), workload hardening, data encryption and logging. A storage bucket left public skips every network layer at once, which is why cloud configuration monitoring is its own layer.

## How it works in practice

The SOC lead reconstructs the phishing incident layer by layer for the managing partner.

```text
Incident INC-3318: credential phishing, paralegal account

Layer              Control                 Result
Awareness          Annual training          Failed: user entered password on fake page
Perimeter (email)  Email filter             Failed: new domain, no reputation yet
Perimeter (web)    Web proxy URL filter     Failed: page not yet categorized
Identity           MFA on email sign-in     STOPPED: attacker could not complete sign-in
Identity           Sign-in risk detection   Alerted: sign-in from new country, flagged high risk
SOC                SIEM alert + playbook    Detected: password reset forced, sessions revoked
Data               Mailbox and DLP          Not tested (attacker never got in)

Follow-up
  Report phishing domain to block lists; add to email filter
  Targeted training for the department
  Hunt: other users who visited the same URL (proxy logs) -> 2 found, passwords reset
```

### Answering the partner's question

Three layers failed: training, the email filter and the web filter. That is normal for a new phishing campaign. The identity layer held, and the monitoring layer turned the attempt into an alert and a quick response. If the firm had relied on the email filter alone, the attacker would now be reading client email. The products are not duplicates; each covers a different failure.

### Finding the weak layer

The review also shows that two more users visited the page. Their passwords were reset, and MFA had protected them too. The team adds a control that blocks sign-ins from countries where the firm has no staff, which adds one more layer for this attack path.

## Common pitfalls

- **Expecting any single control to be perfect.** Plan for each layer to fail sometimes.
- **Stacking identical controls.** Two filters with the same blind spot are not two layers.
- **Prevention only.** Without detection and response layers, a bypass goes unnoticed.
- **Flat networks.** Without segmentation, one compromised host can reach everything.
- **Ignoring people and process.** Training, procedures and least privilege are layers too.

## Exam focus

- Explain the goal of defense in depth: multiple independent layers so one failure does not cause a breach.
- Identify layers from policy and physical through perimeter, network, host and application to data.
- Describe supporting principles: diversity of controls, least privilege, segmentation, prevent, detect and respond.
- Analyze an incident to see which layer stopped or detected it.

## Summary

- Defense in depth layers people, technology and operations around assets.
- Each layer covers failures in others; no single control is enough.
- Include prevention, detection and response, and different control types.
- Least privilege and segmentation limit how far an attacker can go.
- Review incidents layer by layer to find and strengthen the weak points.
