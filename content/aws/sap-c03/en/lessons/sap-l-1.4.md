---
id: sap-l-1.4
exam: sap-c03
exam_version: "exam guide for SAP-C03 (no version number or date shown on the guide pages read)"
objective_ids: [sap-1.4]
lang: en
title: "Designing VPC network architecture: CIDR, subnets and routing"
summary: "A subnet is public only when its route table reaches an internet gateway. Repeatable per zone CIDR carving prevents growth and overlap failures. NAT gateways are zonal, so private tiers need one per zone used. Data tiers belong on routes with no internet path at all. Route tables, not names, decide where traffic actually goes."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/what-is-amazon-vpc.html
    title: "What is Amazon VPC (AWS)"
    checked: 2026-12-10
    expect: ["virtual private cloud", "amazon vpc"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/configure-subnets.html
    title: "Configure subnets (Amazon VPC)"
    checked: 2026-12-10
    expect: ["subnet"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-nat-gateway.html
    title: "NAT gateways (Amazon VPC)"
    checked: 2026-12-10
    expect: ["nat gateway"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/solutions-architect-professional-03/solutions-architect-professional-03.html
    title: "AWS Certified Solutions Architect Professional (SAP-C03) exam guide (AWS)"
    checked: 2026-12-10
    expect: ["aws certified solutions architect", "sap-c03"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A company launches its first production VPC with one large subnet in one Availability Zone. A database sits in the same subnet as the web servers, an administrator opens SSH to the world to reach an instance, and a failed posting run later shows the database was never reachable from the next tier. You need a VPC design with planned address space, separated subnets per tier and zone, and routing that expresses the intended traffic paths.
:::

## What you need to know

### Address planning before anything is built

A VPC CIDR block defines the private IPv4 range for the virtual network. Professional designs allocate a CIDR that leaves room to grow, such as a /16 for a production VPC, then carve per Availability Zone and per tier ranges so future subnets never force renumbering. Carving by zone keeps the pattern repeatable: each zone receives the same tier ranges, which makes templates and route tables uniform. If hybrid connectivity or peering is planned, the chosen ranges must not overlap on premises ranges or other VPCs, because overlapping CIDRs cannot be routed between. IPv6 can be allocated alongside IPv4, and dual stack choices affect security groups, load balancer listeners and DNS, so they belong in the addressing plan rather than as a later toggle.

Subnet size balances usable addresses against waste and future growth. A subnet must reside in one Availability Zone, and AWS reserves several addresses in each subnet for network functions, so very small subnets hold fewer usable hosts than the CIDR math suggests. Public and private are properties of routing, not of the subnet label: a public subnet routes to an internet gateway, a private subnet does not. The exam repeatedly tests this point with a subnet that has a public IP assigned to instances but no route to an internet gateway. Naming must follow routing truth, because operators trust names during incidents.

### Tiered subnets across Availability Zones

A standard three tier pattern places a public tier for load balancers and NAT gateways, a private application tier for servers, and a private data tier for databases, repeated in at least two Availability Zones. The load balancer sits in public subnets so internet clients can reach it. Application instances sit in private subnets with no direct internet route, and they reach the internet outbound through NAT gateways placed in public subnets. Databases sit in the data tier with no internet route at all, reachable only from the application tier security group. Multi AZ placement of each tier gives the design its zone failure tolerance.

Route tables are the enforcement of that pattern. Each subnet associates with a route table, the local route covers traffic inside the VPC, and additional routes send internet bound traffic to the internet gateway or to a NAT gateway in the same zone. Databases and application servers in the same zone should use the NAT gateway in their own zone, otherwise a zone failure forces cross zone traffic through a surviving NAT and adds latency and failure coupling. Managed services decide some placement for you: an RDS DB subnet group selects subnets across zones, and a load balancer requires at least one subnet per zone it serves. The design task is to give those managed constructs correct subnets to choose from.

### Gateways and the paths they create

An internet gateway attaches to the VPC and serves public subnets, allowing instances with public addresses to communicate with the internet in both directions. A NAT gateway serves private subnets with outbound only internet access for patching and package downloads, translating addresses so replies return without exposing the instance inbound. NAT gateways are zonal resources with an elastic IP, so high availability means one per zone in use. Egress only internet gateways serve IPv6 only private subnets with outbound connections. Virtual private gateways and transit gateways attach hybrid and inter VPC paths, covered in later lessons, while VPC endpoints provide private paths to AWS services without any gateway traversal.

Failure and cost follow the gateway design. A single NAT gateway shared by all zones saves hourly cost and creates a single point of failure plus cross zone data transfer charges. A single internet gateway is a VPC level construct and is not a zone failure point in the same way. Route table mistakes are silent: a missing route produces timeouts with no error message, so designs should be verified with route table inspection and flow logs rather than assumed from names. The exam expects candidates to trace a packet from a private subnet through its route table to its target and to spot a route that points at a gateway in the wrong zone or at a target that was deleted.

## How it works in practice

Build the VPC pattern zone by zone. The command block creates the VPC, one public and one private subnet, the internet gateway attachment, and the public route table association.

```bash
aws ec2 create-vpc --cidr-block 10.40.0.0/16 --region us-east-1
aws ec2 create-subnet --vpc-id vpc-0123456789abcdef0 --cidr-block 10.40.1.0/24 --availability-zone us-east-1a --region us-east-1
aws ec2 create-subnet --vpc-id vpc-0123456789abcdef0 --cidr-block 10.40.11.0/24 --availability-zone us-east-1a --region us-east-1
aws ec2 create-internet-gateway --region us-east-1
aws ec2 attach-internet-gateway --vpc-id vpc-0123456789abcdef0 --internet-gateway-id igw-0123456789abcdef0 --region us-east-1
```

Step 1: reserve a /16 for production and carve a /20 style block per zone with tier ranges inside it, leaving spare ranges for future tiers. Record the plan where every network change references it, because ad hoc subnet requests are how overlaps are born.

Step 2: create public, application and data subnets in two zones following the carved plan. Create one route table per tier per zone. The public tables route 0.0.0.0/0 to the internet gateway. The private tables route 0.0.0.0/0 to the NAT gateway in their own zone. The data tier has no default route.

Step 3: place NAT gateways in the public subnet of each zone, place the load balancer across the public subnets, application instances across the application subnets, and the database subnet group across the data subnets. Remove any direct internet path from the application and data tiers.

Step 4: verify by tracing. From an application instance, confirm outbound internet works through its zone NAT, inbound initiation fails, and the database is reachable on its port from the application security group only. Enable VPC Flow Logs during verification so the evidence is a record, not a memory.

### Comparison

| Subnet type | Default route | Typical occupants |
| --- | --- | --- |
| Public | 0.0.0.0/0 to the internet gateway | Load balancers, NAT gateways, bastion hosts |
| Private application | 0.0.0.0/0 to the NAT gateway in the same zone | Application servers and workers |
| Private data | No default route | Databases, caches and data stores |
| Public by name only | No internet gateway route | A design error: instances get no internet path |
| Isolated | No internet or NAT route | Sensitive data tiers with endpoint access only |

### Worked review: trace the route and the permission as separate controls

The incident combines a topology defect with an access-control defect. A database sharing a subnet with web servers has no clear tier boundary, and a public SSH rule exposes an administrative path even if the instance was intended to be private. Rebuild the address plan first, reserve non-overlapping ranges for each tier and Availability Zone, and record the allocation so later teams do not create an accidental overlap. Give public load-balancer subnets, private application subnets, and isolated data subnets distinct route tables. A private application tier can use a same-zone NAT gateway for necessary outbound updates without accepting new inbound internet connections; a data subnet need not have a default route. Separately, use security-group references so the database port accepts traffic from the application group only. Trace the expected paths from each tier and verify both permitted and denied flows. A route can make a destination reachable, but it does not replace a security-group rule; likewise, a restrictive security group cannot create a missing route. Document both controls and their evidence in the change record.

:::predict The first VPC has one subnet in one Availability Zone, the database shares it with web hosts, and SSH is open from 0.0.0.0/0; what should the replacement design establish?
Plan non-overlapping tier ranges across at least two Availability Zones, put the load balancer in public subnets, applications in private subnets, and data in isolated subnets. Restrict database ingress to the application security group and remove public SSH; verify routes and security-group behavior separately.
:::

```oca-lab
{
  "id": "sap-c03-tiered-vpc-route-review",
  "type": "branch",
  "title": "Repair the production VPC tiers and verify their paths",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A production VPC has one subnet, the database sits beside web hosts, and SSH is open to the world. What is the first change plan?",
      "choices": [
        {
          "label": "Move the database to a new subnet in the same zone and leave the existing address plan implicit.",
          "verdict": "avoid",
          "outcome": "The database gains some separation, but the one-zone layout and undocumented ranges remain unresolved.",
          "explain": "A partial subnet move does not meet the stated multi-zone resilience or prevent future overlap. Record the address allocation and tier plan before deployment."
        },
        {
          "label": "Allocate non-overlapping ranges for public, application, and data tiers across multiple Availability Zones, then map route tables per tier.",
          "verdict": "best",
          "outcome": "The change begins with an explicit resilient layout and gives each tier a route policy that can be reviewed.",
          "explain": "Address planning and tier separation establish the topology before routes and workloads are moved. Separate zones address a single-zone failure in the current design.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "After the tiered layout is built, the application must reach the database while direct internet initiation must fail. What evidence should close the change?",
      "choices": [
        {
          "label": "Confirm that the database has no public IP, then declare it isolated without checking routes or security groups.",
          "verdict": "avoid",
          "outcome": "A missing public address alone does not establish that the database is unreachable from unintended VPC sources.",
          "explain": "The ticket requires a verified application-only path. Inspect route tables and database security-group ingress, then test permitted and denied flows."
        },
        {
          "label": "Trace the route tables and test database ingress from the application security group, then confirm public initiation and direct database access are denied.",
          "verdict": "best",
          "outcome": "The review demonstrates the intended path and the boundaries that must remain closed.",
          "explain": "Route tables determine paths, while security groups control allowed traffic. Test both separately so a reachable route is not mistaken for authorization."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Naming a subnet public because instances receive public IPs, while its route table has no internet gateway route.
- Sharing one NAT gateway across zones, which adds a failure point and cross zone transfer cost.
- Choosing tiny subnet ranges with no growth room, forcing renumbering when tiers expand.
- Placing the database in the application subnet because direct access feels convenient.
- Carving CIDRs that overlap on premises ranges, which blocks hybrid routing later.
:::

:::exam-lens Exam focus
- Plan CIDR space per zone and tier before creating subnets, with growth room and no overlaps.
- Define public and private by routing, and repeat tiers across at least two Availability Zones.
- Give each private subnet a NAT gateway in its own zone for outbound access.
- Keep data tiers without internet routes and reachable only from the application tier.
- Verify designs by tracing routes and reading flow logs, not by trusting subnet names.
:::

## Summary

- A subnet is public only when its route table reaches an internet gateway.
- Repeatable per zone CIDR carving prevents growth and overlap failures.
- NAT gateways are zonal, so private tiers need one per zone used.
- Data tiers belong on routes with no internet path at all.
- Route tables, not names, decide where traffic actually goes.
