---
id: gcpnet-l-008
exam: google-cloud-network-engineer
exam_version: Course based on Professional Cloud Network Engineer exam guide v2.6
objective_ids:
- gcp-nw-1.4
lang: en
title: Plan GKE address families and node-pool growth
summary: Match GKE IPv4 and IPv6 cluster modes, Pod ranges, node pools, and load balancer address families to workload
  growth and client reachability.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/kubernetes-engine/docs/concepts/alias-ips
  title: VPC-native clusters and IP allocation
  checked: '2026-12-13'
  expect:
  - For Pods and nodes, GKE allocates both IPv4 and IPv6 addresses
  - Dual-stack networking is only available for VPC-native clusters clusters with GKE Dataplane V2 enabled
  - Dual-stack Services are supported
- url: https://docs.cloud.google.com/kubernetes-engine/docs/how-to/flexible-pod-cidr
  title: Configure maximum Pods per node
  checked: '2026-12-13'
  expect:
  - When you create a cluster, the size of the secondary IP address range for Pods is immutable
  - Reducing the maximum number of Pods per node allows each node to have a smaller Pod CIDR range
- url: https://docs.cloud.google.com/kubernetes-engine/docs/how-to/multi-pod-cidr
  title: Adding Pod IPv4 address ranges
  checked: '2026-12-13'
  expect:
  - Node pool custom Pod IPv4 address range managed by GKE
  - additional Pod IPv4 address ranges
- url: https://docs.cloud.google.com/kubernetes-engine/docs/concepts/service-load-balancer-parameters
  title: LoadBalancer Service parameters
  checked: '2026-12-13'
  expect:
  - The IPv6 access type of the subnet that provides the load balancer's IP address must match the type of load
    balancer
  - GKE supports this feature on both single-stack IPv6 clusters and dual-stack clusters, provided that the Service
    is single-stack IPv6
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
A media company is moving services from an IPv4-only cluster to a GKE regional cluster used by both legacy clients and a new IPv6-capable partner. The team plans to grow from three Standard node pools to separate pools for batch and latency-sensitive work. The subnet has limited IPv4 space, but the partner requires IPv6 connectivity to selected services. The architect must choose the cluster address family, reserve Pod capacity, and align each service's load balancer with the clients it should reach.
:::

## What you need to know

### Pick an address family for the requirement

GKE address planning begins with client and dependency support, not with a preference for a newer protocol. An IPv4-only design remains appropriate when all clients, connected networks, services, and operational tools are IPv4. Dual-stack provides both IPv4 and IPv6 for nodes and Pods, while each Service can use a single address family or dual-stack addresses. This can support gradual adoption, but it does not translate traffic between IPv4-only and IPv6-only clients. If an endpoint must serve both families, the application and its service exposure must support the selected service configuration.

GKE dual-stack has prerequisites and limitations. The current GKE documentation describes it for VPC-native clusters with Dataplane V2 in custom-mode VPCs. Nodes and Pods receive both address families. Services can be IPv4-only, IPv6-only, or dual-stack according to the supported Service type and configuration. Windows nodes do not support IPv6 networking. Dual-stack also uses more memory per node than IPv4-only networking, so capacity testing should include the networking overhead. Confirm the cluster version, mode, workload operating systems, and service types before treating dual-stack as a drop-in change.

Single-stack IPv6 is a separate model, not a way to turn an existing dual-stack plan into IPv6-only by changing a Service. Its availability, supported node types, integrations, and lifecycle can differ from dual-stack. Review the current create-cluster guidance for the intended region and node types. Do not promise IPv6-only operation to every workload until DNS, dependencies, monitoring, image access, and any required IPv4 destinations have been validated. If the partner only requires IPv6 on a frontend, a dual-stack cluster with an IPv6 Service may be a more limited change than readdressing nodes and Pods.

### Size Pod ranges around node pools

In a VPC-native IPv4 cluster, nodes use the subnet's primary range and Pods use secondary IPv4 ranges. Each node receives a Pod CIDR allocation sized from the maximum Pods per node configuration. Thus, the maximum node count and maximum Pods per node jointly determine how much Pod space is consumed. A cluster with many small node pools can still exhaust one shared Pod range if the ranges were not planned for total scale.

The cluster-level Pod secondary range is immutable after cluster creation. If its capacity is exhausted, GKE supports discontiguous multi-Pod CIDR so additional Pod ranges can be added. In applicable configurations, a new node pool can use an existing secondary range or have GKE create a custom Pod range. The node pool's range selection is a creation-time choice and cannot be changed after that pool is created. Treat node-pool design as address allocation, not only compute sizing.

A smaller maximum Pods per node can reduce the block allocated to each node and let more nodes fit in a constrained range. This trades address efficiency against workload density and scheduling flexibility. Set the maximum from realistic Pod density, autoscaling limits, daemonsets, and expected headroom. It is not safe to size from currently running application Pods alone. Check all ranges for overlap with other cluster, subnet, peering, hybrid, and service allocations. If a node pool uses a separate Pod range, keep the range name and owning pool in IPAM so firewall and route reviews can identify its purpose.

Node pools group nodes with shared configuration and scaling behavior. They do not automatically create a security boundary or distinct control-plane access path. A separate pool may be useful for machine types, operating systems, autoscaling limits, or workloads with different capacity needs. Network policy and identity controls still need to enforce workload isolation. Decide whether each pool shares the cluster's subnet primary range and which Pod secondary range it consumes. Include upgrade surge and autoscaling behavior when forecasting temporary and steady-state address demand.

### Match load balancer exposure to the client

A Kubernetes `LoadBalancer` Service provisions a Google Cloud load balancer whose type and frontend depend on the Service configuration, annotations, cluster version, and related settings. Decide whether clients are internal or external, which address family they use, and which network tier or subnet provides the frontend. The backend can be healthy while clients fail because the frontend address family, route, firewall, or subnet access type does not match their path.

With dual-stack cluster networking, a Service's `ipFamilyPolicy` and `ipFamilies` express the intended frontend family. A single-stack IPv6 Service in a dual-stack cluster must request IPv6 explicitly; do not assume that dual-stack on the cluster makes every Service dual-stack. For IPv6 load balancers, the subnet that supplies the frontend address must have an IPv6 access type that matches the internal or external load balancer. A mismatch can require a dedicated load balancer subnet. External IPv6 load balancing is documented as Premium Tier. Some IPv6 load balancer features are version- and release-stage-dependent, so check the current feature prerequisites and regional availability before using BYOIPv6 or a new load balancer variant.

A load balancer exposes a service endpoint; it does not allocate Pod addresses or make the control plane reachable. Plan frontend address ranges and DNS records separately from node primary addresses, Pod ranges, Service cluster IPs, and control-plane endpoints. If a service must be private, select an internal load balancer and confirm consumers have VPC reachability. If public, use an external frontend and review firewall and application controls. Test from both intended and out-of-scope client networks.

### Compare allocation and exposure decisions

| Choice | Plan for | Check before rollout |
|---|---|---|
| IPv4 only | IPv4-capable clients and dependencies | Remaining IPv4 space and future scale |
| Dual-stack | IPv4 and IPv6 nodes or Pods, mixed clients | GKE mode, Dataplane V2, VPC mode, OS and service support |
| Single-stack IPv6 | IPv6-only node and Pod design | Current availability and dependency reachability |
| Shared Pod range | Pools use one secondary range | Total nodes, Pod limit, autoscaling and address headroom |
| Pool-specific Pod range | Separate range ownership per pool | Range created or selected at pool creation; routing and firewall visibility |
| IPv6 LoadBalancer Service | IPv6 client frontend | Service family, subnet access type, tier and feature stage |

## How it works in practice

The company first classifies clients and dependencies. Its public partner can use IPv6, but older clients and a third-party license service remain IPv4-only. The team selects dual-stack for the cluster rather than assuming every dependency has IPv6 support. It confirms the supported GKE version, Dataplane V2, custom VPC mode, Linux node requirement for IPv6 workloads, and memory impact. It keeps IPv4 enabled for legacy paths and validates DNS A and AAAA behavior from representative clients.

The platform group models steady-state and peak node counts for system, interactive, and batch pools. It selects a maximum Pods per node value from workload density and accounts for cluster services and autoscaler headroom. It verifies the primary node range and Pod secondary range against IPAM. Because the cluster's original Pod range cannot be resized in place, it reserves room for expected growth and documents the discontiguous multi-Pod CIDR option if later capacity must be added. It assigns a separate Pod range to the batch pool only when the operational benefits outweigh the extra allocation and firewall maintenance.

The IPv6 partner API is exposed through an IPv6 `LoadBalancer` Service. The team specifies the intended family instead of expecting cluster dual-stack settings to infer the Service contract. It chooses the correct external IPv6 subnet access type and confirms Premium Tier and regional support. A different internal reporting service uses an internal load balancer and an internal IPv6 address range. DNS records point each client group to the intended endpoint. The team tests resolution, routing, firewall rules, and service health from a partner IPv6 network, an internal client, and a legacy IPv4 client.

Before launch, platform engineers drain and upgrade each pool in a test window while watching available addresses and Pod scheduling. They verify that autoscaling reaches the designed node count without Pod CIDR exhaustion. They inspect load balancer forwarding rules and backend health rather than treating a successful cluster deployment as proof of external reachability. The design record lists which subnets supply node, Pod, and frontend addresses, the family of each service, pool growth limits, and the owners responsible for IPv6 operations.

:::warning Common pitfalls
- **Equating dual-stack cluster networking with dual-stack Services.** Configure each Service address family deliberately.
- **Assuming IPv6 replaces IPv4 for every dependency.** Validate DNS, egress, telemetry, APIs, and client support end to end.
- **Sizing only for launch-day nodes.** Include maximum Pods per node, autoscaling, pool growth, and upgrade headroom.
- **Treating a node pool as an isolation boundary.** Use explicit network policy and identity controls for isolation.
- **Reusing any IPv6 subnet for a load balancer.** Match the subnet's IPv6 access type to an internal or external frontend.
- **Changing an address choice after creation without checking immutability.** Verify which cluster and node-pool allocation settings are creation-time decisions.
:::

:::predict A dual-stack rollout gives Pods IPv6 addresses, but the legacy client still cannot reach the service. Does dual-stack Pod allocation establish that the service is reachable from that client?
No. Check the Service address-family configuration, load balancer family and subnet access type, client routes, DNS answers, and backend health. Dual-stack on nodes and Pods does not automatically make every Service dual-stack or translate between client families.
:::

:::exam-lens Exam focus
- Select IPv4, dual-stack, or IPv6-only networking according to supported GKE modes and client requirements.
- Calculate node and Pod address demand from pool scale, Pod density, and autoscaling limits.
- Choose shared or node-pool-specific Pod ranges and understand creation-time constraints.
- Match Service IP families and load balancer subnet access types to intended clients.
:::

## Summary

- Node, Pod, Service, control-plane, and load-balancer addresses serve different purposes and need separate plans.
- Dual-stack capabilities and limits depend on cluster mode, Dataplane V2, workload OS, and Service configuration.
- Pod range consumption depends on both node scale and maximum Pods per node; preserve expansion options.
- Load balancer family, address scope, subnet type, and client route must agree for traffic to reach a healthy backend.
