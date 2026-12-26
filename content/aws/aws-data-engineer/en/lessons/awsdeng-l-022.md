---
id: awsdeng-l-022
exam: aws-data-engineer
exam_version: DEA-C01 Exam Guide, revision history through version 1.2 (2026-11-26)
objective_ids:
- awsdeng-ops-4
lang: en
title: Turn data quality expectations into controlled checks
summary: Define quality rules at the catalog or ETL stage, evaluate them, and route failed results for investigation.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/glue/latest/dg/glue-data-quality.html
  title: AWS Glue Data Quality
  checked: '2026-12-13'
  expect:
  - Data Quality Definition Language (DQDL)
  - The percentage of data quality rules that pass (result in true)
- url: https://docs.aws.amazon.com/glue/latest/dg/data-quality-getting-started.html
  title: Getting started with AWS Glue Data Quality for the Data Catalog
  checked: '2026-12-13'
  expect:
  - calculates a data quality score
  - Publish metrics to Amazon CloudWatch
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
A health services analytics team receives daily appointment extracts from several clinics. A new source begins sending blank clinic identifiers and duplicate appointment keys, but the extract still lands in the data lake. The data steward needs checks that detect the defects before analysts use the table, and the platform engineer needs a failure path that preserves the source for correction.
:::

## What you need to know

### Quality is a contract about use

Data quality is not a single universal score. It describes whether a dataset is fit for a particular purpose. A billing report may require every appointment to have a clinic identifier, while an exploratory trend analysis may tolerate missing optional notes. Ask the consumer and data owner to define measurable expectations: required fields, valid ranges, uniqueness keys, accepted value sets, referential relationships, and freshness windows.

AWS Glue Data Quality expresses checks with Data Quality Definition Language (DQDL). A rule tests a characteristic and returns a Boolean outcome. A ruleset groups rules for evaluation. An analyzer gathers statistics that can support detection of anomalies over time. A data quality score is the percentage of rules that pass. That score is a useful summary, but it does not mean that the same percentage of rows is correct. A single failed critical key rule can matter more than several passed descriptive checks.

Generated recommendations can help discover candidate rules from a cataloged table. Treat them as hypotheses, not as approved business requirements. For example, a recommendation that a column is usually non-null reflects observed data, not necessarily a contract. Review the rule with the owner, add explicit thresholds where appropriate, and version the accepted ruleset alongside the pipeline change process.

### Choose where evaluation belongs

Catalog evaluation is suited to tables already registered in the AWS Glue Data Catalog and recurring governance checks. Rules can be run on demand or scheduled, and catalog-level evaluation configurations can cover tables in scope. This is useful when a steward monitors data after it has landed or wants checks across tables that are added later.

ETL evaluation places proactive checks inside a Glue transformation. It can identify or filter poor records before loading the target dataset and can return records that failed supported checks. This is useful when downstream consumers must not see invalid rows. The ETL route supports sources available to Glue jobs, while catalog evaluation has its supported-source boundaries. Both entry points support DQDL rules and integrate with CloudWatch and EventBridge, but features differ. For example, recommendations are supported for Data Catalog evaluation, while ETL jobs support identifying failed records.

| Need | Catalog evaluation | ETL job evaluation |
| --- | --- | --- |
| Check an already cataloged table on a schedule | Suitable | Possible when incorporated into a job |
| Reject or separate bad rows before writing output | Not the primary catalog workflow | Suitable when the ETL design handles failed records |
| Generate candidate rules from table data | Supported | Not supported as a job feature |
| Reuse checks in a transformation pipeline | Possible through catalog rules | Rules can run as part of ETL |

### Decide what happens when a rule fails

A quality check has an operational consequence. A failed rule may stop a pipeline, quarantine affected rows, publish an alert, or allow processing with a recorded exception. Choose the consequence based on impact and recovery cost. A missing required identifier might block a publish, while a modest shift in an optional field distribution might create an alert for review.

Do not silently discard bad records. Keep enough lineage to connect a rejected row to its source object, partition, and evaluation run. Restrict access to quarantine data because it can contain personal or sensitive values. Define retention and remediation ownership. If the check fails because the source contract changed, the owner should update the contract and the consumers should approve the change, rather than weakening a rule just to restore a green score.

Evaluation output can be made observable. Catalog task runs can publish pass and fail metrics to CloudWatch, and key metrics are also published to EventBridge for alert configuration. Results can be written to S3 when the role has permission. Assign the execution role only the access needed to read the table and write results. Ensure the role can access the underlying storage and encryption keys required by the table; a ruleset can be correct while its evaluation fails for lack of access.

## How it works in practice

The clinic team defines two business checks for the appointment table: each record has a nonblank `clinic_id`, and the `appointment_id` is unique for the daily extract. The table is cataloged, so the steward creates a ruleset for catalog evaluation. The simplified DQDL shape is:

```text
Rules = [
  IsComplete "clinic_id",
  IsUnique "appointment_id"
]
```

The steward reviews the definitions with the source owner and tests them against a representative partition. A recommendation run may suggest additional rules, but those suggestions are reviewed before adoption. The data quality task is scheduled to evaluate each arriving table after its partition is available. The configured Glue IAM role can read the cataloged table and source data, publish metrics, and write evaluation results to the designated S3 prefix.

Suppose the run reports that `IsComplete "clinic_id"` failed and `IsUnique "appointment_id"` passed. The score is one of two rules passed. The steward does not interpret that as half the rows being wrong. They inspect the rule-level result and identify which records failed. The pipeline marks the partition as not approved for the analyst-facing view, emits an alert through the chosen event path, and keeps the original object and result record for investigation. The clinic corrects its export and resends the affected partition. The team reruns evaluation, verifies both checks, then publishes the partition.

For a transformation that must separate invalid records before writing, add data quality evaluation in the Glue ETL workflow. Route failed records to a restricted quarantine location and valid records to the curated target. Add a reconciliation step that records input count, accepted count, rejected count, and the evaluation run identifier. The counts should reconcile according to the transformation’s documented filtering rules. They help operators distinguish a genuine quality issue from an accidental loss in code.

:::predict A clinic's daily file meets its row-count threshold. Every appointment time is blank. Which check should prevent the file from reaching the scheduling report?
Check completeness of the required time field for appointments that must have a scheduled time. Record failures by clinic and date. Validate any documented exceptions separately.
:::

```oca-lab
{
  "id": "awsdeng-022-review",
  "type": "branch",
  "title": "Define a quality gate",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Cancelled visits may omit times. Active visits may not. Which check follows the rule?",
      "choices": [
        {
          "label": "Fill every blank with midnight.",
          "verdict": "avoid",
          "outcome": "Invented appointments enter the report.",
          "explain": "A placeholder looks like a real time."
        },
        {
          "label": "Test time completeness on active visits and count cancellations separately.",
          "verdict": "best",
          "outcome": "The result identifies actionable defects.",
          "explain": "The requirement depends on visit status.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "One clinic fails the active-visit check. Other clinics pass. A complete daily report is required. What should happen?",
      "choices": [
        {
          "label": "Publish the passing clinics as a complete day.",
          "verdict": "avoid",
          "outcome": "The reported total excludes one clinic.",
          "explain": "The report promises full daily coverage."
        },
        {
          "label": "Hold the complete report and request a corrected clinic extract.",
          "verdict": "best",
          "outcome": "The release waits for all required inputs.",
          "explain": "Passing clinics cannot supply the missing appointments."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Treating recommendations as policy.** Confirm every suggested constraint with the data owner and consumer.
- **Reading the score as a row accuracy percentage.** Inspect the individual rules and their impact.
- **Putting all checks after publication.** Run critical checks before consumers can read an unapproved partition.
- **Dropping failed records without lineage.** Keep source references, rule outcomes, and a controlled remediation path.
- **Using catalog evaluation when row-level rejection is required.** Select ETL evaluation when the pipeline must identify or route bad records.
- **Assuming evaluation permissions are automatic.** Verify table, S3, CloudWatch, and encryption access for the supplied IAM role.
:::

:::exam-lens Exam focus
- Translate business expectations into explicit DQDL checks.
- Select catalog or ETL evaluation based on when and how failed data must be handled.
- Interpret a quality score as a rule pass ratio and inspect individual outcomes.
- Design alerts, result storage, and quarantine actions with least-privilege access.
- Treat discovered recommendations as candidates that require owner validation.
:::

## Summary

- Quality rules encode purpose-specific contracts for data.
- AWS Glue Data Quality supports catalog and ETL evaluation, with different capabilities.
- Recommendations help start discovery but do not replace business approval.
- A score summarizes rule outcomes, not the percentage of correct rows.
- Preserve lineage and define a response for every important failure.
