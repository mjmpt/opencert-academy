---
id: cka-l-2.2b
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-2.2]
lang: en
title: "Secrets: handling sensitive workload data"
summary: "Create and consume Secrets by type, protect them with RBAC and encryption awareness, and avoid leaking values."
origin: ai-draft
sources:
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/configuration/secret/
    title: "Secrets (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["unencrypted", "subPath", "imagePullSecrets"]
  - url: https://v1-37.docs.kubernetes.io/docs/tasks/inject-data-application/distribute-credentials-secure/
    title: "Distribute credentials securely using Secrets (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["secretKeyRef", "defaultMode"]
  - url: https://v1-37.docs.kubernetes.io/docs/tasks/configmap-secret/managing-secret-using-kubectl/
    title: "Managing Secrets using kubectl (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["--from-file", "create secret generic"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Credential rotation: the worker still uses the previous version
A reporting worker reads a credential from a Kubernetes Secret. The credential owner replaced the value before the change window, but the worker still fails to authenticate. The incident record needs evidence that the worker references the right object and key, uses the replacement value, and has regained access. The credential itself stays out of the ticket, terminal transcript, and source repository.
:::

## Choose the object and restrict who can use it

A Secret stores sensitive workload data in a separate Kubernetes API object. Use an Opaque Secret for an application-specific value, `kubernetes.io/dockerconfigjson` for registry authentication, and `kubernetes.io/tls` when a component expects the standard TLS certificate and private key fields. The selected type gives Kubernetes or the consuming component a way to interpret the keys. It does not by itself grant access to the workload or protect the API object from someone already authorized to read it.

A value in the manifest's `data` field is base64-encoded. This is a representation for transport, so treat the encoded value as sensitive. The `stringData` field lets you submit plain strings, but that convenience puts the unencoded value in any file or pipeline payload carrying the manifest. Avoid committing either form if the values are real. Kubernetes supports configuring encryption at rest for stored API data. Verify that configuration with the cluster owner, and set least-privilege RBAC around access to Secrets in each namespace. Both storage protection and API authorization matter, because a workload still needs to receive usable values when it starts.

| Requirement | Reference or control | Operational implication |
|---|---|---|
| Pass one key to the application at startup | `env[].valueFrom.secretKeyRef` | Replace the Pod to inject changed environment values |
| Expose one key as a file | `volumes[].secret.items` and a read-only mount | File projection can refresh, but the process must reopen or reread it |
| Give the kubelet registry credentials for image pulls | `imagePullSecrets` | This is separate from application authentication inside the running container |
| Prevent unnecessary direct API reads | Namespace RBAC and workload isolation | The application does not need `get` on Secrets solely to consume a projected volume |

Review who can create or modify Pods in the namespace as well as who can read Secrets directly. An operator who can create arbitrary workloads has substantial access to the namespace's resources. Give workloads only the credential they need, and mount it only in the container that uses it. Treat supporting containers and debugging access as part of the same review. A read-only filesystem mount controls writes to the mount. It does not stop someone with permission to execute commands inside the container from reading files that the container user can access.

## Adapt the vendor's file-based example without exposing a value

The Kubernetes [kubectl Secret guide](https://v1-37.docs.kubernetes.io/docs/tasks/configmap-secret/managing-secret-using-kubectl/#create-a-secret) creates a Secret from a file, and the [secure credentials tutorial](https://v1-37.docs.kubernetes.io/docs/tasks/inject-data-application/distribute-credentials-secure/#set-posix-permissions-for-secret-keys) shows a projected Secret volume. The following example changes the namespace, object name and key name for a training workload. Use a disposable file supplied through the approved credential channel. Use the existing `stage` namespace of an authorized sandbox. Do not copy a live credential into the example file.

```bash
kubectl -n stage create secret generic report-credentials \
  --from-file=api-token=/path/to/training-token
kubectl -n stage describe secret report-credentials
```

The `--from-file` argument assigns the key `api-token` regardless of the source file's basename. The command returns an object creation result. The subsequent describe output lists labels, annotations, type, and data keys with lengths. Avoid adding sensitive annotations. In normal inspection, do not request the complete object as YAML or JSON. Length and name checks tell you whether the key exists, but do not establish that the consuming process authenticated successfully.

Below, the test Pod confirms only that the expected file can be read. The vendor example uses an octal file mode in YAML. This adaptation uses decimal `256`, the same permission bits as octal `0400`. It runs a disposable shell as the file owner in the sandbox. For a deployed workload, choose permissions and ownership that match the approved runtime identity. A reader running under a different UID can fail to read a file even if the mount path is correct.

```yaml
apiVersion: v1
kind: Pod
metadata:
  name: report-secret-check
  namespace: stage
spec:
  restartPolicy: Never
  containers:
    - name: check
      image: registry.k8s.io/busybox:1.27.2
      command: ["/bin/sh", "-c", "test -r /var/run/report-auth/token && echo mounted"]
      volumeMounts:
        - name: credentials
          mountPath: /var/run/report-auth
          readOnly: true
  volumes:
    - name: credentials
      secret:
        secretName: report-credentials
        defaultMode: 256
        items:
          - key: api-token
            path: token
```

Save the manifest as `report-secret-check.yaml`. Apply it and inspect only the test result. The Pod checks readability at startup and then exits. It is not expected to report future rotation events.

```bash
kubectl apply -f report-secret-check.yaml
kubectl -n stage get pod report-secret-check
kubectl -n stage logs pod/report-secret-check
```

## Confirm rotation through a normal application request

When a mounted Secret changes, normal volume projection refreshes eventually. A single-file `subPath` mount does not receive those updates. A running process that loaded a file into memory may keep its old credential until reloaded. If a container uses an environment reference, replacing the Pod is necessary to inject a changed value. Verify the delivery method before selecting a remediation. During a coordinated rotation, first arrange for the new value to be accepted by the upstream service, then move the consumers, test successful authentication, and revoke the old value according to the provider's rotation procedure.

Inspect Pod events if the expected container cannot start. A missing Secret and a key mismatch can prevent startup because the default reference is required. A registry authentication failure generally relates to the image and pull credentials before the application starts. Once a container is running, a missing or unreadable file suggests checking the selected key, directory path, and runtime identity. Application authentication still depends on the credential's active state at the upstream service. An authorized health check that exercises that service can distinguish a working mount from working authentication.

:::predict A normal Secret volume now contains the rotated value, but the worker only reads credentials during process startup. Has the worker switched?
It has not necessarily switched. The projection and the process are separate. Use the application's reload procedure or replace its Pod, then verify authentication without logging the value.
:::

Take the failed authentication report as evidence of a symptom, not as evidence that Kubernetes removed a permission. Start with the Pod template reference and the current Secret's metadata. Compare the Pod creation time to the rotation window, and verify whether the process reads a file or environment variable. If an upstream authentication test succeeds only after restarting a single new replica, compare that replica with the ones still failing before rolling the rest. The result can isolate startup caching without logging a secret or increasing permissions.

If a revised Secret name is part of the deployment method, update the Pod template to refer to it in the same change window. Record the chosen name or external version identifier. Removing the older object requires knowing which processes still refer to it and whether rollback remains authorized. Do not copy the whole Secret object into an incident attachment to prove that a new version exists. A timestamp, a role-approved version identifier and a successful service request are enough to support the verification.

:::exam-lens Verify the reference and the result without reading out credentials
Identify the Secret type, name, key and namespace. Choose a file or environment reference according to the workload's interface, and check events or a normal application operation to confirm the result.
:::
