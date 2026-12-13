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

## Scenario

A retailer operates 140 stores, a remote workforce and workloads in several Azure regions. Each store has a managed SD-WAN appliance, and the security team wants centralized inspection for selected traffic. The current design uses individually configured VPN gateways and many manually maintained routes. The platform team is evaluating Virtual WAN and must decide which SKU, hub layout and gateway scale fit the service requirements.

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

## Common pitfalls

- Choosing Basic because it supports one initial site, then discovering required Standard capabilities later. Map all near-term services before deployment.
- Treating Virtual WAN as an automatic routing policy. Configure and verify associations, propagation and route intent.
- Reusing a VNet or on-premises range for a hub. Reserve a unique hub prefix in IPAM.
- Sizing gateways from site count alone. Include throughput, tunnels, concurrency and failover demand.
- Assuming every Virtual WAN feature exists in every region or SKU. Verify the current support matrix.
- Building one large hub without testing its regional failure impact. Define recovery paths and exercise them.

## Exam focus

- Select Basic or Standard from the connectivity and routing requirements.
- Match branch, remote-user, private circuit and VNet needs to hub services.
- Choose regional hubs and gateway types for the topology.
- Evaluate gateway scale using service-specific capacity requirements.
- Identify address planning, route design and regional resilience concerns.

## Summary

- Virtual WAN centralizes connectivity around a global resource and regional hubs.
- Standard supports broader production transit and routing capabilities than Basic.
- Hubs host gateway services and connect branch and Azure networks.
- Gateway scale depends on the gateway type and the actual traffic profile.
- Addressing, routes, inspection and failover remain explicit design tasks.
- Pilot connectivity and validate return paths before expanding deployment.
