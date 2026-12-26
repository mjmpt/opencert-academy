---
id: cks-l-003
exam: cks
exam_version: CKS Curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- cks-1.2
lang: en
title: Scope a CIS review to the cluster you operate
summary: Select the matching benchmark, establish evidence boundaries, and turn scanner results into reviewed findings.
origin: ai-draft
sources:
- url: https://www.cisecurity.org/benchmark/kubernetes
  title: CIS Kubernetes Benchmarks (CIS)
  checked: '2026-12-13'
  expect:
  - This CIS Benchmark is the product of a community consensus process
  - Kubernetes (2.1.0)
- url: https://kubernetes.io/docs/tasks/administer-cluster/securing-a-cluster/
  title: Securing a Cluster (Kubernetes)
  checked: '2026-12-13'
  expect:
  - controlling and limiting who can access the cluster
  - enable audit logging and archive the audit file on a secure server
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
A healthcare analytics team receives a quarterly finding that its Kubernetes control plane has not been reviewed against a recognized hardening baseline. The cluster runs a managed distribution, and the operations team also maintains a small kubeadm cluster for integration testing. The security lead asks for a repeatable comparison and evidence that separates platform-managed settings from settings the team controls.
:::

## What you need to know

### A benchmark is a versioned checklist

The Center for Internet Security (CIS) describes its Kubernetes Benchmark as consensus-developed secure configuration guidance. The benchmark is not an automatic declaration that a cluster is secure. It provides checks and recommendations that help reviewers inspect configuration consistently. A result only has meaning when you know which benchmark, revision, platform, and scope the assessment used.

Start by identifying the distribution and Kubernetes version. A generic Kubernetes benchmark and a cloud provider benchmark can have different applicability. CIS lists separate benchmarks for Kubernetes, EKS, AKS, GKE, OKE, and other platforms. A managed service may own control-plane files that a tenant cannot inspect or change. Running a generic host-oriented check against such a service can produce findings that are impossible for the tenant to remediate. Select the benchmark aligned with the actual platform and consult the provider's compliance mapping when available.

The reviewed CKS objective asks you to review component settings against the CIS benchmark. It tests a process: identify scope, examine results, understand applicability, and take a controlled action. It does not imply every recommendation is mandatory for every cluster. Security policy, availability, supported configuration, and the benchmark's applicability notes all matter.

### Understand the assessment boundary

A Kubernetes environment has control-plane components, worker nodes, cluster API objects, cloud infrastructure, and operational procedures. A scanner may inspect only some of these. For example, a node-focused assessment might read local files or service arguments, while another process reviews API objects or provider settings. Record what the tool can observe and what it cannot.

Use a least-privilege identity for a read-only assessment. Run host checks through the approved management channel and avoid placing privileged scanner credentials in a workload. If the assessment requires administrative access, document the reason, duration, and host. Preserve the scanner version, benchmark version, timestamp, target inventory, and raw output in the approved evidence store. Do not copy kubeconfig files or private keys into the report.

A result commonly has three useful states: pass, fail, and not applicable. A skipped or unknown result is not automatically a pass. A check may be inconclusive because the scanner cannot read a file, the distribution stores configuration elsewhere, or the feature is managed by the provider. Keep these cases visible and assign an owner to resolve them. If a check is not applicable, record the technical reason and supporting evidence rather than suppressing it without explanation.

### Translate a finding into a decision

Treat each failed check as a lead. Confirm the recommendation text in the benchmark revision used for the assessment. Inspect the live component configuration and compare it with the vendor's current Kubernetes documentation. Then determine whether the setting is controlled by your team, the provider, or a separate infrastructure team. A finding can be valid but outside the immediate team's change authority.

The Kubernetes security guidance covers broader controls such as API access, TLS, etcd protection, kubelet access, and audit logging. These topics help explain why a benchmark setting matters, but the security guide and CIS checklist are not interchangeable. The CIS item defines a specific recommendation and its assessment method. Kubernetes documentation describes product behavior and supported ways to secure the cluster.

A useful finding record identifies the benchmark identifier, target component, expected state, observed state, evidence location, impact, owner, and disposition. If a compensating control is proposed, name the control and show how it reduces the same risk. A waiver should have an owner and review date. Do not relabel a failed check as passed because a mitigation seems plausible.

### Compare assessment sources

| Evidence source | What it can establish | Review limit |
|---|---|---|
| CIS benchmark report | Result for listed checks and the selected benchmark revision | Tool coverage and applicability vary |
| Kubernetes configuration files | Values present in the inspected files | Files may not represent runtime state or managed-service settings |
| Kubernetes API queries | Objects visible to the querying identity | API access does not expose every node or provider control |
| Provider compliance mapping | Provider's stated handling of selected controls | Mapping may not prove your workload or tenant settings |

## How it works in practice

For the integration cluster, the platform engineer first records the cluster identity and version using the approved administrative context. They confirm that it is kubeadm-managed and select a compatible Kubernetes benchmark revision. For production, they identify the managed provider and choose its corresponding benchmark or provider mapping. They do not combine both clusters into one unlabeled report.

The team runs its approved scanner from a controlled assessment host, with output directed to a restricted evidence directory. An example command for kube-bench is shown only as a tool invocation pattern; its exact flags and target names depend on the installed release and benchmark implementation. The team checks that invocation against that release's own documentation before execution.

```sh
kubectl config current-context
kubectl version
# Use the approved scanner release and its documented command for this platform.
# Store the report in the restricted evidence system, not in a public ticket.
```

The reviewer then opens a failed result and checks its benchmark identifier, rationale, and remediation guidance. Suppose a control-plane setting is flagged, but the production control plane is operated by the cloud provider. The reviewer checks the provider mapping and support documentation, records the item as provider-managed if evidence supports that status, and asks the provider owner to confirm coverage. The team does not attempt to edit a hidden control-plane file.

For a node-level failure on the kubeadm cluster, the reviewer compares the reported value with the actual file or process arguments on the named node. If the scanner expected a value but could not read the file, the result stays inconclusive until the path, permissions, and distribution layout are confirmed. If the configuration truly differs, the team raises a change request rather than editing the node during the assessment.

At closeout, the security lead verifies that every result has a disposition and that unassessed assets are listed. They retain a report hash or immutable evidence reference, the scanner and benchmark versions, and the reviewer. On the next cycle, these fields let another engineer repeat the same scope or explain why it changed.

:::warning Common pitfalls
- **Using the generic benchmark on every platform.** Match the benchmark to the distribution and version, then document the selection.
- **Treating a scanner summary as a compliance certificate.** Review each result, its evidence, applicability, and ownership.
- **Calling an unreadable check a pass.** Keep it unknown until the missing evidence is supplied.
- **Editing production while collecting evidence.** Separate assessment from remediation and use an approved change window.
- **Ignoring provider-owned controls.** Use provider-specific guidance and record the boundary of tenant responsibility.
- **Suppressing findings without a rationale.** Record the reason, compensating evidence, approver, and review date.
:::

:::exam-lens Exam focus
- Choose a benchmark that matches the Kubernetes platform and version.
- Distinguish a failed check from an inapplicable or inconclusive result.
- Identify the boundary between provider-managed and team-managed settings.
- Explain why a scanner report needs evidence review and a documented disposition.
:::

## Case evidence and resolution

The security lead requests a CIS result for a managed cluster, while the platform team operates a separate kubeadm test cluster. Do not combine scanner output before establishing which benchmark version and target environment each report describes. A finding can be valid for one deployment model and inapplicable to another. Record the cluster context, Kubernetes version, benchmark release, scanner version, collection time, and whether the check was automated or manually reviewed. For each finding, identify the exact recommendation and the evidence path used to classify it. A pass in a scanner does not prove that every relevant control is covered, and a fail does not authorize an immediate change. Some controls depend on provider-managed settings or require an approved exception. Route those cases to the responsible owner with supporting evidence. The review becomes actionable when it distinguishes a confirmed gap, a not-applicable control, and a result that needs further evidence.

:::predict A scanner flags a control-plane file permission check on a managed cluster where the provider owns the node. What is the next administrative action?
Confirm the benchmark and cluster scope, gather the provider's documented configuration evidence, and mark the control for owner review or the approved exception process if local modification is unsupported. Do not attempt an unmanaged node change.
:::

## Summary

- CIS Kubernetes guidance is versioned configuration advice, not a blanket security guarantee.
- Assessment scope includes platform, version, components, and scanner visibility.
- A result needs evidence and an owner before remediation decisions are made.
- Kubernetes documentation helps validate behavior and safe configuration methods.
- Keep raw reports restricted and preserve enough metadata to repeat the review.
