---
id: sap-l-2.2
exam: sap-c03
exam_version: "exam guide for SAP-C03 (no version number or date shown on the guide pages read)"
objective_ids: [sap-2.2]
lang: en
title: "Encryption and key management with AWS KMS: keys, grants and envelope encryption"
summary: "KMS keys encrypt data keys, data keys encrypt data. Key policy plus IAM policy together decide decrypt access. Automatic rotation re-encrypts data keys without application changes. Disabling a key makes its data unavailable until re-enabled. Separate keys preserve environment and classification boundaries."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/kms/latest/developerguide/overview.html
    title: "AWS Key Management Service (AWS)"
    checked: 2026-12-10
    expect: ["aws key management service", "aws kms"]
  - url: https://docs.aws.amazon.com/kms/latest/developerguide/concepts.html
    title: "AWS KMS concepts (AWS)"
    checked: 2026-12-10
    expect: ["kms keys"]
  - url: https://docs.aws.amazon.com/cloudhsm/latest/userguide/overview.html
    title: "AWS CloudHSM (AWS)"
    checked: 2026-12-10
    expect: ["cloudhsm"]
  - url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/intro.html
    title: "What is AWS Secrets Manager (AWS)"
    checked: 2026-12-10
    expect: ["secrets manager"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A finance system stores cardholder adjacent tokens in RDS and files in S3. The default encryption setting exists on some resources but not others, the application team shares one KMS key across dev and production, and an auditor asks who can decrypt, how keys rotate, and what happens if a key is disabled during an incident. You need a key management design that separates environments, enforces least privilege on keys, and explains envelope encryption.
:::

## What you need to know

### KMS keys and the policies that control them

AWS KMS creates and controls cryptographic keys for envelope encryption and signing operations. A KMS key is identified by an ARN and a key ID, has a key policy that is the primary access control for the key, and is used through grants that delegate limited cryptographic operations to services and principals. AWS managed keys are created by services for a purpose. Customer managed keys give you control over policy, rotation, aliases and cross account sharing. A key in use cannot be deleted casually: scheduling key deletion and disabling a key are governed actions, and disabling a key makes data encrypted under it unavailable until re-enabled, which is an availability lever and a ransomware concern to guard accordingly.

Key policy design follows least privilege with an enablement statement for the account root so the key is never bricked by policy mistakes, then explicit grants per consuming service or role. Cross account use requires both the key policy and IAM policies allowing kms:Decrypt or the specific operation on the key. Grants are narrower than key policy statements and can carry constraints and retiring conditions, which suits service integrations such as RDS, EBS, S3 and Secrets Manager delegating encryption to KMS on your behalf. CloudTrail records every KMS call, so key usage is auditable, and KMS quotas and request rates must be considered for high volume encryption designs.

Incident behaviour around keys deserves rehearsal before an audit finds the gaps. Disabling a key protects data only when the response plan understands that every service using that key loses cryptographic access at once, including backups whose data keys were wrapped under it. The safer incident sequence isolates the affected principals through IAM and network controls first, preserves a known good key state for recovery, and only then considers key disablement with the data owner accepting the availability impact. Key deletion is stricter still: a key cannot be used during the pending deletion window, and after deletion the wrapped data keys under it are unrecoverable by design. Crypto shredding uses exactly that irreversibility for datasets whose retention ended, which is why key deletion authority belongs to a separate security role with approval and alarms. Grants also need lifecycle care, because a grant created for a migration can linger after the migration ends and quietly preserve decrypt paths nobody reviews. Periodic grant and key policy reviews through CloudTrail analysis close that loop.

### Envelope encryption and key separation

Envelope encryption encrypts data with a data key, then encrypts that data key with a KMS key. The data key never leaves the cryptographic boundary in plaintext except inside the calling service, and rotating or changing access to the master wraps requires re-encrypting only data keys rather than every object. S3, RDS, EBS and similar services implement envelope patterns for you when encryption at rest is enabled. Automatic key rotation for customer managed KMS keys creates new key material yearly and re-encrypts data keys, which reduces exposure window without application changes. Key policies, grants and CloudTrail together prove who could decrypt at any time.

Separation design mirrors account design. Use separate customer managed keys per environment and per data classification, with aliases that name purpose, so a dev key compromise cannot decrypt production tokens. A single shared key across environments collapses the boundary the auditor is testing. External keys through CloudHSM clusters or an external key store give dedicated hardware control, multi tenant isolation on a shared cluster, and customer custody properties that some regulations require, at operational cost for cluster management. The exam distinguishes AWS managed convenience, customer managed control, and CloudHSM custody, and expects candidates to match custody requirements to the option instead of defaulting to a shared default key.

### Encryption decisions across services

Encryption at rest answers are service specific. S3 buckets can use SSE-S3 with Amazon managed keys or SSE-KMS with customer managed keys for audit of key use and per key policy control, and bucket keys reduce KMS request cost at scale. RDS encryption is chosen at instance creation for a DB instance and copies inherit options with constraints. EBS volumes carry encryption settings from their source snapshots and AMIs. Secrets Manager encrypts secrets with KMS on rotation. The design records, per data store, the algorithm setting, the key identity, who can decrypt, and how key disablement would affect availability.

Encryption in transit is a separate layer: TLS for client connections, certificate validation, and disabling plaintext endpoints where policy requires. A resource encrypted at rest but readable over plaintext internal calls may still fail a compliance design. Key management also intersects backup: a restored snapshot needs a key available in the target account and Region, and cross account or cross Region copies require key grants and replication planning. These operational links are where professional answers gain marks, because a key choice that breaks restore or replication in another account is a failed design.

## How it works in practice

Create separate customer managed keys per environment and grant the finance service only the operations it needs. The command block creates a key, enables automatic rotation, and puts an alias on it.

```bash
aws kms create-key --description "finance-prod-data" --enable-key-rotation --region us-east-1
aws kms create-alias --alias-name alias/finance-prod --target-key-id 1234abcd-12ab-34cd-56ef-1234567890ab --region us-east-1
```

Step 1: inventory every data store, record its encryption mode, key owner and decrypt principals. Replace shared dev and production keys with per environment customer managed keys for the stores that hold sensitive data.

Step 2: write key policies with a root enablement statement, explicit decrypt grants for the finance service role only, and denies for key disable and schedule deletion outside the security account role. Add IAM policies on the caller side for cross account cases.

Step 3: enable automatic rotation, alias keys by purpose, and alarm on KMS AccessDenied spikes and on key policy changes. Test decryption service roles after every policy change in staging.

Step 4: rehearse the incident path. Disable the staging key in a game day, observe application behaviour and alarms, then re-enable and record the recovery steps so a production key incident is a procedure, not improvisation.

### Comparison

| Key option | Control you gain | Best fit |
| --- | --- | --- |
| AWS managed key | Least administration, service created | Default encryption where audit of key use is not required |
| Customer managed KMS key | Key policy, rotation, aliases, cross account grants | Regulated data needing provable decrypt control |
| CloudHSM cluster key | Dedicated hardware custody in your account | Custody mandates and custom key control |
| External key store | Externally held key material with KMS interface | Custody tied to an external HSM estate |
| Shared key across environments | Nothing useful | Avoid: collapses environment separation |

:::predict The application needs a private connection to an AWS service, and the change request proposes a new NAT gateway plus a public route. Which design should the reviewer evaluate?
Evaluate a service VPC endpoint first, because it can provide private service access without sending that traffic through an internet gateway or NAT path. Check whether the service and endpoint type support the required operations, then scope the endpoint policy and security group or route table to the application. Keep DNS resolution and endpoint reachability in the validation plan. A NAT gateway may still be needed for approved outbound destinations, but adding one does not make a public route necessary for the service connection. The review should verify effective routes, endpoint policy, security group rules and flow logs from the application subnet before approving the change.
:::

```oca-lab
{
  "id": "sap-c03-private-kms-access",
  "type": "branch",
  "title": "Keep KMS access private and narrowly authorized",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "An application needs to call AWS KMS from a private subnet. The change proposes a NAT gateway and a public route for that traffic. Which design should the reviewer approve?",
      "choices": [
        {
          "label": "Evaluate a KMS interface VPC endpoint, scope it to the application, and test the private name resolution and reachability.",
          "verdict": "best",
          "outcome": "The application can reach KMS through a private service path without adding a public route for those calls.",
          "explain": "An interface endpoint provides private connectivity to the supported service. Its endpoint policy and security group still need least-privilege scope, and the team should verify DNS and effective reachability.",
          "next": "second"
        },
        {
          "label": "Send KMS requests through the new NAT gateway and add a public route from the application subnet.",
          "verdict": "avoid",
          "outcome": "The KMS traffic would take the proposed egress path even though the requirement is private service access.",
          "explain": "A NAT gateway provides outbound connectivity; it does not make the path private. Review a KMS interface VPC endpoint and validate its private DNS, security group, endpoint policy, and route reachability instead."
        }
      ]
    },
    "second": {
      "prompt": "The endpoint is reachable, but the application role receives AccessDenied when it calls Decrypt on the production key. What should the key owner inspect?",
      "choices": [
        {
          "label": "Check the key policy and the role’s IAM authorization for the required operation on the specific key.",
          "verdict": "best",
          "outcome": "The review checks both the key-side control and the caller authorization for the denied operation.",
          "explain": "The key policy is the primary access control for a KMS key. For cross-account use, both the key policy and the caller’s IAM policy must allow the specific operation; broadening unrelated permissions would not diagnose this denial."
        },
        {
          "label": "Attach kms:* to the application role and retry without reviewing the key policy.",
          "verdict": "avoid",
          "outcome": "The role gains broad KMS permissions while the key-side denial may remain unchanged.",
          "explain": "A broad IAM action does not replace the key policy or explain which authorization check denied Decrypt. Inspect the exact key, operation, and caller policies before changing access."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Sharing one KMS key between development and production for sensitive data.
- Granting kms:* to application roles when only GenerateDataKey and Decrypt on one key are needed.
- Disabling a production key as a first ransomware response without understanding encryption unavailability effects.
- Encrypting at rest and ignoring plaintext in transit or over internal service calls.
- Creating cross account copies without planning key availability in the destination account.
:::

:::exam-lens Exam focus
- Use envelope encryption and let services generate data keys under KMS keys.
- Control keys with key policies and narrow grants per service role.
- Separate keys per environment and data classification, with rotation enabled.
- Match custody needs to managed, customer managed or CloudHSM options.
- Plan key availability for restore, replication and incident recovery paths.
:::

## Summary

- KMS keys encrypt data keys, data keys encrypt data.
- Key policy plus IAM policy together decide decrypt access.
- Automatic rotation re-encrypts data keys without application changes.
- Disabling a key makes its data unavailable until re-enabled.
- Separate keys preserve environment and classification boundaries.
