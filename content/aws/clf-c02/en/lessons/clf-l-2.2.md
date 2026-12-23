---
id: clf-l-2.2
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-2.2]
lang: en
title: "Security, governance and compliance: Artifact, encryption, CloudTrail and Config"
summary: "Where to find AWS compliance reports, how data is encrypted in transit and at rest with AWS KMS, and which services record activity, configuration and audit evidence."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/artifact/latest/ug/what-is-aws-artifact.html
    title: "What is AWS Artifact? (AWS documentation)"
    checked: 2026-11-24
    expect: ["on-demand downloads of aws security and compliance documents"]
  - url: https://docs.aws.amazon.com/kms/latest/developerguide/overview.html
    title: "AWS Key Management Service (AWS documentation)"
    checked: 2026-11-24
    expect: ["create and control the keys used to encrypt and sign your data"]
  - url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/cloudtrail-user-guide.html
    title: "What Is AWS CloudTrail? (AWS documentation)"
    checked: 2026-11-24
    expect: ["auditing"]
  - url: https://docs.aws.amazon.com/config/latest/developerguide/WhatIsConfig.html
    title: "What Is AWS Config? (AWS documentation)"
    checked: 2026-11-24
    expect: ["configuration"]
  - url: https://docs.aws.amazon.com/audit-manager/latest/userguide/what-is.html
    title: "What is AWS Audit Manager? (AWS documentation)"
    checked: 2026-11-24
    expect: ["evidence"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Annual PCI DSS Assessment Checklist
A payments processor preparing for its PCI DSS audit must deliver three artifacts fast: (1) independent proof that AWS's underlying infrastructure meets PCI DSS, (2) proof that stored card data is encrypted with customer-controlled keys, and (3) a timeline showing *who* opened a Security Group port on the 14th of last month plus *what* the Security Group looked like before and after. Each question maps cleanly to a dedicated AWS governance service.
:::

## Matching compliance, encryption, and audit services to exact questions

| Audit or governance question | AWS Service | Key exam facts |
|---|---|---|
| *"Where do I download AWS SOC, ISO, or PCI DSS audit reports and sign a BAA?"* | **AWS Artifact** | **Free** on-demand self-service downloads of AWS security/compliance reports and agreements (proves **AWS's** side only) |
| *"How do we create and control keys encrypting data at rest in S3, EBS, and RDS?"* | **AWS KMS** | Hardware-backed key management (**AWS owned**, **AWS managed**, or **Customer managed keys** with custom key policies & rotation; never leaves KMS in plaintext) |
| *"Who made API call `AuthorizeSecurityGroupIngress`, when, and from what IP?"* | **AWS CloudTrail** | Records API/console/CLI/SDK activity; **Event History** keeps **90 days** free; create an **organization trail** to S3 (or CloudTrail Lake) for long-term retention |
| *"What did Security Group `sg-0a1b` look like before/after, and does it violate our rules?"* | **AWS Config** | Records resource **configuration history** over time; **Config rules** & **Conformance Packs** evaluate ongoing compliance |
| *"How is the API performing right now, and should ops be paged?"* | **Amazon CloudWatch** | Operational **metrics, logs, and alarms** (NOT API audit history) |
| *"How do we continuously gather and map evidence to PCI DSS or HIPAA frameworks?"* | **AWS Audit Manager** | Automated continuous audit evidence collection mapped directly to compliance frameworks |
| *"How do we aggregate security findings across accounts in one dashboard?"* | **AWS Security Hub** | Central posture view combining GuardDuty, Inspector, Macie, and standard checks |

For multi-account governance at scale, pair these tools with **AWS Organizations** (**Service Control Policies / SCPs** setting maximum account guardrails) and **AWS Control Tower** (automated landing-zone setup with pre-packaged guardrails).

## Encryption in transit, encryption at rest, and AWS KMS key types

- **In transit**: enforce **TLS** between clients, load balancers, AWS endpoints, and internal databases.
- **At rest**: Amazon S3 encrypts new objects by default; pair EBS, RDS, and S3 with **AWS KMS** for centralized key governance:
  - **AWS owned keys**: managed transparently by AWS across accounts (zero key visibility/cost).
  - **AWS managed keys**: created in your account for a specific AWS service (viewable and auditable, policy managed by AWS).
  - **Customer managed keys**: full customer control over **key policies**, rotation schedules, enabling/disabling, and CloudTrail usage logs (ideal for PCI DSS evidence).

## Querying API changes during an audit investigation

```bash
# Find who modified a Security Group via AWS CloudTrail
aws cloudtrail lookup-events \
  --lookup-attributes AttributeKey=EventName,AttributeValue=AuthorizeSecurityGroupIngress \
  --max-results 20
```

Combine that CloudTrail output (*who* + *when* + *source IP*) with the **AWS Config** configuration timeline (*exact before/after Security Group rules*) to satisfy auditors in minutes instead of days.

:::predict Predict before checking: an auditor asks to see **every configuration change** made to an EC2 Security Group over the past six months AND whether any EBS volume in the account is unencrypted. Which AWS service answers both questions directly?
**AWS Config.** **CloudTrail** logs *who called which API*; **AWS Config** tracks the resulting **resource configuration history** over time and continuously evaluates **Config rules** (such as checking whether all EBS volumes are encrypted).
:::

:::warning Compliance & audit exam traps
- **Treating AWS Artifact as proof of your own application compliance**: Artifact covers **AWS-managed infrastructure** only; check each compliance program's *Services in Scope* list too.
- **Confusing CloudTrail, Config, and CloudWatch**: **CloudTrail = Who did what (API audit)**; **Config = What it looked like & rule compliance**; **CloudWatch = Performance metrics, logs, and alarms**.
- **Relying solely on CloudTrail Event History for 1-year audits**: Event History retains only **90 days**; configure a **trail** writing to S3 for multi-year retention.
:::

:::exam-lens CLF-C02 Domain 2 (clf-2.2) checkpoints
- Know **AWS Artifact** (free on-demand compliance reports & agreements) and **AWS Audit Manager** (continuous framework evidence collection).
- Separate **CloudTrail** (API activity audit, 90-day Event History vs S3 trail), **AWS Config** (configuration timeline & compliance rules), and **CloudWatch** (operational metrics/logs/alarms).
- Know **AWS KMS** for creating/controlling encryption keys (**AWS owned**, **AWS managed**, **Customer managed**) and TLS for encryption in transit.
:::
