---
id: saa-l-2.1d
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.1]
lang: en
title: "Scaling and load balancing: Auto Scaling, ELB types and scaling strategies"
summary: "Choose horizontal or vertical scaling, configure Auto Scaling policies and pick the right Elastic Load Balancing type."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/what-is-amazon-ec2-auto-scaling.html
    title: "What is Amazon EC2 Auto Scaling?"
    checked: 2026-11-23
    expect: ["auto scaling group"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/as-scale-based-on-demand.html
    title: "Dynamic scaling for Amazon EC2 Auto Scaling"
    checked: 2026-11-23
    expect: ["target tracking", "step scaling"]
  - url: https://docs.aws.amazon.com/elasticloadbalancing/latest/userguide/what-is-load-balancing.html
    title: "What is Elastic Load Balancing?"
    checked: 2026-11-23
    expect: ["application load balancer", "network load balancer", "gateway load balancer"]
  - url: https://docs.aws.amazon.com/elasticloadbalancing/latest/application/introduction.html
    title: "What is an Application Load Balancer?"
    checked: 2026-11-23
    expect: ["target group"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A ticketing application runs on a single large EC2 instance. During on-sales the CPU hits 100 percent and the site stalls. An engineer proposes buying an even larger instance. The architect proposes several smaller instances behind a load balancer that add themselves when load rises and disappear when it falls, without a customer ever seeing an error page. A second requirement: a real-time gaming service on the same platform needs a load balancer that handles millions of TCP connections with static IP addresses.

## What you need to know

### Vertical and horizontal scaling

**Vertical scaling** (scale up) means a bigger instance: more CPU, memory or storage. It is simple but has an upper limit, requires a stop and start for most changes and leaves a single point of failure. **Horizontal scaling** (scale out) adds more copies of a component behind a load balancer. It has almost no ceiling, improves availability across AZs and works best for stateless tiers. Databases are the usual exception: they scale up first, and out through read replicas, sharding or distributed engines.

### Amazon EC2 Auto Scaling

An **Auto Scaling group (ASG)** maintains a fleet of EC2 instances between a minimum and maximum size, around a desired capacity. It replaces unhealthy instances, spreads them across the subnets (AZs) you choose and registers them with load balancer target groups. It launches from a **launch template**, which defines the AMI, instance type, security groups and user data. A mixed instances policy combines On-Demand and Spot capacity and several instance types.

Scaling policies:

| Policy | How it works | Use |
|---|---|---|
| Target tracking | Keeps a metric near a target, such as 50 percent average CPU or 1,000 requests per target | The default choice, simplest to run |
| Step scaling | Adds or removes capacity in steps depending on alarm size | Fine control over reactions |
| Simple scaling | One adjustment per alarm, with a cooldown | Legacy, use the others |
| Scheduled scaling | Changes capacity at set times | Predictable peaks such as a Monday morning |
| Predictive scaling | Uses machine learning on history to scale ahead of demand | Regular daily or weekly cycles |

Useful settings: **health checks** (EC2 status by default, ELB health checks when the group sits behind a load balancer), **warm-up** time so a new instance does not count toward metrics before it is ready, **cooldown** periods, **instance refresh** for rolling replacement after an AMI change, **lifecycle hooks** to run actions at launch or termination, and **warm pools** of pre-initialized instances for faster scale out. Good scaling metrics are CPU utilization, request count per target (`ALBRequestCountPerTarget`), and for queue workers the backlog per instance based on SQS queue depth.

Other services scale with **Application Auto Scaling**: ECS services, DynamoDB capacity, Aurora replicas, Lambda provisioned concurrency and more.

### Elastic Load Balancing

Elastic Load Balancing distributes traffic across targets in multiple AZs and checks their health. There are four types.

| Type | Layer | Strengths | Typical use |
|---|---|---|---|
| Application Load Balancer (ALB) | 7 (HTTP, HTTPS, gRPC) | Path and host routing, header and query rules, redirects, authentication with Cognito or OIDC, WebSockets, Lambda targets, WAF | Web apps, microservices, containers |
| Network Load Balancer (NLB) | 4 (TCP, UDP, TLS) | Very high throughput and low latency, one static IP or Elastic IP per AZ, preserves the client IP, PrivateLink | Games, IoT, non-HTTP protocols, fixed IPs |
| Gateway Load Balancer (GWLB) | 3 (IP packets, GENEVE) | Transparent insertion of third-party virtual appliances such as firewalls and inspection | Security appliances |
| Classic Load Balancer | 4 and 7 | Legacy | Existing workloads only |

Features common to the family: **cross-zone load balancing** (on by default for ALB, optional for NLB, with possible data transfer charges), **connection draining** (deregistration delay) to finish in-flight requests, **sticky sessions** using cookies (use only when state cannot be externalized), TLS termination with ACM certificates and **health checks** at the target group level.

### Scaling principles that make it work

- Keep application servers **stateless**. Put sessions in ElastiCache or DynamoDB, files in S3 or EFS.
- Scale on a metric that reflects the real bottleneck.
- Spread across at least two AZs. Set the ASG to use subnets in each.
- Test scale-in as carefully as scale-out. Termination must be graceful.
- Remember downstream limits: databases and third-party APIs also need protection from a growing fleet.

## How it works in practice

For the ticketing application:

1. Create a launch template from a golden AMI with the application installed and a user data script that starts it.
2. Create an ALB across three public subnets with an HTTPS listener, an ACM certificate, and a target group with a health check on `/health`.
3. Create an ASG across three private subnets: min 3, desired 3, max 30, attached to the target group, using ELB health checks.
4. Add a target tracking policy on average CPU of 50 percent and another on `ALBRequestCountPerTarget` of 500.
5. Add a scheduled action that raises the minimum to 12 thirty minutes before the known on-sale time.
6. Create an NLB with Elastic IPs for the gaming service, TCP listener on the game port, and a target group of game servers.

```bash
aws autoscaling put-scaling-policy --auto-scaling-group-name tickets-asg \
  --policy-name cpu50 --policy-type TargetTrackingScaling \
  --target-tracking-configuration '{"PredefinedMetricSpecification":{"PredefinedMetricType":"ASGAverageCPUUtilization"},"TargetValue":50.0}'

aws autoscaling put-scheduled-update-group-action --auto-scaling-group-name tickets-asg \
  --scheduled-action-name onsale --start-time 2026-12-01T08:30:00Z --min-size 12
```

During a surge the ALB request count rises, target tracking adds instances, they pass the health check after warm-up and receive traffic. When the surge ends, scale-in removes instances after the deregistration delay.

## Common pitfalls

- **Scaling on the wrong metric.** CPU is meaningless for an I/O bound or queue-bound tier. Use request count or queue backlog.
- **Sticky sessions as the state strategy.** An instance loss drops sessions and uneven load results.
- **Using an ALB when static IPs are required.** ALB IPs change. Use NLB (or Global Accelerator in front).
- **A single AZ in the ASG.** One AZ failure removes all capacity.
- **Aggressive scale-in.** Short cooldowns cause flapping. Use target tracking and sensible warm-up.
- **No instance warm-up or health grace period.** New instances are marked unhealthy and replaced in a loop.

## Exam focus

- Choose horizontal scaling for stateless tiers and know where vertical scaling remains.
- Select the correct policy: target tracking, step, scheduled or predictive.
- Match the load balancer type to the requirement: layer 7 routing, TCP with static IPs, appliance insertion.
- Combine ASG, ELB health checks and multiple AZs for availability.
- Scale workers on queue depth and keep tiers stateless.

## Summary

- Scale out stateless tiers and scale up databases until you need replicas or sharding.
- Auto Scaling groups keep capacity between a minimum and maximum, across AZs, from a launch template.
- Target tracking is the default policy. Scheduled and predictive scaling handle known patterns.
- ALB routes at layer 7, NLB at layer 4 with static IPs, GWLB inserts appliances.
- Use ELB health checks, warm-up and connection draining.
- Pick scaling metrics that reflect the real bottleneck.
