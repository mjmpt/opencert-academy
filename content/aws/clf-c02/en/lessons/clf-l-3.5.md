---
id: clf-l-3.5
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.5]
lang: en
title: "Networking on AWS: VPC, subnets, security groups, network ACLs and Route 53"
summary: "How a VPC is laid out, how traffic reaches public and private subnets, the difference between stateful security groups and stateless network ACLs, and how DNS and edge services route users."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/what-is-amazon-vpc.html
    title: "What is Amazon VPC? (AWS documentation)"
    checked: 2026-11-24
    expect: ["subnet", "internet gateway"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-security-groups.html
    title: "Control traffic to your AWS resources using security groups (AWS documentation)"
    checked: 2026-11-24
    expect: ["stateful"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-network-acls.html
    title: "Control subnet traffic with network access control lists (AWS documentation)"
    checked: 2026-11-24
    expect: ["stateless"]
  - url: https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/Welcome.html
    title: "What is Amazon Route 53? (AWS documentation)"
    checked: 2026-11-24
    expect: ["DNS", "health checking"]
  - url: https://docs.aws.amazon.com/global-accelerator/latest/dg/what-is-global-accelerator.html
    title: "What is AWS Global Accelerator? (AWS documentation)"
    checked: 2026-11-24
    expect: ["static IP addresses"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A SaaS company is moving its customer portal to AWS. The web servers must be reachable from the internet through a load balancer. The database must never be reachable from the internet. The database servers still need to download operating system patches. The security team also wants to block one hostile IP range from the whole web subnet after an attack last month, and the product team wants customers to reach the portal at `portal.example.com` with automatic failover if the main site is down. The network engineer draws the design before the build ticket starts.

## What you need to know

### Amazon VPC

A **virtual private cloud (VPC)** is a logically isolated virtual network in one Region, with an IP address range you choose, such as `10.0.0.0/16`. Inside it you create **subnets**, each with part of the range. **Each subnet lives in exactly one Availability Zone**, so a highly available design uses subnets in at least two AZs.

| Component | Role |
|---|---|
| **Subnet** | A range of IP addresses in one AZ where you place resources |
| **Route table** | Rules that decide where traffic from a subnet goes |
| **Internet gateway** | Connects the VPC to the internet in both directions |
| **NAT gateway** | Lets instances in private subnets start outbound connections to the internet, while blocking connections started from outside |
| **VPC endpoint** | Private connection from the VPC to AWS services such as S3, without crossing the internet |

### Public and private subnets

- A **public subnet** has a route to an internet gateway. Load balancers and bastion hosts go here.
- A **private subnet** has no route to an internet gateway. Application servers and databases go here. If they need outbound access, for example to download patches, their route table sends internet traffic to a NAT gateway in a public subnet.

### Security groups and network ACLs

| | Security group | Network ACL |
|---|---|---|
| Applies to | Instance or network interface | Subnet |
| State | **Stateful**: return traffic is allowed automatically | **Stateless**: return traffic needs its own rule |
| Rules | Allow rules only | Allow and deny rules |
| Evaluation | All rules evaluated together | Rules evaluated in number order, first match wins |
| Default | New group: no inbound allowed, all outbound allowed | Default ACL allows all traffic in and out |
| Typical use | "Database accepts 5432 only from the web security group" | "Deny 203.0.113.0/24 for the whole subnet" |

Security groups are the main control. Network ACLs add a subnet-wide layer, for example to deny an address range, which security groups cannot do because they have no deny rules.

### Connecting networks

- **VPC peering** connects two VPCs privately. Peering is not transitive: if A peers with B and B with C, A cannot reach C through B.
- **AWS Transit Gateway** acts as a hub that connects many VPCs and on-premises networks.
- **AWS Site-to-Site VPN** and **AWS Direct Connect** connect a datacenter or office to AWS, covered in the deployment lesson.
- **AWS PrivateLink** exposes a service privately to other VPCs.

### DNS and edge networking

- **Amazon Route 53** is a highly available DNS service. It registers domain names, answers DNS queries and runs **health checks**. Routing policies include simple, weighted, latency-based, failover and geolocation.
- **Amazon CloudFront** is the content delivery network that caches content at edge locations.
- **AWS Global Accelerator** gives your application two **static IP addresses** and sends user traffic over the AWS global network to the nearest healthy endpoint. It helps non-HTTP applications and users who need fixed IP addresses.

| Service | Works at | Best for |
|---|---|---|
| Route 53 | DNS | Names, health-based failover, latency routing |
| CloudFront | HTTP caching at the edge | Static and dynamic web content close to users |
| Global Accelerator | Network layer, static anycast IPs | Fast failover across Regions, TCP or UDP apps |

## How it works in practice

The network engineer documents the layout.

```text
VPC portal-prod  10.0.0.0/16  eu-west-1

Subnet            AZ          CIDR          Route 0.0.0.0/0 to   Holds
public-a          eu-west-1a  10.0.0.0/24   internet gateway     ALB, NAT gateway
public-b          eu-west-1b  10.0.1.0/24   internet gateway     ALB
app-a             eu-west-1a  10.0.10.0/24  NAT gateway          web servers
app-b             eu-west-1b  10.0.11.0/24  NAT gateway          web servers
db-a              eu-west-1a  10.0.20.0/24  none                 database primary
db-b              eu-west-1b  10.0.21.0/24  none                 database standby

Security groups
  sg-alb   inbound 443 from 0.0.0.0/0
  sg-web   inbound 8080 from sg-alb only
  sg-db    inbound 5432 from sg-web only
Network ACL on public subnets
  rule 90  deny all from 203.0.113.0/24
  rule 100 allow all (default behavior kept)
```

### Why the database is safe

The database subnets have no route to the internet, so nothing on the internet can reach them. Even inside the VPC, the database security group accepts port 5432 only from instances in the web security group. Two independent layers protect it. The web servers in app subnets download patches through the NAT gateway, but nobody outside can start a connection to them.

### Blocking the hostile range

Security groups cannot deny, so the engineer adds rule 90 to the network ACL of the public subnets. Because ACL rules are evaluated in order, the deny at 90 applies before the allow at 100.

### DNS with failover

In Route 53 the engineer creates a failover record for `portal.example.com`. The primary points to the load balancer in eu-west-1 with a health check; the secondary points to a static maintenance page in another Region. If the health check fails, Route 53 answers with the secondary.

```text
aws ec2 describe-route-tables --filters Name=vpc-id,Values=vpc-0abc123 --query "RouteTables[].Routes[]"
```

The engineer runs this after the build to confirm that only public subnets route to the internet gateway.

## Common pitfalls

- **Putting a database in a public subnet "for convenience".** Use private subnets and security group references.
- **Expecting a security group to deny an IP range.** Security groups only allow; use a network ACL to deny.
- **Forgetting return traffic in a network ACL.** ACLs are stateless; allow the ephemeral port range for replies.
- **Thinking a NAT gateway lets the internet reach private instances.** It allows outbound connections only.
- **Assuming VPC peering is transitive.** Use Transit Gateway for hub-style connections between many VPCs.

## Exam focus

- Describe a VPC, subnets, route tables, internet gateways and NAT gateways.
- Tell security groups (stateful, instance level, allow only) from network ACLs (stateless, subnet level, allow and deny).
- Place resources in public or private subnets correctly.
- Know Route 53 for DNS, domain registration and health-based routing.
- Choose CloudFront or Global Accelerator for edge delivery and fast global routing.

## Summary

- A VPC is your isolated network in a Region; each subnet sits in one Availability Zone.
- Public subnets route to an internet gateway; private subnets use a NAT gateway for outbound access only.
- Security groups are stateful allow-only firewalls on instances; network ACLs are stateless subnet rules with deny.
- VPC peering links two VPCs; Transit Gateway links many networks through a hub.
- Route 53 handles DNS and failover; CloudFront caches at the edge; Global Accelerator gives static IPs over the AWS network.
