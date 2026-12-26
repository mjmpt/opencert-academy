---
id: ckad-l-1.3b
exam: ckad
exam_version: CKAD curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- ckad-1.3
lang: en
title: Using init containers for ordered startup
summary: Init containers establish prerequisites. Apply the pattern to a concrete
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
A travel service starts several API replicas during a release. Each replica needs a generated routing file before the server process can read it. The current entrypoint runs a shell loop and then starts the server, so operators cannot tell whether startup is waiting for configuration or the application itself is unhealthy. The team moves file generation into an init container and shares the output through a Pod volume.
:::

## What you need to know

### Init containers establish an ordered gate

A Pod lists init containers in `spec.initContainers` and regular application containers in `spec.containers`. Kubernetes runs init containers in list order. Each must complete successfully before the next begins, and all must finish before regular containers start. This is a per-Pod sequence. A Deployment with four replicas runs the initialization sequence in four Pods, not once for the release.

That distinction makes init containers suitable for preparation local to a Pod: rendering a file, checking a prerequisite, or downloading data that belongs to that replica. A schema migration shared by every replica usually needs a separate Job or release step. If each Pod attempts the same migration at startup, parallel replicas may race or repeat a cluster-wide operation. Decide whether work belongs to each Pod or to the release before choosing the mechanism.

An init container must eventually exit successfully. A failed process is retried according to the Pod's restart behavior and failure policy. Until it succeeds, application containers remain unstarted. That is useful because an incomplete file cannot be consumed by the server, but it can also leave a Pod waiting indefinitely when a dependency never recovers. Make retries safe, provide useful bounded diagnostics, and alert on prolonged initialization.

### Volumes carry prepared data into the application

Each container has its own image filesystem. To hand generated data from initialization to the app, define a Pod volume and mount it in both containers. An `emptyDir` starts empty for a new Pod, remains available through container restarts within that Pod, and disappears when the Pod is removed. An init container can write a file there; the server can mount the same volume read-only.

The write and read paths must agree. Check the directory ownership and file mode against the UID used by the application image. If the init image runs as one UID and writes a mode that excludes the app UID, the setup may succeed while the server still cannot read the result. Mounting a volume does not resolve permissions automatically. For sensitive inputs, avoid copying credentials into generated files unless the design requires it. Secret volumes, service account access, and network permissions are granted through the Pod specification, so initialization code has the same security review needs as other workload code.

### Initialization is not a health probe or a sidecar

An init container answers, “Has this prerequisite task completed?” A readiness probe answers whether a running application should receive traffic now. A liveness probe checks whether a running process should be restarted. A startup probe can give a slow-starting application more time before liveness checks begin. These controls describe different stages and should not be substituted for one another.

An ongoing process belongs in an application container or a sidecar-style container. A traditional init container that tails a file forever will never reach successful completion, so the app will remain blocked. Kubernetes supports restartable sidecar containers represented under `initContainers` with `restartPolicy: Always` in versions that implement that feature. That is a distinct, version-sensitive pattern; do not mistake it for a finite init task. For ordinary ordered setup, use a process that exits after producing and validating its output.

### Keep the task repeatable and diagnosable

A failed init process may run again. A safe generator replaces its output deterministically rather than appending another copy on each attempt. Write to a temporary file, validate it, and rename it into place after success. Return a nonzero exit status if required input is missing or malformed. Avoid placing secret values in stdout or error messages because logs can be broadly accessible.

If the init step waits for an external service, use a meaningful condition and a bounded retry strategy where possible. A TCP connection alone may not establish that the dependency can serve the needed request. Also consider the dependency graph: if the prerequisite waits for the application Service to become ready, but that Service needs this Pod to initialize, neither side can make progress. Use readiness checks for ongoing health and reserve startup gates for conditions that must precede the process.

## How it works in practice

This Pod writes a small routing file into an `emptyDir`. The init process checks its source input, creates a temporary output, then renames it. The application container reads the resulting file and prints it. The example uses a fixed local value to show ordering; a production task would retrieve or render data from its approved source and validate the content before publishing it.

```yaml
apiVersion: v1
kind: Pod
metadata:
  name: travel-api
  labels:
    app: travel-api
spec:
  initContainers:
    - name: prepare-routes
      image: busybox:1.36
      command: ["sh", "-c"]
      args:
        - test -n "$ROUTE_VERSION" && printf 'route-version=%s\n' "$ROUTE_VERSION" > /work/routes.tmp && mv /work/routes.tmp /work/routes.conf
      env:
        - name: ROUTE_VERSION
          value: "2026-12"
      volumeMounts:
        - name: generated
          mountPath: /work
  containers:
    - name: api
      image: busybox:1.36
      command: ["sh", "-c"]
      args: ["cat /etc/travel/routes.conf; exec sleep 3600"]
      volumeMounts:
        - name: generated
          mountPath: /etc/travel
          readOnly: true
  volumes:
    - name: generated
      emptyDir: {}
```

Apply the Pod, then inspect the recorded init state before looking for application symptoms. The application cannot start until `prepare-routes` exits with code zero. The final command verifies the application can read the prepared file.

```bash
kubectl apply -f travel-api.yaml
kubectl get pod travel-api
kubectl describe pod travel-api
kubectl logs travel-api -c prepare-routes
kubectl get pod travel-api -o jsonpath='{.status.initContainerStatuses[0].state.terminated.exitCode}'
kubectl logs travel-api -c api
```

If the Pod shows `Init:Error` or repeated init restarts, read the named init container's logs and events. Check its image pull status, command, environment, mount name, and permissions. If init completed but the app is not ready, move to the application container status and probe events. That boundary prevents an operator from debugging a process that Kubernetes has not started yet.

| Requirement | Kubernetes mechanism | Completion or lifecycle behavior |
|---|---|---|
| Prepare one Pod's files before startup | Ordinary init container | Must exit successfully before app containers start |
| Keep a helper running with the Pod | Sidecar or regular container | Continues during application operation |
| Run one migration for a release | Job or release orchestration | Has its own completion status and retry policy |
| Gate traffic to a running process | Readiness probe | Controls readiness after the container starts |

```oca-lab
{
  "id": "ckad-1-3b-travel-route-init-branch",
  "type": "branch",
  "title": "Diagnose the travel API startup gate",
  "prompt": "Use init status and volume evidence to find the blocked startup stage.",
  "start": "init-state",
  "nodes": {
    "init-state": {
      "prompt": "The `travel-api` Pod shows `Init:CrashLoopBackOff`; `prepare-routes` logs say `/work/routes.tmp: Permission denied`, and the API container has not started. What should you inspect next?",
      "choices": [
        {
          "label": "Check the init container identity, the `/work` volume mount, and the volume's writable permissions before changing the application probe.",
          "next": "app-check",
          "verdict": "best",
          "outcome": "The failed prerequisite is investigated at its write boundary",
          "explain": "The init container has not completed, so the API process and its probes are not yet the cause of the observed block. The error names the write path. Verify the shared volume and identity used by the setup process."
        },
        {
          "label": "Increase the API liveness probe delay so Kubernetes gives the server more time to start.",
          "verdict": "avoid",
          "outcome": "A runtime health setting is changed before the server exists",
          "explain": "Regular containers wait for successful init completion. The API has not started, and the recorded failure is a permission error in the init container. Probe timing cannot fix that prerequisite."
        }
      ]
    },
    "app-check": {
      "prompt": "Permissions are corrected; the init container exits with code zero, but the API logs report that `/etc/travel/routes.conf` is missing. What evidence should be compared?",
      "choices": [
        {
          "label": "Compare the init and API volume names and mount paths, then inspect the shared volume contents and the init exit status.",
          "verdict": "best",
          "outcome": "Successful preparation is traced through the Pod volume into the application path",
          "explain": "Exit code zero shows the init process completed, but the app reads a different container path. Matching the shared volume reference and paths distinguishes a mount wiring issue from a failed generator."
        },
        {
          "label": "Delete the Pod and claim the generated file was lost during scheduling without inspecting the mounts.",
          "verdict": "avoid",
          "outcome": "The available evidence is discarded without locating the mismatch",
          "explain": "The Pod status and file error provide a direct path to check. A restart may repeat the same manifest wiring and remove useful logs. Compare the volume mounts before recreating resources."
        }
      ]
    }
  },
  "trademark": "Illustrative Kubernetes administration exercise. Kubernetes is a trademark of The Linux Foundation. OpenCert Academy is not affiliated with or endorsed by The Linux Foundation."
}
```

:::predict The `travel-api` Pod has restarted its init container four times; the latest init log says `test: ROUTE_VERSION: unexpected operator`, the `generated` volume is mounted at `/work`, and no regular container has started. Is the next check an API readiness probe or the init command and environment?
Inspect the init command, shell quoting, and resolved `ROUTE_VERSION` environment value first. The Pod is still gated before application startup, and the error comes from the init process while evaluating its prerequisite. A missing or malformed environment value can cause that test to fail even when the volume mount is correct. Compare the manifest with the container log and events, correct the input or command, and confirm a successful init exit before investigating API probes.
:::

:::warning Common pitfalls
- Putting an endless watcher in an ordinary init container. It never completes, so application containers do not start.
- Running a release-wide migration in every replica. Use a Job or release step when one coordinated execution is required.
- Treating successful initialization as proof of continuing dependency health. The dependency can fail after startup, so the app still needs runtime resilience.
- Writing output directly to its final path before validation. A retry may leave a partial file that looks complete; use a temporary path and publish only validated output.
- Forgetting that each Deployment replica runs its own init sequence. Ensure work is safe to repeat and concurrent execution is acceptable.
- Troubleshooting the app before checking init status. Inspect init container logs and events first when regular containers have not started.
:::

:::exam-lens Exam focus
- Read the Pod spec to determine the exact init order and identify which containers wait for successful completion.
- Choose an init container for finite per-Pod preparation, a sidecar for ongoing work, and a Job for independent finite release work.
- Trace setup output through a shared volume, checking both mount paths and permissions.
- Use Pod status, events, and the named init container's logs to locate a startup failure.
:::

## Summary

- Kubernetes completes init containers in order before starting regular application containers.
- Init work repeats per Pod, so make it safe under retries and multiple replicas.
- A declared shared volume carries files from setup into the app; `emptyDir` ends with the Pod.
- Readiness and liveness probes report runtime health and do not replace initialization ordering.
- Inspect init status and logs first when the app process has not begun.
