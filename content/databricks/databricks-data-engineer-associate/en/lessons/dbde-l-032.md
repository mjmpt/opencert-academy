---
id: dbde-l-032
exam: databricks-data-engineer-associate
exam_version: Exam published 2026-05-04, guide updated 2026-08-06
objective_ids:
- dbde-gov-3
lang: en
title: Restrict rows and values with filters and masks
summary: Review Unity Catalog security controls for the selected governance objective.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/data-governance/unity-catalog/filters-and-masks/
  title: Row filters and column masks
  checked: '2026-12-13'
  expect:
  - row filters and column masks
- url: https://docs.databricks.com/aws/en/data-governance/unity-catalog/filters-and-masks/manually-apply
  title: Manually apply row filters and column masks
  checked: '2026-12-13'
  expect:
  - Each table can have only one row filter
  - The SQL UDF is what you apply as the row filter or column mask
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
A retail analytics group shares a customer table with regional managers and support analysts. Managers should see rows for their assigned region, while support should see customer IDs but never raw email addresses. The table owner needs to enforce those rules during queries and decide whether table-level controls or a centralized policy is appropriate.
:::

## What you need to know

### Row filters restrict records

A Unity Catalog row filter is a SQL user-defined function that evaluates each row at query time. Rows for which the function returns `FALSE` are excluded from results. A filter may use row values and identity context to implement rules such as regional access. The caller still needs the baseline object privileges to read the table. A row filter narrows returned data; it does not grant access to the table.

For a single table with a unique rule, the owner can apply a row filter directly. This places the restriction with that table and makes the scope easy to see. Direct table controls are not automatically a reusable organization-wide rule. If the same policy must cover many tables, table-by-table assignments create a maintenance risk: a newly created table may not have received the control.

### Column masks transform values

A column mask is a SQL UDF applied to a column at query time. It returns either the original value or a masked value, and its result must match or be castable to the column type. Each column can have one table-level mask. The function can use other columns as inputs when the masking decision depends on context or related attributes.

Masking is different from dropping a column or granting access to a separate view. The column remains part of the table schema, while query results present a controlled value according to the function. Test the returned type and behavior for both authorized and restricted users. A string mask should not be casually applied to an integer column if downstream consumers require numeric operations.

Row filters and column masks add restrictions on top of object privileges. A query may fail because the principal lacks `SELECT`, even though a filter function exists. Likewise, a successful table grant does not mean the user sees every row or original column value. Diagnose the two layers separately: first base access, then query-time policy behavior.

### Choose scope deliberately

Table-level controls fit a small number of stable tables with table-specific logic. The table owner or a principal with `MANAGE` can apply them. ABAC policies are designed for reusable controls across catalogs, schemas, or tables matched through governed tags. That central approach is useful when data stewards classify columns and policy authors maintain common rules. A dynamic view is another choice when the team must reshape or join data into a curated interface, particularly if consumers should not receive direct access to the source tables.

Not every query path supports every fine-grained control. Databricks documents limitations for table operations and runtimes. In particular, do not assume path-based file access or Delta Lake APIs enforce the same table-level policies as governed query access. Confirm the documented supported access path for the workload. A control that only works through supported query execution cannot protect a copy exported through an ungoverned route.

A UDF used by a filter or mask is part of the security boundary. Restrict who can change it, review its logic, and test it with representative identities. Validate type conversions and null behavior. If a function depends on group membership, verify the identity function and group source supported in the target environment. Favor a clear fail-closed result when identity data is missing, rather than returning unrestricted rows.

### Comparison table

| Mechanism | Scope | Best fit | Operational check |
|---|---|---|---|
| Table row filter | One table | Distinct row rule for a stable table | Test allowed and excluded rows |
| Table column mask | One column on one table | Table-specific value redaction | Confirm return type and authorized output |
| ABAC row or mask policy | Matching tagged objects in a scope | Reuse across a growing estate | Govern tag assignment and inspect policy matches |
| Dynamic view | A view over one or more sources | Curated or reshaped sharing boundary | Ensure consumers lack unintended base-table access |

## How it works in practice

The owner starts with a narrowly scoped test table in a development schema. For a simple regional example, members of `regional-admins` can see every row while other authorized analysts see only rows marked `US`. This rule uses a documented account-group function and is valid SQL UDF syntax. A production mapping can use a reviewed access-control table when each user has a different region assignment.

```sql
CREATE FUNCTION governance.region_filter(region STRING)
RETURN IF(IS_ACCOUNT_GROUP_MEMBER('regional-admins'), true, region = 'US');

CREATE FUNCTION governance.mask_email(value STRING)
RETURN IF(IS_ACCOUNT_GROUP_MEMBER('support'), 'REDACTED', value);
```

The group names are examples and must match account groups configured for the workspace. Test membership behavior with the intended identities before rollout. For a per-user region map, follow the vendor’s documented mapping-table pattern and protect that table like an access-control list.

For table-level controls, the owner binds the approved functions to the object. A typical form is:

```sql
ALTER TABLE retail.gold.customer_orders
SET ROW FILTER governance.region_filter ON (sales_region);

ALTER TABLE retail.gold.customer_orders
ALTER COLUMN email SET MASK governance.mask_email;
```

Before applying these statements in production, compare the function signature with the target column types and verify that the acting principal owns the table or has `MANAGE`. Create and test the UDF first. Query as an authorized regional manager, a manager from another region, and a support analyst. Check a row from each region and include null or malformed values if the source permits them. Confirm that only the intended email column changes and that unrelated fields remain stable.

Record the expected outputs in the change ticket without copying customer data. Then run a negative test that the support role cannot recover raw email by using another supported query form. Review whether the consumer has a direct path to the underlying files or an alternate table. If the control must span dozens of tables, stop extending direct assignments and design a governed-tag ABAC policy instead.

On an incident, identify whether the symptom is an authorization failure, a filter returning fewer rows, or a mask changing a value. Inspect grants and the attached filter/mask definitions. For ABAC, inspect effective policies and tag assignments. A “missing data” report may be the expected result of row security; do not remove a filter until the data owner confirms that the user's scope should change.

:::predict An analyst has `SELECT` on `retail.gold.customer_orders`, but sees only `US` rows and `REDACTED` email values. The row filter returns false for other regions, and the column mask applies to support users. Is this evidence of a failed table grant?
No. The table grant permits the query, while the row filter and mask restrict query-time results. Confirm the analyst's identity and group membership, inspect the attached functions and their types, and compare expected rows and values with the approved policy. Do not remove the controls until the data owner approves a scope change.
:::

:::warning Common pitfalls
- **Assuming filters grant read access.** Grant baseline `USE` and `SELECT` privileges independently.
- **Applying the same table-level control repeatedly without a coverage process.** Choose ABAC when tags and shared rules are the correct model.
- **Ignoring function types.** Verify parameter types and the mask return type against the target schema.
- **Testing only as the table owner.** Owner output may not represent the restricted user experience.
- **Treating hidden columns as protected data.** Verify every supported query path and restrict direct file access.
- **Interpreting fewer rows as a pipeline defect.** Check the effective filter and the user’s identity context first.
:::

:::exam-lens Exam focus
- Explain how a row filter excludes rows and how a mask transforms values.
- Recognize that both mechanisms layer restrictions on top of object grants.
- Choose table-level controls for specific objects and ABAC for reusable tag-driven rules.
- Identify the owner or `MANAGE` requirement for table-level changes.
- Validate UDF arguments, output types, identity behavior, and supported access paths.
:::

## Summary

- Row filters evaluate records at query time and remove rows that fail the predicate.
- Column masks return controlled values while preserving the column in query results.
- Neither mechanism grants the base privilege needed to query the securable.
- Table-level controls suit per-table logic; ABAC suits centrally managed tag matches.
- Test using multiple identities and protect every route to the underlying data.
