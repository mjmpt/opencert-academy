---
id: clf-l-1.3
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-1.3]
lang: en
title: "Planning a migration: the AWS CAF and the migration strategies"
summary: "The benefits of moving to AWS, the six AWS CAF perspectives, the seven common migration strategies, and the services that move servers, databases and large data sets."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/whitepapers/latest/overview-aws-cloud-adoption-framework/welcome.html
    title: "An Overview of the AWS Cloud Adoption Framework (AWS whitepaper)"
    checked: 2026-11-24
    expect: ["AWS Cloud Adoption Framework (AWS CAF)"]
  - url: https://docs.aws.amazon.com/prescriptive-guidance/latest/large-migration-guide/migration-strategies.html
    title: "Migration strategies (AWS Prescriptive Guidance)"
    checked: 2026-11-24
    expect: ["Rehost", "Replatform", "Refactor", "Retire", "Retain", "Relocate", "Repurchase"]
  - url: https://docs.aws.amazon.com/mgn/latest/ug/what-is-application-migration-service.html
    title: "What is AWS Transform MGN? (AWS documentation)"
    checked: 2026-12-24
    expect: ["continuous block-level replication"]
  - url: https://docs.aws.amazon.com/prescriptive-guidance/latest/transitioning-from-vmware-to-the-aws-cloud/introduction.html
    title: "Transitioning from VMware to the AWS Cloud (AWS Prescriptive Guidance)"
    checked: 2026-12-24
    expect: ["no longer resold by AWS", "available through Broadcom"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 18-Month Datacenter Exit Plan
A hospital group must vacate an aging 220-server datacenter before its lease expires in 18 months. Its estate mixes 60 VMware VMs, 92 in-house Linux Java apps, 24 self-managed PostgreSQL servers, legacy email/HR vendor suites, 6 lab systems wired to local clinic hardware, and 18 forgotten servers with zero logins in two years. Delivering a smooth exit requires organizational alignment via the **AWS Cloud Adoption Framework (AWS CAF)**, per-app placement across the **7 Rs**, and the right AWS migration services.
:::

## The six perspectives of the AWS Cloud Adoption Framework (AWS CAF)

Technical migration plans routinely stall on funding, training, or risk sign-off. The **AWS CAF** structures cloud transformation across **six perspectives** (three **Business** capabilities and three **Technical** capabilities) across four phases (**Envision, Align, Launch, Scale**):

| Group | CAF Perspective | Typical stakeholders | Primary focus |
|---|---|---|---|
| **Business** | **Business** | CEO, CFO, product owners | Ensure cloud investments accelerate business outcomes (revenue, risk reduction, ESG, operational efficiency) |
| **Business** | **People** | HR, team leads, workforce | Bridge technology and business through **training**, skills, new roles, culture, and organizational change management |
| **Business** | **Governance** | CIO, program managers, risk officers | Cloud financial management, portfolio prioritization, benefits tracking, risk and compliance controls |
| **Technical** | **Platform** | Architects, platform engineers | Multi-account landing zone, networking, reusable patterns, CI/CD pipelines |
| **Technical** | **Security** | CISO, security engineers | Identity, detection, infrastructure/data protection, incident response |
| **Technical** | **Operations** | Ops & SRE teams | Monitoring, observability, incident/event management, patching, resilience |

## The seven migration strategies (the 7 Rs)

After discovering the portfolio, classify every application into one of seven strategies based on business value, deadline, and refactoring effort:

| Strategy | Nickname / meaning | Effort | Hospital portfolio example |
|---|---|---|---|
| **Rehost** | *Lift and shift* (move servers as-is to EC2) | Low / Fast | 92 in-house Java Linux servers moved rapidly before lease exit |
| **Relocate** | *Hypervisor-level lift and shift* (move a VMware cluster to a supported destination without modifying VMs) | Low application change | Assess whether the 60 small VMware VMs can move intact after the destination is confirmed |
| **Replatform** | *Lift, tinker, and shift* (swap in managed services without changing core app code) | Medium | 24 self-managed PostgreSQL databases moved to **Amazon RDS** |
| **Refactor** | *Re-architect* (redesign cloud-native with serverless/containers for agility & scale) | High | Core appointment-booking API redesigned in Phase 2 |
| **Repurchase** | *Drop and shop* (replace custom/legacy software with a SaaS offering) | Medium | Legacy email and HR packages replaced with SaaS |
| **Retain** | *Revisit* (keep on-premises for now due to hardware ties or compliance) | None now | 6 lab systems physically wired to local clinic devices |
| **Retire** | Decommission unused systems after owner approval | No application migration | Review dependencies and retention for 18 reporting servers before taking them offline |

## Matching AWS migration services to workloads

- **AWS Transform MGN** (formerly *AWS Application Migration Service*): **continuous block-level replication** of physical, virtual, or cloud servers into AWS for **Rehost** migrations with minimal downtime and rapid cutover testing.
- **AWS Database Migration Service (AWS DMS)**: migrates relational/NoSQL databases (homogeneous or heterogeneous) while keeping the source database online until final cutover.
- **AWS DataSync**: automated, accelerated online file transfer between on-premises NFS/SMB storage and **Amazon S3**, **Amazon EFS**, or **Amazon FSx**.

```text
Hospital 4-wave migration sequence:
- Wave 1 (Retire):                Validate dependencies, retention and service-owner approvals for the 18 candidates, then retire approved workloads
- Wave 2 (Rehost + Relocate):     AWS Transform MGN for 92 Java servers; 60 VMware VMs only if a supported relocation destination is confirmed
- Wave 3 (Replatform + Repurchase): AWS DMS -> Amazon RDS for 24 PostgreSQL DBs + SaaS email/HR
- Wave 4 (Refactor + Retain):     Modernize booking API post-exit; retain 6 hardware-bound lab systems
```

## Setting a reversible first-wave cutover with measurable evidence

The estate's VMware count identifies a relocation candidate, and the migration team must confirm the destination before it enters the approved schedule. AWS stopped selling new VMware Cloud on AWS subscriptions and renewals through AWS. For an existing supported arrangement, check vendor terms, destination capacity and connectivity. If the relocation path is unavailable, assess the VMs for individual rehosting or another suitable strategy.

The first application should be small enough to learn from and important enough to test the migration process. In this portfolio, the team can choose a low-risk internal reporting service from the 92 Linux Java servers, after confirming that the service owner agrees it is not one of the forgotten systems marked for retirement. AWS Transform MGN can continuously replicate supported source servers for a rehost path. The team still needs to assess networking, security groups, identity, licensing, DNS, and application dependencies before declaring the target ready.

Before a change window, record a baseline: normal request volume, error rate, response time, database lag if used, and the last known successful backup. Define a short validation script or checklist that checks service health, a representative read, an authorized write to a test record, and the expected downstream integration. Keep the source workload available during the first validation period if the application design and change plan permit it. The cutover is accepted only when the target passes the same checks and the service owner confirms the business workflow, not merely when the virtual machine boots.

For example, the change board might require 30 minutes of stable target health, a 95th-percentile response time under 500 milliseconds, no increase above 0.5 percentage points in application errors, and a successful test transaction. These are scenario-specific acceptance thresholds, not AWS service guarantees. If the threshold fails, stop adding production traffic, capture logs and replication status, and return DNS or routing to the source according to the approved plan. The exact rollback method depends on the application and on whether writes have begun on the target. Once two systems accept writes, a simple DNS reversal can create divergent data. A migration plan must state how to pause writes, reconcile or discard test data, and identify the authoritative copy.

After the window, compare source and target metrics and retain the evidence with the migration record. Confirm that the target backup completed, monitoring alerts route to the operations owner, and access follows the intended least-privilege design. Do not retire the source immediately just because the new instance is healthy. A defined observation period and a successful restore or recovery exercise give the team a safer point to remove old capacity. This is how the first rehost produces learning for later waves while keeping the exit deadline visible.

CAF perspectives make the cutover a coordinated change rather than a server-copy task. Platform owners prove that the landing zone, network routes, and account controls are ready. Security owners validate identity, logs, encryption, and incident response. Operations staff update alerts and runbooks. Business and Governance owners confirm the service objective, budget, risk decision, and benefit measure. People leaders make sure the team that will operate the target has practiced the new workflow. A migration can technically succeed while the organization is not ready to support it, so each perspective contributes evidence before the wave is called complete.

:::predict Predict before checking: a migration lead plans to move a 60-VM VMware cluster directly to **VMware Cloud on AWS** without altering guest operating systems or applications, and also plans to move a self-managed MySQL server onto **Amazon RDS** without changing application code. Name both 7 R strategies accurately.
**1. Relocate** (moving an entire VMware cluster at the hypervisor level to VMware Cloud on AWS). **2. Replatform** (making targeted cloud optimizations like moving a self-managed database to Amazon RDS without rewriting the core application).
:::

:::warning Common migration strategy traps
- **Confusing Rehost with Relocate**: **Rehost** moves individual servers to EC2 (often via AWS Transform MGN); **Relocate** shifts a VMware/container platform at the infrastructure/hypervisor layer (such as VMware Cloud on AWS).
- **Forgetting the People perspective**: skills training, new cloud roles, and organizational change management belong to the **People** perspective (Business group).
- **Ignoring Retire and Retain**: shutting off unused servers saves money instantly, and retaining hardware-bound systems is a deliberate, valid architectural choice.
:::

:::exam-lens CLF-C02 Domain 1 (clf-1.3) checkpoints
- Separate the **three Business CAF perspectives** (**Business, People, Governance**) from the **three Technical perspectives** (**Platform, Security, Operations**).
- Match every scenario cleanly to all **7 Rs**: **Rehost**, **Relocate**, **Replatform**, **Refactor**, **Repurchase**, **Retain**, and **Retire**.
- Match migration tools: **AWS Transform MGN** (servers via continuous block-level replication), **AWS DMS** (databases with minimal downtime), and **AWS DataSync** (online file transfers to S3/EFS/FSx).
:::
