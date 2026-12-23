---
id: ace-l-3.2b
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-3.2]
lang: en
title: "Managing databases: backups, replicas, failover and BigQuery operations"
summary: "Operate Cloud SQL, Spanner, Firestore and BigQuery: backups, point-in-time recovery, replicas, maintenance, export and cost controls."
origin: ai-draft
sources:
  - url: https://cloud.google.com/sql/docs/mysql/backup-recovery/backups
    title: "Cloud SQL backups overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["backup"]
  - url: https://cloud.google.com/sql/docs/mysql/replication
    title: "Cloud SQL replication (Google Cloud)"
    checked: 2026-11-23
    expect: ["read replica"]
  - url: https://cloud.google.com/sql/docs/mysql/high-availability
    title: "Cloud SQL high availability (Google Cloud)"
    checked: 2026-11-23
    expect: ["high availability"]
  - url: https://cloud.google.com/bigquery/docs/introduction
    title: "BigQuery overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["bigquery"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Operational scenario
An application developer ran a bad `UPDATE` without a `WHERE` clause on the orders database at 14:05. You must restore the data as it was at 14:04 without losing the rest of the day. Later the same week the reporting team's heavy queries slow the application, a zone outage is simulated and the BigQuery bill rises. You use backups, replicas, failover tests and query controls.
:::

## Database backups, replicas and BigQuery ops

### Cloud SQL backup and recovery

Cloud SQL has two protection mechanisms:

| Mechanism | What it gives | Notes |
|---|---|---|
| **Automated backups** | A daily backup in a window you choose, kept for a number of days | Restore to the same or a new instance |
| **On-demand backups** | A backup at a moment you choose | Kept until you delete them |
| **Point-in-time recovery (PITR)** | Restore to any second within the retention window | Needs binary logging or write-ahead logs enabled and automated backups |

A restore creates the data either over the existing instance (which overwrites it) or into a **new instance**. For an accidental update, restore with PITR **into a new instance** (a clone), then copy the damaged rows back, which avoids losing later good writes. Backups are not the same as exports: an **export** writes SQL or CSV to Cloud Storage and is portable, but it is a copy at one moment and lacks PITR.

### High availability, replicas and failover

**High availability** (HA) places a standby in another zone of the same region, replicating synchronously. If the primary fails, Cloud SQL **fails over** automatically, and the connection IP stays the same. It protects against zonal failures and maintenance, not against bad queries. **Read replicas** copy data asynchronously and can sit in another region, and you can promote one in a regional disaster, which is a manual **promotion**. Replicas serve reads and reporting, relieving the primary.

### Maintenance

Cloud SQL applies updates in a **maintenance window** that you pick, with an optional deny period to protect busy dates. Maintenance causes a short restart unless HA reduces the impact. Plan windows outside peak hours.

### Spanner, Firestore and Bigtable operations

**Spanner** supports backups, point-in-time recovery by stale reads, and adding or removing compute capacity online. **Firestore** supports scheduled backups and PITR with a retention window, and exports to Cloud Storage. **Bigtable** supports backups per table and replication across clusters, which gives high availability through multi-cluster routing.

### BigQuery operations

BigQuery has **time travel** (query a table as of a time within the last seven days by default, adjustable) and a fail-safe period after that for Google-led recovery. To control cost, use **partition** and **cluster** columns, select only needed columns, apply `LIMIT` with care (it does not reduce bytes scanned on non-clustered tables), set **maximum bytes billed** per query, use **dry runs** to estimate, and choose on-demand or capacity (slots) pricing. Datasets have access controls and **table expiration** settings to remove stale data automatically.

## Protect state and tune query cost

Recover the orders data. Clone the instance to a point just before the mistake:

```bash
gcloud sql instances clone orders-db orders-db-recovered \
  --point-in-time='2026-11-20T14:04:00.000Z'
```

Verify the data in the clone, copy the damaged rows back with SQL or export the table and import it:

```bash
gcloud sql export sql orders-db-recovered gs://retail-db-exports/orders-1404.sql.gz \
  --database=orders --offload
```

Set up daily backups, PITR and HA at once on the original instance:

```bash
gcloud sql instances patch orders-db \
  --backup-start-time=02:00 --retained-backups-count=14 \
  --enable-point-in-time-recovery --retained-transaction-log-days=7 \
  --availability-type=REGIONAL \
  --maintenance-window-day=SUN --maintenance-window-hour=3
```

Add a read replica in another region for reporting and disaster recovery, and test failover:

```bash
gcloud sql instances create orders-db-replica --master-instance-name=orders-db --region=europe-west1
gcloud sql instances failover orders-db
```

The `failover` command makes the standby the primary, simulating a zonal failure. Do this in a window, after you confirm applications reconnect without errors.

For BigQuery, estimate cost before running, cap it and recover a table:

```bash
bq query --use_legacy_sql=false --dry_run \
  'SELECT user_id, COUNT(*) FROM `ecom-data-dev-4823.clickstream.events` WHERE event_date = "2026-11-20" GROUP BY user_id'

bq query --use_legacy_sql=false --maximum_bytes_billed=50000000000 \
  'SELECT user_id, COUNT(*) FROM `ecom-data-dev-4823.clickstream.events` WHERE event_date = "2026-11-20" GROUP BY user_id'

bq cp ecom-data-dev-4823:clickstream.events@-3600000 ecom-data-dev-4823:clickstream.events_restored
bq update --time_partitioning_expiration 7776000 ecom-data-dev-4823:clickstream.events
```

The `@-3600000` decorator reads the table as it was one hour ago (in milliseconds), a time-travel restore. The last command removes partitions older than 90 days automatically.

### Comparing recovery options

| Problem | Solution |
|---|---|
| Bad update at a known time | PITR into a clone, then copy rows back |
| Zone failure | HA automatic failover |
| Region failure | Promote cross-region replica |
| Dropped BigQuery table | Time travel or table snapshot |
| Need portable copy | Export to Cloud Storage |

### Choosing recovery objectives

Every recovery plan starts from two numbers. The **recovery point objective (RPO)** is how much data you can afford to lose, and the **recovery time objective (RTO)** is how long you can be down. A nightly backup alone implies an RPO near 24 hours. PITR reduces it to seconds or minutes. HA failover gives an RTO of a minute or two inside a region. Promoting a cross-region replica gives an RTO of minutes to hours and an RPO equal to the replication lag, which you can watch in Monitoring as replica lag. Write the objectives in the runbook and test them at least yearly.

Security belongs with operations. Restrict who can delete backups and instances with IAM, enable **deletion protection** on the production instance so that an accidental delete fails, and use customer-managed encryption keys if policy requires. Audit logs record admin actions such as `cloudsql.instances.delete` and `cloudsql.instances.restoreBackup`. Alert on them in production, and you will see a dangerous action in minutes instead of discovering it from a user's complaint.

## Operational gotchas to watch for

- **Restoring over production.** You then lose good writes made after the error. Clone first.
- **No PITR.** A daily backup gives up to a day of lost data.
- **Using a replica as HA.** Replicas do not fail over automatically.
- **Running reports on the primary.** Heavy queries slow the application, so send them to a replica.
- **Unbounded BigQuery queries.** Add partition filters and a maximum bytes billed.
- **Testing failover for the first time in an incident.** Practice in a window.

:::warning BigQuery on-demand pricing bills by bytes scanned
Running `SELECT *` on a wide petabyte-scale table scans every column and drives up unexpected charges immediately. Use **partitioned** (by date/timestamp) and **clustered** tables, select only required columns, and check the query validator bytes estimate (or `--dry_run`) before running ad-hoc queries.
:::

:::predict A production **Cloud SQL** instance sits in one zone of `us-central1` and requires automatic failover if that zone fails. What configuration change provides regional high availability?
Enable **Cloud SQL High Availability (HA)** to maintain a synchronous **standby instance** in a secondary zone of the same region. Note that **read replicas** offload read traffic asynchronously and do not substitute for automatic HA failover.
:::

Always verify **automated backups** and **point-in-time recovery (PITR)** are enabled on production Cloud SQL databases, and rehearse a restore into a disposable test instance at least once per quarter so recovery steps are proven rather than assumed.

Monitor BigQuery slot usage, reservation commitments, and scheduled query failures from a central observability view so heavy BI dashboards never starve urgent operational queries during peak business hours.

Test Cloud SQL point-in-time recovery (PITR) timestamps and BigQuery time-travel queries inside a non-production dataset before an incident so on-call engineers execute recoveries calmly under pressure.

:::exam-lens What the exam tests
- Pick backups, PITR, HA or replicas for a stated failure.
- Restore to a point in time without overwriting good data.
- Set maintenance windows and know what restarts.
- Control BigQuery cost with partitions, dry runs and byte limits.
- Know time travel and table expiration.
:::
