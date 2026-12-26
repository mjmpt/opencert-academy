---
id: soa-l-4.2c
exam: soa-c03
exam_version: "exam guide revision history lists 1.0 (2025-09-30), 1.1 (2026-06-01), 1.2 (2026-10-29)"
objective_ids: [soa-4.2]
lang: en
title: "Configuring and remediating findings from Security Hub, GuardDuty, Inspector and Config"
summary: "Use AWS Security Hub CSPM to gather findings from the detection services, then triage, remediate and verify each finding without losing the audit trail."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/securityhub/latest/userguide/what-is-securityhub.html
    title: "Introduction to AWS Security Hub CSPM"
    checked: 2026-12-08
    expect: ["Security Hub CSPM", "security standards"]
  - url: https://docs.aws.amazon.com/guardduty/latest/ug/what-is-guardduty.html
    title: "What is Amazon GuardDuty?"
    checked: 2026-12-08
    expect: ["GuardDuty", "threat detection service"]
  - url: https://docs.aws.amazon.com/inspector/latest/user/what-is-inspector.html
    title: "What is Amazon Inspector?"
    checked: 2026-12-08
    expect: ["Inspector", "vulnerability management service"]
  - url: https://docs.aws.amazon.com/config/latest/developerguide/conformance-packs.html
    title: "Conformance packs for AWS Config"
    checked: 2026-12-08
    expect: ["conformance pack", "remediation"]
review:
  expert: { by: "", date: "" }
status: draft
---

:::brief Scenario
On Monday morning the security operations channel shows forty new findings. Three are critical: a GuardDuty finding about unusual API calls from an unknown address, an Inspector finding on a container image with a known vulnerability, and an AWS Config finding that an S3 bucket allows public read. A Security Hub summary shows the same resources under several standards. Your job is to decide which findings need action today, fix them, and show that the fixes stuck. The change window is Tuesday night, and the production team wants a list of each finding, its owner, and its status.

This lesson covers the detection and reporting services that feed Domain 4.2. Each service finds a different kind of problem. Security Hub collects the results into one view, and it scores accounts against standards. Your work is to triage, remediate, and verify. The exam asks which service reports which kind of issue, and what the next step should be.
:::

## What you need to know

### What each service finds

Amazon GuardDuty is a threat detection service. It monitors AWS data sources and logs, including CloudTrail management events, VPC flow logs from Amazon EC2 instances, and DNS logs, and it creates security findings from them. A GuardDuty finding describes suspicious behavior, such as an unusual API call or a credential used from an unexpected place. It is not a list of misconfigurations.

Amazon Inspector is a vulnerability management service. It scans Amazon EC2 instances, container images in Amazon ECR, and Lambda functions for software vulnerabilities and unintended network exposure. An Inspector finding names the vulnerable package or the exposed port, and it points to the resource.

AWS Config records resource configurations and evaluates them against rules. A Config finding says that a setting fails a rule, such as a bucket that allows public read. Conformance packs bundle Config rules and remediation actions. Config can remediate some failing resources, but you decide when automatic remediation is safe for production.

AWS Security Hub CSPM collects findings from these services and from others into one view. It runs checks against security controls, and it supports security standards, including the AWS Foundational Security Best Practices standard. Security Hub generates control findings to show how your resources match each standard. It also aggregates findings from several accounts and Regions when you set it up across the organization.

### Triage: which finding first

A finding has a severity and a resource. Triage combines both with exposure. A critical finding on a resource that is reachable from the internet and holds restricted data comes first. A low finding on a test resource can wait. Use the finding's workflow status to record the decision, so the team does not repeat the work. A finding that is accepted as a risk should carry a reason and an owner.

Do not close a GuardDuty finding because the activity stopped. Check CloudTrail for the principal, because a stopped activity can still have changed a policy or created a new access key.

### Remediation and verification

Remediation changes the resource. Verification checks that the change worked and that the finding moves to resolved. For a Config finding, the rule re-evaluates the resource after the change. For an Inspector finding, the patch or image update must be followed by a new scan. For a GuardDuty finding, the evidence is a CloudTrail trail of the actions, and the fix often includes rotating a credential or removing a role session.

Security Hub shows the state across accounts. Use it to show the auditor that the count of open critical findings fell, and keep the list of each finding with its owner and status.

### Comparison

| Service | Finds | Typical finding | Your first action |
|---|---|---|---|
| GuardDuty | Suspicious behavior in logs and events | Unusual API call from an unknown address | Check CloudTrail for the principal, then contain |
| Inspector | Software vulnerabilities and network exposure | Vulnerable package on an EC2 instance or ECR image | Patch or rebuild the image, then rescan |
| AWS Config | Settings that fail a rule | Bucket allows public read | Fix the setting or run the remediation action |
| Security Hub CSPM | Collected results against standards | Control failed in a standard | Triage the underlying finding in its source service |

## How it works in practice

Start by checking that the services are on and that Security Hub receives the findings from them. These commands show the detectors and the Security Hub status in the current Region.

```bash
aws guardduty list-detectors
aws securityhub describe-hub
aws inspector2 list-coverage --max-results 20
```

The `describe-hub` command returns the hub ARN when Security Hub is enabled. If it returns an error, the hub is not enabled in that Region, and findings from other Regions will not appear in the summary.

Next, pull the critical findings from Security Hub for the triage list. The filter below selects active findings with the severity label `CRITICAL`.

```bash
aws securityhub get-findings \
  --filters '{"SeverityLabel":[{"Value":"CRITICAL","Comparison":"EQUALS"}],"RecordState":[{"Value":"ACTIVE","Comparison":"EQUALS"}]}' \
  --max-items 50 \
  --query 'Findings[].{Title:Title,Resource:Resources[0].Id,Status:Workflow.Status}'
```

For the S3 bucket finding, check the Config rule that produced it. Then block public access on the bucket and update the finding's workflow status with the change reference.

```bash
aws s3api put-public-access-block \
  --bucket finance-exports-prod \
  --public-access-block-configuration \
  BlockPublicAcls=true,IgnorePublicAcls=true,BlockPublicPolicy=true,RestrictPublicBuckets=true

aws securityhub batch-update-findings \
  --finding-identifiers Id=finding-id-from-triage,ProductArn=arn:aws:securityhub:us-east-1::product/aws/config \
  --workflow '{"Status":"RESOLVED"}' \
  --note '{"Text":"Public access blocked, change CHG-1042","UpdatedBy":"cloudops"}'
```

The bucket and finding identifiers are examples. Use the values from your own account, and record the change ID from your ticket. Mark the finding resolved only after the Config rule shows compliant on the next evaluation.

For the GuardDuty finding, follow the containment steps in the finding's resource details, then query CloudTrail for the principal in the window of the finding. Record each action in the ticket. For the Inspector finding, rebuild the image with the patched package and rescan before you close the item.

Finally, export the list of findings with owner, status and change reference for the auditor. Do not include access keys or account secrets in the export.

:::warning Common pitfalls
- **Treating GuardDuty as a configuration scanner.** GuardDuty reports suspicious behavior. Use Config and Security Hub for configuration checks.
- **Closing a finding without a verification.** A finding should move to resolved after the resource is checked, not when a ticket is marked done.
- **Enabling Security Hub in one Region and expecting all Regions to appear.** Findings are per Region unless you set up aggregation.
- **Auto-remediating everything.** Automatic fixes can break production. Decide per rule whether the fix is safe.
- **Ignoring the principal in a GuardDuty finding.** A stopped activity can still have created access. Check CloudTrail before closing.
- **Sharing the export with secrets in it.** Export titles, resources and statuses, not credentials.
:::

:::exam-lens Exam focus
- Match each service to its finding type: GuardDuty for suspicious behavior, Inspector for vulnerabilities, Config for failed settings, Security Hub for collected results against standards.
- Triage by severity and exposure, and record accepted risks with a reason.
- Verify remediation with the source service, then update the workflow status.
- Know that Security Hub findings are per Region unless aggregation is set up.
- Choose a containment step for a GuardDuty finding, and check CloudTrail before closing it.
:::

:::predict Security Hub shows a critical public bucket control failure and an Inspector finding for a vulnerable package in an image that is not deployed. Which evidence should drive each remediation decision?
For the bucket, inspect the Config or Security Hub control evidence and verify the live bucket access settings before applying the approved block and checking reevaluation. For the image, use Inspector package and image details, then confirm deployment status with the workload owner. Severity matters, but exposure and resource context distinguish immediate containment from planned rebuild.
:::

## Summary

- GuardDuty reports suspicious behavior from logs and events, including CloudTrail management events and VPC flow logs.
- Inspector scans EC2 instances, ECR container images and Lambda functions for vulnerabilities and network exposure.
- AWS Config evaluates resource settings against rules, and conformance packs bundle rules and remediation actions.
- AWS Security Hub CSPM collects findings into one view, scores them against security standards, and can aggregate across accounts and Regions.
- Triage by severity and exposure, remediate, verify in the source service, then record the status and the change.
