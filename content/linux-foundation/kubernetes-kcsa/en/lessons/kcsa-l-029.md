---
id: kcsa-l-029
exam: kubernetes-kcsa
exam_version: Current public CNCF KCSA Curriculum (unversioned)
objective_ids:
- kubernetes-kcsa-4.4
lang: en
title: Containing malicious code in a compromised workload
summary: Trace how code execution inside a Pod can reach credentials, neighboring
  workloads, and node resources, then apply layered containment.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/tasks/configure-pod-container/security-context/
  title: Configure a Security Context for a Pod or Container (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Set the security context for a Pod
- url: https://kubernetes.io/docs/concepts/security/pod-security-standards/
  title: Pod Security Standards (Kubernetes)
  checked: '2026-12-13'
  expect:
  - The Restricted policy is aimed at enforcing current Pod hardening best practices
- url: https://kubernetes.io/docs/concepts/security/security-checklist/
  title: Security Checklist (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Security Checklist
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
A regional retailer receives an alert that a public image-processing endpoint launched an unexpected shell process. The application Pod has no host mounts, but it can read a mounted API token and make outbound connections. The response team must stop the activity, preserve evidence, and prevent a redeployed replica from repeating the same exposure.
:::

## What you need to know

### Execution is a path, not a single event

Malicious code execution means an attacker can cause a process to run with the authority available to the compromised application. It can follow an exploitable bug, unsafe plugin, compromised dependency, writable upload directory, or stolen deployment credential. The first question is not whether the image is “secure.” Ask what identity the process has, which files and credentials it can read, what kernel interfaces it can use, and which network peers it can reach.

A container is process isolation provided by the runtime and operating system, not a miniature virtual machine with a separate kernel. Identity, namespaces, capabilities, seccomp, mandatory access controls, and resource limits reduce impact but do not prove code is harmless.

### Identity and privilege

Use a dedicated non-root user for application processes where the image supports it. Kubernetes security context fields such as `runAsNonRoot`, `runAsUser`, and `runAsGroup` express the intended process identity. `allowPrivilegeEscalation: false` prevents a process from gaining more privilege through mechanisms such as set-user-ID binaries, subject to documented incompatibilities with privileged mode and `CAP_SYS_ADMIN`. If omitted, that setting defaults to true. A restrictive baseline must set it deliberately rather than rely on an assumed default.

Linux capabilities divide traditionally broad root privileges into narrower permissions. A service that binds to an unprivileged port generally does not need a large capability set. Drop capabilities the program does not require, then add only a specific capability when a tested requirement exists. `privileged: true` gives a container extensive host-like access and bypasses important isolation boundaries. It should not be a routine workaround for file permission errors.

### Filesystem and kernel controls

A read-only root filesystem blocks writes to the image filesystem. Applications that need scratch space should receive a narrowly scoped writable volume, such as an `emptyDir`, mounted only at the required path. This makes persistence through an altered image layer harder and clarifies where runtime data can appear. It does not prevent an attacker from using an allowed writable mount, stealing credentials, or sending data over the network.

Seccomp can restrict system calls available to a process. AppArmor and SELinux can add mandatory access controls where the node and runtime are configured to enforce them. These mechanisms operate at different layers and have different policy languages. A successful Pod admission does not prove that the selected profile is active on every node. Verify cluster and runtime support, then confirm the effective process configuration.

### Pod Security Standards and admission

Pod Security Standards define the Privileged, Baseline, and Restricted profiles. The Restricted profile represents stronger restrictions for common workloads, including requirements around privilege, identity, capabilities, and security settings. Pod Security Admission applies these standards at namespace scope through labels that select enforcement, audit, and warning behavior. Enforcement can reject a new Pod specification; it does not inspect application source code or continuously scan a running process.

Admission policy can stop a controller from recreating a workload that requests a prohibited host namespace or privileged mode. It cannot remove an unsafe mount from a running process. Handle both the live Pod and its controller template. Test the profile in a staged rollout, then monitor denied requests.

### Credentials and persistence

A compromised process can read any mounted credential that its user and filesystem permissions permit. Prefer short-lived, narrowly scoped credentials and mount them only into the container that needs them. Avoid mounting a service account token when the process does not call the Kubernetes API. Kubernetes Secret objects are not automatically safe merely because their values are base64 encoded; access controls and encryption configuration matter. Secret handling belongs in the threat model alongside process privileges.

A replica controller may replace a deleted Pod from its template. If the template still contains the vulnerable image, permissive context, or exposed token, deletion alone only resets the attacker’s foothold temporarily. Preserve relevant logs and metadata according to incident procedure, isolate or scale the workload under incident command, correct the source manifest or image, and verify the replacement. Avoid ad hoc edits that disappear at the next rollout.

### Compare controls by the failure they address

| Control | Main effect | Does not establish |
|---|---|---|
| Non-root identity and capability limits | Reduces process authority | Safe application code or safe credentials |
| Read-only root filesystem | Limits writes to the image layer | No writes to mounted volumes |
| Seccomp or MAC profile | Restricts selected kernel or file actions | Correct policy coverage without runtime verification |
| Pod Security Admission | Rejects Pod specifications outside a namespace profile | Runtime detection or source-code analysis |
| Image provenance and scanning | Improves confidence in artifact origin and known issues | That a running process cannot be exploited |
| NetworkPolicy | Limits selected Pod network flows when supported | Process identity or all node-level traffic |

## How it works in practice

The retailer first confirms which controller owns the affected Pod and records the image digest, Pod events, relevant audit records, and application logs. Incident responders use the organization’s process for evidence preservation. They then restrict traffic to the workload using the supported network controls and revoke or rotate the exposed credential. If continued operation would threaten other systems, they coordinate a controlled scale-down or isolation with the service owner.

The corrected Deployment template should set a low-privilege identity and disable privilege escalation. Adapt this fragment to the image’s required UID, writable paths, and cluster policies:

```yaml
spec:
  securityContext:
    runAsNonRoot: true
    runAsUser: 10001
    runAsGroup: 10001
    seccompProfile:
      type: RuntimeDefault
  containers:
  - name: processor
    image: registry.example.invalid/image-worker@sha256:REPLACE_WITH_REVIEWED_DIGEST
    securityContext:
      allowPrivilegeEscalation: false
      readOnlyRootFilesystem: true
      capabilities:
        drop: ["ALL"]
    volumeMounts:
    - name: scratch
      mountPath: /work
  volumes:
  - name: scratch
    emptyDir: {}
```

Verify that the application runs under the selected identity, writes only to `/work`, and does not need a capability. Test representative traffic and inspect denied writes before rollout. Mount only required writable paths.

The operator can inspect the resulting Pod and container state with standard Kubernetes commands:

```sh
kubectl get pod -n media -l app=image-worker -o wide
kubectl describe pod -n media image-worker-7f6b8d7c9f-km2r4
kubectl get deployment -n media image-worker -o yaml
kubectl logs -n media image-worker-7f6b8d7c9f-km2r4 --previous
```

`describe` helps correlate scheduling and container events. `--previous` requests logs from the prior terminated container instance when available. Neither command alone proves that an attacker is gone. Check the owning Deployment or other controller because a replacement Pod inherits its template. Compare the live Pod spec with the approved manifest and inspect service account settings, volume mounts, environment references, and image identity.

A controlled rollout can replace compromised instances after remediation. Verify the new Pod security context, readiness, and expected service behavior. Review events and telemetry for repeated anomalies. If an application needs an exception, document the path, owner, and review date instead of relaxing the whole Pod.

## Case review

The incident evidence must distinguish controls from outcomes. A non-root identity and dropped capabilities constrain some actions. A writable mount remains a place the process may alter files, and a mounted token may grant API access according to its permissions. Admission checks can reject future Pod specifications but do not continuously inspect a process. Identify the owning controller, capture the image and Pod configuration, and compare them with the approved version. Then coordinate isolation, credential response, and template correction. Verify the replacement configuration and application behavior, since an overly broad hardening change can also interrupt legitimate writes.

:::predict Evidence: a running container is non-root with all capabilities dropped, but its writable volume contains a newly created executable and a service account token is mounted. Which claim is justified by the hardening settings?
The settings reduce selected process authority, but they do not prove the workload is safe or prevent writes to the mounted volume. Investigate the executable’s provenance and process activity, review whether the token is required and exposed, and check the controller template. Avoid claiming that non-root or a read-only root filesystem removed the foothold.
:::

:::warning Common pitfalls
- **Treating a container as a VM.** A container shares the host kernel. Use layered controls and keep the runtime and nodes maintained.
- **Assuming the default blocks privilege escalation.** The documented default is true when the field is absent. Set the required value explicitly.
- **Deleting only the running Pod.** A controller can recreate it from an unchanged vulnerable template. Fix the template and artifact.
- **Setting a read-only root and ignoring writable mounts.** Attackers can still alter data in mounted volumes. Inventory every mount and its permissions.
- **Disabling all service account access without checking dependencies.** First determine whether the application calls the API, then scope or disable the token intentionally.
- **Calling an admission profile runtime protection.** Admission evaluates Pod specifications. Pair it with runtime monitoring and incident response.
:::

:::exam-lens Exam focus
- Trace the possible impact after code runs inside a container, including identity, capabilities, mounts, credentials, and network reach.
- Choose security context settings that reduce privilege without assuming they repair vulnerable code.
- Distinguish Pod admission controls from runtime enforcement and detection.
- Explain why controller templates and image sources must be remediated along with a compromised replica.
- Recognize that a read-only root filesystem still permits writes to explicitly mounted writable volumes.
:::

## Summary

- Execution impact depends on the process authority and reachable resources.
- A container shares the node kernel, so container boundaries need multiple supporting controls.
- Non-root identity, dropped capabilities, seccomp, and read-only filesystems reduce selected risks.
- Pod Security Admission constrains submitted Pod specifications at namespace scope.
- A controller can recreate a compromised workload until its template and image are corrected.
- Treat credentials, writable mounts, and network paths as part of the same incident boundary.
