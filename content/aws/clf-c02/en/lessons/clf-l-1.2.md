---
id: clf-l-1.2
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-1.2]
lang: en
title: "Designing well on AWS: the six pillars of the Well-Architected Framework"
summary: "Operational excellence, security, reliability, performance efficiency, cost optimization and sustainability, the design principles behind them, and how a Well-Architected review turns findings into fixes."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/wellarchitected/latest/framework/welcome.html
    title: "AWS Well-Architected Framework (AWS documentation)"
    checked: 2026-11-24
    expect: ["secure, reliable, efficient, cost-effective, and sustainable"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain1.html
    title: "CLF-C02 exam guide, Domain 1: Cloud Concepts"
    checked: 2026-11-24
    expect: ["Well-Architected"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A software company sells a booking app to dental clinics. Last quarter it had two outages. The first came from a manual change to a load balancer made at 2 a.m. by a tired engineer. The second came from its single database server, which failed with no standby, and the restore from backup took five hours. In the same quarter the monthly AWS bill grew 40 percent while traffic stayed flat. The CTO opens a ticket: "Review the booking workload against the AWS Well-Architected Framework, list the findings by pillar, and propose the three fixes with the most value."

## What you need to know

### What the framework is

The **AWS Well-Architected Framework** is a set of design principles, questions and best practices for building and running workloads in the cloud. AWS describes its goal as helping you build secure, reliable, efficient, cost-effective and sustainable systems. The framework is grouped into **six pillars**. A review is a conversation about trade-offs between the pillars, not a pass or fail audit. For example, a second Availability Zone raises reliability and also raises cost, and the team decides whether that trade is worth it.

### The six pillars

| Pillar | Focus | Typical practices |
|---|---|---|
| **Operational excellence** | Running and monitoring systems, and improving processes | Make small, frequent, reversible changes. Automate deployments. Run post-incident reviews |
| **Security** | Protecting data, systems and assets | Least privilege, traceability with logs, encryption, security at every layer |
| **Reliability** | Recovering from failure and meeting demand | Automatic recovery, horizontal scaling, tested backups and failover |
| **Performance efficiency** | Using resources efficiently as demand changes | Pick the right resource type, use managed and serverless services, test new options |
| **Cost optimization** | Avoiding unnecessary cost | Pay only for what you use, measure spend, right-size, turn off idle resources |
| **Sustainability** | Reducing environmental impact | Raise utilization, choose efficient hardware and managed services, keep only needed data |

### Operational excellence

This pillar is about how you run the workload day to day. Changes should go through code and pipelines rather than manual clicks. Each change should be small so it is easy to roll back. Teams document runbooks, watch metrics and hold blameless reviews after incidents so the same failure does not happen twice. The 2 a.m. load balancer change is a classic operational excellence finding.

### Security

The security pillar asks how you protect identities, data and infrastructure. Key ideas are a strong identity foundation with least privilege, traceability through logging, security applied at every layer (network, instance, application, data), encryption in transit and at rest, and preparation for security events. Security is also where the shared responsibility model meets design: AWS secures the infrastructure, you secure what you build on it.

### Reliability

Reliability means the workload does what it should, when it should, and recovers when something breaks. Practices include running across several Availability Zones, replacing failed components automatically, scaling horizontally instead of using one big server, and testing recovery procedures before you need them. The single database server is a reliability finding.

### Performance efficiency

This pillar asks whether you use the right resources for the job and keep checking as needs and services change. Serverless and managed services often remove the need to tune servers at all. Using Regions and edge locations close to users lowers latency. Trying a new instance type in a test is cheap in the cloud, so teams should do it.

### Cost optimization

Cost optimization means paying only for what delivers value. Practices include measuring cost per workload, right-sizing, using the right pricing model, stopping idle resources and assigning costs to owners. A bill that grows 40 percent with flat traffic points straight at this pillar.

### Sustainability

Sustainability is the newest pillar. It focuses on the environmental impact of the workload: maximize utilization so fewer servers do the same work, use managed services that share infrastructure, choose efficient hardware, and delete data you no longer need. Many sustainability practices also save money.

### Design principles that appear on the exam

- **Design for failure**: assume any component can fail and plan automatic recovery.
- **Decouple components**: a queue between the web tier and the order processor means a slow processor does not take the site down.
- **Implement elasticity**: scale out and in with demand instead of sizing for the peak.
- **Think parallel**: many small instances often beat one large one.
- **Automate**: use infrastructure as code and pipelines so environments are repeatable.

### The AWS Well-Architected Tool

The **AWS Well-Architected Tool** in the console is free to use. You define a workload, answer the questions for each pillar, and the tool lists high risk and medium risk issues with links to improvement guidance. **Lenses** add questions for specific workload types, such as serverless or SaaS.

## How it works in practice

The team runs a review in the Well-Architected Tool and writes up the result.

```text
Workload: booking-app (production, eu-west-1)
Review date: change window 14

Pillar                   Finding                                   Risk
Operational excellence   Manual console changes in production      High
Reliability              Single database instance, no standby      High
Reliability              Restore from backup never tested          Medium
Cost optimization        Dev and test instances run 24x7           High
Cost optimization        Instances sized for last year's peak      Medium
Security                 Shared admin user for three engineers     High
Sustainability           Old log files kept forever in hot storage Medium

Top three fixes
  1. Database: enable a Multi-AZ standby          (reliability)
  2. Changes: deploy only through templates       (operational excellence)
  3. Schedule dev and test to stop at night       (cost optimization)
```

### Why these three

The CTO asked for value. The Multi-AZ standby removes the cause of the five-hour outage. Template-based changes remove the cause of the 2 a.m. outage, and they make every change reviewable. Stopping dev and test outside office hours cuts most of the cost growth in one step. The shared admin user is also high risk, so the security lead schedules it for the next sprint with individual identities and MFA.

### Trade-offs the team writes down

The standby database roughly doubles the database cost, which works against cost optimization. The team accepts that because downtime costs the clinics more. They note it in the review so the trade-off is a decision, not an accident. After the fixes, they run the review again and save it as a milestone in the tool to show progress.

## Common pitfalls

- **Putting encryption and least privilege under reliability.** They belong to security. Reliability is about recovering from failure and meeting demand.
- **Forgetting sustainability.** It is the sixth pillar and the easiest to leave out of a list.
- **Treating the review as an audit.** It is a structured conversation that leads to an improvement plan, and the tool itself is free.
- **Confusing performance efficiency with cost optimization.** Picking the right instance type for speed is performance. Paying less for the same result is cost.
- **Fixing everything at once.** The framework expects you to prioritize high risk issues and accept some trade-offs.

## Exam focus

- Name the six pillars and match a practice or finding to the right one.
- Recognize design principles such as design for failure, decoupling, elasticity and thinking parallel.
- Know that the Well-Architected Tool is a free console service for running reviews.
- Understand that pillars can conflict and that the review records trade-offs.
- Identify sustainability practices such as raising utilization and using managed services.

## Summary

- The Well-Architected Framework has six pillars: operational excellence, security, reliability, performance efficiency, cost optimization and sustainability.
- Each pillar has design principles and questions; a review finds high and medium risks.
- Manual, risky changes are operational excellence issues; single points of failure are reliability issues.
- Idle or oversized resources are cost issues, and often sustainability issues too.
- The free Well-Architected Tool records reviews, risks, improvement plans and milestones.
