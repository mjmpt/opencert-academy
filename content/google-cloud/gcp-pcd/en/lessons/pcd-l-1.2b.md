---
id: pcd-l-1.2b
exam: gcp-pcd
exam_version: "English exam guide PDF, no version number or date printed"
objective_ids: [gcp-pcd-1.2]
lang: en
title: "Manage application secrets and encryption keys"
summary: "Keep credentials out of source and images, grant narrow secret access, and choose key management for the required control level."
origin: ai-draft
sources:
  - url: https://cloud.google.com/secret-manager/docs/overview
    title: "Secret Manager overview"
    checked: 2026-12-19
    expect: ["secret version", "Manage access to secrets"]
  - url: https://cloud.google.com/kms/docs/envelope-encryption
    title: "Envelope encryption"
    checked: 2026-12-19
    expect: ["data encryption key", "key encryption key"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A delivery application connects to a third-party address service and encrypts exported customer files. During a code review, an engineer finds a long-lived API key in a container build argument. The team needs to rotate the credential without rebuilding every image and must decide whether the data encryption key should be managed by Google or controlled by the company.
:::

## What you need to know

### Secret Manager stores secret values separately from code

Secret Manager stores sensitive values such as API keys, passwords, certificates, and connection strings. A secret has metadata and versions that contain the actual secret payload. Applications access a secret version through an API using their runtime identity. This separates secret distribution from source control and container image contents.

Grant access to the workload identity that needs a particular secret. Avoid broad project-level permissions when secret-level IAM can express the intended access. A developer who can deploy an application does not necessarily need to read production credentials. Separate production secret administration from routine code changes where the operating model allows it.

Use secret versions to rotate credentials. A safe rotation process creates a new version, updates or verifies the dependent service, observes whether it works, and disables an old version only after consumers have moved. If the external provider supports overlapping credentials, use that window to reduce downtime. Document who owns rotation and how to recover from an invalid value.

Do not place secret values in application configuration, environment variables checked into source, build logs, test snapshots, or exception messages. The application should fetch a secret at runtime through an authenticated client. Cache it only as long as needed by the workload and ensure that cache invalidation or restart behavior is understood during rotation.

### Encryption at rest can use envelope encryption

Envelope encryption uses a data encryption key (DEK) to encrypt data and a key encryption key (KEK) to protect the DEK. The encrypted data and wrapped DEK can be stored together, while access to the KEK is controlled by a key management service. This avoids using one master key directly to encrypt every application object.

Cloud Key Management Service (Cloud KMS) manages cryptographic keys and operations. Google-managed encryption is appropriate when the application does not need to control key selection or lifecycle. Customer-managed encryption keys (CMEK) give the customer control over key lifecycle and access for supported resources. CMEK adds responsibilities: permissions, key availability, rotation decisions, and recovery procedures.

Key rotation does not necessarily rewrite every object encrypted under the previous key version. Services and data formats handle rotation differently. Read the specific service's behavior and ensure that historical data remains decryptable. Disabling or destroying a key version can make data inaccessible. Define a controlled process with approval and recovery windows before taking destructive key actions.

### Choose controls based on threat and operational needs

Secret Manager and Cloud KMS have different purposes. Secret Manager stores secret payloads such as passwords and API credentials. Cloud KMS manages cryptographic keys and cryptographic operations. Do not store an entire application password database as a substitute for a database, and do not use KMS as a generic secret store when Secret Manager is the relevant service.

Identity controls matter as much as encryption. The runtime service account should receive permission only to access the intended secret or invoke the intended key operation. Logs should record the access event without exposing the secret value. For external workloads, Workload Identity Federation can avoid long-lived service account keys where a supported trust configuration is available.

| Need | Suitable control | Operational concern |
|---|---|---|
| Store a database password | Secret Manager | Grant narrow access and rotate the version |
| Encrypt application data with key control | Cloud KMS and envelope encryption | Preserve key availability and audit use |
| Keep key values out of source | Runtime identity and managed secret access | Avoid build-time injection and logs |
| Use provider-managed encryption | Service default encryption | Confirm whether customer control is required |
| Authenticate an external workload | Workload Identity Federation where supported | Validate trust conditions and attribute mapping |

## How it works in practice

The delivery service runs as a dedicated service account. The security administrator grants that identity access to the address-service secret. The application uses a Google Cloud client library with Application Default Credentials to access Secret Manager. The API key is never copied into the container image. For local development, engineers use their approved development identity and a nonproduction secret.

```python
from google.cloud import secretmanager

client = secretmanager.SecretManagerServiceClient()
name = "projects/PROJECT_ID/secrets/address-api-key/versions/latest"
response = client.access_secret_version(request={"name": name})
api_key = response.payload.data.decode("UTF-8")
```

The snippet illustrates client access. Production code should use a specific version or a deliberate alias according to the rotation design, handle API errors, and avoid logging the returned value. The runtime identity needs permission to access the secret version. The developer's local identity should not receive production access solely because local testing is convenient.

For exported files, the team selects the storage service's supported encryption option. If the data owner requires CMEK, the key administrator grants the storage service's required identity permission to use the key. The team tests upload, read, rotation, and recovery in a nonproduction project. It records the key location, rotation policy, access reviewers, and data recovery procedure.

During rotation, the external address provider issues a replacement credential. The administrator adds a new secret version. The service is tested against that version, and logs confirm successful calls without revealing the credential. After all replicas use the new credential, the previous version is disabled according to the approved plan. The team reviews access logs and removes temporary permissions.

:::warning Common pitfalls
- **Embedding a credential in a container image.** Fetch it at runtime through an authenticated identity.
- **Granting every developer access to production secrets.** Separate deploy, development, and runtime access.
- **Logging secret payloads while debugging.** Log version identifiers or error classes, not values.
- **Confusing a secret with an encryption key.** Use Secret Manager for credentials and Cloud KMS for key operations.
- **Disabling an old key version without data checks.** Confirm historical data remains decryptable first.
- **Assuming key rotation re-encrypts all data.** Verify the behavior for the service that uses the key.
:::

:::exam-lens Exam focus
- Select Secret Manager for secret values and Cloud KMS for key management.
- Explain how a runtime service account accesses a secret.
- Compare provider-managed encryption and CMEK responsibilities.
- Apply envelope encryption concepts to key and data separation.
- Include rotation, logging, and recovery in a credential lifecycle.
:::

:::predict The incident ticket reports: A delivery application fails after an address-service credential rotation. New instances report authentication errors, while older instances continue to work. A separate export team asks whether the same API key should encrypt archived files. Which evidence-led interpretation and next administrative action best separates the competing causes while limiting operational risk?
Compare the secret version used by old and new instances, provider authentication results, and access logs for the expected runtime identity; do not print the secret. Restore through the approved version process, and keep the archive encryption decision separate from the API credential, testing CMEK permissions and recovery first if CMEK is required.
:::

```oca-lab
{
  "id": "gcppcd-secret-branch",
  "type": "branch",
  "title": "Choose an administrative response: secret",
  "prompt": "New application instances fail after a secret rotation while old instances work. The provider rejects some calls, and no secret values may enter logs.",
  "start": "triage",
  "nodes": {
    "triage": {
      "prompt": "Which evidence best separates stale version use from missing IAM access?",
      "choices": [
        {
          "label": "Inspect accessed version identifiers and Secret Manager authorization errors, then compare them with provider responses.",
          "next": "action",
          "verdict": "best",
          "outcome": "Version identifiers and authorization records show whether new instances retrieved the intended secret before provider calls.",
          "explain": "Version metadata and error boundaries distinguish retrieval from downstream credential rejection."
        },
        {
          "label": "Print the secret payload from each instance into debug logs.",
          "verdict": "avoid",
          "outcome": "Secret values would be exposed in logs while the retrieval-versus-provider boundary remains unclear.",
          "explain": "This exposes credential material and still provides poor durable evidence."
        }
      ]
    },
    "action": {
      "prompt": "The replacement credential is confirmed valid and accessible. What closes the rotation safely?",
      "choices": [
        {
          "label": "Verify all consumers use the new version, observe successful calls, then disable the prior version under the rotation plan.",
          "verdict": "best",
          "outcome": "Consumer confirmation lets the team disable the prior version only after successful use of the replacement is observed.",
          "explain": "Consumer evidence limits disruption and preserves a controlled rollback window."
        },
        {
          "label": "Delete all prior versions before restarting the remaining instances.",
          "verdict": "avoid",
          "outcome": "Instances still using the prior version would lose their credential before migration was confirmed.",
          "explain": "Unverified consumers may still depend on the old version, causing avoidable outage."
        }
      ]
    }
  }
}
```

## Case evidence and resolution

The observations suggest version adoption or credential validity, not necessarily a Cloud KMS failure. The operator checks which secret version each instance accessed, whether the provider accepted the replacement, and whether access logs show the expected runtime identity. Secret Manager holds secret payload versions. Cloud KMS manages cryptographic keys and operations. They solve different control needs.

A plausible competing explanation is that new instances lack permission to access the secret. The team checks IAM and access errors separately from the third-party authentication response, without printing the secret value. It verifies rollout timing and cache lifetime, then restores service through the approved version process. The application key is not repurposed as an encryption key for archived files. For those files, the owner chooses the supported encryption control based on whether customer key lifecycle control is required. If CMEK is selected, the team tests service identity permissions, rotation behavior, and recovery before rollout. It preserves old versions until consumers are confirmed and keeps payloads out of logs.

## Summary

- Secret Manager stores versioned credentials outside source and images.
- Runtime identities should have narrow access to the required secret.
- Cloud KMS manages keys; it is not the same service as Secret Manager.
- Envelope encryption separates data encryption keys from key encryption keys.
- Rotation and key destruction require tested recovery procedures.
