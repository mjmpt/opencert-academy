---
id: pca-l-5.1b
exam: gcp-pca
exam_version: "standard exam guide current on 2026-11-24 (case studies: Altostrat Media, Cymbal Retail, EHR Healthcare, KnightMotives Automotive)"
objective_ids: [pca-5.1]
lang: en
title: "Supporting migration and management tooling during implementation"
summary: "How architects support teams moving data and systems during implementation: Database Migration Service, Datastream, Storage Transfer Service and Transfer Appliance, cutover rehearsals, and tools to manage the estate afterward."
origin: ai-draft
sources:
  - url: https://cloud.google.com/migration-center/docs/migration-center-overview
    title: "Migration Center overview"
    checked: 2026-11-24
    expect: ["migration center"]
  - url: https://cloud.google.com/sql/docs/introduction
    title: "Cloud SQL overview"
    checked: 2026-11-24
    expect: ["cloud sql"]
  - url: https://cloud.google.com/storage/docs/storage-classes
    title: "Cloud Storage storage classes"
    checked: 2026-11-24
    expect: ["nearline", "coldline"]
  - url: https://cloud.google.com/bigquery/docs/introduction
    title: "BigQuery overview"
    checked: 2026-11-24
    expect: ["bigquery"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Platform engineers automate migration landing zone tooling
A media company is replacing its on-premises content management system with a new platform on Google Cloud. The new system is built, but go-live depends on moving 8 TB of PostgreSQL data, 900 TB of video files and a reporting database that feeds the finance team every morning. The delivery team has never run a large data migration and asks the architect which tools to use, how long it will take, and how to avoid losing data or a morning report.
:::

## Coordinate tooling, Terraform modules, and golden images in rollout

### Database migration

**Database Migration Service (DMS)** moves databases to Cloud SQL, AlloyDB and other targets with minimal downtime:

- **Homogeneous migrations** (MySQL to Cloud SQL for MySQL, PostgreSQL to Cloud SQL for PostgreSQL or AlloyDB, SQL Server to Cloud SQL for SQL Server) use continuous replication: an initial full load, then ongoing change data capture until you **promote** the target at cutover.
- **Heterogeneous migrations** (for example Oracle to PostgreSQL) include conversion of schema and code with conversion workspaces, then data migration.
- Connectivity from source to DMS uses IP allowlists, reverse SSH tunnels or private connectivity (VPC peering or PSC).

### Change data capture for analytics

**Datastream** reads database change logs (MySQL, PostgreSQL, Oracle, SQL Server and others) and streams changes into BigQuery or Cloud Storage with low latency. It suits keeping reporting systems current during and after a migration, without nightly full extracts.

### Object and file transfer

| Situation | Tool |
|---|---|
| Online transfer from on-premises file systems, scheduled and incremental | Storage Transfer Service with agents |
| From other clouds or HTTP sources | Storage Transfer Service |
| Hundreds of terabytes with limited bandwidth or tight deadlines | Transfer Appliance (ship encrypted hardware) |
| Smaller ad hoc copies | `gcloud storage` commands |

Estimate transfer time: 900 TB over a dedicated 10 Gbps link at 80 percent use is about 900,000 GB x 8 bits / 8 Gbps, roughly 900,000 seconds, more than ten days of continuous transfer. That may be acceptable with incremental syncs, or Transfer Appliance may be faster with less risk to the production link.

### Cutover rehearsals

Rehearse the full cutover in a test environment: run the migration, measure each step, run validation, practice rollback. Record timings so the real cutover window is realistic. Validate data with row counts, checksums, sampled record comparisons and business reconciliation (for example the morning finance report from old and new systems must match).

### Managing the estate after migration

Once systems are on Google Cloud, management tooling keeps them healthy: **VM Manager** for patching and inventory, **Backup and DR Service** for backups, **Cloud Monitoring and Logging** for operations, **Recommender** for right-sizing and idle resources, **Security Command Center** for posture, and **Cloud Asset Inventory** for a searchable inventory of all resources. Plan these on day one, not after the first incident.

### Planning the cutover weekend

A cutover plan is a timetable with owners. Write it as a list of steps with planned start times, durations from the rehearsal, owner, verification check and go or no-go decision points. Include communication steps (announcing the freeze, the start, the end and any rollback), the contact list with phone numbers that work outside the corporate network, and a clear rollback point after which going back is no longer possible. Agree in advance who decides on go or rollback and what evidence they need. Most failed cutovers fail because nobody knew whether to continue at 02:00, not because the tools broke.

### Validating beyond row counts

Row counts catch missing data but not wrong data. Add checksums or hashes per table or partition, sample records compared field by field, referential checks (every order has a customer), and business totals that someone in the business recognizes, such as yesterday's revenue or the number of active subscriptions. Agree the acceptance thresholds before the cutover, so validation is a decision rather than a discussion.

## Keep shared modules versioned and tested across environments

The architect's migration plan for the media company:

1. **PostgreSQL (8 TB)**: DMS continuous migration to AlloyDB for PostgreSQL over private connectivity. Full load takes about 30 hours; CDC keeps the target current. Cutover on Sunday: stop writes, wait for zero replication lag, promote, switch the application's connection string, run smoke tests. Planned downtime: 30 minutes.
2. **Video files (900 TB)**: two Transfer Appliances for the bulk of the archive, shipped to Google; meanwhile Storage Transfer Service agents sync new and changed files every night. After the appliance data is uploaded, a final incremental sync runs before cutover. Files land in a regional bucket with lifecycle rules (Standard for 90 days, then Coldline).
3. **Reporting**: Datastream streams changes from the new AlloyDB database into BigQuery, where the finance report is rebuilt; for two weeks, both old and new reports run and are compared every morning.
4. **Rehearsal**: a full rehearsal two weeks before cutover measures every step and validates counts and checksums.

Validation query run in BigQuery after cutover:

```sql
SELECT 'articles' AS tbl, COUNT(*) AS rows, SUM(FARM_FINGERPRINT(TO_JSON_STRING(t))) AS checksum
FROM `media.cms.articles` AS t
UNION ALL
SELECT 'assets', COUNT(*), SUM(FARM_FINGERPRINT(TO_JSON_STRING(t)))
FROM `media.cms.assets` AS t;
```

The results are compared with the same calculation on the source export, and the finance team signs off the parallel reports before the old system is switched off.

Publish clear deprecation notices and automated upgrade pull requests whenever base container images or Terraform modules receive security patches.

:::predict Why do platform teams publish golden VM images and vetted Terraform modules?
Reusable hardened templates bake in security baselines, agents, and tagging so app teams move faster without re-inventing compliance.
:::

:::warning Avoid copying and pasting raw infrastructure templates across dozens of repos
- **Unrealistic transfer estimates.** Calculate time from bandwidth and volume, and include retries.
- **Big-bang data copy at cutover.** It takes too long. Use continuous replication and incremental sync.
- **No rehearsal.** The real cutover overruns. Rehearse and time each step.
- **Validation by "it looks fine".** Silent data loss. Use counts, checksums and business reconciliation.
- **Forgetting downstream consumers.** Reports and integrations break after cutover. Use Datastream or parallel runs.
- **No management tooling after go-live.** Patching and backups lapse. Set them up as part of the migration.

- **Switching off the source immediately.** If a problem appears a week later, there is no way back. Keep the source read-only for an agreed period.
:::

:::exam-lens Support repeatable implementation with centralized platform tooling
- Choose Database Migration Service for homogeneous and heterogeneous database moves.
- Use Datastream for change data capture into BigQuery or Cloud Storage.
- Choose Storage Transfer Service or Transfer Appliance from volume, bandwidth and deadline.
- Plan cutover rehearsals, validation and post-migration management tooling.

Key takeaways:

- DMS migrates databases with continuous replication and short cutovers.
- Datastream keeps analytics current through change data capture.
- Storage Transfer Service syncs online; Transfer Appliance moves very large volumes offline.
- Rehearse cutovers and validate data with numbers, not impressions.
- Put management tools in place before go-live.
:::
