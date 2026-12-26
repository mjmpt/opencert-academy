---
id: ccsp-l-2.2
exam: isc2-ccsp
exam_version: "Exam outline effective 2026-08-01"
objective_ids: [ccsp-2.2]
lang: en
title: "Cloud data storage architectures and their threats"
summary: "How to design cloud storage securely: long-term, ephemeral, raw, object and volume storage, how each is used in IaaS, PaaS and SaaS, and the threats to each type with matching controls."
origin: ai-draft
sources:
  - url: https://cloudsecurityalliance.org/research/guidance
    title: "CSA Security Guidance"
    checked: 2026-11-24
    expect: ["security guidance"]
  - url: https://csrc.nist.gov/pubs/sp/800/144/final
    title: "NIST SP 800-144, Guidelines on Security and Privacy in Public Cloud Computing"
    checked: 2026-11-24
    expect: ["privacy"]
  - url: https://attack.mitre.org/matrices/enterprise/cloud/
    title: "MITRE ATT&CK Cloud Matrix"
    checked: 2026-11-24
    expect: ["cloud"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A media company's security team runs a cloud posture scan and finds: two object storage buckets readable by anyone on the internet, unencrypted volume snapshots shared with another account, sensitive files written to the temporary disks of autoscaled VMs, and a raw storage device attached to a database server without access logging. Each finding involves a different storage type. The cloud security lead must explain the storage types, their threats and the controls the company should apply by default.
:::

## What you need to know

### Storage types

| Type | Description | Typical use |
|---|---|---|
| Long-term storage | Durable, low-cost storage for data kept for years | Archives, backups, compliance records |
| Ephemeral storage | Temporary storage that disappears when an instance stops | Caches, scratch space, temporary files |
| Raw storage | Direct access to a physical or virtual block device without a file system abstraction from the provider | Specialized databases, some virtual appliances |
| Object storage | Data stored as objects with metadata, accessed by API (buckets and keys) | Files, media, data lakes, static websites |
| Volume (block) storage | Virtual disks attached to virtual machines | OS disks, database disks |

In **IaaS**, customers use volumes, object storage, ephemeral disks and sometimes raw devices directly. In **PaaS**, storage is often managed by the service (databases, queues, data warehouses). In **SaaS**, the provider handles storage; customers control data and configuration within the application, plus exports.

### Threats to storage

| Threat | Most affected types | Controls |
|---|---|---|
| Misconfigured public access | Object storage | Block public access by policy, least-privilege access, posture monitoring |
| Unauthorized access with stolen credentials | All | Strong identity, MFA, short-lived credentials, access logging |
| Data leakage through snapshots or shared images | Volume storage | Encrypt snapshots, restrict sharing, inventory and review |
| Residual data on ephemeral disks | Ephemeral | Do not store sensitive data there, or encrypt it; rely on provider wiping |
| Loss or corruption | All | Versioning, backups, replication, immutability |
| Ransomware and malicious deletion | Object, volume, backups | Immutable storage, object lock, separate backup accounts |
| Insider misuse at the provider | All | Encryption with customer-managed keys, provider assurance |
| Jurisdiction and location issues | Long-term, replicated data | Location controls, contracts |
| Lack of visibility | Raw storage, unmanaged volumes | Logging, monitoring, inventory |

The MITRE ATT&CK cloud matrix documents attacker techniques against cloud storage, such as data from cloud storage, transfer to cloud account and data destruction, which help prioritize controls.

### Default controls

Most organizations define a storage baseline: encryption at rest with managed or customer-managed keys, private access by default, public access blocked at the account or organization level, versioning and backups for important data, access logging enabled, lifecycle and retention rules, and tagging with owner and classification.

### Storage in PaaS and SaaS

In PaaS and SaaS, customers do not choose disks, but storage decisions still exist. For a managed database: enable encryption with the right keys, restrict network access, configure backups and retention, and enable audit logs. For SaaS: check where data is stored, whether the customer can bring its own keys, how exports work, how long deleted data is kept, and whether files shared by users can become public links. Many SaaS data leaks come from sharing features rather than from storage weaknesses.

### Durability is not backup

Providers advertise very high durability for object storage. Durability protects against hardware failure, not against deletion, overwriting or ransomware by someone with valid access. Versioning, object lock and separate backups protect against those events.

## How it works in practice

The lead's remediation and baseline:

1. **Public buckets**: one hosted the public website (intended); it moves behind a CDN with origin access restricted, and the bucket itself becomes private. The other held internal reports by mistake; it is made private and its access logs reviewed for downloads. An organization-wide policy now blocks public bucket access except in a dedicated, approved account.
2. **Shared snapshots**: encrypted with customer-managed keys; cross-account sharing allowed only to the backup account; a weekly job lists snapshots and flags any shared outside approved accounts.
3. **Ephemeral disks**: the transcoding application is changed to stream sensitive files through memory and write only encrypted temporary files; a design rule forbids sensitive data on ephemeral storage without encryption.
4. **Raw storage**: the database appliance gets access logging at the OS level, and the team documents why raw storage is needed.
5. **Baseline** codified as policy: encryption required, public access blocked, logging on, versioning on for tagged critical data, owner and classification tags required.

A posture check rule expressed in plain terms:

```
Rule: storage-public-access
Scope: all object storage buckets
Condition: bucket allows anonymous read or write AND account is not "public-web-approved"
Severity: critical
Action: alert security on-call, auto-remediate by removing public access after 1 hour if not acknowledged
```

After a month, the scan shows zero critical storage findings.

### Choosing storage for sensitive data

When designing a new system, ask which storage type the data needs, then apply the strictest controls the data classification requires: restricted data in object storage with customer-managed keys, private endpoints and access logs; never in ephemeral storage without encryption; backups in a separate account with immutability.

:::predict A posture scan finds an unencrypted snapshot shared with an unapproved account; what should the owner establish before removing access?

Establish the snapshot owner, intended recovery purpose, recipients, and whether the account has already accessed or copied it. Preserve relevant audit evidence, then revoke the unauthorized sharing and apply encryption and approved backup access controls. Validate that recovery remains possible from an authorized copy before deleting the original snapshot. A fast permission change without this check can disrupt recovery, while leaving the sharing active extends exposure. Update the inventory and alert on future cross-account shares. Durability claims do not replace backup controls, and a snapshot should inherit the data classification and retention requirements of the volume it copies. The response record should capture the snapshot identifier, owner, classification, sharing interval, and decision authority. Security can then compare access events with the approved recovery purpose and determine whether notification or further review is needed. The storage baseline should test both the sharing setting and encryption state, because either control alone leaves a gap. Review exceptions with an expiry date and named approver so temporary recovery needs do not become permanent exposure.
:::

:::warning Common pitfalls
- **Public object storage by mistake.** Block public access at the highest level and allow exceptions only where approved.
- **Forgetting snapshots and images.** They copy full disks, often with secrets. Encrypt and control sharing.
- **Sensitive data on ephemeral disks.** It may remain until the provider wipes the disk. Avoid or encrypt.
- **No access logging.** Investigations have no evidence. Enable logs on sensitive storage.
- **Backups in the same account as production.** Attackers delete both. Separate them.
- **No inventory.** Unknown storage cannot be protected. Tag and inventory continuously.

- **Unlimited retention by default.** Old data adds risk and cost. Apply lifecycle rules.
:::

:::exam-lens Exam focus
- Describe long-term, ephemeral, raw, object and volume storage and their use in IaaS, PaaS and SaaS.
- Identify threats to each storage type.
- Apply controls: access policies, encryption, logging, versioning, immutability, location rules and posture monitoring.
:::

## Summary

- Cloud offers several storage types, each with its own risks.
- Misconfiguration and stolen credentials are the most common storage threats.
- Snapshots, images and ephemeral disks are easy to overlook.
- A storage baseline with encryption, private access, logging and backups prevents most findings.
- Posture monitoring and inventories keep the baseline enforced.
