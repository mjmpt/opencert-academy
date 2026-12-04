---
id: saa-l-4.4
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-4.4]
lang: en
title: "Cost-optimized networks: NAT gateways, VPC endpoints, data transfer and CloudFront"
summary: "How data transfer and network services drive AWS costs, and how to reduce them with VPC gateway and interface endpoints, NAT gateway design, CloudFront caching, keeping traffic in one AZ or Region, and the right hybrid connection."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-nat-gateway.html
    title: "NAT gateways (Amazon VPC)"
    checked: 2026-11-24
    expect: ["nat gateway"]
  - url: https://docs.aws.amazon.com/vpc/latest/privatelink/gateway-endpoints.html
    title: "Gateway endpoints (AWS PrivateLink)"
    checked: 2026-11-24
    expect: ["gateway endpoint"]
  - url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/Introduction.html
    title: "What is Amazon CloudFront?"
    checked: 2026-11-24
    expect: ["cloudfront"]
  - url: https://docs.aws.amazon.com/cost-management/latest/userguide/ce-what-is.html
    title: "Analyzing your costs with AWS Cost Explorer"
    checked: 2026-11-24
    expect: ["cost explorer"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A data analytics company sees a large line item called "EC2-Other" on its bill. Cost Explorer shows most of it is NAT gateway data processing and data transfer. Private subnets in three AZs send terabytes of data to S3 through NAT gateways every day, servers in one AZ talk heavily to a database in another AZ, and customers download reports directly from an S3 bucket in a single Region. The architect must reduce network charges without exposing private instances to the internet.

## What you need to know

### Where network money goes

- **Data transfer out to the internet** is charged per GB, with tiers.
- **Inter-AZ data transfer** within a Region is charged in both directions for many services.
- **Inter-Region transfer** is charged when data crosses Regions.
- **NAT gateway** charges an hourly fee per gateway plus a **per-GB data processing** fee for all traffic that passes through it.
- **Interface VPC endpoints** (PrivateLink) charge per hour per AZ plus per GB.
- **VPN** and **Direct Connect** have port or connection fees plus data transfer charges.
- Data transfer **into** AWS from the internet is generally free.

### Cutting the costs

**Gateway VPC endpoints** for **Amazon S3** and **DynamoDB** route traffic from private subnets directly to these services without a NAT gateway and have **no additional charge**. This is often the single biggest saving for data-heavy private workloads.

**Interface endpoints** reach many other AWS services privately. They cost money, but can be cheaper than NAT processing for high volumes and improve security.

**NAT gateway design**: one NAT gateway per AZ avoids cross-AZ charges and gives AZ resilience; sending all AZs through a single NAT gateway saves hourly fees but adds inter-AZ charges and a single point of failure. Choose based on traffic volume and availability needs.

**Keep traffic local**: place chatty components in the same AZ where availability design allows, use AZ-aware load balancing, and avoid cross-Region calls in hot paths.

**Amazon CloudFront** caches content at edge locations close to users. Data transfer from AWS origins to CloudFront is not charged, and CloudFront's data transfer out pricing is often lower than serving directly from S3 or EC2, while caching reduces origin load. **CloudFront price classes** limit which edge locations are used to reduce cost.

**Compression** and efficient formats reduce bytes transferred. **S3 Transfer Acceleration** speeds uploads but adds cost; use it only when needed.

**Hybrid connectivity**: Site-to-Site VPN is cheap to start; **Direct Connect** has lower per-GB data transfer out pricing and consistent performance for large, steady volumes.

### Comparison

| Path | Cost behavior | Cheaper alternative |
|---|---|---|
| Private EC2 to S3 via NAT gateway | NAT hourly + per-GB processing | S3 gateway endpoint (no extra charge) |
| Private EC2 to other AWS APIs via NAT | NAT per-GB | Interface endpoints for high volume |
| App in AZ-a to DB in AZ-b | Inter-AZ per-GB both ways | Same-AZ placement for read traffic where possible |
| Users download from S3 directly | Internet data transfer out | CloudFront in front of S3 |
| Large steady on-premises transfer over VPN | Internet transfer rates | Direct Connect |

### Finding the charges

Use **Cost Explorer** with usage type grouping (look for `NatGateway-Bytes`, `DataTransfer-Regional-Bytes`, `DataTransfer-Out-Bytes`), **VPC Flow Logs** to see which sources and destinations generate traffic, and the **Cost and Usage Report** for detail.

## How it works in practice

```text
1. Cost Explorer: group "EC2-Other" by usage type
   -> NatGateway-Bytes 62%, DataTransfer-Regional-Bytes 21%
2. VPC Flow Logs + analysis: most NAT bytes go to S3 prefix lists
3. Create S3 gateway endpoint; add routes to private route tables
   -> NAT processing drops sharply; S3 traffic no longer billed through NAT
4. Keep one NAT gateway per AZ for remaining internet traffic (resilience, no cross-AZ)
5. Read-heavy reporting servers: move read traffic to an Aurora reader in the same AZ
6. Customer downloads: CloudFront distribution with S3 origin (origin access control),
   compression on, price class matching the customer regions
7. Re-check costs after 30 days
```

Creating the S3 gateway endpoint with the CLI:

```text
aws ec2 create-vpc-endpoint --vpc-id vpc-0abc --service-name com.amazonaws.eu-west-1.s3 \
  --vpc-endpoint-type Gateway --route-table-ids rtb-0a1 rtb-0b2 rtb-0c3
```

Endpoint policies can restrict which buckets are reachable, which also improves security.

### Designing for cost from the start

Network costs are easier to avoid than to remove. In new designs, add gateway endpoints for S3 and DynamoDB by default, decide early which traffic must cross AZs for resilience and which can stay local, put CloudFront in front of public content, and estimate data transfer in the AWS Pricing Calculator alongside compute and storage. Tag NAT gateways and endpoints by team so their costs are visible.

### Load balancers and IP addresses

Elastic Load Balancing charges per hour plus capacity units based on traffic, connections and rules. Consolidating many small applications behind one Application Load Balancer with host- or path-based rules can be cheaper than one load balancer per app. Public IPv4 addresses also carry an hourly charge, including Elastic IPs that are attached or idle, so release unused ones and consider IPv6 where clients support it.

### Reviewing network costs regularly

Network charges change as applications change. Add a monthly check of the top data transfer usage types in Cost Explorer, and set an AWS Budgets alert on NAT gateway and data transfer costs so sudden growth is noticed quickly. When a new service starts sending large volumes across AZs, Regions or the internet, the alert prompts a design review before the cost becomes a habit.

## Common pitfalls

- **Sending S3 and DynamoDB traffic through NAT gateways** instead of free gateway endpoints.
- **One NAT gateway for all AZs**, creating inter-AZ charges and a single point of failure.
- **Ignoring inter-AZ transfer** for chatty services.
- **Serving large downloads straight from S3 or EC2** instead of through CloudFront.
- **Not using Flow Logs** to find who generates the traffic.

## Exam focus

- Identify the main network cost drivers: internet egress, inter-AZ, inter-Region, NAT processing.
- Use gateway endpoints for S3 and DynamoDB and interface endpoints for other services.
- Design NAT gateways per AZ and keep chatty traffic local.
- Use CloudFront and Direct Connect to reduce transfer costs where appropriate.

## Summary

- NAT gateways charge per GB processed; avoid sending S3 and DynamoDB traffic through them.
- Gateway endpoints for S3 and DynamoDB have no additional charge.
- Inter-AZ and inter-Region transfer add up; keep hot paths local.
- CloudFront reduces egress cost and origin load.
- Use Cost Explorer usage types and Flow Logs to find the traffic.
