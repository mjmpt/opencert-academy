---
id: cks-l-039
exam: cks
exam_version: CKS Curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- cks-6.4
lang: en
title: Keep runtime filesystems immutable
summary: Make application containers read-only at runtime and provide only the explicit writable paths
  they need.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/tasks/configure-pod-container/security-context/
  title: Configure a Security Context for a Pod or Container (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Mounts the container's root filesystem as read-only
  - readOnlyRootFilesystem
- url: https://kubernetes.io/docs/concepts/storage/volumes/
  title: Kubernetes volumes
  checked: '2026-12-13'
  expect:
  - A volume is a directory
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
A regional payment processor receives an audit finding after a web container writes a diagnostic script into its own image filesystem during a production incident. The workload runs with a non-root UID, but that identity can still change files in writable image directories. The platform team needs deployments to start from a known image and keep runtime writes limited to reviewed temporary or data locations.
:::

## What you need to know

### What immutability protects

A container image is a packaged starting point, not a guarantee that the running container remains unchanged. A writable root filesystem lets a process create, replace, or delete files in the container’s writable layer. That can complicate incident response because investigators cannot assume that a running process still uses only the files supplied by the approved image. It also makes an accidental write persistent for the lifetime of that container, even though a replacement container may start from the original image again.

Kubernetes exposes `readOnlyRootFilesystem` in a container security context. Setting it to `true` mounts the container root filesystem as read-only. This is a runtime control. It does not rebuild or sign the image, and it does not prevent writes to separately mounted writable volumes. Treat it as one part of a defense that also includes trusted image delivery, least privilege, resource separation, and monitoring.

The setting belongs to an individual container. A Pod can contain multiple containers, including sidecars and init containers. Review each container’s security context instead of assuming a Pod-level setting automatically constrains every container. A sidecar that writes to its own root can still introduce mutable state even when the application container is read-only.

### Provide intentional writable paths

Some programs need temporary files, sockets, caches, or durable application data. A read-only root filesystem turns undocumented write assumptions into visible startup or runtime errors. The right response is to identify the exact path and purpose, then mount a volume there. An `emptyDir` is appropriate for data that can be discarded when the Pod is removed. A persistent volume is for data whose lifecycle must outlast a Pod. A projected volume can provide configuration or credentials, and should not be treated as application scratch space.

Mount only the smallest required directory. If an application needs `/var/cache/service`, mounting a volume over all of `/var` hides more of the image tree and expands the writable surface. Keep sensitive paths such as executable directories, package databases, and application code outside writable mounts. Check the image’s expected ownership and the container’s runtime UID so that the process can write to the intended volume without needing root.

A read-only mount does not mean data inside the mount is immutable. It means the underlying root is protected while the separately mounted path follows its own access mode and permissions. Review the mount’s `readOnly` field, volume type, and lifecycle. A writable `emptyDir` is ephemeral, but it can still hold attacker-controlled content during the Pod’s life. A persistent volume can preserve that content beyond a restart. Choose the volume based on data sensitivity and retention needs.

### Connect immutability to Pod security

Runtime filesystem protection complements, but does not replace, other container controls. A process running as a non-root user may still modify files that its UID owns. Dropping Linux capabilities reduces kernel privileges but does not make the filesystem read-only. Seccomp filters system calls, and AppArmor can constrain program behavior, but neither establishes that image paths cannot be changed. Each control answers a different question.

Pod Security Standards define namespace admission levels and restrictions for Pod specifications. They can help enforce broad baseline requirements, but the application team still needs to test whether a workload functions with a read-only root and narrowly scoped writable mounts. A policy rejection is useful feedback before rollout. A successful admission does not prove that the application’s runtime behavior is safe or operationally correct.

When a process reports “read-only file system,” do not immediately weaken the setting. First identify the path from the application log, then determine whether the write is expected. If it is transient, mount a dedicated scratch directory. If it is a log destination, prefer standard output and standard error where the platform’s logging pipeline collects them. If it is application state, decide whether it belongs in a persistent store rather than the container layer.

## How it works in practice

A team tests a service in a non-production namespace. The service writes a short-lived rendered template under `/run/renderer` and durable uploads under an object-storage integration. Its image code and executables should remain unchanged. The team mounts a memory-backed temporary directory for the renderer and keeps uploads outside the container filesystem.

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: report-api
  namespace: billing
spec:
  replicas: 2
  selector:
    matchLabels:
      app: report-api
  template:
    metadata:
      labels:
        app: report-api
    spec:
      containers:
      - name: api
        image: registry.example.invalid/billing/report-api:v4.8.2
        securityContext:
          runAsNonRoot: true
          readOnlyRootFilesystem: true
          allowPrivilegeEscalation: false
        volumeMounts:
        - name: renderer-tmp
          mountPath: /run/renderer
      volumes:
      - name: renderer-tmp
        emptyDir:
          medium: Memory
```

The image reference is illustrative and must be replaced with the organization’s approved immutable image reference. Before applying the change, inspect the Deployment and confirm the selector still matches the Pod template labels. Apply it in the test namespace and wait for rollout completion. Then inspect Pod events and application logs. A crash loop after enabling read-only mode often identifies an undocumented write path. Do not infer the path from a generic error alone; capture the exact pathname and reproduce it with the same image and runtime settings.

```sh
kubectl apply -f report-api.yaml
kubectl -n billing rollout status deployment/report-api
kubectl -n billing get pods -l app=report-api
kubectl -n billing logs deployment/report-api
```

Exercise normal requests, startup, readiness checks, shutdown hooks, and scheduled work. Confirm that the application can write to `/run/renderer`, cannot alter its application files, and does not rely on a writable home directory or `/tmp`. A shell-based check may be unavailable in a minimal image, so prefer an application health check or an approved diagnostic container that shares the intended mount. Avoid adding debugging tools to the production image solely to test this property.

After the test, inspect the effective Pod spec rather than relying only on the source manifest. Admission controllers may mutate fields, and a Helm chart or deployment controller may generate additional containers. Review every container’s `securityContext` and `volumeMounts`. Also inspect whether mounts obscure image content required at startup. A mount over a non-empty image directory can hide its original files from the process.

| Design choice | Suitable use | Review question |
|---|---|---|
| Read-only root filesystem | Executables and image-provided configuration | Does any process need to modify this path? |
| Memory-backed `emptyDir` | Small, temporary runtime files | Is data loss on Pod removal acceptable? |
| Disk-backed `emptyDir` | Temporary files that may exceed memory budget | Could sensitive data remain on node storage? |
| Persistent volume | Data that must survive Pod replacement | Is retention and access control defined? |
| Object or database service | Shared durable application data | Is access authenticated and narrowly scoped? |

```oca-lab
{
  "id": "cks-l-039-branch-lab",
  "type": "branch",
  "title": "Immutable filesystem diagnosis",
  "prompt": "The application reports EROFS at its documented temporary render path.",
  "start": "triage",
  "nodes": {
    "triage": {
      "prompt": "The application reports EROFS at its documented temporary render path.",
      "choices": [
        {
          "label": "Mount a dedicated ephemeral volume at /run/renderer and repeat startup, render, and restart checks with root still read-only.",
          "next": "resolution",
          "verdict": "best",
          "outcome": "Only the documented scratch path is writable",
          "explain": "The narrow mount addresses the observed need while protecting executable and configuration paths."
        },
        {
          "label": "Disable readOnlyRootFilesystem for every container in the Pod.",
          "verdict": "avoid",
          "outcome": "Writable surface expands without evidence",
          "explain": "One failing path does not justify relaxing every container filesystem."
        }
      ]
    },
    "resolution": {
      "prompt": "Render tests pass. What should the rollout record include?",
      "choices": [
        {
          "label": "Record only that the Pod became Ready.",
          "verdict": "avoid",
          "outcome": "Readiness says nothing about writable paths or persistence after replacement.",
          "explain": "Readiness omits security detail"
        },
        {
          "label": "Record mount path, volume lifecycle, security context, render and restart results, and remaining writable paths.",
          "verdict": "best",
          "outcome": "The operational boundary is reviewable",
          "explain": "A reviewer can inspect the precise exception and its data lifecycle."
        }
      ]
    }
  }
}
```

:::predict A non-root report-api container with readOnlyRootFilesystem=true reports EROFS creating /run/renderer/job-17, a documented temporary directory; uploads already use object storage. What narrow change fits the evidence?

Mount a dedicated writable ephemeral volume at /run/renderer and retest while keeping the root filesystem read-only. The failure identifies a temporary path and uploads already have a durable destination.
:::

:::warning Common pitfalls
- **Enabling the setting without testing writes.** Inventory runtime paths and exercise startup, requests, maintenance tasks, and shutdown before rollout.
- **Making a broad directory writable.** Mount only the application’s necessary subdirectory so a compromised process cannot modify nearby image files.
- **Assuming non-root means immutable.** A non-root process can change files it owns. Use the explicit filesystem setting and suitable ownership.
- **Leaving a sidecar unconstrained.** Review each container independently, including init containers and injected agents.
- **Persisting scratch data accidentally.** Select an ephemeral or persistent volume based on the data’s lifecycle and sensitivity.
- **Disabling protection to quiet an error.** Use logs and a reproducible test to identify the required path, then add a narrow mount if justified.
:::

:::exam-lens Exam focus
- Recognize `readOnlyRootFilesystem` as a container-level security context control.
- Distinguish the container root filesystem from a separately mounted writable volume.
- Choose an appropriate temporary or persistent location for required writes.
- Diagnose a failed workload by identifying the exact write path before changing policy.
:::

## Summary

- A read-only root filesystem keeps runtime writes out of the image-backed container layer.
- Workloads can still write through separately mounted writable volumes.
- Apply and test the control for every container in the Pod.
- Keep writable mounts narrow and select their lifecycle deliberately.
- Treat write failures as evidence of an application requirement that needs review.
