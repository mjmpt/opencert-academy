---
id: cbr-l-1.9
exam: cbrops
exam_version: "v1.2 (200-201 CCNACBR)"
objective_ids: [cbr-1.9]
lang: en
title: "Spotting data loss in traffic profiles"
summary: "How to recognize potential data exfiltration from traffic profiles: unusual volumes, direction, destinations, timing, protocols and DNS patterns, with a worked example based on flow records and a baseline."
origin: ai-draft
sources:
  - url: https://attack.mitre.org/tactics/TA0010/
    title: "Exfiltration, tactic TA0010 (MITRE ATT&CK)"
    checked: 2026-11-25
    expect: ["exfiltration"]
  - url: https://csrc.nist.gov/glossary/term/data_loss
    title: "Data loss (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["data loss"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A pharmaceutical company's network team notices that the monthly internet bill jumped, and forwards a chart to the SOC. Outbound traffic from the research VLAN, normally a trickle, shows a block of several gigabytes leaving every night between 01:00 and 04:00 for the past week. Nobody on the research team works at night. The SOC manager asks the analyst on duty to decide whether this is data loss, and to show the evidence that supports the conclusion.
:::

## What you need to know

### Data loss and exfiltration

**Data loss** is the exposure of sensitive data to unauthorized parties, or its loss to the organization. **Exfiltration** is the attacker's deliberate transfer of data out of the network. MITRE ATT&CK treats exfiltration as a tactic with several techniques: over the command and control channel, over an alternative protocol, to cloud storage, over web services, in scheduled transfers, and with size limits to avoid detection.

### Traffic profiles and baselines

A **traffic profile** describes normal traffic for a host, a group or a network segment: how much, in which direction, to where, when, and using which protocols. Profiles come from flow data (NetFlow or IPFIX), firewall and proxy logs, and DNS logs. Data loss stands out as a departure from that baseline.

### Signs of possible data loss

| Signal | What it looks like | Why it matters |
|---|---|---|
| Volume | Outbound bytes far above baseline for the host or segment | Large transfers of stolen data |
| Direction / ratio | Outbound much larger than inbound for a client that normally downloads more | Workstations usually receive more than they send |
| Destination | New external IPs or domains, file sharing services, unusual countries | Data sent to attacker infrastructure or personal storage |
| Timing | Transfers at night, weekends, or in regular intervals | Avoids notice; scheduled exfiltration |
| Protocol / port | Large transfers over DNS, ICMP, unusual ports, or long-lived sessions | Alternative channels used to evade controls |
| DNS patterns | Many long, random-looking subdomains to one domain | DNS tunneling can carry data in queries |
| Chunking | Many transfers of similar size just under a threshold | Evades size-based DLP rules |
| Encryption | Archives or encrypted uploads from hosts that do not normally upload | Hides content from inspection |

No single signal proves exfiltration. A backup job, a software update server or a large legitimate upload can look similar. The analyst combines signals and checks for a business reason.

### Data sources

- **Flow records** show who talked to whom, when, for how long, and how many bytes in each direction.
- **Proxy logs** show URLs, user, upload size and user agent for web traffic.
- **DNS logs** show queried names, revealing tunneling or new domains.
- **DLP alerts** show sensitive content patterns where traffic can be inspected.
- **Endpoint data** shows which process sent the data.

### Thresholds and alert tuning

Many teams turn these signals into SIEM rules, for example "outbound bytes from a workstation greater than 10 times its 30-day average" or "more than 500 unique subdomains queried under one domain in an hour". Fixed thresholds are easy to explain but generate noise when normal behavior changes; per-host baselines adapt better. Start with alerts that combine two or more signals, such as unusual volume to a destination never seen before, which cuts false positives sharply. Review the alerts every month with the data owners, who know which large transfers are normal for their teams.

### Insider versus external exfiltration

The same signals appear whether an outside attacker or an employee moves the data. The difference is often in the account and the timing: an external attacker uses a compromised account at odd hours, while an insider may upload during working hours to a personal account just before leaving the company.

## How it works in practice

The analyst pulls flow records for the research VLAN and compares them with a 30-day baseline.

```text
Flow summary: research VLAN 10.20.30.0/24, 01:00 to 04:00, last 7 nights

Src IP        Dst IP          Dst port  Proto  Bytes out   Bytes in   Duration
10.20.30.47   203.0.113.88    443       TCP    6.1 GB      14 MB      2h 51m
10.20.30.47   203.0.113.88    443       TCP    5.8 GB      13 MB      2h 47m
... (one session per night, same pattern)

Baseline for 10.20.30.47 (30 days before): outbound avg 120 MB/day, inbound avg 900 MB/day
Ratio this week: outbound/inbound about 400:1 at night (baseline about 1:7)
Destination 203.0.113.88: first seen 8 days ago, hosting provider, no business relationship
```

### Building the case

- **Volume**: about 6 GB per night against a baseline of 120 MB per day.
- **Ratio**: the workstation sends hundreds of times more than it receives, opposite to its normal pattern.
- **Destination**: a new external address with no business use.
- **Timing**: always at night, same window, which suggests a scheduled task.
- **Protocol**: HTTPS on 443, so content is not visible on the network; the endpoint must show the rest.

The analyst asks the EDR for the process behind the sessions:

```text
Host 10.20.30.47 (RSCH-WS-112)
  01:00:03 schtasks task "SyncAgent" starts C:\ProgramData\sync\rclone.exe
  rclone.exe reads \\fileserver\research\trial-data\ (4,212 files)
  rclone.exe connects 203.0.113.88:443
```

A file transfer tool, launched by an unknown scheduled task, reading a research share and sending it to a new external server at night: the evidence supports data exfiltration. The analyst escalates to incident response, recommends isolating the host and blocking the destination, and asks the data owner which data was in the share.

### Ruling out the innocent explanation

Before escalating, the analyst checks the change calendar and asks IT whether any approved backup or cloud sync runs from that host. None does. That step matters: a misread backup job would waste an incident response team's night.

```oca-lab
{
  "id": "cbrops-traffic-case",
  "type": "branch",
  "title": "Assess the research-host transfer",
  "start": "baseline",
  "nodes": {
    "baseline": {
      "prompt": "A research host sends 6 GB nightly to a first-seen address against a 120 MB daily baseline. EDR shows an unknown task reading trial data. What should the analyst do first?",
      "choices": [
        {
          "label": "Preserve flow and endpoint evidence, identify the task and destination, and ask the trial-data owner whether an approved transfer exists.",
          "verdict": "best",
          "next": "scope",
          "outcome": "The size anomaly, process evidence, and data ownership are correlated without overstating what crossed the network.",
          "explain": "The combined signals support a suspected transfer investigation; flow volume alone cannot identify files or recipient retention."
        },
        {
          "label": "Call the transfer confirmed exfiltration and publish a list of exposed records from the flow volume.",
          "verdict": "avoid",
          "outcome": "The report claims file-level impact that the collected flow record cannot show.",
          "explain": "Use endpoint and data-access records to establish which data the task read and keep recipient scope open."
        }
      ]
    },
    "scope": {
      "prompt": "The data owner finds no scheduled export, and the task's creation time does not match an approved deployment. What is the next evidence-led step?",
      "choices": [
        {
          "label": "Clear the task and reboot the host before saving the records because the destination is first-seen.",
          "verdict": "avoid",
          "outcome": "Potentially useful process evidence is removed before the incident scope is assessed.",
          "explain": "Preserve task metadata and logs before remediation; a first-seen address alone does not establish what happened."
        },
        {
          "label": "Correlate EDR process lineage, share audit, DNS, authentication, and flow times, then follow the approved containment process for the host or account.",
          "verdict": "best",
          "outcome": "The team can assess data scope and limit further activity while preserving the original timeline.",
          "explain": "Independent records identify process, accessed objects, identity, and destination; document each source and remaining uncertainty."
        }
      ]
    }
  }
}
```

### Worked investigation: compare the transfer with its baseline

The research host's 6 GB nightly transfer is far above its 120 MB daily baseline, and an unknown task is reading trial data. Together these signals justify a suspected data-loss investigation, but they do not prove what the remote party received. Preserve the flow record, destination, task metadata, EDR process lineage, and data access logs before isolating or rebooting the host. Record whether the transfer happened in one session or in multiple chunks and whether the same pattern occurred on prior nights. This helps establish duration and recurrence without turning volume into a file inventory.

Ask the research data owner which trial share the task read, whether an approved export or backup ran, and which identities were authorized. Compare the task's creation time, executable path, signer information, and account with change and software deployment records. If the owner confirms a scheduled transfer, verify the destination and file set against the approved job definition. If no approved job explains the traffic, preserve the uncertainty and follow the incident process to restrict the account or host while scope is assessed.

Build the timeline from independent sources: EDR process events, DNS resolution, firewall or flow records, authentication events, and the share's access audit. Each source answers a different question. A flow can show bytes and endpoints; EDR can show the reading process; the data audit can show object access; none alone proves recipient retention. Keep the destination reputation and any intelligence match as context, not as the only basis for calling the transfer exfiltration. Assign owners and a next review time so the evidence collection does not stall while containment decisions are made.

:::warning Common pitfalls
- **Judging by volume alone.** Backups and updates move large data too; check direction, destination and business reason.
- **No baseline.** Without normal values, you cannot say what is unusual.
- **Missing low-and-slow exfiltration.** Small, regular transfers below thresholds add up; look at totals over days.
- **Ignoring DNS.** Long random subdomains to one domain can carry data.
- **Stopping at the network.** Encrypted traffic needs endpoint data to identify the process and files.
:::

:::exam-lens Exam focus
- Identify traffic profile features that suggest data loss: volume, direction, destination, timing, protocol.
- Explain why a baseline is needed.
- Recognize exfiltration over alternative protocols such as DNS.
- Combine flow, proxy, DNS and endpoint data to confirm or rule out data loss.
:::

:::predict A research host sends 6 GB nightly to a first-seen address versus a 120 MB daily baseline; EDR shows an unknown task reading trial data. What is supported and what comes next?
The combined evidence supports suspected unauthorized transfer, not a proven list of exposed records. Preserve flow and endpoint data, identify the process and destination, and ask the data owner to assess the share.
:::

## Summary

- Data loss shows up as departures from a host or segment's traffic baseline.
- Watch outbound volume, upload-to-download ratio, new destinations, odd hours and unusual protocols.
- DNS tunneling and chunked transfers try to stay under the radar.
- Flow data shows the pattern; endpoint data shows the process and files.
- Always check for a legitimate business reason before escalating.
