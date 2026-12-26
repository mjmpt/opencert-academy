---
id: cks-l-025
exam: cks
exam_version: CKS Curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- cks-3.4
lang: en
title: Constrain a workload with seccomp
summary: Select and validate a syscall filter for a Kubernetes workload using the RuntimeDefault profile or a reviewed
  node-local profile.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/tutorials/security/seccomp/
  title: Restrict a Container's Syscalls with seccomp (Kubernetes)
  checked: '2026-12-13'
  expect:
  - seccompProfile
  - RuntimeDefault
- url: https://kubernetes.io/docs/reference/node/seccomp/
  title: Seccomp and Kubernetes (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Localhost
  - localhostProfile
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
A health services company is standardizing a small image-processing API across two Kubernetes node pools. A security review finds that the containers can invoke syscalls their application never needs. The platform team must apply a syscall filter without breaking image decoding, then ensure the setting follows the workload through scheduling and rollout.
:::


:::predict A Pod begins failing after a reviewed Localhost seccomp profile is enabled; the event reports a denied syscall used by the application during startup, while the same image starts with RuntimeDefault; what should the administrator do next?
Treat the profile as a compatibility mismatch, identify the documented startup requirement, and revise and review the Localhost profile before a staged retest. Do not remove all syscall filtering as the first response; the comparison isolates the custom profile as the likely cause.
:::

## What you need to know

### What seccomp controls

Seccomp, short for secure computing mode, filters system calls made by a process. A container still shares the host kernel, so limiting the calls available to its processes reduces one part of the kernel-facing interface. A seccomp profile can allow, deny, or otherwise handle calls according to its rules. It does not replace Linux capabilities, filesystem permissions, Pod Security Standards, or network policy. Each control addresses a different boundary.

Kubernetes exposes a seccomp profile selection in the Pod security context. The profile may be set for a whole Pod or for an individual container. A container-level setting gives a precise exception or policy when containers in one Pod have different needs. If both Pod and container values are present, the more specific container setting is the one to inspect for that container. Review the rendered Pod rather than assuming a Deployment template or Helm value produced the intended object.

The `RuntimeDefault` profile asks the container runtime to apply its default seccomp policy. The actual details are runtime-dependent. It is a useful baseline, but do not assume every runtime implementation has identical rules. Test the application on the cluster's supported runtime and version. If a call is blocked, inspect runtime events and application logs, confirm the call is truly required, then revise deliberately rather than switching to an unconfined workload as a quick fix.

### Choosing a profile source

Kubernetes supports `RuntimeDefault`, `Localhost`, and `Unconfined` profile types. `Localhost` refers to a profile file installed on the node. Its path is relative to the kubelet's configured seccomp profile directory. The profile must exist on every eligible node, with consistent contents and permissions. A Pod that names a missing node-local profile cannot start successfully on that node. Node labels, taints, and scheduling constraints can help ensure the Pod lands only where the profile has been installed.

`Unconfined` leaves the process without a seccomp filter from this setting. That is rarely appropriate as a steady-state production choice. If an application fails under a profile, use a controlled diagnostic process and preserve a record of the finding. Do not silently relax the control across a namespace or cluster to get one rollout green.

A custom profile can be more restrictive than the runtime default, but it carries maintenance cost. The application may change behavior after an image update, library change, or feature flag change. Keep the profile under change control, test it with the exact image digest, and include a rollback plan. Profiles should be reviewed alongside application owners because syscall names alone may not reveal the business operation that needs them.

### Workload and node responsibilities

The API server stores the profile selection in the Pod specification, while the kubelet and container runtime on the selected node enforce it. This division matters during diagnosis. A valid YAML object proves that the API accepted the field. It does not prove that the profile file exists or that the runtime applies the expected policy. Check the node configuration and runtime behavior through the supported operational path.

For node-local profiles, treat profile distribution as part of node provisioning. A DaemonSet can be used in some architectures to distribute files, but it must not race workloads that require those files. A safer pattern is to bake the profile into the node image or make node readiness depend on successful installation and verification. The exact mechanism depends on the platform. Keep a checksum or version identifier in the release record so operators can compare nodes.

| Profile type | Where its rules come from | Operational decision |
|---|---|---|
| `RuntimeDefault` | Container runtime default | Start with this baseline and validate application behavior |
| `Localhost` | Profile file installed on the node | Use only when node provisioning guarantees the file and version |
| `Unconfined` | No filter from this profile setting | Reserve for a documented exception or tightly controlled diagnosis |

## How it works in practice

A team begins with a test namespace and a workload pinned to the same node pool used in production. It sets the profile at container scope and verifies the admitted Pod. This example chooses the runtime baseline, avoiding any assumption about a custom file path.

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: image-api
  namespace: image-test
spec:
  replicas: 2
  selector:
    matchLabels:
      app: image-api
  template:
    metadata:
      labels:
        app: image-api
    spec:
      containers:
      - name: api
        image: registry.example.invalid/image-api:2026.12.1
        securityContext:
          seccompProfile:
            type: RuntimeDefault
```

The example is a template, not a command to apply to an unknown cluster. The image registry and release tag must be replaced with the approved artifact. The team first checks that the cluster version and runtime support the field, then submits the object in a test environment. It examines the resulting Pod rather than only the Deployment, because admission policies or templating may alter the final specification.

```sh
kubectl apply -f image-api.yaml
kubectl -n image-test get pods -l app=image-api -o yaml
kubectl -n image-test rollout status deployment/image-api
kubectl -n image-test logs deployment/image-api
```

The rollout status confirms controller progress, not the correctness of the syscall policy. The application owner runs representative upload, decode, health-check, and shutdown flows. The platform team watches for container start failures and runtime denials using the cluster's configured logs and monitoring. If behavior changes, compare the same image and input under the previous approved profile in an isolated test. Record the syscall evidence and the reason a call is needed before considering a profile change.

If a reviewed local profile is required, set `type: Localhost` and name the profile relative to the kubelet profile directory. For example, the profile path value might be `profiles/image-api.json`. That string is not an absolute filesystem path. The file must be installed at the corresponding location on each eligible node. The team verifies the file on every pool member before allowing scheduling, and tests node replacement because autoscaling may create fresh nodes. A hand-installed profile on one existing node is not a reliable deployment design.

The rollout process should stage the change. First deploy to one replica or a canary workload. Then exercise the application paths that use native libraries, image codecs, metrics, and graceful termination. Next expand gradually while monitoring errors and readiness. If the profile blocks required behavior, roll back the profile change while preserving the previous version and evidence. Do not respond by disabling seccomp cluster-wide. After success, update the node image, workload manifest, and operational runbook as one reviewed change.

### Interpreting failures

A Pod can remain pending or fail container creation when a requested node-local profile is absent or unreadable. A running process can also report errors when an attempted syscall is denied. These symptoms point to different investigation steps. Scheduling and container status identify placement or startup trouble. Application logs describe the user-visible failure. Runtime audit data, where enabled and available, can help identify the denied call. Avoid guessing from an error message alone; reproduce it with the approved image and input.

A seccomp profile is not a mechanism for inspecting packet traffic or controlling which files a process can read. Pair it with least-privilege capabilities, a read-only root filesystem when compatible, resource limits, and network controls. Security layers work best when their roles are explicit and their failures are observable.

:::warning Common pitfalls
- **Assuming `RuntimeDefault` means identical rules everywhere.** Test on each supported runtime and keep the runtime version in the release evidence.
- **Using `Localhost` without distributing the profile.** Make profile installation and verification part of node provisioning and replacement.
- **Setting the field only at Pod level while a container overrides it.** Inspect the final Pod specification for every container.
- **Treating a blocked application call as proof that the control is unusable.** Identify the call, reproduce the business path, and make the narrowest reviewed adjustment.
- **Confusing seccomp with filesystem or network policy.** Combine controls according to the boundary each one protects.
:::

:::exam-lens Exam focus
- Distinguish runtime default, node-local, and unconfined profile choices.
- Identify whether a profile belongs at Pod scope or container scope for a stated workload.
- Recognize the node preparation required by a local profile.
- Trace a failure through the Pod specification, node profile availability, runtime, and application evidence.
:::

## Summary

- Seccomp filters system calls at the process boundary.
- Kubernetes lets workloads select a runtime default or node-local profile.
- A local profile must be present and consistent on every eligible node.
- Validate application behavior under the exact runtime and image before broad rollout.
- Keep seccomp separate from capability, filesystem, and network controls.
