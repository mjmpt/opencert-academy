---
id: gdp-l-028
exam: google-data-practitioner
exam_version: Associate Data Practitioner Certification Exam Guide v1.0
objective_ids:
- gdp-4.4
lang: en
title: Apply privacy controls across an analytics path
summary: Combine transport protection, fine-grained access, and minimization to limit sensitive data exposure.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/bigquery/docs/column-level-security
  title: Restrict access with column-level access control
  checked: '2026-12-13'
  expect:
  - restrict access to sensitive data
  - dynamic data masking
- url: https://docs.cloud.google.com/docs/security/encryption-in-transit
  title: Encryption in transit for Google Cloud
  checked: '2026-12-13'
  expect:
  - HTTPS with a certificate
  - authentication, integrity, and encryption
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
A retail cooperative sends customer support exports to a central analytics project. Analysts need product and region trends, while a small privacy team may inspect contact details for approved cases. A review finds that object encryption is enabled, but every analyst can query the raw contact columns.
:::

## What you need to know

:::predict A dashboard analyst needs product and region totals, while a privacy investigator sometimes needs contact fields; the current table grants every analyst query access and exposes raw contacts. Which two changes best address the stated use cases?
Create or use an analyst dataset containing only the fields needed for totals, and restrict any necessary contact columns with an appropriate policy-tag access boundary for the investigator group. This reduces routine exposure while preserving a controlled path for approved investigations.
:::

### Encryption and privacy solve different problems
Encryption at rest protects stored bytes. Encryption in transit protects data as it moves between a client and a service. Privacy controls govern which identities can use particular data and for what purpose. A dataset can be encrypted and still expose every row to every project user who has query permission. Treat these as separate layers in the design.

Google Cloud documents TLS protection for requests to services over HTTPS, HTTP/2, and HTTP/3. Use service endpoints and client libraries that connect securely. For a service you operate behind a load balancer, configure the intended TLS path and certificate handling. Do not assume that encryption of a storage bucket protects an export while it is being copied through an unrelated endpoint or downloaded to a workstation.

### Reduce exposure before fine-grained controls
First decide whether analysts need direct identifiers at all. If a report only needs counts by product and region, omit names, email addresses, phone numbers, and free-text notes from its analytical dataset. Data minimization lowers the impact of a permission mistake. Separate operational records from analytical outputs, and define an approved path for the exceptional case where an investigator needs a contact field.

BigQuery column-level access control uses policy tags on columns. A taxonomy organizes tags, and access to a protected column requires fine-grained access to its policy tag in addition to the ordinary ability to query the table. This supports a role split: analysts query approved measures while a smaller group can read restricted identifiers. Dynamic data masking can substitute null, default, or hashed content for sensitive values, depending on the configured policy. Masking is not a replacement for deciding which users should read the original data.

Row-level security addresses a different question. It limits which rows a user can see, such as restricting a regional team to its territory. Column-level security limits which fields can be read. Use each control for its relevant dimension. If both regional separation and restricted identifiers are required, test both with representative identities. A dashboard or view does not automatically erase permissions on the underlying data; check the actual access path and service identity used by the tool.

### Keep privacy controls attached to the schema
Policy tags are associated with columns in the table schema. That means ingestion and schema-change processes need review. A new sensitive column without a tag may become readable to users who already have table access. A renamed or recreated table can also change the effective control if the new schema does not preserve tags. Include a schema diff and a test query in the release procedure.

Location matters for taxonomies. Google documentation states that a taxonomy and the table must use the same regional location for a policy tag to be applied. Plan the taxonomy with the dataset location rather than treating tags as globally portable metadata. If data is copied to another region, check whether the copy is permitted and whether its new schema and policy controls are complete before sending traffic to it.

## How it works in practice

The cooperative separates a raw restricted dataset from an analyst-facing dataset. Its ingestion process lands the source file in a tightly controlled bucket. A transformation writes only fields required for reporting into a curated BigQuery table. Contact details remain in a separate table with narrower IAM access. The team attaches a policy tag to any contact column that remains in an analytical table, then grants fine-grained reader access to the privacy group rather than the general analyst group.

The privacy owner also defines what evidence demonstrates that the controls remain effective. A quarterly access review compares policy-tag grants with current job responsibilities. Audit records should allow investigators to determine which identity queried protected data and which policy tags were involved. Keep the review focused on access outcomes, not simply on whether a tag exists in the schema. A tag without an appropriate policy assignment or a mistaken grant can fail the intended boundary.

The same reasoning applies to development and test copies. Production data should not be copied wholesale simply because a developer needs realistic distributions. Prefer synthetic or de-identified values when the task does not require identifiable records. If a copy is approved, document its destination, access group, retention, and deletion date. Check whether query results, extracts, and dashboard downloads create additional copies outside the original table. Privacy controls are only useful when the team follows the data through the paths analysts actually use.

The release check uses two test identities. An analyst runs a query that selects product, region, and aggregate counts, then attempts to select the protected contact column. The approved investigator performs the same query after receiving the documented fine-grained access. A separate regional analyst tests row-level restrictions if regional visibility is required. The team also tests the reporting tool because it may use a service identity or a view whose permissions differ from a person’s console session.

For transfer, the ingestion client uses the documented HTTPS endpoint. The team validates certificate and endpoint configuration and avoids intermediate plaintext exports. For privacy, it records the purpose, authorized users, retention period, and deletion process for the restricted data. When schema changes add or rename fields, the deployment review checks policy tags and access tests before publishing the table. These steps combine encryption with controls that limit unnecessary exposure.

| Control | Primary boundary | Example use |
| --- | --- | --- |
| IAM on dataset or table | Which principals can access the resource | Restrict broad query or administration access |
| Policy tag | Which principals can read a protected column | Keep contact fields limited to an approved group |
| Row-level policy | Which rows a principal can see | Scope regional or tenant records |
| TLS | Data while moving over a network connection | Protect requests and responses in transit |

:::warning Common pitfalls
- **Treating encryption at rest as privacy.** Restrict identities and fields separately.
- **Using column controls for row scope.** Apply row-level security when the boundary is which records are visible.
- **Assuming a view removes source risk.** Test the actual identity and permissions used by downstream tools.
- **Forgetting schema evolution.** Recheck tags and tests when fields or tables change.
- **Copying data across locations without review.** Confirm regional compatibility and reapply the intended controls.
:::

:::exam-lens Exam focus
- Decide whether an analyst needs a field at all before granting access to it.
- Match policy tags and data masking to field-level access requirements.
- Use row-level policies when the boundary is which records a user can see.
- Check the service identity and effective permissions used by a dashboard or query.
- Include schema changes, copies, and exports in the privacy review.
:::

## Summary

- Data minimization reduces the sensitive information present in analytical tables and exports.
- BigQuery policy tags provide column-level access control; data masking can replace protected values.
- Row-level policies restrict records, while column controls restrict fields.
- Test real user and service identities against the intended access boundary.
- Review schema changes and copies so sensitive fields do not lose their controls.
