---
id: cissp-l-7.2
exam: isc2-cissp
exam_version: "Exam outline effective 2024-04-15"
objective_ids: [cissp-7.2]
lang: en
title: "Conduct logging and monitoring activities"
summary: "How log management, SIEM, SOAR, IDPS, continuous monitoring, egress monitoring, threat intelligence and UEBA work together to detect attacks, and how to plan what to log, keep and review."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/92/r1/ipd
    title: "SP 800-92 Rev. 1 (initial public draft), Cybersecurity Log Management Planning Guide (NIST)"
    checked: 2026-11-25
    expect: ["log management"]
  - url: https://csrc.nist.gov/glossary/term/security_information_and_event_management
    title: "Security information and event management (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["event management"]
  - url: https://csrc.nist.gov/glossary/term/user_and_entity_behavior_analytics
    title: "User and entity behavior analytics (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["behavior"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An insurance company learns from a partner that its customer data is for sale on a criminal forum. The investigation shows the attackers were inside for 74 days. They logged in with a stolen VPN password, created a new admin account, compressed data on a file server and sent it out over HTTPS at night. Every one of those steps was logged somewhere. Nobody looked: the VPN logs stayed on the appliance, the domain controller logs rolled over after three days, and the SIEM received only firewall logs. The board asks how this can be prevented. The answer is a logging and monitoring program, not another tool.
:::

## What you need to know

### Log management first

Monitoring depends on logs that exist, are collected, are trustworthy and are kept long enough. NIST's log management guidance treats this as planning work:

- **What to log**: authentication events, privilege changes, account creation, access to sensitive data, configuration changes, security tool alerts, network connections at boundaries and DNS queries.
- **Where to collect**: send logs to a central platform, so attackers on one system cannot erase the only copy.
- **Time synchronization**: all sources use NTP, so events from different systems line up.
- **Integrity**: protect logs from change, with restricted access, write-once storage or hashing.
- **Retention**: keep logs long enough for investigations and legal requirements; 3 days is never enough.
- **Privacy**: logs contain personal data, so access and retention follow privacy rules.

### SIEM

A **security information and event management (SIEM)** system collects logs from many sources, normalizes them, correlates events across sources and raises alerts. Correlation is what found nothing in the scenario because only firewall data was present. A rule like "VPN login from a new country followed by creation of an admin account within one hour" needs both VPN and directory logs in the same place.

### SOAR

**Security orchestration, automation and response (SOAR)** tools run playbooks: they enrich alerts with context, open tickets, and can take actions such as disabling an account or isolating a host. SOAR speeds up response and reduces repetitive analyst work, but automated actions need careful testing and approval rules.

### IDS and IPS

**Intrusion detection systems (IDS)** detect and alert; **intrusion prevention systems (IPS)** sit inline and can block. They work on networks (NIDS, NIPS) or hosts (HIDS, HIPS). Detection methods are **signature-based** (known patterns; few false positives, misses new attacks) and **anomaly or behavior-based** (deviations from a baseline; can catch new attacks, more false positives). Endpoint detection and response (EDR) tools extend host detection with investigation and response features.

### Continuous monitoring

Continuous monitoring means ongoing, near-real-time awareness of security state: vulnerabilities, configuration drift, threats and control performance. It turns monitoring from an occasional project into a routine.

### Egress monitoring

**Egress monitoring** watches traffic leaving the organization. It looks for large or unusual uploads, connections to new or suspicious destinations, DNS tunneling, and data that matches sensitive patterns. **Data loss prevention (DLP)** tools inspect content leaving through email, web and endpoints. In the scenario, a large outbound transfer from a file server at night was the clearest sign.

### Threat intelligence

**Threat intelligence** provides information about adversaries, their techniques and indicators such as malicious IP addresses, domains and file hashes. It can be strategic (trends for leaders), operational (campaigns), tactical (techniques) or technical (indicators). Intelligence makes detection rules more relevant and helps prioritize alerts. Threat hunting uses intelligence and hypotheses to search for attackers who did not trigger alerts.

### UEBA

**User and entity behavior analytics (UEBA)** builds baselines of normal behavior for users, hosts and service accounts, and flags deviations: a user downloading far more files than usual, a service account logging in interactively, logins at unusual hours. UEBA helps detect insiders and attackers using valid credentials.

### Comparison

| Capability | Main question it answers |
|---|---|
| Log management | Do we have trustworthy records of what happened? |
| SIEM | Which events across systems belong together and need attention? |
| SOAR | How do we respond quickly and consistently? |
| IDS / IPS | Is known or abnormal attack traffic present, and can we block it? |
| Egress monitoring and DLP | Is data leaving that should not? |
| Threat intelligence | Who is likely to attack us and how? |
| UEBA | Is someone behaving unlike their normal self? |

## How it works in practice

### Rebuilding the insurer's program

```text
Sources added to SIEM: VPN, domain controllers, cloud IdP, file servers (audit),
  EDR, proxy, DNS, firewall, email gateway, PAM
Retention: 90 days searchable, 1 year archived (legal review confirmed)
Time: NTP on all sources; SIEM alerts on sources that stop sending
Detection use cases (first 10):
  1. VPN login from new country + new device
  2. New member of privileged groups outside a change ticket
  3. Account created by non-IAM admin
  4. Large archive files created on file servers
  5. Outbound transfer > 2 GB from a server to a new destination
  6. Service account interactive logon
  7. Impossible travel for any user
  8. Known-bad indicators from threat intelligence feeds
  9. EDR high-severity alerts
 10. Log source silent for > 1 hour
SOAR playbook for use case 2: enrich with ticket lookup; if no ticket, disable the
  account change, page the on-call analyst
```

### Testing that detection works

The team runs simulated attacker steps each quarter and checks which use cases fired, how fast and whether an analyst acted.

:::predict The SIEM receives firewall events, but directory audit records stop arriving each evening and the alert for new privileged accounts depends on both sources. What should the monitoring owner do before tuning the alert?
The owner should restore and verify directory log collection, check time synchronization and retention, and alert on future source silence. The rule cannot correlate a privilege change with a boundary event when one source is missing. Analysts should test the complete path with an approved account change in a controlled window, confirm the event appears with the correct timestamp, and document who receives the alert. The team should preserve access controls on the central records so an administrator on the monitored system cannot quietly remove the only evidence. Only after data quality is established should analysts tune thresholds and review false positives. A useful service measure is the percentage of required sources reporting on schedule, paired with alert response time. This makes monitoring health visible instead of assuming that an installed connector is working. Compare the last directory event at the source with the last one received by the SIEM. Keep both timestamps with the incident record so that the next shift can confirm the gap has closed.
:::

```oca-lab
{
  "id": "cissp-72-log-triage",
  "type": "branch",
  "title": "Restore useful monitoring evidence",
  "start": "source",
  "nodes": {
    "source": {
      "prompt": "The privileged-account alert needs directory and firewall events, but directory logs stop arriving at 18:00. What is the first action?",
      "choices": [
        {
          "label": "Lower the alert threshold to compensate for missing events.",
          "verdict": "avoid",
          "outcome": "The missing evidence remains unavailable.",
          "explain": "Threshold changes cannot replace a silent source."
        },
        {
          "label": "Check the directory collector and restore verified delivery.",
          "verdict": "best",
          "outcome": "The rule can use both required event sources.",
          "explain": "Correlation depends on complete, timely input.",
          "next": "alert"
        }
      ]
    },
    "alert": {
      "prompt": "Collection is restored. How should the team confirm the alert works?",
      "choices": [
        {
          "label": "Assume the connector status proves the alert is effective.",
          "verdict": "avoid",
          "outcome": "The team has no evidence that correlation or routing works.",
          "explain": "A healthy connector alone does not test the use case."
        },
        {
          "label": "Use an approved test change and verify event, timestamp, alert, and analyst routing.",
          "verdict": "best",
          "outcome": "The complete detection path is demonstrated.",
          "explain": "A controlled test checks data and response together."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Buying a SIEM before deciding what to log.** Without the right sources, correlation finds nothing.
- **Short retention.** Attackers often stay for weeks; logs must outlive them.
- **Unsynchronized clocks.** Timelines become impossible to build.
- **Alert floods without tuning.** Analysts ignore noisy rules; tune and prioritize.
- **Ignoring outbound traffic.** Exfiltration is often the most visible step.
- **No monitoring of the monitoring.** Silent log sources must raise alerts.
:::

:::exam-lens Exam focus
- Describe log management needs: sources, centralization, time sync, integrity, retention.
- Explain SIEM correlation, SOAR automation and IDS/IPS detection methods.
- Explain egress monitoring, DLP and UEBA for data theft and insider detection.
- Describe types of threat intelligence and their use in detection and hunting.
:::

## Summary

- Monitoring starts with good logs: right sources, central collection, synced clocks, protected integrity and enough retention.
- SIEM correlates events across sources; SOAR automates response playbooks.
- Signature detection finds known attacks; anomaly detection can find new ones.
- Egress monitoring and DLP watch data leaving the organization.
- Threat intelligence and UEBA make detection relevant and catch misuse of valid accounts.
- Test detection regularly and alert when log sources go silent.
