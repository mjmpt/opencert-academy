---
id: awsdeng-l-028
exam: aws-data-engineer
exam_version: DEA-C01 Exam Guide, revision history through version 1.2 (2026-11-26)
objective_ids:
- awsdeng-security-5
lang: en
title: Govern sensitive data from discovery through sharing
summary: Apply discovery, catalog controls, privacy boundaries, and regional safeguards to governed analytics data.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/macie/latest/user/what-is-macie.html
  title: What is Amazon Macie?
  checked: '2026-12-13'
  expect:
  - discovers sensitive data by using machine learning and pattern matching
  - If Macie detects sensitive data in an S3 object
- url: https://docs.aws.amazon.com/lake-formation/latest/dg/what-is-lake-formation.html
  title: What is AWS Lake Formation?
  checked: '2026-12-13'
  expect:
  - centrally govern, secure, and globally share data
  - restrict access to data at the database, table, column, row, and cell levels
- url: https://docs.aws.amazon.com/glue/latest/dg/catalog-and-crawler.html
  title: Data discovery and cataloging in AWS Glue
  checked: '2026-12-13'
  expect:
  - central metadata hub for your data
  - fine-grained access control of Data Catalog resources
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
A healthcare analytics team has copied several years of operational exports into an S3 data lake. A new research group needs a subset of records, while the privacy office requires sensitive fields to remain unavailable and prohibits storing regulated data in some Regions. The data engineer must find likely sensitive objects, define governed access, and establish controls around sharing, copies, and location.
:::

## What you need to know

### Discovery is a signal, not a permission decision

Amazon Macie discovers sensitive data in Amazon S3 and evaluates bucket security posture. It can use managed data identifiers, custom identifiers, and allow lists. A finding helps the team locate a possible exposure or sensitive-data instance. It does not classify every record perfectly, remove the data, or grant and revoke permissions by itself. Treat findings as input to a review and remediation workflow. Confirm the affected object, determine the data owner, and record the disposition.

Automated sensitive data discovery gives broad, continuing visibility by examining representative objects from the S3 estate. A discovery job can target selected buckets and define its own scope and schedule. Choose between broad visibility and a focused assessment based on the question. A finding that a bucket contains a sensitive identifier is not proof that all objects are sensitive, and the absence of a finding is not proof that no sensitive data exists. Validate detection coverage against data formats and identifiers used by the organization.

### Catalog and enforce access

The AWS Glue Data Catalog describes data locations, schemas, and related metadata. It helps analytics services find and query data. Metadata can itself reveal sensitive business information, so catalog permissions belong in the governance design. AWS Lake Formation adds a permissions model for governed data and catalog resources. It can manage access at database, table, column, row, and cell levels for supported analytics paths. IAM still controls identities and many service actions. An effective access path may require both IAM permission to use a service and Lake Formation permission to read the governed data.

Use the coarsest permission boundary that meets the actual requirement. A team that needs a whole table may receive table access; a project that needs only approved columns can use column restrictions. Row or cell filtering can enforce finer rules when supported by the selected integration. A separate curated dataset can be appropriate when users need transformed or de-identified values rather than direct access to source records. Confirm that the query engine and access mode enforce the intended policy. A policy in one control plane does not automatically govern every direct access path to an S3 object.

### Protect privacy and location boundaries

Privacy work includes purpose, minimization, retention, access, and controlled sharing. Remove or transform identifiers when downstream analysis does not need them. Pseudonymized data may still be linkable and should not be treated as anonymous without an approved assessment. Keep the mapping or re-identification key separate, and restrict it to a smaller set of roles. Backups and replicas also contain data and must follow the same classification and location rules as the primary copy.

For regional restrictions, inventory every mechanism that can create a copy: replication, backup plans, snapshots, exports, cross-account sharing, and pipeline output locations. Use service-supported Region restrictions and organization guardrails where appropriate, then verify the effective configuration. AWS Config can record and evaluate resource configuration against rules; it is useful for detecting configuration changes and noncompliant settings. It does not automatically prevent every copy. Preventive controls and detective checks solve different problems and should be tested separately.

Sharing requires a clear owner, approved recipient, purpose, scope, and expiration or review process. Lake Formation can share catalog metadata and underlying data with principals or accounts using supported mechanisms. Redshift data sharing is another pattern for sharing database data without treating every consumer as an owner of a copied dataset. Choose a pattern that respects the data boundary and the required consumer experience. Reassess grants when a project ends or the underlying classification changes.

| Requirement | Useful control | What still needs review |
|---|---|---|
| Locate possible PII in S3 | Macie discovery and findings | Detection coverage, owner validation, remediation |
| Restrict lake access | Lake Formation grants with IAM identity controls | Direct S3 paths and integration support |
| Describe data meaning and lineage | Glue Data Catalog metadata | Metadata sensitivity and quality |
| Detect configuration drift | AWS Config rules and history | Whether a preventive control is also required |
| Share a governed dataset | Lake Formation or service-specific sharing | Recipient, purpose, scope, and revocation |
| Enforce regional residency | Region-aware policy and copy controls | Replication, backups, exports, and exceptions |

## How it works in practice

The team begins with a data inventory. They identify source and derived buckets, catalog databases, query roles, backup plans, replication rules, and consumer accounts. The privacy office labels direct identifiers and defines which fields the research project may use. Data owners confirm the purpose and retention period. The team runs Macie discovery for broad S3 visibility and a targeted job on newly ingested exports. Findings are triaged with object location, classification, and owner. Confirmed sensitive objects receive a remediation ticket rather than an automatic deletion.

The engineer then creates a curated research table with only the approved columns and a project-specific key. Where row restrictions are required, the team tests the relevant Lake Formation controls through the actual query service and role. IAM grants the role permission to invoke the query service and access the catalog APIs it needs. Lake Formation grants the data-level permission. The role does not receive broad S3 read access that bypasses the intended governed path. A controlled test uses one approved principal and one denied principal, with the expected results documented.

The data owner configures a governed share to the named research account. The share contains the approved catalog resource, and the recipient uses its own role to query it. The team records who approved the share, its business purpose, permitted fields, and the review date. They test revocation in a nonproduction dataset so the operations team knows how access ends when the project closes. Sharing a catalog entry does not remove the need to govern the underlying data and recipient identity.

For regional controls, the platform team maps allowed Regions to the data classification. They review replication and backup destinations, then apply service-specific restrictions and organization-level policy where applicable. AWS Config records relevant resource changes and evaluates rules for noncompliant destinations. A finding routes to the data platform queue. The team also checks export jobs and manual paths because a configuration rule only covers resources represented by its rule logic. A regional policy decision should include exceptions, owners, and an audit trail.

Finally, the engineer records lineage from the source export to the curated table and documents its classification in the catalog. The runbook tells analysts how to request access and tells operators how to respond to a Macie finding, a Config change, or a failed authorization. Periodic review checks that grants, project membership, retention, and replication settings still match the approved purpose. This joins discovery, enforcement, and evidence into one operational process.

:::predict Discovery finds identifiers in a historical export that a department wants to share. The requested analysis needs only monthly counts. What should the data owner approve?
Prepare a reviewed aggregate containing only the required fields. Check that small groups meet the organization's disclosure rules and verify recipient access against the approved purpose. Keep the underlying export restricted.
:::

:::warning Common pitfalls
- **Treating a Macie finding as a complete inventory.** Review detection scope and formats, and use data-owner validation for important classifications.
- **Assuming Lake Formation replaces IAM.** Check both identity-level service access and data-level grants.
- **Granting broad S3 access alongside governed query access.** Review alternate paths that may bypass intended catalog controls.
- **Calling pseudonymized data anonymous.** Evaluate linkability and protect any mapping key.
- **Using AWS Config as a preventive block.** Pair detective evaluation with preventive policy where the requirement demands blocking.
- **Checking only the primary Region.** Include backups, replicas, exports, and downstream copies in the data flow review.
:::

:::exam-lens Exam focus
- Match Macie to sensitive-data discovery and S3 security findings.
- Explain how Lake Formation and IAM contribute different permission checks.
- Select catalog-level or fine-grained controls according to the sharing need.
- Distinguish detective configuration history from preventive restrictions.
- Include backup, replication, and export destinations in data sovereignty decisions.
- Treat data sharing as an approved lifecycle with defined recipients and revocation.
:::

## Summary

- Macie helps identify sensitive data and potential S3 security issues, but findings require review.
- Glue Data Catalog stores technical metadata, while Lake Formation governs supported data access paths.
- IAM and data-level permissions work together for analytics access.
- Privacy requires minimizing fields, controlling access, and treating copies as governed data.
- AWS Config can detect configuration changes and policy violations but is not a universal preventive barrier.
- Regional compliance must include backups, replication, exports, and shared datasets.
