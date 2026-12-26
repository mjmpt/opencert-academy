---
id: pmle-l-5.2b
exam: gcp-pmle
exam_version: "Professional Machine Learning Engineer exam guide with Gemini Enterprise Agent Platform"
objective_ids: [pmle-5.2]
lang: en
title: "Retraining data freshness: windows, labels and backfills"
summary: "Labels must mature before rows enter training. Backfills respect feature availability dates. Serving parity checks catch migration recoding. Validation gates protect training inputs. Freshness SLAs belong to data owners."
origin: ai-draft
sources:
  - url: https://docs.cloud.google.com/bigquery/docs/partitioned-tables
    title: "Introduction to partitioned tables (BigQuery)"
    checked: 2026-12-10
    expect: ["Introduction to partitioned tables"]
  - url: https://docs.cloud.google.com/bigquery/docs/introduction
    title: "BigQuery overview (Google Cloud)"
    checked: 2026-12-10
    expect: ["BigQuery overview"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/machine-learning/datasets/overview
    title: "Overview of creating managed datasets on Gemini platform (Google Cloud)"
    checked: 2026-12-10
    expect: ["Overview of creating managed datasets"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A churn retrain finishes overnight and the offline metrics look excellent. A week later live quality collapses because the training window used a support ticket feature that only became available after a system migration, and labels for the newest cohort had not matured. The ML lead orders a freshness review: training windows aligned to label maturity, backfills that respect feature availability dates, and validation that new data paths match serving paths.
:::

## What you need to know

### Windows aligned to label maturity

Retraining windows must respect when labels become known. A churn label defined over the 30 days after prediction means the most recent month of features has no mature labels yet and belongs in evaluation design, not naive training. Training on immature labels teaches the model that recent customers rarely churn, a pattern the serving population will punish. Define the training window as features up to a cutoff whose labels have fully matured, then evaluate on the next mature period. The calendar schedule from the trigger lesson must respect that lag, with the lag recorded beside the cadence.

Window length trades freshness against stability. Short windows chase recent patterns and amplify noise. Long windows dilute regime changes. Measured decay from the monitoring lessons sets the length, reviewed when business conditions shift. Record window start, cutoff and label maturity date in the run record. A candidate trained on a different window than the gate assumes has broken comparability before evaluation begins.

### Backfills and feature availability dates

Backfills rebuild historical features after a pipeline fix or a new source arrives. The danger is rewriting history with information that would not have existed at prediction time. A support ticket feature migrated this month cannot be backfilled into last year rows as if tickets were recorded then. Each feature needs an availability date: the earliest prediction moment it can honestly serve. Backfill jobs respect that date per row, joining sources with point in time rules exactly as serving will.

Backfilled training data also needs a serving parity check. Sample backfilled rows and compare feature values against what serving would have produced at that moment, using logs or archived snapshots where available. Differences reveal migration artefacts such as recoded categories and unit changes. Fix the mapping or exclude the affected period. Retraining on silently recoded history teaches the model a language production no longer speaks.

### Validating freshness before training starts

Pipeline data validation gates run before training: schema checks, row count versus expectation, feature null rates against baselines, label maturity confirmations and distribution comparisons against the previous window. Failures stop the run with the report attached for the data owner. Freshness validation is cheaper than model debugging because data faults announce themselves in validation metrics, while model faults hide behind plausible training curves.

Freshness SLAs belong to data owners with the same seriousness as endpoint SLAs. A feature table that lands six hours late every day changes the effective training cutoff and the serving staleness profile. Record landing times per source in the run record and alert on breaches before they reach training. The exam frames retraining failures predominantly as data freshness and leakage failures, because pipelines faithfully automate whatever data contract they are fed.

## How it works in practice

The validation query checks label maturity and feature completeness for the proposed training window before the pipeline trains. It runs as a pipeline gate input, not as notebook folklore.

```sql
SELECT
  COUNT(*) AS training_rows,
  AVG(CAST(label_matured AS INT64)) AS mature_share,
  AVG(CASE WHEN support_tickets_90d IS NULL
           THEN 1 ELSE 0 END) AS tickets_missing_rate
FROM `shop_ml.retrain_window_2026_10`
WHERE prediction_date >= DATE '2026-04-01'
  AND prediction_date <  DATE '2026-10-01';
```

Read the three numbers as gate inputs. A mature share below the policy threshold means the window end must move back until labels complete. A tickets missing rate far from the serving baseline signals the migration gap, and training should wait for a mapping fix or exclude the feature for the affected period. Attach the query and output to the pipeline run record so the decision to train, shrink the window or block is auditable. Only a passing validation report allows the training stage to consume the window.

Backfill parity testing deserves a concrete protocol because migrated features fail silently. After a source migration, the team samples historical entities with archived snapshots or reconstructed logs, computes the feature under old and new definitions, and diffs values by segment and period. Recoded categories appear as label permutations, unit changes appear as scale shifts and missing history appears as null growth concentrated before the migration date. Each pattern receives a ruling: fix the mapping with a tested translation, clamp the feature to its availability date, or exclude the affected period from training with the window recorded. Serving parity checks repeat the comparison on live scoring paths, verifying that online values match batch definitions for the same entities and moments. Validation gates then monitor null rates and distribution distance against serving baselines continuously, so a future migration announces itself through gates rather than through quality decay. Retraining windows state their feature availability assumptions in the run record, letting reviewers judge comparability at a glance. Freshness discipline of this kind converts migrations from model incidents into routine data changes with evidence attached at every step.

Availability dates need owners per feature because migrations arrive unannounced. The data contract lists each feature, its source system, the earliest honest prediction moment and the owner accountable for changes. Schema registry style reviews at migration time compare new and old definitions for recoded values, unit shifts and null pattern changes before backfills run. Features failing parity checks stay excluded from training windows until mappings prove themselves on live shadow scoring. This ownership list turns freshness from a modelling worry into a governed data property, reviewed whenever a source team plans a platform change that touches training inputs.

### Comparison

| Freshness check | Healthy signal | Action on failure |
| --- | --- | --- |
| Label maturity share | All training rows fully matured | Move window cutoff back |
| Feature null rate | Near serving baseline | Investigate source before training |
| Backfill availability | Features exist at prediction moments | Clamp backfill to availability dates |
| Source landing times | Within freshness SLA | Alert data owner, delay run |
| Distribution versus prior window | Movement explained by business events | Investigate or accept with record |

Freshness validation converts retraining surprises into gate decisions. Maturity, availability dates and landing times are checkable properties of the training window, and checking them before training costs a query while skipping them costs a production incident.

:::predict The 2026-10-05 training window has 97% of expected rows, but a delayed label feed has only 62% of its records and the missing records are mostly recent high-value cases. Should the pipeline treat the window as complete because its total row count is near target?
No. Total volume hides a material gap in a decision-relevant stratum. Apply the label maturity rule and either wait for the late records or use an explicitly approved cutoff that excludes the immature period. Preserve the availability date so backfills do not leak future labels into historical training.

A practical cutoff decision uses availability time rather than the date a row claims to describe. In a chargeback pipeline, a transaction can belong to Monday while its verified outcome arrives on Thursday. Joining Thursday’s outcome into a Tuesday training snapshot creates look-ahead leakage, even when the event date is Monday. Record both event time and the time the label became available, then build each historical window using only values available at that cutoff. A late batch may explain an apparent shortage, while a failed extraction may produce the same count pattern. Compare source manifests and freshness records to resolve those alternatives. If the feed is merely late, wait within the defined maturity window. If records are missing beyond it, stop training and page the feed owner. The row count alone cannot distinguish those cases or establish trustworthy labels.
:::

:::warning Common pitfalls
- Training on immature labels that teach recent cohorts never churn.
- Backfilling features into periods before they existed.
- Recoded categories in migrated history served differently live.
- No validation gate between data build and training stages.
- Window changes with no comparability record for the gate.
:::

:::exam-lens Exam focus
- Align training windows to label maturity dates.
- Respect per feature availability dates in backfills.
- Validate schema, completeness and distributions pre training.
- Record source landing times and freshness SLAs.
- Block training on failed freshness validation.
:::

## Summary

- Labels must mature before rows enter training.
- Backfills respect feature availability dates.
- Serving parity checks catch migration recoding.
- Validation gates protect training inputs.
- Freshness SLAs belong to data owners.
