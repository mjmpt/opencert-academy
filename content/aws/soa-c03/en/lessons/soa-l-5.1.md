---
id: soa-l-5.1
exam: soa-c03
exam_version: "exam guide revision history lists 1.0 (2025-09-30), 1.1 (2026-06-01), 1.2 (2026-10-29)"
objective_ids: [soa-5.1]
lang: en
title: "Building a VPC with subnets, route tables, security groups, network ACLs and gateways"
summary: "Public and private subnets, route tables, internet and NAT gateways, egress-only gateways, and the stateful and stateless filters that control traffic."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/configure-subnets.html
    title: "Configure your VPC subnets"
    checked: 2026-12-08
    expect: ["route table", "public subnet"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-nat-gateway.html
    title: "NAT gateways"
    checked: 2026-12-08
    expect: ["NAT gateway", "Elastic IP"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-security-groups.html
    title: "Control traffic to your AWS resources using security groups"
    checked: 2026-12-08
    expect: ["security group", "stateful"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-network-acls.html
    title: "Control traffic to subnets using network ACLs"
    checked: 2026-12-08
    expect: ["network ACL", "stateless"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/egress-only-internet-gateway.html
    title: "Enable outbound IPv6 traffic using an egress-only internet gateway"
    checked: 2026-12-08
    expect: ["egress-only internet gateway", "IPv6"]
review:
  expert: { by: "", date: "" }
status: draft
---

:::brief Scenario
A team deploys a three-tier web application into a new VPC. The web tier must receive traffic from the internet. The application tier must reach the database and call an outside payment API, but it must not accept connections from the internet. The first release fails: the load balancer shows targets as unhealthy, and the application tier cannot reach the payment API. Your change window is short, and the change must be reversible. You must rebuild the routing and filtering so that each tier has only the paths it needs.

This lesson covers the construction of a VPC, which is the first part of Domain 5.1. The exam expects you to know what each component does, how traffic moves between them, and which filter applies at which layer. Most networking failures in this domain come from a route table that does not point where the team thinks, or from a filter that blocks the return traffic.
:::

## What you need to know

### Subnets and route tables

A subnet lives in one Availability Zone and has an IP range inside the VPC range. Each subnet is associated with one route table. The route table decides where traffic goes. The documentation defines the subnet type by its routing. A public subnet has a direct route to an internet gateway. A private subnet does not have that route. The subnet type comes from the route table, not from a setting on the subnet itself.

A route table is a list of destinations and targets. The local route for the VPC CIDR is always present. A default route `0.0.0.0/0` sends all other IPv4 traffic to a target. For the web tier, the target is the internet gateway. For the application tier, the target is a NAT gateway, which lets private instances reach the internet while blocking inbound connections that did not start inside the VPC.

A common mistake is to associate a subnet with the wrong route table after creation. Check the association, not only the route table name.

### Internet gateways and NAT gateways

An internet gateway allows resources in a public subnet to reach the internet, and it is the route target for a public subnet. Resources need a public IPv4 address or an IPv6 address to use it.

A NAT gateway sits in a public subnet and lets instances in private subnets start outbound connections to the internet. The NAT gateway documentation says that a public NAT gateway must have an Elastic IP address associated when you create it. The instances in the private subnet route `0.0.0.0/0` to the NAT gateway. They cannot receive unsolicited inbound connections from the internet through it. A private NAT gateway does not use an Elastic IP address, and it is used for connections to other VPCs or to an on-premises network.

An egress-only internet gateway does the same job for IPv6 traffic. It lets IPv6 resources start outbound connections and blocks inbound connections from the internet. IPv6 does not use NAT, so this gateway is the equivalent choice.

### Security groups and network ACLs

Security groups and network ACLs both filter traffic, but they work at different layers and behave differently.

A security group is attached to a resource, such as an instance or a load balancer. It is stateful. The documentation says that if you send a request from an instance, the response traffic is allowed to leave, regardless of the inbound rules. You write allow rules only.

A network ACL is attached to a subnet. It is stateless, so return traffic must match a rule in its own right. You write rules for inbound and outbound traffic, and a rule has a number that sets the evaluation order. A network ACL can allow or deny specific traffic. A subnet that has no explicit network ACL association uses the default network ACL. You can create a custom network ACL and associate it with a subnet.

Because the network ACL is stateless, a rule that allows inbound HTTPS also needs an outbound rule for the ephemeral ports that carry the responses. This is the classic reason a connection works from one direction but not the other.

### Comparison

| Component | Level | State | Allows or denies | Typical use |
|---|---|---|---|---|
| Security group | Resource | Stateful | Allow only | Per-tier access between resources |
| Network ACL | Subnet | Stateless | Allow and deny, ordered | Coarse subnet-level block |
| Internet gateway | VPC | Not applicable | Routes traffic | Public subnet to internet |
| NAT gateway | Subnet | Not applicable | Routes outbound traffic | Private subnet to internet |
| Egress-only internet gateway | VPC | Not applicable | Routes outbound IPv6 | Private IPv6 to internet |

## How it works in practice

Start with the route tables. This command lists the routes and associations for the application subnet, so you can see the default route target.

```bash
aws ec2 describe-route-tables \
  --filters Name=association.subnet-id,Values=subnet-0app0example \
  --query 'RouteTables[].{Id:RouteTableId,Routes:Routes[].{Dest:DestinationCidrBlock,Target:GatewayId,Nat:NatGatewayId,State:State}}'
```

The output should show a `0.0.0.0/0` route with a `NatGatewayId` for the application tier. If the route shows an `igw-` target, the application subnet is public, and the instances must not run there.

Next, create the NAT gateway in the public subnet, using an Elastic IP allocation. The allocation ID and subnet ID below are placeholders.

```bash
aws ec2 create-nat-gateway \
  --subnet-id subnet-0public0example \
  --allocation-id eipalloc-0example

aws ec2 describe-nat-gateways \
  --filter Name=state,Values=available \
  --query 'NatGateways[].{Id:NatGatewayId,Subnet:SubnetId,State:State}'
```

Then point the application route table at the NAT gateway. The route replaces nothing else, so the local VPC route still carries traffic inside the VPC.

```bash
aws ec2 create-route \
  --route-table-id rtb-0app0example \
  --destination-cidr-block 0.0.0.0/0 \
  --nat-gateway-id nat-0example
```

Finally, open the database port only from the application tier. A security group rule that names the application security group is more precise than an IP range, because the tier can scale without an update.

```bash
aws ec2 authorize-security-group-ingress \
  --group-id sg-0db0example \
  --protocol tcp --port 5432 \
  --source-group sg-0app0example
```

Test from an application instance with a connection to the payment API and to the database. If the outbound call works but the response never arrives, check the network ACL on the subnet for the ephemeral return ports before you change the security group, because the security group is stateful and the network ACL is not.

:::warning Common pitfalls
- **Calling a subnet public because of its name.** The route table decides. A public subnet has a route to an internet gateway.
- **Forgetting the Elastic IP on a public NAT gateway.** The NAT gateway needs one at creation.
- **Adding a NAT gateway to a route table in the wrong subnet.** The NAT gateway must be in a public subnet, and the private subnet routes to it.
- **Writing inbound and outbound network ACL rules as if they were stateful.** Return traffic needs its own rule.
- **Opening a security group to 0.0.0.0/0 for a tier that only needs another tier.** Reference the source security group instead.
- **Assuming a network ACL allows or denies traffic without reading its rules.** Evaluate the rules in number order, starting with the lowest number, and check the association of the subnet.
:::

:::exam-lens Exam focus
- Decide public or private from the route table, not the subnet name.
- Choose the right gateway: internet gateway for public subnets, NAT gateway for private IPv4 outbound, egress-only internet gateway for private IPv6 outbound.
- Explain why a security group is stateful and a network ACL is stateless, and fix a connection that works in one direction only.
- Explain that a public NAT gateway requires an Elastic IP address.
- Troubleshoot an unhealthy target by checking the route table association, the security group, and the network ACL in that order.
:::

:::predict The application subnet has a default route to a NAT gateway and its security group permits the payment API connection. Requests leave, but replies time out. The subnet network ACL allows inbound HTTPS only and has no ephemeral return range. What is the strongest next check?
Review the stateless network ACL return path and the relevant ephemeral destination ports, then add only the required scoped rule through change control. The security group tracks connection state, but the network ACL does not. The route and outbound security group evidence make a missing return rule a stronger explanation than changing the NAT route or opening the application to unsolicited inbound traffic.
:::

## Summary

- A subnet is public when its route table sends traffic to an internet gateway. Private subnets route outbound traffic to a NAT gateway.
- A public NAT gateway needs an Elastic IP address. An egress-only internet gateway handles outbound IPv6.
- Security groups are stateful and allow only. Network ACLs are stateless, ordered, and apply to subnets.
- Return traffic through a network ACL needs its own rule.
- Reference source security groups for tier-to-tier access.
