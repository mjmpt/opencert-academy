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
    checked: 2026-11-24
    expect: ["continuous block-level replication"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A hospital group has 220 servers in an old datacenter whose contract ends in 18 months. Some applications are vendor packages with yearly licenses. Some are in-house Java applications on Linux. A VMware cluster runs about 60 small virtual machines. A few systems have had no logins for years. The CIO asks for a migration plan that covers people, budget and risk, not only servers, and wants each application placed in a clear bucket before the steering committee meets next month.

## What you need to know

### Why migrate

The exam asks you to understand the benefits of moving to AWS, not only the mechanics. AWS lists benefits of cloud adoption such as reduced business risk, improved environmental, social and governance (ESG) performance, increased revenue and increased operational efficiency. In the hospital's case, the end of the datacenter contract is the trigger, but the business case is faster delivery of new patient services, fewer outages and less staff time on hardware.

### The AWS Cloud Adoption Framework (AWS CAF)

The **AWS CAF** organizes AWS guidance for a cloud transformation into **six perspectives**. Each perspective groups capabilities and has its own stakeholders. A migration that only plans the technical side usually stalls on budget, skills or governance.

| Perspective | Stakeholders | Example concern |
|---|---|---|
| **Business** | CEO, CFO, business owners | Cloud spend linked to business outcomes |
| **People** | HR, team leads, staff | Training, new roles, culture and change management |
| **Governance** | CIO, program managers, risk officers | Portfolio, budget, benefits tracking, risk and compliance |
| **Platform** | Architects, engineers | Landing zone, network, environments, patterns |
| **Security** | CISO, security team | Identity, detection, data protection, incident response |
| **Operations** | Operations and support teams | Monitoring, incident handling, patching, capacity |

Business, people and governance are the business capabilities. Platform, security and operations are the technical capabilities. The CAF also describes transformation domains (technology, process, organization and product) and a set of phases: envision, align, launch and scale.

### The seven migration strategies

AWS Prescriptive Guidance lists seven common migration strategies, often called the 7 Rs. You pick one per application after looking at its value, cost and risk.

| Strategy | What happens | Typical effort |
|---|---|---|
| **Rehost** (lift and shift) | Move the server as it is to Amazon EC2 | Low; fastest path |
| **Relocate** | Move a whole VMware environment to VMware Cloud on AWS without changes to the VMs | Low |
| **Replatform** (lift and reshape) | Make small changes to use a managed service, such as a database on Amazon RDS | Medium |
| **Refactor** (re-architect) | Redesign the application to use cloud-native features such as serverless or containers | High; most benefit long term |
| **Repurchase** (drop and shop) | Replace the application with a SaaS product | Medium; license and data move |
| **Retain** (revisit) | Keep it where it is for now, often because of a dependency or recent investment | None now |
| **Retire** | Switch it off because nobody needs it | Lowest; saves money at once |

### Services that move workloads and data

- **AWS Transform MGN** (formerly AWS Application Migration Service) performs continuous block-level replication of source servers to AWS. You launch test instances, check them, then cut over. It is the main service for rehost. Older study material uses the former name.
- **AWS Database Migration Service (AWS DMS)** moves databases with minimal downtime, between the same or different engines. The source stays online during the move.
- **AWS DataSync** copies file data over the network from on-premises storage to AWS storage services such as Amazon S3 and Amazon EFS.

## How it works in practice

The migration lead runs a discovery exercise and sorts the 220 servers into a portfolio sheet.

```text
Application portfolio (220 servers)

Bucket       Count  Examples                          Tool
Retire         18   Old reporting servers, no logins   none, archive data first
Retain          6   Lab system tied to local devices   stays, revisit in year 2
Relocate       60   VMware cluster (small VMs)         VMware Cloud on AWS
Rehost         92   In-house Java apps on Linux        AWS Transform MGN
Replatform     24   Self-managed PostgreSQL servers    Amazon RDS, AWS DMS
Repurchase     12   Old email and HR packages          SaaS products
Refactor        8   Appointment booking API            serverless redesign, phase 2

Wave plan
  Wave 1: retire (frees licenses and rack space)
  Wave 2: rehost and relocate (meets the contract deadline)
  Wave 3: replatform and repurchase
  Wave 4: refactor after the datacenter exit
```

### Cutover for a rehosted server

For each Java server, the team installs the replication agent. AWS Transform MGN copies the disks continuously to a staging area in the target account. The team launches a test instance, checks the application, and schedules a cutover in a change window. At cutover, replication catches up, the team launches the final instance, updates DNS and keeps the source server off but intact for a rollback period.

### Covering the people side

Using the People perspective, HR and team leads plan training for the operations staff before wave 2. The Governance perspective sets a budget per wave and a benefit to track, such as hours saved on patching. The Security perspective defines the account structure and logging before the first server moves. This is what the CIO meant by "not only servers".

## Common pitfalls

- **Rehosting everything by default.** Rehost is fast, but some applications are better retired or replaced, which saves more money.
- **Confusing relocate with rehost.** Relocate moves a whole VMware estate to VMware Cloud on AWS without touching the VMs. Rehost moves individual servers to EC2.
- **Planning only the technical perspectives.** Skipped training and missing budget ownership stop migrations as often as technical problems.
- **Mixing up the migration services.** Server replication is AWS Transform MGN. Databases are AWS DMS. File data over the network is AWS DataSync.
- **Forgetting retain.** Keeping an application on premises for now is a valid, documented decision.

## Exam focus

- Name the six AWS CAF perspectives and tell business ones from technical ones.
- Match a short description to one of the seven migration strategies.
- Recognize the benefits of cloud adoption that AWS lists, such as lower business risk and better operational efficiency.
- Choose the right service for moving servers, databases or file data.
- Know that the People perspective covers training, roles and change management.

## Summary

- The AWS CAF groups adoption guidance into six perspectives: business, people, governance, platform, security and operations.
- The seven strategies are rehost, relocate, replatform, refactor, repurchase, retain and retire.
- Each application gets its own strategy after looking at value, effort and risk.
- AWS Transform MGN rehosts servers with continuous block-level replication; AWS DMS moves databases with little downtime.
- A migration plan covers people, budget and governance as well as servers.
