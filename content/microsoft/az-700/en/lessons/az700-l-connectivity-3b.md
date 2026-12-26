---
id: az700-l-connectivity-3b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-connectivity-3
lang: en
title: ExpressRoute peerings, gateways and route operations
summary: Configure the circuit peerings and gateway connection, then reason about
  routes, encryption and fault detection.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/credentials/certifications/resources/study-guides/az-700
  title: AZ-700 study guide
  checked: '2026-12-12'
  expect:
  - Create and configure an ExpressRoute gateway
- url: https://learn.microsoft.com/en-us/azure/expressroute/expressroute-circuit-peerings
  title: ExpressRoute circuits and routing domains
  checked: '2026-12-12'
  expect:
  - Each peering consists of a pair of independent BGP sessions
  - An ExpressRoute circuit can have one or both peerings enabled
  - Each circuit has a fixed bandwidth
- url: https://learn.microsoft.com/en-us/azure/expressroute/expressroute-howto-linkvnet-portal-resource-manager
  title: Connect a VNet to an ExpressRoute circuit
  checked: '2026-12-12'
  expect:
  - Ensure that Azure private peering gets configured
  - link a virtual network to Azure ExpressRoute circuits
- url: https://learn.microsoft.com/en-us/cli/azure/network/express-route?view=azure-cli-latest
  title: Azure CLI ExpressRoute reference
  checked: '2026-12-12'
  expect:
  - Get the details of an express route peering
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
A manufacturing company has an active ExpressRoute circuit, but its new Azure VNet cannot reach the plant network. The circuit shows provisioned, while the provider reports that private peering is active. The engineer must check the path in layers, confirm the VNet gateway connection and correct the route advertisement without changing unrelated Microsoft public-service routing.
:::

## What you need to know

### Peerings are separate routing domains

An ExpressRoute circuit can enable Azure private peering, Microsoft peering, or both. Private peering carries routes for private Azure virtual networks connected through an ExpressRoute gateway. Microsoft peering is for supported Microsoft public services. Each peering has redundant BGP sessions. A functioning circuit resource alone does not prove that the correct peering is configured or that routes are being exchanged.

Treat peerings as separate design surfaces. For private peering, plan the customer and Azure-side subnets required for the peering configuration, the ASN values, VLAN information from the provider, and the BGP addresses. For Microsoft peering, verify the supported services, public prefix requirements and route filters in the current Microsoft guidance. Avoid advertising a broad internal route set to the Microsoft public-services peering.

### A gateway connects a VNet to private peering

The VNet needs an ExpressRoute virtual network gateway and a connection object that links that gateway to the circuit. The circuit and VNet can be in separate subscriptions when the required permissions and configuration are in place. The circuit must be enabled by the connectivity provider, and private peering must be configured before the connection is useful.

Gateway selection is a capacity and feature decision. Check the current gateway SKU guidance for throughput, scaling and FastPath eligibility. A larger circuit does not automatically make a small gateway carry the same traffic rate. The end-to-end ceiling is influenced by the circuit, gateway, provider, customer edge and workload patterns. Use measurements and published SKU guidance rather than equating circuit bandwidth with application throughput.

### Route advertisements determine reachability

BGP exchanges prefixes dynamically. The customer edge advertises on-premises routes to Microsoft, and Azure advertises eligible VNet prefixes toward the customer. A route may be absent because the network was not advertised, the VNet is not connected, the address space overlaps, or an intermediate route filter rejected it. A route can also exist but lose to a more specific or preferred route.

Plan advertised prefixes before creating the connection. Keep the route set narrow enough for the business need. Check the effective routes and learned routes on both sides where available. If a route is missing, compare the expected prefix with the actual BGP table and the Azure connection status. Do not start by changing a gateway SKU if the route was never advertised.

### Encryption and BFD are additional controls

ExpressRoute provides private connectivity, but private transport does not itself mean that traffic is encrypted end to end. If policy requires encryption, design an overlay such as IPsec over the private connection and confirm supported configurations for both ends. The overlay consumes resources and can alter the effective MTU, so test large packets and application behavior. Do not describe the circuit as encrypted solely because it avoids the public internet.

Bidirectional Forwarding Detection (BFD) helps detect forwarding-path failures between supported peers more quickly than waiting for ordinary BGP hold timers. It must be supported and configured along the complete relevant path. BFD does not repair a failed circuit, and a detection protocol does not guarantee application recovery. Route convergence, alternate capacity and workload retry behavior still need testing.

### Diagnose the connection in sequence

Use a layered check: provider circuit provisioning, Azure circuit status, the intended peering status, BGP session state, route exchange, gateway provisioning, VNet connection status, effective routes, and finally security controls and application listening behavior. This sequence separates a control-plane problem from a data-plane or application issue.

| Symptom | First evidence to inspect | Likely layer |
| --- | --- | --- |
| Circuit is not provisioned | Provider provisioning state and service key mapping | Provider handoff |
| Peering is down | VLAN, ASN, BGP addresses and session state | Peering configuration |
| BGP is up but subnet is unreachable | Advertised prefixes and effective routes | Routing |
| Circuit and routes look healthy, VNet is disconnected | Gateway and connection provisioning state | Azure gateway connection |
| Small traffic works, large transfers stall | MTU, fragmentation and overlay behavior | Packet forwarding |
| Failover takes longer than target | BFD support, route convergence and alternate path | Resiliency operations |

## How it works in practice

For the plant outage, the engineer records the failing VNet prefix and a working on-premises destination. They check the circuit resource and confirm the provider has completed provisioning. They then inspect private peering and verify both BGP sessions are established. The customer router's advertised-prefix table must include the plant ranges, and the Azure side must learn the intended routes.

Next, the engineer checks that the VNet has an ExpressRoute gateway and that its connection references the correct circuit. They verify the VNet address space does not overlap the plant prefixes. On a test VM, effective routes show whether the expected on-premises prefix points toward the virtual network gateway. Network security rules and host firewall settings are checked only after the route is confirmed.

The change request should specify the expected route before and after the correction:

```text
Destination: 10.80.0.0/16
Expected next hop in Azure: Virtual network gateway
Expected advertisement: customer edge to private peering
Validation: BGP learned route, VM effective route, application TCP check
Rollback: restore previous approved prefix filter and recheck BGP table
```

The prefixes above are examples. They must match the organization's assigned address plan. If encryption is required, the network team separately documents tunnel endpoints, algorithms, key rotation and MTU tests using the supported Microsoft design. The operator tests BFD and circuit failover in a planned window, measuring route loss and application recovery rather than assuming that a green BGP indicator proves success.

### Inspect a private peering with Azure CLI

After selecting the correct subscription, query the peering state without changing configuration:

```bash
az network express-route peering show \
  --circuit-name er-primary \
  --name AzurePrivatePeering \
  --resource-group rg-network \
  --output json
```

Use the returned state and prefix details alongside BGP evidence from both network edges. The query cannot prove that application traffic has a valid return path.

### Worked case: keep the failing route in the private peering path

The provider's report confirms the circuit and private peering, but the VNet still needs its own gateway connection and correct route exchange. Start with the VNet connection state, gateway deployment, and effective route for the plant prefix. Compare the prefix advertised from the datacenter with what Azure learns, then check the return advertisement for the VNet range. A route may be absent, more specific than expected, or filtered at one boundary. Record the exact source and destination prefixes and next hop before changing configuration. Keep Microsoft public peering out of this diagnostic because the affected path is private; changing it would not repair a missing VNet gateway or private route and could disturb unrelated services. After a scoped correction, verify both directions from representative endpoints and confirm that unrelated public-service routing is unchanged. The ticket should capture the learned routes and test result so future VNet onboarding can reuse the same checks.

:::predict ExpressRoute is provisioned and private peering is active, but a new VNet cannot reach the plant; unrelated Microsoft public-service routes must remain untouched. What should the engineer trace?
Verify the VNet's ExpressRoute gateway connection, gateway subnet and private-peering route advertisements, then inspect effective routes in both directions. Correct only the missing private-prefix path and retest the plant destination; do not alter Microsoft peering for this private reachability symptom.
:::

:::warning Common pitfalls
- Treating private peering and Microsoft peering as interchangeable. Confirm which traffic class the requirement names.
- Assuming an active circuit means a VNet is connected. Verify the gateway and connection object.
- Advertising the wrong or overlapping prefixes. Compare BGP tables and effective routes against IPAM.
- Selecting a gateway solely from circuit bandwidth. Evaluate gateway capacity and FastPath prerequisites separately.
- Claiming ExpressRoute encrypts payloads by default. Add and validate an encryption design when policy requires it.
- Treating BFD as a resiliency solution by itself. It detects failures; alternate routing and application recovery remain necessary.
:::

:::exam-lens Exam focus
- Select private peering, Microsoft peering, or both from the workload requirement.
- Connect a VNet through an ExpressRoute gateway and connection.
- Recommend route advertisements and diagnose missing paths.
- Identify when encryption or BFD is required and what each contributes.
- Separate provider, circuit, peering, gateway, routing and security failures.
:::

## Summary

- Peerings are distinct BGP routing domains with their own configuration.
- Private VNet access requires private peering and a gateway connection.
- Routes must be advertised, learned and selected along the whole path.
- Encryption requires an explicit supported design when mandated.
- BFD can improve failure detection but cannot provide an alternate path.
- Troubleshoot from provider state through application behavior in order.
