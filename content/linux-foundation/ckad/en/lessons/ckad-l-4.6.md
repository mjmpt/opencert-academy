---
id: ckad-l-4.6
exam: ckad
exam_version: CKAD curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- ckad-4.6
lang: en
title: Creating and consuming Secrets
summary: Represent sensitive configuration with Secrets, restrict access, and plan
  safe consumption and rotation.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/configuration/secret/
  title: Secrets (Kubernetes)
  checked: '2026-12-12'
  expect:
  - contains a small amount of sensitive data
- url: https://kubernetes.io/docs/tasks/inject-data-application/distribute-credentials-secure/
  title: Distribute Credentials Securely Using Secrets
  checked: '2026-12-12'
  expect:
  - secretKeyRef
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
A billing API reads a database password and signing token at startup. The first deployment placed both values in a ConfigMap, where developers could read them with routine configuration access. The security team requires a Secret reference, restricted access, and a rotation procedure that does not confuse encoded data with protected data.
:::

## What you need to know

### Secrets represent sensitive values

A Kubernetes Secret stores a small amount of sensitive data, such as a password, token, or key. A Pod can consume Secret data as environment variables or through a mounted volume. Kubernetes Secrets are namespaced objects. The Pod and Secret must be in the same namespace. The object type communicates intended use, but it does not by itself guarantee confidentiality at rest or restrict who can read it.

The common `Opaque` type stores arbitrary user-defined key/value pairs. Other types represent specific uses, including service account tokens and container registry credentials. Prefer the type appropriate to the workflow. A Secret’s `data` values are base64 encoded in YAML or JSON representations. Base64 is an encoding, not encryption. Anyone who can read the encoded value can decode it. Avoid placing literal credentials in command history, source control, support tickets, or terminal transcripts.

### Create and inspect without leaking values

For local setup, `kubectl create secret generic` accepts literal values, files, or environment files. A command using `--from-literal=password=...` may expose the value through shell history or process inspection, depending on the environment. Safer operational workflows source values from an approved secret manager or carefully controlled file and apply the manifest without committing secret material. Kubernetes supports encryption at rest when configured by the cluster administrator. RBAC should restrict `get`, `list`, and `watch` access to Secrets because those verbs can reveal values.

The following manifest demonstrates structure only. It contains no real credential:

```yaml
apiVersion: v1
kind: Secret
metadata:
  name: billing-credentials
type: Opaque
stringData:
  database-user: billing_app
  database-password: replace-through-approved-secret-workflow
```

`stringData` accepts unencoded strings on create or update. The API server converts them into the Secret’s `data` representation. The value shown is a placeholder and must not be used as a real password. In a protected workflow, render the actual value at deployment time and keep the rendered file out of Git. Reading a Secret back can display encoded values; treat that output as sensitive.

### Consume individual keys as environment variables

Use `secretKeyRef` when an application expects a particular variable. `envFrom.secretRef` imports all keys from a Secret. Explicit key references limit the values passed to a container. A missing Secret or required key can prevent container startup. Optional references change that behavior and should match application defaults. Environment variables remain in the process environment after the Secret changes; restarting Pods is needed for the process to receive new values.

```yaml
apiVersion: v1
kind: Pod
metadata:
  name: billing-api
spec:
  containers:
    - name: api
      image: example.invalid/billing/api:v4
      env:
        - name: DB_PASSWORD
          valueFrom:
            secretKeyRef:
              name: billing-credentials
              key: database-password
```

Use an approved image and registry in a real workload. Do not put the password directly in the Pod manifest. The reference leaves the value in the Secret object and injects it into this container at startup. Avoid broad `envFrom` when one container needs only a single credential, because it widens the container’s environment.

### Mount Secret data as files

A Secret volume projects each selected key as a file. This suits software that reads credentials from a file and can avoid placing the value directly in a command line. The volume is read-only to the container. Set file modes deliberately and mount only the keys needed. A projected volume can update after the Secret changes, but the application must detect or reopen updated files. A `subPath` mount does not receive automated Secret updates. An environment variable also does not update in a running process.

```yaml
spec:
  containers:
    - name: api
      image: example.invalid/billing/api:v4
      volumeMounts:
        - name: credential-files
          mountPath: /var/run/billing
          readOnly: true
  volumes:
    - name: credential-files
      secret:
        secretName: billing-credentials
        items:
          - key: database-password
            path: db-password
        defaultMode: 0400
```

The container reads `/var/run/billing/db-password`. The Pod spec names the Secret and the exact key. Avoid mounting a Secret into every container in a multi-container Pod. Each container that receives a credential becomes part of the credential’s trust boundary. A separate volumeMount per selected container makes that boundary visible in review.

### Protect access and plan rotation

Use least-privilege RBAC. A workload ordinarily needs a reference to a Secret, not permission to list every Secret in the namespace. Restrict human access as well, and enable encryption at rest through cluster configuration where available. Application logs should never print passwords or tokens. Backups and diagnostic bundles can contain Secret data and need equivalent handling.

Rotation has two stages: update the Secret, then ensure the application uses the new value. For environment-variable consumption, roll out replacement Pods after updating the Secret. For a mounted volume, wait for the projected data update and make sure the application can reload it, or restart the Pod. Coordinate the credential change with the external system that validates it. If the application changes before the database accepts the new password, requests can fail. A staged dual-credential procedure can reduce downtime when the external service supports it.

## Worked example

The billing team rotates a database password during a maintenance window. The Deployment currently references `billing-credentials` through `secretKeyRef`. The operator first verifies the Secret name, key, namespace, and Deployment reference without printing the value. The approved secret delivery process updates the Secret. The operator then triggers a controlled Deployment rollout and waits for all replicas to become Ready. A synthetic health check confirms authentication against the database. If the rollout fails, the operator follows the incident procedure to restore service and coordinate with the database owner rather than repeatedly decoding and copying the password.

For an application that reads a password file, the operator mounts only `database-password` under `/var/run/billing`. The application’s documentation says it reopens the file for each new connection, so a projected update can be consumed without restart. The operator still verifies the observed file update and a successful new connection. If the mount uses `subPath`, the file will not receive automated updates. The safer response in that design is a Pod restart after the Secret update.

Before the rotation, the cluster administrator checks encryption at rest and RBAC. The workload identity has no broad permission to list Secrets. The support team’s logs redact credential values. These controls matter because base64 output is reversible and read access exposes the underlying value. A Secret object is a Kubernetes API mechanism for handling sensitive configuration; it is not a complete secret-management program by itself.

## Comparison: Secret and ConfigMap

| Concern | Secret | ConfigMap |
| --- | --- | --- |
| Intended content | Sensitive data such as credentials | Non-confidential configuration |
| Pod consumption | Environment references or volume files | Environment references or volume files |
| Encoding in `data` | Base64 representation, not encryption | Text values or binaryData |
| Access controls | RBAC and encryption settings are essential | Namespace access still applies |
| Update adoption | Environment needs Pod replacement; volume behavior depends on mount and app | Same environment and projected-file considerations |

:::warning Common pitfalls
- **Treating base64 as encryption.** It is reversible encoding. Protect API access and enable encryption at rest.
- **Putting credentials in source control.** Use an approved secret delivery process and keep rendered values out of Git.
- **Assuming Secret type alone restricts access.** RBAC determines who can read the object.
- **Using broad `envFrom` unnecessarily.** Explicit key references expose only the needed value.
- **Expecting an environment variable to rotate in place.** Replace Pods so the process receives the new value.
- **Using `subPath` and expecting updates.** It does not get automated projected updates.
- **Mounting credentials into every sidecar.** Give each container only the credential access it requires.
- **Checking rollout status without checking authentication.** Confirm the application can use the rotated credential.
:::

:::exam-lens Exam focus
Create a generic Secret and consume a selected key by environment reference or volume. Distinguish Secret from ConfigMap by intended sensitivity. Remember that base64 does not encrypt data and that Secret access remains governed by RBAC and cluster encryption configuration. For rotation tasks, identify how the application receives the value and what must restart or reload. Ensure the referenced object and key exist in the Pod’s namespace, and avoid exposing values in manifests or diagnostic output.

Secrets represent sensitive configuration, but safe handling also requires least-privilege access, protected delivery, and suitable encryption at rest. Consume only required keys as environment values or mounted files. Environment values require Pod replacement after rotation, while projected files depend on mount type and application reload behavior. Verify both rollout and a real authenticated operation.
:::

## Summary

- Secrets represent sensitive values, but base64 encoding does not encrypt them.
- Restrict Secret access with least-privilege RBAC and cluster encryption-at-rest settings.
- Pass only required keys through `secretKeyRef` or mount selected keys as files.
- Environment variables need replacement Pods after rotation; projected volumes depend on reload behavior.
- Confirm a real authenticated operation after the workload adopts rotated credentials.

```oca-lab
{
  "id": "ckad-secret-rotation-triage",
  "type": "branch",
  "title": "Trace a credential rotation failure",
  "start": "evidence",
  "nodes": {
    "evidence": {
      "prompt": "The Secret and Deployment reference are correct, but the new Pod still fails authentication. Choose the next check that distinguishes stale process configuration from an authorization issue.",
      "choices": [
        {
          "label": "Grant the application cluster-admin so it can read every Secret.",
          "verdict": "avoid",
          "outcome": "The application gains unnecessary cluster privileges.",
          "explain": "This broadens access and does not establish whether the application loaded the rotated credential."
        },
        {
          "label": "Compare the live Pod start time and environment reference with the rollout, then test a fresh Pod without exposing the value.",
          "verdict": "best",
          "outcome": "You can tell whether a process restart followed rotation.",
          "explain": "Check whether environment-based configuration was captured by an old process. If the Pod is fresh, continue to node two and verify the authenticated operation.",
          "next": "resolution"
        }
      ]
    },
    "resolution": {
      "prompt": "After the workload is confirmed fresh, authentication still fails. Events show no mount errors. What is the next narrow check?",
      "choices": [
        {
          "label": "Print the Secret value in a shared incident channel for comparison.",
          "verdict": "avoid",
          "outcome": "The incident channel now contains a credential.",
          "explain": "Avoid disclosure. Compare references and perform a real authentication check without displaying credential contents."
        },
        {
          "label": "Verify the application’s Secret key reference and perform an authentication check using the restarted process.",
          "verdict": "best",
          "outcome": "You test the exact key used by the running application.",
          "explain": "Confirm that the expected key is consumed and the application can authenticate, while keeping the value out of logs."
        }
      ]
    }
  }
}
```

:::predict A newly rolled Pod starts successfully after a database credential rotation, but authentication fails. The Secret object has the new value and the Deployment references the correct Secret name. What competing cause should be checked first, and what evidence resolves it?

Check whether the Pod was actually replaced and whether the application reloaded the credential. Environment variables are fixed at container start. Compare the live Pod creation time and reference, then verify authentication using the newly started process without printing the credential.
:::
