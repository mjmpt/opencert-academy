---
id: cks-l-029
exam: cks
exam_version: CKS Curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- cks-4.2
lang: en
title: Protect Kubernetes Secrets across storage and workload use
summary: Reduce exposure of Secret data through encryption, narrow access, careful delivery, and rotation.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/security/secrets-good-practices/
  title: Good practices for Kubernetes Secrets
  checked: '2026-12-13'
  expect:
  - Secret objects are stored unencrypted in etcd
  - Base64 encoding is not an encryption method
- url: https://kubernetes.io/docs/tasks/administer-cluster/encrypt-data/
  title: Encrypting Confidential Data at Rest
  checked: '2026-12-13'
  expect:
  - The first provider in the list is used to encrypt resources written into the storage
  - Performing a replace operation for each Secret will encrypt that content at rest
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
A regional health provider finds a database password in a repository used by its deployment team. The Secret object exists in Kubernetes, but the team has never confirmed whether etcd encryption is enabled or which service accounts can read it. You are assigned a change window to contain the exposure, establish controls, and replace the credential without printing it into logs or command history.
:::


:::predict A Secret was rewritten after encryption configuration rollout, but an approved storage audit still finds older Secret records using the previous provider; the first provider is the new key and the prior decryption key remains available; what is the safe next action?
Continue the controlled rewrite and verify migration coverage before retiring the prior decryption key. Provider ordering governs new writes, while retained old records still need the old key to be readable; removing it now risks making existing data unavailable.
:::

## What you need to know

### A Secret is sensitive data, not automatically protected data

Kubernetes Secret objects are intended for confidential values such as passwords, tokens, and keys. Their API type communicates intent and allows workloads to consume values through supported mechanisms. It does not by itself guarantee confidentiality in storage or limit which identities can retrieve the value. In a default cluster, Secret data in etcd is not encrypted at rest. A base64 string in a manifest is only an encoding, so anyone who can read the file can recover the value.

Treat three separate control points independently: who can retrieve a Secret through the API, how its stored representation is protected, and which containers receive the value. Encryption at rest addresses storage exposure, such as a copied etcd volume. RBAC limits API operations. Pod configuration limits delivery to a workload. None of these controls prevents an authorized application from logging a value after reading it.

### Narrow API permissions and workload access

Kubernetes guidance recommends limiting `watch` and `list` access to highly privileged components and granting `get` only when normal behavior requires it. `list` is especially broad because the response can include every Secret value in the permitted scope. A user who can create a Pod that mounts a Secret may be able to cause that Pod to reveal it, even without direct permission to read the Secret object. Review pod creation rights alongside Secret read rights.

Separate namespaces can help create a useful access boundary because Secret objects are namespaced. They are not a complete tenant security boundary by themselves. A principal with broad cluster permissions can cross namespace boundaries, and a workload may still send data elsewhere. Bind service accounts to the narrow roles needed by their applications. Avoid granting application identities broad `get`, `list`, or `watch` permissions on Secrets.

### Encryption at rest and key operations

The API server uses an ordered provider list in its encryption configuration. The first provider is used for new writes. Providers in the list are also considered when reading existing data, so a key or provider needed to decrypt stored values must remain available until data has been rewritten or migrated. Enabling encryption for future writes does not automatically rewrite existing Secret objects. A controlled replace operation causes existing objects to be written again through the configured provider.

Encryption key handling is part of availability. If an API server cannot access the key needed to decode stored data, clients cannot read those resources. Back up keys securely, restrict access to them, and plan rotation as a staged operation across all API server instances. Never paste production key material into a lesson command, ticket, shell history, or source repository. Use your platform's approved key management and secret distribution process.

### Delivery and lifecycle

Mount a Secret only into the container that needs it. In a Pod with a sidecar, do not assume all containers require identical access. Environment variables and mounted files each have operational tradeoffs. Applications need safeguards to avoid writing credentials to logs, crash reports, debug endpoints, or untrusted destinations after reading them. Keep Secret manifests containing real values out of source control, even when values appear encoded.

Where an organization already operates an external secret store, a supported integration can deliver selected values to authorized Pods without placing the source of truth in ordinary manifests. That adds its own permissions, availability, and rotation considerations. The cluster still needs controls over which workload identity can request each value.

## How it works in practice

During the change window, first inventory use without printing data. Confirm which namespace and workload reference the affected Secret, identify the service account, and inspect its RBAC bindings. For example, list metadata and references rather than decoding `.data`:

```sh
kubectl -n payments get secret
kubectl -n payments describe deployment billing-api
kubectl -n payments get role,rolebinding
kubectl auth can-i get secrets --as=system:serviceaccount:payments:billing-api -n payments
```

The `auth can-i` check is useful for a specific identity and verb, but it does not replace review of group membership, Pod creation privileges, or cluster-wide bindings. Inspect the API server's startup configuration through the approved node administration channel and verify that the encryption provider configuration targets `secrets`. Do not infer encryption from the presence of a configuration file alone: its first provider matters.

A minimal encryption configuration has this general shape. The key below is a placeholder, not a value to copy into a cluster:

```yaml
apiVersion: apiserver.config.k8s.io/v1
kind: EncryptionConfiguration
resources:
  - resources:
      - secrets
    providers:
      - aescbc:
          keys:
            - name: active-key
              secret: <protected-key-material>
      - identity: {}
```

This illustrates ordering only. Select the provider and key management design approved for the cluster version and environment. Distribute the configuration consistently to every API server, preserve the decryption path during rollout, and verify API health before rewriting objects. For a small controlled scope, after encryption is active, an administrator can rewrite the affected Secret through the API. Avoid dumping its value to terminal output:

```sh
kubectl -n payments get secret billing-db -o yaml | kubectl replace -f -
kubectl -n payments get secret billing-db -o jsonpath='{.metadata.resourceVersion}'
```

For broad migrations, follow the Kubernetes task's procedure and divide the work into manageable scopes. A successful write proves that the API accepted an update, but it does not by itself prove the backing value is encrypted. Validate the encryption configuration, API server operation, and migration state using the cluster's documented audit procedure.

Next, remove the exposed credential from the source repository and its accessible history according to incident procedure. Revoke or rotate the database credential at the database, update the Kubernetes Secret through an approved protected channel, and coordinate application reload behavior. Confirm the application reconnects, then remove temporary access and review audit events for unexpected reads. If rotation fails, preserve service recovery options without reverting to a compromised credential.

## Comparison

| Control | Protects against | Does not provide by itself |
| --- | --- | --- |
| RBAC on Secret verbs | Unnecessary API reads and broad enumeration | Protection from an authorized Pod creator who can mount the value |
| Encryption at rest | Plain stored values in etcd or copied storage | Restriction on API readers after decryption |
| Narrow Pod delivery | Unneeded containers receiving the value | Protection from application logs or outbound disclosure |
| External secret integration | Static values in ordinary manifests | Automatic least privilege unless workload identity is scoped |

:::warning Common pitfalls
- Treating base64 data as encryption. Keep real Secret values out of manifests and repositories.
- Checking only `get` permission. Also inspect `list`, `watch`, Pod creation, and broad bindings.
- Assuming newly enabled encryption rewrites old objects. Perform and verify a controlled migration.
- Removing an old key before every API server can decrypt data written with it. Stage rotation and keep a protected recovery copy.
- Mounting credentials into every container in a Pod. Grant access only to the container that requires it.
- Rotating a password only in Kubernetes. Change it at the backing service and verify application recovery.
:::

:::exam-lens Exam focus
- Distinguish Secret object type from actual encryption and access controls.
- Recognize why `list` permission exposes values and why Pod creation can create an indirect access path.
- Identify the ordered provider that handles new writes and the need to rewrite existing objects.
- Choose least-privilege delivery to the specific workload component that needs a value.
- Include rotation, key availability, and application behavior in the operational plan.
:::


```oca-lab
{
  "id": "cks-029-secret-migration",
  "title": "Complete Secret encryption migration",
  "type": "branch",
  "start": "coverage",
  "nodes": {
    "coverage": {
      "prompt": "The new provider is first, the old key remains available, and audit evidence finds old Secret records. What is the migration decision?",
      "choices": [
        {
          "label": "Remove the old key now because new writes use the first provider.",
          "verdict": "avoid",
          "outcome": "Key retirement is paused.",
          "explain": "Existing records may still require the prior key for decryption; provider order alone does not rewrite them."
        },
        {
          "label": "Continue controlled rewrites and measure remaining old-provider records while retaining the old decrypt path.",
          "verdict": "best",
          "next": "retire",
          "outcome": "The migration proceeds with a recoverable read path.",
          "explain": "Rewriting stores existing objects through the active provider; coverage evidence is needed before key retirement."
        }
      ]
    },
    "retire": {
      "prompt": "The approved audit now confirms every in-scope Secret was rewritten and readable through the new provider. What follows?",
      "choices": [
        {
          "label": "Retire the old key under the documented backup and rollout procedure, then verify API reads and health.",
          "verdict": "best",
          "outcome": "The obsolete decrypt dependency is removed with a checked recovery plan.",
          "explain": "Retirement follows verified migration and controlled key handling, with API availability checked afterward."
        },
        {
          "label": "Delete all Secrets and recreate them from shell history to ensure fresh encryption.",
          "verdict": "avoid",
          "outcome": "The destructive recreation is rejected.",
          "explain": "It risks data loss and credential disclosure; approved API rewrites already provide the migration path."
        }
      ]
    }
  }
}
```

## Summary

- Secret values are stored unencrypted in etcd by default unless encryption at rest is configured.
- Base64 is reversible encoding, not confidentiality.
- RBAC, storage encryption, and Pod delivery solve different exposure paths.
- Existing objects need a deliberate rewrite after encryption is configured.
- Rotate leaked credentials at their backing service and prevent application logging.
