---
id: pca-l-2.2b
exam: gcp-pca
exam_version: "standard exam guide current on 2026-11-24 (case studies: Altostrat Media, Cymbal Retail, EHR Healthcare, KnightMotives Automotive)"
objective_ids: [pca-2.2]
lang: en
title: "Data processing provisioning and data protection for storage systems"
summary: "How to provision data processing next to storage (BigQuery, Dataflow, managed Spark), secure data access with IAM and policy controls, and protect data with backups, replication and retention for each store."
origin: ai-draft
sources:
  - url: https://cloud.google.com/bigquery/docs/introduction
    title: "BigQuery overview"
    checked: 2026-11-24
    expect: ["bigquery"]
  - url: https://cloud.google.com/dataflow/docs/overview
    title: "Dataflow overview"
    checked: 2026-11-24
    expect: ["dataflow"]
  - url: https://cloud.google.com/backup-disaster-recovery/docs/concepts/backup-dr
    title: "Backup and DR Service overview"
    checked: 2026-11-24
    expect: ["backup"]
  - url: https://cloud.google.com/iam/docs/overview
    title: "IAM overview"
    checked: 2026-11-24
    expect: ["iam"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Analytics team automates snapshots and encrypted disk protection
A retail bank's analytics team loads card transactions into BigQuery every hour, runs fraud features with Dataflow, and trains models on the results. An internal audit finds that 300 people can read the raw transactions table, that a Dataflow job runs with the default Compute Engine service account with broad permissions, and that nobody can say how long data is kept or how a deleted table would be recovered. The architect must provision processing and storage so that access, protection and retention are explicit.
:::

## Provision data pipelines and durable snapshot/backup protection

### Provisioning processing near data

- **BigQuery** separates storage and compute. Choose **on-demand** pricing (pay per data processed) for variable workloads, or **capacity-based** pricing with **reservations** (slots, autoscaling) for predictable heavy use. Assign reservations to projects or folders to isolate workloads (for example production reporting from ad hoc analysis).
- **Dataflow** autoscales workers for batch and streaming pipelines. Set the region close to the data, choose worker machine types, enable Streaming Engine or Dataflow Prime features where useful, and run with a dedicated service account.
- **Managed Service for Apache Spark** (formerly Dataproc) runs Spark and Hadoop, as clusters or serverless batches. Use ephemeral clusters or serverless for jobs, so you do not pay for idle clusters.

### Securing data access

- **IAM** at the right level: dataset, table or view in BigQuery; bucket in Cloud Storage. Grant roles to groups, not individuals.
- **Authorized views** and **authorized datasets** share query results without giving access to base tables.
- **Column-level security** with policy tags and **row-level security** with row access policies restrict sensitive fields and rows.
- **Dynamic data masking** shows masked values to users without full access.
- **Service accounts per workload**, with only the roles the pipeline needs, instead of default service accounts.
- **VPC Service Controls** perimeters to stop data from being copied outside approved projects.

### Data protection per store

| Store | Protection features |
|---|---|
| BigQuery | Time travel (configurable window), fail-safe period, table snapshots and clones, dataset replication across regions |
| Cloud Storage | Versioning, soft delete, retention policies and bucket lock, dual-region or multi-region |
| Cloud SQL | Automated backups, point-in-time recovery, HA, cross-region replicas |
| Persistent Disk | Snapshot schedules, regional disks |
| Many workloads | Backup and DR Service with backup vaults and enforced retention |

### Retention and lifecycle

Set retention deliberately: BigQuery table and partition expiration, Cloud Storage lifecycle rules, database backup retention. Retention must match legal requirements (keep long enough) and privacy principles (do not keep longer than needed).

### Sharing data with other teams and partners

Analytics data is valuable because many teams use it, which is also why it leaks. Share it through controlled paths:

- **Authorized views** expose only selected columns or aggregated rows to another dataset, without giving access to the base table.
- **Analytics Hub** (BigQuery sharing) publishes datasets as listings that subscribers link to, so the data is not copied and the publisher can revoke access.
- **Data clean rooms** let two organizations analyze combined data with restrictions on what can be queried and exported.
- **Exports** to Cloud Storage for partners without BigQuery should go to a dedicated bucket with a retention rule and access logs.

Whichever path you use, record who owns the shared data, what the recipient may do with it, and when the access ends. Review shares as part of the regular access review, and remove those that nobody uses.

## Automate disk snapshots, database backups, and retention locks

The architect's changes:

1. **Datasets by sensitivity**: `card_raw` (restricted), `card_curated` (analysts), `card_reports` (business users). Raw access is limited to the ingestion pipeline and a small fraud engineering group.
2. **Column-level security**: the card number and customer name columns carry a policy tag; only the fraud group has the Fine-Grained Reader role on that tag. Others see masked values through data masking rules.
3. **Row-level security** for regional teams:

```sql
CREATE ROW ACCESS POLICY spain_only
ON `bank-analytics.card_curated.transactions`
GRANT TO ("group:analysts-es@bank.example")
FILTER USING (country_code = "ES");
```

4. **Dataflow**: the fraud pipeline runs as `sa-fraud-pipeline` with roles to read Pub/Sub, write to `card_curated` and use the KMS key; the default service account loses its editor role.
5. **Capacity**: a BigQuery reservation of 500 slots with autoscaling for production pipelines, separate from on-demand ad hoc queries.
6. **Protection and retention**: partitions in `card_raw` expire after 400 days; time travel set to seven days; weekly table snapshots of curated tables kept 90 days; datasets in the EU multi-region; a VPC Service Controls perimeter around the analytics projects.

The next audit finds 12 people with raw access instead of 300, and a documented restore of a deleted table from a snapshot in 20 minutes.

### Monitoring data access

Data Access audit logs for BigQuery and Cloud Storage record who read which data. Route them to a log bucket with long retention and alert on unusual patterns, such as a service account reading tables it never read before, or large exports outside business hours.

Tag snapshot policies with workload tier and verify restore throughput periodically so recovery times stay well within agreed operational targets.

:::predict Why is automated scheduled snapshotting paired with multi-region storage safer than manual backups?
Automated schedules eliminate human drift, preserve consistent recovery points, and survive single-zone hardware loss.
:::

:::warning Avoid leaving unencrypted staging buckets during bulk data transfers
- **Default service accounts for pipelines.** They often have broad roles. Create one service account per workload.
- **Project-level roles for data access.** Everyone gets every dataset. Grant at dataset or table level.
- **Copying data to share it.** Copies multiply risk and cost. Use authorized views or datasets.
- **No retention settings.** Data is kept forever by default in many stores. Set expiration and lifecycle rules.
- **Idle Spark clusters.** They cost money all day. Use ephemeral or serverless runs.
- **Relying on time travel alone.** Its window is short. Use snapshots or backups for longer protection.

- **Masking only in the user interface.** If base tables are readable, masking in one report does not protect the data. Apply policy tags and masking rules in BigQuery itself.
- **Broad Data Access log exclusions to save cost.** You lose evidence for investigations. Keep logs for sensitive datasets.
:::

:::exam-lens Protect provisioned storage and data-processing workloads continuously
- Provision BigQuery (on-demand or reservations), Dataflow and managed Spark close to data.
- Secure data with IAM at dataset and table level, authorized views, column and row security, masking and VPC Service Controls.
- Use dedicated service accounts for processing jobs.
- Choose protection and retention features for BigQuery, Cloud Storage, Cloud SQL and disks.

Key takeaways:

- Place processing near data and choose pricing models that fit the workload.
- Control access with fine-grained IAM, policy tags, row policies and authorized views.
- Run each pipeline with its own least-privilege service account.
- Every store needs protection (snapshots, backups, versioning) and explicit retention.
- Audit data access and alert on unusual reads.
:::
