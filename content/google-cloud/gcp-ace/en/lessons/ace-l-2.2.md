---
id: ace-l-2.2
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-2.2]
lang: en
title: "Cloud Storage buckets, classes and access control"
summary: "Create buckets with the right location and storage class, and choose between uniform bucket-level access, IAM and signed URLs."
origin: ai-draft
sources:
  - url: https://cloud.google.com/storage/docs/storage-classes
    title: "Storage classes (Google Cloud)"
    checked: 2026-11-23
    expect: ["standard", "nearline", "coldline", "archive"]
  - url: https://cloud.google.com/storage/docs/creating-buckets
    title: "Create buckets (Google Cloud)"
    checked: 2026-11-23
    expect: ["gcloud storage buckets create"]
  - url: https://cloud.google.com/storage/docs/uniform-bucket-level-access
    title: "Uniform bucket-level access (Google Cloud)"
    checked: 2026-11-23
    expect: ["uniform bucket-level access"]
  - url: https://cloud.google.com/storage/docs/discover-object-storage-gcloud
    title: "Discover object storage with the gcloud CLI (Google Cloud)"
    checked: 2026-11-23
    expect: ["gcloud storage"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A media company keeps product photos that are read all day, monthly invoices that are read rarely and legal records that must be kept for years. An agency also needs to upload a few files for one week without having a Google account. You choose locations and storage classes, set access, and give the agency a safe way to upload.

## What you need to know

### Buckets and objects

**Cloud Storage** stores **objects** (files plus metadata) in **buckets**. Bucket names are globally unique and cannot be changed. There are no real folders: a path such as `2026/11/invoice.pdf` is just part of the object name, although the console and tools display it as folders. Objects are immutable. To change one you write a new object, which is why versioning (lesson 3.2) is a useful safety net.

A bucket has a **location type**:

| Location type | Example | Use |
|---|---|---|
| Region | `europe-west4` | Data close to compute, lowest cost, data-residency needs |
| Dual-region | `eur4` (Netherlands and Finland) | Higher availability across two regions, with a choice of regions or predefined pairs |
| Multi-region | `EU`, `US` | Content served across a continent, highest availability |

The location is permanent once the bucket is created. To move data, you copy it to a new bucket.

### Storage classes

All classes have the same API and the same millisecond access latency. They differ in price per GB and in minimum storage duration and retrieval charges:

| Class | Intended access | Minimum storage duration |
|---|---|---|
| Standard | Frequent, hot data | None |
| Nearline | About once a month | 30 days |
| Coldline | About once a quarter | 90 days |
| Archive | Less than once a year | 365 days |

Colder classes cost less to store and more to read, and deleting an object early still bills the remainder of the minimum duration. A bucket has a **default class**, and individual objects can have another. **Autoclass** moves objects between classes automatically based on how they are accessed, which suits data with unpredictable access patterns. **Lifecycle rules** (lesson 3.2) change class or delete by age.

### Access control

Two systems exist. **IAM** grants roles at the project, bucket or managed-folder level. **ACLs** are the older, per-object system. **Uniform bucket-level access** turns off ACLs so that IAM is the only system, which is the recommended setting and simpler to audit. It can be enforced by an organization policy.

Common roles: `roles/storage.objectViewer` (read objects), `roles/storage.objectCreator` (create only), `roles/storage.objectUser` (read, write, list objects) and `roles/storage.admin`. Making data public means granting a read role to `allUsers`, and **public access prevention** blocks that.

For temporary access without a Google account use a **signed URL**, which grants time-limited access to one object using the signing identity's permissions. A **signed policy document** supports browser form uploads.

### Encryption

Data is encrypted at rest by default with Google-managed keys. You can use **customer-managed encryption keys (CMEK)** from Cloud KMS when policy requires control of the key.

## How it works in practice

Create three buckets for the three data types, with uniform access and public access prevention:

```bash
gcloud storage buckets create gs://retail-photos-prod --location=EU \
  --default-storage-class=STANDARD --uniform-bucket-level-access --public-access-prevention

gcloud storage buckets create gs://retail-invoices-prod --location=europe-west4 \
  --default-storage-class=NEARLINE --uniform-bucket-level-access

gcloud storage buckets create gs://retail-legal-prod --location=europe-west4 \
  --default-storage-class=ARCHIVE --uniform-bucket-level-access
```

Copy and inspect files with `gcloud storage`, which replaces the older `gsutil` tool for most work:

```bash
gcloud storage cp ./photos/*.jpg gs://retail-photos-prod/catalog/
gcloud storage ls --long gs://retail-photos-prod/catalog/
gcloud storage rsync ./photos gs://retail-photos-prod/catalog --recursive
gcloud storage objects describe gs://retail-photos-prod/catalog/shoe-001.jpg
```

Give the web application read access and the content team write access using groups and service accounts:

```bash
gcloud storage buckets add-iam-policy-binding gs://retail-photos-prod \
  --member="serviceAccount:web-frontend-sa@ecom-web-prod-4821.iam.gserviceaccount.com" \
  --role="roles/storage.objectViewer"
gcloud storage buckets add-iam-policy-binding gs://retail-photos-prod \
  --member="group:content-team@retail.example" --role="roles/storage.objectUser"
```

For the agency, issue a signed URL that allows an upload for 7 days. Signing needs a service account identity, either with a key file or through impersonation:

```bash
gcloud storage sign-url gs://retail-photos-prod/agency/banner.png \
  --http-verb=PUT --duration=7d \
  --impersonate-service-account=signer-sa@ecom-web-prod-4821.iam.gserviceaccount.com
```

A signed URL cannot outlive the permissions of its signer, and the maximum duration is seven days when you sign with a service account. Anyone who holds the URL can use it, so send it through a private channel.

In Terraform, a bucket is a `google_storage_bucket` resource:

```hcl
resource "google_storage_bucket" "photos" {
  name                        = "retail-photos-prod"
  location                    = "EU"
  storage_class               = "STANDARD"
  uniform_bucket_level_access = true
  public_access_prevention    = "enforced"
}
```

### Choosing the class

For the three data types: product photos in Standard (read constantly), invoices in Nearline or Coldline depending on how often finance reopens them, and legal records in Archive with a retention policy (lesson 3.2). If you do not know the pattern, Autoclass lets Google decide and avoids early deletion charges for classes you picked wrongly.

### Other ways to move data

| Tool | Use |
|---|---|
| `gcloud storage cp` and `rsync` | Scripted copies from servers and workstations |
| Storage Transfer Service | Large scheduled transfers from other clouds or on-premises |
| Transfer Appliance | Offline transfer of very large datasets |
| Console upload | Occasional manual files |

### Walking through a bucket design review

A design review for the media company would ask five questions, in this order. Where do the users and the compute live, so the location is near them or inside the residency rule? How often is each data set read, so the class matches the access pattern? Who needs which access, so roles go to groups and service accounts rather than people? What must survive mistakes, so versioning, soft delete or a retention policy is switched on (lesson 3.2)? How will data arrive, so the right transfer tool is chosen? Answering these in writing before creating anything prevents the two changes that are impossible later: the name and the location.

Consider the agency upload. A signed URL for a single object is fine for one file. If the agency has fifty files and no Google account, a better pattern is a small Cloud Run service that checks who they are and issues a signed URL per file, or a dedicated bucket with a short-lived service account key issued through impersonation. The exam tends to reward the simplest answer that avoids creating accounts or making the bucket public.

Cost thinking also belongs here. Storage charges per GB-month, operations such as reads and writes cost per thousand, and data leaving Google Cloud to the internet or to another continent has a network charge. A bucket in `EU` that serves a US audience through a CDN will cost more in egress than the storage saves, so Cloud CDN or a closer location may be the better design. Reading data from compute in the same region is free of egress charges, which is one more reason to keep buckets and workloads together.

## Common pitfalls

- **Choosing a location by guesswork.** It cannot be changed. Decide on residency and latency first.
- **Putting frequently read data into Archive.** Retrieval charges and minimum durations make it expensive.
- **Mixing ACLs and IAM.** Turn on uniform bucket-level access and use IAM only.
- **Making a bucket public to share a file.** Use a signed URL or an authenticated path instead.
- **Treating prefixes as folders.** Renaming a "folder" copies every object under it.
- **Forgetting that bucket names are global.** Names can be taken, and a deleted name may not be immediately reusable by you.

## Exam focus

- Match a data access pattern to a storage class and a location type.
- Recognize that uniform bucket-level access removes ACLs and that IAM roles then decide.
- Provide temporary access with a signed URL.
- Use `gcloud storage` commands for create, copy, list and IAM changes.
- Know that bucket location and name are immutable.

## Summary

- Buckets have a permanent location and name, and objects are immutable.
- All classes are equally fast to read; cost and minimum duration differ.
- Autoclass and lifecycle rules reduce manual class management.
- Uniform bucket-level access and public access prevention keep control in IAM.
- Signed URLs give short-lived access without an account.
- Choose the transfer tool by dataset size and source.
