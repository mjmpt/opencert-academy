---
id: soa-l-3.2b
exam: soa-c03
exam_version: "exam guide revision history lists 1.0 (2025-09-30), 1.1 (2026-06-01), 1.2 (2026-10-29)"
objective_ids: [soa-3.2]
lang: en
title: "Automatic remediation of noncompliant resources with AWS Config"
summary: "AWS Config rules that evaluate resource configuration, and remediation actions that run a Systems Manager document to fix a noncompliant resource."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/config/latest/developerguide/remediation.html
    title: "Remediating noncompliant resources with AWS Config"
    checked: 2026-12-08
    expect: ["remediation action", "document", "ssm"]
  - url: https://docs.aws.amazon.com/systems-manager/latest/userguide/systems-manager-state.html
    title: "AWS Systems Manager State Manager"
    checked: 2026-12-08
    expect: ["association", "state manager"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A security audit finds that six S3 buckets in the data account allow public read access. Nobody approved it. The buckets were created by three different teams, and the fix must happen for every current bucket and for every new one. The change ticket asks for a rule that detects public buckets and a remediation that removes the public access, so the team does not depend on someone reading the audit report. Some buckets hold data that teams legitimately publish, so the rule must target only the buckets that should be private.
:::

## What you need to know

### AWS Config rules

AWS Config records the configuration of supported AWS resources and their changes over time. A **Config rule** evaluates those configurations against a required setting. A rule returns a compliance result for each resource: compliant or noncompliant. You can use AWS managed rules, which AWS provides for common checks, or custom rules.

Config rules help in two ways. They report drift from the required state, and they keep a history of when a resource changed. The history is useful in an audit, because it shows when a bucket became public and which change caused it.

### Remediation actions

A **remediation action** is a step that Config runs against a noncompliant resource. The documentation describes remediation as an action that runs a **Systems Manager Automation document**, which is an SSM document. You attach the remediation to a rule. When the rule finds a noncompliant resource, the remediation runs against that resource with the parameters you set.

Remediation can be manual or automatic. A manual remediation waits until someone starts it from the console or the API. An automatic remediation runs as soon as the rule marks the resource as noncompliant, and it can retry. Automatic remediation fixes the problem quickly, and it also removes the chance for a person to check the cause first. For a security control with clear intent, such as blocking public access, automatic remediation is common. For a control that has business impact, use manual remediation with approval.

The remediation runs with an IAM role. The role needs only the permissions that the document needs for the fix. A remediation role with broad permissions turns a configuration rule into a broad change tool.

### Choosing scope

Scope decides what the rule applies to. Use tags, resource types and exceptions to choose the buckets the rule evaluates. A bucket that must publish public files gets an exception tag, and the rule ignores it. Exceptions should be reviewed, because each one is a decision that a person made.

Keep the evaluation and the remediation separate in your thinking. The rule decides what is noncompliant. The remediation decides what to do about it. If the rule scope is too broad, the remediation changes resources that were correct.

### Comparing the tools

| Need | Tool | Note |
|---|---|---|
| Detect a setting that breaks policy | Config rule | Compliance result and history |
| Fix a noncompliant resource | Remediation action with an SSM document | Runs with its own IAM role |
| Keep a state on a schedule | State Manager association | Best for agent or software state |
| Run a fix once | Automation runbook | Started on demand |

## How it works in practice

The team builds one rule and one remediation for the public bucket case.

1. Enable AWS Config in the data account, with recording for S3 buckets.
2. Attach an AWS managed rule that checks for public read access on buckets. Scope it with the exception tag `public-by-design=true`, which the data team applies to the buckets that should publish files.
3. Attach a remediation action that runs `Custom-BlockS3PublicAccess`, a team-owned SSM Automation document that blocks public access on the noncompliant bucket. The remediation role has only the S3 permissions that the document uses.
4. Set the remediation to manual for the first two weeks, then switch to automatic once the team trusts the results.

With the AWS CLI v2:

```bash
aws configservice describe-compliance-by-config-rule \
  --config-rule-names s3-bucket-public-read-prohibited \
  --compliance-types NON_COMPLIANT

aws configservice put-remediation-configurations --remediation-configurations '[{
  "ConfigRuleName": "s3-bucket-public-read-prohibited",
  "TargetType": "SSM_DOCUMENT",
  "TargetId": "Custom-BlockS3PublicAccess",
  "TargetVersion": "1",
  "Parameters": {
    "AutomationAssumeRole": {"StaticValue": {"Values": ["arn:aws:iam::111122223333:role/ConfigRemediationS3"]}},
    "S3BucketName": {"ResourceValue": {"Value": "RESOURCE_ID"}}
  },
  "Automatic": false,
  "MaximumAutomaticAttempts": 3,
  "RetryAttemptSeconds": 60
}]'
```

The first command lists the buckets that the rule marks as noncompliant. Check the list against the exception tags before you remediate, because a bucket with the exception tag should not appear here. The second command attaches the remediation. The `Automatic` value is `false`, so the team starts each remediation by hand during the trial period. The `RESOURCE_ID` placeholder is filled by Config from the noncompliant resource, which is why the parameter uses a resource value.

Start a manual remediation for one bucket with `aws configservice start-remediation-execution --config-rule-name s3-bucket-public-read-prohibited --resource-keys resourceType=AWS::S3::Bucket,resourceId=my-bucket-name`. Then check the Automation execution in Systems Manager, and recheck compliance in Config.

After the trial, set `Automatic` to `true` in a new configuration, and keep the same role and scope. Record the change and the date in the ticket, so that a reviewer can see when the automatic fix went live.

:::warning Common pitfalls
1. **Remediation role with broad permissions.** The role should allow only what the document needs. Narrow it before you enable automatic remediation.
2. **Automatic remediation on day one.** It can break a legitimate publish flow. Trial with manual runs first.
3. **Exceptions without review.** An exception tag hides a bucket from the rule forever. Review the exceptions each quarter.
4. **Rule and remediation with different scopes.** A remediation that can reach resources outside the rule will change things the rule never judged. Keep them aligned.
5. **No record of the change.** An automatic fix that nobody can explain looks like a mystery in the next audit. Keep the Config history and the execution record.
:::

:::exam-lens Exam focus
- Explain what an AWS Config rule evaluates, and how its compliance result and history support an audit.
- Attach a remediation action that runs a Systems Manager document to a noncompliant resource.
- Decide between manual and automatic remediation, and justify the choice.
- Scope a rule with tags and exceptions so that only the intended resources are evaluated.
- Set the remediation role to the minimum permissions the document requires.
:::

:::predict The Config rule flags bucket ledger-archive as public, but its owner says it is an approved publication bucket. The ticket confirms the other five flagged buckets contain internal exports. Should one remediation action automatically change all six?
No. First confirm the publication exception against the bucket owner and the intended data classification. Scope automatic remediation to the five private buckets or encode an approved, reviewable exception for the publication bucket. A Config rule evaluates configuration; it does not know the business purpose. Validate both current resources and future evaluations before enabling a broad action.
:::

### Evidence before enabling remediation
A rule result and a successful remediation are separate facts. For the six buckets, record the rule name, resource identifier, evaluation time, compliance status, and the configuration detail that caused the result. A bucket policy finding can differ from an account level public access setting, so inspect the signal the selected rule actually evaluates. Do not infer that every public access path has the same cause from a shared status label.
The first competing explanation is that the rule is stale. Ask Config to evaluate the resource again and compare the latest result with the current bucket configuration. If it remains noncompliant, inspect the evaluated property and rule parameters. The second explanation is an intentional exception. Confirm the owner, publication requirement, data classification, and approved exposure with the service owner. A verbal statement is not enough to turn an audit exception into a permanent control bypass.
Before automating, test the remediation action against a nonproduction bucket with the same relevant configuration. Confirm the Systems Manager document parameters, execution role permissions, and resulting bucket state. A remediation may succeed as a Systems Manager execution while leaving the Config rule noncompliant if it changes a different property than the rule checks. Conversely, a rule can become compliant while an unintended access path remains outside that rule's scope. Re-evaluate the resource and independently inspect the access settings named in the ticket.
Use automatic remediation only where the desired state is unambiguous. For private export buckets, blocking public access may be the approved outcome. For a publication bucket, route the case through an exception or an explicitly designed rule scope. Keep the exception owner, rationale, review date, and allowed exposure in the change record. This makes the boundary visible to the next reviewer and prevents a broad remediation from silently breaking a legitimate publication workflow.
For new buckets, verify that recording and the rule cover the resource type and account where it is created. If a team creates resources in another account or Region, confirm the rule and remediation are deployed there too. A conformance pack can distribute a set of Config rules and remediation actions, but rollout still needs a controlled test, an owner, and evidence that each target account reports the expected evaluation. Report detection coverage separately from successful repair. A healthy dashboard should show which resources were evaluated, which actions ran, and which resources were confirmed compliant afterward.
## Summary

- AWS Config records configurations and evaluates them with rules.
- A remediation action runs a Systems Manager document against a noncompliant resource.
- Start with manual remediation, then switch to automatic after a trial.
- Narrow the remediation role to what the document needs.
- Scope rules with tags and reviewed exceptions.
- Keep the compliance history and the execution record together for the audit.
