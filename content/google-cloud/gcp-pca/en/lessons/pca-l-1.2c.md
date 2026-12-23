---
id: pca-l-1.2c
exam: gcp-pca
exam_version: "standard exam guide current on 2026-11-24 (case studies: Altostrat Media, Cymbal Retail, EHR Healthcare, KnightMotives Automotive)"
objective_ids: [pca-1.2]
lang: en
title: "Backup and recovery design on Google Cloud"
summary: "How to design backups and disaster recovery that meet RTO and RPO: backup and DR service, snapshots, database backups and replicas, storage protection, and cold, warm and hot DR patterns across regions."
origin: ai-draft
sources:
  - url: https://cloud.google.com/architecture/dr-scenarios-planning-guide
    title: "Disaster recovery planning guide (Google Cloud)"
    checked: 2026-11-24
    expect: ["recovery time objective"]
  - url: https://cloud.google.com/backup-disaster-recovery/docs/concepts/backup-dr
    title: "Backup and DR Service overview (Google Cloud)"
    checked: 2026-11-24
    expect: ["backup"]
  - url: https://cloud.google.com/storage/docs/storage-classes
    title: "Cloud Storage storage classes"
    checked: 2026-11-24
    expect: ["nearline", "coldline"]
  - url: https://cloud.google.com/sql/docs/introduction
    title: "Cloud SQL overview"
    checked: 2026-11-24
    expect: ["cloud sql"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Regional database failure drills validate backup and restore targets
A logistics software company hosts its route-planning SaaS on Google Cloud in `europe-west3`. A customer contract now requires an RPO of 15 minutes and an RTO of 4 hours for a regional disaster, and protection against accidental deletion or ransomware for 35 days. Today the company relies on Cloud SQL high availability and "the cloud does backups". An auditor asks to see the restore test results. There are none. The architect must design a recovery strategy and show it works.
:::

## Design backups, replication, and disaster recovery for RPO and RTO

### RTO, RPO and the cost curve

The **recovery time objective (RTO)** is how long an application can be unavailable; the **recovery point objective (RPO)** is how much data loss, measured in time, is acceptable. Google's disaster recovery planning guide describes a range of patterns. As RTO and RPO get smaller, cost and complexity grow. Set the targets per application with the business, not one target for everything.

### DR patterns

| Pattern | What runs in the DR region | Typical RTO | Cost |
|---|---|---|---|
| Cold | Nothing; backups and images are stored there or in multi-region storage; infrastructure is created from code when needed | Hours to a day | Lowest |
| Warm | A scaled-down copy is running: replicas of data, a small number of instances | Minutes to hours | Medium |
| Hot | A full copy runs and can take traffic, often active-active | Near zero to minutes | Highest |

Infrastructure as code makes cold and warm patterns practical: if the DR environment can be recreated with Terraform in an hour, you do not need to keep it running.

### Backups for compute

- **Persistent disk snapshots** are incremental, can be scheduled with snapshot schedules, and can be stored in a multi-region or a specific region location.
- **Machine images** capture a whole VM (configuration and disks).
- **Backup and DR Service** centrally manages backup policies for Compute Engine, databases and other workloads, and offers backup vaults with enforced retention so that backups cannot be deleted before their retention ends, which protects against ransomware and malicious administrators.

### Backups and replicas for databases

- **Cloud SQL**: automated daily backups with point-in-time recovery using transaction logs, on-demand backups, high availability (synchronous standby in another zone) and **cross-region read replicas** that can be promoted in a regional disaster.
- **Spanner**: multi-region configurations replicate synchronously across regions; backups and point-in-time recovery protect against logical errors.
- **Firestore and Bigtable**: managed replication options and scheduled backups.
- **BigQuery**: time travel and fail-safe windows protect recent data; dataset copies and cross-region replication protect against regional loss.

Replication protects against infrastructure failure; backups protect against logical corruption, bad deployments and deletion, which replication would copy.

### Storage protection

Cloud Storage protects objects with **dual-region and multi-region** locations (data in two or more places), **object versioning**, **soft delete** (deleted objects kept for a retention period), **retention policies** and **bucket lock** (objects cannot be deleted before their retention ends). Archive and Coldline classes suit long-term backup copies with rare access.

### Testing

A DR plan without a restore test is a hypothesis. Schedule regular tests: restore a database to a point in time, rebuild a region from code, fail over a replica. Measure the real RTO and RPO and record them.

### Writing the DR runbook

A runbook turns the design into steps someone can follow at 03:00 under stress. It names who declares a disaster, the order of recovery (identity and networking first, then data, then applications, then DNS), the exact commands or pipeline jobs, the checks after each step, the communication plan for customers and the way back once the primary region recovers. Store it where it is reachable when the primary region and the usual tools are not, and update it after every test.

```oca-lab
{
  "id": "pca-l-1-2c-dr-strategy",
  "type": "branch",
  "title": "Choose a DR architecture matching RTO and RPO",
  "prompt": "A hospital platform requires RTO under 5 minutes and near-zero RPO during a regional outage.",
  "trademark": "Simulated browser lab aligned to the Google Cloud Professional Cloud Architect exam guide. Google Cloud and gcloud are trademarks of Google LLC. OpenCert Academy is not affiliated with Google LLC.",
  "start": "tier",
  "nodes": {
    "tier": {
      "prompt": "Which recovery pattern should the team test first against a 5-minute RTO and near-zero RPO?",
      "choices": [
        {
          "label": "Active-active across regions with automated traffic failover and replication",
          "next": "test",
          "verdict": "best",
          "outcome": "Recovery can fit the target if traffic shifts in time and the replica is sufficiently current",
          "explain": "Measure end-to-end recovery and data loss in a drill. Continuous replication can still lag."
        },
        {
          "label": "Cold backups restored manually from Archive storage",
          "verdict": "avoid",
          "outcome": "Manual provisioning, restore, verification and traffic cutover are unlikely to fit five minutes",
          "explain": "Cloud Storage Archive is online. The issue here is the time to restore the application from backup."
        }
      ]
    },
    "test": {
      "prompt": "What proves the DR architecture actually meets the SLA?",
      "choices": [
        {
          "label": "Automated, scheduled failover drills measuring real recovery time and data currency",
          "verdict": "best",
          "outcome": "Verified evidence confirms RTO and RPO compliance",
          "explain": "Untested DR plans frequently fail during real disasters."
        },
        {
          "label": "Rely solely on the written architecture diagram",
          "verdict": "avoid",
          "outcome": "Hidden quota or IAM gaps surface only during outages",
          "explain": "Regular drills are essential to validate recovery."
        }
      ]
    }
  }
}
```

## Verify failover procedures through automated recovery tests

The architect's design for the route-planning SaaS:

1. **Database**: Cloud SQL for PostgreSQL with high availability in `europe-west3`, point-in-time recovery enabled with 7 days of logs, and a cross-region read replica in `europe-west1`. Replication lag is monitored with an alert if it exceeds 5 minutes, which protects the 15-minute RPO.
2. **Backups against deletion and ransomware**: Backup and DR Service policies for the database and VMs with 35-day retention in a backup vault with enforced retention; backups are stored in a different project with separate administrators.
3. **Application tier**: stateless services on GKE; the DR region's cluster definition exists in Terraform and can be created in about 40 minutes (warm pattern for data, cold pattern for compute).
4. **Files**: customer uploads in a dual-region bucket covering both regions, with object versioning and soft delete.
5. **DNS failover**: Cloud DNS with a low TTL and a runbook to switch the global load balancer backends.

Key commands from the runbook:

```bash
# Promote the cross-region replica during a regional disaster
gcloud sql instances promote-replica routes-db-replica-ew1

# Point-in-time restore after a bad deployment (to a new instance)
gcloud sql instances clone routes-db routes-db-restore \
  --point-in-time="2026-11-24T08:15:00Z"
```

The first DR test: replica promoted and GKE cluster created from Terraform in 2 hours 10 minutes, data loss 3 minutes. The auditor receives the test report.

Replicating a bad DELETE statement propagates corruption instantly to replicas. Pair continuous replication with scheduled point-in-time backups stored in separate projects with restricted IAM.

:::predict Which storage protection mechanism guards against accidental bucket deletions and ransomware overwrites?
Object Versioning paired with retention policies (Bucket Lock) and immutable backups prevents silent deletion or unauthorized tampering.
:::

:::warning Avoid assuming synchronous replication eliminates logical data corruption
- **Calling high availability a DR plan.** Cloud SQL HA protects against a zone failure, not a regional disaster or data corruption.
- **Backups in the same project and region as production.** An attacker or a regional event can remove both. Separate them.
- **Replication as backup.** Deletions and corruption replicate. Keep point-in-time and retained backups.
- **No infrastructure as code for the DR region.** Rebuilding by hand takes too long and fails under stress.
- **Untested restores.** Unknown recovery times break contracts. Test and record.
- **One RTO for all applications.** Over-spending on minor systems, under-protecting critical ones. Set targets per application.

- **Forgetting dependencies outside the application.** Identity providers, DNS, secrets, container images and CI pipelines must also be available in the DR region. List them and include them in the test.
:::

:::exam-lens Select cold, warm, or hot DR patterns matching business SLAs
- Translate RTO and RPO into cold, warm or hot DR patterns.
- Choose backup and recovery features for Compute Engine, Cloud SQL, Spanner, BigQuery and Cloud Storage.
- Distinguish replication (availability) from backup (recovery from logical errors).
- Recommend protections against deletion and ransomware, and regular DR testing.

Key takeaways:

- RTO and RPO per application decide the DR pattern and its cost.
- Snapshots, machine images and Backup and DR Service protect compute; database backups and replicas protect data.
- Dual-region storage, versioning, soft delete and retention protect objects.
- Keep backups separate from production and protected from deletion.
- Test restores and record real recovery times.
:::
