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

## Scenario

A payments company prepares for its yearly PCI DSS assessment. The assessor sends a list with three items. First, proof that AWS itself meets PCI DSS for the infrastructure the company uses. Second, proof that stored card data is encrypted and that the company controls the keys. Third, a record of who changed the security group in front of the payment API on the 14th of last month, and what the group looked like before and after. The compliance manager forwards the list to the cloud team with a note: "Tell me which AWS service gives me each answer, and set it up so next year takes one afternoon."

## What you need to know

### Compliance documents: AWS Artifact

**AWS Artifact** gives on-demand downloads of AWS security and compliance documents, such as ISO certifications, PCI DSS attestations and SOC reports. These are reports from independent auditors about the controls AWS runs. Artifact is also where you review and accept agreements with AWS for your account or organization, for example a business associate addendum for health data. Access is through the console and is free.

Artifact proves what **AWS** is responsible for. It does not prove that your own configuration is compliant. You show your side with your own evidence, which is the shared responsibility model again.

### Compliance programs vary by service

AWS takes part in many compliance programs, and each program lists the services in scope. Before you put regulated data in a service, check that the service is listed for that program. A service that is fine for general data may not yet be in scope for a specific framework in your Region.

### Encryption in transit and at rest

- **In transit**: data moving between clients and AWS endpoints uses TLS. You also use TLS between your own components, for example from the application to the database.
- **At rest**: most AWS storage and database services can encrypt data on disk. Many now do it by default. Amazon S3, for example, encrypts new objects by default.

### AWS Key Management Service

**AWS KMS** lets you create and control the keys used to encrypt and sign your data. Keys are protected by hardware security modules and never leave KMS in plaintext. Other services, such as Amazon S3, Amazon EBS and Amazon RDS, call KMS to protect their data keys.

| Key type | Who manages it | Typical use |
|---|---|---|
| **AWS owned keys** | AWS, used across many accounts | Default encryption where you do not need to see or manage the key |
| **AWS managed keys** | AWS, in your account, for one service | Encryption with a key you can see in your account and audit |
| **Customer managed keys** | You | Your own key policy, rotation settings and the option to disable the key |

A **key policy** decides who can use and manage each key. For the assessor, customer managed keys show that the company controls access to card data keys, and every use of a key is logged in CloudTrail.

### Recording activity, configuration and evidence

Several services answer different audit questions. Learn them as a set.

| Service | Answers the question | Example |
|---|---|---|
| **AWS CloudTrail** | Who did what, when, from where? | The `AuthorizeSecurityGroupIngress` call by user dana at 22:41 |
| **AWS Config** | What did this resource look like over time, and does it follow my rules? | The security group before and after, and a rule that flags port 22 open to the world |
| **Amazon CloudWatch** | How is it performing, and should someone be alerted? | Metrics, logs and alarms for the payment API |
| **AWS Audit Manager** | How do I collect evidence and map it to a framework? | Evidence for PCI DSS controls gathered continuously |
| **AWS Security Hub** | Where are my security findings and how do I score against standards? | One view of findings across accounts |

### CloudTrail in more detail

CloudTrail records API activity in your account: console actions, CLI and SDK calls, and calls made by AWS services on your behalf. **Event history** in the console shows the last 90 days of management events at no extra cost. For longer retention you create a **trail** that delivers log files to an S3 bucket, or use CloudTrail Lake to query events.

### Config in more detail

AWS Config records the configuration of supported resources and keeps a history of changes. **Config rules** evaluate resources against desired settings, such as "all EBS volumes encrypted" or "no security group allows SSH from anywhere", and mark each resource compliant or noncompliant. **Conformance packs** group rules for a framework.

### Governance at scale

Larger companies also use **AWS Organizations** with service control policies to stop actions in all member accounts, and **AWS Control Tower** to set up a governed multi-account environment with guardrails. These come back in the access and billing lessons.

## How it works in practice

The cloud team answers the assessor item by item and automates the next year.

```text
Item 1: AWS PCI DSS evidence
  Console: AWS Artifact > Reports > search "PCI"
  Download the current attestation, store it in the audit folder

Item 2: Encryption of stored card data
  S3 bucket card-vault: default encryption SSE-KMS, customer managed key
  RDS database payments: storage encrypted with the same key family
  Key policy: only the payments-app role may decrypt
  Evidence: key policy JSON, Config rule results, CloudTrail Decrypt events

Item 3: Security group change on the 14th
  CloudTrail: event AuthorizeSecurityGroupIngress, user, source IP, time
  Config: configuration timeline of sg-0a1b2c3d, before and after
```

### Finding the change in CloudTrail

From the CLI, the engineer looks up the event by name:

```text
aws cloudtrail lookup-events --lookup-attributes AttributeKey=EventName,AttributeValue=AuthorizeSecurityGroupIngress --max-results 20
```

The result shows the user, the time, the source IP and the request parameters, which include the port and CIDR range that were added.

### Making next year easier

1. Create an **organization trail** so every account sends CloudTrail logs to one protected S3 bucket with a long retention.
2. Turn on **AWS Config** in every account and Region in use, with a conformance pack for the payment environment.
3. Set up an **AWS Audit Manager** assessment with the PCI DSS framework so evidence is collected continuously.
4. Keep the Artifact download step in the audit runbook, because the attestation is renewed each year.

## Common pitfalls

- **Using CloudTrail to answer "what did it look like".** CloudTrail records the API call. Config records the resulting configuration and compliance state.
- **Thinking Artifact proves your compliance.** It covers AWS controls only. Your own controls need your own evidence.
- **Relying on 90 days of Event history.** Audits often need a year or more; create a trail to S3.
- **Assuming every service is in scope for every program.** Check the services in scope list for the framework.
- **Treating CloudWatch as the audit log.** CloudWatch is for metrics, logs and alarms; CloudTrail is the record of API actions.

## Exam focus

- Know that AWS Artifact provides AWS compliance reports and agreements on demand.
- Tell CloudTrail (who did what), Config (resource state and rules) and CloudWatch (performance and alarms) apart.
- Describe encryption in transit and at rest, and the role of AWS KMS in managing keys.
- Recognize AWS Audit Manager for continuous evidence collection mapped to frameworks.
- Understand that compliance requirements differ by service and by program.

## Summary

- AWS Artifact gives free downloads of AWS audit reports and lets you accept agreements.
- AWS KMS creates and controls encryption keys; key policies control their use.
- CloudTrail records API activity; Event history covers 90 days, trails keep logs longer.
- AWS Config records configuration history and checks it against rules.
- Audit Manager collects evidence for frameworks; Security Hub gathers findings in one view.
