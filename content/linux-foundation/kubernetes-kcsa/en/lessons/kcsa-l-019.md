---
id: kcsa-l-019
exam: kubernetes-kcsa
exam_version: Current public CNCF KCSA Curriculum (unversioned)
objective_ids:
- kubernetes-kcsa-3.2
lang: en
title: Enforce Pod Security Standards with admission
summary: Use namespace labels to select Pod Security Admission modes and policy versions, then validate rollout
  behavior before enforcement.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/security/pod-security-admission/
  title: Pod Security Admission
  checked: '2026-12-13'
  expect:
  - enforce
  - warn
  - audit
- url: https://kubernetes.io/docs/concepts/security/pod-security-standards/
  title: Pod Security Standards
  checked: '2026-12-13'
  expect:
  - Privileged
  - Baseline
  - Restricted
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
A regional health provider is preparing a namespace for a new claims service. Its security review requires new Pods to meet a defined baseline, but an older maintenance workload in the same cluster still needs time to remove a host-level setting. The cluster administrator must stage policy changes without accidentally blocking unrelated namespaces.
:::

## What you need to know

### Standards describe the allowed Pod shape

Pod Security Standards define three policy levels for Pod specifications. `Privileged` is intentionally unrestricted. It is suitable only when a workload has a reviewed need for broad host access and other safeguards address that risk. `Baseline` blocks known privilege escalations while retaining broad compatibility for common workloads. `Restricted` applies stronger hardening and is intended for security-sensitive workloads that can satisfy its additional requirements.

These are policy profiles, not identities or permissions. A profile does not decide which user can read a Secret or create a Deployment. Authentication establishes who made an API request. Authorization, commonly RBAC, checks the requested action. Pod Security Admission evaluates whether a Pod specification meets the selected profile when the API server processes it.

The built-in admission controller is part of the API server. It applies the standards to Pod creation and updates, including Pods created indirectly by controllers. A Deployment request may be accepted while a later Pod created from its template is rejected. This difference matters during rollout: inspect the resulting ReplicaSet and Pod events rather than treating a successful Deployment submission as proof that every replica can start.

### Namespace labels select admission behavior

Pod Security Admission reads labels on a namespace. Each label selects a mode and a policy level. The three mode suffixes are `enforce`, `warn`, and `audit`. The level is `privileged`, `baseline`, or `restricted`. For example, an enforce label rejects noncompliant Pod requests. A warn label allows the request and returns a warning to the requesting client. An audit label allows the request but records a violation in the API audit event when audit logging is configured.

Modes are independent. A namespace can enforce one level and warn or audit at another. This supports migration: start by observing violations at the intended target level, repair workloads, then enforce that level. Warning output is useful to a developer at submission time. Audit records help security teams review requests over time. Neither mode substitutes for enforcement when policy must prevent a workload from being admitted.

Labels also include a version suffix, such as `pod-security.kubernetes.io/enforce-version`. Pinning a policy version makes behavior predictable during a staged cluster upgrade. A value of `latest` follows the version supported by the cluster. A pinned version lets an administrator assess upcoming policy changes separately, then deliberately change the namespace label as part of a maintenance window.

### Exemptions are narrow exceptions

Cluster administrators can configure exemptions for specified usernames, runtime classes, or namespaces in the API server configuration. Exempt requests bypass Pod Security Admission checks. Exemptions are cluster configuration, not namespace labels, so a namespace owner cannot grant itself an exemption by changing a workload manifest. Keep exceptions limited, documented, and reviewed. If one namespace needs a special workload, consider isolating that workload and documenting its risk instead of exempting an entire broad namespace.

Pod Security Admission is one layer. It does not scan images for vulnerabilities, restrict network flows, or define RBAC permissions. Combine it with image controls, network policies, restricted credentials, node configuration, and monitoring. A Pod that passes the profile may still run vulnerable application code or communicate with an unintended service.

## How it works in practice

The provider first observes whether existing claims Pods satisfy the intended restricted profile. The administrator applies labels to the dedicated namespace. The exact commands below set restricted enforcement and warning and audit checks against the same profile version. Replace `v1.35` with a version deliberately selected for the cluster’s supported policy, or use `latest` when tracking the cluster version is the intended behavior.

```sh
kubectl label --overwrite namespace claims \
  pod-security.kubernetes.io/enforce=restricted \
  pod-security.kubernetes.io/enforce-version=v1.35 \
  pod-security.kubernetes.io/warn=restricted \
  pod-security.kubernetes.io/warn-version=v1.35 \
  pod-security.kubernetes.io/audit=restricted \
  pod-security.kubernetes.io/audit-version=v1.35
```

The team should first use warning and audit modes while the namespace is still operating under its current enforcement decision. Warning mode provides feedback to users applying objects. Audit mode produces evidence for central review when the cluster's audit policy captures the relevant requests. Once violations have been fixed and validated, enforce the chosen profile. In a real rollout, separate observation from enforcement so the change does not turn an unrelated maintenance window into an outage.

Suppose a Pod is rejected because its container requests privilege escalation or uses a disallowed host namespace. The application owner should adjust the Pod specification, then create a replacement in a test namespace with the same labels. Review both the admission response and the controller events. A command that only lists namespace labels does not validate Pod behavior; submit representative workloads in a controlled environment and verify the resulting Pods.

To inspect the namespace labels and a workload's Pod template, use:

```sh
kubectl get namespace claims --show-labels
kubectl get deployment claims-api -n claims -o yaml
kubectl describe pods -n claims
```

The first command confirms which policy modes and versions are active. The Deployment output shows the template that the ReplicaSet will use. Pod events explain whether admission or another scheduling/runtime issue prevented a replica from appearing. Avoid weakening a namespace-wide policy just to get one template through. Determine which exact field violates the profile and whether that setting is essential.

| Mode | Request result for a violation | Useful operational purpose |
|---|---|---|
| `enforce` | Rejected by admission | Prevent noncompliant Pod specifications |
| `warn` | Allowed with a response warning | Give submitting users actionable feedback |
| `audit` | Allowed, with violation recorded in audit event | Support centralized observation and review |

## Worked incident: evidence before change

A claims Deployment is accepted during a staged policy rollout, but its replacement Pod is rejected. The namespace has restricted enforcement pinned to a policy version; warning and audit labels are also present. The controller event identifies a Pod template field that violates the selected profile. The release manager concludes that the enforce label must be ignored because the Deployment object exists. Another engineer proposes changing enforcement to privileged to restore replicas. The operator compares the namespace labels, Deployment template, ReplicaSet events, and the exact rejected field. The Deployment request and the controller's later Pod request are distinct admission events, so successful creation of the higher-level object does not establish that its Pod was admitted. Audit and warning modes add evidence but do not override enforcement. The application owner corrects the specific template field in staging and submits a representative replacement Pod. The API server admits it, and the resulting replica becomes Ready. The team then rolls the corrected Deployment gradually and verifies events and availability. It keeps the pinned profile version for the change so behavior remains reproducible. No exemption is added because the workload can comply after a manifest correction. This resolves the competing explanations with admission evidence, rather than blaming scheduling or loosening policy. The ticket includes the rejected field, namespace policy labels, test result, and rollback revision. During later cluster upgrades, the policy version will be reviewed deliberately so a profile change is not hidden inside an unrelated application rollout.

:::predict A Deployment is accepted, but its controller-created Pod is rejected with a violation of the namespace's pinned restricted enforce profile. What is the best next action?
Correct the identified Pod template field, test a representative Pod under the same labels, then roll out and inspect replica events. Deployment admission does not guarantee Pod admission, and the event identifies a template violation rather than a need for a broad exemption.
:::

```oca-lab
{
  "id": "kubernetes-kcsa-l-019-case-branch",
  "type": "branch",
  "title": "Resolve a rejected controller Pod",
  "prompt": "A Deployment object was accepted. Its controller-created Pod is rejected. Namespace labels show restricted enforcement pinned to a policy version, and the event identifies one noncompliant field in the Pod template. Warning and audit labels are also set. Choose the next action.",
  "start": "triage",
  "nodes": {
    "triage": {
      "prompt": "A Deployment object was accepted. Its controller-created Pod is rejected. Namespace labels show restricted enforcement pinned to a policy version, and the event identifies one noncompliant field in the Pod template. Warning and audit labels are also set. Choose the next action.",
      "choices": [
        {
          "label": "Correct the identified template field and test a representative Pod under the same namespace labels.",
          "verdict": "best",
          "outcome": "Evidence-based first decision",
          "explain": "The event identifies an admission violation. Test the actual Pod shape before rollout.",
          "next": "validate"
        },
        {
          "label": "Change enforcement to privileged because the Deployment object exists and replicas should start.",
          "verdict": "avoid",
          "outcome": "Unsafe broad response",
          "explain": "Deployment acceptance does not prove Pod admission. Broadening enforcement ignores the specific rejected field."
        }
      ]
    },
    "validate": {
      "prompt": "The corrected test Pod is admitted and becomes Ready. What should happen next?",
      "choices": [
        {
          "label": "Roll out the corrected template gradually and inspect replica events and availability while retaining the pinned policy version.",
          "verdict": "best",
          "outcome": "Evidence-based resolution",
          "explain": "A successful representative test supports a controlled rollout and preserves reproducible policy behavior."
        },
        {
          "label": "Delete the namespace policy labels because warning and audit already provide equivalent rejection.",
          "verdict": "avoid",
          "outcome": "Unsupported response",
          "explain": "Warning and audit do not reject violations. Removing enforcement changes the security outcome unnecessarily."
        }
      ]
    }
  },
  "trademark": "Illustrative Kubernetes administration exercise. Kubernetes is a trademark of The Linux Foundation. OpenCert Academy is not affiliated with or endorsed by The Linux Foundation."
}
```

:::warning Common pitfalls
- **Treating a warning as a block.** Warning mode reports a problem but admits the request. Use enforce when the requirement is to reject it.
- **Assuming the Deployment request proves Pod admission.** Controllers create Pods after the Deployment is accepted. Check Pod status and events during rollout.
- **Using `latest` without planning for upgrades.** A cluster upgrade can change the profile represented by latest. Pin a version when repeatable policy behavior matters, then schedule deliberate version changes.
- **Confusing admission policy with RBAC.** Pod Security Admission checks Pod fields. RBAC controls which API operations an identity can request. Configure both for their separate purposes.
- **Applying labels to the wrong namespace.** Policy labels are namespace-scoped. Verify the namespace name in the change record and check labels after applying them.
- **Broadening an exemption to fix one workload.** Exemptions bypass checks. Repair the specification or isolate a justified exception, and keep cluster-level exemptions narrow.
:::

:::exam-lens Exam focus
- Distinguish the `Privileged`, `Baseline`, and `Restricted` profiles by increasing constraint.
- Identify `enforce`, `warn`, and `audit` as separate admission modes with different effects.
- Recognize that namespace labels choose policy level and version.
- Explain why a controller-created Pod can fail even after its Deployment object is accepted.
- Separate Pod admission from authentication, RBAC authorization, image review, and network controls.
:::

## Summary

- Pod Security Standards define the Privileged, Baseline, and Restricted profiles.
- Pod Security Admission applies those profiles to Pod requests.
- Namespace labels select the profile, mode, and policy version.
- Enforce rejects violations, warn informs the requester, and audit records them.
- Roll out policies by observing violations, fixing templates, and testing before enforcement.
- Keep exemptions narrow and combine admission with other security controls.
