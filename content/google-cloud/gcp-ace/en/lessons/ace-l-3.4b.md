---
id: ace-l-3.4b
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-3.4]
lang: en
title: "Cloud Logging: log buckets, sinks, audit logs and queries"
summary: "Find and route logs: query with the Logging query language, route with sinks, and understand audit log types, retention and exclusions."
origin: ai-draft
sources:
  - url: https://cloud.google.com/logging/docs/routing/overview
    title: "Routing and storage overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["sink"]
  - url: https://cloud.google.com/logging/docs/audit
    title: "Cloud Audit Logs overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["admin activity"]
  - url: https://cloud.google.com/logging/docs/analyze/query-and-view
    title: "Query and view logs (Google Cloud)"
    checked: 2026-11-23
    expect: ["log"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Operational scenario
Security asks who deleted a bucket last Tuesday and wants all audit logs kept for a year outside the production projects. The platform team wants application logs sent to BigQuery for analysis, and finance notices that debug logs from one service cost more than the service itself. You use Logging to find the answer and to route and trim the data.
:::

## Log buckets, sinks, audit logs and queries

### How logs flow

Applications and Google services write **log entries** to Cloud Logging. Every project, folder and organization has a **Log Router**. The router evaluates **sinks**, each with a filter and a destination, and stores the entries. Every project has two default **log buckets**: `_Required` (admin activity and system event audit logs, kept 400 days, cannot be changed or disabled) and `_Default` (everything else, kept 30 days by default, configurable). A `_Default` sink sends non-required logs to `_Default`, and you can edit or disable it.

### Audit logs

**Cloud Audit Logs** record who did what, where and when:

| Type | Records | Default |
|---|---|---|
| Admin Activity | Configuration and metadata changes (create, delete, IAM changes) | Always on, free |
| Data Access | Reads of configuration and reads or writes of user data | Off for most services (BigQuery's are on), billable |
| System Event | Google-initiated changes such as live migration | Always on |
| Policy Denied | Requests denied by security policy such as VPC Service Controls | On |

The answer to "who deleted the bucket" is an Admin Activity entry with `protoPayload.methodName="storage.buckets.delete"`, with the principal email in `protoPayload.authenticationInfo.principalEmail`.

### Sinks and destinations

A sink exports matching entries to a destination, such as:

| Destination | Use |
|---|---|
| Log bucket (another project) | Central retention, Log Analytics queries |
| BigQuery dataset | SQL analysis and joins |
| Cloud Storage bucket | Low-cost long-term archive |
| Pub/Sub topic | Streaming to SIEMs or other tools |
| Another project's `_Default` or custom bucket | Central logging project |

Sinks have a **writer identity** (a service account) that must be granted permission to write to the destination. An **aggregated sink** at the folder or organization with `--include-children` exports logs from all projects below it, which is how you build a central audit archive.

### Retention, exclusions and cost

**Retention** is set per bucket. Increasing retention costs more. **Exclusion filters** drop entries before storage, and are useful for noisy debug logs. They reduce cost, but excluded logs cannot be recovered, so exclude with care. Logs routed to sinks are still evaluated before exclusion on the destination bucket's sink, depending on the setup.

### Queries and Log Analytics

The **Logs Explorer** uses the **Logging query language**: fields with operators, for example `resource.type="gce_instance" AND severity>=ERROR AND timestamp>="2026-11-18T00:00:00Z"`. **Log Analytics** upgrades a bucket so that you can run SQL over logs, and link it to BigQuery. IAM controls who can see which logs: `roles/logging.viewer`, `roles/logging.privateLogViewer` (for Data Access logs) and `roles/logging.admin`. **Log views** restrict access to part of a bucket.

## Route and filter operational log streams

Find out who deleted the bucket:

```bash
gcloud logging read \
  'protoPayload.methodName="storage.buckets.delete" AND timestamp>="2026-11-17T00:00:00Z"' \
  --project=ecom-web-prod-4821 --limit=5 \
  --format="table(timestamp,protoPayload.authenticationInfo.principalEmail,protoPayload.resourceName)"
```

Create a central, aggregated audit archive in Cloud Storage for a year, covering the whole organization:

```bash
gcloud storage buckets create gs://retail-audit-archive --location=europe-west4 --uniform-bucket-level-access
gcloud storage buckets update gs://retail-audit-archive --retention-period=1y

gcloud logging sinks create org-audit-sink storage.googleapis.com/retail-audit-archive \
  --organization=ORG_ID --include-children \
  --log-filter='logName:"cloudaudit.googleapis.com"'
```

The command prints the sink's writer identity. Grant it the object creator role on the bucket:

```bash
gcloud storage buckets add-iam-policy-binding gs://retail-audit-archive \
  --member="serviceAccount:WRITER_IDENTITY" --role="roles/storage.objectCreator"
```

Send application logs from a project to BigQuery:

```bash
bq mk --dataset ecom-data-dev-4823:app_logs
gcloud logging sinks create app-to-bq bigquery.googleapis.com/projects/ecom-data-dev-4823/datasets/app_logs \
  --project=ecom-web-prod-4821 --use-partitioned-tables \
  --log-filter='resource.type="cloud_run_revision" AND severity>=INFO'
```

Reduce cost by excluding DEBUG logs from one noisy service in the default sink, and lengthen retention only where needed:

```bash
gcloud logging sinks update _Default --project=ecom-web-prod-4821 \
  --add-exclusion=name=drop-debug,filter='resource.type="cloud_run_revision" AND resource.labels.service_name="catalog" AND severity<=DEBUG'
gcloud logging buckets update _Default --location=global --retention-days=60 --project=ecom-web-prod-4821
```

Turn on Data Access audit logs for Cloud Storage by editing the IAM audit configuration for the project, which adds `DATA_READ` and `DATA_WRITE` log types for the service. Apply it with:

```bash
gcloud projects get-iam-policy ecom-web-prod-4821 --format=json > policy.json
# add an auditConfigs entry for storage.googleapis.com with DATA_READ and DATA_WRITE, then:
gcloud projects set-iam-policy ecom-web-prod-4821 policy.json
```

Use Terraform's `google_logging_project_sink` or `google_logging_organization_sink` resources to keep these in code.

### Choosing a destination

| Need | Destination |
|---|---|
| Search in the console, 30 to 400 days | Log bucket |
| Join with business data, SQL | BigQuery or Log Analytics |
| Cheapest long-term, compliance archive | Cloud Storage with retention |
| Send to an external SIEM | Pub/Sub |

### Operating the logging setup

Treat logging as a service you run. Put the central audit sink in Terraform, and keep the destination bucket in a dedicated logging project that only the security team can administer. Test that logs arrive: after creating a sink, perform an action that matches the filter and confirm that an object or row appears within a few minutes. Alert on the Logging metric `logging.googleapis.com/exports/error_count`, which counts failed exports, so a broken sink is detected rather than discovered during an audit.

Understand cost drivers. Ingestion is billed by volume into log buckets, with a free monthly allotment, and storage beyond the default retention is billed. Routing to Cloud Storage or BigQuery has its own storage cost. The usual savings are to exclude debug logs, shorten retention in non-production, avoid duplicate routes (the same entry sent to two paid buckets), and choose Cloud Storage for long-term archives. If a compliance rule asks for immutable logs, send them to a bucket with a locked retention policy as in lesson 3.2.

Finally, protect privacy. Logs can contain personal data, tokens and passwords written by careless code. Sensitive Data Protection can inspect and de-identify logs, and log views limit who can read sensitive fields. Developers should never log full request bodies for payment or health flows.

## Operational gotchas to watch for

- **Forgetting the writer identity permission.** The sink exists but nothing arrives.
- **Expecting Data Access logs by default.** They are off for most services and billable.
- **Excluding logs you may need for audit.** Exclusions are final.
- **Sinks only at project level.** Aggregated sinks cover new projects automatically.
- **Assuming `_Required` can be shortened.** It is fixed at 400 days.
- **Granting `logging.admin` to everyone.** Use viewer roles and log views.

:::warning Cloud Audit Logs categories have different retention and cost profiles
**Admin Activity** audit logs are always enabled at no extra charge (tracking who created, deleted, or modified IAM/resources). **Data Access** audit logs are disabled by default (except for BigQuery) because high-volume read logging can generate significant ingestion costs. Enable Data Access logs selectively for sensitive buckets or secrets.
:::

:::predict Security requires exporting all production IAM changes and admin activity logs to a separate immutable archive project owned by the security team for five years. How do you route those logs automatically?
Create a **log sink** with an inclusion filter matching the target audit logs and set its destination to a **Cloud Storage bucket** (with Retention Lock) or **BigQuery dataset** inside the central security project, granting the sink's writer identity permissions on the destination.
:::

Remember to apply **exclusion filters** thoughtfully to noisy debug logs inside `_Default` sinks while **never** excluding Admin Activity or System Event audit logs needed for incident reconstruction.

Verify log sink writer identity permissions whenever creating a sink to a cross-project destination so audit logs never drop silently due to missing write access.

:::exam-lens What the exam tests
- Find who did what with Admin Activity audit logs.
- Create a sink with the right filter and destination, and grant its writer identity.
- Know default buckets, retention and which audit logs are on by default.
- Reduce cost with exclusions and shorter retention.
- Choose a log destination by purpose.
:::
