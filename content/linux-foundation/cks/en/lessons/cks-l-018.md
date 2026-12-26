---
id: cks-l-018
exam: cks
exam_version: CKS Curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- cks-2.4
lang: en
title: Execute and verify a kubeadm cluster upgrade
summary: Follow kubeadm's staged control-plane and node procedures, then verify cluster health and use
  documented recovery information when a step fails.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/tasks/administer-cluster/kubeadm/kubeadm-upgrade/
  title: Upgrading kubeadm clusters (Kubernetes)
  checked: '2026-12-13'
  expect:
  - sudo kubeadm upgrade plan
  - kubectl drain <node-to-drain> --ignore-daemonsets
- url: https://kubernetes.io/docs/tasks/administer-cluster/cluster-upgrade/
  title: Cluster upgrade procedure
  checked: '2026-12-13'
  expect:
  - Upgrade a cluster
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
A SaaS operator has approved a Kubernetes patch upgrade after a security review. Its production cluster has three kubeadm control-plane nodes and a pool of Linux workers. The maintenance lead needs to sequence package changes so the API remains available, nodes return to service, and the security ticket has evidence that the target version is running.
:::

## What you need to know

### The deployment tool controls the procedure

Kubernetes clusters are installed and maintained in different ways. A managed control plane, an enterprise distribution, and a kubeadm cluster can expose different supported workflows. Before using a command sequence, confirm how the cluster was deployed and consult the procedure for that tool and target release. The upstream cluster upgrade page provides kubeadm instructions and separate guidance for manual deployments; it also warns that manual steps do not cover third-party extensions.

This lesson covers kubeadm. It does not replace the target release instructions. Package names, repository configuration, component versions, and prerequisites can change. Select documentation for the exact target minor release and operating system. Confirm the node is Linux if using the Linux package examples.

### Plan before applying

On the first control-plane node, the kubeadm guide directs the operator to install the intended kubeadm package version and run `kubeadm upgrade plan`. The plan checks whether the cluster can be upgraded and presents available versions and component configuration states. It helps expose an invalid target before the operator applies it. It does not replace reviewing the release notes, compatibility requirements, or maintenance plan.

The first control-plane node uses `kubeadm upgrade apply <version>`. Additional control-plane nodes use `kubeadm upgrade node` after the first node has completed. Control-plane nodes are upgraded one at a time. This keeps the maintenance operation bounded and gives the team a clear point to stop if the API or cluster health degrades.

Kubeadm-managed certificates are renewed by default as part of its upgrade procedure. Treat certificate behavior as part of the change plan. Do not disable renewal casually. If an environment has a specific certificate management policy, evaluate it against the release documentation and operational requirements before running the upgrade.

### Upgrade workers safely

For a node that will be maintained, `kubectl drain` marks it unschedulable and evicts workload pods while respecting Kubernetes eviction behavior. DaemonSet-managed pods remain, so the documented example includes `--ignore-daemonsets`. Review PodDisruptionBudgets and available capacity first. If drain cannot proceed, determine which workload or policy is blocking it. Avoid using force flags to hide a capacity or availability problem.

After the node is prepared, upgrade kubelet and kubectl according to the version-specific package instructions. Restart kubelet if directed, inspect its service state, then make the node schedulable with `kubectl uncordon`. Upgrade worker nodes one at a time or in small groups that retain the minimum capacity needed for applications. A batch size is an availability decision, not just an installation convenience.

### Verify behavior, not only version strings

A completed command is not sufficient evidence that the cluster is healthy. Check that nodes are `Ready`, versions match the target, and control-plane components respond. Review system and application signals, including API errors, DNS resolution, networking, storage attachment, admission, and workload readiness. Choose checks based on the services in the cluster.

Some compatibility problems appear only when controllers reconcile objects or workloads restart. After the upgrade, validate representative deployments, stateful workloads, jobs, ingress paths, and security controls. Confirm that monitoring and audit pipelines still receive events. Keep the change open until the service owner agrees that the verification criteria have passed.

Kubeadm can create backup directories for local etcd data and static Pod manifests during an upgrade. Their presence does not mean every cluster uses local etcd, and external etcd changes what those local backups contain. Know the topology before depending on a recovery artifact. Preserve the documented backup path and follow the recovery instructions for the specific failure. Never assume that reversing package versions reverses every control-plane state change.

### Stop, investigate, and recover

If `kubeadm upgrade` fails, the documentation describes rerunning the command as an idempotent way to move toward the declared state. That is not a license to retry blindly. First capture the error, inspect control-plane and kubelet health, determine the current component versions, and establish whether the failure occurred before or after a state change. Then follow the matching recovery section and escalate when the evidence indicates a data or quorum problem.

The safe response is to stop the rollout, preserve logs, and prevent additional nodes from entering maintenance until the failed node and cluster are understood. A failed node can be isolated from scheduling while the on-call team protects the remaining capacity. If the API is healthy but one worker is not, the recovery scope differs from a control-plane or etcd failure. Do not apply a generic rollback to either case.

## How it works in practice

The operator first confirms the kubeconfig context and baseline status, then records the target release and checks the corresponding kubeadm guide. On the first control-plane node, the target version of kubeadm is installed through the operating system's configured Kubernetes package repository. Package pinning or holding commands depend on the distribution and should match the official procedure for that release.

The operator checks the upgrade plan:

```sh
sudo kubeadm upgrade plan
```

If the selected version is approved and the checks pass, the first control-plane node is upgraded using the documented version syntax. In a real change, replace the placeholder with the selected release and verify it against the plan:

```sh
sudo kubeadm upgrade apply v1.37.x
```

This example illustrates the command shape only. It is not a recommendation to install a particular patch. The release-specific page contains package steps and any prerequisites. Once the first control-plane node is healthy, each additional control-plane node follows its documented `kubeadm upgrade node` path, sequentially.

For each worker, the team checks capacity and disruption budgets, then drains it:

```sh
kubectl drain worker-a --ignore-daemonsets
```

It upgrades kubelet and kubectl using the matching package repository, restarts kubelet where the procedure directs, and checks node status. When healthy, the operator returns it to scheduling:

```sh
kubectl uncordon worker-a
kubectl get nodes -o wide
```

The change lead compares node versions with the target and checks critical service probes. The next node does not begin until the current batch has returned to the agreed health state. If a node remains `NotReady`, the lead records its conditions and kubelet logs, stops the batch, and follows the failure procedure. A healthy rollout ends with application checks and a ticket record of actual versions, backup evidence, tests, and remaining exceptions.

## Comparison

| Stage | Control-plane node | Worker node |
|---|---|---|
| First action | Plan and upgrade the first node with kubeadm | Drain the node before package maintenance |
| Main kubeadm command | `kubeadm upgrade apply` on first control-plane node | `kubeadm upgrade node` updates node configuration |
| Versioned binaries | Control-plane packages follow the target procedure | kubelet and kubectl follow target package instructions |
| Capacity concern | Preserve API and control-plane health | Preserve application scheduling and disruption limits |
| Return check | Confirm control-plane health before next node | Confirm node readiness, then uncordon |

The table is a sequencing aid, not a substitute for exact package instructions. Add-on components such as CNI plugins can have their own upgrade requirements. Check their official documentation and coordinate any separate step with the same change plan.

:::warning Common pitfalls
- **Running `upgrade apply` on every control-plane node.** The documented first-node and additional-node procedures differ.
- **Starting with worker package changes before draining.** Prepare the node and check workload disruption first.
- **Draining all workers together.** Small controlled batches preserve application capacity and reveal failures sooner.
- **Assuming the example patch is current.** Use the target release page and package repository for the actual selected version.
- **Uncordoning a node without checking it.** Verify readiness and service behavior before allowing new workloads to schedule.
- **Treating a failed command as proof of rollback.** Inspect the resulting state and use the documented recovery path.
:::

:::exam-lens Exam focus
- Match the upgrade sequence to kubeadm and the cluster's role topology.
- Distinguish the first control-plane node from additional control-plane nodes.
- Prepare workers with drain and return healthy nodes with uncordon.
- Verify target versions and operational health after each controlled batch.
- Recognize when deployment-specific instructions or recovery guidance are required.
:::

:::predict The first kubeadm control-plane node reports the target version after upgrade, but one worker remains on the prior package and is cordoned. What evidence is needed before closing the change?
Upgrade the worker using the target release procedure, verify its kubelet version and Ready state, then validate representative workloads and node agents before uncordoning according to the maintenance plan. A control-plane version alone does not prove worker completion.
:::

## Summary

- Confirm the cluster deployment method and exact target release before acting.
- Use `kubeadm upgrade plan` before applying an approved version.
- Upgrade the first and additional control-plane nodes with their respective kubeadm procedures.
- Drain workers, upgrade them in capacity-aware batches, verify them, and uncordon them.
- Stop on health failures, inspect actual state, and follow the documented recovery procedure.
