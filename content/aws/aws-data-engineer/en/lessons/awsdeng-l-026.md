---
id: awsdeng-l-026
exam: aws-data-engineer
exam_version: DEA-C01 Exam Guide, revision history through version 1.2 (2026-11-26)
objective_ids:
- awsdeng-security-3
lang: en
title: Apply Lake Formation filters and safe masking patterns
summary: Limit analyst views with row and column filters, and distinguish query-time filtering from durable masking
  during data preparation.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/lake-formation/latest/dg/data-filtering.html
  title: Data filtering and cell-level security in Lake Formation
  checked: '2026-12-13'
  expect:
  - column-level security, row-level security, and cell-level security
  - Filters apply only to read operations
- url: https://docs.aws.amazon.com/lake-formation/latest/dg/creating-data-filters.html
  title: Creating a data filter
  checked: '2026-12-13'
  expect:
  - Create new filter
  - Row filter expression
- url: https://docs.aws.amazon.com/aws-certification/latest/data-engineer-associate-01/data-engineer-associate-01-domain4.html
  title: 'Content Domain 4: Data Security and Governance'
  checked: '2026-12-13'
  expect:
  - 'Task 4.3: Ensure data encryption and masking'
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
A national delivery company has an orders table used by local dispatch teams and a central fraud group. Dispatchers should see orders for their assigned region, but must not see customer phone numbers. Fraud analysts need broader regional coverage, while access to phone numbers requires separate approval. The data engineer must provide these views without creating a collection of manually filtered extracts that can fall out of sync.
:::

## What you need to know

### Row filters restrict records

Row-level security limits which records a principal can retrieve. In Lake Formation, a data filter can include a row filter expression based on one or more table columns. A regional filter might allow rows whose `region_code` matches the analyst's assigned region. The data filter is associated with a specific Data Catalog table and is selected when granting `SELECT` permission.

The filter is evaluated through integrated services that support the relevant Lake Formation controls. It is not a universal rule attached to every copy of the underlying files. A user with direct S3 permissions may be able to read objects outside that filtered query path. Check the service integration and S3 access model before treating a table filter as a complete perimeter.

### Column filters hide fields

Column-level filtering limits which columns a user can see. For dispatch, grant access to operational fields such as order ID, dispatch status, and delivery region, while excluding phone and payment fields. A filter may include or exclude columns. Nested structures require attention to the exact child fields, because a sensitive value may be embedded inside a struct rather than stored as a top-level column.

Row and column filtering can be combined as cell-level security. This lets a policy expose different fields for different rows. For example, a principal might see a delivery address only for domestic orders. The policy must be tested with representative data at the relevant combinations of row values and columns. A test containing only one region or no null values can miss a faulty expression.

Lake Formation data filters apply to read operations, so they are paired with `SELECT` permission. They are not a write-time transformation and do not rewrite the stored object. This distinction matters for exports, downstream jobs, and users with another access route. The filter can shape results returned by an integrated query service while the source files still contain the original values.

### Masking has more than one meaning

Teams use the word masking for different controls. Query-time filtering can make a field unavailable in a governed query result. Transformation-time masking changes a dataset by replacing, tokenizing, or removing a value before it is written to a consumer-facing location. These controls have different operational properties. A query filter is centrally managed and can be changed without rewriting the source data. A transformed copy provides a durable restricted representation, but creates another dataset with its own lineage, access policy, retention, and quality checks.

Do not claim that a filtered view irreversibly masks the source. If an analyst can reach the original S3 objects or another unrestricted table, the value remains available through that route. Likewise, replacing a phone number with a stable token can still allow records to be joined. Whether that meets a privacy requirement depends on the token design, access to the mapping, and reidentification risk.

### Design policies from data classification

Start with a field inventory and data classification. Identify direct identifiers, quasi-identifiers, operational fields, and sensitive business measures. Map each role to the minimum rows and columns needed for its work. Keep policy ownership and approval records with the data product. Review changes when table schemas evolve, because a new sensitive column can appear after a policy was first written.

Use separate roles or groups for distinct duties. Dispatch teams should not inherit the fraud analyst view merely because both query the same table. Avoid encoding a role's region in a broad shared IAM policy if Lake Formation table grants and filters are the intended control point. Apply identity authorization first, then data filtering, and review direct S3 access as a separate path.

### Validate the supported query path

Lake Formation filtering behavior depends on the integrated service, data format, and table features. Review the current service integration and filtering limitations for the chosen engine. Test the exact table and query engine that users will use. Nested structures can have additional constraints. A policy that behaves correctly in one engine or for flat columns should not be assumed to behave identically everywhere.

Testing should include a user allowed to see the data, a user denied by row scope, a sensitive column excluded, records at boundary values, nulls, and an administrator performing a controlled comparison. Confirm both the query result and the audit record. Never test a privacy policy by copying production-sensitive records into an unapproved account.

## How it works in practice

The data owner classifies `orders.customer_phone` as restricted and assigns dispatchers one region each. Create a filter on the Data Catalog table, then grant the appropriate Lake Formation `SELECT` permission with that filter. One conceptual policy for a north dispatch group is:

```text
Target: operations.orders
Columns: include order_id, status, region_code, promised_date
Rows: region_code = 'NORTH'
Principal: DispatchNorthRole
Permission: SELECT with the named data filter
```

The expression and column selection must follow the actual table schema and Lake Formation syntax. In the console, open **Lake Formation**, then **Data filters**, choose **Create new filter**, and specify the database, table, column access, and row expression. Associate that filter with the principal's table permission. A separate filter can define the fraud analyst's approved view. Avoid giving both groups a broad grant and relying on users to write safe `WHERE` clauses themselves.

For durable masking, create a curated output in a separate S3 prefix with the restricted field removed or transformed during the approved Glue process. Keep the source restricted to the ingestion and security teams. Give downstream consumers access only to the curated catalog table and its registered location. Document the transform, output schema, key or token management, and deletion process. The output itself still needs encryption, access control, and quality checks.

Validate the read path using a test role that matches the real principal. Run queries that attempt to select the phone field, inspect returned rows for multiple region values, and test nested or newly added columns where relevant. Check the S3 bucket policy and IAM policies for direct object access. If the role can retrieve raw files independently, the Lake Formation filter does not provide complete isolation.

| Technique | Changes stored source? | Main use | Important limit |
| --- | --- | --- | --- |
| Row filter | No | Restrict records returned by supported query access | Does not rewrite the object or cover direct S3 access |
| Column filter | No | Hide selected fields from a table consumer | New or nested fields require review |
| Cell filter | No | Vary visible columns based on row conditions | Must be tested across row and field combinations |
| Transformation-time masking | Yes, in the output copy | Publish a durable reduced or transformed dataset | Creates lineage, retention, and access duties for another copy |
| Encryption | No semantic data change | Protect stored bytes and key-controlled use | Authorized readers can still see permitted plaintext |

:::predict A local dispatcher sees only the correct region but can still see complete customer phone numbers. Which part of the approval remains unmet?
The row restriction is working for the tested region. Verify the permitted columns and the approved masked representation separately. Test the dispatcher role against representative rows before closing the ticket.
:::

:::warning Common pitfalls
- Treating row filters as object-level S3 controls. Review direct S3 routes and restrict them when the query view is the policy boundary.
- Calling a column exclusion permanent masking. The underlying data remains unchanged.
- Forgetting a sensitive field inside a nested structure. Inspect the schema recursively and test nested access.
- Granting broad `SELECT` and expecting users to add safe predicates. Enforce the filter with the permission grant.
- Assuming a filter applies to writes or exports. It governs supported reads, so review downstream copies separately.
- Failing to revisit filters after schema evolution. A newly added field can change the sensitivity of the table.
:::

:::exam-lens Exam focus
- Distinguish row-level, column-level, and cell-level filtering.
- Recognize that Lake Formation data filters are associated with catalog tables and used with `SELECT` grants.
- Separate query-time visibility controls from transformations that create masked output data.
- Identify direct S3 access as a potential path around query-time filtering.
- Validate supported engine behavior and schema limitations before relying on fine-grained controls.
:::

## Summary

- Row filters limit records; column filters limit fields; cell filters combine both.
- Lake Formation filters shape supported reads and do not rewrite source data.
- Durable masking requires a deliberate transformation and creates another governed data product.
- Encryption protects data storage but does not hide permitted values from authorized readers.
- Test filters with multiple roles, values, nulls, nested fields, and the actual query service.
- Review IAM and S3 paths alongside catalog grants to confirm the intended boundary.
