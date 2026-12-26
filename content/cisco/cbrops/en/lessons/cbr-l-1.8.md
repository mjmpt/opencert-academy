---
id: cbr-l-1.8
exam: cbrops
exam_version: "v1.2 (200-201 CCNACBR)"
objective_ids: [cbr-1.8]
lang: en
title: "Data visibility challenges on the network, the host and in the cloud"
summary: "Why analysts cannot see everything (encryption, NAT, volume, retention, missing agents, cloud shared responsibility, ephemeral resources) and how to close visibility gaps on the network, on hosts and in the cloud."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/92/r1/ipd
    title: "NIST SP 800-92 Rev. 1 (initial public draft), Cybersecurity Log Management Planning Guide"
    checked: 2026-11-25
    expect: ["log management"]
  - url: https://csrc.nist.gov/pubs/sp/800/137/final
    title: "NIST SP 800-137, Information Security Continuous Monitoring"
    checked: 2026-11-25
    expect: ["continuous monitoring"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A retailer's SOC receives a tip from a payment card brand: cards used at its online store are appearing on a fraud forum. The analysts start an investigation and keep hitting walls. Web traffic to the store is HTTPS, so the network sensor sees only encrypted sessions. The store's containers live for a few hours and are replaced, and their logs were never shipped anywhere. The cloud storage bucket that hosts the checkout script has no access logging. The internal firewall logs are kept for seven days, but the breach may be months old. The CISO asks for a report on why the SOC could not see the attack, and what it needs to see the next one.
:::

## What you need to know

### Visibility is the base of detection

A SOC can only detect what it can see. Visibility means having the right data, from the right places, with enough detail, kept for long enough, and searchable when needed. Gaps come from technology, architecture and process. NIST guidance on log management and continuous monitoring both stress planning which data to collect and keeping it usable.

### Network visibility challenges

- **Encryption**: TLS hides payloads and URL paths; the sensor sees IP addresses, ports, timing, sizes and often the server name, but not content.
- **NAT and PAT**: many internal hosts share one public address, so an external log entry cannot identify the internal host without NAT translation logs.
- **Tunneling and VPNs**: traffic inside tunnels is hidden from sensors on the outer path.
- **Volume and speed**: high-bandwidth links make full packet capture expensive to store.
- **Sensor placement**: east-west traffic between internal hosts or between virtual machines on the same host may never cross a sensor.
- **Load balancers and proxies**: the server log shows the proxy's address unless the original client address is passed (for example in an X-Forwarded-For header).

### Host visibility challenges

- **Missing agents**: unmanaged devices, appliances, IoT and medical devices may run no agent.
- **Logging not enabled**: default audit settings often skip process creation, command lines or PowerShell script blocks.
- **Local retention**: logs on the host roll over quickly and can be deleted by an attacker.
- **Clock differences**: hosts with wrong time make timelines unreliable.
- **Volume**: verbose logging on thousands of hosts creates cost and noise.

### Cloud visibility challenges

- **Shared responsibility**: the provider runs the infrastructure; you see only what the provider exposes through logs and APIs, and you must turn many of them on.
- **Ephemeral resources**: containers, serverless functions and autoscaled instances can disappear before anyone looks; their logs must be shipped as they run.
- **Many services, many log formats**: control plane logs (API calls), data plane logs (object access), network flow logs and application logs are separate and often off by default.
- **Multiple accounts and regions**: logs spread across subscriptions, accounts and regions unless centralized.
- **SaaS**: you depend on what the SaaS provider logs and lets you export.

### Closing the gaps

| Gap | Approach |
|---|---|
| Encrypted traffic | Endpoint telemetry, TLS inspection at proxies where policy allows, DNS and TLS metadata |
| NAT | Keep NAT translation logs, correlate by time and port |
| East-west traffic | Internal sensors, virtual taps, flow logs, host firewall logs |
| Hosts without agents | Network monitoring, segmentation, device logs to a collector |
| Host logs lost or deleted | Forward logs in near real time to central storage |
| Ephemeral cloud resources | Ship logs at runtime, enable provider audit and flow logs centrally |
| Short retention | Retention policy based on investigation needs and law |
| Time drift | NTP on every system, UTC in central logs |

### Deciding what to collect first

Collecting everything is rarely affordable. A practical order is to start with the data that answers the most common investigation questions: authentication logs, endpoint process telemetry, DNS queries, firewall and NAT logs, proxy logs and cloud audit logs. Then add sources for your most valuable assets. Revisit the plan after every major incident.

## How it works in practice

The SOC writes the visibility gap report for the CISO.

```text
Visibility gap report: card skimming investigation (IR-0912)

Question                              Data needed               Status   Gap
When was checkout script modified?    Bucket object access logs Missing  Logging off on bucket
Which IPs uploaded the script?        Cloud API audit log       Partial  Kept 90 days; change may be older
What did the script send, and where?  Browser-side content      Missing  Only visible in page content
Did containers run unknown processes? Container runtime logs    Missing  Not shipped; containers replaced
Which internal host talked to C2?     Firewall + NAT logs       Partial  Firewall 7 days; NAT logs not kept
Encrypted outbound sessions           TLS metadata (SNI, JA3)   Missing  Sensor configured for headers only

Actions (90 days)
  1. Enable object access and API audit logs for all buckets, centralize in SIEM, 1-year retention
  2. Container logs and runtime events shipped to SIEM in real time
  3. Firewall and NAT logs: 1-year retention in cold storage
  4. Network sensor: record TLS metadata and DNS
  5. File integrity monitoring on the checkout script, alert on any change
```

### Finding the answer with what was left

The team still recovers part of the story. The cloud API audit log shows a storage key used from an unfamiliar IP address 70 days ago, and DNS logs from the corporate resolver show nothing, because the skimmer ran in customers' browsers, not on company hosts. Comparing the current script with an archived copy reveals the injected code and the collection domain. The lesson for the SOC: for this attack, the most important evidence lived in cloud logs that were off by default.

### Worked visibility review: state what flow records can and cannot show

For the deleted container, the 640 MB flow record supports that a substantial transfer occurred between the recorded endpoints during the measured interval. It does not reveal the encrypted payload, the process that initiated the flow, or which files the receiver retained. Preserve the flow record with source, destination, timestamps, byte counts, and the collection point. Then determine whether host audit, container runtime, orchestration, DNS, identity, or storage access records cover that same container and time window. A container identifier that has already disappeared may still be mapped through scheduler events or image and workload metadata.

The unfamiliar service should be checked against approved destinations and the application's expected dependencies. Ask the service owner whether the connection matches a scheduled export or backup, and compare the amount and timing with a known baseline. A legitimate explanation should be supported by a job record and ownership, not accepted only because the service name sounds familiar. If the flow was unauthorized, the exact data scope may require storage audit or endpoint records; network volume alone cannot produce a list of exposed files.

Record the visibility gap explicitly: encrypted payload and process events are unavailable. That limitation affects confidence and next steps, not the fact that the flow was observed. If the same destination appears in other workloads, preserve those records and compare workload identities before broad blocking. Add the missing collection source only after confirming the operational impact and retention requirements. The aim is to improve future attribution while avoiding a claim stronger than the available evidence.

:::warning Common pitfalls
- **Assuming logs exist because the service exists.** Many cloud and host logs are off by default.
- **Relying on payload inspection.** Most traffic is encrypted; collect metadata and endpoint data.
- **Ignoring NAT logs.** Without them, external evidence cannot be tied to an internal host.
- **Short retention.** Many intrusions are found weeks or months later.
- **Leaving logs on the host.** Attackers delete local logs; forward them centrally.
:::

:::exam-lens Exam focus
- Identify visibility challenges for network data (encryption, NAT, tunneling, volume, placement).
- Identify challenges for host data (missing agents, audit settings, retention, time).
- Identify challenges for cloud data (shared responsibility, ephemeral resources, logs off by default, many accounts).
- Suggest ways to close each gap.
:::

:::predict A deleted container has flow records showing 640 MB to an unfamiliar service, but encrypted payloads and process events are unavailable. What can be claimed and which records may clarify the action?
The flow supports a transfer of the recorded volume to that destination, not its contents or purpose. Check retained cloud control-plane and account audit events, while documenting the expired process evidence.
:::

## Summary

- Detection depends on visibility: the right data, in detail, kept long enough.
- Encryption, NAT, tunnels and sensor placement limit network visibility.
- Missing agents, weak audit settings and local retention limit host visibility.
- In the cloud you must enable, centralize and keep provider logs, especially for short-lived resources.
- Plan logging from the questions an investigation will need to answer.
