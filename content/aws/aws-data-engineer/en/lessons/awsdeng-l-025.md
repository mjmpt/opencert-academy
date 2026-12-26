---
id: awsdeng-l-025
exam: aws-data-engineer
exam_version: DEA-C01 Exam Guide, revision history through version 1.2 (2026-11-26)
objective_ids:
- awsdeng-security-2
lang: en
title: Protect data with KMS encryption and privacy controls
summary: Choose encryption settings for an S3 lake and verify that the services writing and reading it can use the
  selected key.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/lake-formation/latest/dg/encryption-at-rest.html
  title: Encryption at Rest in Lake Formation
  checked: '2026-12-13'
  expect:
  - Lake Formation supports data encryption with AWS Key Management Service (AWS KMS)
  - The AWS Glue Data Catalog
- url: https://docs.aws.amazon.com/kms/latest/developerguide/key-policies.html
  title: Key policies in AWS KMS
  checked: '2026-12-13'
  expect:
  - Key policies are the primary way to control access to KMS keys
  - every KMS key must have a key policy
- url: https://docs.aws.amazon.com/lake-formation/latest/dg/storage-permissions.html
  title: Storage access management
  checked: '2026-12-13'
  expect:
  - The registered IAM role must have all required access to the Amazon S3 location including AWS KMS keys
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
A healthcare analytics team is moving a daily claims feed into an S3 data lake. Security requires encryption at rest with a customer managed KMS key and encrypted connections in transit. After the change, Glue writes succeed in the test account, but the Athena role cannot read the new objects in production. The team must check the complete encryption path, including the key policy and the role Lake Formation uses for the registered location.
:::

## What you need to know

### Encryption covers distinct data paths

Encryption at rest protects stored data. For an S3 data lake, the storage service encrypts objects using a supported server-side encryption configuration. Encryption in transit protects data as it moves between clients and AWS endpoints, commonly through HTTPS and TLS. These controls solve different problems. A storage encryption setting does not protect a request sent over an unprotected connection, and TLS does not encrypt an object after it is stored.

Lake Formation documentation identifies encryption for data in S3 and for the Glue Data Catalog metadata that describes lake tables. These are separate stores with separate configuration paths. A team that encrypts S3 objects has not automatically encrypted every catalog metadata field with the same key configuration. Inventory the data, metadata, logs, temporary files, and query results in scope, then verify the relevant service settings.

### Select a key model deliberately

AWS services may offer service managed encryption keys and AWS KMS keys. A customer managed KMS key gives the account owner control over key policy, grants, lifecycle operations, and visibility into key usage. It also introduces operational dependencies. The key must remain enabled, its policy must allow the intended service workflow, and the identities that need cryptographic operations must be authorized. A disabled or pending-deletion key can make encrypted data unavailable.

A KMS key policy is a resource policy attached to the key and is the primary way to control access to it. IAM policies and grants can also participate, but every KMS key has a key policy. The effective authorization depends on the applicable key policy and identity permissions. Avoid granting broad key use simply because a data operation failed. Confirm the principal and KMS operation involved, and allow only the required key use in the intended service context.

### Include every writer and reader

An encryption design works only when all legitimate writers and readers can use it. A Glue job role may need permission to encrypt objects. A Lake Formation registered-location role must have the needed access to the S3 location, including KMS keys. An analytics service may obtain scoped credentials through Lake Formation. A human analyst may not need direct key use if the service path performs the data operation on the analyst's behalf.

This is why the role names and key policy should be reviewed together. A working development pipeline proves only that the development principals and key are configured correctly. Production may use a different account, role, bucket, key, or Region. Encryption failures commonly appear as access denied errors at the stage where a service requests data-key or decrypt operations. Inspect the event details and service documentation before modifying the policy.

### Privacy controls are not encryption

Encryption protects confidentiality against certain storage or transport exposures, but an authorized analyst may still see sensitive values in a query result. Privacy controls govern which data a principal can inspect or retain. Options include collecting less sensitive data, removing or tokenizing identifiers during ingestion, restricting access to columns or rows, and controlling copies in query outputs and exports. A hash is not automatically anonymization. If an identifier has a small search space or can be joined with another data set, it may still be reidentified.

Keep privacy requirements tied to purpose and audience. A claims analyst who needs totals by region may not need names or policy numbers. Encrypt the lake, then separately constrain what that analyst can query. Document the allowed use, data fields, retention requirements, and approval path. Encryption and access control complement privacy minimization; neither substitutes for the other.

### Plan key operations and recovery

Customer managed keys require lifecycle ownership. Document the key owner, permitted administrators, intended users, rotation and disable procedures, monitoring, and recovery dependencies. Before scheduling deletion or changing a key policy, identify every bucket, catalog, job, and query that depends on it. A key deletion schedule is not a routine cleanup switch. If the key becomes unusable, ciphertext may remain intact while the workload loses the ability to process it.

Separate the principal that administers a key from the workload identity that uses it. Limit key administration to a small operations group. Restrict key use to named roles and, where supported and appropriate, constrain use to the expected AWS service and encryption context. Review CloudTrail key activity with the surrounding Glue, S3, or analytics events so an auditor can relate cryptographic operations to a data job.

## How it works in practice

For the claims feed, first write down the path: producer to Glue, Glue to S3, Lake Formation registration, then Athena to the catalog and S3. Identify the KMS key and the role at each boundary. In a nonproduction account, create a small representative object and test the same role chain used in production. Confirm the object's encryption metadata and that the expected consumer can read it through the approved analytics service.

In the S3 console, inspect the bucket's default encryption configuration and the object's encryption properties. In the KMS console, inspect the key status, key policy, grants, aliases, and CloudTrail events. In Lake Formation, inspect the registered S3 location and its role. In Glue, inspect the job's security configuration and role. Confirm that the Data Catalog encryption configuration matches the separate metadata requirement.

The following is a review checklist, not a complete policy template:

```text
Producer identity: claims-export-role
Glue job role: claims-curation-role
S3 location: s3://analytics-prod/claims/curated/
Lake Formation registration role: lakeformation-claims-location-role
KMS key: alias/claims-lake-prod
Query path: Athena through Lake Formation

Verify:
  each writer uses the intended encryption configuration
  the registered-location role can access the prefix and use the key
  the query principal has catalog and Lake Formation permissions
  the query service path can decrypt the object as designed
  direct S3 access is limited to approved operations roles
  transport uses the approved TLS endpoint
```

If Glue writes encrypted objects but Athena fails, do not disable encryption as a shortcut. Identify whether the failing principal is the Athena execution path, Lake Formation service role, or registered-location role. Verify the key policy and IAM permissions for that principal. Test a new object and an existing object separately if the failure started after a key or bucket configuration change. Record the exact request, key ARN, role session, and timestamp for the audit trail.

| Control | Protects | Must be checked with |
| --- | --- | --- |
| TLS in transit | Requests and responses moving between endpoints | Client configuration and endpoint policy |
| S3 server-side encryption | Stored lake objects | Bucket, object, writer and reader configuration |
| KMS key policy | Use of a customer managed key | IAM identity policy, grants, service role and key status |
| Glue Data Catalog encryption | Catalog metadata | Glue security configuration and metadata access path |
| Privacy filtering or minimization | Which sensitive values users can inspect | Data classification, query permissions and output handling |

:::predict A claims writer can store a new object. A reader authorized for the table cannot decrypt it. Does the successful upload prove that the reader has the required key access?
Trace the actual read identity, object encryption metadata and applicable key permissions. Verify the approved read through its intended service path. The identity that writes an object can differ from the one that reads it.
:::

:::warning Common pitfalls
- Treating encryption at rest as a substitute for TLS. Check storage and transport independently.
- Assuming S3 encryption settings also cover Glue Data Catalog metadata. Verify each storage surface.
- Adding a broad KMS permission to an analyst role. Find the service role making the cryptographic request and scope the permission there.
- Testing only with a development key and role. Repeat validation using the production account and exact workload identities.
- Assuming encrypted data is private from authorized users. Apply data minimization and query-level restrictions as separate controls.
- Disabling or scheduling deletion of a key without dependency analysis. Inventory consumers and establish a recovery plan first.
:::

:::exam-lens Exam focus
- Distinguish encryption at rest from encryption in transit.
- Recognize the separate encryption scope for S3 lake objects and Glue Data Catalog metadata.
- Understand that KMS key policies are central to key authorization and coexist with IAM permissions and grants.
- Trace key use through Glue, Lake Formation registered-location roles, and the query service.
- Explain why encryption does not replace privacy minimization or fine-grained authorization.
:::

## Summary

- Map all data writers, storage locations, catalog metadata, and readers before choosing controls.
- Protect stored data and network traffic with distinct encryption settings.
- A customer managed key adds control and operational dependencies.
- KMS key policy, IAM permissions, grants, key status, and service roles all affect key use.
- Validate with the real production role chain and retain the evidence.
- Restrict sensitive query results separately from encrypting the underlying files.
