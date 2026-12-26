---
id: ccsp-l-5.6
exam: isc2-ccsp
exam_version: "Exam outline effective 2026-08-01"
objective_ids: [ccsp-5.6]
lang: en
title: "Managing security operations: SOC, monitoring, incident management and vulnerability assessment"
summary: "How to run security operations for the cloud: the security operations center, intelligent monitoring of security controls (firewalls, IDS, IPS, honeypots, network security groups), log capture and analysis with SIEM, incident management and vulnerability assessments."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/61/r3/final
    title: "NIST SP 800-61 Rev. 3, Incident Response Recommendations"
    checked: 2026-11-24
    expect: ["incident response"]
  - url: https://csrc.nist.gov/glossary/term/honeypot
    title: "Honeypot (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["honeypot"]
  - url: https://csrc.nist.gov/glossary/term/security_information_and_event_management
    title: "SIEM (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["security information and event management"]
  - url: https://csrc.nist.gov/pubs/sp/800/115/final
    title: "NIST SP 800-115"
    checked: 2026-11-24
    expect: ["security testing"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A growing fintech has security tools in every cloud account but no one watching them consistently. Alerts go to a shared mailbox, two analysts work office hours, firewall and security group changes are not monitored, and the last vulnerability scan was before a major platform rebuild. The board approves a security operations function. The cloud security manager must design the SOC, its monitoring, incident handling and vulnerability management.
:::

## What you need to know

### The security operations center

A **SOC** monitors, detects, analyzes and responds to security events. Models: in-house, outsourced (managed detection and response), or hybrid. Key elements: people (tiered analysts, threat hunters, incident responders, engineers), processes (playbooks, escalation, shift handover), and technology (SIEM, SOAR, EDR, cloud security posture and threat detection services).

### Intelligent monitoring of security controls

Security controls must themselves be monitored:

- **Firewalls and network security groups**: rule changes, denied traffic patterns, unexpected allows.
- **IDS and IPS**: alerts on known attack signatures and anomalies; tuning to reduce noise.
- **Honeypots and honeytokens**: decoy systems, credentials or files that no legitimate user touches; any interaction is a high-fidelity alert.
- **Cloud-native threat detection**: provider services that analyze audit logs, DNS and flow data for suspicious behavior.
- **Endpoint detection and response (EDR)** on workloads.
- **Control health**: alerts when a control stops working (logging disabled, agent removed).

"Intelligent" monitoring means correlation, enrichment with context (asset criticality, user role, threat intelligence) and prioritization, so analysts see what matters.

### Log capture and analysis

A **SIEM** collects logs from cloud providers, identity providers, SaaS, workloads and network controls, normalizes them, correlates events, raises alerts and supports investigations. Good practice: defined use cases mapped to threats (for example MITRE ATT&CK techniques), tuned rules, retention matched to investigation and compliance needs, and protection of the SIEM itself.

### Incident management

NIST SP 800-61 Rev. 3 aligns incident response with the NIST Cybersecurity Framework functions (govern, identify, protect, detect, respond, recover). Practical incident management includes: preparation (playbooks, roles, tools, contacts), detection and analysis (triage, severity), containment, eradication and recovery, communication, and lessons learned. Cloud playbooks cover scenarios such as compromised credentials, exposed storage, malicious resource creation, and compromised workloads.

### Vulnerability assessments

Regular assessments find weaknesses before attackers: authenticated vulnerability scanning of workloads and images, cloud configuration assessments (posture management), web application scanning, and periodic penetration tests (within provider rules). Results are prioritized by severity, exploitability and exposure, assigned to owners and tracked to closure with SLAs. NIST SP 800-115 describes testing and assessment techniques.

### Threat intelligence and hunting

Monitoring improves with **threat intelligence**: indicators (malicious IPs, domains, file hashes) from commercial feeds, ISACs and providers, and knowledge of attacker techniques relevant to your sector. Enrich alerts with this intelligence and use it to write new detection rules. **Threat hunting** goes further: analysts form hypotheses ("an attacker with a stolen token would create access keys at night") and search data proactively for signs, finding attacks that rules missed. Findings from hunts become new automated detections.

### Coverage review

Map existing detections to MITRE ATT&CK cloud techniques and to the company's top risks, and identify gaps: techniques with no detection or log source. Review the map quarterly and plan new use cases where risk is high and coverage is low. Coverage maps also help explain to leadership what the SOC can and cannot see.

### Shared responsibility in detection

Providers detect threats to their infrastructure and may offer detection services, but customers must enable them, route findings to the SOC and respond. Agree with managed providers (MDR) which alerts they handle end to end, which they escalate, and what actions they may take on their own, such as disabling accounts.

## How it works in practice

The manager's design:

1. **Model**: hybrid SOC: an MDR provider covers 24x7 monitoring and first response; two internal analysts handle escalations, threat hunting and engineering.
2. **SIEM use cases** (first 30): impossible travel sign-ins, new admin role assignment, audit logging disabled, security group opened to the internet on sensitive ports, access key created for a privileged user, mass download from storage, crypto-mining indicators, honeytoken use.
3. **Honeytokens**: fake access keys placed in a code repository and a configuration file; any use triggers a critical alert.
4. **Control monitoring**: alerts on any change to firewall policies and network security groups in production, reviewed against change tickets.
5. **Playbooks** in SOAR for compromised credentials (disable keys, revoke sessions, review activity) and exposed storage (block public access, review access logs, notify owner).
6. **Vulnerability management**: daily image scanning, weekly authenticated workload scans, continuous posture checks, quarterly external penetration tests; SLA dashboard reviewed monthly.

A detection rule in plain form:

```
Use case: Security group opened to the internet on admin ports
Source: cloud audit logs (security group rule changes)
Condition: new ingress rule with source 0.0.0.0/0 or ::/0 AND port in (22, 3389, 5432, 3306)
Enrichment: account criticality, change ticket lookup
Severity: high (critical if production and no ticket)
Response: SOAR revokes the rule, notifies the owner and opens an incident
```

In the first quarter, mean time to detect drops from days to under an hour, and two honeytoken alerts reveal a leaked repository.

### Metrics for security operations

Measure mean time to detect, mean time to respond, alert volume and false positive rate per use case, coverage of critical log sources, and vulnerability SLA compliance. Use them to tune rules, add use cases and justify investment.

:::predict Evidence check: The security operations center sees an alert for an unusual change to a production identity policy. The service remains available, and the change ticket has no owner. How should the alert be triaged?

Treat the unowned policy change as a security event requiring prompt validation, even though availability is normal. Correlate the alert with approved change records, identity audit logs, and the responsible service owner. Preserve relevant records according to the incident process and escalate if authorization cannot be established. The SOC should document its decision, assign an incident owner, and check whether monitoring coverage includes the affected control. Service health alone does not determine security severity.
:::

:::warning Common pitfalls
- **Alerts to a shared mailbox.** Nobody owns them. Route to a SOC with triage and escalation.
- **Tools without tuning.** Noise hides real attacks. Tune and retire useless rules.
- **Not monitoring the controls themselves.** Disabled logging or opened rules go unnoticed. Alert on control changes.
- **No cloud-specific playbooks.** Responders improvise. Prepare playbooks for common cloud incidents.
- **Vulnerability findings without owners.** They never get fixed. Assign owners and SLAs.
- **Ignoring honeytokens.** They are cheap, high-fidelity detectors. Deploy them.

- **MDR scope unclear.** Alerts fall between provider and internal team. Agree responsibilities and actions in writing.
:::

:::exam-lens Exam focus
- Design a SOC model with people, processes and technology.
- Monitor security controls (firewalls, IDS, IPS, honeypots, security groups) intelligently.
- Capture and analyze logs with a SIEM and correlation use cases.
- Run incident management and vulnerability assessments with clear ownership.
:::

## Summary

- A SOC turns tools into detection and response through people and processes.
- Monitor controls and their changes, not just attacks.
- SIEM use cases mapped to threats give focused detection.
- Prepared cloud playbooks speed up response.
- Vulnerability management needs scanning, prioritization, owners and SLAs.
- Use threat intelligence, hunting and ATT&CK coverage maps to find and close detection gaps.
