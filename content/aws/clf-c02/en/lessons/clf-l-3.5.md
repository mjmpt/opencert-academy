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
  - url: https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-vpcs.html
    title: "describe-vpcs (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["Describes your VPCs", "VpcId"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief SaaS Portal VPC Architecture Design
A SaaS company is building its production VPC in `eu-west-1` with four firm rules: customers reach `portal.example.com` with automated DNS failover, a hostile IP range (`203.0.113.0/24`) must be explicitly blocked at the subnet perimeter, web servers sit privately while downloading OS patches outbound, and the PostgreSQL database has zero internet exposure. Layering **Route 53**, **Public/Private Subnets**, **NAT Gateway**, **Network ACLs**, and **Security Groups** satisfies every requirement cleanly.
:::

## Tracing traffic through an Amazon VPC architecture

An **Amazon VPC** spans a single **AWS Region** with a chosen CIDR block (such as `10.0.0.0/16`), divided into **subnets** where **each subnet lives inside exactly one Availability Zone**.

```oca-walkthrough
{
  "id": "clf-l-3-5-vpc-traffic-flow",
  "mode": "flow",
  "platform": "Amazon VPC Multi-Tier Networking",
  "title": "How Route 53, IGW, Network ACLs, Security Groups, and NAT Gateway protect a 3-tier app",
  "caption": "Route 53 resolves the hostname to the configured public ALB. The Internet Gateway carries public traffic, Network ACLs filter at subnet boundaries, and stateful Security Groups constrain access from ALB to application to database. Private servers can initiate outbound connections through the NAT Gateway.",
  "trademark": "Original OpenCert Academy architectural diagram based on AWS documentation. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with or endorsed by Amazon Web Services.",
  "nodes": [
    { "id": "r53", "role": "Global DNS", "label": "Route 53 + IGW" },
    { "id": "pub", "role": "Public Subnet", "label": "NACL + ALB + NAT GW" },
    { "id": "app", "role": "Private Subnet", "label": "App Tier (SG Allow ALB)" },
    { "id": "db", "role": "Isolated Subnet", "label": "DB Tier (Port 5432 Only)" }
  ],
  "edges": [
    { "from": "r53", "to": "pub", "label": "HTTPS 443" },
    { "from": "pub", "to": "app", "label": "SG-to-SG 8080" },
    { "from": "app", "to": "db", "label": "SG-to-SG 5432" }
  ],
  "steps": [
    {
      "label": "1. Resolve portal.example.com with health-checked failover (Route 53 + IGW)",
      "note": "Route 53 returns the configured ALB DNS answer. When the primary fails its configured health evaluation, failover routing can return the secondary record. Clients connect to the public ALB through the Internet Gateway (IGW).",
      "activeNodes": ["r53"],
      "states": { "r53": "Health check = Healthy" },
      "badge": "Public subnets have a route table entry pointing 0.0.0.0/0 -> IGW"
    },
    {
      "label": "2. Explicitly deny a hostile CIDR at the subnet edge (Network ACL)",
      "note": "Because Security Groups only support Allow rules, add stateless Network ACL Rule 90 (Deny 203.0.113.0/24) ahead of Rule 100 (Allow all) on the public subnets hosting the ALB and NAT Gateway.",
      "activeNodes": ["r53", "pub"],
      "activeEdge": "r53->pub",
      "states": { "pub": "Rule 90 blocks attacker" },
      "badge": "NACLs are stateless, subnet-level, numbered, and support explicit Deny"
    },
    {
      "label": "3. Chain stateful Security Groups and route patches via NAT Gateway",
      "note": "The private application subnet has no direct route to the IGW. Its 0.0.0.0/0 route points to the NAT Gateway so hosts can initiate outbound connections, for example to fetch OS patches. The NAT Gateway does not filter traffic by purpose. sg-web allows inbound 8080 only from sg-alb.",
      "activeNodes": ["pub", "app"],
      "activeEdge": "pub->app",
      "states": { "app": "Outbound-only via NAT GW" },
      "badge": "Security Groups are stateful (return traffic allowed automatically)"
    },
    {
      "label": "4. Seal the database inside isolated private subnets",
      "note": "DB subnets have zero internet route; sg-db accepts port 5432 strictly from sg-web. Use VPC Endpoints when private subnets need S3/DynamoDB access without crossing the internet.",
      "activeNodes": ["app", "db"],
      "activeEdge": "app->db",
      "states": { "db": "Zero internet route" },
      "badge": "Defense in depth: private routing + chained Security Groups"
    }
  ]
}
```

## Security Groups versus Network ACLs (CLF-C02 must-know table)

| Feature | Security Group | Network ACL (NACL) |
|---|---|---|
| **Attaches to** | **Instance / ENI** | **Subnet** |
| **Statefulness** | **Stateful** (return traffic automatically permitted) | **Stateless** (must explicitly allow return ephemeral ports) |
| **Rule types** | **Allow rules only** (cannot explicitly deny an IP) | **Allow AND Deny rules** |
| **Evaluation order** | Evaluates **all rules** together | Evaluates in **ascending rule-number order** (first match wins) |
| **Default behavior** | New SG denies all inbound, allows all outbound | Default NACL allows all inbound and outbound |

## Inter-VPC, DNS, and Edge networking services

| Service | Scope / layer | Primary job |
|---|---|---|
| **VPC Peering** | Private 1-to-1 link between two VPCs | Low-latency private routing (**non-transitive**: A-B and B-C does not link A-C) |
| **AWS Transit Gateway** | Central regional network hub | Connects dozens/hundreds of VPCs and on-premises VPN/Direct Connect links without mesh sprawl |
| **VPC Endpoints / AWS PrivateLink** | Private AWS backbone connection | Reach S3, DynamoDB, or partner services privately without an IGW or NAT Gateway |
| **Amazon Route 53** | Global DNS & domain registrar | Domain registration, DNS routing (simple, weighted, latency, failover, geolocation), and **health checks** |
| **Amazon CloudFront** | HTTP/HTTPS CDN edge caching | Caches web/media content at edge locations close to global users |
| **AWS Global Accelerator** | Network layer (TCP/UDP) with **2 static anycast IP addresses** | Fast deterministic global routing and instant failover over the AWS backbone for non-HTTP or fixed-IP workloads |

Confirm the VPC identity and primary CIDR with one scoped read:

```bash
aws ec2 describe-vpcs \
  --vpc-ids vpc-0123456789abcdef0 \
  --query 'Vpcs[0].{Id:VpcId,Cidr:CidrBlock,State:State}' \
  --region eu-west-1 \
  --output json
```

```json
{
  "Id": "vpc-0123456789abcdef0",
  "Cidr": "10.30.0.0/16",
  "State": "available"
}
```

## Diagnose the whole path before changing a rule

The CLI example is a deliberately narrow inventory read. It confirms one VPC ID, its primary CIDR block, and its state in `eu-west-1`. It does not show which subnets exist, which route table is associated with a subnet, whether a security group allows the source, or whether DNS resolves to the intended endpoint. A VPC marked `available` can still contain an unreachable database. Do not turn this result into a claim that the portal is reachable.

For a portal timeout, follow the path from the caller to the database and collect evidence at each boundary. First confirm that `portal.example.com` resolves to the expected public endpoint and that any Route 53 health-check or failover record has the intended target. Next identify the load balancer subnet and inspect the subnet's associated route table. A public subnet needs an Internet Gateway route and an appropriate public address path for internet-originated traffic. A private application subnet commonly uses a NAT Gateway for outbound package updates, but that route does not let the internet initiate a connection to the application. The database subnet should not have a public route merely because the application needs database access.

Then test the security controls for the exact five-tuple: source address, source port, destination address, destination port, and protocol. A security group on the database ENI should allow TCP 5432 from the application security group when the design uses that chain. Security groups are stateful, so response traffic for an allowed connection is automatically tracked. A network ACL is stateless and is associated with a subnet, so its ordered inbound and outbound rules must also permit the forward and return packets. A custom ACL that allows inbound 5432 but blocks the reply path can still cause a timeout. The NACL is not a substitute for narrowing the database security group.

Use observation to distinguish likely causes. If DNS returns the wrong address, a route rule change will not fix the client. If the application resolves correctly but its packets never reach the load balancer, inspect the public route, address assignment, and inbound subnet ACL. If the load balancer is healthy but the app cannot open TCP 5432, verify the app-to-database route, both security groups, NACL return ports, and the database listener status. Record timestamps and source/destination details so log entries can be compared. A successful TCP handshake shows transport reachability from that test location, but it does not prove that the application has valid database credentials or that its query is correct.

Before a change, capture the current route-table association and rule order. Make one approved change at a time, then repeat the same test from the same source. If the result gets worse, roll back that specific change rather than opening all inbound traffic. Avoid using `0.0.0.0/0` for database administration as a diagnostic shortcut. A broad allow can mask the real path error while exposing a service to unintended sources. After recovery, record which control blocked the path and add a regression check to the deployment review.

For a change-window record, include the client subnet and AZ, resolved destination address, test time, route-table ID, relevant security-group IDs, and NACL rule numbers. Compare one before-and-after request with the same client and target. A short packet capture or connection log can show whether the SYN reached the target and whether a reply returned, but it does not replace checking application authentication or database health. Set an objective stop condition, such as no successful handshake within the five-minute test window, and state who can approve rollback. Recheck a second subnet after the first path works so an accidental single-AZ route does not look like a complete repair. Preserve a console or CLI snapshot of the old associations and rules before editing them. This gives the operator a narrow, reversible change plan and makes the evidence useful to the next on-call engineer.

:::predict Predict before checking: a security engineer needs to **explicitly block** all incoming packets from a single abusive CIDR (`203.0.113.0/24`) across an entire public subnet. Should they add a Deny rule to the **Security Group** or to the **Network ACL**?
**To the Network ACL.** **Security Groups support Allow rules only** and cannot create explicit Deny rules. **Network ACLs** operate at the subnet boundary and evaluate numbered Allow and Deny rules in ascending order.
:::

:::warning VPC and Edge networking exam traps
- **Thinking a NAT Gateway lets the internet initiate connections to private instances**: NAT Gateway permits **outbound-initiated** connections only.
- **Forgetting return traffic rules on custom Network ACLs**: NACLs are **stateless**, so both inbound and outbound return rules must match.
- **Confusing CloudFront with Global Accelerator**: **CloudFront** caches HTTP content at edge locations; **Global Accelerator** gives **two static IP addresses** and routes TCP/UDP traffic over the AWS global network.
:::

:::exam-lens CLF-C02 Domain 3 (clf-3.5) checkpoints
- Know VPC primitives: **VPC** (1 Region), **Subnet** (1 AZ), **Internet Gateway** (public subnet bidirectional internet), **NAT Gateway** (private subnet outbound-only internet), **VPC Endpoint** (private access to AWS services).
- Master **Security Groups** (instance-level, **stateful**, **allow-only**) vs **Network ACLs** (subnet-level, **stateless**, numbered **allow + deny**).
- Separate **VPC Peering** (non-transitive 1:1) from **Transit Gateway** (central hub), and **Route 53** (DNS + health checks) from **CloudFront** (CDN cache) and **Global Accelerator** (static IPs over AWS network).
:::
