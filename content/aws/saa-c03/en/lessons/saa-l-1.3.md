---
id: saa-l-1.3
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.3]
lang: en
title: "Encrypting data at rest: AWS KMS, key policies and storage encryption"
summary: "Choose an AWS-managed encryption configuration, verify application and key permissions, and rehearse data recovery."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/kms/latest/developerguide/key-policies.html
    title: "Key policies in AWS KMS"
    checked: 2026-12-23
    expect: ["key policy", "iam policies", "grants"]
  - url: https://docs.aws.amazon.com/kms/latest/developerguide/rotate-keys.html
    title: "Rotate AWS KMS keys"
    checked: 2026-12-23
    expect: ["key material", "logical resource"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/default-bucket-encryption.html
    title: "Configuring S3 default encryption"
    checked: 2026-12-23
    expect: ["existing objects", "sse-kms"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/UsingKMSEncryption.html
    title: "Using server-side encryption with AWS KMS keys in Amazon S3"
    checked: 2026-12-23
    expect: ["kms:generatedatakey", "kms:decrypt", "same region"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/s3api/get-bucket-encryption.html
    title: "AWS CLI reference: get-bucket-encryption"
    checked: 2026-12-23
    expect: ["bucketkeyenabled", "kmsmasterkeyid"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-encryption.html
    title: "Amazon EBS encryption"
    checked: 2026-12-23
    expect: ["snapshot", "aws kms"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/Overview.Encryption.html
    title: "Encrypting Amazon RDS resources"
    checked: 2026-12-23
    expect: ["snapshot", "kms key"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief The team can see the bucket but cannot open a training report
A finance team changes the default encryption for incoming report objects to an approved customer managed KMS key. Its read-only reconciliation job can still list object names, but it gets an access error when opening the new reports. The previous week's objects can still be opened. The ticket requires proof of the encryption used by new and old objects, the permissions for the job and the ability to restore a copy in the recovery account.
:::

## Define what the team needs to control

With server-side encryption, the AWS storage service encrypts and decrypts data as part of normal service operations. Amazon S3 encrypts new uploads by default using server-side encryption with S3 managed keys unless another supported configuration applies. If the requirement asks for control over who can use a specific KMS key and which usage is logged, consider an SSE-KMS configuration with a customer managed key. If the application needs to encrypt before uploading, that is a different client-side design and the application must own its key-management and recovery responsibilities. Choose the supported storage configuration from the policy requirement and operational workflow.

A KMS key policy is a primary control on who can administer and use a KMS key. IAM policies can provide access where the key policy enables their use. AWS services can use KMS grants for supported operations. Design different responsibilities for key administrators, storage administrators and the application identity. A reader needs the resources and actions required for its workflow. It does not need broad control over the key lifecycle. Record the approved key ARN and Region and which recovery account or role must be able to use it.

| Storage operation | Configuration to check | Evidence |
|---|---|---|
| Receive newly uploaded S3 reports with SSE-KMS | Bucket default and any request encryption settings | Actual encryption metadata for a synthetic new upload |
| Read an SSE-KMS object | S3 object access and KMS decryption permission for the used key | An authorized client successfully opens the object |
| Create an encrypted EBS snapshot and recover a volume | Volume and snapshot key settings, intended recovery permissions | A test volume restored and mounted in the approved environment |
| Recover an encrypted RDS backup | Snapshot encryption and the supported destination account and Region workflow | A restored database validated with a synthetic record |

## Investigate the storage permission and key permission separately

S3 object listing and retrieval are different actions. An identity can have permission to list a name while still failing to read the object. For an SSE-KMS object, check the exact object ARN and its key ARN. A download needs permission to retrieve the object and permission to use `kms:Decrypt` on its key. Uploading with SSE-KMS needs `kms:GenerateDataKey`. A multipart SSE-KMS upload has both the documented data key and decrypt requirements. Inspect which principal issues the request and verify its policies and the KMS key policy for the operation. Start with the narrow permissions required by the actual workflow.

Amazon S3 uses the KMS key in the bucket's Region. A configuration that supplies a default key does not change the key that was already used to encrypt old objects. If the team has copied or re-encrypted only a subset, two documents in the same bucket can have different key or encryption metadata. Compare a known object from before the change with a new synthetic upload. If the recovery team needs older objects too, include their encryption configuration and keys in the access review.

## Inspect encryption settings with the vendor example

The [AWS CLI get-bucket-encryption example](https://docs.aws.amazon.com/cli/latest/reference/s3api/get-bucket-encryption.html#examples) reads the server-side encryption configuration of a bucket. This adaptation restricts its output to encryption settings and the bucket key flag. Replace the illustrative bucket and Region with your sandbox values. The test caller must have permission to read the encryption configuration.

```bash
aws s3api get-bucket-encryption --region eu-west-1 \
  --bucket finance-reports-training \
  --query 'ServerSideEncryptionConfiguration.Rules[].{Algorithm:ApplyServerSideEncryptionByDefault.SSEAlgorithm,Key:ApplyServerSideEncryptionByDefault.KMSMasterKeyID,BucketKey:BucketKeyEnabled}' \
  --output json
```

The simulated output below projects an SSE-KMS bucket default. The ARN identifies an illustrative KMS key, with no secret key material. S3 object metadata is a distinct check. For a test object, use the authorized S3 object metadata operation or the object's Properties view to verify the encryption and key used by that stored object.

```json
[
  {
    "Algorithm": "aws:kms",
    "Key": "arn:aws:kms:eu-west-1:111122223333:key/11111111-2222-4333-8444-555555555555",
    "BucketKey": true
  }
]
```

When a transfer process needs to re-encrypt existing data, use a supported copy or re-encryption workflow and evaluate object versions, size, metadata and retention before making a change. Verify the new version and preserve any version that the recovery or retention policy requires. Repeat the test using synthetic objects and the intended reader role. Separate validation of who can read the stored test data from validation of encryption configuration.

## Prove the recovery and rotation paths

Key rotation changes the key material of a supported KMS key while preserving the logical key. AWS KMS retains the key material needed to decrypt data encrypted with earlier versions of that key. Changing an alias to a different key is a different operation. Older objects already associated with the previous key continue to need that key. Record which key IDs are still required by retained objects or snapshots before any removal or policy change. If an old key can no longer be used, a backup can exist without being readable by the approved recovery role.

For cross-account restoration, verify whether the storage service needs the source snapshot or object to be shared, copied or re-encrypted with a destination key and what the receiver needs on both keys. Use the vendor procedure for the specific storage service and key type. The recovery team should prove access by restoring an isolated synthetic sample using its own intended short-lived session. Confirm that it can mount a test volume or query the expected row while a different role remains outside the grant. Keep the application timeout and recovery timestamps with the result.

:::exam-lens Follow the required data through its storage and key policies
Check which key applies to each stored object, who can use it and which supported recovery procedure applies. Bucket defaults govern new operations under their documented rules. Rotation and a change to the selected key have different effects on existing ciphertext.
:::

## Verify encryption on the destination copy

In the recovery rehearsal, choose one training object encrypted under the primary key and follow it to the destination bucket. Record the approved recovery role, expected key ARN and object version. A bucket-level setting proves how new accepted uploads will be encrypted by default. Inspect the selected object's metadata separately to determine how that version was encrypted. Then read it with the role intended for recovery.

Test a second role that lacks access to the data. A successful read by a deployment administrator does not demonstrate that the recovery role has all required permissions. A denied read by an unrelated role supports the separation of duties. Save these results with the environment and time of the test. The next key or bucket policy change can then be checked against the same recovery evidence.
