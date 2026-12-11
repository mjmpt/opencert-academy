---
id: sap-l-1.4b
exam: sap-c03
exam_version: "exam guide for SAP-C03 (no version number or date shown on the guide pages read)"
objective_ids: [sap-1.4]
lang: en
title: "Secure network design: segmentation, load balancing and DNS"
summary: "['Security groups reference groups, NACLs filter subnets in order.', 'ALB routes HTTP intelligently, NLB forwards TCP and UDP at scale.', 'Load test and health check paths must reflect the real application readiness condition.', 'Failover routing only helps when TTL values let clients move quickly.', 'Administration belongs behind managed session access, not open ports.']"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/elasticloadbalancing/latest/application/what-is-load-balancer.html
    title: "Application Load Balancer (Elastic Load Balancing)"
    checked: 2026-12-10
    expect: ["elastic load balancing"]
  - url: https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/routing-policy.html
    title: "Choosing a routing policy (Amazon Route 53)"
    checked: 2026-12-10
    expect: ["routing policy"]
  - url: https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/dns-failover.html
    title: "Creating Amazon Route 53 health checks (AWS)"
    checked: 2026-12-10
    expect: ["health checks", "failover"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/what-is-amazon-vpc.html
    title: "What is Amazon VPC (AWS)"
    checked: 2026-12-10
    expect: ["virtual private cloud", "amazon vpc"]
  - url: https://docs.aws.amazon.com/waf/latest/developerguide/waf-chapter.html
    title: "AWS WAF (AWS)"
    checked: 2026-12-10
    expect: ["aws waf", "firewall manager"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## Scenario

A platform team finds that every server can reach every other server, the database accepts connections from the whole VPC, and a public web tier is exposed through a single instance with a public address. Traffic spikes take the site down because there is no load balancer, and users in two continents receive slow responses from one origin. You need segmentation, load balancing and DNS based traffic direction that match the tier design.

## What you need to know

### Segmentation with security groups and network ACLs

Security groups are stateful virtual firewalls attached to instances and elastic network interfaces. Return traffic is allowed automatically, rules reference other security groups by identity, and groups can be layered on instances and load balancers. That identity based referencing is what a tier design wants: the database security group allows its port only from the application security group, and the application group allows its port only from the load balancer group. Network ACLs are stateless subnet level filters with numbered rules evaluated in order, applying in both directions, so return traffic needs explicit ephemeral port rules. NACLs are the coarse subnet boundary tool, useful as a guardrail for a whole tier, while security groups carry the precise tier to tier policy.

A professional segmentation design uses both layers without duplicating confusion. NACLs deny broad unwanted ranges at subnet edges and block known bad sources cheaply. Security groups express application intent. Ingress from the internet lands only on load balancer security groups over HTTPS. Administrative access goes through managed windows such as Systems Manager Session Manager or through a bastion in a dedicated subnet with tight sources, never through a permanent open SSH rule. Web Application Firewall in front of the load balancer adds managed rule groups for common web attacks at layer 7, which neither security groups nor NACLs can express. The exam distinguishes these layers by statefulness, scope and rule referencing.

### Load balancer choice by layer and protocol

An Application Load Balancer operates at layer 7 for HTTP and HTTPS, routing by path, host header, query string and headers, with target groups per application version. It is the default for web tiers because it enables path based routing, weighted shifts between versions during deployment, authentication features and WAF association. A Network Load Balancer operates at layer 4 for TCP and UDP, preserving the client source IP optionally, handling very high connection rates, and sitting in front of non HTTP protocols and gaming or streaming traffic. A Gateway Load Balancer inserts third party virtual appliances into the flow at layer 3, which suits centralised inspection designs rather than ordinary application serving.

Load balancers turn stateless design into availability. Health checks remove failing targets, target groups across zones spread risk, and deregistration settings let deployments drain connections. Sticky sessions exist for applications that cannot externalise state, but they weaken replacement freedom and should be a documented exception. Cross zone load balancing, TLS termination at the load balancer with certificates from ACM, and listener rules all interact, so the design states termination point, certificate handling and health check path explicitly. Single instance public exposure fails the scenario on every one of these points: no health based removal, no zone spread, no central certificate point and no WAF attachment.

### DNS direction with Route 53 policies and health checks

Amazon Route 53 answers DNS queries with routing policies that direct users to the right endpoints. Simple routing returns one endpoint. Weighted routing splits traffic by proportion, which supports gradual migration and canary releases. Latency based routing sends each user to the Region with lowest measured latency. Failover routing returns a primary endpoint and a secondary when health checks fail. Geolocation and geoproximity policies direct by user location, and multivalue answers combine several endpoints for client side selection. Alias records point names at AWS resources such as load balancers and CloudFront distributions without managing IP addresses.

Health checks are the trigger that makes failover real. Route 53 health checks probe endpoints, and calculated health checks combine child checks for composite conditions, such as requiring both a Region primary and a readiness signal. TTL choices control how quickly clients honour a DNS change, so a failover design with a long TTL can strand users on a failed endpoint long after DNS answers change. Global Accelerator is the complementary service for traffic that needs a fixed anycast entry point directed onto the AWS backbone to a chosen endpoint, with its own health based endpoint steering. DNS based failover and Global Accelerator solve related problems with different steering mechanisms, and the exam expects the distinction.

## How it works in practice

Replace the exposed instance with an Application Load Balancer across public subnets, segmented security groups, and a Route 53 health check for the primary record. The command block creates the health check that drives failover routing.

```bash
aws route53 create-health-check --caller-reference primary-web-2026-12 \
  --health-check-config Type=HTTPS,FullName=www.example.com,ResourcePath=/health,Port=443,FailureThreshold=3,MeasureLatency=true,RequestInterval=30
```

Step 1: put the load balancer in the public subnets with a security group that allows HTTPS from the internet and HTTP redirect traffic only. Point its listener at the application target group in private subnets and configure the health check path the application actually serves.

Step 2: set tier security groups by reference. The application group allows its port only from the load balancer group. The database group allows its database port only from the application group. Remove every open administrative rule and move administration to Session Manager.

Step 3: add NACLs as subnet guardrails that deny traffic to the data tier from non application subnets, including return ephemeral ranges, and keep the precise rules in security groups where they belong.

Step 4: publish the public name as an alias to the load balancer, attach a Route 53 health check on the application endpoint, and configure failover records to the secondary Region deployment. Test by failing the health check in a window and confirming DNS and users move at the chosen TTL.

### Comparison

| Control | Layer and state | Best at |
| --- | --- | --- |
| Security group | Instance level, stateful | Tier to tier rules referencing other groups |
| Network ACL | Subnet level, stateless, ordered | Coarse guardrails and known bad source blocks |
| Application Load Balancer | Layer 7, HTTP aware | Path routing, version shifts, WAF attachment |
| Network Load Balancer | Layer 4, TCP and UDP | Extreme connection rates and source IP needs |
| Route 53 failover policy | DNS answers driven by health checks | Directing users away from a failed endpoint |

The table is the decision shortcut for this lesson. Read the scenario back against it and name the row that matches the constraint stated in the ticket, not the row that sounds most familiar.

## Common pitfalls

- Using security groups for broad subnet blocking that belongs in network ACLs, or the reverse layering by habit.
- Leaving the database reachable from the whole VPC because security groups were copied from a tutorial.
- Choosing sticky sessions to avoid externalising state, then losing free instance replacement.
- Setting long DNS TTL values on failover records, so users stay on failed endpoints after health checks trip.
- Exposing a standalone instance publicly instead of placing a load balancer with health checks in front.

## Exam focus

- Segment with stateful security groups for tier rules and stateless NACLs as subnet guardrails.
- Choose ALB for HTTP layer 7 needs, NLB for layer 4 scale, GWLB for appliance insertion.
- Give load balancers meaningful health checks and target groups across zones.
- Use Route 53 routing policies with health checks and short failover TTL values.
- Attach WAF at the load balancer for layer 7 web attack protection.

## Summary

- Security groups reference groups, NACLs filter subnets in order.
- ALB routes HTTP intelligently, NLB forwards TCP and UDP at scale.
- Load test and health check paths must reflect the real application readiness condition.
- Failover routing only helps when TTL values let clients move quickly.
- Administration belongs behind managed session access, not open ports.
