---
id: kcsa-l-006
exam: kubernetes-kcsa
objective_ids:
- kubernetes-kcsa-1.6
lang: en
title: Reduce risk in workload code and runtime settings
summary: Connect secure application development with Pod configuration that limits
  the impact of a compromised workload.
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
  - Privileged
  - Restricted
- url: https://kubernetes.io/docs/concepts/security/
  title: Security (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Concepts for keeping your cloud-native workload secure
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Current public CNCF KCSA Curriculum (unversioned)
---

:::brief Scenario
A healthcare software team receives an alert that a public-facing service is making unexpected outbound connections. The service runs in Kubernetes and processes appointment requests. The incident lead needs to reduce the blast radius while developers inspect a dependency and the application’s request handling.
:::

## What you need to know

### Application code is part of the security boundary

Kubernetes can isolate and manage workloads, but it does not repair unsafe application behavior. A vulnerable parser, exposed debug endpoint, weak authorization check, or compromised dependency can give an attacker code execution inside a container. A secure workload therefore starts with secure development practices: review code, keep dependencies current, test input handling, remove development-only endpoints, and build through a controlled pipeline.

The operating team should know which component owns each control. Developers own application logic and dependency updates. Platform teams provide build systems, cluster policies, and runtime defaults. Service owners decide exposure, data access, and operational response. This division must still leave a clear path for urgent remediation. If every security issue is assigned vaguely to “the platform,” application defects may remain unpatched while cluster controls are changed around them.

### Limit what a process can do

A container shares the host kernel, so container isolation does not mean a separate kernel or an absolute security wall. Pod and container settings can reduce privileges available to a process. Run the application as a non-root identity where feasible, avoid privileged mode, drop unneeded Linux capabilities, and use filesystem restrictions suitable for the application. A `securityContext` is a runtime configuration mechanism. It does not replace code review, patching, or authorization inside the application.

Pod Security Standards define policy levels that cluster administrators can use as a baseline. The Privileged profile is intentionally broad. Baseline blocks known privilege escalations while allowing common workload patterns. Restricted applies stronger constraints and is intended for workloads following hardening practices. Select a level that matches the namespace’s need, and test workloads before enforcement. An application that writes to its image filesystem or assumes root may need a code or packaging change rather than a permanent exception.

At Pod level, `runAsUser`, `runAsGroup`, and `runAsNonRoot` influence the identity used for processes. Container-level settings can refine configuration for a particular container. `allowPrivilegeEscalation: false` prevents a process from gaining more privilege through mechanisms such as setuid binaries, subject to the documented behavior and platform support. Linux capabilities split traditionally broad root powers into discrete privileges. Dropping all capabilities and adding only a specifically justified one reduces the process’s authority.

Seccomp, AppArmor, and SELinux can add system-call or mandatory access controls when supported and configured by the node environment. These controls have different mechanisms and profiles. Do not copy a profile from another workload without understanding its behavior. A profile that blocks required system calls can cause application errors; a permissive profile may add little protection. Validate both the policy and application behavior in a test environment, then monitor denials after rollout.

### Protect inputs, secrets, and service access

Application security also depends on limiting what a workload can reach. Use a dedicated Kubernetes ServiceAccount when the application needs API access, and grant only the required permissions. Disable automatic token mounting for a workload that does not need to call the Kubernetes API. Restrict network paths with controls supported by the cluster’s networking implementation. Keep credentials out of source code and image layers, and limit which containers and people can read them.

Input validation and output encoding remain application responsibilities. Validate data at trust boundaries, enforce authorization for every sensitive action, and avoid returning internal stack traces to clients. A reverse proxy or service mesh can add transport and traffic controls, but it cannot decide whether a user is allowed to view another patient’s record unless the application’s identity and authorization design supports that decision.

Use health checks and resource requests thoughtfully. They support availability and scheduling, not application correctness or security by themselves. A liveness probe that restarts a process does not remove malicious code. Resource limits can contain some resource exhaustion, but limits should be selected with workload measurements. Defensive controls should preserve enough evidence for detection: send application audit events and platform logs to protected, centrally managed storage, and avoid logging credentials or sensitive payloads.

| Control | Primary purpose | What it does not solve |
|---|---|---|
| Code review and dependency updates | Reduce defects and known vulnerable components | Runtime privilege or cluster access by themselves |
| Pod security context | Restrict process identity and kernel privileges | Authorization bugs in application logic |
| Pod Security Standards | Set namespace-level workload guardrails | Verify the application’s business rules |
| ServiceAccount RBAC | Limit Kubernetes API actions | Limit access to the application’s own database by itself |
| Network controls | Restrict permitted workload communication | Validate data or user authorization inside a request |

## How it works in practice

The healthcare team first identifies the service’s required behavior. The API reads configuration, writes temporary files under a designated directory, and does not call the Kubernetes API. Developers confirm it works as an unprivileged user. The platform team then applies a restrictive security context and avoids mounting an API token. This example shows key settings, but the image, writable path, namespace policy, and cluster support must be validated for the real service.

```yaml
apiVersion: v1
kind: Pod
metadata:
  name: appointment-api
  namespace: patient-services
spec:
  automountServiceAccountToken: false
  securityContext:
    runAsNonRoot: true
    runAsUser: 10001
    runAsGroup: 10001
    seccompProfile:
      type: RuntimeDefault
  containers:
  - name: api
    image: registry.example.internal/health/appointment-api@sha256:REPLACE_WITH_VERIFIED_DIGEST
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

Before rollout, check that the container actually starts with UID 10001, can read its required files, and writes only to the designated scratch mount. The `emptyDir` is ephemeral Pod storage, not durable patient data. Confirm the application does not need a capability that was dropped. If it does, document the reason and add only that capability rather than granting privileged mode. Validate that the cluster runtime supports the selected security features and that Pod Security Admission policy will accept the Pod.

For the network alert, preserve the current manifest and relevant events before changing the deployment. Compare the observed outbound destination with the service’s expected dependencies. Temporarily restrict egress only after confirming the operational impact and available network policy enforcement. Patch the vulnerable library, rebuild from reviewed source, scan and publish the new artifact, then deploy the selected digest. Monitor application errors and security events during the rollout. If compromise is suspected, rotate credentials the workload could access and investigate any other workload using the same identity.

This process treats containment and remediation as separate actions. Containment reduces exposure while evidence is gathered. Remediation removes the defect or unauthorized access path. A restart can clear a process but does not prove a compromised image or dependency has been replaced. A new Pod created from the same vulnerable artifact can reproduce the incident. Confirm the deployed artifact identity and its configuration after the change.

```oca-lab
{
  "id": "kubernetes-kcsa-006-case-branch",
  "type": "branch",
  "title": "Workload runtime correction",
  "start": "step1",
  "nodes": {
    "step1": {
      "prompt": "A Pod reports a directory permission failure and requests privileged mode. What is the narrowest safe response?",
      "choices": [
        {
          "label": "Keep privileged mode and add a broad hostPath mount.",
          "outcome": "The workload gains unnecessary host access.",
          "verdict": "avoid",
          "explain": "A broad host mount exposes more than the application directory and leaves the ownership issue unresolved."
        },
        {
          "label": "Remove privileged mode and correct the required writable path or ownership using the documented application need.",
          "outcome": "The application gets a writable path without blanket privileges.",
          "verdict": "best",
          "explain": "Match the path ownership to the runtime user and verify that startup succeeds under the required security context.",
          "next": "step2"
        }
      ]
    },
    "step2": {
      "prompt": "After the change, the Pod starts but violates the namespace security policy. What should the operator do?",
      "choices": [
        {
          "label": "Review the exact policy violation and adjust the workload to comply before rollout.",
          "outcome": "The replacement manifest can pass the required admission check.",
          "verdict": "best",
          "explain": "Read the rejected field and retest the corrected workload against the same namespace controls."
        },
        {
          "label": "Disable namespace enforcement for all workloads to preserve availability.",
          "outcome": "The namespace loses protection for unrelated workloads.",
          "verdict": "avoid",
          "explain": "A single workload rejection calls for a focused manifest review, not a namespace-wide exception."
        }
      ]
    }
  }
}
```

:::predict Runtime configuration case: A Pod restarts after a rollout. Its event shows a permission failure writing an application directory; the manifest also requests privileged mode although the process needs only that one directory. What is the narrowest correction?

Remove privileged mode and correct ownership or the configured writable path using the application’s documented needs and the Pod security context. The event identifies a file permission problem, not evidence that the container needs host-level privilege. Reproduce the failure in the approved test environment, change one setting, and confirm the process starts while the Pod remains within the intended security standard. Keep the image and policy evidence, since changing the security context can expose a separate policy violation.
:::

:::warning Common pitfalls
- **Assuming a container is a virtual machine.** Account for the shared host kernel and constrain process privileges.
- **Running as root because the image defaults to it.** Test the application as a non-root identity and adjust file ownership.
- **Granting privileged mode to fix a permission error.** Identify the specific required operation and grant the narrowest capability.
- **Mounting a ServiceAccount token by habit.** Disable automatic mounting when the application does not call the Kubernetes API.
- **Treating a network policy as application authorization.** Enforce user and object-level access in application code too.
- **Restarting without replacing the vulnerable artifact.** Deploy a rebuilt, reviewed image and verify its identity.
:::

:::exam-lens Exam focus
- Describe how workload security contexts reduce process privileges.
- Compare the intent of Privileged, Baseline, and Restricted Pod Security Standards.
- Distinguish application authorization from Kubernetes RBAC and network controls.
- Explain why containment, patching, rebuilding, and rollout verification are separate steps.
:::

## Summary

- Application code, dependencies, and runtime configuration all affect workload security.
- Non-root execution, dropped capabilities, and restricted filesystem access reduce authority.
- Pod Security Standards provide namespace-level guardrails with different strictness.
- Kubernetes RBAC controls API access, while application code must authorize its own actions.
- After suspected compromise, deploy a verified fixed artifact and rotate exposed credentials.
