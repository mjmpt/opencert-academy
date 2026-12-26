---
id: gcpnet-l-003
exam: google-cloud-network-engineer
exam_version: Course based on Professional Cloud Network Engineer exam guide v2.6
objective_ids:
- gcp-nw-1.2
lang: en
title: Build an address plan that can grow safely
summary: Reserve nonoverlapping regional ranges and evaluate subnet growth before deployment.
origin: ai-draft
sources:
- url: https://cloud.google.com/vpc/docs/subnets
  title: VPC subnet ranges
  checked: '2026-12-13'
  expect:
  - subnet ranges
  - secondary IPv4 ranges
- url: https://cloud.google.com/vpc/docs/using-vpc
  title: Using VPC networks
  checked: '2026-12-13'
  expect:
  - secondary IPv4 ranges
  - subnet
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
A logistics company is onboarding a warehouse application and a new GKE cluster in two Google Cloud regions. Its first proposed subnet overlaps a block used by an acquired company's data center, and the cluster team has not included pod growth in its estimate. The network architect must assign ranges that work today and remain usable as routes and workloads expand.
:::

## What you need to know

### Address planning starts beyond the VPC
A subnet range must fit the workload, but its uniqueness must be considered across every network that may exchange routes. Inventory on-premises networks, other cloud providers, partner connections, existing VPCs, reserved corporate ranges, and planned acquisitions. A block that appears unused in one project can still collide with a remote network. When routes overlap, the result can be ambiguous reachability or an inability to connect the intended hosts.

Keep a central source of truth for allocations. Record the CIDR, environment, region, owner, purpose, lifecycle, and known consumers. Add future reservations and mark them as unavailable to casual reuse. An allocation review should compare proposed ranges to the full inventory, not merely to subnets in the target VPC. Route filters can control what is advertised, but they do not erase the underlying addressing ambiguity.

Google Cloud VPC subnets use ranges that are assigned to a region. A subnet has a primary range, and some products can use secondary ranges for additional address needs. The design must understand which range is consumed by which resource type. For example, VPC-native GKE clusters use alias IP ranges for pods and services, with configuration options that need to be planned alongside the node subnet. A subnet size that accommodates current nodes may still fail the project if pod or service addresses have not been allocated appropriately.

### Estimate capacity using demand and reserve
Count address consumers rather than machines alone. Include current instances, expected autoscaling, managed service allocations, migration overlap, maintenance capacity, and operational reserve. Some addresses in a subnet are reserved by Google Cloud, so the usable total is not simply every address in the CIDR. Consult the current subnet documentation when calculating exact usable capacity. Document assumptions such as peak node count, maximum pods per node, growth horizon, and number of regions.

The purpose of a reserve is to avoid emergency renumbering. A team may allocate a larger contiguous parent block to a region, then assign subnet slices to separate tiers. Whether that parent block is represented as one subnet or several depends on policy and workload placement. Avoid making one enormous subnet the default answer. Larger shared ranges can make ownership and policy harder to reason about. Conversely, excessive fragmentation can leave no practical room for new tiers or expansion.

When a subnet range must grow, confirm supported expansion behavior and the effect on connected networks. Expansion is preferable to renumbering only when the adjacent or replacement space is available and the change does not create conflicts. Check routes, peering, VPN advertisements, firewall rules, IP-based access controls, and monitoring assumptions. Update the inventory and downstream systems as part of the change, not after traffic breaks.

### VPC scope and interconnection choices
A VPC is global, while subnet ranges are regional. This allows a design to place separate regional ranges in a common network while retaining region-specific allocation. If networks must connect, compare the attachment models. VPC Network Peering provides private connectivity between VPC networks but has route exchange constraints and is not a general transitive router. Cloud VPN or Interconnect can connect to external networks, with route exchange and redundancy planned separately. Network Connectivity Center can provide a hub and spoke model for supported resources, but its topology and route propagation behavior must be validated for the use case.

Do not treat connectivity as a cure for overlapping ranges. A route may be present while a destination is still unreachable because the same address exists locally or in another attached network. Establish the address plan before selecting the interconnection. If overlap is unavoidable during a migration, evaluate documented translation or isolation patterns and their limits. Do not promise native end-to-end routing through a collision.

### Allocation by environment and ownership
An address plan should make ownership visible. Common approaches reserve parent blocks by region, environment, or business unit, then allocate subnet ranges from those blocks. The hierarchy must match governance: if a central team approves all production networking, its inventory should show a clear production allocation process. If service teams receive delegated slices, the delegation boundaries should be explicit and enforced through change control.

Avoid encoding every organizational detail into the CIDR itself. Names, labels, and inventory fields can carry owner and environment data more flexibly. Address space is scarce operational capacity, so use a simple allocation structure that engineers can audit. Reconcile actual configured subnets against the source of truth regularly. This catches abandoned allocations and undocumented manual changes before they complicate a merger or disaster recovery event.

## How it works in practice

The architect first gathers the warehouse's expected node counts, pod needs, VM interfaces, service reservations, region choices, and connected network ranges. The acquired data center uses `10.120.0.0/16`, so the proposed Google Cloud `10.120.16.0/20` is rejected. The team searches its approved inventory and reserves a documented, unused parent range for the cloud environment. The following diagram uses placeholders to show the allocation process, not to assert that a particular CIDR is globally available:

```text
Enterprise inventory review
  existing: acquired data center 10.120.0.0/16
  proposed: rejected because it overlaps
  candidate: approved cloud reservation after global collision check

Candidate parent allocation
  region A: application subnet plus planned GKE secondary ranges
  region B: recovery subnet plus planned GKE secondary ranges
  reserve: unassigned blocks recorded for later growth
```

The implementation review then proceeds in order:

1. Confirm every connected network's route inventory and reserved corporate ranges.
2. Calculate workload capacity, including GKE node, pod, and service address needs from the selected cluster design.
3. Assign a primary range and any supported secondary ranges for each regional subnet.
4. Check whether each connection model will exchange the required prefixes and whether any restrictions affect the topology.
5. Review firewall rules and IP-based dependencies that refer to the current ranges.
6. Enter allocations and owners in the authoritative inventory before provisioning.
7. Validate actual route tables and workload allocation after deployment.

If a later expansion is requested, reviewers compare the requested block with the existing allocation and all remote prefixes. They inspect service-specific requirements and update allowlists, monitoring, and documentation. A successful subnet update does not guarantee every connected network knows the new prefix. Confirm route advertisement and return traffic separately, then test from each required source.

## Comparison

| Addressing approach | Benefit | Cost or risk |
|---|---|---|
| Larger planned regional allocation | Leaves room for subnet growth | Requires early reservation and governance |
| Many small subnet slices | Clearer workload separation | Can fragment space and complicate expansion |
| Shared range across broad teams | Simple initial allocation | Ownership and policy boundaries become harder |
| Dedicated GKE secondary ranges | Separates pod or service address planning | Must include cluster scale assumptions |

:::warning Common pitfalls
- **Checking only the target VPC.** Compare with every connected and reserved network.
- **Sizing only for current VMs.** Include autoscaling, GKE ranges, managed services, and migration overlap.
- **Assuming a route filter resolves overlap.** It may hide routes but does not make colliding addresses unique.
- **Expanding without reviewing consumers.** Update peer, VPN, firewall, allowlist, and monitoring dependencies.
- **Leaving allocations in personal notes.** Maintain an authoritative inventory with owner and purpose.
:::

:::predict The warehouse subnet proposal uses 10.44.8.0/21, which overlaps an acquired data center range, and the GKE estimate omits Pod addresses. Is hiding the overlapping route a safe approval condition?
No. A route filter cannot make colliding addresses unique. Reallocate a nonoverlapping block after inventorying connected prefixes, then size distinct node, Pod, and Service allocations for current and planned cluster scale. Validate advertised routes and return paths after deployment.
:::

:::exam-lens Exam focus
- Detect overlapping ranges before choosing an interconnection pattern.
- Distinguish regional subnet ranges from global VPC scope.
- Include pod and service needs in VPC-native GKE address planning.
- Evaluate growth and connected-route impacts before subnet expansion.
:::

## Summary

- Address uniqueness must span all networks that need to exchange traffic.
- Regional subnet plans should include current demand and documented growth reserve.
- GKE address consumption includes more than node interfaces.
- Connectivity mechanisms have route behavior constraints and do not resolve address collisions.
- Record and reconcile allocations in a shared source of truth.
