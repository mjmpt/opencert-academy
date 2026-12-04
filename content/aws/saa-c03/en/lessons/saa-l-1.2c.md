---
id: saa-l-1.2c
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.2]
lang: en
title: "Threat detection and governance services: GuardDuty, Macie, Inspector, Security Hub, Config and CloudTrail"
summary: "Choose the AWS security services that detect threats, find sensitive data, scan for vulnerabilities and record activity."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/guardduty/latest/ug/what-is-guardduty.html
    title: "What is Amazon GuardDuty?"
    checked: 2026-11-23
    expect: ["threat detection"]
  - url: https://docs.aws.amazon.com/macie/latest/user/what-is-macie.html
    title: "What is Amazon Macie?"
    checked: 2026-11-23
    expect: ["sensitive data"]
  - url: https://docs.aws.amazon.com/inspector/latest/user/what-is-inspector.html
    title: "What is Amazon Inspector?"
    checked: 2026-11-23
    expect: ["vulnerabilit"]
  - url: https://docs.aws.amazon.com/securityhub/latest/userguide/what-is-securityhub.html
    title: "What is AWS Security Hub?"
    checked: 2026-11-23
    expect: ["security hub"]
  - url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/cloudtrail-user-guide.html
    title: "What is AWS CloudTrail?"
    checked: 2026-11-23
    expect: ["cloudtrail"]
  - url: https://docs.aws.amazon.com/config/latest/developerguide/WhatIsConfig.html
    title: "What is AWS Config?"
    checked: 2026-11-23
    expect: ["aws config"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A logistics firm receives an alert from a customer: an EC2 instance in its account is contacting a known cryptocurrency mining pool. Nobody noticed for a week. The security lead also discovers that an S3 bucket holds customer spreadsheets with national ID numbers, that several AMIs run vulnerable packages and that nobody can tell which person deleted a security group last month. The team has budget for managed services, not for building a detection pipeline.

## What you need to know

The exam describes many security services by use case. A reliable way to separate them is to ask what question each one answers.

| Question | Service |
|---|---|
| Is someone attacking or misusing my account or workloads right now? | Amazon GuardDuty |
| Where is sensitive data stored in S3? | Amazon Macie |
| Are my instances, container images and Lambda functions vulnerable? | Amazon Inspector |
| What is the combined security posture across accounts and services? | AWS Security Hub |
| Who called which API, from where and when? | AWS CloudTrail |
| What is the configuration of my resources and has it drifted from the rules? | AWS Config |
| What caused a finding and how far did it spread? | Amazon Detective |

### Amazon GuardDuty

GuardDuty is a managed threat detection service. It analyses CloudTrail management and data events, VPC Flow Logs, DNS query logs and, with optional protection plans, S3 data events, EKS audit logs and runtime activity, RDS login activity, Lambda network activity and malware in EBS volumes or S3 objects. It uses threat intelligence feeds and machine learning and produces findings with severity. You do not install agents for the basic data sources and you do not need to enable the logs yourself. In an organization, one delegated administrator account can enable GuardDuty for all member accounts. Findings can trigger EventBridge rules that invoke Lambda or Systems Manager to isolate an instance.

### Amazon Macie

Macie discovers and protects sensitive data in Amazon S3. It inventories buckets, flags public or unencrypted ones, and runs discovery jobs that use managed data identifiers (for example credit card numbers and national IDs) and custom identifiers. Results are findings that go to Security Hub and EventBridge. Use Macie when the requirement is "find personally identifiable information in S3".

### Amazon Inspector

Inspector scans for software vulnerabilities and unintended network exposure in Amazon EC2 instances, container images in Amazon ECR and AWS Lambda functions. It runs continuously and rescans when a new vulnerability is published or the workload changes. Findings include a risk score based on exploitability and exposure. EC2 scanning uses the Systems Manager agent, or an agentless method for instances without it.

### AWS Security Hub

Security Hub collects findings from GuardDuty, Inspector, Macie, Firewall Manager, IAM Access Analyzer and partner products, normalizes them in a standard format and runs automated checks against standards such as the AWS Foundational Security Best Practices and the CIS AWS Foundations Benchmark. It provides a score and a single place to see trends across accounts and Regions.

### AWS CloudTrail

CloudTrail records API calls and console actions as events. **Management events** (control plane, for example `CreateBucket`) are logged by default into the 90-day event history. **Data events** (for example S3 `GetObject` and Lambda `Invoke`) cost extra and must be enabled. A **trail** delivers events to S3, optionally to CloudWatch Logs, and can cover all Regions and the whole organization. Turn on log file validation to detect tampering, encrypt with KMS and send logs to a separate log archive account with restricted access. CloudTrail Lake offers SQL queries over events.

### AWS Config

Config records configuration changes of supported resources and keeps a history. **Config rules** evaluate resources against desired settings (for example "S3 buckets must have encryption enabled" or "security groups must not allow 0.0.0.0/0 on port 22"). **Remediation actions** use Systems Manager Automation documents to fix noncompliance. **Conformance packs** bundle rules. Aggregators collect data from many accounts.

### Other services in the same family

- **Amazon Detective** builds a graph from CloudTrail, VPC Flow Logs and GuardDuty findings to investigate root cause.
- **IAM Access Analyzer** finds resources shared outside your zone of trust and unused access.
- **AWS Systems Manager Patch Manager** applies patches. Inspector finds the vulnerability, Patch Manager fixes it.
- **Amazon Security Lake** centralizes security data in a standard format (OCSF) in your account.

## How it works in practice

Response plan for the mining incident, built from managed services:

1. Enable GuardDuty in all accounts and Regions with the organization's delegated administrator. Findings such as `CryptoCurrency:EC2/BitcoinTool.B!DNS` appear in the console.
2. Create an EventBridge rule that matches high-severity GuardDuty findings.
3. Target a Lambda function (or SSM Automation) that swaps the instance's security group for an isolation group, snapshots the volumes and tags the instance.
4. Enable Macie on the bucket with the spreadsheets and run a discovery job. Fix the bucket with encryption and a tighter policy.
5. Enable Inspector for EC2 and ECR. Use the findings to prioritize patching and build a new golden AMI.
6. Check the CloudTrail event history for `DeleteSecurityGroup` and read `userIdentity` to find who did it.
7. Use Config to see what the security group looked like before the change and add a rule to alert on open SSH.

An EventBridge event pattern for GuardDuty findings with severity 7 or higher:

```json
{
  "source": ["aws.guardduty"],
  "detail-type": ["GuardDuty Finding"],
  "detail": { "severity": [{ "numeric": [">=", 7] }] }
}
```

Look up an event from the CLI:

```bash
aws cloudtrail lookup-events \
  --lookup-attributes AttributeKey=EventName,AttributeValue=DeleteSecurityGroup \
  --max-results 5
```

## Common pitfalls

- **Using GuardDuty to find sensitive data.** That is Macie. GuardDuty finds threats.
- **Expecting CloudTrail to alert.** It records. Pair it with CloudWatch metric filters, EventBridge or GuardDuty.
- **Leaving data events off.** Management events do not show who read an S3 object.
- **Keeping trails in the same account as the attackers can reach.** Send logs to a locked log archive account.
- **Confusing Config with CloudTrail.** CloudTrail is who did what. Config is what the resource looks like and whether it complies.
- **Enabling services in one Region only.** Threats appear in unused Regions too.

## Exam focus

- Map a requirement to GuardDuty, Macie, Inspector, Security Hub, Detective, Config or CloudTrail.
- Design automated remediation with EventBridge, Lambda and Systems Manager.
- Centralize logs and findings across accounts with organization-level features.
- Protect audit logs with validation, KMS encryption and a separate account.
- Choose Config rules for compliance drift and CloudTrail for API audit.

## Summary

- GuardDuty detects threats from logs and feeds, Macie finds sensitive data in S3, Inspector finds vulnerabilities.
- Security Hub aggregates findings and checks standards. Detective helps with investigation.
- CloudTrail records API activity. Management events are on by default in event history, data events are opt-in.
- Config tracks resource state and evaluates rules, with optional remediation.
- EventBridge connects findings to automated response.
- Enable services across all accounts and Regions through the organization.
