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

## Scenario

Your finance and backup teams share a newly deployed Nutanix Objects store. Finance must retain seven years of audit exports in an immutable state so neither accidental deletion nor malicious credentials can alter records. Meanwhile, the backup team stores nightly archives that should expire automatically after 90 days to control disk usage. A security audit ticket asks you to separate both workloads into dedicated buckets, apply least-privilege IAM and access keys, configure Write-Once Read-Many (WORM) retention, turn on versioning, and document object tagging conventions.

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

## Common pitfalls

- **Enabling a multi-year WORM lock on a test bucket.** WORM prevents premature deletion. Always test retention behavior with a very short retention period on a dedicated sandbox bucket first.
- **Sharing one access key across multiple applications.** If a credential leaks or needs rotation, every connected workload breaks simultaneously and audit trails lose attribution.
- **Enabling versioning without lifecycle cleanup.** Repeated overwrites of large objects silently accumulate non-current versions and trigger capacity alerts.
- **Ignoring incomplete multipart uploads.** Interrupted large uploads leave orphaned parts consuming space unless cleaned up with lifecycle rules.
- **Using overly permissive bucket policies.** Granting wildcard read or write permissions undermines tenant isolation and compliance posture.

## Exam focus

- Explain how WORM protects objects from overwrite and deletion for compliance and ransomware defense.
- Identify FIPS 140-2 compliance encryption and IAM/access key security practices for the S3 REST API.
- Describe how object versioning protects against accidental overwrites and deletions.
- Explain how object tagging and lifecycle policies govern metadata visibility and automatic expiration.
- Recall why separate buckets and least-privilege policies are required for distinct workloads.

## Summary

Configuring Nutanix Objects well means pairing workload isolation with strong security and automated lifecycle controls. Separate buckets keep permissions and retention policies clear, while per-user access keys enforce least privilege across S3 clients. WORM policies and FIPS 140-2 encryption protect regulated records from tampering and ransomware, and object versioning guards against accidental overwrites or deletes. Adding consistent tagging and lifecycle expiration rules prevents silent capacity sprawl from old versions and incomplete multipart uploads.
