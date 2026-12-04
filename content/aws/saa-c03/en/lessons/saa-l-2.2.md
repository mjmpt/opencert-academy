---
id: saa-l-2.2
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.2]
lang: en
title: "High availability foundations: Regions, Availability Zones, Route 53 and removing single points of failure"
summary: "Design architectures that survive component and Availability Zone failures using multiple AZs, load balancing, health checks and Route 53 routing."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/wellarchitected/latest/reliability-pillar/welcome.html
    title: "Reliability Pillar (AWS Well-Architected Framework)"
    checked: 2026-11-23
    expect: ["reliability"]
  - url: https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/dns-failover.html
    title: "Configuring DNS failover (Amazon Route 53)"
    checked: 2026-11-23
    expect: ["health check", "failover"]
  - url: https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/routing-policy.html
    title: "Choosing a routing policy (Amazon Route 53)"
    checked: 2026-11-23
    expect: ["latency", "weighted", "geolocation"]
  - url: https://docs.aws.amazon.com/elasticloadbalancing/latest/userguide/what-is-load-balancing.html
    title: "What is Elastic Load Balancing?"
    checked: 2026-11-23
    expect: ["application load balancer"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A regional insurer runs its claims portal on one EC2 instance with a local MySQL database in a single Availability Zone. Last month the AZ had a power event and the portal was down for five hours. The business now states a target of 99.95 percent availability for the portal and asks you to list every single point of failure and design them out, without moving to a second cloud.

## What you need to know

### Availability and fault tolerance

**Availability** is the share of time a system is working. It is often stated as a percentage: 99.9 percent allows about 8.8 hours of downtime a year, 99.95 percent about 4.4 hours and 99.99 percent about 53 minutes. **High availability (HA)** means the system keeps working, perhaps with a brief interruption, when a component fails. **Fault tolerance** goes further: the system continues with no interruption and no data loss, usually at higher cost. **Resilience** includes recovering from failure and from disasters. The expected availability of a system built from components in series is the product of their availabilities, so every extra dependency in the request path lowers it. Redundant components in parallel raise it.

### AWS global infrastructure

A **Region** is a geographic area with multiple, isolated **Availability Zones (AZs)**. An AZ is one or more data centers with independent power, cooling and networking, connected to the other AZs of the Region with low latency links. Most designs spread a workload across at least two AZs in one Region, and across Regions only when the business requires regional disaster recovery or global latency. **Local Zones** and **Wavelength Zones** extend to cities and telecom networks. Some services are zonal (an EC2 instance, an EBS volume, a subnet, a NAT gateway), some are Regional by design and span AZs for you (S3, DynamoDB, SQS, Lambda, ELB), and some are global (IAM, Route 53, CloudFront).

### Single points of failure to look for

| Component | Weak design | Resilient design |
|---|---|---|
| Compute | One instance | ASG across 2 or more AZs behind a load balancer |
| Database | Single-AZ instance | Multi-AZ RDS, Aurora with replicas, DynamoDB |
| Load balancer | Self-managed single proxy | ELB (managed, multi-AZ) |
| Outbound path | One NAT gateway | One NAT gateway per AZ |
| DNS | Single DNS server | Route 53 |
| Storage | Instance store or one EBS volume | S3, EFS (multi-AZ) or replicated block data |
| Connectivity | One VPN or Direct Connect link | Two links, ideally in separate locations |
| People and process | Manual recovery steps | Automated, tested runbooks |

### Elastic Load Balancing and health checks

A load balancer sends traffic only to healthy targets in the enabled AZs. If an AZ fails, the load balancer stops using its targets, and the Auto Scaling group launches replacements in the remaining AZs. Make sure the remaining AZs have enough capacity to absorb the load: with two AZs, each should be able to carry 100 percent of peak, or use three AZs and run each at about 67 percent. Health checks should test dependencies shallowly: a check that calls the database can cause a cascading failure if the database slows down, while a check that only confirms the process is up can keep sending traffic to a broken instance. Choose with care.

### Amazon Route 53

Route 53 is a highly available DNS service with health checks. Routing policies:

| Policy | Behavior | Use |
|---|---|---|
| Simple | One record, one or more values | Single resource |
| Weighted | Splits traffic by proportion | Gradual migrations, blue/green, A/B tests |
| Latency | Routes to the Region with the lowest latency | Global applications with Regional stacks |
| Failover | Active-passive. Primary while healthy, else secondary | Disaster recovery, static fallback site |
| Geolocation | By user location | Content localization, compliance |
| Geoproximity | By distance, with bias | Shifting load between Regions |
| Multivalue answer | Up to eight healthy records | Simple client-side distribution |
| IP-based | By client CIDR | Routing by ISP or corporate network |

**Health checks** monitor endpoints, other health checks or CloudWatch alarms. **Alias records** point to AWS resources (ELB, CloudFront, S3 website, API Gateway) at no query charge and work at the zone apex. A low TTL speeds failover, because resolvers cache answers for the TTL. Route 53 Application Recovery Controller adds routing controls and readiness checks for complex failovers.

### Designing for failure

Assume components fail. Use timeouts, retries with exponential backoff and jitter, circuit breakers and graceful degradation (serve cached or reduced content). Use **static stability**: a system that keeps operating without needing to call control plane APIs during a failure, for example by having capacity already running in each AZ rather than depending on launching new instances in an emergency. Practice with game days and, where suitable, AWS Fault Injection Service.

## How it works in practice

Redesign of the claims portal:

1. Create two additional private subnets in two more AZs and a launch template for the application.
2. Place an ASG across three AZs (min 3, max 9), registered with an ALB target group. Set the load balancer health check to a lightweight `/health` path.
3. Replace the local MySQL with RDS Multi-AZ (next lesson). Store uploaded documents in S3.
4. Create a NAT gateway in each AZ and one route table per AZ pointing to its own NAT gateway.
5. Create an alias record in Route 53 to the ALB. Create a second record set for a static maintenance site on S3 as the failover secondary, tied to a Route 53 health check on the ALB.
6. Run a game day: stop all instances in one AZ and confirm the portal stays up and the ASG rebalances.

A Route 53 failover health check from the CLI:

```bash
aws route53 create-health-check --caller-reference portal-2026-11 \
  --health-check-config Type=HTTPS,FullyQualifiedDomainName=portal.example.com,ResourcePath=/health,RequestInterval=30,FailureThreshold=3
```

Estimating availability: if the web tier (three AZs) is 99.99 percent, the database tier (Multi-AZ) 99.95 percent, and they are in series, the combined availability is about 99.94 percent. That is why the database tier decides the result here.

## Common pitfalls

- **Two AZs sized at 60 percent each.** If one fails, the other has to take 120 percent. Plan capacity for the loss of an AZ.
- **A shared dependency hidden in the request path.** One NAT gateway, one license server or one DNS forwarder cancels the redundancy.
- **Health checks that are too deep or too shallow.** Tune them to detect real failure without causing cascades.
- **High DNS TTL on failover records.** Clients keep the old answer for minutes or hours.
- **Multi-Region by default.** It adds cost and complexity. Use it when the requirements demand it.
- **Never testing failover.** Untested recovery plans usually fail.

## Exam focus

- Identify single points of failure and propose the managed, multi-AZ replacement.
- Pick a Route 53 routing policy for failover, latency, weighted or geographic needs.
- Decide between multi-AZ (availability) and multi-Region (disaster recovery or latency).
- Relate availability targets to the architecture.
- Size capacity to survive the loss of an AZ.

## Summary

- Availability is the share of time a system works. Series dependencies lower it, redundancy raises it.
- Regions contain isolated AZs. Spread tiers across at least two, preferably three.
- ELB with health checks and an Auto Scaling group replaces failed targets automatically.
- Route 53 provides health-checked failover, weighted, latency and geographic routing.
- Create one NAT gateway per AZ and remove other hidden single points of failure.
- Test failures regularly.
