---
id: cca-l-003
exam: cilium-cca
objective_ids:
- cilium-cca-architecture-2
lang: en
title: Cilium components and endpoint IP management
summary: Trace how Cilium agents, the operator, and IPAM cooperate when Kubernetes schedules a workload.
origin: ai-draft
sources:
- url: https://docs.cilium.io/en/stable/overview/intro/
  title: Introduction to Cilium and Hubble (Cilium)
  checked: '2026-12-13'
  expect:
  - Cilium is open source software
  - security policies can be applied and updated
- url: https://docs.cilium.io/en/stable/network/concepts/ipam/
  title: IP Address Management (Cilium)
  checked: '2026-12-13'
  expect:
  - allocation and management of IP addresses
  - Don’t change the IPAM mode of an existing cluster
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
A regional hospital adds a worker pool for its appointment service. Pods start, but a subset remains pending after the node pool reaches its address allocation limit. The on-call administrator needs to identify which Cilium component owns each step and whether changing IPAM in place is a safe response.
:::

## What you need to know

### The components have different responsibilities

Cilium is the Kubernetes networking and security system installed into a cluster. Its node agent, commonly called `cilium-agent`, runs on each node. It observes Kubernetes and Cilium resources relevant to that node, configures the local datapath, manages local endpoints, and applies policy and service handling. The datapath is the part that processes packets. Cilium uses eBPF programs in the Linux kernel for networking, visibility, and policy functions.

The operator is a cluster-level component for tasks that need a wider view or should not be performed independently by every node agent. Its work includes cluster-wide coordination such as IP address allocation in IPAM modes that require it, and other control-plane integrations. Exact responsibilities depend on enabled features and the selected mode. Do not treat the operator as a packet forwarder: packet handling occurs on nodes through the datapath.

Kubernetes remains responsible for scheduling a Pod to a node and recording the Pod and node objects. Cilium integrates with Kubernetes through its CNI plugin when a Pod sandbox is created. The plugin and agent participate in configuring endpoint connectivity. A successful scheduling decision alone does not prove that the Pod has an address or working network; those are separate stages to inspect.

### Endpoint and identity

A Cilium endpoint represents a networked workload known to Cilium. It includes addressing and security context used by the local datapath. Cilium associates workloads with security identities based on labels and policy-relevant attributes. This lets policy refer to workload identity rather than relying only on an address that can change when a Pod is rescheduled.

IP address and identity solve different problems. IPAM assigns an address for packet delivery. Identity supplies a stable policy grouping while labels and policy remain equivalent. A Pod can receive a new IP after replacement while retaining the same policy identity. Conversely, changing labels in a way that changes policy can result in a different identity even if the Pod happens to keep a familiar address.

### Select IPAM for the environment

IPAM is responsible for allocating and managing addresses for Cilium-managed endpoints. Cilium supports several modes because clusters differ in who owns the Pod address ranges and how the underlay routes them. The current documentation lists Kubernetes host-scope, cluster-scope, multi-pool, CRD-backed, AWS ENI, Azure IPAM, and GKE modes. Cluster-scope is the documented default, but a default is not a universal recommendation for every platform.

In cluster-scope mode, Cilium controls cluster Pod address ranges and allocates from them for nodes. Kubernetes host-scope uses Kubernetes-provided node ranges. Multi-pool supports multiple pools and more flexible allocation. Cloud integrations such as AWS ENI, Azure IPAM, and GKE coordinate with the provider's networking allocation model. CRD-backed IPAM delegates allocation to an external controller or system represented through custom resources. The operator and integrations involved vary by mode.

Before selecting a mode, map address ownership and routing. Determine which component assigns node or Pod ranges, whether addresses must be directly routable on the cloud network, whether the cluster needs multiple pools, and what happens as capacity is consumed. Check the mode's supported routing combinations in the documentation. Do not assume two modes have identical tunnel and direct-routing support.

| Mode family | Address source or owner | Typical planning question |
|---|---|---|
| Kubernetes host-scope | Kubernetes node PodCIDRs | Does the cluster control plane allocate suitable ranges to every node? |
| Cluster-scope | Cilium-managed cluster pool | Is the pool large enough, and does the network support the chosen datapath? |
| Multi-pool | Cilium pools, including node allocation from pools | Do workloads need distinct pools or allocation constraints? |
| Cloud IPAM | Cloud provider networking | Must Pod addresses be native provider addresses, and are provider limits understood? |
| CRD-backed | External IPAM controller via custom resources | Is the external allocator healthy and authoritative? |

### Address capacity is an operational dependency

An exhausted pool can prevent new endpoints from being configured even when CPU and memory are available. Capacity planning should account for node count, expected Pod density, rollout overlap, and any reserved addresses according to the chosen mode. The precise allocation unit differs: some modes allocate a node-sized range, while others allocate addresses through cloud interfaces or pools. Use the mode-specific allocation documentation rather than applying a generic formula to every backend.

The hospital should compare the number of available addresses with current allocations and the maximum scheduled workload during a rolling update. It should also inspect whether the problem is cluster-wide or isolated to a node or pool. A global increase may waste scarce address space or overlap another network; a local shortage may instead reflect a node pool assignment or cloud quota issue.

## How it works in practice

For the hospital ticket, first collect Kubernetes and Cilium state without changing the cluster:

```sh
kubectl get nodes -o wide
kubectl get pods -A -o wide
kubectl -n kube-system get pods -l k8s-app=cilium -o wide
cilium status
```

Confirm which node owns a pending Pod and whether the Cilium agent on that node is ready. Read the Pod events for address allocation or sandbox errors. Then inspect Cilium's configured IPAM mode and pool or provider allocation state using the version-appropriate Cilium CLI and Kubernetes resources. The exact resource names vary by mode and release, so use the documentation for the installed version. Do not infer exhaustion from a generic `Pending` status alone.

Suppose the event reports that the node's allocation range is full during a rolling deployment. Compare the node's assigned range, addresses already allocated, and expected temporary overlap between old and new replicas. If the cloud integration is used, check provider-side limits and allocation health as well. If a custom resource pool is used, check that the pool has free addresses and that the allocator is reconciling it.

The operator's health is relevant when the selected IPAM mode relies on its coordination. Check its deployment status and logs for reconciliation errors. If only one node fails while the operator is healthy and other nodes allocate correctly, focus on that node's pool, route, or provider attachment. If all new endpoints fail across nodes, investigate the shared pool or control-plane integration.

Treat an IPAM mode change as a migration. The Cilium documentation warns that changing the mode of an existing cluster outside a documented migration can cause persistent connectivity disruption. The documented online migration path is specifically cluster-scope to multi-pool. For other changes, plan a fresh cluster or a vendor-documented procedure, test workload movement and rollback, and preserve the old cluster's connectivity until the new configuration is proven.

### Diagnostic follow-up: confirm whether IPAM is actually exhausted

A Pod stays Pending during a rolling deployment. Its event reports that the node allocation range is full. The Cilium agent is Ready, and other nodes continue to allocate addresses. Compare the node's assigned range with addresses already allocated and the temporary overlap between old and new replicas. The Pending state alone would not have established exhaustion; the event and allocation data provide the relevant evidence. If the configured pool has free addresses but the node still cannot allocate, inspect the node's reconciliation and provider attachment rather than expanding every pool.

If the same event appears on several nodes, check the shared pool or provider integration. For a cloud-backed allocation, review provider-side limits and allocation health. For a custom resource pool, confirm that free addresses exist and that the allocator is reconciling it. Use the resource names and Cilium CLI commands appropriate to the installed release. Do not copy a resource name from a different IPAM mode without confirming it exists in this cluster.

Record the Pod, namespace, node, event time, selected IPAM mode, node range, allocated addresses, and operator health. If a change to capacity is justified, plan it using the documented mode-specific procedure and retest a new Pod on the affected node. Treat the migration warning as a separate constraint: an existing-cluster IPAM mode change needs a documented migration path. The online path described here is cluster-scope to multi-pool; other mode changes need a documented procedure or a fresh cluster plan.

:::predict Only one node reports a full allocation range during a rolling deployment, while other nodes and the operator are healthy. What should be compared before changing the shared pool or IPAM mode?
Compare that node's assigned range, allocated addresses, temporary replica overlap, and provider or pool attachment with a working node. The evidence is node-specific, so investigate its allocation path before changing shared capacity or planning a mode migration.
:::

:::warning Common pitfalls
- **Blaming scheduling for every pending Pod.** Read events and distinguish scheduling from CNI setup and address allocation.
- **Treating the operator as the packet path.** The node agent configures local datapath behavior; the operator coordinates selected cluster tasks.
- **Assuming Pod IP is a durable identity.** Use labels and Cilium security identity for policy reasoning.
- **Changing IPAM mode to relieve pressure immediately.** Check pool capacity and use a documented migration plan.
- **Using a single address-capacity calculation for all modes.** Allocation units and provider constraints differ.
:::

:::exam-lens Exam focus
- Assign node agent, operator, CNI integration, and datapath responsibilities correctly.
- Distinguish workload address allocation from policy identity.
- Select an IPAM mode based on address ownership, routing, and platform constraints.
- Recognize that IPAM mode changes require documented migration planning.
:::

## Summary

- Cilium's node agent configures local endpoint and datapath behavior; the operator coordinates cluster-level work.
- IPAM assigns endpoint addresses according to a selected allocation model.
- Addressing and policy identity are related but distinct concepts.
- Pool capacity and provider limits can block endpoint creation independently of scheduling resources.
- Treat mode changes as migrations and follow the documented path for the installed version.
