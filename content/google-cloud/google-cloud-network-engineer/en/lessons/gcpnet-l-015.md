---
id: gcpnet-l-015
exam: google-cloud-network-engineer
exam_version: Course based on Professional Cloud Network Engineer exam guide v2.6
objective_ids:
- gcp-nw-2.4
lang: en
title: Plan VPC-native GKE address ranges
summary: Allocate subnet primary and secondary ranges for GKE nodes, Pods, and Services while accounting for growth.
origin: ai-draft
sources:
- url: https://cloud.google.com/kubernetes-engine/docs/concepts/alias-ips
  title: VPC-native clusters
  checked: '2026-12-13'
  expect:
  - Pod IP addresses are natively routable
- url: https://cloud.google.com/kubernetes-engine/docs/how-to/private-clusters
  title: Customize your network isolation in GKE
  checked: '2026-12-13'
  expect:
  - Pod IP addresses and Service IP addresses come from two subnet secondary IP address ranges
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
A media company is moving a batch processing platform to a Standard GKE cluster in a Shared VPC. Its central network team assigns subnet ranges, while the platform team controls node pools and Pod density. A capacity review found that the proposed Pod range cannot support the planned node count, so both teams need a clear allocation and ownership model before cluster creation.
:::

## What you need to know
### VPC-native addressing
New GKE clusters use VPC-native networking by default. In an IPv4 VPC-native cluster, node addresses come from the subnet primary range. Pod addresses come from a subnet secondary range designated for Pods. Service ClusterIP addresses use a different allocation, typically another secondary range when using subnet-based Service allocation. The cluster's exact supported configuration depends on its version and selected networking mode, so verify the current GKE setup guide before provisioning.

VPC-native Pod addresses are alias IP ranges associated with nodes. They are reserved in the VPC before Pods are created. This makes Pods routable through the VPC without custom static routes and allows network policy and firewall design to use Pod ranges. It also makes address planning a shared network responsibility. Pod ranges can be reachable through Cloud VPN or Cloud Interconnect when routing is configured, so do not allocate them without considering on-premises routes and other connected VPCs.

### Capacity calculation
Each node needs an allocated Pod range based on the configured maximum Pods per node. The default documented allocation commonly gives a node a `/24` alias range when the maximum is 110 Pods, but a cluster can configure different Pod limits. Do not assume a particular range size without checking the cluster's setting. Calculate capacity from node count multiplied by per-node allocated addresses, then select a secondary CIDR with enough room plus operational growth. A `/20` contains 4,096 addresses; a `/18` contains 16,384. Reserve more than the exact current workload requirement when autoscaling or future node pools are expected.

The primary subnet range also limits node IP assignment. A subnet has reserved addresses, so usable capacity is lower than the raw count. Include control plane and management needs as documented for the chosen cluster type. Service ranges need their own capacity review. A Service IP is virtual cluster addressing, not a node address; reusing the Pod range or primary range creates allocation conflicts and fails the network design.

### Shared VPC ownership
In Shared VPC, the host project owns the VPC and subnets. A service project can host the GKE cluster and consume a subnet when the required IAM roles and API configuration are in place. Coordinate range allocation with the host project team. Private Google Access behavior differs in some Shared VPC creation flows, so verify the network's actual settings rather than relying on a default assumption. Document which team can expand a subnet and how the cluster is updated to recognize a changed primary range.

## How it works in practice
Suppose the first phase needs 30 nodes, with a possible growth to 60 nodes. The cluster is configured for up to 64 Pods per node. The platform and network teams confirm the per-node Pod address allocation for that setting in the GKE range documentation. They then calculate current and growth capacity using that allocation, not the count of running Pods. If the allocation is `/25` per node, 60 nodes consume 7,680 Pod addresses. A `/19` contains 8,192 addresses, leaving limited room for expansion; the team should choose a larger range if additional pools are likely.

The host project owner reserves a primary subnet range for node addresses and two non-overlapping secondary ranges for Pods and Services. The team checks those ranges against corporate IPAM, on-premises advertisements, NCC-connected VPCs, and existing Shared VPC subnets. It records the cluster name, service project, subnet, secondary-range names, and owners in the change ticket.

Before cluster creation, inspect the subnet configuration and confirm each secondary range name is unassigned. For a Standard cluster, the platform team selects the host project's subnet and the named Pod and Service ranges using the supported `gcloud container clusters create` options. Flag names can change across CLI releases, so verify them with `gcloud container clusters create --help` and the current GKE documentation. Do not paste a generic command that omits project, location, release channel, and range names.

After creation, inspect the cluster's network and IP allocation fields. Compare allocated ranges with the ticket. Create a test workload and verify its Pod address falls inside the approved Pod range, while a node address falls inside the primary range. Confirm the Service receives an address from the intended Service range. Check effective routes and firewall behavior from any connected on-premises network only if that reachability is intended. Keep the allocation report with the change record.

| Address space | Purpose | Planning question |
|---|---|---|
| Subnet primary range | Node IP addresses | Can planned and replacement nodes fit? |
| Pod secondary range | Pod alias IP allocation | Does per-node allocation support growth? |
| Service range | Cluster Service IP addresses | Is it distinct and large enough for Services? |
| Control plane range | Private cluster control plane connectivity when applicable | Is it non-overlapping and reachable as designed? |

### Capacity and lifecycle review
Address plans should account for future nodes and new pools, not just the first deployment. Autoscaling may allocate addresses for nodes before the matching workload load arrives. Revisit the estimate when changing maximum Pods per node, adding a separate pool, or adopting another cluster version with different address features. Keep the source assumptions beside the calculation so another operator can reproduce it.

Use IPAM as the source of truth for reservations. A GKE cluster can be healthy while another team unknowingly reserves an overlapping range in a connected network. Include the service project and subnet host project in the record. When ranges are changed, validate the expanded primary range and the cluster's authorized network configuration before replacing nodes. That sequence reduces the chance that an upgrade triggers a repeated node registration failure.



:::warning Common pitfalls
- Sizing the Pod range from current running Pods. Capacity is reserved per node according to configured limits.
- Reusing a secondary range for both Pods and Services. Keep their allocations distinct.
- Forgetting connected networks. Pod ranges may be advertised or reachable through hybrid connectivity.
- Treating raw subnet size as usable node capacity. Account for reserved addresses and planned growth.
- Assuming Shared VPC defaults match standalone VPC behavior. Verify host subnet permissions and service settings.
:::

:::predict Forecast Pod demand exceeds remaining Pod range while node capacity remains available. Which address pool needs resizing?
The Pod secondary range. Node capacity and the primary node range do not add Pod addresses. Recalculate allocation and growth against that secondary range before planning a supported expansion.
:::

:::exam-lens Exam focus
- Identify the roles of the subnet primary and secondary ranges in a VPC-native cluster.
- Calculate Pod address capacity from node and per-node allocation assumptions.
- Plan non-overlapping ranges across Shared VPC and connected networks.
- Verify cluster configuration and address allocation after provisioning.
:::

## Summary
- VPC-native clusters use VPC subnet ranges for nodes, Pods, and Services.
- Pod capacity depends on per-node allocation, not only active Pod count.
- Reserve separate ranges and coordinate ownership in Shared VPC.
- Check overlap with on-premises, peered, and NCC-connected networks.
- Validate actual assignments after cluster creation.
