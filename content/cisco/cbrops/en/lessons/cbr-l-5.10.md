---
id: cbr-l-5.10
exam: cbrops
exam_version: "v1.2 (200-201 CCNACBR)"
objective_ids: [cbr-5.10]
lang: en
title: "Classifying intrusion events with the Cyber Kill Chain and the Diamond Model"
summary: "Placing an event in one of the seven Cyber Kill Chain phases, describing it with the four core Diamond Model features (adversary, capability, infrastructure, victim) and their meta-features, and using both models alongside MITRE ATT&CK to plan detection and response."
origin: ai-draft
sources:
  - url: https://attack.mitre.org/resources/faq/
    title: "ATT&CK FAQ (MITRE ATT&CK)"
    checked: 2026-11-25
    expect: ["kill chain"]
  - url: https://attack.mitre.org/tactics/enterprise/
    title: "Enterprise tactics (MITRE ATT&CK)"
    checked: 2026-11-25
    expect: ["tactics"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A threat intelligence analyst at an energy company is asked to brief the SOC on a phishing campaign that has hit three companies in the sector. The SOC has its own evidence from one blocked attempt: an email with a link to a fake login page, a domain registered two days earlier, and a second-stage payload seen in a sandbox. The SOC lead wants two things: to know where the company stopped the attack and where it could have stopped it earlier, and to build a picture of the attacker that can be shared with the other companies. The analyst uses the Cyber Kill Chain for the first question and the Diamond Model for the second.

## What you need to know

### The Cyber Kill Chain

The Cyber Kill Chain, published by Lockheed Martin, describes an intrusion as seven phases an attacker must complete. Breaking any one link stops the attack.

1. **Reconnaissance.** Researching the target: harvesting email addresses, finding exposed services, studying staff on social media.
2. **Weaponization.** Building the attack package, such as a malicious document with an exploit or a fake login kit. Happens on the attacker's side.
3. **Delivery.** Sending the weapon: email, malicious website, USB drive, compromised supplier.
4. **Exploitation.** Triggering the code: a software flaw, a macro the user enables, or a user typing credentials into a fake page.
5. **Installation.** Placing malware or a backdoor and setting persistence on the victim system.
6. **Command and control (C2).** Opening a channel so the attacker can control the system remotely.
7. **Actions on objectives.** Doing what the attack was for: stealing data, encrypting files, disrupting operations or moving to other systems.

Defenders use the chain to map controls to phases and to ask: where did we detect or stop this, and where could we have done so earlier? The earlier the break, the lower the damage. The model is often criticized for focusing on the perimeter and on malware, and for describing internal movement poorly, which is one reason ATT&CK became popular.

### The Diamond Model of Intrusion Analysis

The Diamond Model describes every intrusion event with four core features, drawn as the corners of a diamond:

- **Adversary.** The actor behind the event: a person, group or organization. Often unknown at first.
- **Capability.** The tools and techniques used: malware, exploits, phishing kits, stolen credentials.
- **Infrastructure.** The physical or logical resources the adversary uses to deliver the capability and keep control: IP addresses, domains, email accounts, servers, cloud accounts.
- **Victim.** The target: a person, organization, system or asset. Victim persona (who) and victim assets (what) can be separated.

The edges link the features: an adversary develops a capability, uses infrastructure, and targets a victim. Analysts "pivot" across the edges. A known domain (infrastructure) can lead to other victims who contacted it, or to other malware (capability) that used it.

The model also defines meta-features: timestamp, phase (which can be a Kill Chain phase), result (success or failure), direction (for example victim to infrastructure), methodology (the general type of activity), and resources (what was needed, such as software, knowledge or funds). Two extended features are often discussed: socio-political (the relationship and motive between adversary and victim) and technology (the technology that links capability and infrastructure).

### Activity threads

Diamond events can be linked in sequence into an activity thread that follows an attack through Kill Chain phases. Threads from several victims can be grouped to show a campaign and the same adversary.

### Using them with ATT&CK

MITRE ATT&CK lists adversary tactics (the goal, such as initial access or exfiltration) and techniques (how). Its FAQ explains that it builds on kill chain ideas but goes into much more detail, especially after initial compromise. Many teams use the Kill Chain for a high-level view, the Diamond Model for intelligence and pivoting, and ATT&CK for specific detections.

### Courses of action by phase

The Kill Chain is often paired with a courses of action matrix: for each phase, the defender lists controls that detect, deny, disrupt, degrade, deceive or destroy. For delivery, detect might be email gateway alerts and deny might be blocking new domains. For C2, detect might be beacon analytics and disrupt might be DNS sinkholing. Filling in the matrix shows where the organization has many controls and where it has none, which guides investment.

## How it works in practice

### Mapping the blocked attempt to the Kill Chain

```text
Reconnaissance   staff emails harvested from a conference attendee list (intel report)
Weaponization    credential phishing kit cloned from the company VPN login page
Delivery         email "Updated shift rota" with link to vpn-portal-energyco[.]com
Exploitation     user enters credentials on fake page   <- would happen here
Installation     second-stage payload offered after "login" (sandbox)
C2               payload beacons to 198.51.100.77 over HTTPS (sandbox)
Actions          not reached
```

The SOC stopped the attack at delivery: the email gateway flagged the newly registered domain, and the user reported the email. The analyst notes that earlier breaks were possible: monitoring for look-alike domains of the company's name would have caught the domain two days earlier, during weaponization, when it was registered.

### Building the diamond

```text
Adversary       unknown; same kit and hosting seen at 3 sector companies
Capability      VPN phishing kit + HTTPS loader (hash 5e1a...c3b9)
Infrastructure  vpn-portal-energyco[.]com, 198.51.100.77, sender relay 203.0.113.19
Victim          shift supervisors at energy companies; VPN credentials
Meta            2026-11-24 07:12 UTC, phase delivery, result failed, direction infra to victim
```

The analyst pivots from the infrastructure corner: passive DNS shows two more look-alike domains on the same IP, one for a fourth energy company. That company is warned through the sector ISAC. The shared report uses the diamond so other analysts can pivot from any corner.

## Common pitfalls

- **Mixing up weaponization and delivery.** Weaponization builds the package; delivery sends it.
- **Stopping at the first detection.** Ask where the chain could be broken earlier.
- **Leaving diamond corners empty.** Unknown is fine; mark it and keep pivoting.
- **Using only one model.** Each answers a different question.
- **Ignoring internal movement.** The Kill Chain covers it poorly; use ATT&CK there.

## Exam focus

- Name the seven Kill Chain phases in order and place an event in the right phase.
- Name the four Diamond Model core features and describe pivoting.
- Know the meta-features: timestamp, phase, result, direction, methodology, resources.
- Explain how the Kill Chain, the Diamond Model and ATT&CK complement each other.

## Summary

- The Kill Chain has seven phases, from reconnaissance to actions on objectives.
- Breaking any phase stops the attack; earlier breaks limit damage.
- The Diamond Model links adversary, capability, infrastructure and victim.
- Analysts pivot across diamond edges to find related activity.
- Use the Kill Chain for phases, the Diamond for intelligence and ATT&CK for detail.
