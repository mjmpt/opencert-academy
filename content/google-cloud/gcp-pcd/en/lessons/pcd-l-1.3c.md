---
id: pcd-l-1.3c
exam: gcp-pcd
exam_version: "English exam guide PDF, no version number or date printed"
objective_ids: [gcp-pcd-1.3]
lang: en
title: "Deliver private objects with narrowly scoped signed URLs"
summary: "Let a client upload or download one object temporarily without granting broad bucket access or proxying large files through the API."
origin: ai-draft
sources:
  - url: https://cloud.google.com/storage/docs/access-control/signed-urls
    title: "Signed URLs for Cloud Storage"
    checked: 2026-12-19
    expect: ["time-limited access", "Anyone in possession of the signed URL"]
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
A home inspection application accepts high-resolution photos from contractors. The API currently downloads each photo from a mobile client and then uploads it to Cloud Storage, doubling bandwidth through the service. Engineers want clients to transfer files directly, but the security lead will not grant them bucket credentials. The design must provide narrow, temporary access and validate uploaded content before the application uses it.
:::

## What you need to know

### Signed URLs grant a specific temporary capability

A signed URL gives anyone who possesses it time-limited access to a specified Cloud Storage resource and operation. It can support a direct object download or upload without requiring the client to have a Google identity. Possession is equivalent to permission for the operation encoded in the URL until it expires. Treat the URL as a bearer credential.

Keep the object name and method narrow. Generate a URL for one expected object and one operation. Use a short validity period that covers the upload or download workflow, not an open-ended duration. Do not put signed URLs in public web pages, analytics events, support tickets, or logs. Avoid reusing a signed URL across unrelated customers or objects.

A signed URL does not make an object public forever, but it does allow access to the specific resource during its validity. If it is leaked, an unintended holder may use it. The application should authenticate the user before issuing the URL, validate that the user may access the associated record, and record which identity requested the capability. A signed URL alone does not perform application-level authorization.

### Bucket IAM and object access remain separate controls

The service identity that signs or creates a URL needs the documented permissions for the operation. Use least privilege and avoid broad project roles. Uniform bucket-level access simplifies access management by using IAM rather than object ACLs. The bucket remains private to other clients unless another permission grants access.

The application should generate an unpredictable object path and bind it to a business record. Do not accept an arbitrary user-supplied path that can overwrite another customer's file. Use a staging prefix for incoming objects. After upload, validate size, content type, checksum, malware scan result, and ownership before moving or exposing the object to downstream processing.

### Direct upload changes the trust boundary

When a client uploads directly to Cloud Storage, the API no longer inspects the full byte stream inline. It still controls authorization and should receive a completion event or confirmation. The application must verify that the object exists, is the expected size, and belongs to the intended user before processing it. Client-provided metadata is not proof of content type or identity.

A resumable upload may be preferable for large files or unreliable networks. Signed URLs and resumable upload flows have different request patterns and signing considerations. Select the documented upload mechanism that fits the client and file size. For small API payloads, proxying through the service may remain simpler, especially when every byte must be inspected synchronously.

| Pattern | When it fits | Main control |
|---|---|---|
| Signed download URL | Client needs temporary access to one object | Authenticate requester and limit expiry and object scope |
| Signed upload URL | Client should upload directly to storage | Use a safe object path and verify the completed object |
| API-proxied transfer | API must inspect or transform every byte | Bound memory, latency, and service bandwidth |
| Public object | Content is intentionally public | Separate public content from private customer data |

## How it works in practice

The contractor requests an upload for a specific inspection record. The API checks the user's authorization, creates an object name under a private staging prefix, and issues a signed URL for that object. The client uploads directly. A completion handler verifies that the object exists and checks its recorded size and metadata. A scanning job validates the bytes before the application marks the photo as usable.

```python
from datetime import timedelta
from google.cloud import storage

client = storage.Client()
blob = client.bucket("inspection-uploads").blob("staging/CASE_ID/PHOTO_ID")
url = blob.generate_signed_url(
    version="v4",
    expiration=timedelta(minutes=10),
    method="PUT",
    content_type="image/jpeg",
)
```

The code is illustrative and must match the installed client library and signing identity. The application also stores the expected object path, caller, expiry, and inspection identifier. It does not expose a URL for a path chosen freely by the client. A completion check verifies the object metadata and validates the bytes independently of the client's claimed `Content-Type`.

For downloads, the API first checks record-level authorization, then creates a time-limited URL for the exact object. It returns the URL over an authenticated channel and excludes it from application logs. If a link is suspected to have leaked, the team can remove or replace the object and review the access log. The team also evaluates whether an authenticated proxy is more appropriate for especially sensitive files.

The upload API should also defend against request replay. It can bind a single-use upload token to the user, record, object name, and expiry. After completion, it marks the token consumed and rejects attempts to associate the same object with another record. If the client retries after a timeout, the API can check the object generation and return the existing upload status rather than issuing a new unrelated path.

For downloads, use a separate authorization check each time a URL is minted. A user who loses access to a claim should not receive a new URL. Short expiration limits exposure but does not revoke a URL already issued, so avoid creating URLs far before use. If the object is replaced, confirm that the signed request references the intended generation or object version where that distinction matters.


```oca-lab
{
  "id": "gpcd-13c-signed-object",
  "type": "branch",
  "title": "Issue a narrow temporary object capability",
  "prompt": "Use the upload evidence to select a safe transfer path.",
  "start": "evidence",
  "nodes": {
    "evidence": {
      "prompt": "A mobile client uploads one invoice. The API currently proxies the full file and times out on larger invoices.",
      "choices": [
        {
          "label": "Make the bucket readable and writable by all authenticated project users.",
          "verdict": "avoid",
          "outcome": "Other invoices could be modified by unrelated users.",
          "explain": "This grants access far beyond one invoice and changes the bucket security boundary. Fix the single-object transfer path with a narrowly scoped capability."
        },
        {
          "label": "After authorizing the invoice record, issue a short-lived signed upload URL for the single expected object and validate the uploaded object.",
          "next": "decision",
          "verdict": "best",
          "outcome": "The link covers a specific authorized invoice.",
          "explain": "The evidence points to proxy transfer limits. A narrow, temporary capability lets the client transfer bytes directly while application authorization remains in front."
        }
      ]
    },
    "decision": {
      "prompt": "Support finds signed URLs in request logs, and a user reports that a copied URL worked after logout.",
      "choices": [
        {
          "label": "Disable application logout and increase the URL expiry so transfers finish reliably.",
          "verdict": "avoid",
          "outcome": "The exposed link stays usable for longer.",
          "explain": "Logout is unrelated to the URL lifetime, and extending expiry increases exposure. Keep expiry aligned to the task and protect URL handling."
        },
        {
          "label": "Redact capability URLs from logs, reduce exposure, and set an appropriate expiry. Explain that logout does not necessarily revoke an already issued bearer URL.",
          "verdict": "best",
          "outcome": "The logs no longer retain usable download links.",
          "explain": "A signed URL remains usable by a holder until its expiry. Protect it as a credential and do not treat session logout as revocation."
        }
      ]
    }
  },
  "trademark": "Illustrative Google Cloud administration exercise. Google Cloud is a trademark of Google LLC. OpenCert Academy is not affiliated with Google."
}
```

:::warning Common pitfalls
- **Treating a signed URL as harmless metadata.** It is a bearer credential until it expires.
- **Issuing a URL before checking record authorization.** Authenticate and authorize before signing.
- **Allowing clients to choose arbitrary object names.** Bind generated paths to an authorized record.
- **Trusting content type supplied by the uploader.** Inspect the stored object before processing it.
- **Logging complete URLs.** Exclude query credentials from logs and support tickets.
- **Using a long expiration for convenience.** Match expiry to the actual transfer window.
:::

:::exam-lens Exam focus
- Explain how a signed URL provides temporary access without broad bucket credentials.
- Identify why URL possession must be protected like a bearer token.
- Distinguish application authorization from storage IAM and URL signing.
- Design a direct upload path with object verification and safe naming.
- Select signed transfer or API proxying based on validation needs and file behavior.
:::

### Evidence review

Treat a signed URL as a temporary bearer capability. A recipient who obtains the URL can use its permitted operation until expiry, so the URL should be delivered through an appropriate channel and excluded from routine logs, analytics parameters, and support screenshots. Keep the requested method and object narrow, set an expiry consistent with the task, and avoid granting bucket-wide access to solve a single-object transfer. The signing identity must have the permissions required for the operation, and the URL does not erase the underlying storage policy. A signed URL is useful when a client transfers a large object directly and the application should not proxy its bytes. It is not a substitute for application authorization: the application must decide whether the requester is allowed to receive a capability for that object. For sensitive uploads, validate the resulting object and record an audit reference without recording the URL itself.

:::predict A customer can still download a private report using a copied URL after signing out of the application. The link was created with a 20 minute expiry and is still within that window. Is this evidence that application logout failed?
The evidence is consistent with the bearer URL remaining valid until expiry. Logout ends the application session but does not necessarily revoke an already issued signed URL. Use a short appropriate expiry, protect URL handling, and avoid issuing it before application authorization succeeds.
:::

## Summary

- Signed URLs grant temporary access to a specific object operation.
- Authenticate and authorize a user before issuing the URL.
- Keep buckets private and grant signing identities only required permissions.
- Verify uploaded bytes and ownership before downstream use.
- Keep bearer URLs out of logs and expire them as soon as practical.
