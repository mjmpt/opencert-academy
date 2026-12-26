---
id: cbr-l-5.7
exam: cbrops
exam_version: "v1.2 (200-201 CCNACBR)"
objective_ids: [cbr-5.7]
lang: en
title: "Network profiling: throughput, ports, session duration and critical address space"
summary: "The baseline elements that describe normal network behaviour (total throughput, ports used, session duration, critical asset address space), how to build them from flow and log data, and how deviations reveal scanning, exfiltration, tunneling and unauthorized services."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/137/final
    title: "SP 800-137, Information Security Continuous Monitoring (NIST)"
    checked: 2026-11-25
    expect: ["continuous monitoring"]
  - url: https://datatracker.ietf.org/doc/html/rfc7011
    title: "RFC 7011, IP Flow Information Export (IPFIX) protocol (IETF)"
    checked: 2026-11-25
    expect: ["ipfix"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A retail chain's SOC has NetFlow from its data center core switches and firewall logs from every store. Alerts are noisy, and the SOC lead believes many real problems are missed because nobody knows what "normal" looks like. Last month a point-of-sale server sent data to an unknown host for nine days before a bank noticed fraud. The lead assigns an analyst to build a network profile for the payment environment: how much traffic it normally carries, which ports it uses, how long its sessions last, and which addresses belong to critical assets. Then the SOC will alert on deviations from that profile.
:::

## What you need to know

### What a network profile is

A network profile describes the normal behaviour of a network or segment so that unusual activity stands out. It is part of continuous monitoring as described in SP 800-137: the organization keeps ongoing awareness of its security state, and that requires a known baseline. The CyberOps blueprint names four elements of a network profile.

### Total throughput

Throughput is the amount of data passing through an interface or segment over time, usually in bits per second. A profile records typical values by hour and day, since traffic follows business patterns: a store network is busy during opening hours and nearly silent at 03:00. Throughput profiles reveal:

- Large unexpected transfers, for example data exfiltration at night.
- Denial-of-service floods.
- Unapproved backup jobs or software updates moved to a new time.

### Ports used

A profile lists the ports and protocols normally seen in each segment and direction. For a payment zone the list may be short: HTTPS to the payment processor, database ports to the application servers, DNS and NTP to internal servers, management protocols from the jump hosts. New ports are suspicious: a server that suddenly listens on TCP 4444, or outbound connections on high ports to the internet, may indicate a backdoor or command and control. Remember that attackers often use common ports such as 443 to blend in, so ports alone are not enough.

### Session duration

Session duration is the time between the start and end of a connection. Most web sessions are short; database connections from an application pool may last hours. Deviations to watch:

- Very long sessions to external hosts, which can be tunnels or interactive remote access.
- Many very short sessions to many hosts or ports, typical of scanning.
- Regular, evenly spaced short sessions to the same destination, typical of malware beaconing.

### Critical asset address space

The profile identifies the IP ranges and specific addresses of critical assets: payment servers, domain controllers, databases with customer data, management interfaces. Traffic to and from these addresses deserves stricter rules and closer monitoring. Any new host communicating with critical addresses, or any critical server talking to an address outside its usual peers, is worth investigating.

### Building the profile

Profiles are built from NetFlow or IPFIX records (RFC 7011 defines the IPFIX protocol), firewall logs, DNS logs and SNMP interface counters. A common approach is to collect at least two to four weeks of data, including a month-end period if business cycles matter, and then compute typical ranges per hour for each element. Profiles must be refreshed when the network changes, or they will produce false alerts.

### Statistical baselines and thresholds

A baseline is more useful when it records ranges, not single values. For each element the analyst can compute the median and a high percentile, such as the 95th or 99th, for each hour of the week. Alerts then trigger when a value goes above the high percentile for a set time, which reduces noise from normal peaks. For counts such as distinct destination ports, a fixed threshold is often enough, since normal hosts rarely contact more than a few ports. Each threshold should be documented with the data period used to set it, so it can be reviewed when the network changes.

### Profiling and encrypted traffic

Most traffic is now encrypted, so profiling relies on metadata: volumes, ports, durations, destinations, TLS server names and certificate details. This metadata is often enough to find exfiltration and beaconing, even when the content cannot be read. Profiling therefore stays useful as encryption spreads, and it complements content inspection where decryption is possible.

## How it works in practice

### The payment zone profile

After three weeks of flow data, the analyst writes the profile:

```text
Segment:      10.50.0.0/24 (payment servers), 10.50.1.0/24 (jump hosts)
Throughput:   08:00 to 22:00 local: 40 to 90 Mbps; 22:00 to 08:00: under 5 Mbps
Ports out:    TCP 443 to processor ranges only; UDP 53 and 123 to 10.0.0.10-11
Ports in:     TCP 1433 from 10.60.0.0/24 (app tier); TCP 22 and 3389 from jump hosts
Sessions:     processor HTTPS 1 to 5 s; app tier SQL pooled, up to 8 h
Critical IPs: 10.50.0.11 to 10.50.0.18 (payment DB and API)
```

### Alerts built from the profile

The SOC adds rules: outbound traffic from 10.50.0.0/24 to any destination outside the approved list; throughput above 10 Mbps between 22:00 and 08:00; any new listening port on the payment servers; any session longer than 30 minutes to an external host; and more than 50 distinct destination ports from one host in 5 minutes.

Replaying last month's flow data against the new rules, the analyst finds that the compromised server sent HTTPS traffic to an address not on the processor list every night between 02:00 and 02:20 for nine days, at about 8 Mbps. Two rules would have fired on the first night. The SOC lead uses this replay to justify the profile work to management.

:::warning Common pitfalls
- **Profiling too short a period.** Weekends and month-end look different.
- **Never updating the profile.** Network changes turn old baselines into noise.
- **Trusting ports alone.** Attackers use 443 and 53 to blend in.
- **Ignoring direction.** Outbound from critical servers is often more important than inbound.
- **No asset list.** Without critical address space, priorities are guesses.
:::

:::exam-lens Exam focus
- Name the four network profile elements: total throughput, ports used, session duration, critical asset address space.
- Link deviations to threats: high night throughput (exfiltration), new ports (backdoors), long sessions (tunnels), many short sessions (scans), regular sessions (beacons).
- Know that NetFlow and IPFIX are common data sources for profiling.
:::

## Case review: evidence, alternatives, and resolution

The Cyber Kill Chain can organize observable stages, such as delivery, execution, command and control, and actions on objectives. It is a planning aid, not proof that every event follows a fixed sequence. The Diamond Model relates an adversary, capability, infrastructure, and victim, while meta-features such as time and direction help describe the relationship. In this case, the analyst has observations about a script, a recurring connection, and a victim asset. The business integration is a competing explanation that should be tested against deployment records, script signature and path, destination ownership, and expected timing. Without evidence identifying an operator, the adversary feature remains unknown. Without recovering or characterizing the script, capability is only partially understood. A recurring connection may resemble command and control, but regularity alone also fits polling integrations and monitoring agents. ATT&CK can help label observed techniques when the evidence supports a mapping; it should not fill gaps with assumed intent. Document each fact with its source and confidence, then state hypotheses separately. If the destination and script match approved integration configuration and the service owner confirms the schedule, classify the activity as authorized while preserving the rationale. If they do not match, scope related endpoints and escalate under policy. The models are useful because they expose missing evidence and guide defensive questions. They become misleading when an analyst forces an event into every phase or treats infrastructure overlap as attribution. Keep the conclusion proportional to the evidence.

## Summary

- A network profile describes normal so deviations stand out.
- Throughput shows unusual volume by time of day.
- Ports used reveal new services and channels.
- Session duration exposes tunnels, scans and beacons.
- Critical asset address space focuses monitoring where it matters most.

```oca-lab
{
  "id": "cbrops-5-7-branch-decision",
  "type": "branch",
  "title": "Use models without overclaiming",
  "prompt": "Choose the response supported by the evidence, then reassess after the new case fact appears.",
  "start": "models",
  "nodes": {
    "models": {
      "prompt": "A script runs and makes regular encrypted connections. The service owner says it is an integration, but no current deployment record is available. What should the analyst conclude now?",
      "choices": [
        {
          "label": "Record the process and connection as observations, keep intent and attribution unknown, and test the integration claim against configuration and owner records.",
          "verdict": "best",
          "outcome": "The record separates observed network activity from inferred intent.",
          "explain": "This describes evidence precisely while evaluating a competing explanation. Map techniques only where observed behavior supports the mapping.",
          "next": "followup"
        },
        {
          "label": "Label the activity command and control and attribute it to a named adversary based on regular timing.",
          "verdict": "avoid",
          "outcome": "The report attributes a routine pattern without corroboration.",
          "explain": "Regular timing does not establish malicious intent or attribution. The available facts support a hypothesis, not a named actor."
        }
      ]
    },
    "followup": {
      "prompt": "The approved configuration matches the process path, destination, and schedule. What is the proportionate disposition?",
      "choices": [
        {
          "label": "Close as authorized with the confirming records and rationale attached, while retaining the evidence trail.",
          "verdict": "best",
          "outcome": "The closure records why the integration matches approved behavior.",
          "explain": "The matching configuration and schedule support the business explanation. Document why the activity is considered authorized."
        },
        {
          "label": "Keep treating the connection as confirmed malicious because encrypted traffic cannot be inspected.",
          "verdict": "avoid",
          "outcome": "A verified service continues to generate an unwarranted incident.",
          "explain": "Encryption limits content visibility but does not itself indicate maliciousness. Available configuration evidence supports the authorized integration."
        }
      ]
    }
  }
}
```

:::predict A sensor sees a document open, a script execute, and a recurring outbound connection from a workstation. No malware file is recovered, and the account owner says the connection is part of a business integration. How can the analyst use the Cyber Kill Chain and Diamond Model without turning sequence into a claim about attribution?
Describe the script and recurring connection as observations, keep attribution unknown, and test the integration explanation against deployment, destination, and schedule records. Revisit the evidence before escalating the conclusion.
:::
