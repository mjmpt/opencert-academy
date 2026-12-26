---
id: dbde-l-016
exam: databricks-data-engineer-associate
exam_version: Exam published 2026-05-04, guide updated 2026-08-06
objective_ids:
- dbde-xform-7
lang: en
title: Validate Silver and Gold data with explicit quality rules
summary: Choose validation rules and enforcement actions for a revenue pipeline, then
  monitor the resulting quality metrics.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/ldp/expectations
  title: Manage data quality with pipeline expectations
  checked: '2026-12-13'
  expect:
  - Retaining invalid records is the default behavior
  - Query data quality or expectations metrics
- url: https://docs.databricks.com/aws/en/ldp/best-practices
  title: Best practices for Lakeflow pipelines
  checked: '2026-12-13'
  expect:
  - expectations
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
A regional retailer publishes daily sales totals from a Lakeflow pipeline. An upstream point-of-sale change has started sending negative quantities and missing transaction identifiers into Silver. Finance needs trustworthy Gold totals, while support staff need enough rejected-row evidence to resolve source defects without losing the entire daily load.
:::

## What you need to know

### A quality rule is an executable condition

Data quality checks should express a property that can be evaluated for each record or dataset. A row-level rule might require a transaction identifier, a nonnegative quantity, or a supported currency code. The condition must be precise enough that two operators would classify the same input consistently. A comment saying that a column is expected to be populated does not enforce that expectation.

In Lakeflow Declarative Pipelines, expectations attach named Boolean SQL expressions to datasets. The expression evaluates against each row. Expectations can retain invalid rows while recording metrics, discard invalid rows, or stop processing when a condition is violated. The action is part of the rule’s operational meaning. A constraint and its response should be reviewed together.

Silver commonly holds standardized, cleaned records. Gold commonly contains business-ready aggregates or dimensions. A Silver validation can prevent malformed transaction rows from contaminating later calculations. A Gold validation can assert properties of the published result, such as a non-null business key or a nonnegative daily total. Do not rely on a Gold check to explain source-level defects that should have been caught earlier.

### Choose the response by consequence

The default `expect` behavior retains records that fail its condition and emits metrics. This suits early rollout or conditions where retaining the row is safer than silently losing it, provided a downstream consumer can tolerate the invalid record. `expect_or_drop` removes failed rows from the target dataset and tracks the failures. Use dropping only when the record is known to be unusable and the organization has a way to account for, investigate, or recover it.

`expect_or_fail` stops the affected flow when a record violates the expectation. This is appropriate for a condition whose breach makes the dataset unsafe to publish, such as a broken key needed to identify financial transactions. A failure is an operational interruption, so reserve it for a defined quality boundary and make sure owners receive the alert. Expectations do not repair malformed input or make downstream logic idempotent.

The choice is not simply “strict is better.” A high-volume feed can contain a small, explainable number of late or malformed records. Dropping them without visibility can conceal a deteriorating source. Conversely, retaining impossible values in a Gold table can mislead reports. Align response to business impact and document the expected owner action.

### Metrics turn checks into operations

Expectations emit metrics to the pipeline event log regardless of the selected policy. Operators can inspect expectation metrics in the pipeline UI or query the event log. Metrics can show counts and rates of passing or failing rows, helping distinguish a one-off bad record from a sudden source-wide regression. A rule that exists in code but is never monitored may detect an issue without anyone acting on it.

Track the metric over time and compare it with a useful baseline. A percentage alone can hide a small but important population, so pair a rate with a count when the interface or query supports it. For example, 0.1 percent of one million rows is one thousand rejected transactions. Alert thresholds should reflect the dataset’s volume and the cost of the defect, rather than an arbitrary universal percentage.

## How it works in practice

Consider a streaming Silver table receiving sales records. The pipeline should retain records with invalid quantities during a monitored onboarding period, then decide whether the finance publication must stop on the same condition. The following Python-style Lakeflow Declarative Pipelines example names rules so their metrics are interpretable.

```python
from pyspark import pipelines as dp

@dp.table(name="sales_silver")
@dp.expect("transaction_id_present", "transaction_id IS NOT NULL")
@dp.expect_or_drop("quantity_nonnegative", "quantity >= 0")
def sales_silver():
    return spark.readStream.table("sales_bronze")

@dp.table(name="daily_sales_gold")
@dp.expect_or_fail("daily_total_nonnegative", "gross_amount >= 0")
def daily_sales_gold():
    return (
        spark.read.table("sales_silver")
        .groupBy("business_date", "store_id")
        .sum("gross_amount")
        .withColumnRenamed("sum(gross_amount)", "gross_amount")
    )
```

The first expectation records missing identifiers while keeping those records. The second drops negative-quantity records before they appear in `sales_silver`. The Gold assertion fails its flow if a published aggregate is negative. In real code, confirm the column types and expression semantics in the pipeline’s schema. The example is a pattern, not a complete pipeline definition.

During rollout, the data engineer inspects the pipeline update and the expectation metrics. If the quantity rule drops rows, the analyst also verifies that failures are visible in the event log and routed to the team responsible for source correction. The team should compare rejected counts with the bronze input count and look at representative records through an approved debugging path. Do not expose sensitive raw data in a broad dashboard just to make the check convenient.

If the failed count rises after a source deployment, pause the Gold publication when the aggregate is no longer trustworthy. Fix the transformation or coordinate a source rollback, then rerun the pipeline according to the recovery plan. Do not weaken the predicate merely to make the run green. First establish whether the business definition changed or the producer broke its contract.

| Policy | Invalid row behavior | Appropriate use | Operational concern |
|---|---|---|---|
| `expect` | Retained and counted | Observe violations while preserving input | Downstream readers must handle invalid rows |
| `expect_or_drop` | Excluded from target and counted | Discard records that cannot be used | Investigate and account for dropped records |
| `expect_or_fail` | Flow fails on violation | Protect a critical publication boundary | Assign an owner and recovery procedure |

:::predict The Gold total matches Silver overall, yet one store's sales doubled and another disappeared. Which validation is missing?
Compare store and business-date keys, row counts and amounts at the reporting grain. Equal grand totals can conceal offsetting errors.
:::

```oca-lab
{
  "id": "dbde-016-review",
  "type": "branch",
  "title": "Find a reporting imbalance",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "The amount matches company-wide. A required store key is absent. What should the publisher do?",
      "choices": [
        {
          "label": "Hold publication and trace the store mapping.",
          "verdict": "best",
          "outcome": "The missing store is investigated before release.",
          "explain": "The contract requires results for each store.",
          "next": "second"
        },
        {
          "label": "Approve the report because the company total agrees.",
          "verdict": "avoid",
          "outcome": "A store still has no report.",
          "explain": "The top-level sum cannot validate membership."
        }
      ]
    },
    "second": {
      "prompt": "The mapping was corrected. Which test should be repeated?",
      "choices": [
        {
          "label": "Check only the final file size.",
          "verdict": "avoid",
          "outcome": "The store assignment is still unverified.",
          "explain": "Similar files can contain different business keys."
        },
        {
          "label": "Compare each store's sales and key coverage with Silver.",
          "verdict": "best",
          "outcome": "The test can detect offsetting differences.",
          "explain": "The original defect moved sales between stores."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Treating a descriptive comment as a quality check. Encode a Boolean expression that the pipeline evaluates.
- Using `expect` while assuming invalid rows disappear. The default retains them, so select a dropping policy when exclusion is required.
- Dropping records without reviewing metrics. Monitor counts and investigate material changes in the failure rate.
- Applying `fail` to every imperfect field. A noisy low-impact field can stop useful processing; reserve failure for critical invariants.
- Validating only the Gold aggregate. Add checks at the earliest layer where the rule’s meaning is clear, then validate critical published outputs too.
- Treating a passing expectation as proof of overall correctness. Checks cover only the conditions encoded and the data that the pipeline processes.
:::

:::exam-lens Exam focus
- Match each expectation policy to the required treatment of invalid rows.
- Recognize that the default expectation retains invalid records and emits metrics.
- Select row-level conditions that express explicit data quality requirements.
- Use pipeline expectation metrics and event-log records to monitor violations.
- Distinguish validation from remediation: a rule detects or controls bad data, while an owner must address its cause.
:::

## Summary

- Write named, testable predicates for important Silver and Gold properties.
- Choose retain, drop, or fail based on impact and recovery needs.
- Expectation metrics are available even when records are retained.
- Monitor both failure counts and rates, with an accountable response owner.
- A green pipeline cannot prove rules that were never encoded.
