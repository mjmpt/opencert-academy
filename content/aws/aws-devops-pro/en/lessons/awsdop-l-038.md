---
id: awsdop-l-038
exam: aws-devops-pro
exam_version: DOP-C02
objective_ids:
- awsdop-6-2
lang: en
title: Protecting secrets, objects, and encryption keys
summary: Automate data protection with KMS, Secrets Manager, S3 Object Lock, and lifecycle-aware access controls.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/devops-engineer-professional-02/devops-engineer-professional-02-domain6.html
  title: DOP-C02 Domain 6 task statements
  checked: '2026-12-13'
  expect:
  - Certificates and public key infrastructure
  - Data management
- url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/security-encryption.html
  title: Secret encryption and decryption in AWS Secrets Manager
  checked: '2026-12-13'
  expect:
  - Secrets Manager uses envelope encryption with AWS KMS keys and data keys
  - Secrets Manager does not use the KMS key to encrypt the secret value directly
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lock.html
  title: Locking objects with Object Lock
  checked: '2026-12-13'
  expect:
  - S3 Object Lock can help prevent Amazon S3 objects from being deleted or overwritten
  - Object Lock works only in buckets that have S3 Versioning enabled
- url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/configuring-awsconfig-rules.html
  title: Monitor Secrets Manager secrets for compliance by using AWS Config
  checked: '2026-12-13'
  expect:
  - AWS Config to evaluate your secrets
  - secretsmanager-rotation-enabled-check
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
A payroll provider stores database credentials, employee exports, and signed audit reports in AWS. A recent review found inconsistent encryption choices, a rotation schedule that nobody monitors, and uncertainty about whether an administrator can delete a retained report. The platform team needs automated protection that preserves access for applications while making audit data resistant to accidental deletion.
:::

## What you need to know

### Classify data before selecting controls

Data protection starts with knowing what data exists, who owns it, and how it is used. Classify data by sensitivity and business retention requirement, then map each class to storage, access, encryption, and recovery controls. A payroll credential, a customer export, and a public release artifact have different exposure and retention needs. Applying the same broad policy to all three may either leave sensitive data exposed or block normal operations.

AWS KMS keys control cryptographic operations and can be used by integrated services. With envelope encryption, a service uses a data key to encrypt the payload and protects that data key with a KMS key. Secrets Manager uses this pattern for each secret value. The KMS key does not directly encrypt the entire secret payload. This distinction helps explain why service permissions and KMS permissions both matter.

The AWS managed Secrets Manager key is suitable for common cases. A customer managed KMS key is useful when an organization needs key policy control, cross-account use, or a separately auditable key lifecycle. A customer managed key creates responsibilities. The secret reader must be allowed to retrieve the secret and use the key through the service. Key deletion or policy changes can make data unavailable. Changing a secret's key requires checking callers before retiring the prior key.

### Secret rotation and application behavior

Secrets Manager rotation updates the value in the secret and the credential in the database or service. Managed rotation is available for supported managed secrets. Other rotation patterns use a Lambda rotation function. The application still needs a safe retrieval and refresh pattern. It should fetch the current secret from the approved endpoint, avoid caching it longer than the operational design permits, and handle connection renewal without writing credentials to logs.

An AWS Config rule can evaluate whether secrets meet requirements such as having rotation enabled or using an approved KMS key. Evaluation and rotation are separate controls. A compliant configuration at one evaluation point does not establish that the last rotation succeeded recently enough. Select the rule that matches the control and monitor its result. Alert on failed rotation and missing evidence.

### Object retention and certificates

S3 Object Lock protects object versions using retention periods or legal holds. It works only with S3 Versioning. Governance mode permits specially authorized users to bypass retention, while compliance mode prevents deletion or shortening retention even by the account root user for the protected version during its retention period. A legal hold has no fixed expiry and must be explicitly removed. Select the mode based on the legal requirement and recovery objective, not as a generic substitute for backups.

A simple delete request against a protected object can create a delete marker rather than remove the protected version. Operators must distinguish the current key view from the retained version history. Retention protects specified versions; it does not prevent new versions from being written. Bucket policy, IAM, versioning, replication, and lifecycle processes still need review.

Certificates also belong in the protection design. AWS Certificate Manager can provision and manage certificates for supported integrated services. The service and Region must support the requested use. Certificate lifecycle automation reduces manual renewal work, but DNS validation, domain ownership, private key access, and deployment target remain important. Never copy a private key into an application repository merely to avoid configuring a supported integration.

| Requirement | Suitable mechanism | Key review question |
|---|---|---|
| Protect a secret value at rest | Secrets Manager with KMS encryption | Which workload may retrieve it and use its key? |
| Detect missing rotation configuration | AWS Config rule for Secrets Manager | Does the rule test the required rotation condition? |
| Retain an exact object version | S3 Object Lock retention or legal hold | Is the mode and duration legally approved? |
| Manage supported TLS certificates | AWS Certificate Manager integration | Is the service and Region supported? |
| Restrict data access | IAM, resource policies, and key policies | Are both data and cryptographic permissions scoped? |

## How it works in practice

The payroll team classifies database credentials as restricted operational data and signed monthly reports as regulated records. The credential is stored in Secrets Manager and encrypted with a customer managed KMS key because security requires a separate key policy and cross-account audit. The application role can retrieve only the named secret. The key policy permits the required use through Secrets Manager, while administrators who manage the key are separated from developers who deploy the application.

The team selects a rotation mechanism supported by its database integration. It first tests rotation in a staging environment with the same application connection behavior. The test verifies both the new secret version and a successful database connection after rotation. The team configures an alarm for rotation failure and a Config rule to identify secrets without required rotation. It confirms the rule is recording the intended resources and routes noncompliance to the secret owner.

For audit reports, the team creates a new S3 bucket with Versioning and Object Lock enabled. Compliance and records owners approve the retention period before deployment. The upload workflow applies retention to each report version and records the object version identifier in the audit manifest. Operators test normal listing, retrieval, lifecycle behavior, and attempted deletion in a nonproduction bucket. A simple delete marker is not mistaken for removal of the retained version.

If a report is under an active investigation without a known end date, an authorized records process applies a legal hold to that version. The legal hold is tracked separately from the retention period and has a named owner responsible for release. If a fixed retention rule is sufficient, use a retention period instead. Compliance mode is selected only when the organization must prevent deletion throughout the period, including by root. Governance mode is more flexible and may fit an operational recovery window where specially authorized override is accepted.

The change pipeline checks S3 versioning, Object Lock configuration, KMS key references, and bucket access policies against the classification standard. It checks that the deployment role cannot disable the key. A separate operations role handles planned key lifecycle work under change approval. Recovery drills verify that readers can decrypt data after policy changes and that retained versions remain available for the required interval.

For TLS certificates, the team requests a certificate through ACM for the application domain and validates domain ownership using the approved DNS process. The load balancer is configured to use the certificate through its supported integration. The deployment pipeline checks certificate status before shifting traffic. Private certificate material is not exported to build artifacts. Renewal alarms and ownership records route failures to the service team before an expiry affects users.

When a data protection finding arrives, responders identify the resource, classification, owner, and current application dependency before changing policy. A KMS deny or bucket lock can interrupt production as well as an attacker. Use a staged policy change, verify a read path, and retain an audited rollback plan where the retention control permits one. Object Lock compliance retention itself cannot be shortened as an ordinary rollback step.

:::predict A public production setting is detected, but its owner is unknown. Should automatic remediation run?
No. Confirm account, Region, resource and ownership, then use narrow approved remediation or route for review.
:::

:::warning Common pitfalls
- **Assuming encryption eliminates access risk.** Review the data policy and KMS policy as well as encryption status.
- **Rotating without testing consumers.** Validate database update and application reconnection together.
- **Confusing rotation enabled with rotation successful.** Monitor the last successful rotation and failures.
- **Treating a delete marker as erasure.** Inspect object versions and their retention metadata.
- **Using compliance mode for a reversible test.** Test governance-mode behavior or a nonproduction bucket before enforcing immutable retention.
- **Disabling or deleting a KMS key without inventory.** Identify encrypted data and service dependencies before key lifecycle changes.
:::

:::exam-lens Exam focus
- Explain envelope encryption and why KMS authorization accompanies secret retrieval.
- Select an appropriate Secrets Manager rotation and Config evaluation pattern.
- Compare S3 Object Lock governance, compliance, and legal hold controls.
- Identify the role of versioning in Object Lock protection.
- Use ACM integrations and managed renewal for supported certificate endpoints.
- Match data classification to access, retention, encryption, and recovery requirements.
:::

## Summary

- Data classification guides encryption, access, retention, and recovery choices.
- Secrets Manager uses KMS protected data keys and requires appropriate permissions.
- Rotation must update the target system and be observed for success.
- AWS Config can evaluate secret configuration but does not rotate the credential itself.
- S3 Object Lock protects versions and requires versioning.
- Choose retention mode deliberately and maintain an accountable owner for each control.
