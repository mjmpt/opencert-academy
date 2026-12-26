---
id: az700-l-connectivity-4b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-connectivity-4
lang: en
title: Virtual hub routing and network virtual appliances
summary: Control Virtual WAN route tables, propagation and third-party NVA paths for
  predictable cloud transit.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/credentials/certifications/resources/study-guides/az-700
  title: AZ-700 study guide
  checked: '2026-12-12'
  expect:
  - Design and implement an Azure Virtual WAN architecture
- url: https://learn.microsoft.com/en-us/azure/virtual-wan/about-virtual-hub-routing
  title: About virtual hub routing
  checked: '2026-12-12'
  expect:
  - The routing capabilities in a virtual hub are provided by a router
  - A virtual hub can contain multiple gateways
  - A route includes its name, a label, a destination type
- url: https://learn.microsoft.com/en-us/azure/virtual-wan/about-nva-hub
  title: About NVAs in a Virtual WAN hub
  checked: '2026-12-12'
  expect:
  - Customers can deploy select Network Virtual Appliances
  - Not all Network Virtual Appliances in Azure Marketplace
- url: https://learn.microsoft.com/en-us/cli/azure/network/vhub/route-table?view=azure-cli-latest
  title: Azure CLI virtual hub route table reference
  checked: '2026-12-12'
  expect:
  - List all route tables in the virtual hub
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
A software company connects development, production and shared-services VNets to a Virtual WAN hub. A third-party firewall NVA inspects traffic between selected application tiers and an ExpressRoute connected data center. After a route update, one spoke reaches the data center but cannot return traffic. The network engineer must inspect route association, propagation and next-hop behavior without sending every prefix through the NVA.
:::

## What you need to know

### The hub router provides transit

A virtual hub contains a Microsoft-managed router that handles routing among connected gateways and virtual networks. It can provide transit between connected VNets and gateways. The hub route table represents destinations and next hops used by hub-connected resources. It is not a replacement for reviewing routes on the spoke NIC, the NVA, the on-premises router and the application subnet.

Virtual hub routing uses route tables and route labels to determine which routes are associated with a connection and which routes it propagates. Association controls the route table used by traffic entering through a connection. Propagation controls which route tables learn the connection's prefixes. These are separate operations. A connection can use one route table while its routes are propagated to others.

### Route association and propagation create policy

Start with traffic requirements. Decide which VNets, branches and gateways should communicate directly, which should pass through inspection, and which should be isolated. Then define route tables and labels to express those groups. Avoid a design where all connections share a default table simply because it is the easiest initial setting.

A route contains a destination prefix and next-hop information. When multiple routes match, the selected route depends on prefix specificity and routing behavior. A propagated route that is absent from the expected table cannot carry traffic. A route that points to an NVA can still fail if the NVA lacks a return route, a security policy blocks the flow, or the appliance is not configured for the chosen integration model.

Plan symmetric paths where stateful inspection is present. If the forward flow traverses the NVA but the reply bypasses it, the firewall may drop the session. For each required flow, trace source, destination, forward next hop and return next hop. Confirm that the route at both ends is consistent with the inspection policy.

### Integrate an NVA for selected cloud paths

Virtual WAN supports third-party NVA integration in a virtual hub for connectivity and security patterns. The deployment model and supported products determine how the appliance is provisioned, scaled and managed. Follow the vendor's current integration instructions and the Microsoft support matrix for the chosen product. Do not assume that a generic VM placed in a hub has the same managed routing integration as a supported NVA offering.

The NVA path can be used to inspect branch-to-VNet, VNet-to-VNet or other approved flows depending on architecture and configuration. Define the traffic classes before changing propagation. Route only the relevant destinations through the appliance. Keep management and health traffic reachable, and provide explicit return paths. If the NVA performs source NAT, document how that affects logs, allowlists and troubleshooting.

### Diagnose from route state outward

When a spoke cannot reach a destination, first confirm the VNet connection is provisioned and associated with the intended route table. Check whether the destination prefix appears in that table and whether the selected next hop matches the design. Then inspect the NVA route and policy, the downstream gateway or on-premises router, and the return route. Effective routes on a VM NIC help determine whether subnet routes, system routes or UDRs alter the expected path.

Network Watcher and connection troubleshooting tools can help isolate Azure path problems, but they do not prove that a third-party appliance policy permits the flow. Correlate route evidence with appliance session logs and packet captures where approved. Record timestamps and five-tuple details so both Azure and provider teams can match evidence.

| Configuration concept | Effect | Diagnostic question |
| --- | --- | --- |
| Route table association | Selects the table used by a connection | Which routes does this source use? |
| Route propagation | Advertises a connection's routes into tables | Which tables learned the destination prefix? |
| Route label | Groups propagation behavior for connections | Is the intended connection in this propagation group? |
| NVA next hop | Sends selected traffic through an appliance | Does the appliance have forward and return routes? |
| Security policy | Allows or denies flows at the appliance | Do logs show the expected rule and session? |

## How it works in practice

The engineer chooses a specific source VM in the development VNet and a service address in the data center. They inspect the VNet connection's associated route table and verify that the data-center prefix is present. The selected route should point to the NVA for this traffic class. They then inspect the NVA's own route table and confirm a route toward the ExpressRoute-connected path.

For the return direction, the engineer verifies that the data-center router has a route to the development prefix through the intended hub path. They check that the reply will traverse the same stateful inspection path. If not, they correct propagation or route policy using the approved topology. They validate with a controlled TCP connection and correlate the flow with the NVA session log.

The troubleshooting record should capture specific paths:

```text
Flow: 10.30.4.12:ephemeral -> 10.90.8.25:443
Spoke association: rt-app-inspection
Destination route: 10.90.0.0/16 via hub NVA
NVA egress route: 10.90.0.0/16 via ExpressRoute path
Return route: 10.30.0.0/16 through the same hub inspection path
Evidence: VM effective route, hub route table, NVA session log
```

The values are examples. Use approved addresses and avoid putting sensitive packet contents in a ticket. After a change, test both directions and a second application flow. Verify that unrelated prefixes still use their intended paths. Save the before and after route tables so a rollback can restore the prior association or propagation settings.

### List route tables with Azure CLI

Use the hub route-table command to inspect the available policy tables. This is a read-only query.

```bash
az network vhub route-table list \
  --resource-group rg-network \
  --vhub-name hub-neu \
  --output table
```

Then inspect the relevant table and compare its prefixes and next hops with the intended traffic flow. The CLI query does not validate the NVA's own security policy or return routing.

:::predict The flow `10.30.4.12:ephemeral -> 10.90.8.25:443` selects `rt-app-inspection` and a destination next hop through the hub NVA, but the spoke receives no reply. Which path evidence should the operator compare next?

Check the NVA egress route toward `10.90.0.0/16`, the appliance session evidence, and the return route for `10.30.0.0/16` through the same stateful inspection path. Compare the hub route table and VM effective route with the intended flow before changing propagation or association. The forward route alone cannot show that the return packet used the compatible path.
:::

:::warning Common pitfalls
- Confusing association with propagation. One selects a connection's table; the other controls where its routes are learned.
- Sending every prefix through an NVA without capacity or return-route review. Scope inspection to the required traffic.
- Assuming Azure route visibility proves a packet passed the appliance. Check NVA policy and session evidence.
- Ignoring asymmetric routing through a stateful firewall. Trace both directions.
- Deploying an unsupported generic appliance model and expecting managed hub integration. Confirm the supported product and deployment method.
- Debugging only from the source VM. Inspect the hub, NVA and destination-side return route as well.
:::

:::exam-lens Exam focus
- Explain virtual hub routing using tables, associations, propagation and labels.
- Identify the route table and next hop that should handle a flow.
- Integrate a supported third-party NVA for cloud connectivity.
- Diagnose missing routes and asymmetric return paths.
- Preserve selective inspection and verify the effect on unrelated routes.
:::

## Summary

- The hub router provides transit among connected gateways and VNets.
- Association and propagation control different parts of route behavior.
- NVA integration depends on the supported deployment model.
- Stateful inspection requires forward and return path analysis.
- Use route tables, effective routes and appliance logs together.
- Validate scoped changes in both directions and retain rollback evidence.
