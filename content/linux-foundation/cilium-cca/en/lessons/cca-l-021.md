---
id: cca-l-021
exam: cilium-cca
objective_ids:
- cilium-cca-installation-configuration-1
lang: en
title: Inspecting Cilium configuration during a controlled change
summary: Use the Cilium CLI and Kubernetes views to establish the running configuration before changing a cluster.
origin: ai-draft
sources:
- url: https://docs.cilium.io/en/stable/operations/troubleshooting/
  title: Troubleshooting (Cilium)
  checked: '2026-12-13'
  expect:
  - An initial overview of Cilium can be retrieved by listing all pods
  - Detailed information about the status of Cilium
- url: https://docs.cilium.io/en/stable/installation/k8s-install-helm/
  title: Installation using Helm (Cilium)
  checked: '2026-12-13'
  expect:
  - manually select the best datapath and IPAM mode
  - Default Configuration
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Not stated on the current public exam page or exam-language guide
---

:::brief Scenario
A regional retailer reports intermittent DNS failures after a maintenance window. The platform operator suspects a recent Cilium configuration change, but several nodes look healthy and the change record is incomplete. Before editing anything, the operator needs a cluster-wide view and node-level evidence that can be compared with the approved settings.
:::

## What you need to know

### Start with the management plane

Cilium runs as agents on Kubernetes nodes and exposes status through both Kubernetes resources and Cilium-specific commands. These views answer different questions. Kubernetes can show whether the agent pods are scheduled, ready, restarting, or stuck. The Cilium status command reports the agent's view of Kubernetes connectivity, controllers, health, proxy, IPAM, and other enabled components. A pod marked Running alone does not establish that its agent has converged on the intended configuration or that cluster paths work.

The Cilium CLI is an operator client for inspecting and managing a Cilium installation. Its status output summarizes the deployment, while Kubernetes commands remain useful when the CLI cannot connect or when a particular pod needs investigation. The troubleshooting documentation also demonstrates `cilium-dbg status` inside an agent pod. This is a node-specific view and is useful when one node disagrees with the rest. Do not confuse the CLI client with the agent's debug binary. Use the supported command shown for the installed release and follow the relevant versioned documentation.

### Read before you modify

Configuration is a set of choices with dependencies. Installation guides identify datapath and IPAM as environment-specific decisions. Generic Helm installation documents encapsulation with cluster-pool IPAM and Kubernetes CRDs as defaults, while a platform-specific guide can prescribe different settings. Therefore, a copied command is not proof that its values suit the target cluster. Compare the installed release, chart values, cluster distribution, pod addressing model, and network design before proposing an edit.

Establish a baseline first. Record the Kubernetes context and namespace, list Cilium agents, capture status, and inspect recent events or logs only for the affected node. If the cluster is managed through Helm, inspect the release values through the same administrative process used for the installation. Keep credentials and full configuration exports in approved secure storage. A ticket needs only relevant output, not unrelated secrets or environment data.

Status is diagnostic evidence, not a synthetic application test. Healthy controllers and reachable nodes tell you that components report healthy relationships. They do not prove that the retailer's DNS request traverses every required policy and service path. Pair status with a minimal, authorized connectivity test and an application-side observation. If only one node fails, compare that node with a healthy peer before changing cluster-wide values.

### Configuration changes and scope

A Cilium configuration change can affect address allocation, routing, encapsulation, policy enforcement, or proxy behavior. The consequences depend on the selected mode and surrounding cluster networking. Treat a change as a planned rollout: identify the desired state, the affected nodes, expected control-plane transitions, and a rollback path. For a setting that changes how agents communicate or allocate addresses, a partially applied rollout can create mixed behavior. Monitor each stage and pause if the observed state departs from the planned result.

A Helm value is not necessarily a live imperative toggle. It is an input to a release rendering process, and changing a value may replace or restart resources. A direct patch to a generated object can later be overwritten by the release manager. Use the same source of truth that owns the installation. If the deployment was installed with Cilium CLI, use that workflow and its documented configuration mechanism. Do not mix owners casually, because drift becomes difficult to explain.

## How it works in practice

For the DNS ticket, first confirm the intended cluster context and collect a compact baseline:

```sh
kubectl config current-context
kubectl -n kube-system get pods -l k8s-app=cilium -o wide
cilium status
```

The first command guards against inspecting or changing the wrong cluster. The pod listing shows placement and readiness. The status command summarizes Cilium. If the CLI reports a connection problem or a single agent is unhealthy, select that agent from the pod list and inspect it directly:

```sh
kubectl -n kube-system exec cilium-abcde -- cilium-dbg status
kubectl -n kube-system logs --timestamps cilium-abcde
```

Replace `cilium-abcde` with the actual pod name. If the pod restarted, Kubernetes can retrieve its previous container log with `kubectl -n kube-system logs --timestamps -p cilium-abcde`. Preserve timestamps so the output can be compared with the maintenance window. Avoid dumping every node's logs into the ticket before narrowing the fault.

Suppose all agents are ready, but one node reports a Kubernetes API error while peers report healthy API access. Compare the node's agent status, recent restart history, and API reachability with the cluster control-plane record. This localizes investigation without concluding that a global configuration change is needed. If all agents report normal status but DNS still fails, examine the affected workload path and its policy and service behavior. The status summary cannot establish that the exact query was allowed or answered.

Before modifying a value, capture the owning release and its current values using the team's approved Helm access. Compare the values with the installation record and the cluster's platform-specific requirements. For a generic installation, the documented default combination is encapsulation, cluster-pool IPAM, and the Kubernetes CRD datastore. Do not force that combination onto a managed platform whose guide calls for a different configuration. Prepare the value change in the source of truth, review its rendered impact, and apply through the established change window. After rollout, repeat the status and pod checks, then verify the reported DNS transaction from an authorized test workload.

### Choosing a diagnostic view

| View | Best use | Limitation |
|---|---|---|
| Kubernetes pod listing | Placement, readiness, restarts | Does not explain Cilium subsystem health |
| `cilium status` | Deployment-level component summary | Does not prove a specific application flow |
| `cilium-dbg status` in an agent | Detailed state on one node | A single node view may not represent the cluster |
| Agent logs | Timeline and error details | High volume; correlate with a specific incident |

### Worked diagnostic: localize one agent disagreement

A pod listing shows the Cilium agents scheduled, but one node has a recent restart and its `cilium-dbg status` reports an API connectivity error. Peer nodes report healthy API access. This is a node-specific discrepancy, not evidence that the cluster-wide datapath setting should change. Preserve timestamps, inspect the affected agent's recent logs, and compare the node's condition with the maintenance record and a healthy peer. If the status becomes healthy but the DNS request still fails, move to the workload path and check the relevant policy, service, and application response. Keep each claim tied to the view that supports it: Kubernetes shows pod placement and restart state; agent status shows that agent's subsystem view; an authorized DNS test shows the tested query outcome.

:::predict All Cilium pods are listed as Running. On one node, `cilium-dbg status` reports that Kubernetes API access is failing; agents on peer nodes report it as healthy. Should the operator change a cluster-wide IPAM value first? What should be compared?
No. The evidence isolates a disagreement on one node and does not point to IPAM. Preserve the affected agent's status and timestamped logs, compare them with a healthy peer and the control-plane record, then investigate that node's API path. Revisit cluster-wide configuration only if broader evidence supports it.
:::

:::warning Common pitfalls
- **Treating Running as healthy networking.** Check Cilium status and a scoped traffic test as well.
- **Changing the wrong cluster.** Confirm the active Kubernetes context before every read or change.
- **Assuming generic defaults fit every platform.** Check the platform-specific installation guide and current cluster design.
- **Editing generated objects directly.** Change the owning Helm or Cilium CLI configuration so reconciliation preserves intent.
- **Using cluster-wide changes to address one node.** Compare the affected agent with a healthy peer first.
- **Saving broad diagnostic output in an open ticket.** Limit evidence to relevant status and logs, and protect sensitive configuration.
:::

:::exam-lens Exam focus
- Distinguish Kubernetes pod health from Cilium component status.
- Select a node-specific status inspection when one agent behaves differently.
- Recognize datapath and IPAM as environment-dependent installation choices.
- Explain why the installation's source of truth should own configuration changes.
:::

## Summary

- Confirm context and collect a baseline before changing Cilium.
- Kubernetes pod listings and Cilium status provide complementary evidence.
- `cilium-dbg status` can help isolate one agent's condition.
- Installation defaults are not universal across Kubernetes platforms.
- Verify both component health and the affected application path after a change.
