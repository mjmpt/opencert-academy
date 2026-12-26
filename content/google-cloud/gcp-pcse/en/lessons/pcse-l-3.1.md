---
id: pcse-l-3.1
exam: gcp-pcse
exam_version: "English exam guide PDF, no version number or date printed (guide mentions securing AI workloads and Gemini Enterprise Agent Platform)"
objective_ids: [pcse-3.1]
lang: en
title: "Protecting sensitive data and preventing data loss"
summary: "Discover, classify, and de-identify PII with Sensitive Data Protection, restrict access to BigQuery, Cloud Storage, and Cloud SQL, store credentials in Secret Manager, and secure Compute Engine metadata."
origin: ai-draft
sources:
  - url: https://cloud.google.com/sensitive-data-protection/docs/sensitive-data-protection-overview
    title: "Sensitive Data Protection overview (Google Cloud)"
    checked: 2026-12-08
    expect: ["sensitive data protection"]
  - url: https://cloud.google.com/sensitive-data-protection/docs/deidentify-sensitive-data
    title: "De-identifying sensitive data (Google Cloud)"
    checked: 2026-12-08
    expect: ["de-identification"]
  - url: https://cloud.google.com/secret-manager/docs/overview
    title: "Secret Manager overview (Google Cloud)"
    checked: 2026-12-08
    expect: ["secret manager"]
  - url: https://cloud.google.com/compute/docs/metadata/overview
    title: "About VM metadata (Google Cloud)"
    checked: 2026-12-08
    expect: ["metadata"]
  - url: https://cloud.google.com/storage/docs/uniform-bucket-level-access
    title: "Uniform bucket-level access (Google Cloud)"
    checked: 2026-12-08
    expect: ["uniform bucket-level access"]
  - url: https://cloud.google.com/bigquery/docs/column-level-security-intro
    title: "Introduction to column-level access control (Google Cloud)"
    checked: 2026-12-08
    expect: ["policy tags"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A retail company preparing for a GDPR and PCI-DSS assessment discovers four data exposure risks across its analytics and compute environment. First, customer exports landed in Cloud Storage and BigQuery containing unmasked national IDs and credit card numbers, and downstream analytics teams need to join customer records without seeing plaintext PII. Second, two Cloud Storage buckets still have object-level ACLs granting `allUsers` read access. Third, database passwords and third-party API tokens are stored in Compute Engine VM custom metadata and plain environment variables. Fourth, marketing analysts running SQL queries on a BigQuery customer table can read sensitive `ssn` and `salary` columns even though they only need purchase totals. You must secure every layer.
:::

## What you need to know

### Sensitive Data Protection (SDP) discovery and inspection

**Sensitive Data Protection (SDP)** (formerly Cloud Data Loss Prevention / Cloud DLP) discovers, classifies, profiles, and transforms sensitive data across Google Cloud and external sources:

- **Discovery and data profiling**: Automatically scans BigQuery, Cloud SQL, Cloud Storage, and Vertex AI / data assets across an organization or folder, building a continuous inventory of where PII, credentials, or regulated data live and assigning sensitivity and data risk scores.
- **Inspection templates and infoTypes**: Uses **infoType detectors** (hundreds of built-in detectors such as `CREDIT_CARD_NUMBER`, `US_SOCIAL_SECURITY_NUMBER`, `EMAIL_ADDRESS`, plus custom regex or dictionary detectors) to inspect structured tables, unstructured text, or images.
- **Risk analysis**: Computes re-identification metrics such as *k*-anonymity and *l*-diversity on structured datasets before sharing them with third parties.

### De-identification, pseudonymization, and format-preserving encryption

Once SDP detects sensitive values, **de-identification transformations** protect data while preserving analytical utility:

- **Redaction and character masking**: Permanently removes the value (`Redaction`) or replaces characters (`Masking`, such as `****-****-****-1234`). Irreversible; best when the original value is never needed again.
- **Bucketing and date shifting**: Generalizes ages into ranges (`20-29`) or shifts dates by a deterministic offset per customer to preserve chronological ordering without exposing real birthdates.
- **Pseudonymization (tokenization)**: Replaces sensitive identifiers with surrogate values that remain consistent across tables so analysts can still perform `JOIN` and `GROUP BY` operations. Keyed methods include:
  - **CryptoHashConfig (HMAC-SHA-256)**: One-way deterministic pseudonymization. Same input + key = same token, ideal for joins when reversal is unnecessary.
  - **CryptoDeterministicConfig (AES-SIV)**: Deterministic, **reversible** pseudonymization; authorized pipelines with the wrapped KMS key can re-identify the original value.
  - **Format-Preserving Encryption (FPE, `CryptoReplaceFpeFfxConfig`)**: Encrypts a value while keeping the exact character set and length (for example turning a 16-digit card number into another 16-digit number) so legacy database schemas and validation checks do not break.

### Restricting access to Cloud Storage, BigQuery, and Cloud SQL

Data services provide built-in authorization controls below the project boundary:

- **Cloud Storage**: Enable **Uniform bucket-level access** (disabling legacy object ACLs) and **Public access prevention** (`enforced` via bucket setting or org policy `constraints/storage.publicAccessPrevention`) so `allUsers` and `allAuthenticatedUsers` bindings fail.
- **BigQuery**:
  - **Dataset-level IAM**: Grant roles at the dataset rather than project level.
  - **Authorized views, routines, and datasets**: Expose specific aggregations or filtered rows to consumers without granting `bigquery.dataViewer` on the underlying source tables.
  - **Column-level access control**: Attach **Data Catalog / Dataplex policy tags** to sensitive columns (`ssn`, `credit_card`); only principals granted `roles/datacatalog.categoryFineGrainedReader` on that policy tag can query those columns (or apply **dynamic data masking** rules so unauthorized readers see masked values or `NULL` instead of query errors).
  - **Row-level access policies**: Filter which rows a principal can read inside a shared table (`CREATE ROW ACCESS POLICY`).
- **Cloud SQL**: Disable public IPv4 on instances (`--no-assign-ip`), require SSL/TLS connections (`--require-ssl`), use **Cloud SQL Auth Proxy** (or Cloud SQL Language Connectors) with **IAM database authentication** instead of static shared DB passwords, and store any required DB credentials in Secret Manager.

### Securing secrets with Secret Manager

**Secret Manager** is Google Cloud's central, encrypted, versioned store for API keys, database passwords, OAuth client secrets, and TLS certificates:

- **Separation of secrets and versions**: You grant IAM permissions (`roles/secretmanager.secretAccessor`) per secret rather than project-wide. Each rotation creates a new **version** (`1`, `2`, `latest`), allowing rollback or disabling old versions cleanly.
- **Automatic rotation notifications and CMEK**: Secret Manager integrates with Pub/Sub to notify rotation functions on a schedule, encrypts secret payloads with Google-managed keys or **CMEK**, and records every secret access in Cloud Audit Logs (`Data Access` logs).
- **Never use environment variables or VM metadata for secrets**: Anyone with `compute.instances.get` or Cloud Run viewer permissions can read plain environment variables or VM metadata attributes. Fetch secrets from Secret Manager at startup or mount them as secrets in Cloud Run / GKE.

### Protecting and managing Compute Engine instance metadata

The Compute Engine **metadata server** (`metadata.google.internal` / `169.254.169.254`) exposes project/instance metadata and short-lived service account OAuth tokens to processes running on a VM:

- **Enforce metadata server v1 (`Metadata-Flavor: Google`)**: Disable the legacy v0.1 and v1beta1 metadata endpoints (`disable-legacy-endpoints=true`) on Compute Engine VMs and GKE node pools so SSRF vulnerabilities that cannot inject custom HTTP headers fail to read tokens.
- **Disable legacy SSH key metadata with OS Login**: Traditional project/instance `ssh-keys` metadata lets anyone with `compute.instances.setMetadata` inject SSH keys. Enable **OS Login** (`enable-oslogin=TRUE` or org policy `constraints/compute.requireOsLogin`) so SSH access is governed strictly by IAM roles (`roles/compute.osLogin` / `roles/compute.osAdminLogin`) and 2SV.
- **Never store secrets in custom metadata**: Any code inside the VM (and any viewer with `compute.instances.get`) can read custom metadata keys. Use Secret Manager instead.

### Comparing SDP de-identification methods

| Method | Reversible | Preserves joins | Preserves original format | Primary use case |
|---|---|---|---|---|
| Redaction / Character masking | No | No | Partial (masking) | Removing PII from support logs or UI outputs |
| CryptoHash (HMAC-SHA-256) | No | Yes | No | Joining datasets without exposing or reversing IDs |
| CryptoDeterministic (AES-SIV) | Yes (with KMS key) | Yes | No | Tokenizing PII while allowing authorized re-identification |
| Format-Preserving Encryption (FPE) | Yes (with KMS key) | Yes | Yes | Protecting card numbers or SSNs in strict legacy schemas |

## How it works in practice

You fix all four exposure findings using SDP, Cloud Storage/BigQuery controls, Secret Manager, and VM metadata hardening.

First, use **Sensitive Data Protection** to inspect a Cloud Storage landing bucket and test a de-identification rule (such as Format-Preserving Encryption or masking) before writing clean data to BigQuery. Create a KMS-wrapped key for deterministic tokenization or FPE, and configure an inspection job or `deidentify` template via the Cloud DLP API:

```bash
# Inspect text via gcloud/curl against the DLP API using a wrapped KMS key or template
# First, enable Public Access Prevention and Uniform Bucket-Level Access on the buckets
gcloud storage buckets update gs://retail-customer-exports \
  --uniform-bucket-level-access \
  --public-access-prevention=enforced \
  --project=prod-analytics-01
```

Second, lock down the BigQuery customer table columns using **policy tags** and **dynamic data masking** (via Dataplex / Data Catalog taxonomies) so marketing analysts can query purchase totals without reading `ssn` or `salary`:

```sql
-- Grant marketing analysts row-level access only to US region orders
CREATE ROW ACCESS POLICY us_region_filter
ON `prod-analytics-01.retail.customers`
GRANT TO ('group:marketing-analysts@retail.example')
FILTER USING (region = 'US');
```

In Data Catalog / BigQuery, assign the `Sensitive_PII` policy tag to the `ssn` and `salary` columns and grant `roles/datacatalog.categoryFineGrainedReader` only to `payroll-compliance@retail.example`, while assigning a **Default masking value** data policy (`roles/bigquerydatapolicy.maskedReader`) to `marketing-analysts@retail.example` so `ssn` returns masked text (`XXX-XX-XXXX`) instead of failing their queries.

Third, migrate the secrets out of VM custom metadata into **Secret Manager**, grant the VM's dedicated service account `roles/secretmanager.secretAccessor` on that specific secret only, and remove the metadata attributes:

```bash
# Create the secret and add the database password version safely via stdin
printf '%s' "$DB_PASS" | gcloud secrets create billing-db-password \
  --replication-policy="automatic" \
  --data-file=- \
  --project=prod-analytics-01

# Grant access ONLY on the specific secret to the app service account
gcloud secrets add-iam-policy-binding billing-db-password \
  --member="serviceAccount:billing-api@prod-analytics-01.iam.gserviceaccount.com" \
  --role="roles/secretmanager.secretAccessor" \
  --project=prod-analytics-01

# Remove secrets from VM metadata and harden metadata & OS Login
gcloud compute instances remove-metadata app-vm-01 \
  --keys=db_password,api_token \
  --zone=us-central1-a

gcloud compute project-info add-metadata \
  --metadata=enable-oslogin=TRUE,disable-legacy-endpoints=TRUE \
  --project=prod-analytics-01
```

:::predict A support export contains customer email addresses in a column tagged `contact_email`; the analyst needs stable joins across monthly files but must not recover original addresses; which evidence-backed de-identification choice meets both conditions?
Use a keyed cryptographic hash transformation such as CryptoHash with an HMAC key. A consistent keyed output supports joins across the files, while the transformation is one-way for this workflow. Confirm the same protected key and configuration are used for each batch, and restrict access to the transformed dataset as well as the source.
:::

:::warning Common pitfalls
- **Storing secrets in Compute Engine metadata or Cloud Run plain environment variables.** Both are visible in describe calls (`compute.instances.get`, `run.services.get`) and console UIs. Always store credentials in **Secret Manager** and grant `secretAccessor` per secret.
- **Granting `roles/secretmanager.secretAccessor` at the project level.** Any workload in the project can then read every secret in that project. Bind `secretAccessor` on the individual secret resource.
- **Using irreversible masking when downstream teams must join records or reverse tokenization.** Use `CryptoHashConfig` for one-way joins, `CryptoDeterministicConfig` for reversible joins, and **FPE** (`CryptoReplaceFpeFfxConfig`) when fixed column formats (16-digit cards, 9-digit SSNs) must stay valid.
- **Confusing Cloud Storage public access prevention with Uniform bucket-level access.** Uniform bucket-level access disables legacy ACLs so IAM governs the bucket, whereas **Public access prevention** explicitly blocks `allUsers` and `allAuthenticatedUsers` IAM bindings and public ACLs. Enable both.
- **Leaving legacy Compute Engine metadata endpoints (`v0.1`/`v1beta1`) enabled.** Legacy metadata endpoints do not require the `Metadata-Flavor: Google` HTTP header, making SSRF attacks trivial. Enforce `disable-legacy-endpoints=true` and `enable-oslogin=TRUE`.
:::

:::exam-lens Exam focus
- Choose **Sensitive Data Protection (SDP)** transformations accurately: **redaction/masking** (irreversible), **HMAC / CryptoHash** (consistent joins, irreversible), **CryptoDeterministic** (reversible), **Format-Preserving Encryption (FPE)** (keeps length/format), and **k-anonymity / l-diversity** (re-identification risk analysis).
- Restrict data service access using **Uniform bucket-level access + Public access prevention** (Cloud Storage), **Authorized views / Policy tags / Dynamic data masking / Row-level security** (BigQuery), and **Private IP + SSL + Cloud SQL Auth Proxy + IAM DB authentication** (Cloud SQL).
- Use **Secret Manager** with per-secret IAM bindings and versioning for all credentials, never VM metadata or plain env vars.
- Harden Compute Engine metadata with **OS Login** (`enable-oslogin=TRUE`) and **`disable-legacy-endpoints=true`** (`Metadata-Flavor: Google`).
:::

## Summary

- Sensitive Data Protection discovers, profiles, and transforms sensitive data using inspection templates, de-identification (masking, FPE, tokenization), and risk analysis.
- Cloud Storage should enforce Uniform bucket-level access and Public access prevention; BigQuery enforces column-level policy tags, dynamic data masking, row-level policies, and authorized views.
- Cloud SQL security relies on private IP, TLS enforcement, Cloud SQL Auth Proxy, and IAM authentication.
- Secret Manager provides versioned, audited, CMEK-encrypted credential storage scoped per secret.
- Compute Engine metadata must avoid storing secrets, disable legacy v0.1/v1beta1 endpoints, and enforce OS Login for IAM-governed SSH access.
