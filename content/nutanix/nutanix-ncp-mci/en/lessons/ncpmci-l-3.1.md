---
id: ncpmci-l-3.1
exam: nutanix-ncp-mci
exam_version: "NCP-MCI 7.5"
objective_ids: [ncpmci-3.1]
lang: en
title: "Protect and recover Prism Central"
summary: "Configure Prism Central backup and disaster recovery to protect management plane metadata, categories, policies, and recovery plans against cluster or site failures."
scenario: "A DR readiness audit discovers that while all application VMs replicate across datacenters, Prism Central itself has no backup target configured. You must enable Prism Central protection and document a tested recovery procedure."
origin: ai-draft
sources:
  - url: https://www.nutanix.com/products/prism
    title: "Nutanix Prism"
    checked: 2026-12-18
    expect: ["native encryption", "multi-cluster management", "single console"]
  - url: https://www.nutanix.com/library/datasheets/nutanix-prism
    title: "Nutanix Prism Datasheet"
    checked: 2026-12-18
    expect: ["prism central management plane", "prism element is for single cluster operations"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

During a tabletop disaster recovery exercise, your team realizes that Prism Central holds the categories, Flow security policies, RBAC role mappings, protection policies, and recovery plans governing every production cluster. If the primary cluster housing Prism Central experiences a catastrophic outage, operators need a fast, reliable way to restore Prism Central elsewhere. An audit remediation ticket directs you to configure native Prism Central backup and recovery, verify retention targets, and document how recovery differs from standard VM snapshots.

## What you need to know

### Why Prism Central needs dedicated protection

Prism Central is more than an ordinary VM. It stores critical multi-cluster configuration state, service databases, categories, Flow Network Security policies, disaster recovery orchestration plans, and user/RBAC mappings. Relying solely on ad hoc VM snapshots inside the same cluster exposes the entire management plane to a single-cluster failure.

Nutanix provides native Prism Central backup and recovery (Prism Central DR) designed specifically to capture Prism Central configuration and metadata cleanly, replicate it to one or more remote Prism Element clusters or supported object stores, and recover a healthy Prism Central instance consistently after an outage.

### Backup target options: clusters and object stores

Administrators can back up Prism Central to:

- **Registered Prism Element Clusters:** Replicates Prism Central backup data to another cluster managed by the same Prism Central. Best suited when you operate multiple clusters across sites or datacenters with dedicated DR hardware.
- **S3-Compatible Object Stores:** Writes encrypted Prism Central backups to Nutanix Objects or supported cloud/external S3-compatible targets, offering off-cluster durability and flexible retention even when a second physical Prism Element cluster is unavailable.

Configure at least one off-cluster backup target located outside the primary fault domain housing Prism Central. Do not treat a backup stored only on the same host cluster as true site-loss protection.

### Scale-out versus single-VM Prism Central recovery considerations

Native Prism Central backup supports both single-VM and three-VM scale-out deployments. Because recovery reconstructs the full management plane state onto a healthy target cluster, plan ahead for adequate CPU, memory, and storage headroom on the recovery cluster, as well as IP addressing, DNS updates, and firewall rules matching the restored Prism Central VIP.

Always verify which Prism Central add-on services are enabled and check release documentation for any service-specific backup limitations or post-restore synchronization checks. Note the backup schedule interval and retention policy in your DR runbook so stakeholders understand the true management-plane RPO.

### What happens during a Prism Central outage

Remember that running guest VMs on registered clusters do **not** immediately stop when Prism Central goes offline. AHV continues running workloads, storage I/O keeps flowing through AOS CVMs, and existing Flow firewall rules remain enforced on each host. Operators can still perform essential single-cluster troubleshooting and local operations directly in Prism Element while Prism Central is being restored.

However, cross-cluster operations, new policy pushes, central RBAC updates, and Prism Central-based DR orchestration wait until Prism Central returns to service.

### Validating backups and planning recovery

Check Prism Central backup status alerts regularly. A misconfigured credential, expired S3 access key, or full target cluster silently breaks backup freshness if nobody monitors the alert stream. Include Prism Central restoration steps at the top of your datacenter DR runbook and validate restore readiness during scheduled non-disruptive tests.

| Protection aspect | Ad hoc VM snapshot | Native Prism Central backup & recovery |
|---|---|---|
| Scope | Single-VM disk state | Full multi-cluster management plane metadata |
| Failure domain | Same cluster only | Separate PE cluster or S3 object store |
| Scale-out (3-VM) consistency | Risky across separate VMs | Designed for consistent management plane restore |
| Post-outage usability | Limited if cluster lost | Restores policies, categories, RBAC, and DR plans |
| Operational monitoring | Manual tracking | Built-in backup status and alert integration |

## How it works in practice

Configure native Prism Central backup and prepare a clear recovery runbook:

1. Verify that Prism Central and all target Prism Element clusters report healthy status and have synchronized NTP and DNS settings.
2. Select the off-cluster backup target (either a remote registered Prism Element cluster or an S3-compatible object store such as Nutanix Objects or AWS S3).
3. In Prism Central, navigate to the Prism Central backup / DR configuration workflow and add the chosen target. Validate credentials, bucket permissions, or cluster reachability.
4. Enable protection and confirm the initial full backup completes cleanly without warnings. Note the recovery point timestamp and replication duration.
5. Configure alerting so any missed or failed Prism Central backup triggers a high-priority ticket for the operations team.
6. Document the recovery procedure inside the site DR runbook: target cluster location, required IP/VIP settings, DNS cutover steps, object store credentials (stored in a vault, not plain text), and post-restore validation checks.
7. During recovery, launch the Prism Central restore workflow on the target cluster, supply the backup target location, wait for services to initialize, and verify that registered clusters, categories, Flow policies, and recovery plans reappear as expected.

## Common pitfalls

- **Protecting application VMs while leaving Prism Central unprotected.** Losing Prism Central erases central visibility, categories, and recovery plans during an actual disaster.
- **Storing backups only on the same cluster running Prism Central.** If that cluster goes offline, the backups are unavailable right when you need them.
- **Ignoring expired S3 credentials or full backup targets.** Silent backup failures age out your recovery point without warning until an outage happens.
- **Hardcoding secrets in plain-text runbooks.** Keep object store keys and break-glass passwords inside an approved vault and reference their secret IDs in the runbook.
- **Panicking that guest VMs will halt if Prism Central restarts.** Running AHV workloads and AOS storage stay online; use Prism Element for urgent local tasks while restoring Prism Central.

## Exam focus

- Know why native Prism Central backup and recovery is required instead of relying on local VM snapshots.
- Identify supported Prism Central backup targets (remote registered Prism Element clusters and S3-compatible object stores).
- Understand what continues running versus what is paused during a Prism Central outage.
- Remember the prerequisites for restoring Prism Central: target cluster capacity, reachable backup target, DNS/IP readiness, and vault-stored credentials.

## Summary

- Prism Central stores essential categories, Flow policies, RBAC mappings, and DR plans that require dedicated protection.
- Configure native Prism Central backup to an off-cluster Prism Element target or S3-compatible object store.
- Running guest VMs and AOS storage continue operating during a Prism Central outage, with Prism Element available for local administration.
- Monitor backup health actively so credential expiration or space limits never break recovery readiness.
- Document and verify restore steps in your DR runbook well before an actual incident occurs.
