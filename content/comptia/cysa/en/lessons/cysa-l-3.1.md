---
id: cysa-l-3.1
exam: cysa
exam_version: "V4 (CS0-004), launched 2026-06-23"
objective_ids: [cysa-3.1]
lang: en
title: "Attack methodology frameworks: Kill Chain, Diamond Model and MITRE ATT&CK"
summary: "How the Cyber Kill Chain, the Diamond Model of Intrusion Analysis and MITRE ATT&CK describe attacks, how they differ, and how an analyst uses them to structure investigations, detections and reports."
origin: ai-draft
sources:
  - url: https://attack.mitre.org/
    title: "MITRE ATT&CK"
    checked: 2026-11-24
    expect: ["tactics"]
  - url: https://attack.mitre.org/techniques/T1566/
    title: "Phishing, technique T1566 (MITRE ATT&CK)"
    checked: 2026-11-24
    expect: ["phishing"]
  - url: https://attack.mitre.org/techniques/T1059/001/
    title: "Command and Scripting Interpreter: PowerShell, technique T1059.001 (MITRE ATT&CK)"
    checked: 2026-11-24
    expect: ["powershell"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A regional insurer's SOC closes an incident: a phishing email led to a malicious macro, which ran an encoded PowerShell command, downloaded a loader and began scanning internal file servers before EDR isolated the laptop. The CISO asks the analyst team for two things: a clear explanation for the board of "how the attack worked", and a list of where the defenses should have stopped it earlier. A shared framework turns a pile of alerts into a story that both executives and engineers can act on.
:::

## What you need to know

### Why frameworks matter

Attack frameworks give analysts a common language. They help to:

- **Structure an investigation**: what happened before and after the alert you are looking at?
- **Find gaps**: which stages had no detection or prevention?
- **Communicate**: explain an incident to managers, other teams and partners consistently.
- **Plan detections and tests**: map rules, hunts and exercises to known adversary behavior.

### The Cyber Kill Chain

The Lockheed Martin **Cyber Kill Chain** describes an intrusion as seven stages:

1. **Reconnaissance**: research the target (employees, email formats, exposed services).
2. **Weaponization**: build the payload, for example a malicious document with a macro.
3. **Delivery**: send it (email, web, USB).
4. **Exploitation**: the payload runs by exploiting a flaw or user action.
5. **Installation**: malware establishes persistence.
6. **Command and control (C2)**: the attacker gains a channel to control the system.
7. **Actions on objectives**: data theft, encryption, sabotage.

The model's key idea is that **breaking any link stops the chain**, and that earlier stages are cheaper to defend. Its limits: it is linear, focused on perimeter malware intrusions, and less detailed about what happens inside the network after the first foothold.

### The Diamond Model of Intrusion Analysis

The **Diamond Model** describes each intrusion event with four core features connected as a diamond:

- **Adversary**: who is behind it.
- **Capability**: the tools and techniques used (malware, exploits).
- **Infrastructure**: what the adversary uses to deliver and control (domains, IPs, email accounts).
- **Victim**: the target (organization, person, system).

Additional meta-features include timestamp, phase, result, direction, methodology and resources. Analysts **pivot** from one vertex to another: from a malicious domain (infrastructure) to other victims who contacted it, or to other malware (capability) using the same server. The Diamond Model suits threat intelligence work and linking related events into activity threads.

### MITRE ATT&CK

**MITRE ATT&CK** is a public knowledge base of adversary behavior based on real-world observations. It is organized as:

- **Tactics**: the adversary's goals, such as Initial Access, Execution, Persistence, Privilege Escalation, Defense Evasion, Credential Access, Discovery, Lateral Movement, Collection, Command and Control, Exfiltration and Impact.
- **Techniques and sub-techniques**: how goals are achieved, each with an ID, for example **T1566 Phishing** and **T1059.001 PowerShell**.
- **Procedures**: specific examples of how groups and software used a technique.
- Data on **groups**, **software**, **mitigations** and **detections**.

Matrices exist for Enterprise (Windows, macOS, Linux, cloud, network, containers), Mobile and ICS. ATT&CK is much more detailed than the Kill Chain and covers post-compromise behavior well.

### Comparison

| Framework | Structure | Strength | Typical use |
|---|---|---|---|
| Cyber Kill Chain | 7 linear stages | Simple, shows early disruption points | Executive explanations, defense planning |
| Diamond Model | 4 vertices per event | Pivoting and linking events | Threat intelligence, attribution, campaign tracking |
| MITRE ATT&CK | Tactics, techniques, procedures | Detailed, shared IDs, detection mapping | Detection engineering, hunting, red/purple teaming, gap analysis |

### Testing methodologies

Organizations also use open methodologies for testing: the **OSSTMM** (Open Source Security Testing Methodology Manual) for operational security testing, and the **OWASP** testing guides for web applications. Red and purple teams often plan exercises around ATT&CK techniques so results map directly to detections.

### Where frameworks meet threat intelligence

Threat reports increasingly list ATT&CK technique IDs for each campaign. Analysts can compare those lists with their own coverage map and hunt for the techniques they cannot yet detect.

## How it works in practice

The insurer's incident mapped to both views:

```text
Kill Chain stage        ATT&CK tactic / technique                     Evidence
Delivery                Initial Access / T1566.001 Spearphishing Attachment   Email gateway log
Exploitation            Execution / T1204.002 Malicious File                  User opened .docm
Installation            Execution / T1059.001 PowerShell (encoded command)    EDR process tree
C2                      Command and Control / T1071.001 Web Protocols         Proxy log to new domain
Actions (start)         Discovery / T1135 Network Share Discovery             SMB scanning in EDR
```

From this, the team identifies gaps:

- **Delivery**: the gateway allowed macro-enabled documents from the internet. Action: block or sandbox them.
- **Execution**: PowerShell ran encoded commands from Office. Action: attack surface reduction rule blocking Office child processes; PowerShell logging.
- **C2**: the domain was 2 days old. Action: block newly registered domains at the proxy.
- **Detection**: share discovery was detected, but late. Action: alert earlier on unusual SMB enumeration.

A Diamond view of the same event links the C2 domain (infrastructure) to two other customers' reports in an ISAC feed, suggesting a campaign against the insurance sector.

### Using ATT&CK for coverage

Teams often build a **coverage map**: list the techniques most relevant to their threat profile, then mark which have prevention, detection, or nothing. The result guides the next quarter's detection work and the scope of purple team exercises. Keep it realistic: covering every technique is impossible; focus on the techniques your likely adversaries use.

Record the mapping in the incident report so future analysts can search past incidents by technique ID and see which controls failed or worked each time.

Review the mappings yearly.

### Worked example: report evidence without overstating a campaign

An analyst reviews an employee report of a suspicious attachment. The email gateway stored the message and delivery time. Endpoint telemetry shows that the recipient opened a document and that an office process started a script interpreter. Proxy records show a connection to a domain that the organization has not seen before. The endpoint was isolated before analysts confirmed any file access beyond the local workstation.

The Kill Chain gives the incident commander a concise sequence: delivery, execution, attempted communication, and containment. It also directs questions toward earlier disruption. Could the gateway have held the attachment? Did the endpoint control block the child process? Did proxy policy prevent or alert on the new destination? The team should not claim later stages such as collection or exfiltration when the available evidence ends at the attempted connection.

ATT&CK provides behavior labels for the report. The message can be described under the relevant phishing technique, and the observed script interpreter behavior can be mapped to the applicable execution technique if the process evidence supports it. The team records the technique IDs alongside the source event and timestamp. It does not map a behavior simply because it is common in threat reports. The mapping should help a later analyst find the same evidence and evaluate the detection.

The Diamond Model helps organize the event's possible relationships. The victim is the employee workstation. The observed script is evidence about capability, while the destination domain is a possible infrastructure indicator. The adversary remains unknown. Analysts can search authorized internal telemetry and trusted sharing channels for prior sightings of the domain. If a separate event contains the same indicator, that may support a relationship, but shared infrastructure can also be reused or misattributed. Preserve the source and confidence for each pivot.

The final report uses a timeline, a framework mapping, and a clear confidence statement. It lists confirmed actions, controls that worked, unresolved questions, and follow-up tasks. The SOC assigns one task to review email handling, another to validate endpoint policy, and a third to check whether the proxy generated the expected alert. The report is useful to leadership because it describes interruption points, and useful to engineers because each mapped behavior points to evidence they can inspect. Frameworks organize the work; they do not substitute for evidence.

:::predict The insurer has an email alert, an endpoint process record, and proxy traffic to a new domain, but no confirmed link between the domain and another incident. Which framework should shape the immediate incident report?
Use ATT&CK to label the observed behaviors and the Kill Chain to explain their sequence and possible disruption points. Keep the Diamond Model's infrastructure pivot as a hypothesis until evidence links the domain to other events. State what is observed separately from what is inferred, so a useful framework does not turn correlation into attribution.
:::

:::warning Common pitfalls
- **Treating the Kill Chain as complete.** It underplays insider threats and post-compromise activity.
- **Mapping alerts to ATT&CK without evidence**, which produces false confidence.
- **Chasing 100 percent ATT&CK coverage.** Prioritize by threat relevance.
- **Using frameworks only in reports.** Their value is in planning detections and tests.
- **Ignoring the Diamond Model's pivots**, missing related activity.
:::

:::exam-lens Exam focus
- Describe the stages of the Cyber Kill Chain and where defenses can break it.
- Explain the Diamond Model's vertices and how analysts pivot between them.
- Use MITRE ATT&CK tactics and technique IDs to describe behavior.
- Choose the right framework for a task and know OSSTMM and OWASP testing guides exist.
:::

## Summary

- The Kill Chain shows seven stages and early chances to stop attacks.
- The Diamond Model links adversary, capability, infrastructure and victim.
- ATT&CK provides detailed tactics and techniques with shared IDs.
- Map incidents to frameworks to find control gaps.
- Use coverage maps to plan detections and exercises.
