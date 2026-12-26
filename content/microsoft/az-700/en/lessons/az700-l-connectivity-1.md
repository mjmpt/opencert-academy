---
id: az700-l-connectivity-1
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-connectivity-1
lang: en
title: Design Azure site-to-site VPN gateways
summary: Select a site-to-site VPN model, gateway configuration and availability design,
  then troubleshoot its routes and tunnel path.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/credentials/certifications/resources/study-guides/az-700
  title: AZ-700 study guide (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - Design a site-to-site VPN connection
  - Select an appropriate virtual network gateway stock-keeping unit
  - Diagnose and resolve virtual network gateway connectivity issues
- url: https://learn.microsoft.com/en-us/azure/vpn-gateway/vpn-gateway-about-vpn-gateway-settings
  title: About VPN Gateway (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - A virtual network gateway is composed of two or more Azure-managed VMs
  - The gateway type determines how the virtual network gateway is used
  - Route-based VPN gateways are built on a different platform
- url: https://learn.microsoft.com/en-us/azure/vpn-gateway/tutorial-site-to-site-portal
  title: Create a site-to-site VPN connection (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - Create a local network gateway
  - Azure VPN gateway and your on-premises VPN device
  - In this tutorial, you use the Azure portal
- url: https://learn.microsoft.com/en-us/azure/vpn-gateway/about-gateway-skus
  title: About gateway SKUs (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - SKU that satisfies your requirements based on the types of workloads
  - They have zone-redundant options and are recommended for all new deployments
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
A regional parts distributor is moving its inventory and dispatch systems into Azure. Its datacenter has two internet circuits and a pair of edge firewalls, while the Azure application must remain reachable during planned maintenance of either edge device. A design review finds that the proposed single VPN gateway connection would leave a hidden single point of failure. You need to choose the gateway shape, select a suitable SKU, and create the Azure side of a site-to-site (S2S) connection without confusing gateway redundancy with complete application availability.
:::

## What you need to know

### Trace the connection before choosing resources

An S2S VPN uses an IPsec tunnel across the public internet between an Azure virtual network gateway and a customer edge VPN device. The Azure gateway is deployed into a dedicated `GatewaySubnet`; the customer device is represented in Azure by a local network gateway. The local network gateway is a configuration object. It records the remote VPN device's public IP address and the private address prefixes reachable behind that device. It is not a virtual appliance and does not create the tunnel by itself.

The Azure virtual network gateway is the managed VPN endpoint. It belongs to one virtual network and is associated with that network's gateway subnet. The VPN device must have a public endpoint reachable from Azure and a compatible IPsec/IKE configuration. The two sides need matching proposals, shared key or other configured authentication material, and consistent traffic selectors or route exchange behavior. A tunnel can show as connected while application traffic still fails because the advertised prefixes, effective routes, security rules, or host firewall are wrong.

Treat the path as a sequence: application subnet, effective route, Azure VPN gateway, encrypted internet path, customer gateway, remote route, and destination. Test each boundary. This prevents a common support mistake: repeatedly changing cryptographic settings when the actual failure is an overlapping prefix or missing return route.

### Separate gateway instance resilience from site resilience

A VPN gateway SKU determines capabilities and scale characteristics. Select it against the required throughput, number of tunnels, feature support, and availability design shown in current Azure documentation. Do not select by name alone. SKU families and capabilities change, and some gateway features require a particular generation or deployment model. Confirm the current feature table before production deployment and verify that the intended SKU supports both the required VPN type and the redundancy mode.

For availability, distinguish active-standby from active-active. In active-standby, Azure operates a primary instance and a standby instance. A planned or unplanned failover changes which instance handles traffic. In active-active, both gateway instances can establish tunnels, and the customer device must establish a tunnel to each Azure instance. The customer edge should also have redundant devices or interfaces if the design claims end-to-end availability. Two Azure instances connected to one unpowered customer firewall do not protect the remote end.

Zone-redundant gateway deployment addresses availability-zone failure where supported. It is a different design dimension from having two customer edge devices. A resilient design records the failure being tolerated: instance maintenance, an Azure zone outage, a customer device failure, or an internet circuit loss. It then maps each failure to a tested alternate path. Avoid promising uninterrupted failover without checking route convergence and the application's own retry behavior.

### Choose policy-based or route-based deliberately

A route-based VPN uses IP forwarding and routes to determine which traffic enters the tunnel. It is the general Azure VPN gateway model and supports a broad set of topologies and features, including dynamic routing and multiple connections where the selected configuration allows them. A policy-based VPN uses traffic selectors, sometimes called encryption domains, to specify the local and remote address ranges protected by the tunnel. It fits some older devices and constrained interoperability cases but has narrower feature support.

If a partner firewall supports route-based VPN, use route-based unless a documented requirement dictates otherwise. If the partner requires policy-based selectors, check Azure's supported policy-based configuration and its restrictions before committing. Do not infer that the word “policy” refers to Azure Firewall policy. These are unrelated concepts: one describes IPsec traffic selection, the other governs firewall rules.

### Addressing and routing prerequisites

The Azure VNet, remote site, and every transit network must have nonoverlapping address spaces for ordinary routing. The local network gateway's address prefixes describe networks on the far side of the tunnel. A prefix error can cause Azure to send traffic into the tunnel while the remote device sends replies elsewhere. Keep a reviewed source of truth for remote prefixes and public endpoints, and update it through change control when the site network changes.

A route-based connection can use Border Gateway Protocol (BGP) when both the Azure gateway configuration and customer device support it. BGP exchanges routes and can reduce manual prefix maintenance, but it does not repair bad address planning or eliminate the need to check advertisements, peer state, and route selection. Without BGP, configure the local network gateway prefixes accurately and maintain them when remote networks change.

## How it works in practice

The distributor has Azure VNet `vnet-hub` with address range `10.80.0.0/16`. The datacenter uses `10.20.0.0/16` and its edge firewall has public address `198.51.100.24`. IPAM confirms there is no overlap with other connected networks. The network team has selected a route-based design and a gateway SKU whose current feature table meets the throughput and active-active requirements. The following Azure CLI illustrates the Azure-side resource sequence. Replace example values with approved deployment parameters and check the current CLI reference before using it in a change window.

First create the dedicated gateway subnet. A subnet with the reserved name is required for the gateway resource:

```bash
az network vnet subnet create \
  --resource-group rg-network \
  --vnet-name vnet-hub \
  --name GatewaySubnet \
  --address-prefixes 10.80.255.0/27
```

Create a public IP resource and the virtual network gateway. The example uses VpnGw2AZ, which Microsoft documents in its current route-based gateway CLI walkthrough. Confirm regional availability and capacity against the current SKU table before deployment.

```bash
az network public-ip create \
  --resource-group rg-network \
  --name pip-vpngw-hub \
  --sku Standard \
  --allocation-method Static

az network vnet-gateway create \
  --resource-group rg-network \
  --name vpngw-hub \
  --vnet vnet-hub \
  --gateway-type Vpn \
  --vpn-type RouteBased \
  --sku VpnGw2AZ \
  --public-ip-addresses pip-vpngw-hub
```

Create the local network gateway using the remote public endpoint and the prefixes behind it. The address prefix here is the remote datacenter network, not the firewall's public address:

```bash
az network local-gateway create \
  --resource-group rg-network \
  --name lng-datacenter \
  --gateway-ip-address 198.51.100.24 \
  --local-address-prefixes 10.20.0.0/16
```

Then create the connection and provide a protected shared key through the approved secret handling method. Do not place a production key in shell history or a checked-in file. A safe operational deployment should use the organization's secret store or a secure interactive workflow. The command shape below leaves the value as a prompt-time variable rather than embedding an example secret:

```bash
read -s -p 'VPN shared key: ' VPN_SHARED_KEY
az network vpn-connection create \
  --resource-group rg-network \
  --name conn-hub-datacenter \
  --vnet-gateway1 vpngw-hub \
  --local-gateway2 lng-datacenter \
  --shared-key "$VPN_SHARED_KEY"
unset VPN_SHARED_KEY
```

For active-active, plan the two Azure public endpoints and establish a tunnel from each endpoint to the customer device, following the device vendor's Azure configuration guidance. Configure both sides with matching IPsec/IKE parameters. Validate tunnel state and traffic in both directions. From an Azure VM, inspect the effective route for a datacenter destination, then test the application port. On the customer device, check the corresponding route, security policy counters, and return path. Record which tunnel carried each test.

### Compare deployment choices

| Choice | Appropriate when | Operational check |
| --- | --- | --- |
| Route-based VPN | The device supports a modern routed IPsec design or dynamic routing is needed | Confirm SKU, BGP support, and route advertisements |
| Policy-based VPN | An interoperability requirement depends on specific traffic selectors | Verify Azure restrictions and exact selector symmetry |
| Active-standby | Simpler customer configuration is acceptable and failover is tested | Confirm standby behavior and application retry tolerance |
| Active-active | Both Azure instances should carry tunnels concurrently | Configure both Azure endpoints and redundant customer paths |
| Static prefixes | Remote ranges change rarely and are managed through change control | Update local network gateway prefixes after each approved change |
| BGP | Route exchange is supported and reduces manual route maintenance | Verify peer state, advertised routes, and selected paths |

:::predict The distributor's proposed S2S design uses one VPN gateway connection, and either edge firewall may be maintained; what gateway and connection design should be validated?
Use a zone-redundant active-active VPN gateway with both on-premises edges represented as supported connections, then verify routes and failover through each path. Gateway instance resilience does not by itself prove application availability, so test the full service during a controlled edge maintenance window.
:::

:::warning Common pitfalls
- **Treating a local network gateway as the remote device.** It is Azure metadata about the remote endpoint and prefixes. The physical or virtual VPN device still needs its own configuration.
- **Choosing a gateway SKU from an old diagram.** Recheck the current region and capability matrix. Validate throughput, tunnel count, BGP, and redundancy requirements together.
- **Calling a single tunnel highly available.** Identify both Azure-side and customer-side failure domains. Test the alternate path during a controlled window.
- **Using policy selectors when route-based features are required.** Confirm the partner's requirement and Azure limitations before selecting a mode.
- **Leaving stale remote prefixes in the local network gateway.** Tunnel establishment does not guarantee correct routing. Compare Azure and remote route tables after every network change.
- **Changing IKE settings before checking reachability.** Verify public endpoint reachability, UDP/IPsec handling, address overlap, and routes before tuning proposals.
:::

:::exam-lens Exam focus
- Map the virtual network gateway to the Azure side and the local network gateway to the remote endpoint description.
- Compare policy-based selectors with route-based forwarding and recognize their feature tradeoffs.
- Select a currently supported VPN gateway SKU only after matching required features and scale.
- Distinguish active-active, active-standby, and zone resilience, including the customer edge requirement.
- Troubleshoot the tunnel, route exchange, effective route, security policy, and return path as separate checks.
- Include Azure Extended Network in the S2S objective scope and know when a documented extension scenario applies.
:::

## Summary

- An Azure S2S VPN connects a managed virtual network gateway to a customer VPN device over IPsec.
- The local network gateway records the remote public address and reachable private prefixes.
- Gateway SKU, tunnel mode, routing method, and availability design must be selected together.
- Route-based VPN is the general model; policy-based VPN serves narrower interoperability needs.
- Active-active requires matching tunnels on both Azure instances and a capable customer edge.
- A connected tunnel can still carry no application traffic when routes, prefixes, or return paths are wrong.
