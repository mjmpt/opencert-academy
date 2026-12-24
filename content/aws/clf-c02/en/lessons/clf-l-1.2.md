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
  - url: https://docs.aws.amazon.com/cli/latest/reference/wellarchitected/get-workload.html
    title: "get-workload (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["Get an existing workload", "ReviewOwner"]
  - url: https://docs.aws.amazon.com/wellarchitected/latest/APIReference/API_ListAnswers.html
    title: "ListAnswers API and error responses (AWS documentation)"
    checked: 2026-12-24
    expect: ["ResourceNotFoundException", "The requested resource was not found"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/wellarchitected/list-answers.html
    title: "list-answers (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["List of answers for a particular workload and lens", "PillarId"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Dental-Booking Workload Postmortem
A SaaS booking platform for dental clinics suffered two major incidents in one quarter: a tired engineer broke a load balancer with a 02:00 manual console click, and a single database server failed with no standby, causing a five-hour backup restore. Meanwhile, the monthly AWS invoice climbed 40% despite flat traffic. Running an **AWS Well-Architected Framework** review classifies every gap across its **six pillars** and turns architecture trade-offs into prioritized fixes.
:::

## The six pillars of the AWS Well-Architected Framework

The **AWS Well-Architected Framework** guides teams to build **secure, reliable, efficient, cost-effective, and sustainable** cloud systems. Know all six pillars cold and recognize which failure or best practice belongs to each:

| Pillar | Primary focus | Signature design principles & practices | Dental-booking finding |
|---|---|---|---|
| **1. Operational Excellence** | Run and monitor systems; improve processes continuously | Perform operations as code, make **frequent, small, reversible changes**, refine runbooks, learn from blameless post-incident reviews | 02:00 manual console change to production load balancer |
| **2. Security** | Protect data, identities, and systems | Strong identity foundation (least privilege, MFA), traceability via logs, security at all layers, encrypt in transit and at rest | Three engineers sharing one admin login |
| **3. Reliability** | Recover automatically from failure and meet demand | Test recovery procedures, **automatically recover from failure**, scale horizontally across multiple AZs, stop guessing capacity | Single database with no Multi-AZ standby; restores never tested |
| **4. Performance Efficiency** | Use computing resources efficiently as requirements evolve | Democratize advanced technologies (managed/serverless), go global in minutes, experiment with right resource types | Selecting optimal compute/storage tiers for latency |
| **5. Cost Optimization** | Avoid unnecessary spend while delivering business value | Implement Cloud Financial Management, adopt consumption model, measure overall efficiency, right-size and stop idle workloads | Dev/test instances left running 24x7; 40% bill spike on flat traffic |
| **6. Sustainability** | Minimize environmental and energy impact of cloud workloads | Maximize resource utilization, adopt managed/shared services, select efficient hardware, delete unneeded data/logs | Retaining raw logs indefinitely in hot storage |

## Core cloud design principles tested across pillars

- **Design for failure**: assume disks, instances, and AZs will fail and architect automatic failover.
- **Decouple components**: place queues (such as Amazon SQS) between tiers so a slow worker never crashes the front end.
- **Implement elasticity & think parallel**: scale out horizontally with many right-sized instances instead of buying one giant server.
- **Automate**: deploy via Infrastructure as Code and CI/CD pipelines so every change is repeatable and reversible.

## Conducting reviews with the free AWS Well-Architected Tool

The **AWS Well-Architected Tool** in the AWS Management Console is **free** and supports specialized **Lenses** (such as Serverless, SaaS, or Generative AI). A review is a constructive architectural conversation, not a pass/fail audit, that surfaces **High-Risk Issues (HRIs)**, records intentional pillar trade-offs, and tracks progress across saved **milestones**.

```text
Booking-app Well-Architected review top 3 fixes:
1. Reliability:            Enable Multi-AZ standby DB + quarterly restore drills (trade-off: higher DB cost accepted)
2. Operational Excellence: Replace manual console edits with reviewed Infrastructure-as-Code pipelines
3. Cost Optimization:      Auto-stop dev/test environments outside business hours
Next sprint (Security):    Retire shared admin login -> individual IAM Identity Center accounts + MFA
```

## Verify the clinic review before prioritizing a finding

The Well-Architected Tool records review answers for a named workload. A read-only check can confirm that the clinic team is looking at the intended workload and then inspect the Reliability pillar's answer summaries. The fixture below uses a fictional ID and local simulated output. These commands do not update a workload, change an answer, create a milestone, or send an AWS request. In a real account, use the approved read-only identity and verify the Region and workload owner before relying on the result.

```oca-lab
{
  "id": "clf-l-1-2-wellarchitected-terminal",
  "type": "terminal",
  "title": "Inspect the clinic Well-Architected review",
  "prompt": "Confirm the Dental Booking Platform workload and owner in us-east-1. Then list only its Reliability pillar answers for the Well-Architected lens.",
  "trademark": "Illustrative local AWS CLI fixture based on AWS CLI documentation. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with or endorsed by Amazon Web Services.",
  "promptText": "aws-cloudshell$",
  "hostTitle": "AWS CloudShell read-only review",
  "envBadge": "Simulated local fixture",
  "welcome": "Clinic review snapshot. Expected workload: Dental Booking Platform, owner Clinic Cloud Team, Region us-east-1. No AWS request is sent.",
  "helpText": "Task 1 confirms the workload name, owner and deployment Region. Task 2 reads Reliability answers in the current review. Neither task creates a Well-Architected milestone or saves a change in AWS.",
  "commands": {
    "aws wellarchitected list-answers --region us-west-2 --workload-id a1b2c3d4e5f678901234567890abcdef --lens-alias wellarchitected --pillar-id reliability --query '{WorkloadId:WorkloadId,LensAlias:LensAlias,AnswerSummaries:AnswerSummaries[].{PillarId:PillarId,QuestionId:QuestionId,QuestionTitle:QuestionTitle,IsApplicable:IsApplicable,Risk:Risk}}' --output json": "An error occurred (ResourceNotFoundException) when calling the ListAnswers operation: Workload not found in us-west-2.",
    "aws wellarchitected list-answers --region us-east-1 --workload-id a1b2c3d4e5f678901234567890abcdef --lens-alias wellarchitected --pillar-id security --query '{WorkloadId:WorkloadId,LensAlias:LensAlias,AnswerSummaries:AnswerSummaries[].{PillarId:PillarId,QuestionId:QuestionId,QuestionTitle:QuestionTitle,IsApplicable:IsApplicable,Risk:Risk}}' --output json": "{\n  \"WorkloadId\": \"a1b2c3d4e5f678901234567890abcdef\",\n  \"LensAlias\": \"wellarchitected\",\n  \"AnswerSummaries\": [\n    {\n      \"PillarId\": \"security\",\n      \"QuestionId\": \"clinic-access-review-01\",\n      \"QuestionTitle\": \"Review workload access\",\n      \"IsApplicable\": true,\n      \"Risk\": \"MEDIUM\"\n    }\n  ]\n}"
  },
  "tasks": [
    {
      "id": "verify-clinic-workload",
      "prompt": "Task 1: identify the clinic workload. Check that WorkloadId is the fixture ID, WorkloadName is Dental Booking Platform, ReviewOwner is Clinic Cloud Team, and AwsRegions contains us-east-1.",
      "hint": "aws wellarchitected get-workload --region us-east-1 --workload-id a1b2c3d4e5f678901234567890abcdef --query 'Workload.{WorkloadId:WorkloadId,WorkloadName:WorkloadName,ReviewOwner:ReviewOwner,AwsRegions:AwsRegions,Environment:Environment}' --output json",
      "accept": [
        "^aws wellarchitected get-workload --region us-east-1 --workload-id a1b2c3d4e5f678901234567890abcdef --query 'Workload\\.\\{WorkloadId:WorkloadId,WorkloadName:WorkloadName,ReviewOwner:ReviewOwner,AwsRegions:AwsRegions,Environment:Environment\\}' --output json$"
      ],
      "output": "{\n  \"WorkloadId\": \"a1b2c3d4e5f678901234567890abcdef\",\n  \"WorkloadName\": \"Dental Booking Platform\",\n  \"ReviewOwner\": \"Clinic Cloud Team\",\n  \"AwsRegions\": [\n    \"us-east-1\"\n  ],\n  \"Environment\": \"PRODUCTION\"\n}",
      "success": "The workload name, owner, ID, and Region match the clinic ticket. This confirms which review you queried; it does not prove that the architecture meets a pillar practice.",
      "diagnostics": [
        {
          "match": "^aws wellarchitected list-answers",
          "why": "Verify the workload name and review owner first. Then inspect the pillar answers for this exact workload ID and Region."
        },
        {
          "match": "^aws wellarchitected get-workload",
          "why": "Keep the exact workload ID, us-east-1 Region, and query fields so the name, owner, and scope can be checked."
        }
      ]
    },
    {
      "id": "inspect-reliability-answers",
      "prompt": "Task 2: after the identity check, list this workload's Well-Architected lens answers for the Reliability pillar and inspect the returned risk values.",
      "hint": "aws wellarchitected list-answers --region us-east-1 --workload-id a1b2c3d4e5f678901234567890abcdef --lens-alias wellarchitected --pillar-id reliability --query '{WorkloadId:WorkloadId,LensAlias:LensAlias,AnswerSummaries:AnswerSummaries[].{PillarId:PillarId,QuestionId:QuestionId,QuestionTitle:QuestionTitle,IsApplicable:IsApplicable,Risk:Risk}}' --output json",
      "accept": [
        "^aws wellarchitected list-answers --region us-east-1 --workload-id a1b2c3d4e5f678901234567890abcdef --lens-alias wellarchitected --pillar-id reliability --query '\\{WorkloadId:WorkloadId,LensAlias:LensAlias,AnswerSummaries:AnswerSummaries\\[\\]\\.\\{PillarId:PillarId,QuestionId:QuestionId,QuestionTitle:QuestionTitle,IsApplicable:IsApplicable,Risk:Risk\\}\\}' --output json$"
      ],
      "output": "{\n  \"WorkloadId\": \"a1b2c3d4e5f678901234567890abcdef\",\n  \"LensAlias\": \"wellarchitected\",\n  \"AnswerSummaries\": [\n    {\n      \"PillarId\": \"reliability\",\n      \"QuestionId\": \"clinic-recovery-review-01\",\n      \"QuestionTitle\": \"Test recovery procedures\",\n      \"IsApplicable\": true,\n      \"Risk\": \"HIGH\"\n    },\n    {\n      \"PillarId\": \"reliability\",\n      \"QuestionId\": \"clinic-change-review-02\",\n      \"QuestionTitle\": \"Manage change automation\",\n      \"IsApplicable\": true,\n      \"Risk\": \"MEDIUM\"\n    }\n  ]\n}",
      "success": "The query is limited to Reliability and returns two simulated answer summaries. HIGH and MEDIUM are review risk values, not outage probability, test results, or proof that a control works. Read the underlying answer and supporting evidence before setting a remediation priority.",
      "diagnostics": [
        {
          "match": "^aws wellarchitected list-answers --region us-west-2",
          "why": "The workload ID belongs to us-east-1. A ResourceNotFoundException in us-west-2 does not tell you anything about the recorded Reliability answers in the correct Region."
        },
        {
          "match": "^aws wellarchitected list-answers --region us-east-1 --workload-id a1b2c3d4e5f678901234567890abcdef --lens-alias wellarchitected --pillar-id security",
          "why": "Security is a different pillar. This task asks for Reliability evidence, so use --pillar-id reliability."
        },
        {
          "match": "^aws wellarchitected list-answers",
          "why": "Keep the verified workload ID, Region, official wellarchitected lens alias, reliability pillar, and the five requested answer-summary fields."
        }
      ]
    }
  ]
}
```

The two commands answer different questions. `get-workload` checks the workload record, including its name, review owner, and associated AWS Regions. `list-answers` returns summaries for a selected lens, with `PillarId`, `QuestionTitle`, applicability, and a risk value such as `HIGH` or `MEDIUM`. The `QuestionId` strings in this simulated output are fictional clinic fixture IDs, not AWS best-practice IDs. A `HIGH` rating is a finding to investigate, not a measured failure probability, and an answer summary is not a recovery test. For the database finding, the clinic still needs a controlled restore exercise that records recovery time and verifies sample bookings. Define a stop condition and a tested recovery path before a production change; the review record helps organize that work but does not roll back an architecture change for you.

## Turning six pillar findings into an ordered change plan

The clinic team should avoid treating every review answer as an equally urgent project. It can rank work by customer impact, likelihood, and the amount of time needed to reduce exposure, then attach an owner and proof to each item. For this incident, the first sprint addresses reliability because a five-hour database restore directly prevents bookings. The team tests a restore from a recent backup in an isolated environment, records the recovery time, and verifies that a sample booking and its audit record are present. Only after the restore procedure is repeatable does it schedule a Multi-AZ design change. A standby can reduce the effect of an Availability Zone failure, but it is not a substitute for backups or a restore test.

The second priority is operational excellence. The load balancer change that caused the 02:00 incident should move into a reviewed Infrastructure as Code pipeline. A test account or staging environment can validate the change before production, and the deployment should support a known previous version. The acceptance evidence is a successful deployment, a failed-change rollback exercise, and an audit trail that identifies the reviewer and operator. This reduces manual variation; it does not prove that the application is secure or that the database can recover.

The third priority investigates the 40% bill increase while traffic stayed flat. Cost Explorer can help the owner group spend by service, account, or tag. The team should compare the same date ranges and check for idle development instances, storage growth, and unexpected data transfer before changing production capacity. A target might be to explain at least 95% of monthly spend by owner and service and to stop a named development environment outside its approved window. That is a clinic control, not a framework threshold.

Security and sustainability still receive tracked actions even if they are not the first production change. For Security, replace the shared administrator identity with named identities, MFA, and least-privilege roles, then confirm CloudTrail records show distinct principals for a test administrative action. For Sustainability, set a retention decision for raw logs and measure whether queries still have the data they need after older copies move to a lower-cost storage class or expire. For Performance Efficiency, load-test a representative appointment search and compare the selected instance or managed-service configuration against the latency target. Do not select a larger instance from CPU alone if database waits or a slow external dependency explain the delay.

A practical review worksheet therefore has six rows, each with a risk statement, evidence, an owner, a due date, and a retest. The tool records the team's answers and milestones, while the team remains responsible for confirming that a proposed fix works. A high-risk finding is a prompt for investigation and prioritization, not proof that the service is currently failing. Likewise, accepting a trade-off should include a reason and a revisit condition. The clinic might accept higher database cost to improve recovery, then revisit the choice after two quarters of measured restore and availability results.

:::predict Predict before checking: a team adds a Multi-AZ standby database to improve recovery after an instance or zone failure, accepting that its estimate doubles. Which two pillars are in deliberate trade-off, and which free AWS console tool tracks this decision and resulting milestones?
**Reliability** (gained) versus **Cost Optimization** (traded off), documented and tracked using the free **AWS Well-Architected Tool**.
:::

:::warning Common Well-Architected exam traps
- **Putting encryption or IAM under Reliability**: identity, logging, and encryption belong to **Security**; failover, backups, and recovery belong to **Reliability**.
- **Forgetting Sustainability**: it is the sixth pillar and frequently appears in questions about maximizing utilization, deleting stale data, or selecting energy-efficient instances.
- **Confusing Performance Efficiency with Cost Optimization**: picking faster/better-matched compute or serverless for latency is **Performance Efficiency**; lowering spend for the same business output is **Cost Optimization**.
:::

:::exam-lens CLF-C02 Domain 1 (clf-1.2) checkpoints
- Memorize all **six pillars**: **Operational Excellence**, **Security**, **Reliability**, **Performance Efficiency**, **Cost Optimization**, and **Sustainability**.
- Match practices accurately: operations as code / small reversible changes -> **Operational Excellence**; tested failover & Multi-AZ -> **Reliability**; least privilege & encryption -> **Security**; maximizing utilization & deleting unused data -> **Sustainability**.
- Know that the **AWS Well-Architected Tool** is **free**, uses **Lenses**, identifies High/Medium risk issues, and records trade-offs and milestones.
:::
