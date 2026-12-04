---
id: saa-l-2.2b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.2]
lang: en
title: "Disaster recovery strategies: RPO, RTO and the four DR patterns"
summary: "Select a disaster recovery strategy from recovery time and recovery point objectives, and design backup and restore, pilot light, warm standby and active-active."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/whitepapers/latest/disaster-recovery-workloads-on-aws/disaster-recovery-options-in-the-cloud.html
    title: "Disaster recovery options in the cloud"
    checked: 2026-11-23
    expect: ["pilot light", "warm standby", "backup and restore"]
  - url: https://docs.aws.amazon.com/drs/latest/userguide/what-is-drs.html
    title: "What is AWS Elastic Disaster Recovery?"
    checked: 2026-11-23
    expect: ["disaster recovery"]
  - url: https://docs.aws.amazon.com/aws-backup/latest/devguide/whatisbackup.html
    title: "What is AWS Backup?"
    checked: 2026-11-23
    expect: ["backup plan", "vault"]
  - url: https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/dns-failover.html
    title: "Configuring DNS failover"
    checked: 2026-11-23
    expect: ["failover"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A hospital group runs its patient scheduling system in the Frankfurt Region. After a table-top exercise, the board asks three questions: how much data can we afford to lose, how long can scheduling be down, and what does each level of protection cost. The IT director gives a target: lose no more than five minutes of data and be back within one hour. The current plan is a nightly backup copied to the same Region.

## What you need to know

### RPO and RTO

**Recovery point objective (RPO)** is the maximum acceptable amount of data loss measured in time. It determines how often data must be backed up or replicated. An RPO of five minutes means the latest copy can be at most five minutes old. **Recovery time objective (RTO)** is the maximum acceptable time between the outage and the restoration of service. It determines how much of the recovery must be automated and how much capacity is already running. RPO and RTO are business decisions. Lower values cost more. A workload may have different targets for different components.

Disasters include natural events, large power or network failures, human error (a bad deployment or deleted data), malicious activity such as ransomware and Regional service impairments. Multi-AZ designs protect against AZ failures. Disaster recovery to another Region protects against Regional events. Backups with immutability protect against deletion and ransomware.

### The four DR strategies

The AWS disaster recovery whitepaper describes four patterns, in order of increasing cost and decreasing recovery time.

| Strategy | What runs in the DR Region | Typical RPO and RTO | Cost |
|---|---|---|---|
| Backup and restore | Nothing but backups (and infrastructure as code) | RPO hours, RTO 24 hours or more | Lowest |
| Pilot light | Data replicated and core services such as databases running. Application servers off or not deployed | RPO minutes, RTO tens of minutes to hours | Low |
| Warm standby | A scaled-down but fully functional copy running all the time | RPO seconds to minutes, RTO minutes | Medium |
| Multi-site active-active | Full capacity in both Regions, both serving traffic | RPO near zero, RTO near zero | Highest |

At failover time, pilot light needs to start (or scale up) application servers. Warm standby needs only to scale up. Active-active only needs to shift traffic away from the failed Region.

### Building blocks for DR

- **Data replication**: S3 Cross-Region Replication, RDS cross-Region read replicas, Aurora Global Database (typical replication lag under a second and managed Regional failover), DynamoDB global tables (multi-active replication), EBS snapshot copies, EFS replication, FSx replication.
- **Backups**: AWS Backup with cross-Region and cross-account copy and a locked vault.
- **Server replication**: **AWS Elastic Disaster Recovery (DRS)** continuously replicates servers (physical, virtual or EC2) to a low-cost staging area and launches recovery instances on demand, with an RPO in seconds and an RTO in minutes. It supports on-premises to AWS and Region to Region.
- **Infrastructure as code**: CloudFormation or Terraform to recreate the environment quickly. StackSets deploy to many accounts and Regions.
- **Traffic management**: Route 53 failover, weighted or latency routing with health checks. Global Accelerator can shift traffic across Regions without waiting for DNS TTLs. Route 53 Application Recovery Controller coordinates failover.
- **Configuration and secrets**: replicate AMIs, parameters, secrets (Secrets Manager multi-Region replicas) and KMS keys (multi-Region keys).

### Choosing a strategy

Start from the RPO and RTO, then check the cost. If the RTO is hours and the RPO is a day, backup and restore may be enough. If the RPO is minutes and the RTO under an hour, pilot light or warm standby with database replication fits. If the business cannot tolerate even minutes, use active-active, accepting the complexity of data consistency (for example DynamoDB global tables or Aurora Global Database with write forwarding). Also consider **service quotas** in the DR Region: you must have quota and capacity, which is why some teams use On-Demand Capacity Reservations in the DR Region.

### Testing

A plan not tested is a hope. Run regular failover exercises, test restores from backup, measure the actual RTO and RPO, and keep runbooks in a place that stays available when the primary Region is down. Automate failback.

## How it works in practice

For the hospital group (RPO 5 minutes, RTO 1 hour) choose **pilot light or warm standby**. A sensible design:

1. In the primary Region (Frankfurt) keep the three-AZ architecture.
2. In a second Region (Ireland) create an Aurora Global Database secondary cluster, a replica of the S3 bucket with CRR, a copy of AMIs and the stack defined with CloudFormation.
3. Keep a minimal warm standby: one small application instance and the ALB in Ireland, with the Auto Scaling group at a minimum of 1 and a prepared launch template.
4. Create a Route 53 failover record with a health check on the primary ALB, and a runbook for promoting the database.
5. On failure: promote the secondary Aurora cluster, scale the ASG to production size (raise the minimum), and let Route 53 send traffic to Ireland.

```bash
# promote the Aurora secondary Region during a disaster
aws rds failover-global-cluster --global-cluster-identifier scheduling-global \
  --target-db-cluster-identifier arn:aws:rds:eu-west-1:111122223333:cluster:scheduling-ie \
  --allow-data-loss

# scale up the standby application tier
aws autoscaling update-auto-scaling-group --auto-scaling-group-name sched-ie \
  --min-size 6 --desired-capacity 6
```

Also copy backups to a locked vault in a separate account, because replication copies mistakes and ransomware as faithfully as good data. Run a game day each quarter and record the measured RTO.

## Common pitfalls

- **Treating replication as backup.** A deleted or encrypted record replicates too. Keep point-in-time backups.
- **Skipping quotas in the DR Region.** You cannot launch 200 instances if the quota is 20.
- **Relying on console steps during a disaster.** Automate and test runbooks.
- **Choosing active-active without a data strategy.** Conflicting writes need clear rules.
- **Setting RPO and RTO by guess.** Get them from the business with cost trade-offs.
- **Forgetting dependencies.** DNS, identity, secrets and certificates must exist in the DR Region too.

## Exam focus

- Compute which DR strategy matches a given RPO and RTO and budget.
- Recognize the services for each pattern: AWS Backup, Elastic Disaster Recovery, Aurora Global Database, DynamoDB global tables, S3 CRR, Route 53.
- Distinguish backup, replication and high availability.
- Plan for quotas, capacity and testing in the recovery Region.
- Know that pilot light keeps data and core services running, warm standby keeps a scaled-down full copy.

## Summary

- RPO measures tolerable data loss. RTO measures tolerable downtime.
- The four patterns are backup and restore, pilot light, warm standby and active-active.
- Lower RPO and RTO need more continuous replication and running capacity, and cost more.
- Elastic Disaster Recovery replicates servers continuously for fast recovery.
- Backups in a separate account and Region protect against deletion and ransomware.
- Test failover and failback regularly.
