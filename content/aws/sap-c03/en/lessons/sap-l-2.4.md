---
id: sap-l-2.4
exam: sap-c03
exam_version: "exam guide for SAP-C03 (no version number or date shown on the guide pages read)"
objective_ids: [sap-2.4]
lang: en
title: "Designing architectures to meet compliance requirements: logging, residency and evidence"
summary: "Central trails survive workload account compromise. Prevention, detection and evidence are three separate layers. Residency includes every copy of the data, not only the primary. Data events are scoped to sensitive stores to control cost. Retention must cover the audit window or evidence disappears."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/what_is_cloudtrail.html
    title: "What is AWS CloudTrail (AWS)"
    checked: 2026-12-10
    expect: ["cloudtrail"]
  - url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/cloudtrail-concepts.html
    title: "CloudTrail concepts (AWS)"
    checked: 2026-12-10
    expect: ["management events", "data events"]
  - url: https://docs.aws.amazon.com/config/latest/developerguide/config-essentials.html
    title: "AWS Config (AWS)"
    checked: 2026-12-10
    expect: ["aws config"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/access-control-block-public-access.html
    title: "Blocking public access to Amazon S3 storage (AWS)"
    checked: 2026-12-10
    expect: ["block public access"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-endpoints.html
    title: "VPC endpoints and PrivateLink concepts (Amazon VPC)"
    checked: 2026-12-10
    expect: ["vpc endpoints", "privatelink"]
  - url: https://docs.aws.amazon.com/audit-manager/latest/userguide/what-is.html
    title: "What is AWS Audit Manager (AWS)"
    checked: 2026-12-10
    expect: ["audit manager"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A payments company must prove to its regulator that administrators are authenticated with MFA, API activity is logged for a year in Region, cardholder data never leaves approved Regions, and public exposure of storage is impossible by policy. Auditors will sample accounts without warning. You need an architecture where compliance controls are preventive, detective and evidentiary at once.
:::

## What you need to know

### Logging that survives account compromise

AWS CloudTrail records AWS API calls as management events by default in a trail, and optionally data events for services such as S3 and Lambda at higher volume and cost. An organisation trail created from the management account or a delegated administrator logs every member account into a central S3 bucket in the log archive account, where workload administrators cannot stop logging or delete history. Log file integrity validation uses digest files so tampering is detectable. CloudTrail Lake and delivery to CloudWatch Logs or EventBridge support querying and alerting, such as root usage alerts and console sign in without MFA alerts.

Compliance logging design specifies scope, retention and protection together. Management events cover the control plane the auditor samples. Data events are enabled selectively for sensitive stores whose object access must be proven. Retention in S3 uses lifecycle rules into archive classes after the hot period, with Object Lock where regulation requires immutability for a period. SCPs deny cloudtrail:StopLogging and trail deletion outside the security role. A trail that a workload admin can switch off in the account it monitors fails the evidence requirement regardless of what it logs while running.

Evidence retention interacts with incident and legal processes in ways a simple retention number hides. A one year log retention satisfies a regulator minimum, yet an investigation opened in month thirteen into month eleven activity needs logs that lifecycle rules may have moved to archive classes with retrieval latency, which must be planned into investigation runbooks. Object Lock retention modes differ in whether even the account root can shorten retention, so the mode choice is a legal architecture decision recorded with counsel rather than a default. Deletion after retention expires must also reach derived copies such as CloudTrail Lake event data stores, Athena query results exports and SIEM ingested copies, or the organisation retains regulated records beyond policy in its analytics tier. Regional delivery of global service events adds another subtlety, because a trail configured for a home Region may miss events the auditor samples in another context unless the organisation trail scope is designed and tested. These edges are where compliance answers separate from checklist answers.

### Preventive compliance through SCPs, endpoints and encryption policy

Preventive controls make non compliant states hard to create. SCPs restrict Regions, deny unencrypted storage creation paths where conditions support it, and require approved conditions such as aws:PrincipalOrgID on sensitive resource policies. S3 Block Public Access at account level removes public exposure as a reachable state. VPC endpoint policies and S3 bucket policies with aws:SourceVpce and organisation conditions prevent exfiltration paths that bypass the network perimeter. KMS policies and grants limit decrypt principals per data class. These controls compose the compliance boundary an auditor can inspect as policy, not as interview answers.

Data residency is a placement and replication decision. Region restriction SCPs keep resources in approved Regions, S3 buckets and KMS keys are regional constructs that must be replicated deliberately, and backup copies, logs and replicas each count as data locations to govern. A cross Region backup copy into an unapproved Region can fail residency even when the primary is compliant. Global services complicate the picture because some report a home Region and store metadata globally, which the design must acknowledge with the regulator rather than hide. Residency answers name every copy: primary, replica, backup, log archive and support artefact.

### Detective controls and auditor evidence

Detective controls prove the preventive controls work. AWS Config rules evaluate encryption, public access and logging settings continuously, Security Hub scores accounts against standards the regulator recognises, and GuardDuty, Macie and Inspector add threat, data and vulnerability evidence. Audit Manager assessments assemble control evidence from these automated sources plus reviewed manual evidence, organised per framework control. Sampling becomes a query over retained evidence instead of a scramble, provided retention periods cover the audit window and evidence accounts are tamper resistant.

Exception handling is part of compliance design. A control that fails without a waiver path encourages silent workarounds. Record exceptions with owner, expiry and compensating control in the governance system, and let Config record the non compliant state openly while the exception is active. Incident evidence joins the same trail: CloudTrail captures response actions, and timeline reconstruction relies on centralised logs surviving the compromised account. The professional compliance answer therefore pairs every requirement with a preventive mechanism, a detective mechanism and an evidence location, and states retention for each.

## How it works in practice

Create the organisation trail into the log archive account, lock public access, and restrict Regions and endpoint exfiltration paths. The command block creates a multi Region trail with integrity validation delivery shape.

```bash
aws cloudtrail create-trail --name org-trail --s3-bucket-name audit-log-archive-111122223333 --is-multi-region-trail --enable-log-file-validation --include-global-service-events --region us-east-1
```

Step 1: deliver an organisation trail from the delegated log archive account into its S3 bucket with log file validation, Object Lock retention for the regulatory period, and lifecycle transition to archive storage after the hot window.

Step 2: apply account level S3 Block Public Access in every workload account through the account baseline, and deny public ACL and policy changes with SCPs where exceptions are not approved.

Step 3: restrict workload accounts to approved Regions with an SCP on aws:RequestedRegion, route S3 and DynamoDB traffic through gateway endpoints with endpoint policies limited to the organisation, and require organisation conditions on sensitive bucket and key policies.

Step 4: enable Config conformance packs and Security Hub standards in a delegated security account, build the Audit Manager assessment for the framework, and run a sample evidence pull for one account before the auditor arrives.

### Comparison

| Requirement | Preventive mechanism | Detective and evidence mechanism |
| --- | --- | --- |
| Log all API activity immutably | SCP denies trail tampering, delegated log archive | Organisation trail with validation and Object Lock |
| No public storage exposure | Account Block Public Access and SCP denies | Config rules for public access settings |
| Data stays in approved Regions | Region restriction SCP and residency aware copies | Config evaluation of resource Regions |
| No exfiltration bypass paths | Endpoint and bucket policies by organisation | CloudTrail data events on sensitive stores |
| Auditor sampling without scramble | Retention aligned to audit window | Audit Manager assessments from automated evidence |

:::predict The auditor requests proof that a storage bucket stayed private throughout the quarter. Today’s configuration is compliant, but one account has no retained configuration history. What evidence gap remains?
The current state proves only the present configuration. It cannot establish the bucket’s state during earlier sampled dates without retained history. Enable and retain AWS Config recording for the relevant resource types, aggregate that history centrally, and preserve CloudTrail evidence of API changes in the log archive. Use a preventive control such as an SCP or Block Public Access to reduce the chance of public exposure, while a detective rule reports drift. Validate the retention period and access controls on the evidence store itself. The auditor can then compare sampled configuration states with change events and demonstrate both prevention and detection over time.
:::

:::warning Common pitfalls
- Logging into a bucket in the same workload account that an administrator being investigated can alter.
- Counting the primary resource Region for residency and forgetting backups, replicas and log copies.
- Enabling detective rules with no preventive SCP, so non compliant states are created freely and found later.
- Turning on data events for every store at high cost instead of scoping them to sensitive data.
- Letting exceptions live in chat threads with no owner, expiry or Config visibility.
:::

:::exam-lens Exam focus
- Log centrally under delegated administration with integrity validation and immutable retention.
- Prevent non compliant states with SCPs, Block Public Access and endpoint policies.
- Govern every data copy for residency, including backups and logs.
- Prove controls with Config, Security Hub and Audit Manager evidence.
- Handle exceptions as recorded, expiring waivers with compensating controls.
:::

## Summary

- Central trails survive workload account compromise.
- Prevention, detection and evidence are three separate layers.
- Residency includes every copy of the data, not only the primary.
- Data events are scoped to sensitive stores to control cost.
- Retention must cover the audit window or evidence disappears.
