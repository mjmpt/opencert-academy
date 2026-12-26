---
id: kcsa-l-003
exam: kubernetes-kcsa
exam_version: Current public CNCF KCSA Curriculum (unversioned)
objective_ids:
- kubernetes-kcsa-1.3
lang: en
title: Turn security frameworks into cluster controls
summary: Map a control framework to observable Kubernetes safeguards and documented
  evidence.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/security/
  title: Security (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Concepts for keeping your cloud-native workload secure
- url: https://kubernetes.io/docs/concepts/security/rbac-good-practices/
  title: Role Based Access Control Good Practices (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Avoid providing wildcard permissions when possible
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
A regional health analytics team has to answer an audit finding about excessive access in a Kubernetes production cluster. The auditor cites a control framework, but the platform team needs to show concrete settings, owners, and evidence rather than claim that Kubernetes is compliant by itself. The security lead asks for a repeatable mapping from control intent to cluster configuration and operating records.
:::

## What you need to know

### A framework organizes risk decisions

A security framework is a structured set of outcomes, practices, or controls used to manage risk. It may help an organization decide what to protect, how to assign responsibility, and what evidence to retain. A framework is not a Kubernetes configuration file. It does not automatically create a safe cluster, and a certification or assessment does not prove that every workload is secure.

Distinguish a framework from a technical baseline. A framework may say to restrict privileged access or record security events. A technical baseline translates that intent into testable requirements, such as limiting RoleBinding subjects, using an approved Pod Security Admission profile, or retaining API audit records. A benchmark can provide implementation checks for a defined system. A policy then states the organization’s required values and exceptions. These artifacts are related but serve different purposes.

For the audit, first identify the exact control statement and scope. Does it apply to the control plane, worker nodes, workloads, administrators, or the full service? Next identify the system boundary and responsible owner. A cloud provider may operate parts of the managed control plane, while the customer still configures identities, workload permissions, network rules, and data handling. Do not assign provider responsibilities to a customer team without checking the service agreement and product documentation.

### Controls need evidence

A useful control description has an owner, an implementation, a verification method, and retained evidence. For example, “production workloads follow restricted Pod controls” is an intended result. Namespace labels, admission responses, a periodic exception review, and a deployment record can help demonstrate how that result is enforced and monitored. An empty namespace label is not evidence that workloads are restricted. A screenshot without a date or cluster identity may not establish which system was examined.

Separate design evidence from operating evidence. A reviewed policy file demonstrates the intended configuration. A live API query or admission test shows what the cluster currently enforces. A change record shows who approved a policy update. A recurring access review demonstrates that the control continues to operate. When evidence contains sensitive names or data, store it in the approved audit system and expose only the minimum required detail.

Kubernetes security guidance groups safeguards across areas such as API access, workloads, network controls, secrets, and node configuration. Use this breadth to avoid treating one setting as the whole program. Authentication establishes who is making a request. Authorization decides whether that identity can perform an action. Admission can validate or reject an object after authorization. Network controls govern communication paths. Runtime and node safeguards address execution boundaries. Logging and response processes help investigate what happened. Each control has a different failure mode.

### Least privilege is a testable control

RBAC roles describe allowed API actions on resources. A Role is namespaced; a ClusterRole can express cluster-wide permissions or reusable rules. Bindings connect those rules to users, groups, or service accounts. Review the verbs, resource names, API groups, and binding scope together. A narrowly named role can still be excessive if it grants broad verbs over sensitive resources.

Avoid wildcard verbs and resource lists unless a documented requirement justifies them. Broad rules can silently include new API resources or operations introduced later. A service account that can create Pods in a namespace may also be able to cause workloads to use credentials or volumes that broaden access. The security review should examine indirect paths, not just whether a role contains the word “admin.”

An evidence package should include the stated requirement, relevant manifest or policy, the command or test used to inspect live state, and an exception record if the control is not met. A control owner should define how often it is checked and what action follows a failure. This turns a framework mapping into an operational process.

### Policies, standards, and exceptions

A written policy explains the organization’s rule and accountability. A standard defines measurable requirements. A procedure gives operators repeatable steps. A technical control enforces or detects part of that requirement. Teams often use these words differently, so define them locally instead of assuming an auditor uses the same vocabulary.

Exceptions should identify the affected namespace or workload, the reason, the approving owner, compensating safeguards, and an expiry or review date. “Legacy application” is context, not a permanent approval. A time-bound exception lets the team plan remediation while making residual risk visible. Recheck exceptions when the workload, cluster version, or threat model changes.

## How it works in practice

The team scopes the finding to production namespaces and API access. It extracts the control requirement, identifies the platform and application owners, and records the evidence sources. The security engineer inspects the relevant RBAC objects:

```sh
kubectl get role,rolebinding -n analytics
kubectl get clusterrole,clusterrolebinding
kubectl auth can-i create pods --as=system:serviceaccount:analytics:reporter -n analytics
```

The authorization check answers a specific question for an identity and namespace. It does not prove that every other permission is safe, nor does it test external identity-provider policy. The team also reviews the manifests and the bindings that select the service account. If an identity can create workloads, reviewers consider what those workloads could mount or execute.

The team compares required controls with implementation evidence. It records a gap when a role grants unnecessary access, creates a change request, and tests the replacement role in a non-production namespace. The rollout proceeds through review and a maintenance window if application behavior could change. After rollout, an operator reruns the targeted authorization check and saves the command, timestamp, cluster context, and result in the audit system. The auditor receives a concise evidence index, not unrestricted cluster credentials.

| Artifact | Purpose | Example Kubernetes evidence |
|---|---|---|
| Framework | Organizes security outcomes | Control statement about access governance |
| Baseline | Defines measurable technical settings | Approved RBAC and Pod configuration requirements |
| Procedure | Makes operation repeatable | Access review and exception workflow |
| Control evidence | Shows implementation and operation | Live authorization check and dated review record |

:::predict Framework mapping case: A review spreadsheet marks “encryption” complete because the cluster uses encrypted transport, but the team has no evidence for stored secrets or snapshot access. What should the assessor conclude?

The control is only partially evidenced. Transport encryption protects data in transit but does not establish protection for stored Kubernetes secrets or provider snapshots. The assessor should split the broad row into distinct data states and request evidence for the configured encryption at rest and the provider-side snapshot permissions. Keep the original status open until those checks identify scope, owner, and result. This avoids turning a framework label into a claim that one control covers unrelated paths.
:::

:::warning Common pitfalls
- **Calling a framework a configuration.** Translate each applicable outcome into a concrete control and verification method.
- **Claiming compliance from a single scan.** State the tested scope, date, limitations, and remaining gaps.
- **Treating a Role name as proof of least privilege.** Inspect its verbs, resources, bindings, and indirect workload effects.
- **Ignoring managed-service boundaries.** Confirm which party operates each component and retain the responsibility record.
- **Keeping exceptions indefinitely.** Give each exception an owner, compensating measure, and review date.
- **Saving evidence without context.** Record the cluster, scope, command, identity, timestamp, and result.
:::

:::exam-lens Exam focus
- Distinguish a framework, technical baseline, policy, procedure, and enforcing control.
- Connect control intent to Kubernetes access and workload safeguards.
- Identify evidence that demonstrates implementation and continuing operation.
- Recognize why scope and responsibility boundaries matter in a managed cluster.
:::

## Summary

- Frameworks organize risk and control outcomes, while Kubernetes objects implement selected safeguards.
- An auditable control has an owner, implementation, verification method, and evidence.
- Review RBAC rules and bindings together, including indirect effects of workload creation.
- Scope evidence carefully and record exceptions with owners and review dates.
