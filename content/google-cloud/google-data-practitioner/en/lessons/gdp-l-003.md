---
id: gdp-l-003
exam: google-data-practitioner
exam_version: Associate Data Practitioner Certification Exam Guide v1.0
objective_ids:
- gdp-1.1
lang: en
title: Measure data quality and clean without losing meaning
summary: Define measurable quality rules and clean records without erasing business meaning.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/bigquery/docs/data-quality-scan
  title: Scan for data quality issues (Google Cloud)
  checked: '2026-12-13'
  expect:
  - SQL expression that evaluates to a boolean
  - 'Create a data quality scan'
- url: https://docs.cloud.google.com/bigquery/docs/data-prep-introduction
  title: BigQuery data preparation overview (Google Cloud)
  checked: '2026-12-13'
  expect:
  - Cleans and transforms data using a SQL expression
  - 'Deduplicate'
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
A subscription company discovers that a monthly retention report has duplicate customers, blank regions, mixed date formats, and negative durations. The analyst must separate measurable defects from business decisions and publish only a traceable result.
:::

## What you need to know

### Turn vague quality concerns into checks
Data quality has several dimensions. Completeness measures whether required values are populated. Validity checks whether values conform to a rule such as a permitted range or format. Uniqueness checks whether a defined key occurs once. Consistency compares related values or records. Timeliness checks whether data arrives within its expected window. Accuracy requires comparison with a trusted source or business process. These dimensions overlap, but naming the dimension helps choose a test.

A rule is meaningful only when its scope and owner are clear. “Region must be present” may be suitable for a sales report, but a legacy transaction may legitimately lack a region. “Duration cannot be negative” may be valid for elapsed time, while a signed adjustment in another system can be negative by design. Ask the domain owner to define acceptable exceptions before treating a profile observation as a defect.

### Profile, validate, and repair
Profiling summarizes distributions, null counts, uniqueness, ranges, and patterns. It helps identify candidate rules, but it does not make policy decisions. A high null count may be expected in an optional field. A low null count can still represent a severe issue if the affected rows are high-value accounts. Combine statistical summaries with representative row inspection and knowledge of how the source system creates records.

Cleaning applies an explicit operation: trimming whitespace, normalizing a controlled code, casting a value, parsing a date, filtering an invalid record, or choosing a canonical duplicate. Preserve the pre-clean value when auditability or correction is important. Record how many rows changed, failed, or were excluded. Avoid transformations that invent facts, especially replacing unknown values with defaults that have real meaning.

For duplicates, first define what makes two records represent the same entity or event. Then decide which record to keep using a reliable ordering field, such as a source update timestamp, and define tie behavior. Exact row equality is not the same as duplicate business identity. A customer can have many valid events, while two nearly identical rows may reflect a correction rather than accidental duplication.

BigQuery data preparation supports SQL expressions, filtering, deduplication, validation, joins, and destinations. Validation can direct failing rows to an error table. BigQuery data quality scans support built-in rules and custom SQL checks, scheduled or on-demand runs, and exported results. These tools help operationalize checks, but they do not supply a correct business definition automatically. Assign an owner to each rule and review failures over time.

### Interpret results carefully
A scan answers questions about records and rules in its scope. A sampled scan is an estimate based on sampled records; rare failures can be missed. Incremental scans focus on a new portion of the data and require a suitable timestamp column that identifies arriving records. An entire-data scan is more comprehensive for a snapshot but may consume more resources. Choose scope based on data size, failure frequency, risk, and the purpose of the control.

Quality metrics need a denominator. “99% valid” is ambiguous unless you know which rows were evaluated, which rows were excluded, and what passing means. Track total input, accepted output, rejected rows, and excluded rows separately. A rising pass rate could mean data improved, or it could mean a filter removed difficult rows before the scan. Preserve run identifiers and rule versions so reviewers can compare like with like.

The result of a cleaning operation should be reproducible. Store transformation logic in a query or managed preparation, record the source snapshot or interval, and keep rejection reasons. If a business rule changes, version the change and explain whether earlier periods will be recomputed. Corrections can alter reported trends, so downstream consumers need a stable publication process and notice when historical results change.

### Comparison

| Method | What it tells you | Main limit |
|---|---|---|
| Profile summary | Distribution, null patterns, possible anomalies | An anomaly may be valid business behavior |
| SQL validation rule | Whether rows satisfy a defined condition | Correctness depends on the rule and its scope |
| Sampled scan | Signal about a large dataset at lower scan volume | Rare issues can be missed |
| Full scan | Rule outcomes over the selected table scope | More work may be needed for large tables |
| Manual row review | Context for ambiguous cases | Does not scale as the sole control |

## How it works in practice

The subscription company has retention_events_raw with customer_id, region, event_date, duration_days, updated_at, and source_file. The initial assessment measures nulls, parsing failures, negative durations, and duplicate candidate keys. The business team confirms that customer_id and event date are required, region can be missing for older imports, and duration must be nonnegative. It also confirms that the same customer can have multiple events, so customer alone is not a unique key.

The analyst first creates a cleaned staging result. This example normalizes values and makes invalid conversions visible as nulls. It deliberately does not choose a deduplication rule because the business identity and tie behavior must be confirmed first.

```sql
CREATE OR REPLACE TABLE `analytics.retention_stage` AS
SELECT
  NULLIF(TRIM(customer_id), '') AS customer_id,
  UPPER(NULLIF(TRIM(region), '')) AS region,
  SAFE.PARSE_DATE('%Y-%m-%d', event_date) AS event_date,
  SAFE_CAST(duration_days AS INT64) AS duration_days,
  updated_at,
  source_file
FROM `landing.retention_events_raw`;
```

Next, write a reject table or query for records that violate required fields, date parsing, or duration rules. Keep the original raw fields and a reason code so the source owner can fix the upstream export. A SAFE_CAST returning null is a detectable parse outcome, not a successful cleanup by itself. Compare accepted and rejected counts with the input count. If the total does not reconcile, investigate the query before publication.

For deduplication, suppose the owner confirms the business key is customer_id plus event_date, and the latest updated_at wins. A window function can implement that rule, provided timestamp ties are handled explicitly. If a tie is possible, add a stable source sequence or quarantine tied candidates. Do not choose an arbitrary row based on physical storage order. The chosen rule should be documented alongside the dataset because a future analyst may otherwise treat a correction as an extra event.

A data quality scan can then check completeness of required columns, accepted value ranges, and a custom SQL condition. Schedule the scan at a cadence matching the feed and publish or export results if consumers need them. Review the failed rows, not just the aggregate score. If the table is partitioned by arrival date, an incremental scan can focus on the latest increment when an appropriate DATE or TIMESTAMP column exists. Use periodic broader checks when historical changes or backfills are possible.

Finally, publish only after validation and reconciliation. Record the input interval, source files, transformation version, scan job, accepted and rejected counts, and publication timestamp. If a defect appears after publication, mark the affected interval, repair the transformation or source, rerun checks, and communicate which downstream reports changed. This creates a correction trail and prevents an apparently clean table from hiding unresolved source problems.

## Separate a true defect from a population change

A customer support manager reports that the weekly customer table contains more missing postal codes after a new import. The data owner supplies a previous week and the current week, along with the import timestamp and a change note saying that a new partner region was added. The analyst must decide whether the pipeline regressed, the new region has a different collection practice, or a profiling query changed its population. These are competing explanations and need separate checks.

Start by fixing the comparison boundary. Use the same source table version, date range, inclusion rules, and null definition in both weeks. Count total records, distinct customer keys, null postal codes, blank strings, whitespace-only values, and invalid formats separately. A field can look populated while containing only spaces. Conversely, an optional address field may legitimately be absent for customers who do not receive physical mail. Combining all these conditions into a single “bad row” count hides useful distinctions.

In the ticket, the old report had 8,000 records and 400 missing postal codes. The new report has 10,000 records and 1,000 missing values. The raw missing count increased, but the rate rose from 5 percent to 10 percent. A region breakdown shows 2,000 new-region records, 600 with no postal code, while the original regions remain at 5 percent. This points to a source population difference, not broad deterioration in the existing feeds. The analyst still confirms whether postal code is required for the new region before accepting that explanation.

A competing possibility is that the import parser turned valid codes into nulls. Inspect a small sample at the source and landing stages, including values with leading zeroes. If the source value is `02139` and the landing field is numeric, conversion could yield `2139`; a later format check might reject it. Preserve postal codes as strings when their semantic role is an identifier. Check the schema and transformation history rather than repairing the final table by guesswork. A small, redacted sample can reveal the type conversion without exposing customer details.

Define checks that match business meaning. A required field check should report both the number and percentage of missing values and identify the applicable population. A uniqueness check should use the actual key definition, not an assumed combination. A format check should distinguish an unsupported but plausible regional format from an obviously malformed value. Record thresholds with an owner and rationale. A threshold without a population, such as “alert at 500 missing,” can fire simply because the business grew.

When a check fails, route the record to a controlled review path and retain its reason. Do not silently fill missing values with a common placeholder, because that can make downstream joins and reports look complete while introducing false matches. If the business owner approves a default for a specific use, mark it as derived and preserve the original missing state. Re-run validation after the correction and compare rejected, accepted, and total counts. A corrected count alone does not demonstrate that the rule is appropriate.

The resolution note should state the measured change, the population explanation, the parser check, the business owner’s decision, and the follow-up monitor. If the new region’s missing rate is expected, create a region-aware baseline rather than suppressing all alerts. If it is unexpected, return a concrete set of examples to the partner. This makes the data quality process a feedback loop between source, pipeline, and reporting users.

:::predict The missing postal-code rate doubled overall, but the increase is isolated to 2,000 newly added regional records; original regions remain at 5 percent. What evidence should determine whether this is a defect?
Confirm with the data owner whether postal codes are required for the new region, then inspect source and landing samples for type conversion or parsing loss. Treat the regional population as the leading explanation, but do not waive the check until the field’s regional requirement and parser behavior are verified.
:::

:::warning Common pitfalls
- **Treating every outlier as an error.** Ask whether the value violates a defined business rule before removing it.
- **Using customer ID alone as a duplicate key.** Model the grain of the table, such as customer event or customer snapshot.
- **Dropping rows with parse failures.** Preserve them with source context and a reason code.
- **Replacing null with zero or “unknown” without agreement.** A substitute can alter totals and category meaning.
- **Trusting a sampled scan to detect every rare issue.** Use full scans or targeted checks where risk requires them.
- **Reporting a quality percentage without scope.** State the evaluated population, rule version, and excluded rows.
:::

:::exam-lens Exam focus
- Match completeness, validity, consistency, uniqueness, and timeliness concerns to checks.
- Select cleaning actions that preserve distinctions between missing, invalid, and real values.
- Recognize BigQuery data preparation and data quality scans as tools for transformations and repeatable validation.
- Choose sampled, incremental, or full-scope validation based on the risk and data pattern.
:::

## Summary

- Convert broad quality concerns into owned, testable business rules.
- Profile to find candidates, then confirm meaning with domain owners.
- Preserve invalid records and reasons when source correction or audit matters.
- Define the table grain and a deterministic winner before deduplicating.
- Interpret scan scope, sampling, and denominators before comparing scores.
- Publish validated data with enough lineage to reproduce and explain corrections.
