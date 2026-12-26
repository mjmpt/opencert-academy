---
id: gdp-l-006
exam: google-data-practitioner
exam_version: Associate Data Practitioner Certification Exam Guide v1.0
objective_ids:
- gdp-1.2
lang: en
title: Place staged and analytical data in compatible locations
summary: Apply the documented concepts to a concrete Google Cloud data workflow.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/storage/docs/locations
  title: Bucket locations (Google Cloud)
  checked: '2026-12-13'
  expect:
  - A bucket's location defines the physical place where your object data resides
  - dual-region
- url: https://docs.cloud.google.com/bigquery/docs/external-tables
  title: Introduction to external tables (Google Cloud)
  checked: '2026-12-13'
  expect:
  - colocated with your BigQuery dataset
  - without loading it into BigQuery storage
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
A European logistics company stages daily route files in Cloud Storage and queries them from BigQuery. A new analyst creates the dataset in a US multi-region because it was the console default in a prior project. The first external-table query fails, and the privacy reviewer asks where the source objects and analytical copies are stored. The platform owner must resolve compatibility and document a location choice tied to residency, availability, and performance needs.
:::

## What you need to know

### A location is a data placement decision

A Cloud Storage bucket's location determines the geographic placement of its object data. Google Cloud offers regions, dual-regions, and multi-regions, with different replication and service characteristics. A region identifies a geographic area. A dual-region uses a pair of regions. A multi-region covers a larger geographic area. These labels describe placement options; they do not mean every service resource in a project is automatically stored in that location.

BigQuery datasets also have a location. A table created in a dataset follows the dataset's location. For workflows that read or write across services, check each service's rules rather than assuming a project-level setting controls all data. BigQuery external-table documentation states that a Cloud Storage bucket used by a BigQuery external table must be colocated with the dataset containing that table definition. This is a compatibility requirement for the external query path.

### Balance requirements explicitly

Location selection commonly balances data residency, latency, availability, durability, and cost. An organization may be required to keep personal or regulated data in specified geographies. That is an organization and legal requirement to establish with the data owner, not a region label an engineer can infer. Performance can improve when data and compute are colocated. Replication across locations can improve resilience but may change cost and replication behavior.

A region is often a direct fit when processing can remain in one geography and the workload needs regional analytics. Dual-region can support cross-region redundancy with specific geographic control. Multi-region may serve broader geographic access. None is automatically the right answer for every dataset. The application must also meet recovery goals, access patterns, and applicable data handling rules.

### Separate staging from analytical copies

A staging bucket holds source objects before or during ingestion. A BigQuery managed table is a separate analytical copy. An external table points to the source objects without first loading them into BigQuery storage. For an external table, placement must satisfy the documented colocation rule. For a load job, verify the supported source and destination location rules for the specific data path. Avoid designing a pipeline around cross-location movement until those constraints and transfer implications are clear.

A source can also have distinct operational and analytical retention. A bucket might hold the delivered raw file for a defined period, while BigQuery tables are partitioned or retained according to analysis requirements. Location is not the same as storage class, lifecycle, encryption key, or access policy. Those controls are related but require separate decisions.

## How it works in practice

The logistics owner first records three requirements: route files contain customer-linked data; analysts work from a European BigQuery dataset; and the team needs a recovery copy outside one region. The privacy and legal owners confirm the permitted geography. The engineer then checks the exact Cloud Storage and BigQuery locations before creating a table. They discover that the existing bucket is in a US multi-region and the dataset is in Europe, so the external-table design does not meet the documented colocation condition.

The engineer does not move production objects as a quick fix. They create a new bucket in the approved compatible location, copy a non-sensitive test file through the approved path, and verify an external table in a scratch dataset. They also test a managed load into a disposable table because the final design may choose a BigQuery copy rather than external querying. The test validates query access and data shape; it does not replace a residency approval.

A small decision record can capture the intended placement:

```text
Source bucket: regional location approved for route data
BigQuery dataset: same location for the external-table path
Recovery copy: approved second location with named owner
Ingestion: daily batch load after schema and row-count checks
Review: data owner approves residency and retention before production
```

This is an operational record, not a configuration syntax. Exact location names and transfer procedures must be checked against the organization's approved region list and current product documentation. The engineer records the object prefix and dataset ID without putting sensitive sample rows into the ticket.

For a requirement that calls for resilience across regions, the team compares a dual-region bucket with a region plus a separately managed backup copy. A dual-region provides a defined paired location option, while a separate copy can provide more control over retention and recovery testing. The correct choice depends on recovery objectives and service support. The team runs a restore test, records its result, and identifies who can authorize failover. Replication is not proof that the application can recover.

The analyst's original US dataset is not silently repurposed. The owner checks whether it contains data, whether any downstream queries depend on it, and whether deletion or migration is appropriate. After approvals, a new dataset is created in the intended location and the external definition is recreated. The team updates the runbook to check bucket and dataset locations before onboarding future feeds.

## Comparison

| Location pattern | Main property | Typical consideration |
|---|---|---|
| Region | Data is placed in one geographic region with regional redundancy characteristics | Residency, regional latency, and cost |
| Dual-region | Data is placed across a selected pair of regions | Cross-region resilience with location control |
| Multi-region | Data is placed across a broader geography | Broad access patterns and geographic coverage |
| External table | Query references data outside BigQuery storage | Source permissions and bucket-dataset colocation |
| Loaded BigQuery table | Data is copied into BigQuery-managed storage | Dataset location and deliberate load behavior |

## Resolve a location mismatch with a controlled test

A European logistics team reports that an external table cannot read a route file after a dataset was created in a US multi-region. The ticket also asks whether customer-linked data can remain in the approved European geography and whether a second location is required for recovery. These are separate questions. The query failure has a technical location constraint; residency and recovery require decisions from the appropriate data and service owners.

Collect concrete evidence before moving objects. Record the bucket location, BigQuery dataset location, table type, exact error text, object path, and whether a small non-sensitive object can be read. The bucket is in a European region and the dataset is in a US multi-region. Google Cloud’s external table documentation requires the Cloud Storage bucket to be colocated with the BigQuery dataset for this path. This explains the failure. It does not establish that either location meets the organization’s residency policy.

One competing explanation is missing permission. Check whether the querying identity has the required access to the dataset and source objects, and compare the error with a controlled test using an authorized identity. Another is a malformed URI or unsupported source format. Verify the object path and format against documentation. If an approved test identity succeeds against a same-location sample but fails against the mismatched production path, the location evidence is strong. Do not broaden IAM permissions or move sensitive data as an experiment.

The owner confirms that the route data must remain in the approved European geography. The engineer creates a scratch dataset in the same location as the bucket and tests an external table against a non-sensitive sample. The query succeeds and the expected row count matches the sample manifest. This confirms compatibility for the tested path. The team still needs to decide whether external querying satisfies performance and retention needs. A managed BigQuery copy may be preferable for repeated analysis, but that choice must also respect location and approved data movement.

Location choices carry distinct properties. A region places data in one geographic region. A dual-region uses a selected pair of regions. A multi-region spans a broader area. These labels do not imply that every project resource follows the same placement, and they do not replace a data residency decision. Service availability, replication behavior, latency, cost, and recovery objectives should be verified for the specific product and configuration. Avoid statements such as “multi-region is always safer” because recovery depends on the application and its recovery process.

The recovery question needs an explicit target. The team asks how much data loss is acceptable, how quickly service must resume, which owner can authorize restoration, and whether a second copy must be independently tested. A dual-region bucket may fit a defined cross-region requirement, while a separate managed copy can offer different retention and recovery controls. Compare documented service behavior with the organization’s objectives. Replication does not prove that permissions, queries, or dependent jobs work after a regional incident.

For an approved test, use a small file with synthetic route values, record its object generation and location, create the external definition in a scratch dataset, and verify a row count and a known aggregate. Then test a managed load separately if that is a candidate. Keep the two results distinct. A successful external query validates access and location for the sample; it does not demonstrate full production capacity or approve a residency exception. Do not repurpose the existing US dataset until its owner confirms downstream dependencies and data handling obligations.

The final ticket should include current and intended locations, the product rule that explains the failure, access checks, sample test result, data owner decision, and recovery owner. This gives future analysts a preflight checklist and prevents a repeated mismatch. It also makes clear which evidence is technical and which decision belongs to governance.

:::predict The source bucket is in an approved European region and the BigQuery dataset is in a US multi-region. An authorized same-location sample works. What is the next safe action?
Create or use an approved BigQuery dataset colocated with the bucket, then validate the external table with a non-sensitive sample. Record residency approval separately and do not move production objects or repurpose the US dataset until its owner reviews dependencies.
:::

```oca-lab
{
  "id": "gdp-l-006-location-check-branch",
  "title": "Resolve an external table location mismatch",
  "prompt": "Use the documented location constraint and controlled test to choose a compliant next step.",
  "start": "compatibility",
  "nodes": {
    "compatibility": {
      "prompt": "An approved European bucket and a US multi-region dataset fail for an external table. An authorized same-location sample succeeds. What should the engineer do?",
      "choices": [
        {
          "label": "Use an approved dataset colocated with the bucket and validate the external table on a non-sensitive sample.",
          "verdict": "best",
          "outcome": "The tested design meets the documented compatibility condition.",
          "explain": "The same-location test supports the colocation diagnosis. A controlled sample confirms the path while keeping production data and governance decisions protected.",
          "next": "recovery"
        },
        {
          "label": "Grant broader access to the US dataset and retry with production objects.",
          "verdict": "avoid",
          "outcome": "Permissions are changed despite location evidence.",
          "explain": "An authorized same-location sample already succeeds, pointing to location compatibility. Broader access does not correct a bucket and dataset placement mismatch."
        }
      ]
    },
    "recovery": {
      "prompt": "The query works in the colocated scratch dataset. The privacy reviewer has not approved any change to production placement. What belongs in the ticket before rollout?",
      "choices": [
        {
          "label": "Record the technical test and request the data owner’s residency and recovery decision before production changes.",
          "verdict": "best",
          "outcome": "Technical evidence and governance approval remain traceable.",
          "explain": "The sample validates a query path, not production residency or recovery requirements. Named approval and ownership are needed before selecting a production location."
        },
        {
          "label": "Move the production objects now because the scratch query succeeded.",
          "verdict": "avoid",
          "outcome": "A limited compatibility test is treated as production authorization.",
          "explain": "A successful synthetic sample proves neither approval nor downstream readiness. Production movement requires the data owner’s decision and dependency review."
        }
      ]
    }
  },
  "type": "branch"
}
```

:::warning Common pitfalls
- **Treating project location as a universal default.** Check the bucket and dataset independently.
- **Creating an external table across incompatible locations.** Verify the documented colocation requirement first.
- **Selecting a multi-region to solve every availability need.** Match the choice to residency, recovery, performance, and cost requirements.
- **Assuming replication guarantees recovery.** Test the restore and application recovery process.
- **Confusing location with access control.** IAM, encryption, retention, and lifecycle need their own configuration and review.
:::

:::exam-lens Exam focus
- Explain how Cloud Storage bucket locations and BigQuery dataset locations affect ingestion design.
- Recognize the colocation requirement for Cloud Storage external tables.
- Select a region, dual-region, or multi-region based on stated operational requirements.
- Distinguish data placement from storage class, access policy, and backup strategy.
:::

## Summary

- Bucket and dataset locations are separate choices that must be checked together.
- Cloud Storage external tables require the bucket to be colocated with the BigQuery dataset.
- Region, dual-region, and multi-region choices reflect different placement and resilience needs.
- Residency requirements come from the organization's approved rules and data owners.
- Validate a location design with a test and a recovery plan before production.
