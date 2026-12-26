---
id: soa-l-5.3c
exam: soa-c03
exam_version: "exam guide revision history lists 1.0 (2025-09-30), 1.1 (2026-06-01), 1.2 (2026-10-29)"
objective_ids: [soa-5.3]
lang: en
title: "Troubleshooting hybrid connectivity with Site-to-Site VPN and AWS Direct Connect"
summary: "Site-to-Site VPN tunnels and their gateways, Direct Connect connections and virtual interfaces, and a layered check for a hybrid path that is down or partly working."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/vpn/latest/s2svpn/VPC_VPN.html
    title: "What is AWS Site-to-Site VPN?"
    checked: 2026-12-08
    expect: ["VPN tunnel", "customer gateway"]
  - url: https://docs.aws.amazon.com/vpn/latest/s2svpn/how_it_works.html
    title: "How AWS Site-to-Site VPN works"
    checked: 2026-12-08
    expect: ["two VPN tunnels", "customer gateway"]
  - url: https://docs.aws.amazon.com/directconnect/latest/UserGuide/Welcome.html
    title: "What is AWS Direct Connect?"
    checked: 2026-12-08
    expect: ["Direct Connect", "virtual interface"]
review:
  expert: { by: "", date: "" }
status: draft
---

:::brief Scenario
A manufacturing plant reaches its cloud application over a Site-to-Site VPN. Last night the plant lost access to the application for twenty minutes, and the VPN connection showed as up in the console the whole time. This morning the VPN is stable, but the plant's file server cannot reach a subnet in the VPC, while the application subnet works. The network team also wants a plan to move the heavy traffic to a Direct Connect connection. Your change window is Sunday. You must find why one subnet is cut off, document the VPN checks, and write a short plan for the Direct Connect move that starts with the layer that failed last night.

This lesson covers hybrid connectivity in Domain 5.3. A hybrid path has several layers: the customer gateway device on premises, the tunnels or the Direct Connect connection, the AWS gateway that attaches to the VPC, and the routes that carry traffic to each subnet. A connection that shows as up can still fail at the routing layer. The exam expects you to know which layer each symptom points to, and what each AWS service provides.
:::

## What you need to know

### Site-to-Site VPN components

AWS Site-to-Site VPN connects your on-premises network to your VPCs over an encrypted link. The documentation defines the components. A VPN connection is the secure connection between your on-premises equipment and your VPCs. A VPN tunnel is the encrypted link where data passes between the customer network and AWS. Each VPN connection includes two VPN tunnels, which you can use at the same time for high availability.

The customer gateway is the AWS resource that tells AWS about your customer gateway device, which is the physical device or software application on your side. The target gateway is the generic term for the VPN endpoint on the AWS side. A virtual private gateway is that endpoint for a single VPC. A transit gateway can be the endpoint for several VPCs. The how-it-works page lists both options.

Routing for the VPN can use static routes or BGP. The VPN feature list includes a custom private ASN for the Amazon side of a BGP session. With static routing, you list the on-premises prefixes that the VPN must advertise. With BGP, the routes are exchanged dynamically, and a missing advertisement looks like a path that is down for one subnet only.

### The layers of a hybrid path

When a VPN is up but one subnet is cut off, the tunnel is probably fine. The problem sits in one of the routing layers. Check the on-premises routing table for the VPC prefix, the route on the AWS side that sends the on-premises prefix to the VPN gateway, and the route table of the cut-off subnet, which must point its on-premises destinations at the virtual private gateway or transit gateway. A missing route in any one of these layers produces the same symptom: the tunnel is up, and one subnet is unreachable.

Security groups and network ACLs still apply. A subnet can be routed correctly and still block the on-premises source in its network ACL.

### AWS Direct Connect

AWS Direct Connect links your internal network to a Direct Connect location over a standard Ethernet fiber-optic cable. The documentation describes the components: the connection at a Direct Connect location, the virtual interfaces that enable access to AWS services, and the Direct Connect gateway that connects a private virtual interface to several virtual private gateways across accounts and Regions, except the AWS China Regions.

A public virtual interface enables access to public services, such as Amazon S3. A private virtual interface enables access to your VPC. A connection can be dedicated or hosted. The documentation also says that a virtual interface can remain down while the connection is up, and that such a case can be a layer 2 (data link) issue. Check the layer 2 items first in that case, such as the VLAN tagging and the device settings on the customer side.

### Comparison

| Option | Encryption and path | Typical strength | Typical failure |
|---|---|---|---|
| Site-to-Site VPN | Two encrypted tunnels | Set up with a VPN connection, redundant tunnels | Route missing for one subnet while the tunnel is up |
| Direct Connect | Dedicated or hosted private connection | Dedicated path to AWS | Virtual interface down while the connection is up |
| VPN backup for Direct Connect | VPN over the internet as a second path | Failover path | Both paths using the same routes or prefixes |

## How it works in practice

Start with the VPN connection. This command lists the VPN connections and their state, including the status of each tunnel.

```bash
aws ec2 describe-vpn-connections \
  --filters Name=state,Values=available \
  --query 'VpnConnections[].{Id:VpnConnectionId,State:State,Routes:Routes,Tunnels:VgwTelemetry[].{Ip:OutsideIpAddress,Status:Status}}'
```

Both tunnels should show a status. One tunnel up and one down is a redundancy issue to fix. Both tunnels up with one subnet cut off is a routing issue, so the next step is the route tables, not the tunnel settings.

Check the route tables for the cut-off subnet. The command below shows the routes for the subnet, including any route that points at the virtual private gateway.

```bash
aws ec2 describe-route-tables \
  --filters Name=association.subnet-id,Values=subnet-0file0example \
  --query 'RouteTables[].Routes[].{Dest:DestinationCidrBlock,Gateway:GatewayId,State:State}'
```

Suppose the on-premises prefix for the file server is missing from the route table of the subnet. Add the route to the virtual private gateway, or confirm that propagation is enabled for the route table so the gateway advertises the prefix. The ID below is a placeholder.

```bash
aws ec2 create-route \
  --route-table-id rtb-0file0example \
  --destination-cidr-block 192.168.40.0/24 \
  --gateway-id vgw-0example
```

Next, check the network ACL on the same subnet, because a correct route does not help when the network ACL blocks the traffic. Confirm the inbound rule for the on-premises range and the outbound rule for the return traffic. Test from the file server again, and keep the output in the ticket.

For the Direct Connect plan, list the connections and virtual interfaces in the account. Use the output to confirm the state of each connection and the type of each virtual interface.

```bash
aws directconnect describe-connections
aws directconnect describe-virtual-interfaces
```

The plan starts with the layer that failed last night. The VPN connection showed as up, so the first check is the route layer, which the steps above covered. Direct Connect adds a physical and layer 2 step, so write the plan with a check for the virtual interface state and the VLAN configuration before any traffic moves. Keep the VPN as the backup path, and check that the two paths do not advertise the same prefixes with conflicting preferences.

:::warning Common pitfalls
- **Trusting a tunnel that shows up as the whole answer.** The tunnel can be up while a subnet route is missing. Check the route table of the subnet.
- **Forgetting that BGP route advertisements can be missing for one prefix.** Compare the advertised prefixes with the subnets that need access.
- **Assuming the network ACL does not matter because the route is correct.** The network ACL can block the traffic at the subnet.
- **Treating a down virtual interface as an AWS fault without checking the layer 2 settings.** The documentation names layer 2 issues as a common cause when the connection is up.
- **Planning a Direct Connect move without a backup path.** Keep the VPN available until the Direct Connect path is tested.
- **Advertising the same prefixes on both paths without a preference.** Traffic can take an unexpected path.
:::

:::predict The VPN connection and both tunnels report up, but the file-server subnet cannot reach an on-premises prefix. The application subnet works. What is the next check?
Compare the file-server subnet route table and propagated or static routes for that exact on-premises prefix with the working application subnet. Tunnel health does not prove that each subnet has a usable route.
:::

:::exam-lens Exam focus
- Describe the Site-to-Site VPN components: the VPN connection, its two tunnels, the customer gateway, and the target gateway.
- Explain why a VPN can be up while one subnet is unreachable, and check the route tables and network ACLs.
- Distinguish public and private virtual interfaces and the role of a Direct Connect gateway.
- Know that a virtual interface can be down while the connection is up, and that layer 2 issues are one cause.
- Keep a backup path for a hybrid design, and check that the routes on both paths are correct.
:::

## Summary

- A Site-to-Site VPN connection has two encrypted tunnels, a customer gateway, and a target gateway such as a virtual private gateway or transit gateway.
- A tunnel that is up does not prove that every subnet has a route to the on-premises network.
- Check the tunnel status, then the route tables, then the network ACLs.
- Direct Connect uses a dedicated or hosted connection with public or private virtual interfaces, and a Direct Connect gateway can reach several VPCs.
- A virtual interface can be down while the connection is up, so check layer 2 settings before you change routes.
