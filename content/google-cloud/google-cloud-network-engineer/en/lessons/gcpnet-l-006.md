---
id: gcpnet-l-006
exam: google-cloud-network-engineer
exam_version: Course based on Professional Cloud Network Engineer exam guide v2.6
objective_ids:
- gcp-nw-1.4
lang: en
title: Plan GKE address ranges and access
summary: Plan GKE network ranges, control plane access, node egress, load balancing, and growth before cluster creation.
origin: ai-draft
sources:
- url: https://cloud.google.com/kubernetes-engine/docs/concepts/alias-ips
  title: VPC-native clusters (Google Cloud)
  checked: '2026-12-13'
  expect:
  - single subnet secondary IPv4 address range
  - VPC-native is the default network mode
- url: https://cloud.google.com/kubernetes-engine/docs/concepts/network-isolation
  title: About network isolation in GKE (Google Cloud)
  checked: '2026-12-13'
  expect:
  - customize network access for the control plane and nodes
  - Use only the DNS-based endpoint
  - private nodes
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
A media company is moving a service to GKE. Its team has a fixed VPC address plan, private worker nodes, separate development and production pools, and administrators on corporate networks. The first design reserves a node range but leaves little room for Pod growth. The team must size ranges, choose access controls, and plan traffic before creating the cluster.
:::

## What you need to know

### Plan the address groups

A VPC-native GKE cluster uses alias IP ranges for IPv4 and dual-stack networking. The subnet primary range supplies node addresses. A subnet secondary range supplies Pod addresses. Service addresses use a separate range, which can be a secondary range or, for supported cluster versions and modes, a Google-managed range. Keep these functions distinct. Pod and Service ranges are not interchangeable with node addresses simply because all are part of cluster networking.

VPC-native clusters make Pod addresses routable in the VPC without custom static routes. The ranges are reserved in the VPC before Pods are created. This supports route visibility and firewall rules that target Pod ranges. It also means the selected ranges affect connectivity with peered networks and connected on-premises environments. Check overlap before creating the cluster, including ranges used by other clusters and services.

Capacity planning requires more than counting current Pods. GKE allocates Pod address blocks to nodes based on the configured maximum Pods per node. The documented default allocation is a `/24` alias range per node for up to 110 Pods per node. The exact allocation depends on cluster settings. Calculate for expected nodes, autoscaling headroom, and future pools, then confirm settings for the intended cluster mode and version. A Pod secondary range can become the bottleneck even when the subnet has ample primary addresses.

Node ranges also constrain scale. Count nodes across all pools and account for growth before choosing a primary subnet size. Service IP allocation has its own sizing and lifecycle considerations. Maintain an allocation record with each range, purpose, owner, and expansion approach. Avoid assigning the same range to unrelated consumers if route exchange can later connect those networks.

### Separate control plane and node access

GKE control plane access concerns who can reach the Kubernetes API endpoint. Node access concerns how clients and workloads reach worker VMs. Private nodes have internal IP addresses only. They are not directly reachable from the public internet, but workloads that need internet egress require Cloud NAT or another defined egress path. In a Shared VPC configuration, check Private Google Access requirements when nodes need Google services without external addresses.

For the control plane, choose endpoint type and network restrictions according to administrator workflow. A DNS-based endpoint can be reached from networks that can reach Google Cloud APIs and uses IAM and authentication controls. IP-based endpoints can be restricted with authorized networks. Disabling the external control plane endpoint narrows exposure but changes how remote administrators connect. Do not equate private nodes with a private-only control plane. They are different controls and have separate consequences.

Authorized networks are a CIDR allowlist for IP-based control plane access. Use stable corporate egress ranges and include the actual source ranges seen by the endpoint. If a subnet is expanded, update the allowlist when needed. A list of home dynamic addresses is difficult to maintain. For changing client networks, consider the DNS-based endpoint and identity controls.

### Choose the application traffic path

A Kubernetes Service defines a stable way to reach a group of Pods. For traffic entering from outside the cluster, choose a supported load-balancing integration based on whether the service is public or internal, the protocol, and the required routing behavior. Gateway API and Ingress are separate ways to configure HTTP(S) or TLS exposure. Backend health and firewall reachability still matter. Address allocation alone does not make an application reachable.

Node pools let Standard clusters group nodes with different machine or configuration needs. Plan for workload capacity, maintenance, and isolation while keeping subnet and Pod ranges sufficient for all nodes. Autoscaling can increase address demand, so the network plan should include the maximum intended node count rather than only launch-day size.

IPv6 planning is distinct from IPv4. Dual-stack clusters assign IPv6 to nodes and Pods from designated ranges, while single-stack IPv6 behavior differs from alias IP allocation. Do not assume IPv4 subnet calculations apply unchanged. Select the stack type based on client support, connected network reachability, and service requirements, then verify the exact supported cluster mode and version.

### Compare decisions

| Design area | Main allocation or control | Failure if overlooked |
|---|---|---|
| Nodes | Subnet primary range | Nodes cannot be added when the range is exhausted |
| Pods | Subnet secondary range or configured Pod allocation | Scale can stop despite free node addresses |
| Services | Service address range | ClusterIP capacity or ownership becomes unclear |
| Control plane | DNS or IP endpoint, IAM, authorized networks | Administrators lose access or endpoint is overexposed |
| Nodes and egress | Private node setting plus NAT or another path | Workloads cannot fetch required external resources |
| Application ingress | Gateway, Ingress, or service load-balancing design | Clients cannot reach healthy backends as intended |

## How it works in practice

The team expects up to 40 nodes at launch and reserves room for 80 after autoscaling and a second production pool. It chooses a subnet primary range that supports planned node capacity and allocates a separate Pod secondary range using the configured per-node Pod limit. It reserves a distinct Service range and checks all allocations against corporate, clinic, and peered VPC inventories. This arithmetic goes into a reviewable design instead of relying on console defaults.

The team selects a VPC-native cluster and records the intended subnet and secondary range names. Before creation, it checks that another cluster cannot claim those ranges and that connected networks do not advertise overlapping prefixes. After provisioning, it verifies node, Pod, and Service allocations against the design. It checks route visibility from a test VM and confirms firewall rules reference the correct source range for each flow.

For administration, the company uses the DNS-based endpoint with IAM-based access for approved operators. If IP-based endpoints are required by a workflow, the team limits access to stable corporate CIDRs and tests from both an allowed and an unapproved network. It keeps endpoint access separate from private node configuration. Worker nodes have no external IP addresses, so the team enables and verifies an approved egress path for image pulls and required external APIs. Private Google Access is reviewed for the Shared VPC path.

For HTTP application traffic, the team selects the relevant GKE Gateway or Ingress pattern and validates backend health after rollout. It tests from an external client and from an internal client when both paths are required. The cluster network policy and VPC firewall layers are reviewed for actual source and destination ranges. A successful control plane command proves administrator reachability, not application ingress or Pod-to-Pod policy.

A capacity worksheet can use a simple model:

```text
planned_nodes = current_nodes + pool_growth + autoscaling_headroom
pod_range_need = planned_nodes * addresses_allocated_per_node
node_range_need = planned_nodes + subnet_reserved_addresses
```

This worksheet is a planning aid, not a substitute for exact allocation behavior. Final values must reflect the configured maximum Pods per node, cluster mode, address family, and documented reservation behavior. Recheck the calculation whenever pool size or Pod density changes.

:::warning Common pitfalls
- **Putting nodes, Pods, and Services in one mental bucket.** Track primary and secondary ranges separately, and identify the Service allocation method.
- **Sizing only for current nodes.** Include autoscaling and planned pools in both node and Pod capacity calculations.
- **Treating a private node as a private control plane.** Review node exposure and API endpoint access as separate settings.
- **Disabling external node addresses without planning egress.** Provide Cloud NAT or another suitable egress path for required destinations.
- **Allowlisting unstable administrator addresses.** Use stable corporate ranges or an endpoint and identity pattern suited to changing client locations.
- **Assuming successful `kubectl` access proves application connectivity.** Test ingress, backend health, firewall behavior, and workload egress independently.
:::

:::predict The GKE subnet has room for more nodes, but Pod creation fails as the cluster approaches its planned maximum. Which allocation should the team inspect before expanding the node subnet?
Inspect the Pod secondary range and its sizing assumptions, including maximum Pods per node and node pool growth. Node addresses and Pod addresses use different allocations. A larger primary range does not resolve Pod range exhaustion; verify service range capacity separately as well.
:::

:::exam-lens Exam focus
- Map node, Pod, and Service addresses to their allocation sources.
- Size primary and secondary ranges for node pool growth and Pod density.
- Distinguish control plane endpoint access from node addressability and workload egress.
- Choose network isolation and authorized network controls that preserve administrator access.
- Plan a load-balancing path and IPv4 or IPv6 mode from client and workload requirements.
:::

## Summary

- VPC-native GKE uses VPC address ranges to make Pod networking routable without custom static routes.
- Node, Pod, and Service addresses have separate allocation rules and capacity limits.
- Private nodes reduce direct exposure but still need an explicit egress design.
- Control plane endpoint access uses separate controls, including IAM, endpoint type, and authorized networks.
- Plan for autoscaling, pool growth, connected network overlap, and the selected load-balancing path before cluster creation.
