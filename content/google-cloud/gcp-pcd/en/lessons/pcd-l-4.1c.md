---
id: pcd-l-4.1c
exam: gcp-pcd
exam_version: "English exam guide PDF, no version number or date printed"
objective_ids: [gcp-pcd-4.1]
lang: en
title: "Read and write Cloud Storage objects from an application"
summary: "Use object names, metadata, and IAM intentionally, and make uploads and downloads resilient to retries and partial failure."
origin: ai-draft
sources:
  - url: https://cloud.google.com/storage/docs/objects
    title: "Objects in Cloud Storage"
    checked: 2026-12-19
    expect: ["Objects are immutable", "object name"]
  - url: https://cloud.google.com/storage/docs/access-control/iam
    title: "Cloud Storage IAM"
    checked: 2026-12-19
    expect: ["uniform bucket-level access", "IAM roles"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A claims application writes scanned documents to Cloud Storage. A user double-clicks submit while the first upload is still running, creating two objects with different names. The support team cannot connect either object to the claim, and the application grants a broad bucket role to fix a read error. The team defines a naming and retry strategy, adds metadata, and narrows access to the runtime identity.
:::

## What you need to know

### Cloud Storage stores objects in buckets

Cloud Storage stores object data in buckets. An object has a name, data, and metadata. Object names may contain slash characters that tools display as folder-like prefixes, but the object model is not a traditional hierarchical filesystem. Design names for lookup, lifecycle, and access patterns. Avoid names that expose sensitive personal details.

Objects are immutable in the sense that data is replaced as a whole object generation rather than edited in place. If versioning is enabled, multiple generations can be retained. Use generation preconditions where concurrent updates or retries could overwrite data unexpectedly. A client can use a create-only precondition so a retry does not replace an object that another request already created.

Metadata can record content type, checksum, owning record ID, or processing state. Treat client-provided metadata as untrusted until validated. The application should associate the object with a database record and ensure that only authorized users can access it. Metadata is useful for filtering and processing but should not become a substitute for a relational database when many attributes and queries are required.

### Use IAM to define application access

Cloud Storage IAM controls access at bucket or broader resource scopes. Uniform bucket-level access uses IAM and disables object ACLs, which simplifies access management. Grant the application's runtime service account the permissions needed for its object operations. Avoid project-wide roles when a bucket-level binding is enough.

Separate upload, read, and delete capabilities when the application roles differ. A web service may create objects but not delete retention-protected records. A cleanup job may remove expired temporary objects but should not access unrelated customer content. Use distinct service identities if different components have materially different permissions.

### Retries and partial failures need stable object identity

Large uploads can fail midstream or time out after the server accepted the data. A retry should not create multiple logical records. Generate a stable object name from an application record or upload token. Use checksums and generation preconditions to confirm that the stored object matches the intended bytes. For large or unreliable client transfers, a resumable upload may be preferable.

The application should validate size, format, and malware status before making the object available to downstream users. An upload success response does not prove that the file is safe or correctly associated with a record. Process files in a quarantine prefix or state until checks complete. Log object generation and request ID so support can trace a specific upload without exposing private data.

| Operation | Suggested control | Failure to prevent |
|---|---|---|
| Create object | Stable name and create precondition | Duplicate upload on retry |
| Read object | Record-level authorization and bucket IAM | Cross-customer data exposure |
| Replace object | New generation or explicit update flow | Silent overwrite by concurrent caller |
| Delete object | Narrow identity and retention check | Premature removal of required data |
| Process upload | Quarantine and validation status | Serving untrusted or malformed content |

## How it works in practice

The claims service creates an upload record with a stable ID and expected content type. It chooses an object name such as `claims/CASE_ID/UPLOAD_ID`, then writes the object using the authenticated Cloud Storage client. The service records the generation and checksum after upload. A validation worker reads the object using a separate identity and marks it available only after checks pass.

```python
from google.cloud import storage

client = storage.Client()
blob = client.bucket("claims-private").blob("claims/CASE_ID/UPLOAD_ID")
blob.content_type = "application/pdf"
blob.metadata = {"upload_id": "UPLOAD_ID"}
blob.upload_from_filename("claim.pdf", if_generation_match=0)
```

The `if_generation_match=0` precondition illustrates create-only behavior. The application must handle the case where a previous retry created the object and then query and verify that object rather than overwriting it blindly. The runtime identity needs only the bucket operations required by this workflow.

The team tests duplicate submission, interrupted upload, checksum mismatch, and unauthorized read. It verifies that the application returns a stable result for a retry and that an upload cannot select another customer's object path. It observes storage errors and processing backlog. Temporary objects receive a lifecycle rule, while finalized records follow their separate retention policy.

Object generation and checksum can support audit and integrity checks. Record the generation returned after a successful write so later reads can refer to the exact version when versioning is enabled. Check a checksum for transfer integrity, but do not assume it validates file semantics or malware safety. A PDF that transferred correctly can still contain malicious content or violate the application's business rules.

Storage class selection should follow access frequency and retrieval expectations. Lifecycle transitions can reduce storage cost but may change retrieval cost and delay. The application should not put frequently read data into an archive tier without checking product behavior. Separate temporary uploads, active records, and long-term evidence into clear prefixes or buckets with distinct lifecycle and access policies.

Cloud Storage notifications and downstream events can be delayed or repeated, so use the object generation as part of the processing identity. If the object is replaced, a worker can detect that the generation changed and avoid applying a result to the wrong file. For large objects, process from a stream or temporary file with a bounded memory strategy instead of loading the entire object into application memory.

:::predict The object name is unchanged, its generation and checksum changed after a duplicate scheduler run, and the reader uses the live name. What evidence separates overwrite from storage corruption?
Compare generation, checksum, producer run ID, and the consumer read time. A new generation with a matching second run supports a legitimate overwrite path. Reproduce with a test object before alleging storage corruption.
:::

A useful audit record includes the object generation and operation time, because an object name alone does not identify which version a consumer observed.

:::warning Common pitfalls
- **Treating slash prefixes as real directories.** Design object names as identifiers and prefixes.
- **Using random names for every retry.** Keep stable logical identity for idempotent upload.
- **Allowing client-chosen paths.** Generate object names from authorized application records.
- **Granting broad project storage roles.** Use bucket-level least privilege and separate identities.
- **Trusting uploaded content type.** Validate the object bytes and processing state.
- **Overwriting objects without generation checks.** Use preconditions or an explicit versioned update.
:::

:::exam-lens Exam focus
- Explain the Cloud Storage object and bucket model.
- Apply IAM with uniform bucket-level access and least privilege.
- Use stable names, generation preconditions, or checksums to handle retries.
- Separate upload receipt from content validation and availability.
- Apply different identities for upload, processing, and cleanup when needed.
:::

## Summary

- Cloud Storage stores objects with names and metadata inside buckets.
- IAM scopes object access, and uniform bucket-level access avoids ACL complexity.
- Stable object IDs and preconditions prevent duplicate or accidental overwrite.
- Validate uploads before downstream use.
- Use purpose-specific identities and lifecycle policies for different object classes.
