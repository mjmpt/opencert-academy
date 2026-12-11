---
id: sap-l-2.4b
exam: sap-c03
exam_version: "exam guide for SAP-C03 (no version number or date shown on the guide pages read)"
objective_ids: [sap-2.4]
lang: en
title: "Compliance architectures for regulated workloads: frameworks, data protection and lifecycle"
summary: "['Audit scope follows regulated data wherever copies land.', 'Macie answers where sensitive data actually is.', 'Shared central tooling can serve separate regulated scopes.', 'Retention and disposal are controls with evidence, not housekeeping.', 'Break glass paths need alarms and review to stay provable.']"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/macie/latest/user/what-is-macie.html
    title: "What is Amazon Macie (AWS)"
    checked: 2026-12-10
    expect: ["macie"]
  - url: https://docs.aws.amazon.com/inspector/latest/user/what-is-inspector.html
    title: "Amazon Inspector (AWS)"
    checked: 2026-12-10
    expect: ["inspector"]
  - url: https://docs.aws.amazon.com/guardduty/latest/ug/what-is-guardduty.html
    title: "What is Amazon GuardDuty (AWS)"
    checked: 2026-12-10
    expect: ["guardduty"]
  - url: https://docs.aws.amazon.com/detective/latest/adminguide/what-is-detective.html
    title: "What is Amazon Detective (AWS)"
    checked: 2026-12-10
    expect: ["detective"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lifecycle-mgmt.html
    title: "Managing the lifecycle of objects (Amazon S3)"
    checked: 2026-12-10
    expect: ["lifecycle"]
  - url: https://docs.aws.amazon.com/aws-backup/latest/devguide/what-is-backup.html
    title: "What is AWS Backup (AWS)"
    checked: 2026-12-10
    expect: ["aws backup"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## Scenario

A health technology provider and a card payment processor share one platform team. Both face external audits, one for health data handling and one for payment card controls, and both store regulated data in the same accounts as ordinary application data. The team needs segregation, discovery of sensitive data, vulnerability evidence and retention that satisfies two different audit calendars. You need a compliance architecture that separates regulated scopes without duplicating the whole platform.

## What you need to know

### Scope segregation for regulated data

Compliance scope is an architecture boundary. Regulated data belongs in dedicated accounts with stricter SCPs, private subnets only, customer managed KMS keys per data class, and no shared database with ordinary data. A cardholder data environment and a health data environment can share central logging and security tooling while keeping workload data separated, which keeps audit scope small and evidence focused. Network design supports scope: regulated tiers sit in private subnets reached through load balancers and endpoints, with egress controlled by endpoint policies and NAT inspection where required. Account separation by regulation is often the cheapest audit reduction available.

Framework mapping translates regulation text into controls the cloud can enforce. Payment card requirements map to MFA, encryption in transit and at rest, logging retention, vulnerability scanning and network segmentation evidence. Health data requirements map to access control, audit trails, encryption, integrity controls and workforce access reviews. The design document pairs each requirement with the AWS mechanism, the Config rule or Security Hub control that evidences it, and the retention period. Shared controls such as central logging serve both frameworks, while scope specific controls remain in the regulated accounts. The exam expects this mapping discipline rather than naming a framework and stopping.

Framework mapping gains credibility when shared and scope specific controls are distinguished explicitly. Central logging, MFA backed identity and Config aggregation are shared controls whose evidence serves both audit programmes, while segregation, encryption per dataset and scanning cadence differ by scope. Mixing the two categories in one control list causes teams to apply the stricter scope control everywhere at unnecessary cost, or the looser shared control inside regulated scope at audit risk. Data discovery findings need a disposition workflow with the same rigour: a Macie finding in a general bucket is either moved into regulated scope with its controls, masked or deleted under retention rules, or accepted as a documented exception with an owner, and each disposition leaves evidence. Vulnerability scanning cadence similarly maps to framework expectations, so scanner scope is provably complete for in scope assets, including containers and instances created by pipelines after the last manual inventory. Continuous scope proof, shared control reuse and dataset level retention together form the audit architecture both regulators can sample.

### Data discovery and protection services

Amazon Macie uses machine learning and pattern matching to discover sensitive data such as personal information and payment card numbers in S3, reporting findings per bucket and object. It answers where regulated data actually sits, which is frequently broader than the design assumed. AWS Config and Security Hub then track the protective state of those buckets, such as encryption and public access settings. Inspector provides vulnerability evidence for instances and container images, which audit programmes require on a cadence. Detective supports investigation by correlating GuardDuty findings, VPC flow logs and CloudTrail events when an incident touches regulated scope.

Data protection extends to lifecycle. S3 Object Lock supports retention and legal hold needs, lifecycle rules expire data whose retention ended, and backup plans under AWS Backup copy regulated snapshots only to approved vaults and Regions. Deletion is a compliance act too: expiring data on schedule, crypto shredding by destroying a dedicated KMS key where the design supports it, and recording deletion in the evidence trail. Discover, protect, monitor and expire are the four verbs a regulated data design must cover, and each maps to named services and evidence.

### Continuous evidence instead of audit season projects

External audits sample evidence across a period, so controls must operate continuously and retain proof. Security Hub standard scores trend over time, Config history shows configuration state at any sampled date, and CloudTrail in the log archive preserves API evidence beyond the window. Audit Manager assessments keep control evidence organised between audits, and change records from the pipeline link deployments to approvals. Quarterly access reviews through Identity Center outputs and Access Analyzer unused access reports provide the workforce access evidence both health and payment audits request.

Operational failure modes are predictable. Regulated data creeping into a general purpose bucket defeats account segregation until Macie finds it, which is why discovery runs continuously rather than at audit time. Emergency access paths bypassing MFA create unprovable gaps, so break glass access is vaulted, alarmed and reviewed after use. Vendor and support access into regulated accounts needs scoped permission sets with expiry. The professional compliance design treats audit readiness as a by product of daily architecture: segregated scope, central immutable evidence, continuous discovery and expiring exceptions.

## How it works in practice

Segregate regulated accounts, run Macie discovery over data buckets, and keep vulnerability evidence from Inspector current. The command block enables Macie for the account so discovery findings feed the compliance review.

```bash
aws macie2 enable-macie --status ENABLED --region us-east-1
aws macie2 get-macie-session --region us-east-1
```

Step 1: move regulated datasets into dedicated accounts with private only networking, per class KMS keys and Region restriction SCPs. Keep central logging, Config aggregation and Security Hub in the security account serving both scopes.

Step 2: enable Macie in the regulated accounts and review buckets with sensitive data findings. Remediate unexpected locations by moving data into scope or deleting it under retention rules, and repeat discovery on a schedule.

Step 3: enable Inspector for EC2 and container image scanning, route findings into Security Hub, and set remediation due dates that satisfy the audit cadence for each framework.

Step 4: apply lifecycle and Object Lock policies per dataset with retention aligned to the stricter applicable requirement, test a restore from the regulated vault, and assemble Audit Manager evidence for a sampled control from each framework.

### Comparison

| Control need | Health data mapping example | Payment card mapping example |
| --- | --- | --- |
| Access control and MFA | Workforce access reviews and unique identities | MFA for administrative and remote access |
| Encryption | At rest with managed keys, in transit with TLS | Strong cryptography for stored and transmitted account data |
| Audit logging | Information system activity records retained | Logs retained and reviewed for in scope systems |
| Vulnerability handling | Risk analysis and patching evidence | Quarterly internal and external scan evidence |
| Data lifecycle | Retention and disposal procedures | Retention limits and secure disposal proof |

The table is the decision shortcut for this lesson. Read the scenario back against it and name the row that matches the constraint stated in the ticket, not the row that sounds most familiar.

## Common pitfalls

- Mixing regulated and ordinary data in shared buckets, which expands audit scope to everything.
- Running data discovery once before an audit and missing sensitive data that arrives later.
- Treating a vulnerability scan report as remediation, with findings ageing past audit deadlines.
- Keeping backups and replicas outside the approved Regions while the primary stays in scope.
- Using break glass access routinely with no alarm or post use review.

## Exam focus

- Segregate regulated data into dedicated accounts with stricter preventive controls.
- Map each framework requirement to a mechanism, a detective control and retained evidence.
- Run Macie discovery continuously and remediate out of scope sensitive data.
- Govern retention, Object Lock, backup copies and secure deletion per dataset.
- Keep evidence continuous so audits sample history instead of triggering projects.

## Summary

- Audit scope follows regulated data wherever copies land.
- Macie answers where sensitive data actually is.
- Shared central tooling can serve separate regulated scopes.
- Retention and disposal are controls with evidence, not housekeeping.
- Break glass paths need alarms and review to stay provable.
