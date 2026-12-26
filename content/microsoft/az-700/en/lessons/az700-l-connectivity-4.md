---
id: az700-l-connectivity-4
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-connectivity-4
lang: en
title: Virtual WAN architecture, SKUs and hub services
summary: Choose a Virtual WAN architecture and deploy hub gateways at scale that fits
  branch and cloud connectivity needs.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/credentials/certifications/resources/study-guides/az-700
  title: AZ-700 study guide
  checked: '2026-12-12'
  expect:
  - Design and implement an Azure Virtual WAN architecture
- url: https://learn.microsoft.com/en-us/azure/virtual-wan/virtual-wan-about
  title: What is Azure Virtual WAN?
  checked: '2026-12-12'
  expect:
  - Azure Virtual WAN is a networking service that brings many networking
  - Connectivity automation from Virtual WAN Partner devices
- url: https://learn.microsoft.com/en-us/azure/virtual-wan/virtual-wan-site-to-site-portal
  title: Create a site-to-site connection using Virtual WAN
  checked: '2026-12-12'
  expect:
  - use Virtual WAN to connect to your resources
  - Create a virtual WAN Configure virtual hub Basic settings
- url: https://learn.microsoft.com/en-us/cli/azure/network/vhub?view=azure-cli-latest
  title: Azure CLI virtual hub reference
  checked: '2026-12-12'
  expect:
  - az network vhub list List virtual hubs. Extension GA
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
A retailer operates 140 stores, a remote workforce and workloads in several Azure regions. Each store has a managed SD-WAN appliance, and the security team wants centralized inspection for selected traffic. The current design uses individually configured VPN gateways and many manually maintained routes. The platform team is evaluating Virtual WAN and must decide which SKU, hub layout and gateway scale fit the service requirements.
:::

## What you need to know

### Virtual WAN is an orchestration and transit architecture

Azure Virtual WAN brings branch connectivity, remote-user VPN, ExpressRoute, VNet transit, routing and security services into a hub-based architecture. A Virtual WAN resource is the global control-plane container. A virtual hub is a regional Microsoft-managed network construct that hosts gateways and a hub router. Virtual networks and branch sites connect to hubs as spokes.

Virtual WAN is useful when an organization needs centrally managed connectivity across many branches, users and Azure networks. It automates parts of the connectivity model, but it does not eliminate route design, address planning, provider dependencies or operational testing. A hub is not the same thing as a customer-managed VNet. The hub address space must be planned so it does not conflict with connected networks.

### Basic and Standard serve different architectures

Basic is intended for a limited site-to-site VPN architecture. Standard supports the broader Virtual WAN capabilities used for production transit designs, including multiple gateway types, VNet connectivity and advanced hub routing. Confirm the current feature matrix before selecting a SKU because the availability of individual services can change.

Virtual WAN type is a lifecycle decision. A design that needs transitive VNet connectivity, ExpressRoute integration, remote-user access or advanced hub routing generally calls for Standard. Do not assume that a Basic WAN can later provide every Standard feature without a migration. Decide from the required services and connectivity pattern, not simply from the number of sites.

### Hubs are regional and gateway capacity is explicit

Create hubs in the Azure regions where the organization needs network transit. Deploy the required gateway types into each hub, such as site-to-site VPN, point-to-site VPN or ExpressRoute. A hub can host multiple gateway types. Each gateway has its own scale-unit configuration and capacity behavior. Scale units are not a universal measure shared across gateway types, so use the relevant sizing guidance for the specific service.

Estimate branch count, remote-user concurrency, throughput, route count and expected failover load. A gateway sized only for average utilization can be inadequate during a regional incident. Include the number of VPN tunnels and the capability of connected branch devices. The presence of a gateway in a hub does not make every spoke reachable until associations, propagation and route intent are configured.

### Select architecture types and services deliberately

Virtual WAN topology can be organized around a single hub or multiple regional hubs. A single hub reduces the number of constructs but creates a larger failure and distance domain. Multiple hubs can place transit closer to workloads and branches, but they require clear inter-hub and route policy decisions.

The service set may include VPN connectivity, ExpressRoute, VNet transit, Azure Firewall and third-party network virtual appliances. Choose services according to traffic flows. For example, a store may connect by SD-WAN to a VPN hub, while an Azure application VNet connects to the same hub for transit. If inspection is mandatory, route the relevant traffic through the selected firewall or NVA path and verify return routing.

| Need | Virtual WAN design element | Design question |
| --- | --- | --- |
| Branch-to-Azure connectivity | Site-to-site VPN gateway or partner automation | How many sites and tunnels must be supported? |
| Remote employee access | Point-to-site gateway | What authentication and client scale are required? |
| Private circuit access | ExpressRoute gateway | Which circuits, regions and routes are needed? |
| VNet transit | Standard hub and VNet connections | Which spokes can communicate, and through what path? |
| Central inspection | Azure Firewall or supported NVA integration | Which route prefixes must traverse inspection? |
| Regional recovery | Multiple hubs and tested alternate paths | What happens when a hub or region is unavailable? |

## How it works in practice

The retailer starts with two Standard Virtual WAN hubs near its main Azure regions. The network team inventories store locations, branch device types, user concurrency, application prefixes and regional dependencies. It identifies which stores use partner automation and which require manually configured site-to-site tunnels.

The platform team creates the Virtual WAN resource and regional hubs with non-overlapping address spaces. It deploys the needed VPN and ExpressRoute gateways, selecting scale units from current capacity guidance and measured peaks. Each VNet is connected to its intended hub. The team then defines route associations and propagation so store, VNet and remote-user routes are visible only where required.

An operational worksheet can capture the design:

```text
WAN SKU: Standard
Hub region: North Europe, hub prefix: 10.250.0.0/23
Branch connectivity: partner SD-WAN to site-to-site VPN gateway
Azure connectivity: spoke VNets connected to regional hub
Inspection: selected internet and east-west prefixes through NVA
Validation: branch route, VNet effective route, return path, failover
```

Those addresses and service choices are examples, not deployment commands. Before creating resources, the team verifies region availability, hub prefix capacity, gateway scale options, permissions, quotas and provider readiness. It builds one pilot branch and one test spoke, validates both directions of traffic, then expands in controlled groups. Monitoring should include tunnel state, route changes, gateway metrics and application-level reachability.

### Review hub inventory with Azure CLI

The Virtual WAN command group is supplied by the virtual-wan CLI extension. List hubs in the selected resource group before comparing them with the regional design:

```bash
az network vhub list --resource-group rg-network --output table
```

This inventory command is read-only. Check each hub's region and address prefix against the capacity worksheet and IPAM record.

### Worked case: turn store requirements into hub tests

The retailer's count of 140 stores is not, by itself, a capacity answer. Gather the number of concurrent connections, expected bandwidth, traffic direction, regional workload placement, and which flows must pass centralized inspection. Separate requirements for store-to-Azure transit from remote-user access, since those may use different gateway services and policies. Define which hub route tables receive store prefixes and which workload prefixes they can learn; keep an explicit boundary for traffic that must not transit to another segment. Map each regional workload to its intended hub and identify how routes behave if one region or provider path is unavailable. The platform team should produce a pilot with representative stores and a controlled workload, inspect effective routes, and record throughput and failover observations before expanding the design. Validate the inspection path with approved test traffic and confirm that unselected traffic follows the documented route. Gateway scale and SKU should follow these measurements and service features, not a guessed one-to-one mapping from store count. This gives procurement a defensible decision and gives operations a repeatable migration checklist.

:::predict The retailer has 140 SD-WAN stores, multi-region workloads, and a requirement to inspect selected traffic centrally; many manually maintained VPN routes are becoming hard to manage. What Virtual WAN design should the team validate?
Evaluate Standard Virtual WAN with regional hubs and appropriate VPN/SD-WAN connectivity, then define route tables and security inspection paths for selected traffic. Size gateway scale against the requirement, and test store-to-workload reach and inspection behavior before migrating manually configured gateways.
:::
```oca-lab
{
  "id": "az700-connectivity-4-vwan-hub-review",
  "type": "branch",
  "title": "Plan Virtual WAN hubs for distributed stores",
  "start": "requirements",
  "nodes": {
    "requirements": {
      "prompt": "The retailer has 140 SD-WAN stores, several Azure regions, and selected traffic that must be inspected centrally. What design step comes first?",
      "choices": [
        {
          "label": "Create one large hub and propagate every route everywhere to minimize administration.",
          "verdict": "avoid",
          "outcome": "Broad propagation may allow traffic between segments that the security requirement intended to isolate.",
          "explain": "Centralization must include explicit routing boundaries. Define route tables and permitted paths instead of assuming universal propagation is safe."
        },
        {
          "label": "Map store and workload prefixes, regional attachment needs, concurrent traffic, and flows that require inspection.",
          "verdict": "best",
          "outcome": "The hub plan is based on connectivity, segmentation, and measurable capacity requirements.",
          "explain": "Store count alone cannot determine hub scale or route policy. Inventory the paths and inspection requirements before selecting SKU and capacity.",
          "next": "pilot"
        }
      ]
    },
    "pilot": {
      "prompt": "The hub layout is drafted. What should be demonstrated before migrating all stores?",
      "choices": [
        {
          "label": "Migrate all stores first and use support tickets to discover incorrect routes or inspection gaps.",
          "verdict": "avoid",
          "outcome": "A routing or inspection mistake can affect the entire estate before the team has validated the design.",
          "explain": "The platform needs a controlled representative test before a large migration. Verify reachability, segmentation, and failover in a pilot."
        },
        {
          "label": "Pilot representative store paths and verify effective routes, selected inspection, throughput, and failover to the intended region.",
          "verdict": "best",
          "outcome": "Operations has observed evidence for the service paths and recovery behavior before broad migration.",
          "explain": "A pilot tests whether configuration matches actual routing and security requirements. Record results against the stated workload and failover goals."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Choosing Basic because it supports one initial site, then discovering required Standard capabilities later. Map all near-term services before deployment.
- Treating Virtual WAN as an automatic routing policy. Configure and verify associations, propagation and route intent.
- Reusing a VNet or on-premises range for a hub. Reserve a unique hub prefix in IPAM.
- Sizing gateways from site count alone. Include throughput, tunnels, concurrency and failover demand.
- Assuming every Virtual WAN feature exists in every region or SKU. Verify the current support matrix.
- Building one large hub without testing its regional failure impact. Define recovery paths and exercise them.
:::

:::exam-lens Exam focus
- Select Basic or Standard from the connectivity and routing requirements.
- Match branch, remote-user, private circuit and VNet needs to hub services.
- Choose regional hubs and gateway types for the topology.
- Evaluate gateway scale using service-specific capacity requirements.
- Identify address planning, route design and regional resilience concerns.
:::

## Summary

- Virtual WAN centralizes connectivity around a global resource and regional hubs.
- Standard supports broader production transit and routing capabilities than Basic.
- Hubs host gateway services and connect branch and Azure networks.
- Gateway scale depends on the gateway type and the actual traffic profile.
- Addressing, routes, inspection and failover remain explicit design tasks.
- Pilot connectivity and validate return paths before expanding deployment.
