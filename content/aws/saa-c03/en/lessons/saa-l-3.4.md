---
id: saa-l-3.4
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.4]
lang: en
title: "Network architecture design: VPC layout, IP addressing, routing, peering and Transit Gateway"
summary: "Plan VPC CIDR ranges and subnet tiers, and connect many VPCs with peering, Transit Gateway and shared services."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-cidr-blocks.html
    title: "VPC CIDR blocks"
    checked: 2026-11-23
    expect: ["cidr"]
  - url: https://docs.aws.amazon.com/vpc/latest/peering/what-is-vpc-peering.html
    title: "What is VPC peering?"
    checked: 2026-11-23
    expect: ["peering"]
  - url: https://docs.aws.amazon.com/vpc/latest/tgw/what-is-transit-gateway.html
    title: "What is a transit gateway?"
    checked: 2026-11-23
    expect: ["transit gateway"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/VPC_Route_Tables.html
    title: "Configure route tables"
    checked: 2026-11-23
    expect: ["route table"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A retailer expands from one AWS account to twelve, and each team created its own VPC with the same 10.0.0.0/16 range. Now the shared services team cannot connect the VPCs, because overlapping addresses cannot be routed. Meanwhile, the on-premises network must reach all the VPCs, and a quick peering mesh would need dozens of connections. You are asked to create an addressing plan and a topology that scales to fifty VPCs.

## What you need to know

### VPC addressing

A VPC has an IPv4 CIDR block between /16 and /28 (and can have secondary CIDR blocks), plus an optional IPv6 block. Subnets take a part of the VPC range and live in one AZ. AWS reserves five IP addresses in each subnet (the first four and the last), so a /24 has 251 usable addresses. Planning rules:

- **Do not overlap** ranges between VPCs or with on-premises networks that you will connect. Use private ranges of RFC 1918: 10.0.0.0/8, 172.16.0.0/12 and 192.168.0.0/16.
- Plan for growth: allocate larger blocks than needed (a /16 per VPC, /20 or /24 per subnet) and reserve ranges per account and Region in a central IP address management plan. **Amazon VPC IP Address Manager (IPAM)** tracks and allocates CIDRs across accounts and Regions.
- Use **separate subnets per tier and AZ**: public, application, data, and sometimes endpoint and management subnets. Size subnets for the number of ENIs, because services such as Lambda in a VPC, EKS pods and interface endpoints consume addresses.
- Consider IPv6: dual-stack VPCs avoid NAT for outbound IPv6 using an egress-only internet gateway.

### Routing

Each subnet is associated with a route table. The `local` route is automatic. Add routes to an internet gateway, NAT gateway, VPC peering connection, transit gateway, virtual private gateway, VPC endpoint or network interface. The **longest prefix match** wins. Routes are not transitive for peering: if A peers with B and B with C, A cannot reach C through B. Edge associations and gateway route tables allow inspection appliances to sit in the path.

### VPC peering

A **VPC peering connection** is a one-to-one private link between two VPCs, in the same or different accounts and Regions. Traffic stays on the AWS network with no gateway or bandwidth bottleneck, and same-Region peering has no hourly fee (data transfer charges apply across AZs and Regions). Limits: no overlapping CIDRs, no transitive routing, no edge-to-edge routing through the peer's VPN or internet gateway, and each side needs routes and security group rules. Peering suits a small number of VPCs. With N VPCs a full mesh needs N(N-1)/2 connections, which becomes unmanageable (50 VPCs would need 1,225).

### AWS Transit Gateway

A **transit gateway** is a regional hub that connects VPCs, VPN connections and Direct Connect gateways, in a hub-and-spoke model. Each VPC creates one **attachment**. Routing is controlled through **transit gateway route tables**, which allow segmentation, for example separating production from development or forcing traffic through an inspection VPC. Properties:

- Transitive routing between attachments, if the route tables allow it.
- Supports **inter-Region peering** between transit gateways, and multicast.
- Shared across accounts with AWS RAM.
- Charges per attachment hour and per GB processed.
- Scales to thousands of VPCs, with high bandwidth per VPC attachment (with a per-attachment limit).

| Feature | VPC peering | Transit Gateway |
|---|---|---|
| Topology | One-to-one | Hub and spoke |
| Transitive | No | Yes, by route table |
| Scale | Few VPCs | Hundreds or thousands |
| Cost | Data transfer only (same Region) | Hourly attachment plus data processing |
| Central inspection | Hard | Natural |
| Bandwidth | No gateway limit | Per-attachment limit |

### Other connection patterns

**AWS PrivateLink** exposes a service from one VPC to others as an interface endpoint without exposing the whole network, with no CIDR overlap concerns. It suits SaaS and shared services consumed by many accounts. **AWS Cloud WAN** manages global networks across Regions with a policy. A **shared VPC** (RAM sharing of subnets) lets many accounts use one VPC, avoiding routing between them. **Network Firewall** and **Gateway Load Balancer** insert inspection into a central VPC.

### Placement of resources

Place resources where they meet latency, compliance and cost goals: close to users, in a Region that meets data residency, in subnets of the right tier and in the same AZ as chatty partners to reduce cross-AZ transfer when resilience allows.

## How it works in practice

Repair the retailer's network:

1. Adopt an IPAM pool of 10.0.0.0/8 with allocations of /16 per VPC. Plan: production 10.16.0.0/12 and development 10.32.0.0/12, on-premises 10.0.0.0/16.
2. Re-address the VPCs that overlap (a rebuild, since a primary CIDR cannot be changed). Use secondary CIDRs only for growth.
3. Create a transit gateway in the main Region and share it with the organization through RAM.
4. Attach every VPC and the Site-to-Site VPN or Direct Connect gateway. Create two route tables: `prod` and `dev`. Associate attachments, and propagate routes so prod reaches shared services and on-premises but not dev.
5. In each VPC, add a route for 10.0.0.0/8 to the transit gateway in every private subnet route table.

```bash
aws ec2 create-transit-gateway --description "org-hub" --options AmazonSideAsn=64512,DefaultRouteTableAssociation=disable,DefaultRouteTablePropagation=disable
aws ec2 create-transit-gateway-vpc-attachment --transit-gateway-id tgw-0abc --vpc-id vpc-0111 --subnet-ids subnet-0a subnet-0b
aws ec2 create-route --route-table-id rtb-0app1 --destination-cidr-block 10.0.0.0/8 --transit-gateway-id tgw-0abc
```

Subnet math: a /24 gives 256 addresses, minus 5 reserved, so 251 usable. A /20 gives 4,096, so 4,091 usable.

## Common pitfalls

- **Overlapping CIDRs.** They block peering, VPN and Transit Gateway connections. Plan centrally.
- **Expecting peering to be transitive.** Use Transit Gateway or a direct peering.
- **Forgetting routes on both sides.** A peering or attachment alone does nothing without routes and security group rules.
- **Undersized subnets.** Pods, endpoints and Lambda ENIs consume addresses.
- **One flat route table for everything.** Use separate transit gateway route tables to enforce segmentation.
- **Ignoring data processing charges on Transit Gateway.** Heavy east-west traffic can be cheaper over peering.

## Exam focus

- Build a CIDR plan that avoids overlap and leaves room to grow.
- Choose VPC peering for a few VPCs and Transit Gateway for many, hybrid and segmented networks.
- Use PrivateLink to share a service without full network connectivity.
- Determine subnet tiers and resource placement for latency and compliance.
- Design routing that scales as the number of VPCs grows.

## Summary

- Plan non-overlapping CIDRs centrally. AWS reserves five addresses per subnet.
- Route tables decide traffic paths. The longest prefix wins.
- Peering is simple, one-to-one and non-transitive.
- Transit Gateway is the scalable, transitive hub with route table segmentation.
- PrivateLink exposes only a service, not the network.
- Shared VPCs and Cloud WAN simplify multi-account and global networks.
