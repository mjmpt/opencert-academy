---
id: dva3-l-2.2
exam: dva-c03
exam_version: "DVA-C03, in use beginning 2026-12-01"
objective_ids: [dva3-2.2]
lang: en
title: "AWS KMS: keys, envelope encryption and key policies"
summary: KMS key types, key policies and grants, the Encrypt and GenerateDataKey calls, envelope encryption, encryption context and rotation.
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/kms/latest/developerguide/concepts.html
    title: "AWS Key Management Service concepts"
    checked: 2026-12-13
    expect: ["kms key", "data key"]
  - url: https://docs.aws.amazon.com/kms/latest/developerguide/kms-cryptography.html
    title: "Cryptographic details of AWS KMS"
    checked: 2026-12-13
    expect: ["envelope encryption"]
  - url: https://docs.aws.amazon.com/kms/latest/APIReference/API_Encrypt.html
    title: "Encrypt (AWS KMS API reference)"
    checked: 2026-12-13
    expect: ["4,096 bytes"]
  - url: https://docs.aws.amazon.com/kms/latest/developerguide/key-policies.html
    title: "Key policies in AWS KMS"
    checked: 2026-12-13
    expect: ["key policy"]
  - url: https://docs.aws.amazon.com/kms/latest/developerguide/encrypt_context.html
    title: "Encryption context (AWS KMS)"
    checked: 2026-12-13
    expect: ["encryption context"]
  - url: https://docs.aws.amazon.com/kms/latest/developerguide/rotate-keys.html
    title: "Rotating AWS KMS keys"
    checked: 2026-12-13
    expect: ["rotation period"]
  - url: https://docs.aws.amazon.com/acm/latest/userguide/acm-overview.html
    title: "What is AWS Certificate Manager?"
    checked: 2026-12-13
    expect: ["creating, storing, and renewing", "regional resources"]
  - url: https://docs.aws.amazon.com/privateca/latest/userguide/PcaWelcome.html
    title: "What is AWS Private CA?"
    checked: 2026-12-13
    expect: ["private certificate authority", "private CAs"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/ec2-key-pairs.html
    title: "Amazon EC2 key pairs and Amazon EC2 instances"
    checked: 2026-12-13
    expect: ["private key", "no way to recover a private key"]
  - url: https://docs.aws.amazon.com/kms/latest/developerguide/infrastructure-security.html
    title: "Infrastructure security in AWS Key Management Service"
    checked: 2026-12-13
    expect: ["requires TLS 1.2", "recommends TLS 1.3"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/UsingEncryptionInTransit.html
    title: "Protecting data in transit with encryption (Amazon S3)"
    checked: 2026-12-13
    expect: ["HTTP transmits data in plain text", "aws:SecureTransport"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/UsingClientSideEncryption.html
    title: "Protecting data by using client-side encryption (Amazon S3)"
    checked: 2026-12-13
    expect: ["encrypting your data locally", "Amazon S3 receives your objects already encrypted"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/UsingEncryption.html
    title: "Protecting data with encryption (Amazon S3)"
    checked: 2026-12-13
    expect: ["Server-side encryption", "encrypts your objects before saving them"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Decryption fails after key policy omits the application role
A health-tech application stores patient documents in S3 and a few small tokens in DynamoDB. The auditor asks three questions: who can decrypt this data, can you prove each decryption was by an authorized service, and what happens when a key is rotated? A developer tried to encrypt a 2 MB file by calling the KMS `Encrypt` API directly and got an error. You will learn how KMS keys work, why large data needs envelope encryption, and how key policies decide access.
:::

## Use AWS KMS keys, envelope encryption, and key policies

### KMS keys

AWS Key Management Service (KMS) creates and controls cryptographic keys. The main resource is the **KMS key** (formerly called customer master key, CMK). The key material never leaves KMS unencrypted: you send data to KMS to encrypt or decrypt it and KMS checks permissions and logs the call in CloudTrail.

| Kind | Who manages | Notes |
|---|---|---|
| **AWS owned keys** | AWS, shared across accounts | Invisible to you, free, no audit control |
| **AWS managed keys** (`aws/s3`, `aws/dynamodb`) | AWS, in your account | Created by a service when you first use encryption, rotated by AWS on a fixed schedule, key policy not editable |
| **Customer managed keys** | You | You control the key policy, rotation, enable and disable, aliases and deletion. Small monthly cost plus request charges |

Key types: **symmetric** (AES-256-GCM, the default, used by most services, one key for encrypt and decrypt) and **asymmetric** (RSA or elliptic-curve key pairs for sign and verify or encrypt outside AWS, where the public key can be downloaded). Keys can also be **HMAC** keys. You refer to a key by its ARN, key id or an **alias** (`alias/app-data`), and an alias lets you swap the underlying key without changing code.

### Direct encryption and the 4 KB limit

For a **symmetric KMS key**, the `Encrypt` operation accepts up to **4,096 bytes** of plaintext. Asymmetric keys have different size limits based on the key type and algorithm. For larger data, use an appropriate client-side or service-side encryption approach. Envelope encryption with `GenerateDataKey` is one common pattern, and AWS services such as S3 can perform server-side encryption for you.

### Envelope encryption

**Envelope encryption** encrypts your data with a **data key** and then encrypts that data key with a KMS key. Steps:

1. Call `GenerateDataKey` with the KMS key id. KMS returns the data key **twice**: a **plaintext** copy and a copy **encrypted under the KMS key**.
2. Encrypt your data locally with the plaintext data key (for example AES-256).
3. **Discard** the plaintext key from memory. Store the **encrypted data key** next to the ciphertext.
4. To decrypt: send the encrypted data key to `Decrypt`, receive the plaintext key, decrypt the data locally.

Why it matters: the large data never travels to KMS, performance is good, each object can have its own key, and only the small key is ever protected by KMS. AWS services do this for you (S3 SSE-KMS, EBS, RDS, DynamoDB). The **AWS Encryption SDK** and the AWS Database Encryption SDK implement it in your application. `GenerateDataKeyWithoutPlaintext` returns only the encrypted copy, for keys you will need later.

### Key policies and access control

Every KMS key has exactly one **key policy**, a resource-based policy. Access to a KMS key is controlled **primarily by the key policy**. IAM policies can grant KMS permissions **only if the key policy allows it**, usually through a statement that gives the account root principal access (this enables IAM policies to take effect). A statement with the specific principals is the stricter approach. Therefore a role with `kms:Decrypt` in its IAM policy still fails with `AccessDeniedException` if the key policy does not allow the account or role to use IAM policies, or does not name it. Typical separation of duties: key administrators (create, rotate, disable) are different from key users (`Encrypt`, `Decrypt`, `GenerateDataKey`).

**Grants** are a programmatic, temporary, narrow way to delegate use of a key to a principal (AWS services use grants, for example EBS attaching an encrypted volume). A grant can be retired or revoked.

**Condition keys** such as `kms:ViaService` (the key can be used only through a given service, such as S3 in a Region) and `kms:EncryptionContext:*` restrict usage.

### Encryption context

An **encryption context** is a set of non-secret key-value pairs you pass on `Encrypt` and `Decrypt`. It is bound cryptographically to the ciphertext (as additional authenticated data), so decryption fails unless the **same** context is provided. It appears in CloudTrail logs and can be used in policy conditions. Use it to tie ciphertext to its purpose, for example `{"tenant":"acme","table":"patients"}`, so a ciphertext copied from one record or tenant cannot be decrypted for another.

### Rotation, disabling and deletion

- **Automatic rotation** of a customer managed symmetric key creates new key material on a schedule (the rotation period, a year by default and configurable) while keeping the same key id and ARN. Old material is kept to decrypt older data, so you do **not** re-encrypt. **On-demand rotation** is also available. AWS managed keys rotate automatically on AWS's schedule.
- Asymmetric keys, HMAC keys and keys with imported material do not support automatic rotation.
- **Disabling** a key blocks use immediately and is reversible. **Deletion** is scheduled with a waiting period of 7 to 30 days, and is irreversible after that, so all data under that key becomes unreadable. Use disable first.

### Multi-Region keys

Multi-Region keys have the same key id and material in several Regions, so data encrypted in one Region can be decrypted in another (global tables, disaster recovery). They are managed as primary and replica keys.

### Certificates for application endpoints

AWS Certificate Manager (ACM) requests, stores, and renews public or private certificates for integrated AWS services. An ACM public certificate is regional. For CloudFront, request or import it in US East (N. Virginia). Use AWS Private CA when the organization needs private X.509 certificates, such as for internal services or device identity. A developer should identify the endpoint service and Region before requesting a certificate, then ensure the certificate names match the endpoint names.

- Public application endpoint -> ACM public certificate -> integrated AWS service
- Internal service or device -> AWS Private CA -> private X.509 certificate

- **Throttling on high-volume direct KMS calls.** Cache data keys, or use S3 Bucket Keys for SSE-KMS, to cut request volume.

### Generate and protect development SSH keys

For a development connection, generate a key pair locally and share only its public key. Treat the private key as a credential. Do not commit it, paste it into tickets, or copy it into application code. EC2 stores the public key on a Linux instance at launch; AWS does not retain the private key, so it cannot be recovered if it is lost. For managed access, compare SSH key pairs with Systems Manager Session Manager.

```bash
ssh-keygen -t ed25519 -f ./dev-test-key
```

### Choose client-side or server-side encryption

With server-side encryption, Amazon S3 receives the object and encrypts it at the destination before writing it to storage. The service decrypts it on an authorized read. SSE-S3 is the default for new objects; SSE-KMS adds KMS key policy and IAM controls. Choose this when S3-managed object handling and its access controls fit the data policy. With client-side encryption, the application encrypts data before sending it to S3. S3 receives ciphertext and does not perform that encryption or decryption. Choose it when the application must control encryption before upload and can protect the client key workflow. The S3 Encryption Client can handle object encryption as part of PutObject and GetObject. The two approaches can be combined.

### Encrypt data in transit

Encryption at rest does not protect a request sent over an unencrypted connection. AWS KMS requires TLS 1.2 and recommends TLS 1.3. For S3, send data using HTTPS, which protects the connection with TLS. A bucket policy can deny requests when the `aws:SecureTransport` condition is false. Use HTTPS/TLS for both upload and download paths, and treat this separately from SSE-KMS or client-side encryption.

```oca-lab
{
  "id": "dva3-l-2-2-kms-policy",
  "type": "policy",
  "title": "AWS KMS key access and envelope encryption check",
  "prompt": "Configure the minimum rules so app_role can generate data keys and decrypt, while denying unauthorized key deletion by app_role.",
  "trademark": "Browser simulation based on AWS documentation. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with AWS.",
  "rules": [
    {
      "id": "allow-app-gen-datakey",
      "effect": "ALLOW",
      "subject": "app_role",
      "action": "kms:GenerateDataKey",
      "resource": "arn:aws:kms:us-east-1:111122223333:key/orders-cmk",
      "enabled": true
    },
    {
      "id": "allow-app-decrypt",
      "effect": "ALLOW",
      "subject": "app_role",
      "action": "kms:Decrypt",
      "resource": "arn:aws:kms:us-east-1:111122223333:key/orders-cmk",
      "enabled": false
    },
    {
      "id": "deny-app-schedule-delete",
      "effect": "DENY",
      "subject": "app_role",
      "action": "kms:ScheduleKeyDeletion",
      "resource": "arn:aws:kms:us-east-1:111122223333:key/orders-cmk",
      "enabled": false
    }
  ],
  "requests": [
    {
      "label": "app_role calls kms:GenerateDataKey",
      "subject": "app_role",
      "action": "kms:GenerateDataKey",
      "resource": "arn:aws:kms:us-east-1:111122223333:key/orders-cmk",
      "expect": "ALLOW",
      "explain": "Generating data keys enables local envelope encryption."
    },
    {
      "label": "app_role calls kms:Decrypt",
      "subject": "app_role",
      "action": "kms:Decrypt",
      "resource": "arn:aws:kms:us-east-1:111122223333:key/orders-cmk",
      "expect": "ALLOW",
      "explain": "Enable allow-app-decrypt so the app can unwrap encrypted data keys."
    },
    {
      "label": "app_role attempts kms:ScheduleKeyDeletion",
      "subject": "app_role",
      "action": "kms:ScheduleKeyDeletion",
      "resource": "arn:aws:kms:us-east-1:111122223333:key/orders-cmk",
      "expect": "DENY",
      "explain": "Application roles must never schedule deletion of their encryption key."
    }
  ]
}
```

## Separate data key generation from master key permissions

Create a customer managed key and an alias, then use it with the CLI v2:

```bash
KEY=$(aws kms create-key --description "patient docs" \
  --query KeyMetadata.KeyId --output text)
aws kms create-alias --alias-name alias/patient-docs --target-key-id "$KEY"
aws kms enable-key-rotation --key-id "$KEY"

# small secret, direct encrypt (max 4,096 bytes)
aws kms encrypt --key-id alias/patient-docs \
  --plaintext fileb://token.txt \
  --encryption-context tenant=acme \
  --query CiphertextBlob --output text | base64 --decode > token.enc
```

Envelope encryption for a large file in Python, using `cryptography` for the local AES step:

```python
import os, boto3
from cryptography.hazmat.primitives.ciphers.aead import AESGCM

kms = boto3.client("kms")
ctx = {"tenant": "acme", "doc": "contract-7"}

# encrypt
dk = kms.generate_data_key(KeyId="alias/patient-docs", KeySpec="AES_256",
                           EncryptionContext=ctx)
nonce = os.urandom(12)
ciphertext = AESGCM(dk["Plaintext"]).encrypt(nonce, open("big.pdf", "rb").read(), None)
blob = {"edk": dk["CiphertextBlob"], "nonce": nonce, "data": ciphertext}
del dk["Plaintext"]                                   # drop the plaintext key

# decrypt
key = kms.decrypt(CiphertextBlob=blob["edk"], EncryptionContext=ctx)["Plaintext"]
plain = AESGCM(key).decrypt(blob["nonce"], blob["data"], None)
```

If the second `decrypt` call uses a different `EncryptionContext`, KMS refuses it with `InvalidCiphertextException`. The key policy statement for the application role, limited to S3 use:

```json
{
  "Sid": "AllowAppUse",
  "Effect": "Allow",
  "Principal": {"AWS": "arn:aws:iam::111122223333:role/patient-api"},
  "Action": ["kms:Decrypt", "kms:GenerateDataKey"],
  "Resource": "*",
  "Condition": {"StringEquals": {"kms:ViaService": "s3.eu-west-1.amazonaws.com"}}
}
```

The auditor's answers: who can decrypt is visible in the key policy plus IAM, each call is logged in CloudTrail with the principal and the encryption context, and rotation changes only the key material, so nothing is re-encrypted.

:::predict How does envelope encryption handle a 50 MB file using AWS KMS?
KMS generates a data key, the application encrypts the file locally with the plaintext data key, stores the encrypted data key with the ciphertext, and discards the plaintext key.
:::

:::warning Avoid passing payloads larger than 4 KB directly to KMS Encrypt
- **Treating the 4,096-byte limit as universal.** It applies to symmetric KMS keys. Check the documented limit for an asymmetric key and algorithm. For large objects, choose service-side encryption or an application encryption library. Envelope encryption with `GenerateDataKey` is one option.
- **Keeping the plaintext data key.** Use it, then discard it. Store only the encrypted key.
- **IAM allows, but the key policy does not.** KMS evaluates the key policy first. Add the principal or the root statement.
- **Deleting a key that still protects data.** Data becomes unrecoverable. Disable first, wait, then delete.
- **Different encryption context at decrypt time.** It fails by design. Store or reconstruct the same context.
- **Expecting rotation to re-encrypt data.** It does not. Old material stays available for decryption.
:::

:::exam-lens Evaluate KMS key policies together with IAM policies
- Choose between AWS owned, AWS managed and customer managed keys from control and audit needs.
- Explain envelope encryption and when `GenerateDataKey` is a suitable choice for application-managed data keys.
- Diagnose `AccessDeniedException` between IAM policy and key policy.
- Use encryption context to bind ciphertext to a purpose, and rotation, disable and scheduled deletion correctly.
- Use `kms:ViaService` and grants to limit key use.

Key takeaways:

- KMS keeps key material inside the service. Customer managed keys give the most control.
- For symmetric KMS keys, `Encrypt` accepts up to 4,096 bytes. Larger objects need an appropriate design, such as service-side encryption or application-managed envelope encryption.
- The key policy is the primary access control and must allow IAM-based access where used.
- Encryption context adds authenticated, logged metadata that must match on decrypt.
- Rotation keeps the key id and old material. Deletion has a waiting period of 7 to 30 days.
:::
