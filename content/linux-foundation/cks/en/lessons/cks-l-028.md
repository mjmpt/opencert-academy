---
id: cks-l-028
exam: cks
exam_version: CKS Curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- cks-4.1
lang: en
title: Meet Restricted Pod requirements in workload templates
summary: Apply Pod-level security settings that satisfy Restricted policy and diagnose admission failures
  in container templates.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/security/pod-security-standards/
  title: Pod Security Standards (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Containers must be required to run as non-root users
  - Privilege escalation
  - Capabilities
- url: https://kubernetes.io/docs/tasks/configure-pod-container/security-context/
  title: Container security context
  checked: '2026-12-13'
  expect:
  - runAsUser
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
A software company has enabled Restricted warnings in its payments namespace. The next release includes an init container that still runs as root, while the application container requests a Linux capability for an old startup script. The deployment team needs to update the Pod template, preserve the service behavior, and understand which fields are checked across every container.
:::


:::predict A deployment is rejected under Restricted; admission names a missing seccomp profile and a container that allows privilege escalation, while its image runs as a non-root UID; what is the minimum useful template correction?
Set an allowed seccomp profile and explicitly set allowPrivilegeEscalation to false in the relevant container security context, then reapply and inspect the next admission result. The UID evidence already satisfies the non-root requirement, so changing the image user alone would leave both reported violations.
:::

## What you need to know

### Requirements apply to the whole Pod

Restricted policy contains all Baseline checks and adds hardening controls. It examines the Pod specification, including regular containers, init containers, and ephemeral containers where the control applies. A single noncompliant container can cause the Pod to fail validation. Do not review only the main application container. Sidecars and initialization steps are part of the same security boundary.

The standard permits some fields to be specified at Pod level so that all containers inherit the intended setting. A container-level setting can also express a deliberate choice. When a Pod-level value is set, avoid contradictory container values. A clear policy in the template makes review easier and reduces drift between workloads.

### Non-root execution and privilege escalation

Restricted requires that containers run as non-root. `runAsNonRoot: true` expresses that the runtime must not launch the container as UID 0. An image that declares a non-root user is useful, but a policy-compliant Pod should state the intended constraint. If the image uses a numeric user, ensure that the configured identity is valid for the image and its file permissions.

Restricted also requires `allowPrivilegeEscalation: false` for Linux containers. This limits a process from gaining more privilege than its parent through mechanisms such as set-user-ID or set-group-ID files. It does not mean every process is harmless or that the container has no access to its mounted data. Combine it with a non-root identity, least privilege, and carefully selected mounts.

### Seccomp and Linux capabilities

Restricted requires an explicit seccomp profile. The allowed types are `RuntimeDefault` and `Localhost`. The runtime default applies the container runtime's default profile. A Localhost profile names a profile installed on the node. Choose Localhost only when node provisioning reliably distributes the profile. An absent profile or `Unconfined` does not meet the Restricted requirement.

Containers must drop `ALL` capabilities. Restricted permits adding back only `NET_BIND_SERVICE`. Linux capabilities divide selected privileged operations into narrower units, but each added capability expands what a process can do. If an application asks for another capability, investigate whether it can instead change its port, file ownership, or design. Do not add a capability just to silence a startup error without understanding the operation.

### Other important checks

Restricted limits host namespace sharing, hostPath volumes, host ports, and volume types. The allowed volume types include common choices such as ConfigMap, CSI, DownwardAPI, emptyDir, ephemeral, persistentVolumeClaim, and projected volumes. A Pod using an unsupported volume type may fail even when its security context is correct. The profile also addresses fields such as proc mount behavior and volume group handling. Check the current versioned requirements rather than assuming a remembered list is complete.

Policy enforcement and runtime behavior are separate. A Pod may pass admission and later fail because an image cannot write to its data directory under a non-root UID. Validate filesystem ownership and application startup in a representative environment. Conversely, making an application work by granting broader privileges can undermine the control. Prefer adjusting the image or mounted path to support the selected identity.

## How it works in practice

The payments team reviews the init container, application container, and sidecar. It removes the obsolete startup step that required privileged access, updates the image to run with a stable non-root identity, and specifies shared Pod defaults. The reduced template looks like this:

```yaml
apiVersion: v1
kind: Pod
metadata:
  name: payments-check
spec:
  securityContext:
    runAsNonRoot: true
    seccompProfile:
      type: RuntimeDefault
  containers:
  - name: app
    image: registry.example.invalid/payments/app:4.2
    securityContext:
      allowPrivilegeEscalation: false
      capabilities:
        drop:
        - ALL
      runAsUser: 10001
  initContainers:
  - name: prepare
    image: registry.example.invalid/payments/prepare:4.2
    securityContext:
      allowPrivilegeEscalation: false
      capabilities:
        drop:
        - ALL
      runAsUser: 10001
```

The example declares a non-root Pod default and a non-root numeric user for each container. Both containers disable privilege escalation and drop all capabilities. The Pod-level seccomp setting supplies the profile for containers that do not override it. The team still needs to confirm that the images actually support UID 10001 and that no init step needs a different writable directory.

Before enforcement, apply the template in a namespace with Restricted warning and audit labels. Review warning output and server events, then test the workload's readiness and file writes. If the Pod is rejected, read the admission message and compare the named field with the applicable profile. If it is admitted but crashes, inspect container logs and filesystem permissions. These are different failure classes and require different fixes.

Use a controlled release to check the Deployment's rollout. Verify the new ReplicaSet has ready Pods, confirm service health, and retain the prior known-good image for rollback. When the namespace is ready, change its policy to enforce the chosen Restricted version. Test ephemeral debugging workflows as well, because a debug container is still a Pod container and may be subject to the same requirements.

## Comparison

| Control | Restricted expectation | Operational check |
|---|---|---|
| User identity | Require non-root execution | Confirm image and volume permissions support the UID |
| Privilege escalation | Set `allowPrivilegeEscalation` to false | Remove dependence on set-user-ID behavior |
| Seccomp | Set `RuntimeDefault` or `Localhost` | Ensure a named Localhost profile exists on every target node |
| Capabilities | Drop `ALL`; add only `NET_BIND_SERVICE` if needed | Identify the exact operation before changing the application |
| Volumes | Use types allowed by the policy | Review Pod volumes as well as container settings |

:::warning Common pitfalls
- **Hardening only the main container.** Inspect init, sidecar, and ephemeral containers too.
- **Setting non-root without testing writes.** Validate image ownership and mounted directory permissions.
- **Leaving seccomp unset.** Restricted needs an explicit allowed profile at Pod or container scope.
- **Dropping capabilities on one container only.** Check all containers and preserve only a specifically justified permitted capability.
- **Confusing admission success with application health.** Verify readiness and service behavior after the policy check.
- **Using a Localhost profile without node consistency.** Distribute and validate that profile through node management first.
:::

:::exam-lens Exam focus
- Map Restricted requirements to user identity, escalation, seccomp, capabilities, and volumes.
- Determine why a Pod fails when any included container violates a requirement.
- Distinguish admission rejection from a runtime startup or permissions problem.
- Select a safe remediation that preserves least privilege instead of granting broad access.
:::

## Summary

- Restricted checks the complete Pod, including its containers and volumes.
- Set non-root execution, disable privilege escalation, configure seccomp, and drop unnecessary capabilities.
- Verify image and volume permissions before enabling enforcement.
- Use admission messages for policy failures and runtime evidence for application failures.
- Confirm health and rollback readiness during the policy rollout.
