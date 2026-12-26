---
id: cks-l-026
exam: cks
exam_version: CKS Curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- cks-3.4
lang: en
title: Apply AppArmor profiles to Kubernetes containers
summary: Prepare node profiles and attach an AppArmor policy to a workload while checking enforcement and application
  compatibility.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/tutorials/security/apparmor/
  title: Restrict a Container's Access to Resources with AppArmor (Kubernetes)
  checked: '2026-12-13'
  expect:
  - appArmorProfile
  - localhostProfile
- url: https://kubernetes.io/docs/tutorials/security/seccomp/
  title: Restrict a Container's Syscalls with seccomp (Kubernetes)
  checked: '2026-12-13'
  expect:
  - seccompProfile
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
A media company runs a thumbnail service that should read images from a mounted input directory and write results to a separate output directory. An internal review finds that the process can access unrelated paths on its node. The Linux team proposes AppArmor, and the Kubernetes team needs a safe way to distribute, select, and verify the profile across the worker pool.
:::


:::predict One container cannot write its cache directory after AppArmor enforcement, but its sibling container remains healthy; audit records show a denied write under the first container’s configured path and the profile is loaded on every eligible node; what is the focused resolution?
Review the application’s required cache path and add only that justified write permission to the profile, then reload and validate it through the approved node procedure. The container-specific denial and healthy sibling make a cluster-wide AppArmor disablement unjustified.
:::

## What you need to know

### AppArmor's role

AppArmor is a Linux security module that applies per-program access control through profiles. A profile can constrain operations involving files, capabilities, and other resources described by the policy. Kubernetes can request a profile for a container, but enforcement depends on host support and profile availability. The API object alone cannot install a policy into every node's kernel.

AppArmor and seccomp solve related but different problems. AppArmor focuses on access rules associated with a program profile, such as which paths it may access. Seccomp filters system calls. A policy can use both because they reduce different kinds of exposure. Neither replaces Kubernetes authorization, Pod security settings, or host patching.

On Linux nodes, the kernel and userspace must support AppArmor, and the profile must be loaded on the node before a container that selects it starts. In a multi-node cluster, a workload may be scheduled on any eligible node. Therefore, profile deployment is a node lifecycle concern, not merely an application manifest concern. Provisioning automation should install and load a reviewed profile on every node in the pool and verify readiness before those nodes accept the workload.

Kubernetes exposes an AppArmor profile selection under the container security context. With the structured profile field, a profile type of `Localhost` names a profile installed on the node. `RuntimeDefault` selects the runtime's default AppArmor profile when supported. An unconfined setting opts out of AppArmor confinement for that container. Choose the narrowest suitable setting and confirm the behavior for the cluster version in use. Do not copy old annotation-based examples into a current manifest without checking the version-specific documentation.

### Profile design and compatibility

A useful profile starts from the service's legitimate behavior. List the paths the process reads, writes, and executes. Include the runtime libraries and temporary locations it requires. A thumbnail worker might read `/srv/incoming`, write `/srv/rendered`, and load shared libraries from standard system directories. The profile should deny access outside those needs where practical, while allowing normal startup, logging, and health reporting.

Profile design must account for mounts and process identity. A path rule does not grant access if Unix ownership or mode bits deny it. Conversely, ordinary file permissions do not prevent access to every other resource described by AppArmor. Verify both layers. If the application writes to a mounted volume, test the actual mount path and the application user in the Pod. Avoid using a broad wildcard merely to suppress a denial; establish why a path is needed and whether a narrower rule is possible.

A profile can run in complain mode during controlled policy development, where violations are recorded rather than denied, depending on the host's AppArmor tooling and policy setup. Complain mode is not the final enforcement state. Use it only in an isolated validation stage, review the events, then switch to an enforcing profile and repeat the workload tests. The exact commands for loading profiles vary by distribution, so use the operating system's documented AppArmor tooling and node image automation.

| Control | Primary boundary | Example question during review |
|---|---|---|
| AppArmor | Program access to host-visible resources described by its profile | Which mounted or host paths may this process access? |
| seccomp | System calls available to the process | Which kernel entry points does this process need? |
| Unix permissions | Ownership and mode checks on files | Which user and group may read or write this file? |

## How it works in practice

The platform team first prepares an AppArmor profile through its operating system configuration system. It reviews the policy with the service owner, loads it on each node in the target pool, and verifies that the profile name is present. For illustration, suppose the approved local profile is named `thumbnail-worker`. The Kubernetes manifest selects that profile for the application container:

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: thumbnail-worker
  namespace: media
spec:
  replicas: 2
  selector:
    matchLabels:
      app: thumbnail-worker
  template:
    metadata:
      labels:
        app: thumbnail-worker
    spec:
      containers:
      - name: worker
        image: registry.example.invalid/thumbnail-worker:2026.12.4
        securityContext:
          appArmorProfile:
            type: Localhost
            localhostProfile: thumbnail-worker
```

This is a manifest pattern, not a complete AppArmor policy. The profile is installed through the node's supported tooling. Confirm its name and load status on every eligible host, including autoscaled nodes. A source file alone is not proof it reached the kernel.

Next, the operator applies the Deployment in a test namespace and checks the Pod's admitted security context and node assignment. They then verify the container starts and run a test matrix: read a known input, write a thumbnail, emit logs, answer a health probe, and handle a malformed image safely. They also attempt expected-denial paths from the service's normal test harness, such as trying to read an unrelated mounted location, without using live sensitive data. The goal is to verify policy behavior, not to probe beyond authorized resources.

```sh
kubectl -n media apply -f thumbnail-worker.yaml
kubectl -n media get pods -l app=thumbnail-worker -o wide
kubectl -n media describe pod <pod-name>
kubectl -n media logs <pod-name> -c worker
```

The `describe` output helps correlate the container and node when startup fails. On the node, administrators use their distribution's AppArmor status and log tools to confirm the profile is loaded and to inspect denials. Kubernetes logs alone may not include the kernel-level detail needed. Access to node logs should follow the organization's administrative access controls.

For rollout, begin with a canary replica and monitor both user-facing errors and node denial records. If a valid image cannot be processed, identify the operation and path involved, determine whether the service should have that access, then revise the profile in review. Re-test on the same node image and container digest. Once the canary remains healthy, expand the Deployment gradually and confirm newly scheduled Pods land only on prepared nodes. Keep the prior profile version available for a controlled rollback.

Node provisioning is a key dependency. Teams commonly use an immutable node image or configuration management to install profile files and load them during boot. The profile release should have a version or checksum, and node readiness should not be declared until the expected profile is loaded. A rollout that updates the Deployment before the pool is prepared can produce startup failures that look like an application regression. Sequence the change: prepare nodes, verify profile state, then update the workload.

### Reviewing the final state

An operator should inspect the running Pod, the assigned node, and the profile state on that node. Confirm the container did not inherit an unexpected override and that the workload uses the intended image. Check that the security profile remains in the live object after admission. For a Deployment, ensure its Pod template carries the field, because the controller creates replacement Pods from that template.

An AppArmor policy does not make a container harmless. It cannot correct vulnerable application code, malicious image content, excessive Kubernetes permissions, or an exposed service. Use image provenance controls and least privilege alongside runtime restrictions. Keep a documented exception process for workloads that genuinely require different access, with an owner and review date.

:::warning Common pitfalls
- **Selecting a local profile before loading it everywhere.** Gate scheduling on node preparation and test autoscaled replacement nodes.
- **Assuming the manifest installs host policy.** Kubernetes selects a profile; node administration supplies and loads it.
- **Copying outdated annotations into a current template.** Use the current structured security context supported by the cluster version.
- **Allowing broad paths to silence denials.** Confirm the required operation and reduce the rule to the narrowest practical access.
- **Leaving a development profile in complain mode.** Move to enforcement and rerun functional checks before production rollout.
- **Treating AppArmor as a substitute for Unix permissions or seccomp.** Verify the combined controls at their respective boundaries.
:::

:::exam-lens Exam focus
- Explain the node prerequisite for a `Localhost` AppArmor profile.
- Identify where a container's AppArmor selection belongs in a Pod template.
- Compare AppArmor resource access rules with seccomp syscall filtering.
- Diagnose failures by correlating the Pod, assigned node, profile load state, and kernel evidence.
:::

## Summary

- AppArmor applies a Linux profile to constrain a program's access to resources.
- Kubernetes selects a profile for a container, while node administration installs and loads it.
- Every eligible node must have a consistent local profile before scheduling.
- Test real application paths under enforcement and revise policy through review.
- Combine AppArmor with seccomp and ordinary permissions for distinct boundaries.
