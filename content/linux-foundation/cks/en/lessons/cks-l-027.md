---
id: cks-l-027
exam: cks
exam_version: CKS Curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- cks-4.1
lang: en
title: Select and roll out Pod Security Standards
summary: Choose an appropriate Pod Security Standard and introduce namespace admission controls without surprising
  application teams.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/security/pod-security-standards/
  title: Pod Security Standards (Kubernetes)
  checked: '2026-12-13'
  expect:
  - The Pod Security Standards define three different policies
  - Baseline
  - Restricted
- url: https://kubernetes.io/docs/concepts/security/pod-security-admission/
  title: Pod Security Admission (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Policy violations will cause the pod to be rejected
  - Policy violations will trigger a user-facing warning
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
A regional health services team is moving two application namespaces onto a shared Kubernetes cluster. One namespace runs ordinary web services, while the other contains a trusted node integration maintained by the platform team. The security review asks for a consistent minimum policy and a migration plan that identifies workloads needing changes before enforcement begins.
:::


:::predict A namespace runs in Pod Security Admission warn mode at Restricted; warnings identify a root user and a hostPath volume, while no Pods are rejected and the team has a two-week remediation window; how should enforcement be introduced?
Keep the current warning evidence, work with the owner to remediate both findings, then enable Restricted enforcement after representative templates pass admission. The lack of rejections reflects warn mode, not proof of compliance; immediate enforcement risks an unplanned rollout failure.
:::

## What you need to know

### The three policy levels

Pod Security Standards define `privileged`, `baseline`, and `restricted` profiles. Privileged is intentionally open. It is intended for trusted system and infrastructure workloads that require broad access. Baseline prevents known privilege escalations while retaining compatibility with common Pod configurations. Restricted applies stronger hardening expectations and accepts a greater chance that older workloads need changes.

The levels are cumulative. Restricted includes Baseline requirements and adds controls. That makes Baseline a useful first boundary for general workloads, while Restricted fits security-sensitive services that can meet its requirements. A profile is a set of checks on Pod fields, not a complete security program. It does not replace identity design, network controls, image review, secret handling, or monitoring.

### Admission modes and namespace labels

Pod Security Admission is the built-in Kubernetes admission controller for applying these standards. Namespace labels select a level for each mode. `enforce` rejects a violating Pod. `warn` returns a user-facing warning but permits the request. `audit` permits the request and adds an annotation to the audit event. A namespace may use one mode or combine them, and may choose different levels for different modes.

For example, a team can enforce Baseline while warning and auditing against Restricted. This protects the namespace from known privilege escalations while showing which workloads would fail a stricter target. Warning and audit are discovery tools. They do not block a violating Pod. Enforcement is the control that makes the selected level a requirement for created Pods.

Mode labels have a corresponding level label, such as `pod-security.kubernetes.io/enforce: baseline`. Optional version labels pin evaluation to a Kubernetes minor version, such as `pod-security.kubernetes.io/enforce-version: v1.37`. Pinning makes policy interpretation more predictable during upgrades. If a team uses `latest`, requirements may change as Kubernetes policy definitions advance. Choose and document a version policy with the cluster upgrade process.

### Workload objects and exemptions

A Deployment or Job contains a Pod template, but the controller creates the eventual Pod. Pod Security Admission applies warning and audit checks to workload resources so teams can see problems early. Enforcement applies to the resulting Pod object, not the Deployment or Job object itself. A workload controller may accept a template and then fail when it tries to create a Pod. Inspect both the workload events and Pod events when diagnosing this sequence.

Exemptions can bypass the admission checks. Keep exceptions narrow, justified, and reviewed. An exemption is not the same as selecting Privileged for a namespace. A broad exemption can silently skip all three modes. For an infrastructure component requiring special access, prefer a specifically controlled namespace and a documented exemption process rather than weakening a general application namespace.

### The standard is not a custom policy engine

The Pod Security Standards specify permitted or disallowed values for selected Pod fields. They do not encode every organization rule. For example, an organization may require a particular image registry or resource request. Those controls need a separate policy mechanism. Also, a Pod that passes a standard can still have risky application behavior or broad access through a mounted volume. Use admission results as one layer in a layered design.

## How it works in practice

The platform team first inventories namespaces, workload owners, and known exceptions. It starts with a non-blocking Restricted assessment for the ordinary service namespace while enforcing Baseline. The node integration is isolated and reviewed separately because the security model differs from a normal application Pod.

The namespace manifest can express that staged policy:

```yaml
apiVersion: v1
kind: Namespace
metadata:
  name: patient-web
  labels:
    pod-security.kubernetes.io/enforce: baseline
    pod-security.kubernetes.io/enforce-version: v1.37
    pod-security.kubernetes.io/warn: restricted
    pod-security.kubernetes.io/warn-version: v1.37
    pod-security.kubernetes.io/audit: restricted
    pod-security.kubernetes.io/audit-version: v1.37
```

Apply the manifest through the normal reviewed change path. Then deploy representative workloads and record the warnings. The team groups results by owning Deployment, init container, and release version. A warning on a workload object helps identify template violations. A Pod rejection after enforcement identifies the actual admission decision. Do not remove the warning labels just because they produce noise. First determine whether the findings are actionable and whether they reflect a real compatibility requirement.

Once owners fix the Restricted findings, the team can promote enforcement in a planned change. Before that change, it checks that each controller can create a compliant Pod and that rollback instructions are available. A rollout may reject replacement Pods even while existing Pods continue running. That can leave a deployment with an old ReplicaSet and no new ready replicas. Monitor rollout status and events, and coordinate policy changes with release windows.

For a quick operational review, inspect the Namespace labels and the exact Pod specification. A controller manifest is not proof that the final Pod passed admission. The controller may add fields, and admission evaluates the object presented for Pod creation. Keep the approved policy version near the deployment record so an incident responder can reproduce the decision.

## Comparison

| Level or mode | Result | Appropriate use |
|---|---|---|
| Privileged | No standard restrictions | Narrowly controlled platform workloads |
| Baseline | Blocks known privilege escalation patterns | General workload compatibility boundary |
| Restricted | Applies stronger hardening requirements | Services able to meet a stricter baseline |
| `warn` | Reports a violation and permits it | Compatibility discovery before enforcement |
| `audit` | Records an annotation and permits it | Central review of attempted violations |
| `enforce` | Rejects a violating Pod | Required policy boundary after migration |

:::warning Common pitfalls
- **Treating all profiles as interchangeable.** Select the level based on workload trust and compatibility, then test it against real Pod templates.
- **Assuming warnings block creation.** Only enforcement rejects violating Pods. Track warnings as migration work.
- **Checking only Deployments.** Enforcement applies to Pods. Review controller events and the resulting Pod events.
- **Using `latest` without an upgrade plan.** Pin the policy version when predictable evaluation is important, then update it deliberately.
- **Exempting a whole application namespace.** Scope exceptions narrowly and record an owner and reason.
- **Calling a passing profile complete security.** Add separate controls for organization-specific requirements and runtime risks.
:::

:::exam-lens Exam focus
- Distinguish the permissive, compatibility-oriented, and hardened profiles.
- Select `warn`, `audit`, or `enforce` based on whether the objective is discovery, logging, or blocking.
- Explain why a workload controller can accept a template while Pod creation later fails.
- Recognize the operational impact of policy version pinning and exemptions.
:::


```oca-lab
{
  "id": "cks-027-psa-rollout",
  "title": "Stage namespace admission enforcement",
  "type": "branch",
  "start": "evidence",
  "nodes": {
    "evidence": {
      "prompt": "Restricted warn mode reports root execution and hostPath use. No workload is rejected, and the owner has a scheduled remediation window. What is the next step?",
      "choices": [
        {
          "label": "Switch directly to enforce now because warnings are not blocking workloads.",
          "verdict": "avoid",
          "outcome": "The immediate switch is deferred pending workload remediation.",
          "explain": "Warn mode exposes violations without blocking them. Enforcement could reject the existing templates."
        },
        {
          "label": "Record the exact findings with the owner and remediate representative workload templates before enforcement.",
          "verdict": "best",
          "next": "gate",
          "outcome": "The team receives concrete work items and a validation target.",
          "explain": "Use the warning evidence to close known gaps and test actual templates before changing admission behavior."
        }
      ]
    },
    "gate": {
      "prompt": "The owner reports changes are ready. Which check should precede setting Restricted enforce mode?",
      "choices": [
        {
          "label": "Apply representative templates against the namespace policy, review remaining warnings, then enable enforcement in the planned window.",
          "verdict": "best",
          "outcome": "The namespace moves to enforcement with known workloads validated.",
          "explain": "Template admission tests confirm the intended policy effect before blocking production creates or updates."
        },
        {
          "label": "Delete all current Pods and enable enforcement without checking controllers.",
          "verdict": "avoid",
          "outcome": "The disruptive shortcut is stopped.",
          "explain": "Controllers may recreate noncompliant Pods, and deletion adds outage risk without proving template readiness."
        }
      ]
    }
  }
}
```

## Summary

- Pod Security Standards provide three cumulative policy levels.
- Namespace labels configure admission level and behavior independently for each mode.
- Warnings and audits support staged migration, while enforcement rejects violating Pods.
- Pod enforcement occurs on the created Pod, so inspect controller and Pod events.
- Use narrow exemptions and pair standards with other security controls.
