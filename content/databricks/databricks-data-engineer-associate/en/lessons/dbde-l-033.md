---
id: dbde-l-033
exam: databricks-data-engineer-associate
exam_version: Exam published 2026-05-04, guide updated 2026-08-06
objective_ids:
- dbde-gov-4
lang: en
title: Apply governed-tag policies with ABAC
summary: Review Unity Catalog security controls for the selected governance objective.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/data-governance/unity-catalog/abac/core-concepts
  title: Core concepts for attribute-based access control (ABAC)
  checked: '2026-12-13'
  expect:
  - these attributes are represented through governed tags
- url: https://docs.databricks.com/aws/en/data-governance/unity-catalog/abac/requirements
  title: Requirements, quotas, and limitations for row filter and column mask policies
  checked: '2026-12-13'
  expect:
  - To use ABAC policies, you must use one of the following compute configurations
  - ABAC policies use governed tags, not ungoverned tags
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

## Scenario

A financial services company has tagged sensitive columns in a catalog and wants one masking rule to cover current and future tables. Data stewards own classification, while a central governance team owns policy logic. An audit asks how the team can apply a consistent rule without handing every table owner the ability to remove it.

## What you need to know

### ABAC building blocks

Unity Catalog attribute-based access control (ABAC) evaluates policies against attributes associated with securable objects. Governed tags are key-value attributes defined at the account level and applied to catalogs, schemas, tables, columns, and other supported securables. A policy has a scope, conditions, principals, and an action. Row-filter and column-mask policies use SQL UDF logic; tag conditions determine which tables or columns the policy targets.

The scope determines where the policy is evaluated. Row-filter and column-mask policies can be attached to a catalog, schema, or table. A catalog policy can cover qualifying descendant tables; a schema policy covers tables in that schema; a table policy targets one table. Tags and conditions decide which descendants actually match. This means a policy can cover future objects after they receive matching governed tags, but it does not magically classify every new object.

Governed tags are a security control because tag assignment can change which policy applies. A tag taxonomy should have defined values and limited assign permissions. Ungoverned tags are not a substitute for governed tags in ABAC conditions. A team should separate the right to author a policy from the right to classify a column, and monitor both actions.

### Row and column policy behavior

A row-filter policy identifies a function that evaluates row data. A column-mask policy identifies columns using tag conditions, then applies a compatible function to those values. `TO` specifies the users, groups, or service principals subject to the policy; `EXCEPT` can exempt named principals. Avoid broad exemptions. A function owner or pipeline identity that processes protected data may require a carefully reviewed exception, but that exception should be narrow and documented.

ABAC does not replace ordinary object grants. A user still needs appropriate table access, such as `SELECT`, and the required container usage privileges. When policy conditions match, ABAC limits rows or masks values during query execution. A successful grant therefore answers “may this principal access the object?” while the ABAC rule answers “what matching data or values can this principal see?”

Use ABAC when the same rule should follow governed tags across a large or changing estate, particularly when data stewards and policy authors have separate duties. Use a table-level filter or mask when the rule is unique to one stable table. Dynamic views are useful when the team needs a curated shape, joined data, or a distinct sharing interface. Avoid duplicating three mechanisms without a clear design, because overlapping filters or masks can create conflicts.

### Requirements and operations

The current documentation lists serverless compute or standard compute on Databricks Runtime 16.4 or later for ABAC row filters and column masks. Dedicated compute has additional requirements, including fine-grained access control filtering for the documented runtime path. Check the current requirement page for the precise compute configuration before rollout. A workload on an older runtime may not be able to access ABAC-protected tables, so broad policy scope can create an availability incident.

Creating, editing, or deleting a policy requires `MANAGE` on the securable or ownership. Viewing policy definitions requires suitable metadata access, `MANAGE`, or ownership. The policy's UDF must be available and executable by the policy. Inspect effective policies for a target table and user during troubleshooting. If two distinct filters or masks apply to the same user and object, Databricks can block the query with a conflict error. Refine scope, conditions, principals, or tag assignments rather than removing all protection.

Policy and tag changes can take time to propagate. Build a controlled verification window after classification changes. Monitor query failures and confirm results with allowed and restricted test identities. Treat new tables as unprotected until their governed tags and policy match are verified. That prevents a false assumption that attaching a policy to a catalog automatically tags every descendant.

### Comparison table

| Need | ABAC approach | Why it fits |
|---|---|---|
| Reuse one mask across many sensitive columns | Catalog or schema policy matching a governed column tag | Classification drives consistent application |
| Apply unique behavior to one table | Table-level filter or mask | Scope stays local to the object |
| Present a transformed join to a consumer | Dynamic view | The view defines the curated interface |
| Give a user read access | Object privileges such as `SELECT` plus container usage | ABAC restrictions do not grant base access |
| Diagnose a policy conflict | Inspect effective policies, tags, and matching principals | Multiple distinct rules can block access |

## How it works in practice

A governance team defines a governed tag such as `classification=email` and grants assignment rights only to the data stewardship group. Table owners apply the governed tag to email columns in the relevant catalog. The policy author creates a UDF with a return type compatible with the tagged column, tests it in development, and attaches a column-mask policy to the catalog or schema.

An illustrative policy shape is:

```sql
CREATE FUNCTION governance.mask_email(value STRING)
RETURNS STRING
RETURN 'REDACTED';

CREATE POLICY protect_email
ON SCHEMA finance.customer_data
COLUMN MASK governance.mask_email
TO `account users`
FOR TABLES
WHEN has_tag('classification', 'restricted')
MATCH COLUMNS has_tag_value('classification', 'email') AS email_column
ON COLUMN email_column;
```

The exact SQL grammar and supported clauses should be checked against the current `CREATE POLICY` reference and account feature availability before execution. The example communicates the design: scope the policy, match tagged tables, identify columns with governed tags, and apply a function to those columns. It does not grant `SELECT` to the principal list.

The rollout team verifies each prerequisite. Confirm the tag exists as a governed tag and that the permitted value is spelled consistently. Confirm the steward can assign it and the policy author can manage the policy. Confirm the target compute meets the requirement. Confirm the UDF exists in Unity Catalog, the policy identity can execute it, and its return type fits the tagged column. Then inspect policy visibility and effective results using a non-exempt analyst and an approved exception group.

For the first test, create one disposable table with a clearly synthetic email value. Give the analyst normal table access. Query as the analyst and verify the mask appears; query as the authorized privacy group and verify the intended original value is available only under the approved exception rule. Add a second synthetic table and apply the governed tag to test automatic matching. Finally test an untagged table to confirm it is outside the policy's intended match, then review whether that exclusion is acceptable or exposes a classification gap.

When onboarding production tables, track tag coverage as a separate control from policy deployment. A policy can be syntactically valid and still protect no columns if the tags are missing. Conversely, an overly broad condition can apply to the wrong columns. Record policy name, scope, tag keys and values, owners, exceptions, compute requirements, test identities, and rollback steps in the change record. Use `SHOW EFFECTIVE POLICIES` when a user reports unexpected masking or blocked access, and compare the result with governed tag assignments.

## Common pitfalls

- **Using ungoverned tags.** ABAC conditions require governed tags for the documented data classification workflow.
- **Assuming policy scope classifies data.** Scope determines where evaluation occurs; conditions and tags determine matches.
- **Treating `TO` as a data grant.** It selects who is subject to the restriction. Base table grants remain separate.
- **Forgetting runtime requirements.** Verify serverless or supported runtime and access mode before attaching broad policies.
- **Allowing uncontrolled tag assignment.** A principal able to change security tags may alter policy coverage.
- **Overlapping distinct filters or masks.** Inspect effective policies and consolidate or refine the matching conditions.

## Exam focus

- Describe scope, governed tags, conditions, principals, actions, and UDFs in an ABAC policy.
- Distinguish ABAC from direct table filters and masks by scale and governance model.
- Explain that policies restrict visibility while object privileges still provide base access.
- Identify the permissions and supported compute required to administer and evaluate policies.
- Diagnose non-matching tags, outdated runtime, and conflicting policies systematically.

## Summary

- ABAC uses governed tags and policy conditions to apply controls dynamically across matching securables.
- Catalog, schema, and table scope determine the universe in which policy conditions are evaluated.
- Row filters and column masks use UDFs; tag assignment is a separate security responsibility.
- ABAC adds restrictions and does not replace table grants or container usage privileges.
- Verify runtime, policy rights, tag coverage, effective policy results, and conflict conditions.
