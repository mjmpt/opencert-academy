---
id: soa-l-4.1b
exam: soa-c03
exam_version: "exam guide revision history lists 1.0 (2025-09-30), 1.1 (2026-06-01), 1.2 (2026-10-29)"
objective_ids: [soa-4.1]
lang: en
title: "Auditing access with CloudTrail, IAM Access Analyzer and the policy simulator"
summary: "Find who did what with CloudTrail event history, find resources shared outside the account with Access Analyzer, and test a policy before you rely on it."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/cloudtrail-user-guide.html
    title: "What is AWS CloudTrail?"
    checked: 2026-12-08
    expect: ["CloudTrail", "past 90 days"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/access-analyzer-getting-started.html
    title: "Getting started with IAM Access Analyzer"
    checked: 2026-12-08
    expect: ["Access Analyzer", "unused access"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/access-analyzer-findings.html
    title: "Reviewing IAM Access Analyzer findings"
    checked: 2026-12-08
    expect: ["Archive IAM Access Analyzer findings", "Resolve IAM Access Analyzer findings"]
review:
  expert: { by: "", date: "" }
status: draft
---

:::brief Scenario
A developer reports that an S3 bucket with customer exports became readable from the internet at 22:10 last Thursday. The change window ended at 22:00. Your ticket asks three questions: who changed the bucket, which principal can read it now, and whether any other resource in the account is shared outside the account. You have one hour for the first answer and the rest of the day for a full review.

This lesson covers the three tools that answer those questions. CloudTrail records API activity and tells you who made a change. IAM Access Analyzer finds resources that grant access to principals outside your zone of trust. The policy simulator tests what a policy would allow before you change production. Each tool answers a different question, and the exam often gives you a symptom and asks which tool to start with.
:::

## What you need to know

### CloudTrail: the record of API calls

AWS CloudTrail records activity in your account as events. The current user guide describes three ways to record events. Event history shows the past 90 days of management events in a Region. It is viewable, searchable, and downloadable. A trail delivers events to an S3 bucket and, optionally, to CloudWatch Logs. Event data stores hold events for a longer retention period that you configure.

Management events cover control-plane actions, such as changing a bucket policy or creating a role. Data events cover data-plane actions, such as object-level reads on S3, and they are not logged by default. If your question is "who read this object," a management event trail is not enough. You need data events enabled for that bucket.

For an investigation, the event record shows the principal, the source IP address, the event name, the request parameters, and the error code if the call failed. Those fields usually identify the person or role behind a change.

### IAM Access Analyzer: external and unused access

IAM Access Analyzer analyzes resource policies and reports resources that a principal outside your zone of trust can access. A zone of trust is an account or an organization. The findings cover supported resource types, such as S3 buckets, IAM roles, KMS keys, and Lambda functions. An external access analyzer uses your account or organization as the zone of trust. An unused access analyzer reports roles, users, and access keys with permissions that are not used.

The service creates a service-linked role named `AWSServiceRoleForAccessAnalyzer` when you create an analyzer in certain scenarios. That role has read-only access so the service can analyze resource policies. A finding is not a confirmed breach. It shows that a policy grants access. You decide whether the grant is intended, and you archive findings that are expected.

### The IAM policy simulator

The policy simulator tests the effect of IAM policies on a chosen action and resource. You use it before a policy change, to confirm that a new statement allows what the team needs and denies what it must not allow. It evaluates identity-based policies you select, and it does not change the account. Remember that a simulator result checks the policy logic. It does not prove that a live request will succeed, because service control policies, permission boundaries, session policies and resource policies can change the outcome.

### Choosing the tool

| Question | Tool | Notes |
|---|---|---|
| Who changed the bucket policy last week? | CloudTrail event history | Management events, last 90 days in the Region |
| Who read the object at 14:00? | CloudTrail data events | Must be enabled for the bucket |
| Which resources are shared outside the organization? | IAM Access Analyzer external analyzer | Reports policy grants, not proof of misuse |
| Which roles have permissions they never use? | IAM Access Analyzer unused access analyzer | Read-only review, no automatic removal |
| Will this new statement allow the action? | IAM policy simulator | Tests logic before a change |

## How it works in practice

Start with the audit trail. Look up the change events for the bucket in the last day. The attribute filter below narrows the results to the `PutBucketPolicy` event.

```bash
aws cloudtrail lookup-events \
  --lookup-attributes AttributeKey=EventName,AttributeValue=PutBucketPolicy \
  --start-time 2026-12-03T00:00:00Z \
  --end-time 2026-12-04T00:00:00Z \
  --max-results 20
```

Each returned event includes a `Username` and a `CloudTrailEvent` JSON field. Read the JSON for `userIdentity`, `sourceIPAddress`, and `requestParameters`. A role session shows the role name and the session name, which tells you the person or pipeline that assumed it.

Next, check what Access Analyzer reports. List the analyzers in the account, then pull the active findings for the external analyzer.

```bash
aws accessanalyzer list-analyzers --type ACCOUNT
aws accessanalyzer list-findings-v2 \
  --analyzer-arn arn:aws:access-analyzer:us-east-1:111122223333:analyzer/external-access \
  --filter '{"status": {"eq": ["ACTIVE"]}}'
```

The account ID and analyzer name above are examples. Replace them with your own values. A finding for the bucket shows the principal and the condition under which access is granted. The fix is to remove the grant or add a condition that limits it, then confirm the finding moves to resolved.

Last, test the proposed fix before you apply it. Write the candidate statement into a file and simulate a read by an outside principal. The command below checks the `s3:GetObject` action against the bucket policy that the simulator loads from your input.

```bash
aws iam simulate-custom-policy \
  --policy-input-list file://candidate-bucket-policy.json \
  --action-names s3:GetObject \
  --resource-arns arn:aws:s3:::customer-exports/report.csv
```

The result lists each action with `EvalDecision`. You want `implicitDeny` or `explicitDeny` for the outside principal, and `allowed` for the internal reporting role. Attach the policy after both checks pass. Then resolve the finding in Access Analyzer, and keep the CloudTrail event that shows the change for the ticket.

:::warning Common pitfalls
- **Expecting data events in the default trail.** Object reads are not recorded unless data events are enabled for the bucket or trail. Turn them on before the next incident, because they do not appear retroactively.
- **Reading the console user as the actor.** For roles and federated users, the event shows the session. Use the session name and the `userIdentity` block to find the real person.
- **Treating every Access Analyzer finding as a breach.** A finding shows a policy that grants outside access. Some grants are intended, such as a partner account. Archive those findings with a reason.
- **Assuming the simulator covers everything.** It does not include every policy type in the decision. Check service control policies and resource policies separately.
- **Relying on 90 days of event history for an audit.** Event history is short. Use a trail or an event data store for longer retention.
:::

:::exam-lens Exam focus
- Pick CloudTrail for "who did it" questions and check that management events are logged. Know that object-level reads need data events.
- Know that event history covers 90 days of management events in a Region.
- Use IAM Access Analyzer to find external access and unused access, and know the difference between an external analyzer and an unused access analyzer.
- Use the policy simulator before a policy change, and understand that it tests policy logic, not every live control.
- Keep audit findings tied to the change record and the ticket.
:::

:::predict At 22:10 CloudTrail records PutBucketAcl by a named assumed role. Access Analyzer reports the bucket as accessible outside the account, while the policy simulator allows a separate analyst to call s3:GetObject. What evidence answers who changed access, and what evidence answers who can read now?
Use the CloudTrail event to establish the principal, event time, and request context for the change. Use Access Analyzer and the effective bucket and identity policies to assess external access now. The simulator tests the selected principal and action against modeled policies; it does not replace the historical event record or prove every real-world access path.
:::

## Summary

- CloudTrail records API activity. Event history covers the past 90 days of management events in a Region.
- Data events, such as S3 object reads, must be enabled to be recorded.
- IAM Access Analyzer reports resources shared with principals outside the zone of trust. It also reports unused access.
- A finding is a prompt for review, not proof of a breach. Archive intended grants with a reason.
- The IAM policy simulator tests the effect of policies before you change production.
