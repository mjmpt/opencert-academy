---
id: cks-l-017
exam: cks
exam_version: CKS Curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- cks-2.4
lang: en
title: Triage and prepare a Kubernetes security upgrade
summary: Turn a vulnerability finding into a scoped upgrade plan, validate compatibility and protect service capacity
  before changing cluster components.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/tasks/administer-cluster/cluster-upgrade/
  title: Upgrade A Cluster (Kubernetes)
  checked: '2026-12-13'
  expect:
  - recommends upgrading to the latest patch releases promptly
  - helps you to stay secure
- url: https://kubernetes.io/releases/patch-releases/
  title: Patch Releases (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Critical bug fixes may cause a more immediate release
  - vulnerabilities that have an assigned CVE ID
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
A regional healthcare provider receives a vulnerability notice affecting a Kubernetes component in its production clusters. The security team requests a remediation date, while the platform team must preserve admission, scheduling, and application availability. The cluster was installed with kubeadm, but its API compatibility tests and maintenance window have not yet been reviewed.
:::

## What you need to know

### Treat the finding as an operational change

An upgrade addresses vulnerable software by replacing the affected component version with a fixed version. The first task is to determine what is affected, which clusters run it, and which release contains the fix. Record the component, current version, exposure, and evidence from the vendor or project security notice. Do not infer that every cluster is affected merely because it shares a product name. Inventory versions and deployment methods first.

The Kubernetes project recommends moving promptly to current patch releases and staying on a supported minor release. A patch release can contain security corrections without changing the minor release line. The patch-release page also explains that critical fixes may be released outside the usual cadence. A published schedule is useful for planning, but a critical vulnerability can require a faster response.

### Choose a compatible target

A security fix does not remove compatibility requirements. Check the target version's upgrade instructions, API removals, component version-skew policy, node operating-system requirements, container runtime support, and add-on guidance. A cluster managed by a cloud provider may have a provider-specific sequence and support window. A kubeadm procedure is not a universal procedure for every distribution.

Kubernetes minor versions have an ordered relationship among control-plane components, kubelets, and clients. The version-skew policy limits which combinations are supported during a rolling change. Use the policy for the target release, not a remembered rule from an older release. A direct jump across several minor releases may be unsupported. If the required fix is in a later minor, plan supported intermediate upgrades or a vendor-supported migration.

Review APIs used by workloads and controllers. A deprecated API may still be served in one release and removed in a later one. Search manifests, Helm charts, admission policies, and controllers for affected API versions. Test the upgrade in a representative non-production cluster. A successful control-plane upgrade does not prove that every controller or workload behaves correctly.

### Preserve availability and recoverability

A maintenance plan should specify the order, owner, start criteria, stop criteria, and rollback or recovery actions. Capture a verified etcd backup using the method appropriate to the deployment. Validate that the backup can be accessed and that the recovery procedure is known. A backup that has never been tested is weak assurance.

For node maintenance, workload capacity matters. PodDisruptionBudgets, replica counts, topology spread, local storage, and singleton workloads can prevent or complicate eviction. Check available capacity before draining a node. Ensure the remaining nodes can carry critical services. Identify workloads that require a maintenance exception or a separate migration plan.

A drain marks a node unschedulable and evicts eligible pods. DaemonSet pods are not evicted in the same way, which is why the documented kubeadm example uses `--ignore-daemonsets`. Do not assume drain overrides disruption safeguards. Investigate blocked evictions and resolve capacity or policy constraints deliberately. Do not force delete pods to make a change window appear successful.

### Separate urgency from rollout scope

The severity of a vulnerability informs urgency, but does not determine the safest rollout batch. A critical fix may justify an expedited window, stronger monitoring, and temporary compensating controls. It still requires a supported target and a staged sequence. Document any temporary network restriction or admission control used while the rollout is pending, including an owner and expiration condition.

For a highly available cluster, control-plane nodes are changed sequentially so a healthy quorum and API service remain. Worker nodes are also upgraded in controlled batches that preserve workload capacity. A single-node cluster has no spare capacity to absorb maintenance, so the service impact must be explicitly accepted or a replacement strategy prepared.

## How it works in practice

A platform team can build a pre-change record before installing any packages. These commands are read-only inventory examples and assume access to the intended kubeconfig context:

```sh
kubectl config current-context
kubectl get nodes -o wide
kubectl get pods -A
kubectl get pdb -A
kubectl get --raw='/version'
```

The team records the context, node versions, readiness, disruption budgets, and workload owners. It confirms the cluster is actually kubeadm-managed, then reads the release-specific Kubernetes upgrade page and the kubeadm procedure. It checks the fixed patch and package repository for the operating system. The vulnerability ticket links the upstream notice and records why the chosen release addresses the issue.

Next, the team reviews removed APIs and add-on compatibility in a staging cluster restored from representative configuration. It runs application health checks, admission tests, and storage/network checks. It confirms that etcd backup recovery is documented and that the maintenance window has enough capacity. The change plan sets a stop condition if the API server becomes unhealthy, a control-plane node fails to return, or key workloads fail their service checks.

For a kubeadm cluster, the first control-plane operator can verify the target and inspect the plan before applying it:

```sh
sudo kubeadm upgrade plan
```

This is a planning check, not an instruction to skip release-specific prerequisites. The exact package installation and upgrade commands depend on the target version and operating system. Record the selected version in the change ticket, then follow that version's official procedure. Do not paste a command copied for a different minor release.

The on-call team monitors API availability, node readiness, application error rates, and alerts during the rollout. After each batch, it pauses long enough to assess health. If a node fails its readiness checks, the team stops progression and investigates logs and component status. It does not continue through the remaining fleet simply because the change window is closing.

## Comparison

| Decision | Patch upgrade | Minor upgrade |
|---|---|---|
| Typical purpose | Pick up fixes within the current minor line | Move to a newer feature and support line |
| Main review | Release notes, vulnerability fix, package availability | API changes, skew constraints, add-on and workload compatibility |
| Rollout planning | Still stage and validate the component sequence | Often requires more extensive compatibility and migration work |
| Security response | Can be the shortest supported remediation path | May be necessary when the fix is unavailable in the current line |
| Evidence to retain | Target build, test result, package source, health checks | Above items plus API and migration assessment |

A patch upgrade is not risk-free. It changes running software and can expose configuration assumptions. A minor upgrade has a wider compatibility surface. In both cases, the target should be supported and the chosen path should match the cluster's management method.

:::warning Common pitfalls
- **Updating only the API server.** Nodes and clients also have version relationships. Follow the documented component sequence and check skew.
- **Assuming the latest release is automatically compatible.** Review target-version requirements, APIs, add-ons, and workload behavior before rollout.
- **Draining several nodes at once.** Capacity and disruption budgets may be exhausted. Start with a controlled batch and verify service health.
- **Treating a successful package install as remediation evidence.** Verify running versions and application health after the change.
- **Using kubeadm steps on a managed service.** Follow the service provider's supported upgrade mechanism and schedule.
- **Skipping recovery preparation because the change is security-related.** Urgency increases the need for clear stop conditions and a tested recovery path.
:::

:::exam-lens Exam focus
- Relate patch and minor upgrades to vulnerability remediation and support status.
- Check compatibility and version-skew rules before selecting an upgrade target.
- Identify control-plane, node, client, and add-on work in the upgrade scope.
- Preserve capacity and disruption controls while nodes enter maintenance.
- Choose the procedure that matches the cluster deployment method.
:::

:::predict A vulnerability notice identifies a fixed patch for the cluster version in use. A team proposes an immediate minor-version jump, while the release guidance documents the patch and the cluster has not passed compatibility checks. What is the defensible plan?
Inventory affected versions and apply the documented fixed patch through the supported upgrade path after compatibility and capacity checks. A minor jump may introduce unrelated API or skew changes and is not justified by the evidence when a fixed patch is available.
:::

```oca-lab
{
  "id": "cks-l-017-admin-branch",
  "type": "branch",
  "title": "Plan a Kubernetes security patch",
  "prompt": "Use the supplied administrative evidence to select a scoped, supportable decision.",
  "start": "triage",
  "nodes": {
    "triage": {
      "prompt": "The notice identifies a fixed patch for the installed minor version. Compatibility testing is incomplete. Which path should lead?",
      "choices": [
        {
          "label": "Jump to the newest minor version before checking API or add-on compatibility.",
          "verdict": "avoid",
          "outcome": "Unassessed changes are added",
          "explain": "The notice identifies a patch. A minor jump can introduce unrelated compatibility changes."
        },
        {
          "label": "Confirm affected clusters and target patch, then finish supported version, compatibility, capacity, and maintenance checks.",
          "next": "canary",
          "verdict": "best",
          "outcome": "The response remains scoped to the finding",
          "explain": "Inventory establishes exposure, and the checks protect a supported upgrade path."
        }
      ]
    },
    "canary": {
      "prompt": "Staging checks pass and the window is approved. What is the next production step?",
      "choices": [
        {
          "label": "Upgrade one planned unit at a time, checking health and capacity after each and pausing on regression.",
          "verdict": "best",
          "outcome": "The rollout has a stop point",
          "explain": "A staged sequence limits impact and supplies evidence between changes."
        },
        {
          "label": "Upgrade all nodes in parallel to finish quickly.",
          "verdict": "avoid",
          "outcome": "Capacity can be lost together",
          "explain": "Parallel changes remove observation points and can exceed disruption limits."
        }
      ]
    }
  }
}
```

## Summary

- Use current official release and security information to identify a fixed target.
- Kubernetes recommends prompt patch upgrades and supported minor releases.
- Verify API, add-on, node, and component compatibility before scheduling the change.
- Plan capacity, disruption handling, monitoring, and recovery before draining nodes.
- Deployment method determines which upgrade procedure is supported.
