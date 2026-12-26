---
id: gdp-l-012
exam: google-data-practitioner
exam_version: Associate Data Practitioner Certification Exam Guide v1.0
objective_ids:
- gdp-2.2
lang: en
title: Make a safe, simple change to LookML
summary: Make a small LookML change through validation, review, and a controlled deployment.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/looker/docs/lookml-terms-and-concepts?hl=en
  title: LookML terms and concepts (Google Cloud)
  checked: '2026-12-13'
  expect:
  - A dimension is a groupable field
- url: https://docs.cloud.google.com/looker/docs/write-lookml-intro
  title: Write LookML (Google Cloud)
  checked: '2026-12-13'
  expect:
  - Validating LookML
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
A subscription company’s account managers need a monthly view of paid renewals. The existing Explore exposes customer, renewal date, and invoice amount, but the team has no approved measure for collected revenue. A modeler is asked to add a simple measure and clarify the date field label. The change must not alter joins or expose unrelated customer attributes, and it must be validated before the production model is updated.
:::

:::predict A LookML measure validates but its renewal total is 22 percent above the ledger. The Explore joins invoices to multiple payment attempts. What check distinguishes a modeling duplication from a valid business-rule difference?
Compare totals at invoice grain before and after the join, then inspect join cardinality. Multiple payment attempts can duplicate each invoice amount even when LookML validation passes.
:::

## What you need to know

### Project, model, view, and Explore
LookML is the modeling language used in Looker projects. A project commonly contains model files and view files. A model connects to a database and defines Explores and relationships among views. A view describes fields and how they relate to an underlying table or derived table. An Explore is a view users can query, and it is the starting point for building a query.

This structure helps separate the user’s query experience from the physical schema. A view can present understandable field names while referring to database columns. A model decides which Explores appear for a group of users. A join declared in the model describes how related views connect. For a beginner change, edit the narrowest relevant field declaration and avoid changing joins or model structure unless the objective requires it.

### Dimensions and measures
A dimension represents a value that can be grouped or used to filter query results. Examples include customer region, renewal month, and invoice amount as a row-level numeric value. Looker includes dimensions in the generated SQL grouping behavior. A measure represents an aggregate such as a count, sum, or average. For a revenue total, a measure of type `sum` over the amount field expresses aggregation explicitly.

A common error is to make a row-level amount a measure and then use it like a dimension, or to define a total as a dimension. Think first about the question: “Which values identify groups?” Those are dimensions. “What aggregate summarizes rows within each group?” That is a measure. Field types and SQL expressions must agree with the database schema and business rule.

A label changes the text users see, but does not change the underlying business definition. Renaming a field to “Paid revenue” does not make unpaid invoices disappear. The modeler must ensure that the measure’s SQL and filters implement the intended definition. If the source table stores invoice states, the change may need a filtered measure or another modeled expression. Do not invent a payment rule when the source field semantics are unknown.

### Safe scope for simple LookML edits
Use LookML syntax supported by the project’s version and existing patterns. View files hold field declarations; model files hold connection and Explore structure. The `${TABLE}` substitution references the current view’s table in SQL definitions. Field references can use LookML substitution syntax so definitions reuse modeled fields rather than duplicate raw column names.

A development workflow should keep the change reviewable. Confirm the target project, branch, view, and source table. Change one concept at a time. Validate LookML to catch syntax or reference problems, then run a small query in the relevant Explore and compare results to a known source calculation. A successful syntax validation does not establish that the business measure is correct. Keep production deployment behind the team’s normal review process.

The objective concerns simple LookML adjustments, not writing a full semantic model. Recognize which file type is involved, whether a field is a dimension or measure, and what validation can and cannot prove. Do not make a join change just to make a field appear. A mistaken relationship can multiply rows and inflate aggregates even when the new field itself is syntactically valid.

## How it works in practice

Suppose a view named `renewals` maps to a table with columns `renewal_id`, `renewal_month`, `invoice_amount`, and `payment_status`. If the source owner confirms that paid revenue is represented by rows with `payment_status = 'paid'`, a modeler can add a measure using an established project pattern. The exact SQL dialect and field names must match the configured connection and schema. The snippet illustrates the structure only; verify the actual table and expression in the project before use.

```lookml
view: renewals {
  dimension: renewal_month {
    type: string
    sql: ${TABLE}.renewal_month ;;
  }

  measure: paid_revenue {
    type: sum
    sql: ${TABLE}.invoice_amount ;;
    filters: [payment_status: "paid"]
  }
}
```

This example assumes the existing view exposes `payment_status` with a compatible type and that the project’s LookML supports the shown filter pattern. If those assumptions are false, do not paste the snippet unchanged. Reuse an existing project convention or consult the field and measure references. A separate payment-status dimension may need to be declared if it is absent. The intended filter must be tested with both paid and unpaid sample rows.

For the label-only request, update the field’s `label` parameter instead of changing its SQL. Then validate the project. Open the renewal Explore and select renewal month with paid revenue. Query a narrow known period. Compare the result to a direct, authorized source query or reconciliation report. If the total differs, inspect duplicate keys, null amounts, currency handling, and whether the business definition excludes refunds or reversals. These are data semantics, not problems a label can solve.

A safe sequence is:

1. Read the current view and model declarations. Identify the source table, existing fields, and Explore users will query.
2. Confirm field meaning and acceptable aggregation with the data owner.
3. Make the smallest field-level change in the development branch.
4. Run LookML validation and review warnings or unresolved references.
5. Query a small sample in the Explore. Check expected groupings and aggregate values.
6. Ask a reviewer to inspect the diff and the result, then deploy using the team’s established process.

| LookML element | Main purpose | Example question it answers |
| --- | --- | --- |
| Model | Connects to a database and defines Explores | Which query entry points should users see? |
| View | Defines fields linked to a table or derived table | Which columns and calculations describe renewals? |
| Explore | Gives users a queryable starting point | Where should account managers begin analysis? |
| Dimension | Groups or filters result rows | Which renewal month or region is being compared? |
| Measure | Aggregates values across rows | What is the paid revenue total? |

:::warning Common pitfalls
- **Putting an aggregate in a dimension.** Model a total or count as a measure with an appropriate type.
- **Changing a label and assuming the definition changed.** Review SQL, filters, and source meaning separately.
- **Editing the model when a view field is sufficient.** Make the smallest change in the correct file.
- **Assuming syntax validation proves business correctness.** Run a representative query and reconcile its result.
- **Adding fields without checking access.** Confirm the intended users can query the model and should see the data.
- **Changing joins casually.** Incorrect join relationships can duplicate rows and distort measures.
:::

:::exam-lens Exam focus
- Distinguish model, view, and Explore responsibilities.
- Classify a field as a dimension for grouping or a measure for aggregation.
- Recognize simple field declarations and references in LookML.
- Explain why LookML validation and query-result checks serve different purposes.
- Avoid broad structural changes when the request calls for a simple field adjustment.
:::

## Case evidence and interpretation

A LookML change deserves a result-level check because successful validation only confirms structural and syntax conditions. In the renewal example, suppose a new sum measure produces a total 22 percent above the finance ledger while the dimension label change is harmless. Candidate explanations include duplicate invoice rows from the Explore join, inclusion of void invoices, or a mismatch between invoice amount and collected amount. First compare the measure against a source query at invoice grain, using the same period and currency rules. Then inspect join cardinality and the status predicate. If the view has two payment rows per invoice, summing invoice amount after the join inflates totals; adding a status filter alone will not fix multiplication. Narrow the change, validate again, and have the business owner confirm the measure’s meaning before deployment.

## Summary

- Models expose Explores, views define fields, and Explores give users a query starting point.
- Dimensions represent groupable or filterable values; measures aggregate rows.
- A label is presentation metadata and does not change metric logic.
- Validate syntax, query representative data, and reconcile results before deployment.
- Keep access, joins, and business definitions within the change review.
