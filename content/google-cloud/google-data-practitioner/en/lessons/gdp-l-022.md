---
id: gdp-l-022
exam: google-data-practitioner
exam_version: Associate Data Practitioner Certification Exam Guide v1.0
objective_ids:
- gdp-4.1
lang: en
title: Share governed data through Analytics Hub listings
summary: Let consumers discover and query shared data through a linked dataset with clear ownership boundaries.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/bigquery/docs/analytics-hub-introduction
  title: Introduction to BigQuery sharing | Google Cloud
  checked: '2026-12-13'
  expect:
  - Subscribing to a listing creates a linked dataset in your project without replicating data
- url: https://docs.cloud.google.com/iam/docs/choose-predefined-roles
  title: Find the right predefined roles | IAM
  checked: '2026-12-13'
  expect:
  - select the role or roles that contain the fewest permissions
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
A city transportation agency publishes an approved, aggregated traffic dataset for university researchers. Researchers need to discover the dataset and run analysis in their own BigQuery projects. The agency must retain control of the source tables, avoid unmanaged copies, and make the sharing terms and access path visible to both organizations.
:::

## What you need to know

:::predict A project owner discovers that a former vendor still has project-level access, while the service account used by the current scheduled export has only its documented bucket permissions; which access should the owner remove first, and what evidence should be preserved?
Remove the former vendor's project-level grant after confirming ownership and any active handoff, then preserve the IAM policy snapshot and access review record. The current service identity has a scoped operational need, while the vendor grant is stale and broader than the active work requires.
:::

### Understand the sharing model
BigQuery sharing, formerly called Analytics Hub, uses data exchanges and listings to make data products discoverable. A publisher creates a listing for a dataset or supported resource and describes what subscribers may use. A consumer subscribes to the listing. For a shared dataset, this creates a linked dataset in the subscriber’s project. The linked dataset does not replicate the underlying data, and the subscriber can query supported tables and views without receiving direct authorization on the source dataset.

The linked dataset is a consumer-side access point. It does not transfer ownership of the publisher’s source dataset. Subscribers can query the shared standard tables and views, but cannot add or update objects in the linked dataset. That boundary is useful when a producer wants to publish a governed view while retaining administrative control. A linked dataset is not a private copy for offline use, and a consumer should not assume it can modify or extend objects inside the shared dataset.

Listings support discovery and subscription workflows, but they do not replace data classification, privacy review, or a contract. The publisher should identify the intended audience, permitted use, refresh expectations, data owner, and support contact. Use views or a curated dataset to limit columns and rows before sharing. Remove direct access grants that bypass the intended listing model when policy requires subscription tracking.

### Distinguish the roles
Analytics Hub roles divide tasks. A publisher manages exchanges and listings. A subscriber discovers data, subscribes, and uses the resulting linked dataset. Assign roles to groups or service identities at the narrowest supported scope. Do not use a broad project owner role simply to let a consumer query a listing. The user also needs appropriate BigQuery permissions in the consumer project to run jobs and save results in a dataset they own.

A subscriber’s query reads shared data, while query results are written to resources in the consumer’s project. Those are different permission boundaries. A researcher may be allowed to query a linked dataset but still lack permission to create a destination table. Conversely, permission to write a result in the consumer project does not grant authority to alter the publisher’s source. Explain both sides when troubleshooting “permission denied.”

| Need | Sharing mechanism | What it means |
|---|---|---|
| Discover an approved data product | Listing in an exchange | Publisher describes the available resource and audience |
| Query shared tables in the consumer project | Linked dataset subscription | Consumer queries without a replicated dataset copy |
| Work with data outside the publisher’s controlled listing | Authorized direct access or a managed export | Requires a separate access and governance decision |
| Write analysis results | Consumer-owned BigQuery dataset | Consumer controls its own output location and permissions |
| Deliver event messages from a shared topic | Linked Pub/Sub subscription | Message access is shared without duplicating the source topic |

### Govern the lifecycle
The publisher owns the source data’s quality, update process, and disclosure decision. A stable listing should link to curated data whose schema and semantics are documented. If the dataset changes, communicate schema changes, refresh expectations, and deprecation plans. Monitor usage and subscription activity against the stated purpose. Revoke a subscription or listing when access is no longer approved, then check whether the consumer created any separate copies under its own control.

The consumer remains responsible for its own analysis outputs, access controls, retention, and onward sharing. A linked dataset avoids a data copy at subscription time, but query results can be materialized elsewhere if the consumer has permission. Governance therefore needs an explicit rule for derived data. A listing is a controlled sharing interface, not a guarantee that every downstream artifact remains inside the publisher’s boundary.

For sensitive information, share the minimum useful fields. Aggregation, de-identification, or row filtering should be considered before publishing, with review appropriate to the data. A listing description should not expose personal or confidential details. Access logs and usage records help answer who subscribed and whether a data product is used as intended, but they do not replace data owner review.

## How it works in practice

The agency creates a curated BigQuery dataset containing a view that exposes daily traffic counts by road segment and date. It excludes device identifiers and raw location events. The publisher confirms that the view’s aggregation level and refresh schedule meet the approved research purpose. A data steward documents the schema, update cadence, support contact, allowed use, and any restrictions in the listing description.

The publisher creates or selects a data exchange, creates a listing, selects the curated dataset or view, and configures who can discover and subscribe. It assigns the minimum publisher permissions to the responsible group. The consumer’s project administrator assigns the subscriber role to the research group. The researcher opens the listing, subscribes, and verifies that the linked dataset appears in the consumer project.

The researcher then runs a query against the linked dataset and writes results to a consumer-owned dataset:

```sql
SELECT observation_date, road_segment, average_vehicle_count
FROM `research-project.shared_traffic.daily_counts`
WHERE observation_date >= DATE_SUB(CURRENT_DATE(), INTERVAL 30 DAY);
```

The fully qualified name is illustrative; the consumer should use the actual linked dataset and object names shown after subscription. The query job runs in the consumer’s project, so that project must have billing and job permissions configured. The output destination should have access controls and retention appropriate to the researcher’s work. If the query fails, first check whether the group can discover and subscribe, then whether it can query the linked dataset, and finally whether the consumer project allows the job and destination write.

Before broad rollout, test with a small pilot group. Verify that the listing exposes only approved objects and that users cannot modify the shared dataset. Confirm the publisher can update the curated source without creating an alternate public path. Ask the consumer to demonstrate the query and explain where results are stored. Record the subscription owner so access can be reviewed when a researcher changes teams or the project closes.

When the source schema changes, publish a versioned note or migration window. Test representative consumer queries against the new schema before removing old fields. If the listing is retired, communicate the date and replacement path, remove listing access, review active subscriptions, and document that derived copies remain under consumer governance. The process should distinguish closing access to the shared source from deleting consumer-created output data.

:::warning Common pitfalls
- **Treating a linked dataset as a replicated dataset.** It is a queryable access point and does not copy the source data at subscription time.
- **Assuming subscribers can edit shared objects.** They can query supported shared objects but cannot add or update objects in the linked dataset.
- **Granting direct source access to make a listing work.** Diagnose the subscription role and consumer query permissions first.
- **Ignoring the consumer’s result location.** Query output is governed in the consumer project and may create a separate copy.
- **Publishing raw data before review.** Curate fields and aggregation to fit the approved purpose.
- **Assuming revoking a subscription deletes derived data.** Review and communicate the consumer’s separate retention obligations.
:::

:::exam-lens Exam focus
- Describe how exchanges and listings support discovery and subscription.
- Explain the linked dataset boundary and the fact that source data is not replicated at subscription.
- Separate publisher permissions from subscriber query and destination permissions.
- Identify governance responsibilities that remain with both publisher and consumer.
- Distinguish a shared dataset from a linked Pub/Sub subscription when the resource is a message topic.
:::

## Summary

- A listing exposes an approved data product for discovery and subscription.
- A BigQuery subscription creates a linked dataset in the consumer project without a source data copy.
- Publishers retain control of source objects; subscribers query but do not modify linked objects.
- Consumer query jobs and output datasets require permissions in the consumer project.
- Document purpose, ownership, schema changes, access review, and derived-data handling.
