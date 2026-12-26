---
id: sap-l-1.1
exam: sap-c03
exam_version: "exam guide for SAP-C03 (no version number or date shown on the guide pages read)"
objective_ids: [sap-1.1]
lang: en
title: "Designing architectures built for the cloud: principles and the Well-Architected Framework"
summary: "Cloud design replaces fixed peak capacity with elastic capacity that follows demand. Stateless tiers, health checks and multiple Availability Zones make component failure survivable. The Well-Architected pillars structure review across operations, security, reliability, performance, cost and sustainability. Backups only count when a restore has been tested and timed. Infrastructure as code makes a second Region rebuild a procedure rather than a project."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/wellarchitected/latest/framework/welcome.html
    title: "AWS Well-Architected Framework (AWS)"
    checked: 2026-12-10
    expect: ["well-architected framework"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/solutions-architect-professional-03/solutions-architect-professional-03.html
    title: "AWS Certified Solutions Architect Professional (SAP-C03) exam guide (AWS)"
    checked: 2026-12-10
    expect: ["aws certified solutions architect", "sap-c03"]
  - url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/Welcome.html
    title: "What is CloudFormation (AWS)"
    checked: 2026-12-10
    expect: ["cloudformation"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A retail group runs a customer portal on two physical servers in one office. Every December promotion the site slows to a crawl, a single disk failure once took the catalogue offline for a day, and the team buys new hardware in February that then sits idle for ten months. Management asks for a cloud design that handles peak traffic without permanent excess capacity, survives a component failure without a data loss incident, and can be rebuilt in a second Region if the first becomes unavailable. You need to explain which design principles drive those outcomes and how to review the result.
:::

## What you need to know

### Cloud principles replace server assumptions

Traditional design starts from fixed capacity: you estimate peak load, buy servers for that peak, and accept waste in quiet periods. Cloud design starts from demand signals. Compute, storage and network capacity can be requested in minutes, released when idle, and spread across Availability Zones so that one facility failure does not become an application outage. The six Well-Architected design principles that matter most here are stopping guessing capacity, testing in production at small scale, automating to make change routine, allowing for evolving architectures through loose coupling, guarding with continuity plans that are rehearsed, and profiling before you optimise. Each principle answers a failure mode seen in the scenario: guessing capacity created the idle servers, manual change slowed recovery, and a single disk defined the blast radius.

A second set of habits separates cloud native from cloud hosted. Infrastructure is defined in code so a whole environment can be recreated identically. Data is treated as an asset with lifecycle, classification and replication choices, not as files on a local disk. Security is built into identity, network and encryption choices at design time rather than added as a firewall purchase later. Workloads are observable by default, with metrics, logs and traces emitted from the start. None of this requires a rewrite of business logic on day one. A lift and shift workload can still adopt managed load balancing, multi AZ data placement and automated scaling while keeping the same application code. The exam expects you to recognise that distinction: moving a server unchanged is a migration step, designing for elasticity and failure tolerance is the architecture objective.

### The Well-Architected Framework as a review tool

The AWS Well-Architected Framework organises design review into pillars: Operational Excellence, Security, Reliability, Performance Efficiency, Cost Optimization and Sustainability. Operational Excellence covers running and monitoring systems, making small reversible changes and learning from failures. Security covers protecting data, systems and assets through identity, detection, infrastructure protection and data protection. Reliability covers recovering from failure, scaling horizontally and stopping guessing capacity. Performance Efficiency covers using the right resources, going global in minutes, using serverless options where they fit and experimenting early. Cost Optimization covers spending wisely through matching supply to demand and analysing cost per business unit. Sustainability covers utilisation, managed services and hardware lifetime choices.

Use the framework as a checklist during design, not as a score to chase. For each pillar, name the design question, the AWS mechanism that answers it, and the evidence you will inspect. For the retail portal, Reliability asks how the design recovers from infrastructure failure and from distributed system failure. The mechanisms are multiple Availability Zones, health checks that remove a failing instance, automated replacement of instances, and tested restore procedures. Performance Efficiency asks how load is met: an Auto Scaling group behind a load balancer, a content delivery network for static catalogue assets, and read capacity in a managed database. Cost Optimization asks what happens to cost when traffic falls after the promotion: capacity contracts automatically. Sustainability follows the same utilisation point, with less idle hardware to power and replace.

### Design for failure and for change

Cloud architecture assumes components fail. A disk, an Availability Zone, a deployment or a Region can become unavailable, so the design decides in advance what the system does next. Stateless application tiers can be replaced freely because any instance can serve any request. Stateful data is either replicated by a managed service, backed up on a schedule with tested restores, or both. Deployments are small and reversible because a large change mixes many failure causes into one incident. Feature flags and environment separation let a team test a change for a slice of traffic before full release. This is the practical meaning of designing for failure: the failure path is designed, exercised and monitored, not improvised during an outage.

Trade-offs remain and the exam tests them. Multi Region active designs improve recovery time but add data replication cost, consistency decisions and operational complexity. Serverless services remove capacity management but introduce concurrency limits, cold start behaviour and new cost shapes at high request rates. Managed databases reduce operational work but limit some customisation compared with self managed instances. A good answer names the constraint that forces the choice: recovery time and recovery point objectives, latency budget, data consistency needs, team skills, or cost ceiling. Avoid answers that add a second Region, a second database or a queue to every scenario by default. Add the mechanism that the stated requirement actually demands, and state what it costs in complexity.

## How it works in practice

Work through the portal redesign as a review record. The command block lists the Well-Architected workload view you would create for the review, followed by the design notes that pair each requirement with its mechanism.

```bash
aws wellarchitected list-workloads --region us-east-1
aws wellarchitected get-workload --workload-id retail-portal-review --region us-east-1
```

Step 1: name the requirements as objectives, not products. Peak traffic must be served without manual provisioning, a single instance or disk failure must not stop the catalogue, and recovery in a second Region must be a rehearsed procedure with agreed recovery time and recovery point targets.

Step 2: place the stateless application tier behind a load balancer in an Auto Scaling group spanning at least two Availability Zones. Health checks remove a failing instance and the group launches a replacement. Static catalogue assets move to a content delivery network so origin capacity serves only dynamic requests.

Step 3: put relational data in a managed service with automated backups and a Multi AZ option for the production database. Test the restore into an isolated account before the promotion, because an untested backup is only a retention setting. Define infrastructure in templates so the portal environment can be rebuilt in the second Region from the same code.

Step 4: review the design pillar by pillar and record one evidence item per pillar: alarms for the operational pillar, identity and encryption settings for security, failure tests for reliability, load test results for performance, and a cost forecast per thousand orders for cost. The review ends with explicit residual risks, such as replication lag if a cross Region active design is later required.

### Comparison

| Requirement | Design mechanism | Evidence to inspect |
| --- | --- | --- |
| Elastic peak handling | Auto Scaling group with target tracking behind a load balancer | Scaling activity and response time during load test |
| Survive one component failure | Two or more Availability Zones with health checks | Instance replacement time after a forced termination |
| Recover data after loss | Managed backups plus tested restore procedure | Restore duration into an isolated account |
| Rebuild in a second Region | Infrastructure as code with regional templates | Template deployment time and smoke test result |
| Avoid idle capacity cost | Capacity that contracts after the peak | Cost per business unit for quiet and peak weeks |

### Worked review: separate the seasonal spike from the recovery objective

The retailer's December slowdown and year round idle servers point to two different design requirements. Scaling addresses the predictable surge; it does not by itself make a disk failure harmless or create a recovery path in another Region. Record a target for peak response time and a separate recovery objective for the catalogue and its data. Then test the design against failure evidence: a health check should remove an unhealthy application instance, replacement capacity should launch in another Availability Zone, and a restored database copy should be usable in an isolated recovery environment. For the seasonal concern, compare scaling activity and latency at the measured peak with February capacity and cost. A design that passes the peak test but leaves fixed capacity running all year has not answered the cost requirement. A backup that exists but has never been restored has not demonstrated recovery. The review should therefore join availability, restore evidence, and cost measurements to the original ticket rather than accepting a diagram as proof.

:::predict December traffic is several times the February baseline, and the only catalogue database is on a disk in the office; which evidence should the design review require before calling the proposal resilient and elastic?
Require a load test showing the application tier scales across multiple Availability Zones while response time remains within the agreed objective, plus a restore test from managed backups and a documented second Region rebuild with a successful catalogue smoke test. Compare peak and quiet-period capacity and cost to confirm that capacity contracts after the promotion.
:::

:::warning Common pitfalls
- Designing for the average load and buying peak capacity permanently, which recreates the idle server problem in the cloud.
- Treating a backup schedule as proof of recoverability without ever performing a restore.
- Adding a queue, a second Region or a serverless rewrite to every problem, even when the requirement is a simple Multi AZ placement.
- Reviewing only the Reliability pillar and ignoring Operational Excellence, so nobody owns alarms, change control or incident learning.
- Assuming a managed service removes the need for health checks, capacity limits and cost alarms.
:::

:::exam-lens Exam focus
- Explain how stopping guessing capacity plus automation changes a peak traffic design.
- Map each requirement to the pillar that owns it and name the mechanism and the evidence.
- Distinguish a cloud hosted server from a cloud designed architecture.
- State recovery time and recovery point consequences when a second Region is proposed.
- Choose the least complex mechanism that meets the stated objective.
:::

## Summary

- Cloud design replaces fixed peak capacity with elastic capacity that follows demand.
- Stateless tiers, health checks and multiple Availability Zones make component failure survivable.
- The Well-Architected pillars structure review across operations, security, reliability, performance, cost and sustainability.
- Backups only count when a restore has been tested and timed.
- Infrastructure as code makes a second Region rebuild a procedure rather than a project.
