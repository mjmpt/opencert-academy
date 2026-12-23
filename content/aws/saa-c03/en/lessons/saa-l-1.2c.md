---
id: saa-l-1.2c
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.2]
lang: en
title: "Threat detection and governance: GuardDuty, Macie, Inspector, Security Hub CSPM, Config and CloudTrail"
summary: "Match each AWS security service to the evidence it produces and verify a detection-to-review workflow with a training finding."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/guardduty/latest/ug/what-is-guardduty.html
    title: "What is Amazon GuardDuty?"
    checked: 2026-12-23
    expect: ["foundational data sources", "findings"]
  - url: https://docs.aws.amazon.com/cli/latest/userguide/cli_guardduty_code_examples.html
    title: "GuardDuty examples using AWS CLI"
    checked: 2026-12-23
    expect: ["get-findings", "detector-id"]
  - url: https://docs.aws.amazon.com/inspector/latest/user/what-is-inspector.html
    title: "What is Amazon Inspector?"
    checked: 2026-12-23
    expect: ["amazon ec2", "amazon ecr", "lambda"]
  - url: https://docs.aws.amazon.com/macie/latest/user/what-is-macie.html
    title: "What is Amazon Macie?"
    checked: 2026-12-23
    expect: ["sensitive data", "amazon s3"]
  - url: https://docs.aws.amazon.com/securityhub/latest/userguide/what-is-securityhub.html
    title: "Introduction to AWS Security Hub CSPM"
    checked: 2026-12-23
    expect: ["security hub cspm", "aggregation"]
  - url: https://docs.aws.amazon.com/config/latest/developerguide/WhatIsConfig.html
    title: "What is AWS Config?"
    checked: 2026-12-23
    expect: ["configuration", "compliance"]
  - url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/cloudtrail-user-guide.html
    title: "What is AWS CloudTrail?"
    checked: 2026-12-23
    expect: ["cloudtrail", "events"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief The security queue has several findings about the same account
A retailer receives a threat detection finding, an image vulnerability finding and a report that an S3 bucket contains sensitive data. Audit also asks who changed a security group. The response ticket must identify which service produced each signal, who owns the affected resource and how the team will verify that the issue is resolved.
:::

## Select the evidence source from the question

| Question | Service | Evidence |
|---|---|---|
| Is there activity that requires threat investigation? | Amazon GuardDuty | A threat detection finding with service, resource and event context |
| Which supported workload has a software vulnerability or unintended exposure? | Amazon Inspector | A finding for a supported EC2 instance, ECR image or Lambda function |
| Where might the S3 estate contain sensitive data? | Amazon Macie | Discovery results or a sensitive data finding |
| Did the current resource configuration meet the approved rule? | AWS Config | Configuration and compliance history for supported recorded resources |
| Who made a recorded API or account request? | AWS CloudTrail | An event with identity, time and the recorded API details |
| How can configured findings and security controls be reviewed from one place? | AWS Security Hub CSPM | Central findings and control results for configured accounts and Regions |

GuardDuty uses foundational sources that include CloudTrail management events, VPC flow logs associated with EC2 and DNS logs. Protection plans can add coverage for other relevant sources. Determine enablement and coverage for the accounts and Regions the team supports. A finding is a signal with context for a defender to review. It does not by itself prove business impact or identify the correct remediation. Compare a finding timestamp with approved changes, the affected account and the role session involved before deciding what action the incident requires.

Inspector scans supported workloads and reports software issues or exposure where covered. The response to a vulnerable image should include checking which digest is actually deployed, rebuilding from a suitable updated base and verifying the new deployed digest and rescan status. Fixing an image tag in a registry does not replace tasks already running older image layers. If an issue is documented but no practical fix is available, route the case through the organization's review process and record the affected workload separately from the service that reported it.

Macie can discover sensitive data in S3 using automated discovery or configured discovery jobs. Confirm the search scope and whether sampling applies. Use synthetic data for training and check that findings are delivered to the access-controlled review queue. Avoid including real personal data in investigation notes. A discovery finding can lead to checking which principals have access and whether the bucket, classification and retention owners can locate the object safely. It does not determine by itself which business group should see every implicated dataset.

## Retrieve a training finding from its source account and Region

The [AWS CLI GuardDuty example](https://docs.aws.amazon.com/cli/latest/userguide/cli_guardduty_code_examples.html) retrieves details for an existing finding. This adaptation only displays its ID, category, severity and last update. It assumes an existing detector and an approved training finding in a sandbox. Substitute the detector ID and finding ID from that sandbox in the correct Region. The command reads the finding and leaves its state unchanged.

```bash
detector_id='11111111111111111111111111111111'
finding_id='22222222222222222222222222222222'
aws guardduty get-findings --region eu-west-1 \
  --detector-id "$detector_id" --finding-ids "$finding_id" \
  --query 'Findings[].{Id:Id,Type:Type,Severity:Severity,UpdatedAt:UpdatedAt}' \
  --output json
```

Record the source service, finding ID, owning account, Region and timestamp. Compare them with the copy in the central system, if that integration is enabled. Verify the review workflow creates one incident for the expected finding and records an update on the same incident if it receives the finding again. A repeated event can be a later state of an existing finding. Deduplicate using the source's identifiers as appropriate and keep enough context to distinguish separate events that affect the same resource.

Test how the ticket gets an owner. For example, an ECR finding follows the application's deployment owner, while a data classification finding follows the data owner and cloud security team. A shared severe finding should reach the agreed incident workflow promptly. Write down what evidence the owner must capture at resolution, such as a fresh deployment identifier and a valid rescan or a corrected access policy and verification from the intended client. Assigning a ticket and proving recovery are different steps.

## Compare changes, current state and policy expectations

Use CloudTrail to identify the recorded activity that modified a security group and verify the identity and time. Use AWS Config for the supported resource's recorded configuration before or after a change, and for compliance against the expected rule. Inspect recording and delivery settings. Some object-level operations require data event collection, so verify the relevant event coverage before assuming the trail should contain a particular data access. If an event isn't present, use the recording settings and delivery status to assess what evidence is available.

Security Hub CSPM evaluates configured security standards and can aggregate findings from supported services and enabled accounts and Regions. Central review simplifies assigning owners, but the original detection service remains useful for detail. Before reporting organization-wide coverage, compare member accounts and Regions with the intended inventory and evaluate cases where the source service was disabled or unconfigured. Sample a synthetic finding in each important coverage segment and verify propagation through the configured integration. Also verify the absence of sensitive personal data in notifications and incident titles.

:::exam-lens Choose a service by the evidence needed
Use GuardDuty for threat detection, Inspector for supported workload findings, Macie for sensitive S3 data, Config for recorded configuration and CloudTrail for recorded activity. Use Security Hub CSPM to review configured controls and aggregated findings. Verify which account, Region and protection plan produced the evidence.
:::

## Hand off a finding with evidence and ownership

A responder should record the finding ARN, detector Region, source account, type, resource and event window. Keep raw workload identifiers in the restricted incident record. Use an approved test finding for the rehearsal. Assign one owner to preserve telemetry and an application owner to verify expected workload behavior. They can compare the finding window with the deployment timeline and decide whether the resource activity was expected.

Suppose a scheduled security group change occurred on an adjacent workload during the same hour. Retrieve the relevant API event from CloudTrail and compare its resource ID and timestamp with the GuardDuty resource. Then consult AWS Config history for the security group's state at the time. This establishes whether the changes involved the same workload. If the link cannot be made, keep the low-confidence observation in the timeline and avoid closing the case on that evidence alone.

Review closure in both the security team's queue and the affected account. A completed ticket should include remediation status, evidence from a follow-up check and an explicit owner for investigation of any remaining alert.
