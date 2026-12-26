---
id: kcsa-l-013
exam: kubernetes-kcsa
exam_version: Current public CNCF KCSA Curriculum (unversioned)
objective_ids:
- kubernetes-kcsa-2.7
lang: en
title: Pod security through workload controls
summary: Apply Pod security context settings and namespace admission policy to limit
  process privileges without breaking an application rollout.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/security/pod-security-standards/
  title: Pod Security Standards (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Restricted policy is aimed at enforcing current Pod hardening best practices
  - Containers must be required to run as non-root users
- url: https://kubernetes.io/docs/tasks/configure-pod-container/security-context/
  title: Configure a Security Context for a Pod or Container (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Set the security context for a Pod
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
A regional online retailer has a payment API whose containers run as root because an old image writes temporary files under `/var`. A security review finds that the namespace also accepts privileged Pods. The platform team must reduce process privileges while giving the application team a clear path to fix the filesystem dependency.
:::

## What you need to know

### A Pod is a security boundary you configure

A Pod groups one or more containers that share networking and may share volumes. The Pod specification is therefore a useful place to set controls that apply consistently to its containers. A `securityContext` can be set on the Pod and on each container. Pod-level values cover settings that support Pod scope. Container-level values apply to that container, and where the same field is set at both levels, the container value takes precedence. A container override can weaken a well-intended Pod default, so admission policy and review must consider all containers, including init and ephemeral containers.

### Privilege, identity, and Linux capabilities

`runAsNonRoot: true` asks Kubernetes to ensure a container does not run as UID 0. `runAsUser` and `runAsGroup` select numeric identities for the process. Numeric IDs are often more predictable than image usernames because name lookup depends on the image's user database. The image must still grant those IDs access to required files. Changing the runtime user without testing writable paths can turn a security improvement into a failed startup.

Linux capabilities divide some traditional root powers into smaller units. A service that needs no special kernel action should drop all capabilities. If a real need remains, add only the named capability after documenting it. The Restricted Pod Security Standard requires dropping `ALL` and permits only `NET_BIND_SERVICE` to be added back. That capability supports binding to low-numbered ports without giving the process every capability. Avoid adding it merely because an older image listens on port 80. The application can often listen on an unprivileged port and let a Service route traffic to it.

`allowPrivilegeEscalation: false` prevents a process from gaining more privilege than its parent through mechanisms such as set-user-ID binaries. Kubernetes documents that the field defaults to true when omitted. It cannot be set consistently with a privileged container or one that has `CAP_SYS_ADMIN`. This setting is not the same as running as non-root. A non-root process can still benefit from limiting escalation, and a privileged process defeats many other controls.

### Filesystem and kernel controls

`readOnlyRootFilesystem: true` prevents writes to the container's root filesystem. It limits what an attacker can change in the image filesystem after compromise, but the application may still need writable scratch space, sockets, or state. Mount an explicit writable volume at the required path, set its ownership and permissions deliberately, and test upgrades. A writable mount remains writable even if the image root is read-only.

Seccomp filters system calls made from userspace into the Linux kernel. Kubernetes can use a runtime-provided default profile or a node-local profile. The Restricted standard accepts `RuntimeDefault` or `Localhost`, and rejects an absent profile or `Unconfined` for the applicable Linux policy. Runtime defaults can differ between runtimes and versions. Begin with the default profile, then investigate denials with node and application logs before considering a narrower local profile.

### Namespace policy and Pod Security Standards

Pod Security Standards define three policy levels. `Privileged` is intentionally unrestricted. `Baseline` blocks known privilege escalations while retaining broad compatibility. `Restricted` applies tighter hardening requirements, including non-root execution, capability restrictions, privilege escalation prevention, and seccomp requirements. These levels help teams choose a consistent policy target rather than inventing unrelated checks for each service.

Pod Security Admission applies these standards to namespaces using labels. Its modes have distinct purposes: `enforce` rejects nonconforming Pods, `audit` records violations in audit events, and `warn` returns a warning to the requester. A team can first use warning and audit modes to discover incompatible workloads, then move a namespace to enforcement after owners remediate them. Admission evaluates Pod creation and modification requests; it does not rewrite an existing Pod into a compliant form.

An enforcement failure should trigger a controlled fix, not a broad permanent exception. Identify the rejected field and test the revised workload in a representative namespace. If a legacy exception is necessary, isolate it in a narrowly scoped namespace with an owner and removal date. Restrict who can change namespace labels.

### Compare controls by the risk they reduce

| Control | Main effect | Operational check |
|---|---|---|
| `runAsNonRoot` and numeric user | Avoids UID 0 process execution | Confirm image files are readable and required directories writable |
| Drop capabilities | Removes selected kernel privileges | Add back only a capability with a demonstrated need |
| `allowPrivilegeEscalation: false` | Blocks privilege gain through process execution | Check for privileged mode and `CAP_SYS_ADMIN` conflicts |
| Read-only root filesystem | Limits writes to image layers | Mount explicit writable paths and test application behavior |
| Seccomp profile | Restricts system calls | Confirm runtime support and observe denials |
| Pod Security Admission | Enforces a namespace policy at admission | Stage with warning and audit before enforcement |

## How it works in practice

The payment API owner identifies that only `/tmp` needs to be writable. The image is changed to run as UID 10001, while a mounted `emptyDir` supplies temporary storage. The team adds a Pod-level seccomp default and container-level execution limits. It then tests startup, readiness, file writes, and normal traffic in staging before changing the production namespace policy.

```yaml
apiVersion: v1
kind: Pod
metadata:
  name: payment-api
  namespace: payments
spec:
  securityContext:
    runAsNonRoot: true
    runAsUser: 10001
    runAsGroup: 10001
    seccompProfile:
      type: RuntimeDefault
  containers:
    - name: api
      image: registry.example.invalid/payments/api:4.8.2
      ports:
        - containerPort: 8080
      securityContext:
        allowPrivilegeEscalation: false
        readOnlyRootFilesystem: true
        capabilities:
          drop:
            - ALL
      volumeMounts:
        - name: scratch
          mountPath: /tmp
  volumes:
    - name: scratch
      emptyDir: {}
```

The example illustrates the fields and their placement. In production, the team must use its real image reference and validate the image's UID, file permissions, writable paths, probes, and resource settings. `emptyDir` is Pod-scoped temporary storage; it is not durable across Pod replacement. If the service needs durable data, use an appropriate storage design and assess its access controls separately.

Before applying, inspect the rendered object and policy labels:

```sh
kubectl apply --dry-run=server -f payment-api.yaml
kubectl get namespace payments --show-labels
kubectl diff -f payment-api.yaml
```

Server-side dry run can reveal schema or admission rejection without persisting the object, provided the API server supports the operation. `kubectl diff` helps review the proposal. Neither proves the application works. Deploy to staging, inspect events and logs, and exercise key behavior. Verify process identity and filesystem behavior through approved diagnostics.

When staging is clean, the platform team can label the namespace for a policy level. Use versioned labels that match the intended Kubernetes minor version, so upgrades do not silently change applied rules. Manage labels through the same controlled configuration process as other security policy. If admission rejects a controller template, inspect workload events and fix the source manifest or chart. A live Pod edit will not persist when its controller recreates it.

## Worked incident: evidence before change

A billing service is moved to a new image and starts failing its readiness check. The Pod is running, its container uses a non-root UID, and the event reports a write failure under the application cache directory. The old image used a different directory layout. One engineer suspects that the Restricted profile blocked the Pod, but the Pod exists and the process is running. Another suggests removing the namespace policy. The team compares the new image's expected writable paths with the Pod volume mounts and security context. It finds that the cache path is on the read-only root filesystem and no writable volume is mounted there. No admission warning or rejection appears for this request. The evidence therefore points to filesystem configuration after admission, not a profile enforcement failure. The owner adds a dedicated writable temporary volume at the documented cache path, retains non-root execution and the capability restrictions, and tests both startup and a representative billing operation. They verify the Pod template and resulting mount in staging before rolling the deployment. The namespace policy remains in place. If the application does not need persistent cache data, the team selects temporary storage appropriate to the workload rather than making the entire root filesystem writable. This decision changes one narrow write location and preserves the remaining hardening settings. The ticket captures the image revision, path, test result, and rollback image so later updates do not repeat the same guesswork.

:::predict A billing Pod is admitted and running as non-root, but readiness fails on a write to its cache path. The new image changed directory layout, and the root filesystem is read-only. What is the evidence-based fix?
Mount a dedicated writable volume at the cache path, then test the billing operation while preserving the non-root identity and other restrictions. The Pod passed admission and reached the application, so removing namespace policy would not address the observed filesystem write failure.
:::

:::warning Common pitfalls
- **Setting only `runAsUser`.** UID selection does not force admission to require non-root execution. Set `runAsNonRoot` and ensure the image's configured user is compatible.
- **Assuming the Pod-level context wins.** A container-level value overrides a conflicting Pod-level value for overlapping settings. Review every app, init, and ephemeral container.
- **Leaving escalation implicit.** The documented default is true when the field is omitted. Set false when compatible, then check for privileged mode and `CAP_SYS_ADMIN` conflicts.
- **Making the root filesystem read-only without testing.** The process may need a temporary directory, cache, or socket. Provide narrow writable mounts and exercise them in staging.
- **Treating a warning as enforcement.** Warn and audit modes help discovery. Only enforce mode rejects a nonconforming request.
- **Relaxing policy for an entire cluster after one failure.** Find the specific workload requirement and isolate any justified exception to the smallest namespace and owner group.
:::

:::exam-lens Exam focus
- Distinguish Pod-level and container-level security context settings, including override behavior.
- Relate non-root identity, capabilities, privilege escalation, read-only filesystems, and seccomp to the risks they reduce.
- Compare Privileged, Baseline, and Restricted policy intent.
- Explain how namespace admission enforcement differs from audit and warning modes.
- Identify why admission policy, image design, runtime behavior, and node configuration must be reviewed together.
:::

## Summary

- Pod security context settings constrain identity, privilege, filesystem writes, and kernel calls.
- Container-level values can override Pod-level values where settings overlap.
- Restricted policy requires specific hardening controls and has compatibility costs that should be tested.
- Pod Security Admission can warn, audit, or reject requests according to namespace labels.
- Stage changes, inspect admission feedback, and validate application behavior before enforcing policy in production.
