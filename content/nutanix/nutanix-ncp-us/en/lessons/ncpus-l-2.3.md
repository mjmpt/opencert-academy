---
id: ncpus-l-2.3
exam: nutanix-ncp-us
exam_version: "NCP-US 7.5"
objective_ids: [ncpus-2.3]
lang: en
title: "Configure Nutanix Objects"
summary: "Create and secure S3 buckets, configure IAM access policies, enable WORM immutability, versioning, tagging, and lifecycle rules on Nutanix Objects."
scenario: "A compliance team requires immutable retention for financial audit logs stored in Nutanix Objects, while a backup team needs lifecycle expiration and bucket isolation for nightly jobs. You must configure buckets, access keys, WORM, versioning, and lifecycle rules."
origin: ai-draft
sources:
  - url: https://www.nutanix.com/products/objects
    title: "Nutanix Objects Storage"
    checked: 2026-12-18
    expect: ["write-once read-many (worm) policies", "fips 140-2 compliance", "object versioning for deeper storage protection"]
  - url: https://www.nutanix.com/library/datasheets/nus
    title: "Nutanix Unified Storage (NUS) datasheet"
    checked: 2026-12-18
    expect: ["geo-federated global namespaces", "consolidates file, object, and block storage", "nutanix unified storage has two licenses: starter and pro"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
Your finance and backup teams share a newly deployed Nutanix Objects store. Finance must retain seven years of audit exports in an immutable state so neither accidental deletion nor malicious credentials can alter records. Meanwhile, the backup team stores nightly archives that should expire automatically after 90 days to control disk usage. A security audit ticket asks you to separate both workloads into dedicated buckets, apply least-privilege IAM and access keys, configure Write-Once Read-Many (WORM) retention, turn on versioning, and document object tagging conventions.
:::

## What you need to know

### Buckets, namespaces, and organization

In Nutanix Objects, data lives inside **buckets** exposed under the object store's S3-compatible namespace. Unlike traditional file systems with deeply nested directories and POSIX/NTFS ACL trees, object storage organizes flat objects inside buckets identified by unique keys. Metadata goes directly with each object, so applications can filter, search, and classify records without an external indexing database.

Create separate buckets per workload, environment, or retention requirement. Mixing immutable audit archives with short-lived temporary exports in one bucket creates conflicting lifecycle rules and overly broad access permissions.

### Identity, IAM access policies, and keys

Access to Nutanix Objects follows least-privilege access control through user identities and **access keys**:

- **Directory and local users:** Users can come from Active Directory, LDAP, or local IAM records depending on your authentication setup.
- **Access keys and secret keys:** Applications and backup software authenticate to the Amazon S3 REST API with generated key pairs. Treat secret keys like passwords, store them in a vault, and rotate them regularly.
- **Bucket policies and sharing:** Grant read-only, write-only, or read/write permissions per bucket rather than handing out administrator credentials to every application team.

### WORM immutability and compliance

For regulatory retention and ransomware defense, Nutanix Objects supports **Write-Once Read-Many (WORM)** policies. When WORM is enabled on a bucket with a retention period, objects written into that bucket cannot be overwritten or deleted until the retention timer expires. Even privileged administrators cannot prematurely destroy locked objects under strict compliance settings.

Pair WORM with integrated encryption supporting **FIPS 140-2 compliance** to protect data at rest for regulated finance, healthcare, and public-sector workloads. Confirm the exact retention duration with legal or compliance stakeholders before enabling WORM, because shortening a locked retention policy is intentionally prevented.

### Versioning and tagging

Two features strengthen day-to-day data governance on Objects buckets:

- **Object versioning:** Keeps prior copies of an object whenever it is overwritten or deleted. If a script writes corrupted output or deletes a critical key by mistake, administrators can recover the previous version immediately without restoring from offline tape.
- **Object tagging:** Attaches key-value metadata labels (for example, `department=finance`, `retention=7y`, `env=prod`) directly to objects. Tags help teams track ownership, apply compliance policies, and drive lifecycle automation.

### Lifecycle policies and expiration

Without automated cleanup, object buckets grow indefinitely. Lifecycle policies automate transitions and expiration:

- **Expiration rules:** Delete current or non-current object versions after a defined number of days (for example, expiring nightly backup chunks older than 90 days or cleaning up incomplete multipart uploads).
- **Version hygiene:** Combine versioning with non-current version expiration so overwritten test files do not consume unlimited space.
- **Geo-federation awareness:** On multi-site deployments, Nutanix Unified Storage supports Geo-Federated Global Namespaces managed through Nutanix Central with granular IAM-based access controls.

| Configuration feature | Main purpose | Key operational guardrail |
|---|---|---|
| Separate buckets | Isolates retention, quotas, and permissions | Never mix prod audit logs with scratch data |
| Access keys / IAM | Authenticates S3 REST API clients | Use least-privilege per bucket and rotate keys |
| WORM policy | Prevents overwrite or deletion until expiry | Confirm retention length before locking |
| FIPS 140-2 encryption | Protects stored objects at rest | Verify key management and compliance audit rules |
| Object versioning | Preserves prior versions on overwrite/delete | Pair with non-current expiration rules |
| Tagging and lifecycle | Automates classification and expiration | Test rules against non-critical prefixes first |

## How it works in practice

To fulfill the finance and backup configuration ticket cleanly, follow this workflow in Prism Central:

1. **Create dedicated service users:** Create or import separate identities for the finance export pipeline and the backup appliance (for example, `svc-fin-audit` and `svc-backup-prod`).
2. **Generate access keys:** Generate unique access key and secret key pairs for each service user and deliver them through your organization's approved secret manager.
3. **Create the finance audit bucket:** Name the bucket following organizational naming standards (for example, `fin-audit-immutable`). Enable **versioning** and **WORM** with the approved 7-year retention period after written sign-off from compliance.
4. **Create the backup bucket:** Create a second bucket (for example, `prod-nightly-backups`). Enable versioning if needed for short-term rollback, and omit WORM if the backup software manages its own retention pruning (or align WORM strictly with the backup tool's immutability mode).
5. **Apply bucket permissions:** Grant `svc-fin-audit` read/write access exclusively to `fin-audit-immutable`, and grant `svc-backup-prod` read/write access exclusively to `prod-nightly-backups`.
6. **Configure lifecycle policies:** On `prod-nightly-backups`, create a lifecycle rule to expire objects older than 90 days and abort incomplete multipart uploads after 7 days. On `fin-audit-immutable`, apply non-current cleanup only where compliant with WORM retention.
7. **Configure tagging standards:** Document required tags (`owner`, `cost-center`, `classification`) in the onboarding guide for both teams.
8. **Validate with an S3 client:** Upload a test object with each service account, verify cross-bucket access is denied, confirm WORM blocks deletion on the finance bucket, and confirm a previous version remains visible after overwrite.

:::predict Finance cannot delete a test object from its archive bucket, while the backup team reports that old nightly objects remain past 90 days. The archive bucket has WORM enabled, and the backup application writes to a different bucket with versioning enabled. What evidence should determine whether these are policy failures or expected behavior?
Check the archive object's retention state and creation date, then inspect the backup bucket's lifecycle scope, enabled status, and current versus non-current version rules. WORM should block deletion until retention expires. Versioning alone preserves history and does not expire old objects; the backup lifecycle rule must explicitly cover the relevant object versions.
:::

```oca-lab
{
  "id": "ncpus-23-finance-backup-buckets",
  "type": "branch",
  "title": "Separate retention from lifecycle behavior",
  "prompt": "Use the bucket and object evidence to investigate without weakening retention.",
  "start": "archive",
  "nodes": {
    "archive": {
      "prompt": "Finance cannot delete a test object from a WORM bucket. What should the administrator check first?",
      "choices": [
        {
          "label": "Inspect that object's retention state and age, then compare them with the compliance-approved retention period.",
          "next": "backup",
          "verdict": "best",
          "outcome": "The denial is checked against the archive's intended immutability.",
          "explain": "WORM is designed to prevent deletion during retention. Object-level state and the approved duration show whether this denial is expected before any permissions change."
        },
        {
          "label": "Disable WORM on the finance bucket so the test object can be removed immediately.",
          "verdict": "avoid",
          "outcome": "A compliance control would be weakened to simplify cleanup.",
          "explain": "The evidence does not show a policy defect, and changing the bucket could affect protected records. Validate with a separate test bucket and approved short retention."
        }
      ]
    },
    "backup": {
      "prompt": "Nightly backup objects remain past 90 days in another versioned bucket. Which investigation fits the evidence?",
      "choices": [
        {
          "label": "Delete every old-looking version manually without checking the backup recovery window.",
          "verdict": "avoid",
          "outcome": "Potential recovery points could be removed without owner approval.",
          "explain": "Age alone does not establish that a version is outside the required recovery period. Confirm lifecycle scope and retention ownership before deletion."
        },
        {
          "label": "Classify a sample as current or non-current, then inspect lifecycle filters and expiration rules for the matching versions.",
          "verdict": "best",
          "outcome": "The lifecycle rule is compared with the state of the retained objects.",
          "explain": "Versioning preserves prior copies, and a current-object expiration rule may not remove non-current versions. Match the rule scope and object state before changing retention."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Enabling a multi-year WORM lock on a test bucket.** WORM prevents premature deletion. Always test retention behavior with a very short retention period on a dedicated sandbox bucket first.
- **Sharing one access key across multiple applications.** If a credential leaks or needs rotation, every connected workload breaks simultaneously and audit trails lose attribution.
- **Enabling versioning without lifecycle cleanup.** Repeated overwrites of large objects silently accumulate non-current versions and trigger capacity alerts.
- **Ignoring incomplete multipart uploads.** Interrupted large uploads leave orphaned parts consuming space unless cleaned up with lifecycle rules.
- **Using overly permissive bucket policies.** Granting wildcard read or write permissions undermines tenant isolation and compliance posture.
:::

:::exam-lens Exam focus
- Explain how WORM protects objects from overwrite and deletion for compliance and ransomware defense.
- Identify FIPS 140-2 compliance encryption and IAM/access key security practices for the S3 REST API.
- Describe how object versioning protects against accidental overwrites and deletions.
- Explain how object tagging and lifecycle policies govern metadata visibility and automatic expiration.
- Recall why separate buckets and least-privilege policies are required for distinct workloads.
:::

## Summary

### Read object behavior at the bucket boundary

Start the finance investigation with the exact bucket, key, and object creation time. A denied delete on an object still inside its WORM retention period is expected enforcement, not a failed credential. Confirm the retention period approved by compliance and inspect whether the object is locked. Do not weaken the policy to make a test cleanup convenient. Use a separate test bucket with a short, approved retention period for validation. If the retention has expired and deletion is still denied, then inspect the service identity's bucket permissions and the request result. A policy denial and an immutability denial lead to different safe actions.

For the backup report, determine whether the reported objects are current versions, non-current versions, or incomplete multipart uploads. A lifecycle rule that expires current objects may leave prior versions behind. Conversely, an application may keep rewriting the same key, causing older versions to accumulate even though the visible object looks recent. Check rule filters and age calculations against actual object metadata. Confirm the rule applies to the intended prefix and that the service behavior reports lifecycle execution. Avoid deleting versions manually until the retention owner confirms the required recovery window.

Separate the teams with dedicated identities and bucket-scoped permissions. If a backup credential can read the finance archive, the issue is broader than lifecycle behavior. Test each identity against its intended bucket and a denied cross-bucket request. Rotate a credential only through the approved secret manager and update the owning application in a planned window. Shared keys make audit attribution difficult and can interrupt unrelated jobs during rotation.

Tags help record owner, classification, or cost center, but they only govern lifecycle behavior when a rule explicitly uses them. A tag on an object does not itself enforce retention. Likewise, versioning supports recovery from accidental overwrite but can add capacity use. Capacity review should include current data, historical versions, and incomplete uploads. Keep the evidence in the change record: bucket configuration, sample key state, identity used, request result, and lifecycle rule match. That record lets the storage and compliance teams distinguish intended safeguards from a configuration defect without changing protected data during diagnosis.

Configuring Nutanix Objects well means pairing workload isolation with strong security and automated lifecycle controls. Separate buckets keep permissions and retention policies clear, while per-user access keys enforce least privilege across S3 clients. WORM policies and FIPS 140-2 encryption protect regulated records from tampering and ransomware, and object versioning guards against accidental overwrites or deletes. Adding consistent tagging and lifecycle expiration rules prevents silent capacity sprawl from old versions and incomplete multipart uploads.
