---
id: az700-l-core-3
exam: az-700
exam_version: "Skills measured as of July 27, 2026"
objective_ids: [az700-core-3]
lang: en
title: "Connect VNets and control traffic with peering and routes"
summary: "Use VNet peering, gateway transit, service chaining, and user-defined routes to build and troubleshoot deliberate traffic paths."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/azure/virtual-network/virtual-network-peering-overview
    title: "Virtual network peering (Microsoft Learn)"
    checked: 2026-12-12
    expect: ["keeping all traffic on Microsoft's private backbone infrastructure"]
  - url: https://learn.microsoft.com/en-us/azure/virtual-network/virtual-networks-udr-overview
    title: "User-defined routes (Microsoft Learn)"
    checked: 2026-12-12
    expect: ["You can override some of the Azure system routes with custom routes"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A regional healthcare provider is moving its claims application into Azure. The application VNet must reach a shared services VNet and send inspection-bound traffic through a firewall appliance in the hub. A direct peering design appears to work in a diagram, but traffic from one spoke cannot reach a second spoke through the hub. You need to make the forwarding model explicit before the change window.
:::

## What you need to know

### Peering provides direct private connectivity

Azure virtual network peering connects two VNets over the Microsoft backbone. The VNets remain separate resources, but their address spaces become reachable through the peering relationship according to effective routes and security rules. Peering is useful when workloads need low-latency private connectivity without a VPN gateway between the VNets. It does not merge address spaces, subnet boundaries, or network security groups.

Peering is nontransitive. If VNet A peers with hub VNet B, and B peers with VNet C, A does not automatically gain a route to C through B. That behavior prevents a diagram with two peering lines from being mistaken for a general router. If spokes must communicate, implement an explicit forwarding design, such as a network virtual appliance (NVA) in the hub with user-defined routes, or use a managed connectivity architecture that supports the required route propagation.

Before creating a peering, confirm that both VNets use prefixes from the organization’s allocated ranges and that the connection settings support the intended traffic direction. Peering is represented by paired resources. Each side has its own settings and state, so coordinate approval when ownership is divided between teams.

### Gateway transit and service chaining

A peering can allow one VNet to use a gateway in its peer. The VNet that owns the gateway enables gateway transit on its peering. The consuming VNet enables use of the remote gateway. This is called gateway transit. It can centralize connectivity to on-premises networks, but it does not turn the hub into a general-purpose transit router for every peered spoke.

Service chaining sends traffic from a spoke through a service in another VNet, often a firewall or NVA. Peering provides the private path between the VNets; route tables determine whether a subnet sends the relevant traffic to the appliance. The appliance must also have IP forwarding enabled on its network interface and an operating system or virtual appliance configuration that forwards packets. A route to an appliance is not enough if the appliance cannot forward or the return path differs.

For gateway transit, check both sides of the peering and the gateway's route advertisements. For NVA service chaining, check the spoke route table, the appliance's forwarding setting, network security groups, firewall policy, and the return route. These controls solve different problems. Peering establishes reachability, a route chooses a next hop, and the appliance applies its own forwarding and inspection behavior.

### Manage topology at scale with Azure Virtual Network Manager

Azure Virtual Network Manager centralizes the grouping and configuration of VNets across subscriptions and tenants. Network groups define which VNets participate in a topology. A connectivity configuration can define mesh or hub-and-spoke connectivity and then be deployed to its intended scope. This is useful when an organization needs consistent topology management across many subscriptions instead of creating each peering by hand.

A hub-and-spoke configuration establishes connectivity between spokes and a hub. Depending on the selected settings, spokes can also receive direct connectivity to one another, and a spoke can use the hub gateway. This is an explicit managed topology setting, not a change to the general peering rule that peering by itself is nontransitive. Review group membership, topology choices, deployment scope and resulting connections before rollout. Virtual Network Manager coordinates connectivity; UDRs and appliances still determine traffic inspection and route selection where required.

### User-defined routes control subnet next hops

Azure creates system routes for connected networks and platform behavior. A route table with user-defined routes (UDRs) can override applicable system routes for a subnet. A route consists of an address prefix and a next-hop type, with a next-hop address when required. Associate the route table with the subnet whose outbound traffic should follow that path. Route tables are not attached to an entire VNet as a single routing policy.

Typical next-hop types include Virtual network, Virtual network gateway, Internet, and Virtual appliance. A virtual appliance route specifies the private IP address of the appliance. The chosen next hop must match the intended path and be reachable. For example, a default route of 0.0.0.0/0 to a hub firewall sends unmatched IPv4 traffic toward that firewall, while a more-specific route can preserve a direct path for a particular prefix. Longest-prefix matching chooses the most specific applicable route; equal-prefix choices follow Azure route selection behavior and must be checked in effective routes.

Forced tunneling is a routing design in which internet-bound traffic is sent to an on-premises network or inspection point rather than directly to the internet. A UDR can direct 0.0.0.0/0 to a virtual network gateway or NVA, but confirm the platform service requirements for the subnet. Some managed services require specific routes or service endpoints, and route propagation settings can affect the effective route set. Do not assume a default route overrides every platform-specific behavior.

A route table can have route propagation enabled or disabled for gateway-learned routes. Disabling propagation can prevent gateway routes from appearing in the subnet's effective routes, which is useful in deliberately isolated designs but can also break expected connectivity. Review the effective routes on a network interface after associating a table. The configured route list is only an input. The effective route view shows the combined result relevant to that interface.

### Troubleshoot by following the packet path

Begin with the source and destination IP addresses and the subnet of each interface. Identify the expected route at the source, then verify the effective route and next hop. Check whether peering is connected and whether its address ranges overlap. If the route points to a firewall, confirm that the firewall has a route onward and that its security policy permits the flow. Finally, test the return path. A successful outbound route does not prove that the destination can reply through a compatible path.

Network Watcher tools help isolate layers. IP flow verify evaluates whether a packet is allowed or denied by network security group rules for a specified interface and flow. Next hop reports the next hop Azure selects from a VM network interface for a destination address. Connection troubleshoot tests connectivity between an Azure VM and a target and can report the path issue. Use the tool whose question matches the failure. A permitted NSG result does not prove that DNS resolves, a firewall allows the traffic, or the destination listens on the port.

## How it works in practice

A spoke subnet at 10.42.1.0/24 must send traffic to the claims database at 10.80.4.10 through a hub NVA at 10.40.1.4. The hub and spoke are peered, and the spoke route table is associated with the application subnet. A route for the database prefix directs packets to the NVA. In Azure CLI, the route table and route can be created as follows:

```bash
az network route-table create \
  --resource-group rg-network-prod \
  --name rt-claims-spoke \
  --location eastus

az network route-table route create \
  --resource-group rg-network-prod \
  --route-table-name rt-claims-spoke \
  --name claims-db-via-hub-nva \
  --address-prefix 10.80.4.0/24 \
  --next-hop-type VirtualAppliance \
  --next-hop-ip-address 10.40.1.4

az network vnet subnet update \
  --resource-group rg-claims-prod \
  --vnet-name vnet-claims-east \
  --name snet-app \
  --route-table rt-claims-spoke
```

The commands create and associate control-plane resources. They do not configure packet forwarding on the NVA, authorize traffic in the firewall, or create the peering. Those tasks are separate change items. Before rollout, verify that 10.40.1.4 is the intended appliance interface, the route prefix is no broader than necessary, and the NVA has a route toward 10.80.4.0/24.

After association, inspect the VM interface's effective routes in the portal under the network interface's support and troubleshooting area, or query the route table through Azure CLI. Network Watcher next hop can confirm the selected next hop for a destination. Run IP flow verify separately when an NSG may be blocking the packet. Capture the source IP, destination IP, protocol, and destination port in the ticket so the test is repeatable.

The review then tests a representative flow in both directions. From the VM, a TCP connection attempt to the database address should traverse the NVA. On the NVA, logs should show the matching source and destination. The database subnet must have a return route to the spoke, either through the expected peering behavior or a corresponding route to the appliance, depending on the topology. If the return packet bypasses a stateful firewall, the original connection may fail even though the forward packet was accepted.

| Design choice | Use it when | Check before approval |
| --- | --- | --- |
| Direct VNet peering | Two VNets need private connectivity and do not need a transit hop | Nonoverlapping prefixes, both peering states, NSGs and effective routes |
| Gateway transit | A spoke should use a peer's VPN or ExpressRoute gateway | Transit enabled on gateway side, remote gateway use enabled on spoke side |
| NVA service chaining | Traffic must pass through inspection or a custom appliance | UDR association, IP forwarding, appliance policy and symmetric return path |
| UDR to a gateway | A subnet needs a deliberate route toward an on-premises gateway | Gateway route propagation, forced-tunnel intent and service-specific constraints |

:::predict The claims spoke `10.42.1.0/24` has a route to `10.80.4.0/24` through hub NVA `10.40.1.4`, but the connection fails after the forward path reaches the appliance. What should the change owner check before adjusting the route?

Confirm the route table is associated with the source subnet, the NVA interface and policy allow the intended flow, and the database-side return route traverses the compatible hub inspection path. Compare effective routes and appliance evidence in both directions. A route entry or peering state alone does not establish end-to-end connectivity.
:::

:::warning Common pitfalls
- Assuming hub peering automatically connects spokes. Peering is nontransitive, so add an explicit routing architecture.
- Treating peering as a firewall. Network security groups and appliance rules still control traffic.
- Adding a UDR but forgetting to associate its route table with the source subnet. The route then has no effect on that subnet.
- Sending traffic to an NVA without enabling forwarding or allowing the flow in its policy. Check the appliance and Azure interface settings.
- Troubleshooting only the forward route. Stateful inspection often needs a compatible return path.
- Treating an NSG allow result as end-to-end proof. Check DNS, routing, firewall policy, listener state, and the reply route separately.
:::

:::exam-lens Exam focus
- Recognize that VNet peering is nontransitive and requires nonoverlapping address spaces.
- Select gateway transit settings when a spoke should use a peer's gateway.
- Use UDRs to select a next hop for a subnet and identify where the route table must be associated.
- Distinguish direct peering from service chaining through an NVA.
- Choose Network Watcher diagnostics based on whether the question concerns NSG filtering, selected next hop, or end-to-end connectivity.
:::

## Summary

- Peering creates direct private connectivity but does not provide automatic transit through a hub.
- Gateway transit shares gateway connectivity through explicit peering settings.
- UDRs change the next hop for subnet traffic when their route table is associated.
- NVA routing requires forwarding, policy, and a valid return path.
- Network Watcher tools answer different diagnostic questions; use the result that matches the suspected layer.
