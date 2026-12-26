---
id: ckad-l-1.3
exam: ckad
exam_version: CKAD curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- ckad-1.3
lang: en
title: Combining an application container with a logging sidecar
summary: Containers in a Pod share a lifecycle boundary. Apply the pattern to a concrete
  Kubernetes workload and verify its runtime behavior.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/workloads/pods/sidecar-containers/
  title: Kubernetes documentation
  checked: '2026-12-12'
  expect:
  - Sidecar containers are the secondary containers
- url: https://kubernetes.io/docs/concepts/workloads/pods/init-containers/
  title: Kubernetes documentation
  checked: '2026-12-12'
  expect:
  - Init containers can contain utilities or setup scripts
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
A claims platform still writes audit events to `/var/log/claims/events.log`. The node logging agent collects container standard output, but the vendor image cannot be changed during this release window. The platform team adds a small companion container to read the file and emit each record to its own standard output stream.
:::

## What you need to know

### A Pod is the unit of placement and local coordination

A Pod can contain multiple containers that need a shared fate or a local communication path. Kubernetes schedules the Pod as one unit. Its containers share the Pod network namespace, so they use the same Pod IP and can reach one another through `localhost`. They do not receive separate Pod IP addresses. A listener in one container must bind to an address and port that another container can reach, and two processes cannot independently bind the same port and protocol combination.

The filesystem is different. Containers see their own image filesystems unless the Pod specification mounts a volume into them. A shared `emptyDir` is created for the Pod and can be mounted at different paths in different containers. The volume survives a container restart while that Pod remains assigned to its node. It is deleted when the Pod is removed. Therefore it is useful for transferring transient files, not as the only copy of audit records that must survive rescheduling.

### A sidecar follows one application instance

A sidecar is a secondary container that performs supporting work for an application container. A log reader, local proxy, or protocol adapter may fit when it serves one application Pod and needs access to local data. The helper is included in the Pod template, so each replica receives its own helper. Scaling the Deployment scales both containers together. A sidecar is not a cluster-wide service and does not gain independent replica control.

This pairing has an operational cost. Each replica consumes resources for both containers, and an update to either image changes the Pod template and may replace Pods. If the helper must scale independently, serve several workloads, or have a distinct availability policy, a separate Deployment and Service may be easier to operate. If the requirement is one agent on every eligible node, a DaemonSet better represents that placement rule. Choose based on ownership and lifecycle, not merely on the convenience of putting YAML together.

### File sharing and delivery guarantees are separate concerns

The application writes to the shared volume. The sidecar reads the same file and writes to its own stdout, where the node logging system can collect it. A read-only mount limits accidental modification by the reader. The application still needs permission to create and append to the file. Numeric user and group settings, directory ownership, and security policy must agree; a mount alone does not grant write access.

A tailing process has behavior the Pod API cannot define for it. It may notice a file rename, reopen a new file, retry after a collector outage, buffer records, or discard them. Test the chosen image and command against the application's rotation method. A buffer on `emptyDir` can grow until storage pressure becomes a problem. Decide how long records may wait and what happens when forwarding fails. For regulated retention, send records to an approved durable destination and monitor delivery independently.

### Health and resource accounting cover every container

A Pod can be Running while a sidecar is repeatedly restarting. Inspect container statuses individually. A readiness probe on the application does not establish that the logging helper is forwarding records. Conversely, making the Pod unready because the log destination is briefly unavailable can remove healthy application replicas from Service endpoints. Define readiness according to the service contract rather than using it as a generic alarm.

Requests and limits are per container. The scheduler accounts for the Pod's containers, with special accounting rules for init containers. A helper that uses little CPU on average still needs enough request to be scheduled under node pressure. Limits can throttle a busy parser or cause memory termination if set too tightly. Include replica count in the estimate: a modest helper multiplied across many application Pods can become a substantial cluster allocation.

The sidecar also shares the Pod's network identity. It can communicate with endpoints permitted to the Pod, and it can read every volume mounted into it. Give it only the log mount and required network access. Do not mount the container runtime socket or broad host directories for an ordinary file-forwarding task. Use a reviewed image and a narrowly scoped service account when API access is genuinely required.

## How it works in practice

This Pod gives the application a shared log directory and gives the reader a read-only mount. The application writes a sample line every five seconds. The helper tails the file and emits records to its stdout. In production, replace the demonstration loop with the application image and a reader command tested for the actual rotation behavior.

```yaml
apiVersion: v1
kind: Pod
metadata:
  name: claims-audit
  labels:
    app: claims-audit
spec:
  containers:
    - name: app
      image: busybox:1.36
      command: ["sh", "-c"]
      args:
        - mkdir -p /audit && while true; do date -u +%FT%TZ >> /audit/events.log; sleep 5; done
      resources:
        requests:
          cpu: 20m
          memory: 16Mi
      volumeMounts:
        - name: audit
          mountPath: /audit
    - name: log-reader
      image: busybox:1.36
      command: ["sh", "-c"]
      args: ["touch /audit/events.log; exec tail -F /audit/events.log"]
      resources:
        requests:
          cpu: 10m
          memory: 16Mi
      volumeMounts:
        - name: audit
          mountPath: /audit
          readOnly: true
  volumes:
    - name: audit
      emptyDir: {}
```

Apply the manifest and verify the two distinct streams. The commands name the container explicitly so output is not confused with the other process. A production workload should normally be managed by a Deployment rather than a standalone Pod, but the Pod template is the same shape.

```bash
kubectl apply -f claims-audit.yaml
kubectl get pod claims-audit -o wide
kubectl describe pod claims-audit
kubectl logs claims-audit -c app --tail=5
kubectl logs claims-audit -c log-reader --tail=5
```

Check that the `log-reader` output contains timestamps also written by `app`. If only the application stream appears, inspect the shared volume mounts, file permissions, command arguments, and sidecar restart count. If the Pod is not scheduled, compare the combined resource requests with node allocatable capacity and namespace quota. If the reader sees records but the central system does not, the problem is downstream of this Pod and should be traced through the node logging pipeline.

| Pattern | Where it runs | Fit for the requirement |
|---|---|---|
| Sidecar container | In each application Pod | Reads local files or supports one replica |
| DaemonSet agent | One Pod on each eligible node | Provides node-level collection or monitoring |
| Separate Deployment | Independent Pods behind a Service | Scales or serves independently of one application |
| Init container | Before application containers | Performs finite setup that must finish first |

:::predict The `claims-audit` Pod is Running and Ready, and the app container logs show new records, but the `log-reader` has an empty stream; both containers mount `audit`, while `kubectl describe` shows the reader mount is read-only. Which competing causes should be checked first?
Check whether the application writes to the file path on the shared `audit` volume and whether the reader watches that same path. A read-only mount prevents the reader from modifying files, but it does not prevent reading them. The evidence makes Pod scheduling and application startup less likely causes because the Pod is Ready and app records exist. If the paths match, compare file permissions and reader arguments, then verify the shared file content and sidecar logs before investigating the downstream collector.
:::

:::warning Common pitfalls
- Assuming a shared network namespace also shares files. Declare a volume and mount it in both containers.
- Treating `emptyDir` as retained audit storage. Export records to a durable system when Pod deletion must not erase them.
- Mounting the reader's volume read-write by default. Use a read-only mount when the helper only consumes records.
- Expecting YAML order to sequence ordinary containers. They may start concurrently; use explicit coordination when startup ordering is required.
- Forgetting that each replica adds another helper and its resource requests. Recalculate capacity when scaling the application.
- Using a generic readiness probe to report collector health. Keep application traffic health and log delivery monitoring aligned with their separate service objectives.
:::

:::exam-lens Exam focus
- Select a sidecar when the helper should run alongside one application Pod and use its local data or network namespace.
- Distinguish shared Pod networking from filesystem sharing, which requires an explicit volume mount.
- Compare a per-Pod helper with a DaemonSet or independently scaled Deployment by lifecycle and placement.
- Inspect container-specific state, logs, mounts, and resource declarations when the Pod behaves unexpectedly.
:::

## Summary

- A sidecar is scheduled and scaled with the application Pod that contains it.
- Containers share networking, while shared files require a declared volume and mounts.
- `emptyDir` is temporary Pod storage and does not provide audit retention after Pod removal.
- Resource requests, access permissions, and failure behavior apply to the helper as well as the app.
- Use container names in diagnostics and verify the records reach the intended collection path.
