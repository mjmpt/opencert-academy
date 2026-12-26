---
id: awsscs-l-006
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-detect-1.2
lang: en
title: Preserve log evidence and prove delivery integrity
summary: Build a defensible log archive by separating delivery, access, integrity
  validation, encryption, and retention controls.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/cloudtrail-log-file-validation-intro.html
  title: Validating CloudTrail log file integrity (AWS)
  checked: '2026-12-13'
  expect:
  - This file is called a digest file.
  - validate the integrity of CloudTrail log files
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lock.html
  title: Locking objects with S3 Object Lock (AWS)
  checked: '2026-12-13'
  expect:
  - write-once-read-many (WORM) model
  - retention period
- url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/encrypting-cloudtrail-log-files-with-aws-kms.html
  title: Encrypting CloudTrail log files with AWS KMS keys (SSE-KMS) (AWS)
  checked: '2026-12-13'
  expect:
  - SSE-KMS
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
A regulated payments team receives an audit finding: its central CloudTrail bucket contains years of events, but administrators with broad S3 permissions can delete objects, and no one can show whether delivered files changed after arrival. The team has a separate security account, an organization trail, and a retention policy approved by legal. The remediation must preserve evidence without making every incident response query wait on a specialist, and it must avoid breaking the trail's delivery when access controls are tightened.

The security lead separates the problem into distinct questions. Are events being generated and delivered? Can a reviewer detect alteration? Can an operator or compromised administrator remove retained evidence? Who can read the archive, and who can decrypt it? These controls overlap, but none proves all the others. A successful write proves delivery at that moment. Encryption protects confidentiality. Object retention constrains deletion. CloudTrail log file validation supplies integrity evidence for delivered CloudTrail log files and digest files. A defensible design states which control answers each question and tests the interactions before rollout.
:::

## What you need to know

### Delivery and integrity are different

CloudTrail can validate the integrity of log files delivered to S3. When validation is enabled for a trail, CloudTrail delivers digest files that reference log files and contain hashes used to detect changes or deletion. The digest chain lets an investigator validate files over a period, including whether the digest sequence is intact. This is evidence about the delivered files, not proof that every AWS service emitted every event a business expected. Event selectors, service behavior, permissions, trail configuration, and delivery health still matter.

A digest must be protected along with the log files it describes. If an attacker can remove both the log object and the relevant digest material, the archive cannot provide the same evidence. Restrict changes to trail configuration, bucket policy, lifecycle rules, encryption keys, and validation settings. Keep a record of the expected trail and its destination. Alert on delivery or configuration changes so an investigator can distinguish a quiet system from a broken pipeline.

### Retention must match the evidence requirement

Amazon S3 Object Lock provides a WORM model for objects. In governance mode, users with specific permissions can bypass retention; in compliance mode, a protected object cannot be overwritten or deleted during its retention period, including by the account root user. These modes have different operational consequences. Compliance mode should follow a deliberate legal and operational review because a mistaken retention period can make data unavailable for deletion even when policy changes.

Object Lock is not a substitute for access control, encryption, or integrity validation. It does not show that an object was created by the expected trail, and retention alone does not establish that its contents match an original. Conversely, validation can detect changes but does not stop someone with sufficient permissions from deleting an object. Use defense in depth: narrowly scoped writes, separate archive administration, retained objects, and digest validation.

### Encryption and access control have dependencies

CloudTrail can encrypt delivered log files with SSE-KMS using a customer managed KMS key. That choice adds a key policy and grants requirements to the delivery path and readers. If CloudTrail cannot use the key, delivery can fail. If investigators lack decrypt permission, they may see the object but not its contents. Treat key policy changes as part of log pipeline changes, and test delivery and retrieval with the actual roles.

The S3 bucket policy should allow the CloudTrail service to write only the expected account and trail paths, and should deny unencrypted writes where appropriate to the design. Avoid a broad principal that can overwrite or delete archive objects. Keep the trail administration role distinct from the archive reader role. CloudTrail's documentation describes required bucket permissions and policy examples; adapt them to the organization's account and prefix rather than copying a broad example without review.

### Choose controls by the failure they address

| Control | Primary question answered | Important limit |
|---|---|---|
| CloudTrail delivery status and alerts | Are log files arriving? | Arrival does not prove completeness of all expected activity |
| Log file validation | Do delivered files and digests pass integrity checks? | It detects integrity problems; it does not prevent deletion |
| S3 Object Lock | Can a retained object be removed or overwritten during retention? | It does not prove content origin or correctness |
| SSE-KMS | Who can decrypt archived log data? | Key access can block both delivery and investigation |
| Bucket and key policies | Which principals can write, read, change, or decrypt? | A policy error can break delivery or grant unintended access |

## How it works in practice

The security team first records the trail ARN, home Region, organization status, S3 bucket, prefix, validation setting, encryption key, and expected account coverage. It verifies the organization trail is configured to include the required Regions and that member account onboarding does not silently leave a gap. It then enables log file validation and confirms that digest files appear in the expected destination. The team documents who can alter the trail and who can change the bucket, lifecycle, Object Lock, and key policies.

For an integrity check, an authorized analyst uses the AWS CLI CloudTrail validation command over a bounded time range. The syntax accepts a trail ARN and optional start and end times. The analyst selects the correct trail and timeframe from the incident record, then reviews the command result rather than treating command execution itself as success:

```sh
aws cloudtrail validate-logs \
  --trail-arn arn:aws:cloudtrail:us-east-1:111122223333:trail/org-security \
  --start-time 2026-12-01T00:00:00Z \
  --end-time 2026-12-02T00:00:00Z
```

The actual ARN and timestamps must match the environment and investigation. Validation depends on the digest files being available. A missing digest or validation error is an investigation signal, not a reason to discard the evidence. Record the command, selected range, result, operator, and any missing files in the case record. For repeatability, automate bounded validation and alert on failures, while retaining a human review path for ambiguous periods.

Before enabling Object Lock on the production archive, the team tests the bucket configuration and intended retention with a nonproduction bucket. It chooses governance or compliance mode based on the legal requirement and documents the role that may bypass governance retention. It confirms the retention period against policy and tests that intended log delivery can create objects. It also checks whether lifecycle settings and replication behavior match the archive design. Retention design should be tested before evidence is placed under a long, irreversible period.

The key policy is tested from both sides. A representative trail delivery is checked after SSE-KMS is configured. An investigator role then lists and retrieves an authorized sample and decrypts it, while an unauthorized role is denied. A key administrator can administer the key without automatically receiving broad archive read rights, and an archive reader does not gain permission to modify the trail. The team records how it will handle key disablement, rotation, policy edits, and incident access so that a routine change cannot unexpectedly make historical evidence unreadable.

For operational monitoring, alarms cover delivery errors and changes to the trail, its S3 bucket policy, the KMS key policy, and retention configuration. A periodic exercise selects a sample interval, validates its CloudTrail files, retrieves a sample as an investigator, checks that the retention control applies, and confirms that the results are captured in the audit record. This proves the workflow across its dependencies, rather than only testing that a bucket exists.

:::predict The security bucket receives CloudTrail files, but broad S3 administrators can delete them and reviewers cannot demonstrate file integrity; which distinct controls should the team validate?
Confirm CloudTrail log file validation is enabled and digest files can be checked, use an approved retention control that constrains deletion, and review least-privilege S3 and KMS access. Test that trail delivery still succeeds after policy changes because integrity, retention, confidentiality, and delivery answer different risks.
:::

:::warning Common pitfalls
- **Treating validation as prevention.** Validation can reveal modification or missing material. It does not stop an authorized principal from deleting an object without retention protection. Add retention and restrictive permissions.
- **Treating retention as authenticity.** Object Lock preserves an object under its configured mode and period. Validate CloudTrail files and protect the process that configures the trail and archive.
- **Tightening bucket policy without testing delivery.** A condition or resource path that excludes the trail can stop new logs. Test with the real trail and monitor delivery status after changes.
- **Encrypting without testing the KMS path.** A key policy can block CloudTrail writes or responder reads. Verify both operations using the intended identities before rollout.
- **Assuming successful validation proves complete telemetry.** Validation checks delivered log integrity. Separately test event coverage, selectors, account and Region enrollment, and delivery health.
:::

:::exam-lens Exam focus
- Distinguish integrity validation, immutable retention, encryption, and access control by the risks each addresses.
- Select log archive controls that preserve evidence across accounts while keeping delivery functional.
- Identify how KMS key permissions affect both CloudTrail delivery and investigation.
- Explain why digest files and protected archive configuration matter to a later integrity review.
:::

## Summary

- CloudTrail log file validation uses digest files to check the integrity of delivered log files.
- Integrity validation detects changes; it does not prevent deletion.
- S3 Object Lock applies a WORM retention model with governance and compliance modes.
- SSE-KMS protects confidentiality but introduces key policy dependencies for writers and readers.
- Test delivery, validation, retention, retrieval, and alerting together before relying on the archive.
