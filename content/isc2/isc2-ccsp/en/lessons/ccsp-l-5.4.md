---
id: ccsp-l-5.4
exam: isc2-ccsp
exam_version: "Exam outline effective 2026-08-01"
objective_ids: [ccsp-5.4]
lang: en
title: "Supporting digital forensics in the cloud"
summary: "How to support forensic investigations in cloud environments: forensic data collection methodologies, evidence management, collecting, acquiring and preserving digital evidence, chain of custody, and the challenges of multi-tenancy, jurisdiction and provider cooperation."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/86/final
    title: "NIST SP 800-86, Guide to Integrating Forensic Techniques into Incident Response"
    checked: 2026-11-24
    expect: ["forensic"]
  - url: https://csrc.nist.gov/glossary/term/chain_of_custody
    title: "Chain of custody (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["chain of custody"]
  - url: https://csrc.nist.gov/pubs/sp/800/61/r3/final
    title: "NIST SP 800-61 Rev. 3, Incident Response Recommendations"
    checked: 2026-11-24
    expect: ["incident response"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An e-commerce company suspects that an attacker accessed a production VM, created new cloud credentials and copied customer data to an external storage bucket. Law enforcement may become involved and the company's lawyers want evidence that will stand up in court. The VMs autoscale and are replaced every few hours, logs from some services are only kept for seven days, and the provider will not let anyone inspect its physical servers. The cloud security manager must lead the forensic response.
:::

## What you need to know

### Forensic process

NIST SP 800-86 describes the forensic process in four phases: **collection** (identify, label, record and acquire data while preserving integrity), **examination** (process data to extract relevant information), **analysis** (draw conclusions), and **reporting**. It also stresses planning: policies, tools, trained staff and agreements before incidents happen.

### Cloud challenges

- **Multi-tenancy**: you cannot seize shared physical hardware; evidence comes from your logical resources and the provider's logs.
- **Ephemeral resources**: instances, containers and functions disappear; evidence must be captured quickly or designed to persist.
- **Data location and jurisdiction**: evidence may sit in other countries; legal processes and privacy laws apply.
- **Provider cooperation**: some data (underlying infrastructure logs) only the provider can supply; contracts should state what support is available.
- **Volume and distribution**: logs and data are spread across many services and accounts.
- **Order of volatility**: memory and running state are lost first.

### Collection methodologies

| Source | Method |
|---|---|
| VM disk | Snapshot the volume, copy to a forensic account, hash it |
| VM memory | Use memory capture tools or provider features before stopping the instance |
| Container | Preserve the container image, logs and node; snapshot node disks |
| Cloud audit logs | Export management and data access logs for the period |
| Network | Flow logs; traffic mirroring if the incident is ongoing |
| Identity | IdP sign-in logs, token issuance, MFA events |
| SaaS | Audit log exports through admin APIs |
| Object storage | Access logs, object versions, metadata |

Collect into an **isolated forensic account** with restricted access, write-once storage and its own encryption keys.

### Evidence management and chain of custody

- **Hash** every item at collection (SHA-256) and verify hashes at each transfer.
- Maintain a **chain of custody** record: who collected what, when, how, where it was stored, and every access.
- Work on **copies**, never on the original evidence.
- Use tools and procedures that are documented and repeatable, so results can be reproduced.
- Keep timestamps in UTC and record time sources.

### Preparation in the cloud

Forensic readiness means designing for investigation before incidents: centralized and long-retained logs, the ability to snapshot and isolate resources quickly, a pre-built forensic account and tooling, IAM roles for responders, contract terms for provider support, and legal contacts for cross-border evidence.

### eDiscovery and legal requests

Forensics overlaps with **eDiscovery**, the legal process of identifying and producing electronically stored information for litigation. In the cloud, plan how to search and export data from SaaS and storage services, how to apply legal holds, and how to respond to requests from authorities, which may be directed at the provider rather than the customer. Contracts should state how the provider handles government requests, whether it notifies customers, and how it supports customer eDiscovery.

## How it works in practice

The manager's response:

1. **Containment with preservation**: the suspected VM is isolated with a security group that blocks all traffic except from the forensic tooling; autoscaling is suspended for that group so the instance is not replaced.
2. **Memory capture** before any shutdown, then **disk snapshots** shared to the forensic account and copied there.
3. **Logs**: cloud audit logs for the last 30 days (from the central log account), flow logs, IdP logs, and the access logs of the suspicious external bucket (requested from the provider through the abuse process if it belongs to another account).
4. **Credentials**: the newly created access keys are disabled (not deleted, to preserve records); their usage history is exported.
5. **Custody**: every artifact hashed and recorded; analysis done on copies by two analysts.
6. **Provider and law enforcement**: the provider's support is engaged under the contract; legal handles requests for data held in other jurisdictions.

Collection commands recorded in the custody log (illustrative):

```bash
# snapshot the volume of the isolated instance and record the hash of the exported image
aws ec2 create-snapshot --volume-id vol-0abc123 --description "INV-2026-044 web-17 root"
sha256sum web-17-root.raw > web-17-root.raw.sha256
```

The investigation reconstructs the timeline from a phishing email to a stolen admin session to the key creation and data copy, with evidence the lawyers accept.

### Working with the provider

Providers usually cooperate through defined channels: support cases, abuse reports and law enforcement processes. They rarely give customers access to shared infrastructure logs, but may preserve data on request. Agree in advance, in the contract, what logs and assistance are available and how quickly, and test the process in an exercise.

:::predict Evidence check: A provider confirms a storage service fault that may affect one customer account. The customer has an approved preservation request, while the platform team is preparing routine cleanup. What should the incident lead do first?

Coordinate with the provider and legal contact to preserve the relevant records and snapshots before routine cleanup proceeds. Limit collection to the approved account, time range, and evidence sources. Record who authorized each action, when it occurred, how the evidence was transferred, and where the original is protected. A hash can help show that a collected copy has not changed, but it does not by itself establish that the collection was complete or legally authorized.
:::

:::warning Common pitfalls
- **Terminating instances before capture.** Volatile evidence disappears. Isolate first, capture, then decide.
- **Letting autoscaling replace compromised hosts.** Evidence is destroyed automatically. Suspend scaling for affected groups.
- **Short log retention.** The intrusion started before the retained window. Keep audit logs long enough.
- **Collecting into the compromised account.** Attackers can tamper with evidence. Use a separate forensic account.
- **No hashes or custody records.** Evidence is challenged. Hash and document everything.
- **Ignoring jurisdiction.** Evidence handling may break laws. Involve legal for cross-border data.

- **No forensic tooling ready.** Responders lose hours setting up accounts and tools. Prepare a forensic account, roles and tools in advance and test them in exercises.
- **Analysts working on original evidence.** Changes cannot be undone. Work on verified copies.
:::

:::exam-lens Exam focus
- Apply the forensic process: collection, examination, analysis and reporting.
- Explain cloud forensic challenges: multi-tenancy, ephemerality, jurisdiction and provider dependence.
- Choose collection methods for disks, memory, containers, logs and SaaS.
- Maintain evidence integrity and chain of custody, and prepare for forensics in advance.
:::

## Summary

- Cloud forensics relies on logical evidence: snapshots, memory captures and logs.
- Ephemeral resources demand fast capture and forensic-ready design.
- Use an isolated forensic account, hashes and chain of custody.
- Providers support investigations through contractual and legal channels.
- Forensic readiness is built before the incident.
- Plan eDiscovery and legal requests with providers before they are needed.
- Suspend autoscaling for affected groups and isolate resources before collecting evidence, so automation does not destroy it.
