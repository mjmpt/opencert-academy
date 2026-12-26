---
id: az700-l-core-1
exam: az-700
exam_version: "Skills measured as of July 27, 2026"
objective_ids: [az700-core-1]
lang: en
title: "Plan Azure network address spaces and subnet layouts"
summary: "Choose nonoverlapping address ranges, size subnets for Azure reservations and service needs, and plan public IP resources around connectivity and resilience."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/azure/virtual-network/virtual-networks-faq
    title: "Virtual Network FAQ (Microsoft Learn)"
    checked: 2026-12-12
    expect: ["A virtual network is a representation of your own network in the"]
  - url: https://learn.microsoft.com/en-us/azure/virtual-network/ip-services/public-ip-addresses
    title: "Public IP addresses (Microsoft Learn)"
    checked: 2026-12-12
    expect: ["Public IP addresses allow Internet resources to communicate inbound to Azure resources"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A regional distribution company is moving its warehouse application into Azure. Its proposed 10.40.0.0/16 range overlaps with a partner network that will connect over VPN, and the draft subnet plan leaves no room for a private endpoint rollout. You are asked to revise the address plan before the landing zone is deployed.
:::

## What you need to know

### Start with address ownership and connectivity

An Azure virtual network (VNet) is a private address boundary for resources such as virtual machines. Its address space consists of one or more CIDR prefixes. Subnets divide that space into smaller prefixes and provide the placement boundary for workloads and certain Azure networking services. A VNet does not make overlapping networks routable. If a VNet must communicate with another VNet, a site network, or a partner, the prefixes must be planned so route selection is unambiguous.

Inventory every network that may connect now or later: hub and spoke VNets, on-premises ranges, branch networks, partner ranges, peered environments, and address pools used by containers or appliances. Record both current allocations and reserved future ranges. An overlap can make peering or VPN routing fail even when each side is otherwise configured correctly. Network address translation can sometimes address an unavoidable overlap, but it adds operational complexity. It should not be the default substitute for a clean allocation plan.

Use a private range large enough for expected growth, but do not allocate a huge prefix without understanding the impact on route tables and governance. Azure supports adding address ranges to an existing VNet, subject to service constraints, but resizing a subnet is not a casual in-place operation when resources occupy it. Design the first allocation with later service placement in mind.

### Calculate usable addresses, not just prefix size

A CIDR prefix describes the total address block. For IPv4, a /24 contains 256 addresses and a /27 contains 32. Azure reserves five addresses in every subnet. The first four and the last address are unavailable for resource assignment. A /27 therefore has 27 assignable addresses, not 32. This matters for small subnets used by appliances, jump hosts, or integration services.

Plan for the number of network interfaces or service instances, not only the number of virtual machines visible on day one. A virtual machine may have multiple NICs and private IP configurations. Platform services can consume addresses as they scale or upgrade. Some delegated subnets and managed network services have minimum prefix requirements. Confirm the current service-specific requirements before locking a subnet boundary.

A common design separates subnets by function and policy: application workloads, data services, management, firewall or network virtual appliance, and private endpoints. This creates clear places to apply network security groups and route tables. Avoid creating a subnet for every individual virtual machine. Excessively narrow segmentation makes address management and policy review harder without automatically improving security.

### Keep subnets inside the VNet and nonoverlapping

Every subnet prefix must fit within an address range assigned to its VNet. Subnets in the same VNet cannot overlap each other. When a VNet is peered, the address spaces of both VNets must not overlap. A VNet can have multiple address prefixes, which can support growth or migration, but the prefixes still need to be unique relative to connected networks.

A hub and spoke layout usually reserves a larger range for a hub and allocates distinct ranges to spokes. For example, a hub might use 10.60.0.0/20, while workload spokes use separate /20 ranges such as 10.60.16.0/20 and 10.60.32.0/20. Within each VNet, carve subnets on boundaries that leave space for service growth. Do not copy this example as a universal standard. The actual ranges must be checked against the organization's IPAM source of truth.

### Select public IP resources deliberately

A public IP resource provides an internet-routable address that can be associated with supported Azure resources. It is separate from the private address assigned within a VNet. Use a public address only when the design requires an internet-facing endpoint or a specific outbound pattern. Public exposure should be paired with the right service, filtering and monitoring controls.

Public IP addresses have a SKU, IP version, assignment method and routing preference. Standard SKU is the current default choice for most new designs. Basic SKU public IPs were retired on September 30, 2025, so a new deployment plan should not rely on Basic. Static assignment keeps the address stable for a resource's lifetime. Dynamic assignment can change when a resource is stopped or deleted and recreated, depending on the resource and configuration. If a partner firewall allowlists an address, stable allocation is important.

Zone-redundant or zone-specific deployment choices affect resilience in supported regions. A zone-redundant public IP can be served across availability zones; a zonal address is associated with a particular zone. Verify regional availability and the associated service's zone support before choosing. A resilient public address by itself does not make the application resilient. The frontend, backend, health probes and failover design must also tolerate a zone or instance failure.

### Compare allocation decisions

| Design choice | Use it when | Check before approval |
| --- | --- | --- |
| Larger VNet prefix | Multiple subnets and future workloads need room | Connected network overlap and route scale |
| Smaller subnet | A narrowly scoped service has a known, stable address need | Five Azure-reserved IPv4 addresses and service minimums |
| Static public IP | DNS records, partner allowlists, or stable ingress depend on the address | SKU compatibility, region and zone support |
| Dynamic public IP | The consumer does not require an address that stays fixed | Whether stop, redeploy, or reassignment changes the address |
| Additional VNet prefix | Existing allocation needs planned expansion | Peering and VPN overlap, subnet placement constraints |

## How it works in practice

The network team has 10.80.0.0/16 available for a new production region. The datacenter uses 10.0.0.0/8, so that candidate overlaps and must be rejected. IPAM confirms that 172.22.0.0/16 is unused across current and planned connections. The team allocates 172.22.0.0/20 to the hub and 172.22.16.0/20 to the first application spoke. The spoke needs an application subnet, a private endpoint subnet, and room for a future integration subnet.

A /24 gives 256 total IPv4 addresses and 251 Azure-assignable addresses. It is generous for the first application tier, but may be unnecessarily broad if the subnet is intended only for a small fixed appliance pool. A /27 gives 32 total and 27 assignable addresses. The team checks planned scale-out and service requirements before selecting a prefix; it does not treat the number of virtual machines in the initial deployment as the full capacity estimate.

The following Azure CLI creates the VNet and two initial subnets. It uses explicit prefixes so reviewers can compare the deployed plan with the IPAM record. The example is illustrative and assumes the resource group exists and the region supports the planned services.

```bash
az network vnet create \
  --resource-group rg-network-prod \
  --name vnet-prod-east \
  --location eastus \
  --address-prefixes 172.22.16.0/20 \
  --subnet-name snet-app \
  --subnet-prefixes 172.22.16.0/24

az network vnet subnet create \
  --resource-group rg-network-prod \
  --vnet-name vnet-prod-east \
  --name snet-private-endpoints \
  --address-prefixes 172.22.17.0/24
```

Before deployment, the reviewer verifies the ranges against IPAM and checks that no existing subnet uses either prefix. The private endpoint subnet is intentionally separate because its network policy requirements may differ from the application subnet. The team records a reserved 172.22.18.0/24 block for future integration instead of creating an empty subnet with no owner or purpose.

If an internet-facing application needs a stable frontend, the team creates a Standard static public IP and associates it with the chosen ingress service. A stable address simplifies DNS and partner allowlists, but the public IP resource must be supported by that service and region. The deployment review also checks whether a zone-redundant frontend is available and whether the backend has independent health-based failover.

:::predict The proposed VNet range `10.40.0.0/16` overlaps a partner range that must connect over VPN, while IPAM confirms `172.22.0.0/16` is unused. Which address decision should the reviewer require before deployment?

Reject the overlapping range and use the approved nonoverlapping `172.22.0.0/16` plan. Allocate distinct hub and spoke prefixes, preserve a separate subnet for Private Endpoints, and record a reserved block for later integration. Recheck all current and planned partner, branch, container, and VNet ranges in IPAM before approval.
:::

```oca-lab
{
  "id": "az700-core1-address-plan-v1",
  "type": "branch",
  "title": "Resolve the address-plan conflict",
  "start": "overlap",
  "nodes": {
    "overlap": {
      "prompt": "The draft `10.40.0.0/16` overlaps a partner range needed for VPN connectivity. What should the reviewer do?",
      "choices": [
        {
          "label": "Keep `10.40.0.0/16` because the partner uses a different resource group.",
          "verdict": "avoid",
          "outcome": "The address collision remains and can make route selection ambiguous.",
          "explain": "Resource group boundaries do not change address routing or remove overlap."
        },
        {
          "label": "Reject the overlap and approve a nonoverlapping range only after IPAM confirms it across planned connections.",
          "verdict": "best",
          "outcome": "The VNet plan can connect without ambiguous partner routes.",
          "explain": "The overlapping candidate conflicts with an identified VPN peer; IPAM and the complete connection inventory establish whether an alternative is available.",
          "next": "capacity"
        }
      ]
    },
    "capacity": {
      "prompt": "IPAM confirms `172.22.0.0/16` is unused. What should the final plan record?",
      "choices": [
        {
          "label": "Assign the whole range to one application subnet and revisit service boundaries after deployment.",
          "verdict": "avoid",
          "outcome": "Dedicated service needs and future growth would be left without a reviewed boundary.",
          "explain": "Subnet size and purpose should be planned before deployment, including private endpoint policy requirements and expected scale."
        },
        {
          "label": "Allocate reviewed hub and spoke prefixes, reserve a separate Private Endpoint subnet, and document future integration space.",
          "verdict": "best",
          "outcome": "The approved plan leaves explicit room for current and planned network services.",
          "explain": "The lesson example uses distinct `/20` hub and spoke ranges and reserves a `/24` for integration rather than creating an ownerless subnet."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Counting every address in a subnet as assignable. Subtract the five IPv4 addresses Azure reserves from each subnet's total.
- Planning only the Azure side of a VPN. Inventory partner, branch, container, and future VNet ranges before selecting prefixes.
- Making subnet prefixes overlap because they sit in different resource groups. Resource group boundaries do not change IP routing.
- Using a public IP where a private endpoint or managed ingress better fits the requirement. Public reachability expands the attack surface and can complicate controls.
- Choosing a dynamic address for an endpoint in a partner allowlist. Use a stable allocation when the consumer depends on the address remaining fixed.
- Assuming a zone-redundant public IP alone provides application availability. Confirm the frontend and backend failover design too.
:::

:::exam-lens Exam focus
- Calculate the assignable IPv4 capacity after Azure's five reserved addresses.
- Identify address overlap across VNets and connected networks as a design blocker.
- Choose address prefixes that leave room for subnets and planned service growth.
- Distinguish VNet address spaces from the smaller prefixes assigned to subnets.
- Select static or dynamic and zonal or zone-redundant public IP behavior based on the stated dependency and resilience need.
:::

## Summary

- Inventory every connected and planned network before assigning VNet prefixes.
- Keep VNet address spaces and their subnets nonoverlapping.
- Azure reserves five IPv4 addresses in each subnet.
- Size subnets using expected service scale and documented minimums.
- Use public IP resources only for a defined ingress or egress requirement.
- Match public IP SKU, allocation method and zone choice to the service and its consumers.
