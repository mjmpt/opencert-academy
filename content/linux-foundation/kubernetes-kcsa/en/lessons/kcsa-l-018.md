---
id: kcsa-l-018
exam: kubernetes-kcsa
exam_version: Current public CNCF KCSA Curriculum (unversioned)
objective_ids:
- kubernetes-kcsa-3.1
lang: en
title: Apply Pod Security Standards to workload design
summary: Choose Pod settings that align with the Baseline or Restricted security profile.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/security/pod-security-standards/
  title: Pod Security Standards
  checked: '2026-12-13'
  expect:
  - Privileged Containers
  - HostPath Volumes
  - runAsNonRoot
- url: https://kubernetes.io/docs/tasks/configure-pod-container/security-context/
  title: Configure a Security Context for a Pod or Container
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

## Scenario

A municipal transit agency has consolidated dozens of application namespaces into a managed cluster. An internal review finds a maintenance Pod running as root with host networking, and a developer asks to keep that design because it makes packet troubleshooting easy. The platform team needs a safer workload baseline while preserving a documented path for exceptional workloads.

## What you need to know

### Standards describe allowed Pod shapes

Pod Security Standards define three policy levels for Pod specifications: Privileged, Baseline, and Restricted. Privileged is intentionally permissive. Baseline blocks known privilege escalations while retaining broad compatibility. Restricted applies a more tightly constrained set of controls and is aimed at hardening. These are profiles for admission policy. They do not replace node security, identity policy, image controls, network segmentation, or application review.

The levels are cumulative in intent: a Pod that meets Restricted should also satisfy the less restrictive baseline controls. Baseline disallows privileged containers, host namespaces, hostPath volumes, and many dangerous capability additions. Restricted includes stricter requirements such as running as non-root and dropping Linux capabilities. Some controls depend on platform support and Kubernetes version. Administrators should consult the versioned standard matching their cluster, especially when adopting newly added controls.

### Why host access changes the threat boundary

A privileged container can disable many container isolation mechanisms. Host network, process ID, and IPC namespaces expose aspects of the node namespace to the workload. A hostPath mount gives the container a path from the node filesystem. Each feature creates a route from a compromised application toward the host or other workloads. It may also make scheduling onto another node behave differently because local paths and interfaces differ.

These settings are not automatically malicious. Node agents and low-level observability tools can have legitimate operational needs. The security decision is whether the workload requires the access, whether a narrower interface exists, and what happens if its image or process is compromised. A troubleshooting request should usually be met with scoped diagnostics, node logs, or approved ephemeral debugging rather than a permanently privileged application Pod.

### Security context controls operate at different scopes

A Pod-level `securityContext` provides defaults for its containers. A container-level context can set or override relevant process controls for that container. `runAsNonRoot` asks Kubernetes to ensure the process does not run as UID 0. `runAsUser` and `runAsGroup` specify numeric identities. These settings work only if the image and mounted files support the selected identity. A hardened manifest that cannot read its own files may be operationally unusable, so verify ownership and startup behavior.

`allowPrivilegeEscalation: false` prevents a process from gaining more privilege than its parent through mechanisms such as set-user-ID binaries. Linux capabilities divide traditional root powers into individual privileges. A safer workload drops all capabilities, then adds a specific capability only when justified and permitted by the selected profile. Seccomp filters system calls, while AppArmor and SELinux can add mandatory access controls where enabled. These are complementary controls, not interchangeable fields.

Pod Security Standards also constrain fields such as host ports, proc mount, volume types, seccomp profiles, and Linux capabilities. Restricted workloads generally need an explicit seccomp profile selection such as RuntimeDefault, along with non-root execution and dropped capabilities. The exact allowed fields are profile and version dependent. Do not cargo-cult a field from an old blog post; validate against the active upstream standard and cluster admission behavior.

| Design choice | Baseline profile | Restricted profile | Security implication |
|---|---|---|---|
| Privileged container | Forbidden | Forbidden | Avoids disabling most container isolation |
| Host namespaces | Forbidden | Forbidden | Keeps Pod networking and process view separate from node namespaces |
| hostPath volume | Forbidden | Forbidden | Prevents direct Pod access to arbitrary node paths |
| Run as non-root | Not generally required by Baseline | Required through profile controls | Reduces impact of process compromise |
| Linux capabilities | Only limited additions are allowed | Drop all, with narrow permitted additions | Limits kernel privileges available to a process |

## How it works in practice

A reporting API only needs to read a mounted claim and listen on its container port. The team removes host networking and hostPath, then tests a non-root identity against the image. An illustrative Pod fragment is:

```yaml
apiVersion: v1
kind: Pod
metadata:
  name: report-api
  namespace: reporting
spec:
  securityContext:
    runAsNonRoot: true
    seccompProfile:
      type: RuntimeDefault
  containers:
    - name: api
      image: registry.example.invalid/report-api:1.4
      securityContext:
        allowPrivilegeEscalation: false
        capabilities:
          drop:
            - ALL
        runAsNonRoot: true
      volumeMounts:
        - name: data
          mountPath: /var/lib/report
          readOnly: true
  volumes:
    - name: data
      persistentVolumeClaim:
        claimName: report-data
```

The image reference is illustrative. The manifest contains no host namespace settings, privileged mode, or hostPath. A read-only mount limits writes through this mount, but it does not make the underlying data inaccessible to other authorized consumers. The team should verify that the application can run with its image's configured user, that the claim's filesystem permissions permit reading, and that logs do not disclose the records.

A change workflow can check manifests before deployment and test admission in a non-production namespace. For example, inspect the workload and namespace labels, apply the manifest in a test cluster with the intended admission configuration, and review rejection messages. Pod Security Admission uses namespace labels to select enforcement behavior, but the labels and modes are managed separately from the Pod spec. A valid Pod manifest can still be rejected by policy. Conversely, an admitted Pod is only known to satisfy the configured profile version and mode, not every security requirement in the organization.

When a workload fails under Restricted, identify the exact forbidden field and its purpose. If the application needs a Linux capability, determine whether the operation can be redesigned or whether a narrow allowed capability suffices. If it needs host access, consider a separately managed node agent with constrained privileges and a reviewed deployment process. Do not weaken an entire namespace to accommodate one workload without understanding the resulting exposure. Keep exceptions explicit, scoped, time-bound, and monitored.


A rollout should also account for application compatibility. Test the chosen profile against startup, health checks, mounted files, and required Linux capabilities in a representative namespace. Record the exception owner, scope, review date, and rollback path so temporary access does not become an undocumented permanent setting.

## Common pitfalls

- **Assuming Baseline means fully hardened.** It blocks important escalations but permits more workload shapes than Restricted. Select the level based on workload risk.
- **Setting `runAsNonRoot` without testing the image.** Verify image user metadata, file ownership, startup scripts, and mounted data permissions.
- **Adding hostPath to solve a file access problem.** Correct the claim, mount, or application path instead of exposing node files.
- **Leaving capabilities at their image defaults.** Drop unnecessary capabilities and add only what the workload genuinely requires.
- **Treating an admission pass as a complete security review.** Admission checks Pod fields, not storage encryption, vulnerable code, identity grants, or node patching.
- **Changing namespace policy broadly for one exception.** Isolate and document exceptional workloads so other teams retain the stronger baseline.

## Exam focus

- Compare Privileged, Baseline, and Restricted by the kinds of Pod behavior each allows.
- Recognize why privileged mode, host namespaces, and hostPath increase host exposure.
- Select security context fields for non-root execution, privilege escalation prevention, and capability reduction.
- Distinguish Pod-level defaults from container-level process settings.
- Treat versioned profile enforcement as one layer in a broader workload security design.

## Summary

- Pod Security Standards provide Privileged, Baseline, and Restricted profiles.
- Baseline blocks hostPath, privileged containers, and host namespaces.
- Restricted adds stronger requirements, including non-root execution and tight capability control.
- Security context settings must be tested with the actual image and mounted files.
- Admission conformance does not prove the image, node, identity, or data path is safe.
- Use narrow, reviewed exceptions when workloads truly need expanded host access.
