---
id: pmle-l-2.1
exam: gcp-pmle
exam_version: "Professional Machine Learning Engineer exam guide with Gemini Enterprise Agent Platform"
objective_ids: [pmle-2.1]
lang: en
title: "Exploring data for ML in BigQuery: schema, distributions and point in time joins"
summary: "Exploration starts with grain, schema and completeness. Label rates decide which metrics are meaningful. Missingness has causes that change the fix. Point in time joins prevent future leakage. Cost discipline applies to exploration queries."
origin: ai-draft
sources:
  - url: https://docs.cloud.google.com/bigquery/docs/introduction
    title: "BigQuery overview (Google Cloud)"
    checked: 2026-12-10
    expect: ["BigQuery overview"]
  - url: https://docs.cloud.google.com/bigquery/docs/partitioned-tables
    title: "Introduction to partitioned tables (BigQuery)"
    checked: 2026-12-10
    expect: ["Introduction to partitioned tables"]
  - url: https://docs.cloud.google.com/bigquery/docs/best-practices-costs
    title: "Estimate and control costs in BigQuery (Google Cloud)"
    checked: 2026-12-10
    expect: ["Estimate and control costs"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A lending team wants a default risk model, but the feature table mixes application data, bureau scores and collections notes from three years of systems. The ML engineer is asked to explore before any model talk: what columns exist, which values are missing, how labels are distributed, and whether bureau scores were even available at application time. The exploration report must end with a training table definition the modelling team can defend in review.
:::

## What you need to know

### Start with schema and grain

Every exploration begins by naming the grain of each table: one row per application, per customer, or per loan. Joins between tables at different grains silently duplicate rows and inflate labels. Read the schema for column types, then profile each candidate feature for completeness, distinct values and simple distributions. A column that is mostly empty, constant, or recorded in incompatible units across source systems will damage a model no matter how sophisticated the algorithm. Write those findings down as inclusion and exclusion decisions with reasons.

BigQuery makes this profiling cheap when queries are written carefully. Aggregate queries over the full history can still scan a great deal, so filter to the analysis window, select only needed columns and use partitions where the table design offers them. The cost guidance for BigQuery, estimating cost before running and controlling bytes processed, applies to exploration queries exactly as it applies to training queries. A team that explores without cost discipline often discovers the lesson in the billing console, and the exam frequently hides a cost trap inside a simple sounding request to analyse everything.

### Distributions, labels and missingness

Label distribution sets the difficulty of the task. A default rate of a few percent means accuracy is a misleading headline metric, because predicting the majority class scores well while catching almost no defaults. Look at label rate by segment and over time, since a shift in the applicant mix or in collections policy can change what the label means. Missingness deserves the same treatment: distinguish a value that is missing because the product did not offer it, because a system failed to record it, or because the applicant never reached that step. Each cause needs a different handling rule.

Feature distributions need the same sceptical pass. Duplicated applications from the same customer, test records from a pilot system and future dated rows all distort training. Check ranges for impossible values such as negative ages or loan amounts beyond policy limits, and check correlations between candidate features that duplicate each other. Highly correlated duplicates rarely break a linear model outright, but they destabilise feature importance readings and waste effort. Exploration is where the team agrees what the columns mean, and that agreement is an input to every later modelling choice.

### Point in time correctness

The most expensive ML data error is leakage through time. A bureau score joined from the current table may reflect months of collections activity that happened after the application decision. A feature built from the full month cannot be used to predict an event in the middle of that month. Point in time joins attach the feature value that was known at the prediction moment, using event timestamps on both sides. In BigQuery this usually means joining on keys and requiring the feature timestamp to be at or before the decision timestamp, with the latest such record winning.

Write the rule in the training table contract: prediction moment, feature sources, freshness limits and label window. Then test it. Sample applications and manually trace a few feature values back to source records with timestamps before the decision. If any sampled feature traces to a later record, the join is wrong no matter how good the cross validated metrics look. Models trained with leaky joins show spectacular offline scores and fail in production, where the future records do not exist yet. The exam treats this pattern as a first class fault, and it should be treated the same way in design reviews.

## How it works in practice

The exploration query below profiles the applicant table grain, label rate and missingness in one pass. The filtered window and column list keep the scan deliberate.

```sql
SELECT
  COUNT(*) AS applications,
  COUNT(DISTINCT customer_id) AS customers,
  AVG(CAST(defaulted AS INT64)) AS default_rate,
  AVG(CASE WHEN bureau_score IS NULL THEN 1 ELSE 0 END)
    AS bureau_missing_rate,
  MIN(application_ts) AS first_application,
  MAX(application_ts) AS last_application
FROM `lending_ml.applications`
WHERE application_ts >= TIMESTAMP '2025-01-01'
  AND application_ts <  TIMESTAMP '2026-01-01';
```

Read the output as a set of decisions. If customers are fewer than applications, the grain question returns: the team must decide whether the model scores applications or customers and prevent the same customer appearing in both training and evaluation by accident. A high bureau missing rate needs a cause investigation before any imputation debate. The date range bounds the first training window, and the next query in the report joins bureau snapshots with the point in time rule so the modelling team can compare label rates under correct and naive joins.

A final exploration artefact ties the findings together: a one page data contract listing grain, label definition, feature sources with availability timestamps, missingness rulings and the exact training window. Reviewers sign that contract before modelling starts, and later disputes about leakage or label meaning return to a document rather than to memory. When a new source joins the next quarter, the contract gains a row describing its grain, timestamp field and availability rule, and existing rows stay untouched. That versioning habit lets the team evolve data sources without silently changing the meaning of historical training rows. Exploration quality is visible in how boring that contract looks at review time.

### Comparison

| Exploration finding | Risk if ignored | Decision to record |
| --- | --- | --- |
| Two grains in source tables | Duplicated rows and inflated labels | Join keys and prediction grain |
| Defaults are rare | Accuracy hides missed defaults | Metric choice and threshold discussion |
| Bureau score often missing | Imputation hides a system cause | Cause by segment before handling |
| Feature recorded after decision | Leakage and false offline scores | Point in time join rule |
| Table scans are large | Exploration cost surprises | Filters, columns and partitions |

Exploration ends when each finding has a recorded decision. Grain, label definition, missingness cause and join timing all belong in the training table contract. Modelling starts from that contract, not from a raw table dump.

:::warning Common pitfalls
- Joining tables at different grains and training on duplicated rows without noticing.
- Reporting accuracy on a rare label problem where the majority class dominates.
- Imputing missing values before asking why they are missing.
- Joining current snapshot values that were recorded after the prediction moment.
- Running full table profiles with no filter or column discipline and paying for it.
:::

:::exam-lens Exam focus
- Name the grain before joining tables for training.
- Read label distribution and missingness by segment and time.
- Apply point in time joins to prevent leakage.
- Use filtered, column limited queries to control cost.
- Record exploration decisions in a training table contract.
:::

## Summary

- Exploration starts with grain, schema and completeness.
- Label rates decide which metrics are meaningful.
- Missingness has causes that change the fix.
- Point in time joins prevent future leakage.
- Cost discipline applies to exploration queries.

### Case evidence and decision

The exploration query returns 4.8 million application rows, but the expected monthly intake is 1.6 million. A joined bureau table contains multiple snapshots per application. The analyst suspects duplicate source ingestion. That is possible, but the join key and grain provide a more immediate explanation: joining one application to three bureau snapshots multiplies rows. A separate count of distinct application IDs before and after the join confirms the multiplication. The team should select the snapshot available at or before application time, then assert one row per application in the training table. Another concern is whether the apparent default rate changed after the join. Compare label counts at the base application grain and after the corrected join. Partition filters constrain the scan, while selecting only required columns keeps the investigation affordable. A count alone cannot identify the cause; grain, key cardinality, and timestamp semantics together resolve it. Save the query and row-count checkpoints so future source changes surface as explicit contract failures.

:::predict A join triples row count while distinct application IDs remain unchanged, and the bureau table has three snapshots per application. What is the diagnosis and fix?
The join multiplies the application grain. Select the latest snapshot available at application time and assert one output row per application.
:::

```oca-lab
{
  "id": "pmle-21-grain-audit",
  "title": "Application table grain audit",
  "type": "branch",
  "start": "triage",
  "nodes": {
    "triage": {
      "id": "rows",
      "prompt": "A joined training table has three times the expected row count. The bureau source has three timestamped snapshots per application. What should the analyst verify?",
      "choices": [
        {
          "label": "Compare distinct application IDs and inspect join cardinality by application.",
          "verdict": "best",
          "outcome": "The row multiplication is isolated to the one-to-many bureau join.",
          "explain": "The matching row count pattern points to join grain. Distinct-key and cardinality checks distinguish it from duplicated ingestion.",
          "next": "followup"
        },
        {
          "label": "Delete all repeated application IDs from the final table.",
          "verdict": "avoid",
          "outcome": "Valid snapshot history would be discarded without a point-in-time rule.",
          "explain": "Blind deduplication can select an unavailable future snapshot. Establish the eligible timestamp first."
        }
      ]
    },
    "followup": {
      "id": "snapshot",
      "prompt": "The prediction moment is application submission, and bureau snapshots arrive later as well as earlier. Which table rule is suitable?",
      "choices": [
        {
          "label": "Select the newest snapshot in the table for every application.",
          "verdict": "avoid",
          "outcome": "Later bureau information can leak into historical examples.",
          "explain": "Newest overall may be after submission. That makes offline training use information unavailable when the prediction was made."
        },
        {
          "label": "Select the latest bureau snapshot at or before submission and assert one row per application.",
          "verdict": "best",
          "outcome": "The join preserves application grain and point-in-time availability.",
          "explain": "This rule respects both the one-row training grain and what the service could know at scoring time."
        }
      ]
    }
  }
}
```
