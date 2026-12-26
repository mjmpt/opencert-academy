---
id: gdp-l-027
exam: google-data-practitioner
exam_version: Associate Data Practitioner Certification Exam Guide v1.0
objective_ids:
- gdp-4.4
lang: en
title: Choose an encryption key model for governed data
summary: Compare Google-managed encryption with customer-managed key controls and operational duties.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/kms/docs/envelope-encryption
  title: Envelope encryption (Cloud Key Management Service)
  checked: '2026-12-13'
  expect:
  - envelope encryption
  - The KEK never leaves Cloud KMS
- url: https://docs.cloud.google.com/storage/docs/encryption/default-keys?hl=en
  title: Standard Cloud Storage encryption
  checked: '2026-12-13'
  expect:
  - Cloud Storage always encrypts your data
  - There is no setup or configuration required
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
A regional health network is moving daily appointment extracts into Cloud Storage. The security team requires encryption at rest today and asks whether it must operate encryption keys itself. The data platform lead must meet the control while keeping recovery and access operations supportable.
:::

## What you need to know

:::predict The security ticket requires encryption at rest but assigns no key custodian; the service's default encryption is enabled, while a proposed customer-managed key has no tested restore or workload permission. Which design should the reviewer accept now?
Accept the default encryption as meeting the stated at-rest requirement while the team clarifies whether customer key lifecycle control is required. Do not approve the untested customer-managed key configuration until its supported location, workload permission, and restore path are validated.
:::

### Start with the protection boundary
Encryption makes stored or transmitted data unreadable without the required cryptographic key material. Google Cloud encrypts customer content stored at rest by default. This baseline does not require an application change or a key administrator to rotate Google-managed keys. For Cloud Storage, server-side encryption occurs before data is written to disk, and authorized reads are decrypted automatically. That protects physical storage media and supports a sound baseline, but it does not decide which analysts may read a bucket or a BigQuery column. IAM and data access controls still matter.

A key-management choice is a governance choice as well as a cryptographic one. Ask who may administer keys, who may use them, which workloads depend on them, and what happens if key use is disabled. A key policy that is stricter than the data access policy can stop an otherwise authorized service from decrypting data. The service account needs the documented key-use permission, while key administrators should not automatically receive business-data access.

### Compare managed and customer-controlled keys
Google-managed encryption keys are suitable when the requirement is encryption at rest and the organization does not need to control key lifecycle. They reduce operational work. Customer-managed encryption keys (CMEK) use Cloud Key Management Service (Cloud KMS) keys for supported services. The organization controls key permissions, rotation schedules, and lifecycle. This gives a clearer separation of duties and a customer-controlled key-disable path. It also introduces dependencies: the resource must be configured for CMEK, the key must be in a compatible location, and the service must be allowed to use it.

Customer-supplied encryption keys (CSEK) are a different model for supported products. The customer supplies key material with requests. This can fit narrow integrations, but key custody and availability become direct operational responsibilities. Do not select CSEK merely because the phrase “customer-supplied” sounds more controlled. Evaluate the documented service support and the system that securely retains the key. If a key is lost, the provider cannot reconstruct it for you.

### Understand envelope encryption
Cloud KMS documentation describes envelope encryption as encrypting a key with another key. A data encryption key (DEK) encrypts the data. A key encryption key (KEK) wraps the DEK. With Cloud KMS, the KEK remains in the service. In the application-managed pattern, the application stores ciphertext and the wrapped DEK, then asks Cloud KMS to unwrap the DEK when needed. Never persist a plaintext DEK alongside the encrypted data.

For an integrated CMEK service, the service handles much of this mechanics. The customer configures which Cloud KMS key protects the service resource, then grants the service identity the necessary use permission. That is different from application-layer encryption, where the application encrypts bytes before writing them. Application-layer encryption can protect data in products without CMEK integration, but it requires deliberate design for key access, rotation, indexing, and recovery. It may also prevent server-side query or transformation features from seeing plaintext fields.

### Rotation is not recovery
A rotation schedule creates new key versions for future cryptographic operations. It does not by itself rewrite every old object with the newest version. Existing ciphertext remains dependent on the key version that protected it. Retaining key versions needed for decryption is therefore part of retention and recovery planning. Disabling or destroying a key version can make dependent data unavailable. A key rotation ticket should identify affected services, old-version retention, restore tests, and rollback steps.

Key access logs and IAM policy reviews are useful governance evidence. Separate key administrators from data users where the organization requires separation. Grant a workload identity only the required key-use role on the relevant key. A broad project-level grant may allow unrelated workloads to use keys. Review access after service migrations and account changes, and test that production services can still read representative objects before declaring a key-policy change complete.

## How it works in practice

The health network chooses a supported CMEK configuration for its regulated bucket. The team first inventories bucket location, object writers, readers, retention needs, and restore procedures. It creates or selects a Cloud KMS key in a compatible location, then grants the storage service identity the key-use permission required by the service documentation. A platform administrator can manage the key policy; a data analyst receives only the data permissions needed for approved work.

Before changing production, test with a non-production bucket. Upload a harmless sample object, confirm the configured encryption key metadata, read it as the intended workload, and verify that an unauthorized identity cannot use the key. Record which key version is active and which earlier versions must remain available for retained objects. A scheduled rotation does not remove the need to preserve decryptability for existing objects.

The change ticket should name a recovery owner and an escalation path if key access fails. Test a restore using the same identities and key policy expected in production. Do not disable or destroy a key version as a cleanup shortcut. Confirm dependencies and retention requirements first. If the requirement only says “encrypt at rest,” the default service-managed encryption may already meet it; do not add customer key operations without a control requirement or operating model.

| Choice | What it controls | Best fit |
| --- | --- | --- |
| Google-managed encryption | At-rest protection with service-managed keys | Baseline when customer key lifecycle control is not required |
| CMEK with Cloud KMS | Customer permissions, rotation, and lifecycle for supported resources | Separation of duties or explicit key-control requirement |
| Application-layer envelope encryption | Application encrypts data with a DEK wrapped by a KEK | Data path without suitable integrated CMEK, when application complexity is acceptable |

:::warning Common pitfalls
- **Equating encryption with authorization.** Keep IAM and data permissions narrow even when storage encryption is enabled.
- **Assuming CMEK encrypts every product.** Confirm the specific service and resource support CMEK.
- **Treating rotation as re-encryption.** Preserve key versions needed to decrypt retained data.
- **Granting broad key permissions.** Scope key-use access to the workload that needs it.
- **Ignoring key loss or disablement.** Include key availability in restore and incident procedures.
:::

:::exam-lens Exam focus
- Distinguish default at-rest encryption from customer-controlled key management.
- Explain the roles of a DEK and KEK in envelope encryption.
- Match key custody requirements to a supported key option and operational owner.
- Distinguish encryption in transit from controls on stored data access.
- Select column-level or row-level controls according to the data boundary.
:::

## Summary

```oca-lab
{
  "id": "gdp027-key-control-branch",
  "type": "branch",
  "title": "Review a key management change",
  "start": "requirement",
  "nodes": {
    "requirement": {
      "prompt": "A service already encrypts stored data. A new ticket says only that encryption at rest is required and proposes CMEK without naming a key administrator. What should the reviewer do first?",
      "choices": [
        {"label": "Confirm whether customer control of key lifecycle is a requirement and identify an operating owner", "verdict": "best", "outcome": "The team can choose a supported model with a clear responsibility boundary.", "explain": "Default at-rest encryption may satisfy the current statement. CMEK adds permissions and lifecycle duties, so clarify the control requirement and ownership before designing the change.", "next": "restore"},
        {"label": "Approve CMEK because customer-managed keys are always required for encryption at rest", "verdict": "avoid", "outcome": "The proposal adds key operations without evidence that the requirement calls for them.", "explain": "The service already encrypts at rest. Customer management is an additional control model, not a prerequisite implied by the ticket as written."}
      ]
    },
    "restore": {
      "prompt": "The owner confirms CMEK is required for separation of duties. The workload identity lacks key-use permission and the restore path has not been tested. What is the release decision?",
      "choices": [
        {"label": "Proceed with the rotation schedule and resolve restore access after deployment", "verdict": "avoid", "outcome": "The change can strand the service if the key dependency blocks reads.", "explain": "Rotation planning does not supply the workload permission or prove that retained data can be decrypted. Close those access and recovery checks before production use."},
        {"label": "Validate supported key location, grant scoped workload use, and test restore before deployment", "verdict": "best", "outcome": "The customer-controlled model has an evidenced operational path.", "explain": "The resource, key, and service identity must work together. A representative restore verifies that the permissions and retained key versions support recovery."}
      ]
    }
  }
}
```

- Google Cloud encrypts stored customer content by default; supported services can add CMEK control.
- Envelope encryption uses a DEK for data and a KEK to protect that DEK.
- Key availability and permissions are part of recovery planning.
- TLS protects network transfer, while IAM and BigQuery controls govern access to data.
- Minimize sensitive fields and test the actual identity used by analytical tools.
