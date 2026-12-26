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

:::brief Scenario
A threat intelligence analyst at an energy company is asked to brief the SOC on a phishing campaign that has hit three companies in the sector. The SOC has its own evidence from one blocked attempt: an email with a link to a fake login page, a domain registered two days earlier, and a second-stage payload seen in a sandbox. The SOC lead wants two things: to know where the company stopped the attack and where it could have stopped it earlier, and to build a picture of the attacker that can be shared with the other companies. The analyst uses the Cyber Kill Chain for the first question and the Diamond Model for the second.
:::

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

:::warning Common pitfalls
- **Mixing up weaponization and delivery.** Weaponization builds the package; delivery sends it.
- **Stopping at the first detection.** Ask where the chain could be broken earlier.
- **Leaving diamond corners empty.** Unknown is fine; mark it and keep pivoting.
- **Using only one model.** Each answers a different question.
- **Ignoring internal movement.** The Kill Chain covers it poorly; use ATT&CK there.
:::

:::exam-lens Exam focus
- Name the seven Kill Chain phases in order and place an event in the right phase.
- Name the four Diamond Model core features and describe pivoting.
- Know the meta-features: timestamp, phase, result, direction, methodology, resources.
- Explain how the Kill Chain, the Diamond Model and ATT&CK complement each other.
:::

## Case review: evidence, alternatives, and resolution

A short containment interval is not automatically a good outcome. The second case may have reduced spread quickly but caused avoidable service impact, while the first may reflect a complex scope or an agreed safe change window. Define each clock consistently: the start event, the stop event, time zone, pause rules, and whether acknowledgement, containment, eradication, or recovery is being measured. Preserve the timestamps from alert creation, analyst acknowledgement, incident declaration, approved action, and validation. Separate elapsed time from staffed working time if both are useful. Then compare case severity, initial scope, business criticality, staffing, dependencies, and confidence in the evidence. A fast metric achieved by prematurely closing an alert or selecting a blunt action rewards the wrong behavior. Pair speed measures with quality indicators such as recurrence, missed scope found later, customer impact, and completeness of records. Use a sample large enough to avoid treating one unusual case as a trend. Review outliers with responders to find bottlenecks in access, approvals, telemetry, or runbooks. The value of measurement is operational learning, not ranking analysts without context. In this example, the first case may be the stronger response if containment was deliberate and verified; the second needs review of dependency mapping and decision criteria. The metric alone cannot settle it.

## Summary

- The Kill Chain has seven phases, from reconnaissance to actions on objectives.
- Breaking any phase stops the attack; earlier breaks limit damage.
- The Diamond Model links adversary, capability, infrastructure and victim.
- Analysts pivot across diamond edges to find related activity.
- Use the Kill Chain for phases, the Diamond for intelligence and ATT&CK for detail.

```oca-lab
{
  "id": "cbrops-5-10-branch-decision",
  "type": "branch",
  "title": "Interpret response metrics",
  "prompt": "Choose the response supported by the evidence, then reassess after the new case fact appears.",
  "start": "metrics",
  "nodes": {
    "metrics": {
      "prompt": "Two incidents have different severity and business impact. One has a shorter containment time but caused a broad outage. What should the review do?",
      "choices": [
        {
          "label": "Compare the raw times and rank the responders by speed.",
          "verdict": "avoid",
          "outcome": "The ranking mixes different response conditions.",
          "explain": "Raw time ignores severity, scope, and service impact and can reward a harmful shortcut."
        },
        {
          "label": "Check clock definitions and case context, then pair elapsed time with impact, recurrence, and scope quality.",
          "verdict": "best",
          "outcome": "The review compares intervals with consistent start and end events.",
          "explain": "Consistent definitions and outcome measures make the comparison meaningful and support improvement rather than speed-only incentives.",
          "next": "followup"
        }
      ]
    },
    "followup": {
      "prompt": "The shorter response followed an unverified isolation of a shared service. What is the useful follow-up?",
      "choices": [
        {
          "label": "Review dependency mapping and authorization criteria, then assign corrective work with an owner and due date.",
          "verdict": "best",
          "outcome": "Dependency and approval delays now have an owner for follow-up.",
          "explain": "The review targets the process gap behind avoidable impact and creates a measurable improvement."
        },
        {
          "label": "Exclude the incident from all metrics so the reported average looks stable.",
          "verdict": "avoid",
          "outcome": "Dropping the slow case distorts the reported average.",
          "explain": "Removing an inconvenient outcome hides a real process weakness. Retain the record and explain any metric treatment transparently."
        }
      ]
    }
  }
}
```

:::predict During a review, one incident has a 12 minute detection time and a 4 hour containment time. Another was contained in 20 minutes but affected more endpoints because the first responder isolated a shared service without checking dependencies. Which response should be called better? Define the evidence and safeguards needed before comparing these outcomes.
The metric alone cannot rank the responses. Compare severity, impact, scope, timestamp definitions, and recurrence, then review the avoidable service impact in the second case. Revisit the evidence before escalating the conclusion.
:::
