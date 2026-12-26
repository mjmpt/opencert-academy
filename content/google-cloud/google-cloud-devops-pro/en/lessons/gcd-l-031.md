---
id: gcd-l-031
exam: google-cloud-devops-pro
exam_version: Exam guide live November 23, 2026
objective_ids:
- gcd-4.2
lang: en
title: Route, analyze, and retain logs for incident and audit use
summary: Route, analyze, and retain logs for incident and audit use.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/logging/docs/routing/overview
  title: Route log entries (Google Cloud)
  checked: '2026-12-13'
  expect:
  - Cloud Logging uses log sinks to route log entries
  - Each log sink contains one inclusion filter
- url: https://docs.cloud.google.com/logging/docs/buckets
  title: Configure log buckets (Google Cloud)
  checked: '2026-12-13'
  expect:
  - between 1 day and 3650 days
  - You can’t change the retention period of the _Required log bucket
- url: https://docs.cloud.google.com/logging/docs/log-analytics
  title: Analyze logs using Logs Explorer and Observability Analytics (Google Cloud)
  checked: '2026-12-13'
  expect:
  - use the Logs Explorer
  - Observability Analytics
- url: https://docs.cloud.google.com/trace/docs/trace-sampling
  title: Trace sampling (Google Cloud)
  checked: '2026-12-13'
  expect:
  - Cloud Trace doesn’t support tail-based sampling
  - sampling decisions must be made in the components that send data to Cloud Trace
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scenario
A healthcare SaaS operator has production projects in several folders. An audit requires centralized review of selected activity logs, while engineers need searchable application logs and a longer retention period for a defined evidence set. The current setup stores most entries in project-local buckets with inconsistent retention.
:::

## What you need to know

### Follow the entry from source to destination
Cloud Logging receives log entries from Google Cloud services, applications, and other providers. A Log Router evaluates sinks at the resource where an entry originates and along its resource hierarchy. A sink has an inclusion filter and can have exclusion filters. If the entry matches the inclusion filter and no exclusion filter, the sink routes it to its destination. If no inclusion filter is configured, every entry matches it. Several sinks can independently route the same entry, so duplicate destinations and unexpected storage should be part of the design review.

The system creates `_Required` and `_Default` sinks for projects, folders, organizations, and billing accounts. The `_Required` sink routes a defined subset of audit logs to its corresponding required bucket and cannot be modified or deleted. `_Default` routes entries not excluded by its filter to the default bucket and can be modified or disabled. Do not assume that all audit logs are in `_Required`, or that changing `_Default` changes the required audit path. Inspect the sink filters and destinations for the specific log type under investigation.

A sink can route to a Cloud Logging bucket, a project, Cloud Storage, BigQuery, or Pub/Sub, subject to destination-specific requirements. A bucket keeps data available to Logs Explorer and can support Observability Analytics when configured. BigQuery is useful for joining log data with other datasets. Pub/Sub can feed a downstream processor or third-party system. Cloud Storage supports longer-term object storage workflows. Select the destination based on query needs, access model, retention, and downstream processing rather than treating every destination as interchangeable.

### Aggregated routing and hierarchy
An aggregated sink at a folder or organization can collect matching entries from descendants. A non-intercepting aggregated sink routes matching entries and allows child-level sinks to continue evaluating them. An intercepting sink can override routing lower in the hierarchy. When an entry matches an intercepting sink, it is routed to that sink and to the originating resource’s `_Required` sink. If it does not match, child sinks continue to evaluate it. This behavior matters when central policies govern where logs may be stored.

The destination project needs the permissions required for the Log Router to write there. A sink can appear correctly configured and still fail to route if the destination or IAM is wrong. Review sink error logs and Essential Contacts notifications. Also remember that sinks are not retroactive. They route entries received after the sink is created or corrected. If historical entries already exist in a log bucket, use a supported copy or export workflow for those existing records.

### Analyze in the right interface
Logs Explorer is designed for troubleshooting and exploration. Its query language can filter by resource, log name, severity, and structured payload fields. It can help locate individual entries and inspect a spike. It does not provide aggregate operations such as counting every matching entry. Observability Analytics provides SQL-based analysis for supported log buckets and is suited to grouping, joins, and trends. The interfaces use different query languages and capabilities. A troubleshooting filter pasted into the SQL interface is not necessarily a valid SQL query.

A useful incident query starts narrow. Filter to the project or resource, a time range, and a severity or request attribute. Then broaden only when the evidence points to another component. Include trace identifiers or request correlation fields when available, but avoid putting sensitive values into shared query examples. Save reusable queries with clear ownership and purpose. A query that spans every project and an unnecessarily wide time range can be slow, noisy, and hard to interpret.

### Retention and protection
A log bucket controls storage and retention. The `_Default` bucket has a default retention period of 30 days unless changed. User-defined buckets let an operator select location and retention. Bucket retention can be adjusted within documented limits for supported buckets, but `_Required` retention cannot be changed. Folder or organization buckets have further retention limitations. To apply custom retention to organization-level entries, route the relevant entries to a project-level bucket and configure that bucket’s retention.

Retention is not a complete records policy. Decide which entries are needed, where they may be stored, who can query or export them, and when they should expire. A sink exclusion is applied after an entry reaches the Logging or Telemetry API. Exclusions therefore do not reduce write API usage, and an exclusion may remove data needed by responders. Use a narrow filter and review its effect. For evidence that must remain protected, use appropriate IAM, a destination with suitable controls, and a documented retention owner. Some bucket protections such as locking are consequential and should be treated as an irreversible governance decision.

### Comparison

| Need | Suitable approach | Key consideration |
|---|---|---|
| Interactive troubleshooting | Logs Explorer | Filters individual entries, no aggregate operations |
| Trend or grouped analysis | Observability Analytics | SQL analysis on supported analytics-enabled data |
| Organization-wide selected routing | Aggregated sink | Understand intercepting versus non-intercepting behavior |
| Longer searchable retention | Project-level log bucket | Set location, access, and retention deliberately |
| Downstream processing | Pub/Sub sink | Operate and secure the consumer pipeline |

## How it works in practice

The operator first inventories current sinks and buckets. The audit team specifies the exact activity log categories and destination project. A central aggregated sink at the appropriate hierarchy level routes only those entries to a restricted audit bucket. The team checks whether a non-intercepting sink is sufficient or whether hierarchy policy requires an intercepting sink. It grants the sink writer identity access to the destination and checks for routing errors after a controlled event. A separate application sink routes selected structured application logs to an analytics-enabled project bucket.

For a production incident, an engineer opens Logs Explorer, scopes the query to the affected service and time range, and filters on severity and a trace identifier. After locating related entries, the engineer uses the trace field to correlate an application error with request spans. To measure a repeated failure pattern, the analyst queries the analytics-enabled bucket with SQL and groups by normalized error class and deployment revision. The saved query avoids personal or secret fields.

The compliance owner chooses a retention period based on the organization’s policy, then verifies the bucket’s location and access controls. If entries need to outlive the default project bucket, the team routes the required subset to a suitable project-level bucket. It does not expect a newly created sink to populate prior history. For existing entries, it plans a supported copy operation and checks counts and timestamps at the destination. A quarterly review confirms that filters still match the required logs and that exports have a working owner.

Before disabling any route, the team checks `_Required`, `_Default`, custom sinks, and aggregated sinks along the hierarchy. It compares current filters and destinations with the audit requirement. A staged change in a non-production project verifies that the inclusion and exclusions behave as intended. Monitoring the sink error reports after deployment helps catch missing permissions or invalid destinations before a retention gap grows.

:::predict The audit team sees a missing service event in its central bucket; the source project has the log, the sink filter excludes that resource type, and the bucket retention is already at its approved limit. Which evidence should you check first?
Compare the sink inclusion filter and destination permissions with the source entry, then verify the required retention and query scope before changing routing.
:::

:::warning Common pitfalls
- **Expecting a sink to copy old entries.** Sinks route new incoming entries; handle historical data separately.
- **Assuming exclusions save write quota.** Exclusions apply after receipt by the Logging or Telemetry API.
- **Disabling `_Default` without checking other routes.** Confirm which entries each sink receives and where they go.
- **Using Logs Explorer for aggregation.** Use Observability Analytics for grouped or aggregate analysis.
- **Setting organization-level retention as if it were project-level.** Check bucket scope and route to a project bucket if custom retention is required.
:::

:::exam-lens Exam focus
- Trace a log entry through source-level and aggregated sinks.
- Distinguish required and default sinks and their change controls.
- Select a destination and analysis interface based on query and retention needs.
- Explain why sink creation and exclusions do not behave as historical backfill or write-quota controls.
:::

## Summary

- Log Router sinks evaluate filters and route entries to configured destinations.
- Aggregated sinks centralize hierarchy-wide routing, with different intercepting behavior.
- Logs Explorer supports investigation; Observability Analytics supports SQL analysis and aggregation.
- Retention depends on bucket scope, and required-bucket retention is fixed.
- Plan IAM, filters, historical copies, and retention ownership as one evidence workflow.
