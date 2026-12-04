---
id: sp8-l-4.4
exam: secplus-v8
exam_version: "V8, launched 2026-11-17, retirement estimated 3 years after launch"
objective_ids: [sp8-4.4]
lang: en
title: "\"Alerting and monitoring: SIEM, log aggregation, alert tuning, NetFlow, SNMP, syslog and SCAP\""
summary: "What to monitor, how logs become alerts, which tools and protocols carry the data, and how to keep alert volume useful."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/92/final
    title: "SP 800-92, Guide to Computer Security Log Management (NIST)"
    checked: 2026-11-24
    expect: ["log management"]
  - url: https://csrc.nist.gov/pubs/sp/800/137/final
    title: "SP 800-137, Information Security Continuous Monitoring (NIST)"
    checked: 2026-11-24
    expect: ["continuous monitoring"]
  - url: https://www.rfc-editor.org/rfc/rfc5424
    title: "RFC 5424, The Syslog Protocol (IETF)"
    checked: 2026-11-24
    expect: ["syslog"]
  - url: https://www.rfc-editor.org/rfc/rfc7011
    title: "RFC 7011, IP Flow Information Export (IPFIX) (IETF)"
    checked: 2026-11-24
    expect: ["IP Flow Information Export"]
  - url: https://learn.microsoft.com/en-us/azure/sentinel/overview
    title: "What is Microsoft Sentinel? (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["SIEM"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A university's two-person SOC receives about 6,000 alerts a day from its SIEM. Analysts close most of them without reading. During a review after a breach, the team finds that the alert which showed the attacker's first login from abroad fired on time, but was buried among 400 identical "failed login" alerts from a misconfigured printer. The CISO asks for a monitoring plan: what to collect, how to turn data into a few useful alerts, and how to prove the alerts work.

## What you need to know

### What to monitor

Monitoring covers three kinds of computing resources:

- **Systems**: servers, workstations, mobile devices. CPU, memory, disk, logons, process starts, security events.
- **Applications**: web servers, databases, business apps. Errors, authentication, admin actions, unusual queries.
- **Infrastructure**: firewalls, switches, routers, wireless, cloud control planes. Allowed and denied connections, configuration changes, flows.

NIST SP 800-137 describes information security continuous monitoring: maintaining ongoing awareness of security, vulnerabilities and threats to support risk decisions. Monitoring is a program, not a tool.

### Monitoring activities

- **Log aggregation**: collect logs from many sources into one place, with consistent time stamps and fields. NIST SP 800-92 covers log management: generation, transmission, storage, analysis and disposal.
- **Alerting**: rules or analytics that notify someone when a condition is met.
- **Scanning**: regular vulnerability and configuration scans feed the same view.
- **Reporting**: dashboards and summaries for owners and leadership.
- **Archiving**: keep logs for the period that investigations, contracts and laws require, often on cheaper storage.
- **Alert response and remediation**: triage, investigate, contain. **Quarantine** an infected host, for example.
- **Validation**: confirm the response worked.
- **Alert tuning**: adjust rules so true problems stand out. Remove noise sources, add thresholds, suppress known benign events, and add context.

### Tools

- **Security information and event management (SIEM)**: collects, normalizes, correlates and stores events and raises alerts. Microsoft Sentinel is an example of a cloud-native SIEM, which Microsoft also describes as including SOAR capabilities.
- **Agents and agentless collection**: agents run on hosts and send rich data. Agentless collection uses protocols such as syslog, APIs or remote queries.
- **Antivirus and EDR** alerts.
- **Data loss prevention (DLP)** alerts on sensitive data moving.
- **Vulnerability scanners** for exposure data.
- **Benchmarks** and **Security Content Automation Protocol (SCAP)**: SCAP is a NIST suite of specifications that lets tools express and check configuration baselines and vulnerabilities in a standard, machine-readable way.

### Protocols that carry monitoring data

- **Syslog**: RFC 5424 defines the message format, including a facility and a **severity** from 0 (Emergency) to 7 (Debug). Network devices and Linux systems send syslog to collectors.
- **SNMP traps**: devices send unsolicited alerts to a manager, such as "interface down" or "temperature high". Use SNMPv3 for authentication and encryption.
- **NetFlow and IPFIX**: flow records summarize conversations: source, destination, ports, protocol, bytes, time. RFC 7011 defines IPFIX, the IETF standard that grew out of NetFlow. Flows show who talked to whom without capturing content.

| Data source | Answers | Does not answer |
|---|---|---|
| Syslog from firewall | Which connections were allowed or denied | What was inside the traffic |
| NetFlow / IPFIX | Who talked to whom, how much, when | Payload content |
| SNMP traps | Device health and state changes | User activity |
| EDR telemetry | Processes, files, network per host | Traffic of devices without agents |
| Identity provider logs | Who signed in, from where, with which MFA | What they did inside each app |

### Correlation and context

A single event rarely proves an attack. Correlation joins events from different sources that share a user, a host or a time window. A failed login on its own is noise. A failed login, then a successful one from a new country, then a new inbox forwarding rule within twenty minutes, is a strong story. SIEM correlation rules and analytics express these chains. Context makes alerts easier to judge: asset criticality, the user's department, whether the host is a server or a laptop, and recent vulnerability findings. An alert that says "admin login outside hours on the payroll database server, user on leave according to HR" needs far less investigation than one that only lists an IP address.

### Log retention and integrity

Logs are evidence. Store them centrally, outside the reach of the systems that create them, so an attacker who controls a server cannot quietly delete its history. Protect them with access controls and, where needed, write-once storage or hashing. SP 800-92 also reminds teams to plan retention: keep enough history for investigations, but dispose of old logs according to policy.

## How it works in practice

The SOC rebuilds its alerting in three steps.

```text
Step 1: Noise review (top 10 rules by volume, last 30 days)
  Rule                         Alerts/day  True positives  Action
  Failed logon > 5 / 10 min       2,400          0          Fix printer service
                                                            account; exclude after fix
  Port scan detected                900          3          Raise threshold, add
                                                            asset criticality
  Admin logon outside hours         310          6          Keep, enrich with HR
                                                            on-call list
Step 2: High-value detections (must always page)
  Sign-in from new country + MFA change within 1 h
  New admin group member
  Security log cleared
  EDR isolation event
Step 3: Test each detection monthly with a safe simulation; record pass/fail.
```

### A syslog line and its meaning

```text
<134>1 2026-11-24T02:14:07Z fw-core-01 firewall 2211 DENY [origin ip="10.10.0.1"] deny tcp 203.0.113.50:51544
  -> 10.10.5.20:3389
```

The priority value 134 decodes to facility 16 (local0) and severity 6 (informational). The event shows an external address trying RDP on an internal server and being denied. One such line is normal. Hundreds from many addresses in a minute is a scan worth an alert.

### Using flows to spot exfiltration

NetFlow shows one lab server sending 40 GB to an unknown cloud address over six hours at night. No payload is needed to know this is unusual. The analyst opens an incident and checks the server's EDR timeline.

### Results

After a month, daily alerts drop from 6,000 to about 350, and each of the high-value detections has been tested. The analysts now read every page.

## Common pitfalls

- **Collecting everything and alerting on everything.** Volume hides the real signals. Tune by measuring true positive rates.
- **Unsynchronized clocks.** Correlation fails if sources disagree on time. Use NTP everywhere.
- **Suppressing a noisy rule instead of fixing the source.** The printer's broken account was the real problem.
- **Never testing detections.** Simulate attacks to confirm rules fire.
- **Using SNMPv1 or v2c with default community strings.** Use SNMPv3.
- **Archiving logs for too short a time.** Many breaches are found months later.

## Exam focus

- List what to monitor in systems, applications and infrastructure.
- Explain log aggregation, alerting, archiving, quarantine and alert tuning.
- Compare SIEM, agents and agentless collection, DLP, scanners and SCAP benchmarks.
- Choose the right data source: syslog, SNMP traps, NetFlow/IPFIX, EDR, identity logs.

## Summary

- Monitoring covers systems, applications and infrastructure as an ongoing program.
- Aggregate logs centrally with good time sync, then alert on what matters.
- Tune alerts by fixing noise sources and measuring true positives.
- Syslog carries events with severity levels, SNMP traps report device state, NetFlow and IPFIX summarize traffic.
- SCAP lets tools check configurations against benchmarks in a standard format.
- Test detections regularly.
