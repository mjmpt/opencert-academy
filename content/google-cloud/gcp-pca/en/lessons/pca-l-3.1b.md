---
id: pca-l-3.1b
exam: gcp-pca
exam_version: "standard exam guide current on 2026-11-24 (case studies: Altostrat Media, Cymbal Retail, EHR Healthcare, KnightMotives Automotive)"
objective_ids: [pca-3.1]
lang: en
title: "Data security: Cloud KMS, CMEK, Secret Manager and Sensitive Data Protection"
summary: "How to protect data on Google Cloud: default encryption, customer-managed encryption keys with Cloud KMS and Cloud HSM, external keys, key rotation and separation, Secret Manager for credentials, and Sensitive Data Protection for discovery, masking and tokenization."
origin: ai-draft
sources:
  - url: https://cloud.google.com/kms/docs/cmek
    title: "Customer-managed encryption keys (CMEK)"
    checked: 2026-11-24
    expect: ["customer-managed encryption keys"]
  - url: https://cloud.google.com/secret-manager/docs/overview
    title: "Secret Manager overview"
    checked: 2026-11-24
    expect: ["secret manager"]
  - url: https://cloud.google.com/sensitive-data-protection/docs/sensitive-data-protection-overview
    title: "Sensitive Data Protection overview"
    checked: 2026-11-24
    expect: ["sensitive data protection"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Regulated workload adopts CMEK, Secret Manager, and DLP inspection
A healthcare analytics company stores patient records in Cloud SQL, imaging files in Cloud Storage and analytics tables in BigQuery. Its hospital customers now require that the company controls encryption keys and can revoke access to data by disabling a key, that database passwords are never in code, and that patient identifiers are removed before data reaches the analytics team. The architect must design data security across storage, secrets and analytics.
:::

## Protect sensitive data with Cloud KMS, CMEK, Secret Manager, and SDP

### Encryption by default

Google Cloud encrypts customer data at rest by default with keys managed by Google, and encrypts data in transit between Google facilities. For many workloads this is enough. Regulated customers often require more control over keys.

### Customer-managed encryption keys

With **CMEK**, supported services (Cloud Storage, BigQuery, Cloud SQL, Persistent Disk, Spanner, GKE and others) encrypt data with keys you create and control in **Cloud KMS**:

- You set **rotation periods**, enable or disable key versions, and **destroy** key versions.
- Disabling or destroying the key makes the data unreadable, which supports "crypto-shredding" and customer offboarding.
- **IAM on keys** separates who can use a key (the service agent of the data service, via `cloudkms.cryptoKeyEncrypterDecrypter`) from who can administer it (security team).
- **Protection levels**: software keys, **Cloud HSM** keys in FIPS 140-2 Level 3 validated hardware, and **Cloud External Key Manager (EKM)** keys held in an external key manager outside Google.
- **Autokey** can create and assign CMEK keys automatically for new resources.
- Organization policies can require CMEK for certain services and restrict which key projects may be used.

Keep keys in a separate **key project** owned by the security team, in the same location as the data.

### Secret Manager

**Secret Manager** stores API keys, passwords and certificates as versioned secrets with IAM per secret, audit logging, optional CMEK, regional replication policies and rotation notifications. Applications read secrets at run time with their service account; Cloud Run and GKE can mount secrets as environment variables or files. Never store secrets in code, images or plain environment variables in source control.

### Sensitive Data Protection

**Sensitive Data Protection** (which includes what was earlier called Cloud DLP) helps you:

- **Discover** sensitive data across BigQuery, Cloud Storage and other sources with data profiles, so you know where personal data is.
- **Inspect** content for infoTypes such as names, national ID numbers, phone numbers and card numbers, including custom detectors.
- **De-identify** data with masking, redaction, bucketing, date shifting, and **tokenization** (format-preserving encryption or deterministic encryption with a KMS-wrapped key), so analysts can join records without seeing identities, and authorized processes can re-identify when needed.

### Putting it together

| Requirement | Control |
|---|---|
| Customer controls keys, can revoke | CMEK in Cloud KMS (or EKM for external custody) |
| Hardware-backed keys | Cloud HSM protection level |
| No passwords in code | Secret Manager with per-secret IAM |
| Remove identifiers for analytics | Sensitive Data Protection de-identification or tokenization |
| Know where sensitive data is | Sensitive Data Protection discovery profiles |
| Prevent data copying outside approved projects | VPC Service Controls (perimeter lesson) |

### Key management operations

Keys need an operating model. Define who may create key rings and keys (security team), who may use them (service agents of the data services), and who may disable or destroy versions (a small group with approval). Turn on audit logging for Cloud KMS and alert on disable and destroy operations. Plan **rotation**: new key versions encrypt new data, while old versions remain to decrypt existing data until it is rewritten. Document the effect of disabling a key on each service, because some services stop working immediately, and test it in non-production before you rely on it for offboarding.

## Manage key rotation, access audit, and automated redaction

The architect's design:

1. **Key project** `sec-keys-ew4` with a key ring per customer hospital in `europe-west4`; Cloud HSM keys for patient data; 90-day rotation.
2. **CMEK** on the Cloud SQL instance, the imaging buckets and the BigQuery datasets for each hospital, using that hospital's key. Offboarding a hospital means disabling its key versions, then destroying them after the contract's retention period.
3. **Secrets**: database passwords and partner API keys in Secret Manager; Cloud Run services mount them; rotation every 60 days with a Pub/Sub notification to the platform team.
4. **De-identification**: a Dataflow pipeline calls Sensitive Data Protection to replace patient IDs with deterministic tokens and to mask names and phone numbers before loading analytics tables.
5. **Discovery**: data profiles scan all BigQuery datasets monthly; any new table with high-sensitivity data outside approved datasets raises an alert.

Creating an HSM key and granting the Cloud Storage service agent permission to use it:

```bash
gcloud kms keys create hosp-017-data --keyring=hospital-017 --location=europe-west4 \
  --purpose=encryption --protection-level=hsm --rotation-period=90d \
  --next-rotation-time=2027-02-22T00:00:00Z
gcloud kms keys add-iam-policy-binding hosp-017-data --keyring=hospital-017 \
  --location=europe-west4 \
  --member="serviceAccount:service-123456789@gs-project-accounts.iam.gserviceaccount.com" \
  --role="roles/cloudkms.cryptoKeyEncrypterDecrypter"
```

The hospitals receive a design document showing who holds which role on keys, secrets and data.

Store rotation schedules and key destruction procedures in runbooks, and separate KMS key admin roles from data access roles for true separation of duties.

:::predict When does a regulated organization need Customer-Managed Encryption Keys (CMEK) instead of default encryption?
CMEK is required when compliance mandates customer control over key lifecycle, rotation schedule, or immediate revocation access.
:::

:::warning Avoid committing API keys or database passwords into source code or env files
- **CMEK keys in the same project with the same admins as the data.** Separation is lost. Use a key project owned by security.
- **Keys in a different location from the data.** Many services require the key in a compatible location. Match locations.
- **Destroying a key by mistake.** Data becomes unreadable permanently. Use IAM, scheduled destruction delays and alerts.
- **Secrets in environment files in repositories.** They leak through history. Use Secret Manager.
- **Analytics on raw identifiers.** Unnecessary exposure. De-identify or tokenize first.
- **Not knowing where sensitive data is.** Controls miss new tables. Run discovery continuously.

- **Using the same key for every customer.** Revoking one customer's access then affects everyone. Use a key per customer or data domain where revocation must be selective.
- **Forgetting backups and replicas.** Data copies must also use CMEK, or the revocation promise is broken.
:::

:::exam-lens Select encryption key ownership, secret storage, and PII masking controls
- Choose default encryption, CMEK with Cloud KMS, Cloud HSM or Cloud EKM from key control requirements.
- Design key projects, IAM separation, rotation and revocation.
- Use Secret Manager for credentials with per-secret IAM and rotation.
- Use Sensitive Data Protection for discovery, inspection, masking and tokenization.

Key takeaways:

- Google encrypts by default; CMEK gives customers control and revocation.
- Cloud HSM and EKM raise key assurance and custody.
- Keep keys in separate projects with separate administrators.
- Secret Manager keeps credentials out of code.
- Sensitive Data Protection finds and de-identifies personal data.
- Plan key operations: who creates, uses, disables and destroys keys, with audit alerts on every disable or destroy action, and a tested offboarding procedure.
:::
