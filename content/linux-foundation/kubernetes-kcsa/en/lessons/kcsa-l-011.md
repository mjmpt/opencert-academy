---
id: kcsa-l-011
exam: kubernetes-kcsa
exam_version: Current public CNCF KCSA Curriculum (unversioned)
objective_ids:
- kubernetes-kcsa-2.5
lang: en
title: Container runtime boundaries and workload controls
summary: Trace the kubelet to the CRI runtime and reduce the impact of container compromise with node and workload
  controls.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/containers/cri/
  title: Container Runtime Interface (Kubernetes)
  checked: '2026-12-13'
  expect:
  - The CRI is a plugin interface
  - kubelet acts as a client
- url: https://kubernetes.io/docs/concepts/security/linux-kernel-security-constraints/
  title: Linux kernel security constraints for Pods and containers (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Container runtimes usually include a default seccomp profile
  - allowPrivilegeEscalation
- url: https://kubernetes.io/docs/reference/node/seccomp/
  title: Seccomp and Kubernetes (Kubernetes)
  checked: '2026-12-13'
  expect:
  - RuntimeDefault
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
A regional retailer runs its order API on a managed Kubernetes cluster. A new image needs a kernel operation that its current seccomp policy blocks, so a developer asks the on-call engineer to make the container privileged. The engineer must identify which component launches the container, determine whether the syscall is genuinely required, and choose a control that does not hand the workload broad host authority.
:::

## What you need to know

### Runtime and CRI responsibilities

Kubernetes separates workload scheduling and desired state from the node software that creates containers. The kubelet runs on each node and reconciles the Pod specifications assigned there. It communicates with a container runtime through the Container Runtime Interface, or CRI. CRI is a gRPC interface between kubelet and runtime services. The runtime downloads or uses images, creates Pod sandboxes, starts containers, and reports their state. Examples include containerd and CRI-O. A cluster needs a compatible runtime on every node.

This boundary matters during incident response. The API server serves Kubernetes objects, while kubelet and the runtime carry out node work. A Pod can pass admission and scheduling, yet fail to start because an image cannot be fetched, a runtime endpoint is unavailable, or a node feature is missing. A running container is not proof that its process has only application-level authority. The runtime asks the host kernel to create processes and enforce namespaces, capabilities, seccomp, and other controls.

Containerization does not give each container its own kernel. Containers share the node kernel, even when namespaces provide separate views of processes, mounts, or networking. A kernel vulnerability reachable from a container can therefore become a host risk. Runtime and kernel maintenance, node isolation, and workload restrictions are complementary controls. They address different points in the chain.

### Runtime choice and operational security

The CRI allows Kubernetes to use different runtimes without rebuilding Kubernetes components. Runtime selection is a node design decision. It affects image handling, runtime configuration, available security integrations, and operational procedures. Keep the runtime and node operating system patched through the supported process for the cluster. Confirm version compatibility before upgrades, and test the exact image and security profile in a representative node pool.

Do not treat runtime choice as a substitute for Pod security. A hardened runtime cannot determine whether an application needs host networking, a writable host path, or a Linux capability. Those permissions are expressed in the workload and should be narrowly scoped. A sandboxed runtime can add isolation for selected workloads, but it can affect compatibility and performance. Validate application behavior and node requirements before assigning a workload to such a class.

### Process restrictions

Kubernetes security contexts let an administrator constrain process identity and kernel-facing privileges. Running as a non-root user reduces the authority of a process after an application compromise. Dropping Linux capabilities removes discrete privileges that would otherwise be available. `allowPrivilegeEscalation: false` prevents a process from gaining additional privilege through mechanisms such as set-user-ID binaries. A read-only root filesystem can make unauthorized changes harder, while writable temporary data can be mounted separately where needed.

Seccomp filters system calls made from userspace into the kernel. Kubernetes can apply a runtime-provided default profile or a node-local profile. `RuntimeDefault` is useful when the application works with the runtime's maintained baseline. The exact profile can differ between runtime implementations and releases, so a workload should be tested after runtime changes. A custom local profile gives finer control but requires lifecycle ownership: profile distribution, compatibility tests, and updates when the application changes.

Seccomp reduces the calls available to a process. It does not repair a vulnerable application, block every exploit, or isolate the workload from all kernel defects. Linux capabilities, seccomp, mandatory access controls such as AppArmor or SELinux, non-root execution, and runtime isolation reduce different forms of access. Combine controls based on measured application needs.

### Privileged mode and host exposure

A privileged container receives broad access to host devices and kernel capabilities. It is not a suitable troubleshooting shortcut for an unexplained syscall denial. It also defeats seccomp enforcement for that container. Host PID, IPC, or network namespaces and hostPath mounts can expose additional node resources. Each such setting changes the boundary between the workload and the host.

Some node agents legitimately need expanded access, for example a narrowly scoped network or storage component. Treat these as infrastructure workloads. Restrict who can create or modify them, pin the approved image source, review their host mounts and capabilities, and monitor their changes. A normal application should not inherit the permissions of a node agent merely because both run in the same namespace.

## How it works in practice

The retailer reproduces the failure in a staging namespace. The container exits when it tries one system call, while the same application starts with its normal profile. The team first checks the Pod's events and runtime logs to establish that the failure is a seccomp denial rather than an image-pull or CRI endpoint problem. They confirm the runtime and node image versions, then compare the required operation against the application's documented behavior.

The initial Pod-level policy establishes a restricted starting point. The following fragment is illustrative and assumes the application has been tested with these settings:

```yaml
apiVersion: v1
kind: Pod
metadata:
  name: order-api
  namespace: orders
spec:
  securityContext:
    runAsNonRoot: true
    runAsUser: 10001
    seccompProfile:
      type: RuntimeDefault
  containers:
    - name: api
      image: registry.example.invalid/orders/api@sha256:REPLACE_WITH_APPROVED_DIGEST
      securityContext:
        allowPrivilegeEscalation: false
        readOnlyRootFilesystem: true
        capabilities:
          drop: ["ALL"]
```

The example shows the control shape, not a deployable image reference. The team replaces the placeholder with its verified digest and tests required writable paths separately. It first reproduces under the baseline. If the application fails, engineers identify the specific syscall and code path from controlled staging telemetry. They do not infer a required permission from a generic error message.

If the workload needs a syscall omitted from the runtime default, the security team can create and distribute a node-local seccomp profile with only the required calls allowed. The profile must exist at the expected path on every eligible node, and the Pod must reference it with `Localhost`. The team tests rollout and rollback across the node pool. If a custom profile cannot be safely maintained, moving the workload into a sandboxed runtime class may be a better boundary, subject to compatibility testing.

For each change, record the application version, node image, runtime version, profile revision, test result, and rollback step. Deploy to one low-risk replica first. Confirm readiness and security telemetry, then expand gradually. If a profile causes a failure, restore the previous profile and image combination rather than granting privileged access under pressure.

### Comparing controls

| Control | Main effect | Operational tradeoff | Appropriate use |
|---|---|---|---|
| Non-root user | Limits process identity and file access | Image and volume permissions must match | Default for application containers |
| Drop capabilities | Removes selected kernel privileges | Some agents need a small documented set | Drop all, then add only proven needs |
| RuntimeDefault seccomp | Applies runtime-maintained syscall filter | Behavior varies by runtime and version | Baseline for compatible workloads |
| Localhost seccomp | Applies an administrator-maintained syscall filter | Profile distribution and testing are required | Workloads needing a narrow exception |
| Privileged container | Grants broad host-level authority | Greatly weakens isolation | Only tightly controlled node infrastructure when unavoidable |
| Sandboxed runtime | Adds another isolation boundary | Compatibility and resource costs vary | Higher-risk workloads after testing |

## Worked incident: evidence before change

At 09:12 the order API deployment reports one unavailable replica after an image update. The Pod event says the container was created and then terminated. The application log records an operation-not-permitted response during startup. The old image remains healthy on the same node pool. A developer proposes privileged mode because it would remove the immediate obstacle. That proposal is a competing explanation and remedy, not evidence that the application needs host authority. The team compares the image digest, runtime version, Pod security context, and seccomp setting between revisions. It reproduces the failure in staging with the same node image, then observes the specific denied operation using the team's existing runtime diagnostics. Image pull and CRI connectivity are eliminated because the process starts and reaches the failing code path. The operation is required by this release, but unrelated capabilities and host access are not. The resolution is an owned, narrow seccomp adjustment for the required call, tested with the normal non-root identity and dropped capabilities. The platform team stages the profile on eligible nodes, tests a canary, confirms readiness and the expected application operation, and records the previous profile for rollback. Privileged mode is rejected because it would broaden access far beyond the observed need. If the operation cannot be isolated safely, the release is held while the application owner changes the dependency; an urgent ticket does not turn uncertainty into justification for host access.

:::predict The new order API exits after process creation. Its event identifies a seccomp denial; the previous image runs on the same node, and image retrieval and runtime connectivity succeeded. Which response matches this evidence without granting broad host access?
Allow the identified required syscall in a reviewed profile, retain the other restrictions, and test the canary before rollout. The process reached application startup and the denial is specific, so the profile is the implicated control. Privileged mode would also bypass unrelated protections and does not follow from the evidence.
:::

:::warning Common pitfalls
- **Treating a container as a virtual machine.** Containers share the node kernel. Patch and isolate nodes as part of workload security.
- **Using privileged mode to clear a denial.** Identify the failed operation and grant a narrow control where justified.
- **Assuming all runtime defaults match.** Test profiles against the actual runtime implementation and release.
- **Writing a custom seccomp profile without ownership.** Version, distribute, test, and roll it back like application configuration.
- **Leaving capabilities enabled because the image is trusted.** Image provenance does not prove that the process needs host privileges.
- **Changing runtime and workload policy together.** Separate changes so an incident can be diagnosed and rolled back cleanly.
:::

:::exam-lens Exam focus
- Trace container creation from kubelet through CRI to a node runtime.
- Distinguish runtime responsibilities from API server and scheduler responsibilities.
- Explain how seccomp, Linux capabilities, and security contexts constrain a process.
- Recognize why privileged containers weaken host isolation.
- Select a runtime or workload control based on a specific security need and compatibility test.
:::

## Summary

- Kubelet uses CRI to communicate with a node's container runtime.
- Containers share the node kernel, so runtime and kernel security affect workload boundaries.
- Non-root execution, capability reduction, seccomp, and mandatory access controls address different risks.
- RuntimeDefault is a practical baseline, but behavior depends on runtime and version.
- Privileged mode is a broad exception and should not be used to bypass diagnosis.
- Custom profiles and sandboxed runtimes need compatibility, rollout, and rollback planning.
