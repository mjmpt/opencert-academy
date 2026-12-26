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

:::brief Scenario
During a tabletop disaster recovery exercise, your team realizes that Prism Central holds the categories, Flow security policies, RBAC role mappings, protection policies, and recovery plans governing every production cluster. If the primary cluster housing Prism Central experiences a catastrophic outage, operators need a fast, reliable way to restore Prism Central elsewhere. An audit remediation ticket directs you to configure native Prism Central backup and recovery, verify retention targets, and document how recovery differs from standard VM snapshots.
:::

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

### Establish recovery readiness from the restore evidence

A successful backup job and a usable recovery procedure are different claims. The job status shows that a configured operation completed. Readiness also depends on whether the copy is outside the failed fault domain, whether the restore target has capacity, whether the team can reach the backup location, and whether operators know the correct restoration workflow. Record the timestamp and target for the latest recovery point, then compare that evidence with the recovery objective in the business continuity plan.

Consider an audit finding where the dashboard shows a recent successful backup, but the only registered target is a Prism Element cluster in the same datacenter as the Prism Central appliance. One explanation is that the current copy is sufficient because the management VM itself is healthy. Another is that the design fails the site-loss scenario the audit is meant to cover. Check the target location and the documented failure domain. If both reside at the same site, the success indicator does not resolve the exposure. Add and validate an approved off-site target, then confirm a recovery point has arrived there before marking the finding complete.

Recovery exercises should distinguish management-plane restoration from guest workload recovery. Guest VMs can continue operating while Prism Central is unavailable, but administrators may lose centralized visibility and control of categories, policies, and orchestration. A runbook should therefore identify the Prism Element access path for urgent local operations and the separate steps to restore Prism Central. Test the order of those steps with the people who will perform them. A document that names a backup target but omits target capacity, addressing, access, and verification remains incomplete.

When a backup fails, avoid assuming that the schedule itself is wrong. Compare the failure timestamp with credential rotation, object-store capacity, cluster health, network reachability, and any recent configuration changes. An expired credential can explain repeated authorization failures even when the target is reachable. A full destination can explain storage errors even when the credential check passes. Use the event details and change history to isolate the cause, correct it through the approved administrative process, and confirm a fresh successful recovery point. Do not treat a previously successful copy as current after a gap in scheduled protection.

After restoration, validate more than the Prism Central login page. Check that expected clusters register, representative categories and policies are present, user role mappings support the required administrative tasks, and recovery plans reference their intended objects. Confirm service health and the relevant alerts. Record any feature-specific limitation encountered during the exercise so the next runbook revision reflects observed behavior rather than assumption. A recovery test is useful only when its result changes the team’s understanding of what can be restored and how long it takes.

:::predict The latest Prism Central backup completed successfully, but its only target is a cluster in the same datacenter as Prism Central. The audit scenario is loss of that datacenter. Is the backup evidence enough to close the finding?
No. The successful status confirms a completed copy but does not show protection from the stated site failure. Configure an approved target in a separate failure domain and verify that a current recovery point is present there before closing the finding.
:::

```oca-lab
{
  "id": "ncpmci-31-prism-central-recovery-branch",
  "type": "branch",
  "title": "Validate Prism Central recovery coverage",
  "prompt": "Use the audit target location and restore observations to choose safe remediation.",
  "start": "target",
  "nodes": {
    "target": {
      "prompt": "The audit scenario is loss of the primary datacenter. A recent Prism Central backup is successful, but its registered target cluster is in that same datacenter. What does the operator do?",
      "choices": [
        {
          "label": "Keep the finding open, configure an approved target in a separate failure domain, and verify a current copy there.",
          "verdict": "best",
          "outcome": "The protection target now matches the tested failure scenario.",
          "explain": "A successful copy in the threatened datacenter cannot establish site-loss protection. A separate target and a confirmed recovery point address the specific gap in the audit evidence.",
          "next": "restore"
        },
        {
          "label": "Close the finding because the backup job is green and the local cluster is currently healthy.",
          "verdict": "avoid",
          "outcome": "Current health is mistaken for recovery coverage.",
          "explain": "The stated scenario removes access to the same-site target. A green job status does not show that a copy survives the datacenter loss, so the finding remains unresolved."
        }
      ]
    },
    "restore": {
      "prompt": "In a recovery exercise, the Prism Central interface responds after restore, but one expected cluster is not registered and a representative Flow policy is missing. What should the team record?",
      "choices": [
        {
          "label": "Keep the exercise open, capture the restore point and service findings, and investigate registration and policy recovery against the runbook.",
          "verdict": "best",
          "outcome": "Recovery completeness is measured against operational state.",
          "explain": "A working interface is necessary but does not prove that expected clusters and policies returned. Recording the concrete gaps gives the team evidence to correct the procedure and repeat validation."
        },
        {
          "label": "Declare recovery complete because the login page responds, then investigate the missing items after closing the exercise.",
          "verdict": "avoid",
          "outcome": "Partial service is recorded as full recovery.",
          "explain": "The missing cluster and policy are material management-plane checks. Closing the exercise at the login page would conceal a recovery gap and leave operators without expected central control."
        }
      ]
    }
  },
  "trademark": "Illustrative Prism Central recovery exercise. Nutanix and Prism Central are trademarks of Nutanix, Inc. OpenCert Academy is not affiliated with Nutanix."
}
```

:::warning Common pitfalls
- **Protecting application VMs while leaving Prism Central unprotected.** Losing Prism Central erases central visibility, categories, and recovery plans during an actual disaster.
- **Storing backups only on the same cluster running Prism Central.** If that cluster goes offline, the backups are unavailable right when you need them.
- **Ignoring expired S3 credentials or full backup targets.** Silent backup failures age out your recovery point without warning until an outage happens.
- **Hardcoding secrets in plain-text runbooks.** Keep object store keys and break-glass passwords inside an approved vault and reference their secret IDs in the runbook.
- **Panicking that guest VMs will halt if Prism Central restarts.** Running AHV workloads and AOS storage stay online; use Prism Element for urgent local tasks while restoring Prism Central.
:::

:::exam-lens Exam focus
- Know why native Prism Central backup and recovery is required instead of relying on local VM snapshots.
- Identify supported Prism Central backup targets (remote registered Prism Element clusters and S3-compatible object stores).
- Understand what continues running versus what is paused during a Prism Central outage.
- Remember the prerequisites for restoring Prism Central: target cluster capacity, reachable backup target, DNS/IP readiness, and vault-stored credentials.
:::

## Summary

- Prism Central stores essential categories, Flow policies, RBAC mappings, and DR plans that require dedicated protection.
- Configure native Prism Central backup to an off-cluster Prism Element target or S3-compatible object store.
- Running guest VMs and AOS storage continue operating during a Prism Central outage, with Prism Element available for local administration.
- Monitor backup health actively so credential expiration or space limits never break recovery readiness.
- Document and verify restore steps in your DR runbook well before an actual incident occurs.
