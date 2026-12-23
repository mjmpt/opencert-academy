---
id: cc-l-5.3
exam: isc2-cc
exam_version: "exam outline effective 2026-09-01"
objective_ids: [cc-5.3]
lang: en
title: "Incident response: preparation, detection, containment, recovery and lessons learned"
summary: "What a security incident is, the incident response life cycle from preparation through detection and analysis, containment, eradication and recovery to post-incident review, plus the roles, communication and evidence handling that make it work."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/incident
    title: "Incident (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["incident"]
  - url: https://csrc.nist.gov/pubs/sp/800/61/r3/final
    title: "SP 800-61 Rev. 3, Incident Response Recommendations and Considerations for Cybersecurity Risk Management (NIST)"
    checked: 2026-11-24
    expect: ["incident response"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Ransomware alert triggers a coordinated incident response
At 08:40 on a Tuesday, the help desk of a regional insurance broker gets three calls: shared folders show files with a strange extension and a text file demanding payment. By 09:30 more departments are affected. Nobody knows who is in charge, someone switches off a file server (losing memory evidence), and the CEO hears about it from a customer. After recovery, the board asks the security lead to set up a real incident response capability.
:::

## Follow preparation, detection, containment, recovery, and lessons learned

### Events and incidents

- An **event** is any observable occurrence in a system or network, such as a login, a file change or a firewall block. Most are normal.
- An **adverse event** has a negative consequence, such as a system crash or malware execution.
- A **security incident** is an occurrence that actually or potentially jeopardizes the confidentiality, integrity or availability of information or systems, or violates security policies. Ransomware, a data leak and an unauthorized admin login are incidents.
- A **breach** is an incident in which data is confirmed to be accessed or disclosed without authorization. Breaches often trigger legal notification duties.

### Why a plan

Incidents are stressful and fast. Without a plan, people make decisions that destroy evidence, spread damage or delay recovery. An **incident response plan (IRP)** defines roles, procedures and communication in advance.

### The incident response life cycle

NIST's guidance (SP 800-61) now links incident response to the Cybersecurity Framework functions, but the classic phases remain the clearest way to learn it:

1. **Preparation**: policies, the IR plan, a trained team, contact lists, tools (EDR, SIEM, forensic kits), playbooks for common incidents, backups, and exercises. Preparation also includes reducing risk so fewer incidents happen.
2. **Detection and analysis**: spot signs of an incident from alerts, logs, users or third parties. Determine whether it is a real incident, its scope, the systems affected and its severity. **Prioritize** by business impact. Record everything with times.
3. **Containment**: stop the damage from spreading. **Short-term** containment isolates affected systems quickly (disconnect from the network, disable accounts, block addresses). **Long-term** containment applies temporary fixes while preparing a clean rebuild. Containment decisions balance stopping harm against preserving evidence.
4. **Eradication**: remove the cause: malware, attacker accounts, backdoors, exploited vulnerabilities.
5. **Recovery**: restore systems from clean backups or rebuilds, patch, monitor closely for signs of return, and return to normal operations in stages.
6. **Post-incident activity (lessons learned)**: within days, review what happened, what worked and what did not, and update controls, plans and training. Keep the final report.

Phases overlap in practice: containment, eradication and recovery often loop.

### Roles

- **Incident response team (CSIRT/CIRT)**: security staff who lead technical response.
- **Incident manager or lead**: coordinates, makes decisions, tracks actions.
- **IT operations**: isolate, restore and rebuild systems.
- **Management**: approve major decisions, such as shutting down a service.
- **Legal and compliance**: notification duties, evidence, contracts, law enforcement.
- **Communications / PR** and **HR**: internal and external messages; staff issues.
- **External partners**: forensic specialists, the cyber insurer, law enforcement, the internet provider.

### Communication

The plan defines who tells whom, when and how. Use **out-of-band** channels (phones, a separate chat) if email or the network may be compromised. Legal duties may require notifying regulators and affected people within set deadlines. Information shared outside the team is on a need-to-know basis.

### Evidence handling

If the incident might lead to legal action, insurance claims or disciplinary steps, handle evidence carefully:

- Capture **volatile data** first (memory, running processes, network connections) before powering off, if safe to do so.
- Make **forensic copies** (images) and verify them with hashes.
- Keep a **chain of custody** record: who collected each item, when, where it was stored and who accessed it.

### Playbooks

**Playbooks** give step-by-step actions for common incident types: ransomware, phishing with credential theft, lost laptop, data leak, DDoS. They make the first hour faster and more consistent.

### Severity and escalation

Not every incident needs the whole team at 3 a.m. A **severity scale** ties the response to impact:

- **Critical**: business operations stopped, sensitive data exposed or spreading malware. Full team, executives informed within an hour.
- **High**: significant systems affected or data at risk. Incident manager and technical leads.
- **Medium**: limited impact, contained to a few users or systems. Handled in working hours by the SOC.
- **Low**: minor policy breaches or failed attacks. Logged and reviewed.

Escalation rules say when an incident moves up a level, for example when a second department is affected or when personal data is confirmed to be involved.

### Learning from near misses

Events that almost became incidents, such as a phishing email that a user nearly opened, are worth a short review too. They show weaknesses without the cost of real damage.

```oca-lab
{
  "id": "cc-l-5-3-ir-triage",
  "type": "branch",
  "title": "Triage an active endpoint compromise",
  "prompt": "An alert reports suspicious outbound beaconing and rapid file encryption on a finance workstation. Choose the incident response steps.",
  "trademark": "Browser simulation aligned to the ISC2 Certified in Cybersecurity (CC) exam outline. ISC2 and Certified in Cybersecurity are trademarks of ISC2, Inc. OpenCert Academy is not affiliated with ISC2.",
  "start": "contain",
  "nodes": {
    "contain": {
      "prompt": "Encryption may spread to mapped network shares. What should the responder do first?",
      "choices": [
        {
          "label": "Isolate the workstation from the network while keeping it powered to preserve volatile evidence if authorized",
          "next": "lessons",
          "verdict": "best",
          "outcome": "Lateral spread stops while forensic artifacts remain intact for investigation",
          "explain": "Containment limits damage without destroying evidence needed to determine root cause."
        },
        {
          "label": "Immediately format the drive and return the laptop to the user",
          "verdict": "avoid",
          "outcome": "Forensic evidence is lost and the entry vector stays open",
          "explain": "Premature wiping hides how the attacker got in and whether other hosts are affected."
        }
      ]
    },
    "lessons": {
      "prompt": "After eradication and verified recovery from clean backups, what completes the incident lifecycle?",
      "choices": [
        {
          "label": "Run a blameless lessons-learned review and update controls and playbooks",
          "verdict": "best",
          "outcome": "The team closes root causes and improves future response readiness",
          "explain": "Post-incident activity turns findings into stronger preventive and detective controls."
        },
        {
          "label": "Skip the review since systems are back online",
          "verdict": "avoid",
          "outcome": "The same weakness remains likely to cause a repeat incident",
          "explain": "Lessons learned are essential to continuous security improvement."
        }
      ]
    }
  }
}
```

## Contain spread without destroying volatile forensic evidence

The security lead's new setup:

```text
IR plan approved by CEO; incident manager on call 24/7 (rota)
Severity levels: 1 (critical, business stopped) to 4 (low)
Playbook: ransomware
  Detect: EDR alert or user report -> SOC triage within 15 min
  Contain: isolate affected endpoints via EDR (do not power off);
           disable compromised accounts; block known C2 addresses
  Evidence: memory capture from 2 hosts; disk images; chain of custody form
  Notify: incident manager -> CEO, legal, insurer hotline within 1 h
  Eradicate: remove malware, reset credentials, patch entry point
  Recover: restore from immutable backups; monitor 14 days
  Lessons learned: meeting within 5 working days; report to board
Exercises: tabletop every quarter; one technical drill per year
Out-of-band: phone tree and a separate messaging workspace
```

### The next incident

Six months later, EDR flags ransomware behaviour on one PC at 14:05. The SOC isolates it remotely at 14:12, memory is captured, and the incident manager informs leadership by 14:40. The entry point was a phishing attachment; the user's password is reset and the mail filter rule improved. Only one PC is rebuilt, and the lessons-learned report adds a new attachment type to the block list.

Keep incident response playbooks concise, accessible offline, and tested through tabletop exercises with legal, communications, and executive stakeholders. Define clear escalation criteria for high-impact scenarios such as ransomware, credential theft, or accidental AI data exposure so responders know when to notify leadership and external counsel. During an active event, maintain a timestamped decision log recording what was observed, which containment actions were taken, and who authorized them. Structured records protect both technical recovery and later regulatory reporting while giving the post-incident review factual evidence to strengthen controls.

:::predict A workstation shows active ransomware encryption. Should the first step be erasing and reimaging the disk immediately?
No. Isolate the host to contain spread while preserving evidence and assessing scope before eradication and recovery.
:::

:::warning Avoid wiping an infected host before preserving evidence
- **Powering off systems first** and losing volatile evidence, when isolation would have been enough.
- **No clear incident manager**, so decisions stall.
- **Restoring from backups that are also infected.**
- **Skipping lessons learned** once systems are back.
- **Using compromised email** to coordinate the response.
:::

:::exam-lens Sequence incident response steps under time pressure
- Distinguish events, incidents and breaches.
- Put the incident response phases in order and know what each one does.
- Describe containment choices and evidence handling, including chain of custody.
- Identify incident response roles and communication needs.

Key takeaways:

- An incident threatens CIA or breaks policy; a breach confirms unauthorized data access.
- Phases: preparation, detection and analysis, containment, eradication, recovery, lessons learned.
- Contain quickly while preserving evidence.
- Roles, communication paths and playbooks are set before incidents happen.
- Lessons learned turn each incident into better controls.
:::
