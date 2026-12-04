---
id: saa-l-1.2
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.2]
lang: en
title: "Secure VPC design: subnets, security groups, network ACLs, NAT and endpoints"
summary: "Design VPC architectures with public and private subnets, security groups, network ACLs, NAT gateways and VPC endpoints."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-security-groups.html
    title: "Control traffic with security groups"
    checked: 2026-11-23
    expect: ["security group", "stateful"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-network-acls.html
    title: "Control subnet traffic with network ACLs"
    checked: 2026-11-23
    expect: ["network acl", "stateless"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-nat-gateway.html
    title: "NAT gateways"
    checked: 2026-11-23
    expect: ["nat gateway"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-endpoints.html
    title: "AWS PrivateLink and VPC endpoints"
    checked: 2026-11-23
    expect: ["endpoint"]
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

A healthcare startup runs a three-tier web application: a public website, an application tier and a PostgreSQL database. A penetration test found that the database subnet has a route to the internet gateway, the application servers have public IPs, and the instances reach S3 through the public internet. You must redesign the network so that only the load balancer is reachable from the internet and traffic to AWS services stays on the AWS network.

## What you need to know

### VPC building blocks

A **VPC** is a private network in one Region with a CIDR range. A **subnet** lives in one Availability Zone. A subnet is **public** when its route table has a route to an **internet gateway** and the instances have public addresses. A subnet is **private** when it has no such route. A **route table** decides where traffic for each destination goes: `local` for the VPC range, `0.0.0.0/0` to the internet gateway or to a NAT gateway, and routes to peering, Transit Gateway or VPN. The most specific route wins.

A common pattern is three tiers in at least two AZs: public subnets for load balancers and NAT gateways, private application subnets, and private data subnets with no internet route at all.

### Security groups

A security group is a virtual firewall attached to a network interface (so, to an instance, a load balancer, an RDS database or a Lambda function in a VPC). Properties to know:

- It is **stateful**: if the request is allowed in, the response is allowed out regardless of outbound rules.
- It only has **allow** rules. There is no deny rule.
- The default for a new group: no inbound rules, all outbound allowed.
- Rules can reference another security group as the source. This is the preferred way to chain tiers: the database group allows port 5432 from the application group, not from an IP range.
- All rules are evaluated together, and changes apply immediately.

### Network ACLs

A network ACL is a stateless filter at the subnet boundary. It has numbered **allow and deny** rules evaluated in order, lowest number first, and the first match wins. Because it is stateless, return traffic must be allowed explicitly, including ephemeral ports (1024 to 65535 for many clients). The default network ACL allows all traffic. Use NACLs as a coarse extra layer, for example to deny a known bad CIDR range, and rely on security groups for fine control.

| Feature | Security group | Network ACL |
|---|---|---|
| Level | Network interface (instance) | Subnet |
| State | Stateful | Stateless |
| Rules | Allow only | Allow and deny |
| Evaluation | All rules together | In number order, first match |
| Applies to | Only resources it is attached to | All resources in the subnet |

### NAT gateways

Instances in private subnets sometimes need outbound internet access for patches or APIs. A **NAT gateway** in a public subnet lets them start outbound connections while blocking inbound connections from the internet. It is a managed, zonal resource that scales automatically. For resilience you create one per AZ and route each private subnet to the NAT gateway in its own AZ. A NAT gateway can be public (with an Elastic IP) or private (for translating between private networks). For IPv6, an **egress-only internet gateway** gives outbound-only access.

### VPC endpoints

An endpoint lets resources in a VPC reach an AWS service without traversing the internet, a NAT gateway or a VPN.

- **Gateway endpoints** support Amazon S3 and DynamoDB. They are targets in route tables, they are free, and you can restrict them with an endpoint policy.
- **Interface endpoints** (AWS PrivateLink) create elastic network interfaces with private IPs in your subnets for many services and for services published by other accounts or vendors. They have hourly and data charges and are protected by security groups.

A bucket policy can require that requests arrive through a specific endpoint with the `aws:SourceVpce` condition, which closes access from anywhere else.

### Segmentation strategy

Place only what must be public in public subnets, which is normally load balancers, NAT gateways and bastion alternatives. Prefer AWS Systems Manager Session Manager over inbound SSH, since it needs no open port and logs sessions. Put databases in subnets with no route to the internet. Use separate VPCs or accounts for production and non-production.

## How it works in practice

Design for the healthcare application, two AZs, VPC `10.0.0.0/16`:

| Subnet tier | CIDRs | Route to internet |
|---|---|---|
| Public (ALB, NAT) | 10.0.0.0/24, 10.0.1.0/24 | Internet gateway |
| App (private) | 10.0.10.0/24, 10.0.11.0/24 | NAT gateway in same AZ |
| Data (private) | 10.0.20.0/24, 10.0.21.0/24 | None |

Security group chain:

1. `sg-alb`: inbound 443 from `0.0.0.0/0`.
2. `sg-app`: inbound 8080 from `sg-alb` only.
3. `sg-db`: inbound 5432 from `sg-app` only.

Create a gateway endpoint for S3 so instances stop using the NAT gateway for S3:

```bash
aws ec2 create-vpc-endpoint \
  --vpc-id vpc-0abc1234 \
  --service-name com.amazonaws.eu-west-1.s3 \
  --route-table-ids rtb-0app1 rtb-0app2
```

Then verify with the route table that a prefix list route to `vpce-...` exists. Remove the public IPs from the app tier, delete the internet route from the data subnets, and test the application again. VPC Reachability Analyzer can confirm that a path from the internet to the database does not exist.

## Common pitfalls

- **Opening the database to a CIDR instead of a security group.** IPs change, group references do not.
- **Putting a NAT gateway in a private subnet.** It must sit in a public subnet with a route to the internet gateway.
- **Single NAT gateway for all AZs.** An AZ outage then cuts outbound access for the others. It is cheaper but weaker.
- **Forgetting ephemeral ports in a NACL.** Stateless rules need return traffic rules.
- **Using interface endpoints for S3 when a gateway endpoint is enough.** The gateway endpoint is free.
- **Public IPs on private-tier instances.** They are exposed whenever a route or rule changes.

## Exam focus

- Decide public versus private subnets and where each component belongs.
- Choose between security group and NACL for a requirement (deny a specific IP range points to NACL).
- Choose a NAT gateway for outbound-only access and endpoints to keep AWS service traffic private.
- Choose gateway endpoints for S3 and DynamoDB, interface endpoints for the other services and PrivateLink.
- Chain security groups by reference across tiers.

## Summary

- Subnets are public only when routed to an internet gateway. Data tiers should have no internet route.
- Security groups are stateful allow lists attached to interfaces. NACLs are stateless allow and deny lists on subnets.
- NAT gateways give private subnets outbound access, one per AZ for resilience.
- Gateway endpoints (S3, DynamoDB) are free. Interface endpoints use PrivateLink.
- Reference security groups from each other to model tiers.
- Use Session Manager rather than open management ports.
