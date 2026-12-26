---
id: az700-l-connectivity-3
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-connectivity-3
lang: en
title: ExpressRoute circuit models, sizing and resiliency
summary: Match a private connectivity requirement to an ExpressRoute model, circuit
  tier and resilient design.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/credentials/certifications/resources/study-guides/az-700
  title: AZ-700 study guide
  checked: '2026-12-12'
  expect:
  - Design and implement ExpressRoute to meet requirements
- url: https://learn.microsoft.com/en-us/azure/expressroute/expressroute-introduction
  title: Azure ExpressRoute overview
  checked: '2026-12-12'
  expect:
  - extend your on-premises networks into the Microsoft cloud
  - Each ExpressRoute circuit consists of two connections
  - Microsoft recommends that you establish connection to two ExpressRoute circuits
- url: https://learn.microsoft.com/en-us/azure/expressroute/expressroute-circuit-peerings
  title: ExpressRoute circuits and routing domains
  checked: '2026-12-12'
  expect:
  - ExpressRoute circuits connect your on-premises infrastructure to Microsoft
  - Each circuit has a fixed bandwidth
  - New ExpressRoute circuits can include two independent peerings
- url: https://learn.microsoft.com/en-us/cli/azure/network/express-route?view=azure-cli-latest
  title: Azure CLI ExpressRoute reference
  checked: '2026-12-12'
  expect:
  - List all ExpressRoute circuits for the current subscription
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
A regional hospital is moving its patient scheduling systems to Azure. The network team needs predictable private connectivity from two data centers, access to Azure in another geopolitical region for recovery, and a design that can survive a provider or peering-location outage. The procurement team has received quotes for ExpressRoute Local, Standard, Premium, and ExpressRoute Direct, but those names describe different decisions.
:::

## What you need to know

### Connectivity models describe the provider handoff

An ExpressRoute circuit is a logical Layer 3 connection between a customer network and Microsoft through a connectivity provider or a supported direct model. The circuit is not a physical cable that Azure installs in your data center. You select a connectivity model based on where the customer edge meets the Microsoft network and which party supplies the cross-connect.

Common provider arrangements include an any-to-any IP VPN, point-to-point Ethernet, and a virtual cross-connection through an exchange at a colocation facility. In each case, the provider has to support the requested ExpressRoute location and circuit bandwidth. The provider provisions its side, while Azure exposes the circuit resource and its service key. A service key identifies the circuit for provisioning. It is not a password and should not be treated as a security credential.

ExpressRoute Direct is a different handoff model. The customer connects to Microsoft at a supported peering location using dedicated ports. Direct can support larger aggregate capacity and gives the customer more control over circuit creation on the port. It also shifts more operational responsibility to the customer, including physical connectivity, port utilization and redundancy planning. A Direct port is not a substitute for checking regional availability or the exact bandwidth options in the current documentation.

### Separate circuit tier from circuit bandwidth

The circuit bandwidth is the configured capacity shared by the enabled peerings on that circuit. It does not mean each peering independently receives that full capacity. Application throughput can be lower because of protocol overhead, gateway capacity, on-premises limits, provider shaping or a busy shared circuit.

The SKU tier controls geographic reach and related capabilities. Local is intended for connectivity to an Azure region associated with the nearby ExpressRoute location. Standard provides connectivity within the geopolitical region associated with the peering location. Premium extends the reach across geopolitical boundaries and supports a larger route limit. These choices do not create an additional physical circuit. If a design needs cross-region reach, select the appropriate tier and verify the destination region and service support before implementation.

ExpressRoute Direct is not simply a higher tier. Direct describes the physical connection model. Local, Standard and Premium describe circuit reach. Do not select Direct merely because a workload needs cross-geography connectivity, and do not assume Premium provides physical diversity.

### Distinguish built-in redundancy from site resilience

An ExpressRoute circuit has redundant connections to Microsoft edge routers at its peering location. That protects against a single Microsoft edge-device failure. It does not protect against a provider outage, loss of the customer router, a building problem, or loss of the peering location. A single circuit is therefore not equivalent to an end-to-end disaster recovery design.

For workloads with a high availability requirement, evaluate a second circuit at a different ExpressRoute location, a different provider path, diverse customer-edge equipment and independent power or building paths. Microsoft recommends two circuits in two peering locations for maximum resiliency. A separate VPN path can also provide a backup route, but its capacity and routing behavior must be included in the recovery plan. A redundant circuit that shares the same conduit or provider aggregation point may not provide the intended physical independence.

### Global Reach, FastPath and Direct solve different problems

Global Reach connects customer premises through ExpressRoute circuits so that traffic can pass between on-premises sites over the Microsoft network. It does not mean that every Azure virtual network is automatically connected, and it does not itself increase circuit bandwidth.

FastPath is an option for certain ExpressRoute gateway connections. It lets eligible traffic reach virtual network resources without traversing the virtual network gateway data path. Check supported gateway SKUs, circuit configuration and feature limits before relying on it. It does not remove the need for a gateway connection or make every route eligible.

ExpressRoute Direct gives a customer dedicated ports into Microsoft. It is not the feature that joins two on-premises networks; that use case maps to Global Reach. Premium is the tier to examine for cross-geography reach, while redundant circuits in separate locations address location resilience.

| Requirement | Design choice to evaluate | What it does not guarantee |
| --- | --- | --- |
| Nearby Azure region and local data transfer model | Local circuit tier at a supported location | Resilience to location failure |
| Reach across regions in one geopolitical area | Standard tier | Reach across geopolitical boundaries |
| Reach across geopolitical boundaries | Premium tier and route-limit needs | Additional physical path diversity |
| Join two customer sites over Microsoft | Global Reach on eligible circuits | Azure VNet connectivity by itself |
| Bypass eligible gateway data path | FastPath support and prerequisites | Universal gateway-free connectivity |
| Dedicated high-capacity port handoff | ExpressRoute Direct | Automatic disaster recovery |
| Survive peering-location loss | Independent circuits in distinct locations | Independence if provider paths converge |

### Plan around routing and service reach

ExpressRoute uses Border Gateway Protocol to exchange routes dynamically. The private peering path is used for Azure virtual network address spaces. Microsoft peering is for supported Microsoft public services and requires its own routing and address planning. Choose only the peerings that match the requirement. Enabling Microsoft peering does not make a private VNet route available through that peering.

The provider, circuit tier and peering location constrain where traffic can go. The architecture should list the source prefixes, destination prefixes, route advertisements and expected failover paths. Confirm that address spaces do not overlap with connected networks. BGP cannot make ambiguous overlapping prefixes safe. For a recovery design, document what route is withdrawn when a circuit fails and what alternate path is expected to take over.

## How it works in practice

The hospital has a primary data center near a supported ExpressRoute location and a recovery data center in a different metropolitan area. Azure workloads run in two regions. The review starts with requirements, not a SKU guess.

1. List the Azure regions and Microsoft services that each site must reach. Mark whether traffic must cross a geopolitical boundary.
2. Ask providers which peering locations and physical routes they can deliver from each site. Request evidence of path diversity, not only two BGP sessions.
3. Estimate peak traffic in both directions. Include replication bursts, backups, failover load and growth. Compare that estimate with the circuit capacity and gateway throughput.
4. Select Local, Standard or Premium based on the geographic reach requirement. Evaluate Direct only if the handoff and operational model require dedicated ports.
5. Place two circuits at separate peering locations for the high-criticality path. Use distinct provider and customer-edge paths where feasible.
6. Define private peering, BGP advertisements, authentication and route filters with both network teams. Confirm that each side advertises only intended prefixes.
7. Test a circuit withdrawal in a planned change window. Record convergence, application impact and the route that carries traffic after failover.

A concise design record might look like this:

```text
Primary: ER circuit at location A, Premium, private peering
Recovery: ER circuit at location B, Premium, private peering
Provider paths: physically diverse, verified by provider
Azure regions: West Europe and East US
On-premises prefixes: 10.40.0.0/16, 10.52.0.0/16
Failover test: withdraw primary customer BGP session, observe recovery route
```

The prefix list is illustrative. Replace it with non-overlapping prefixes approved by the enterprise IP plan. The design is incomplete until owners agree on route advertisement, circuit capacity, gateway choice, provider responsibilities and failover acceptance criteria.

### Inspect circuit inventory with Azure CLI

Use the read-only CLI list operation to compare the planned circuits with the subscription inventory. The command does not create or change resources.

```bash
az network express-route list --resource-group rg-network --output table
```

Replace the resource group with the approved environment. Compare circuit names, locations, tiers and provider states with the design record. This check is one input to the review, not proof that provider paths are physically diverse.

:::predict The hospital needs private connectivity from two datacenters, access to Azure in another geopolitical region, and resilience to a provider or peering-location outage; which ExpressRoute decisions must be separated?
Select circuit tier and bandwidth for service reach and capacity, evaluate ExpressRoute Direct only if its dedicated-port model fits, and design separate circuit/site resilience for the stated failures. Confirm cross-region reach requirements and test routing; a single circuit's redundancy does not protect every provider site.
:::

:::warning Common pitfalls
- Treating the two Microsoft edge connections in one circuit as protection from a provider or site outage. Use separate locations and diverse paths when the requirement includes those failures.
- Confusing Premium with ExpressRoute Direct. Premium is a reach tier; Direct is a physical connectivity model.
- Assuming circuit bandwidth is independently available to every peering. It is shared, and end-to-end throughput has other constraints.
- Selecting a tier from a region name alone. Check the peering location, associated Azure regions and geography boundaries in current documentation.
- Enabling Global Reach when the actual requirement is VNet access. Global Reach joins customer sites; VNet access uses circuit peering and a gateway connection.
- Calling a circuit resilient because it has redundant BGP sessions. Validate independent provider, customer-edge and site paths.
:::

:::exam-lens Exam focus
- Choose between provider connectivity models and ExpressRoute Direct based on the handoff requirement.
- Distinguish Local, Standard and Premium reach.
- Match Global Reach and FastPath to their intended use cases.
- Design resiliency across separate circuits and peering locations.
- Account for shared circuit bandwidth, BGP routing and prefix planning.
:::

## Summary

- ExpressRoute is a private Layer 3 connection delivered through a provider or Direct handoff.
- Circuit tier defines reach; circuit bandwidth defines shared capacity.
- Built-in edge redundancy does not cover every failure domain.
- Separate locations and independent paths are central to maximum resiliency.
- Global Reach, FastPath and Direct address distinct architectural needs.
- Document advertised prefixes and test failover under controlled conditions.
