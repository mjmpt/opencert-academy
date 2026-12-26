---
id: awsscs-l-007
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-detect-1.3
lang: en
title: Trace missing events through a CloudTrail delivery path
summary: Use trail status and destination diagnostics to locate the failed link in
  an audit event delivery path.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain1.html
  title: 'Content Domain 1: Detection (AWS Certified Security Specialty)'
  checked: '2026-12-13'
  expect:
  - Troubleshoot security monitoring, logging, and alerting solutions
  - Analyze the functionality, permissions, and configuration of resources
- url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/cloudtrail-troubleshooting.html
  title: Troubleshooting issues with an organization trail (AWS CloudTrail)
  checked: '2026-12-13'
  expect:
  - LatestDeliveryError
  - LatestCloudWatchLogsDeliveryError
  - fix the bucket policy
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scenario
A regional insurer reports that its central security account has no recent management events from a newly enrolled member account. The organization trail is enabled and older accounts still deliver. The on-call analyst must distinguish a destination failure from a Region enrollment or organization policy problem before changing access controls.
:::

## What you need to know

### Follow the event path

Troubleshooting starts by identifying where evidence should appear. A CloudTrail trail can deliver log files to an S3 bucket and can also deliver events to CloudWatch Logs. These are separate destinations with separate permissions and status fields. A healthy S3 delivery does not prove that CloudWatch Logs delivery is healthy, and a CloudWatch log group does not prove that every organization account is contributing events.

The SCS-C03 Detection objective explicitly includes analyzing resource functionality, permissions, and configuration, and remediating missing logs. The AWS task page lists Lambda logging, API Gateway logging, health checks, and CloudFront logging as examples. The same disciplined method applies across sources: confirm that the producer is active, inspect its destination and role, verify the destination policy, then check whether the expected account or Region is in scope.

For an organization trail, first inspect the trail details and run `get-trail-status`. `LatestDeliveryError` reports an S3 destination delivery error. `LatestCloudWatchLogsDeliveryError` reports a CloudWatch Logs destination delivery error. These fields narrow the fault domain. A timeout does not necessarily appear as an S3 `LatestDeliveryError`, so absence of that field is not proof that all deliveries completed. Use the actual trail status, event history, delivery time, and destination contents together.

### Separate destination faults from coverage faults

When a member account has no events, check whether the trail's home Region is opt-in. AWS documents that a multi-Region organization trail based in an opt-in Region does not receive activity from member accounts that have not enabled that Region. This is a scope and enrollment problem, not an S3 bucket policy problem. Also inspect organization resource-based policies. An explicit deny can override permissions granted through the CloudTrail service-linked role, so a role that appears correct may still be blocked at the organization boundary.

When files are absent in S3, inspect the trail details for a delivery warning and check the bucket policy. CloudTrail must be allowed to write to the designated bucket. AWS also documents that a misconfigured trail can retry delivery for 30 days, so leaving a broken destination unattended can have operational consequences. Correct the destination policy or designate a suitable bucket, then validate new deliveries rather than assuming old gaps are backfilled immediately.

If S3 delivery works but CloudWatch Logs is empty, check the CloudWatch Logs role policy and the trail's reported CloudWatch delivery error. Do not repair the bucket policy for a failure on the separate Logs path. Conversely, if only one member account is missing, verify that account's Region enrollment and organization policy before broadening a central destination policy. Least-change troubleshooting keeps the fix scoped to the failing boundary.

### Preserve evidence while repairing

Record the expected event source, account, Region, time range, trail ARN, and destination. Compare these with the last successful delivery timestamps and the error fields. A timestamp mismatch can indicate that the search window or Region is wrong, rather than a pipeline fault. A useful incident note identifies both the diagnostic command and the value observed, because a later operator needs to distinguish an empty field from a command that was never run.

## How it works in practice

For the reported account, the analyst checks the trail in its home Region, then runs:

```bash
aws cloudtrail get-trail-status --name arn:aws:cloudtrail:us-east-1:111122223333:trail/org-audit --region us-east-1
```

The command returns delivery status for the configured trail. The analyst records `LatestDeliveryError`, `LatestCloudWatchLogsDeliveryError`, and the latest delivery times. If S3 has an error, inspect the bucket policy and trail details. If the CloudWatch field has an error, inspect the Logs role policy. If both destination paths look healthy but the member account is absent, verify that the account opted into the trail home Region and that an organization resource policy does not conflict with the service-linked role.

A safe repair sequence is:

1. Confirm the trail name, home Region, and member account ID.
2. Read status before modifying any policy.
3. Match the failing status field to its destination.
4. Check the narrow policy or Region enrollment responsible for that path.
5. Correct the defect, then verify a fresh event arrives at the expected destination.
6. Preserve timestamps and status output in the incident record.

Do not treat an IAM policy edit as a generic first step. A member account absent because it has not enabled an opt-in Region will remain absent after a bucket policy change. Similarly, an organization-level explicit deny is not corrected by granting more permissions to an unrelated delivery role. Establish the failed link before editing controls.

### Diagnostic comparison

| Symptom | First diagnostic | Likely boundary |
|---|---|---|
| `LatestDeliveryError` is populated | Trail details and S3 bucket policy | S3 destination write access |
| `LatestCloudWatchLogsDeliveryError` is populated | Trail details and CloudWatch Logs role policy | Logs destination authorization |
| One member account is absent | Home Region and account Region enrollment | Organization coverage scope |
| Policy looks permissive but organization activity fails | Organization resource policy and service-linked role interaction | Explicit deny or organization policy |
| No error but expected time range is empty | Confirm event time, Region, and delivery status | Search scope or delayed evidence |

### Diagnostic review: compare one working member with the new account

Use the same event category and Region for both accounts so the comparison isolates the enrollment change. Confirm the new account is still a member of the organization, that the organization trail includes it, and that the required management-event settings apply. Then inspect whether the trail reports a delivery failure and whether the central bucket policy permits the expected organization trail to write. A missing object can result from a coverage gap or a destination problem, so do not edit the bucket policy until the trail's delivery status is known. Check that the event was generated in a Region covered by the trail and that the time window includes the event. Preserve trail settings, account status, and delivery error details in the ticket before correcting one cause. After the change, verify a new event appears centrally and that other members continue to deliver. This controlled comparison reduces the risk of solving the symptom by granting broad write access to the destination or changing organization-wide settings unnecessarily.

:::predict Older organization accounts deliver management events, but a newly enrolled account has no recent records in the security account; which checks separate coverage from destination failure?
Check the member account's organization-trail and Region coverage, then inspect the trail's last delivery status and destination permissions in the security account. Compare a known event and object arrival from a working member; preserve current configuration evidence before making a scoped correction.
:::
```oca-lab
{
  "id": "awsscs-007-member-trail-diagnosis",
  "type": "branch",
  "title": "Separate new-account trail coverage from delivery",
  "start": "compare",
  "nodes": {
    "compare": {
      "prompt": "A newly enrolled account has no recent central management events, but older members continue delivering. What should the on-call analyst compare?",
      "choices": [
        {
          "label": "Grant the new account broad access to the security bucket before checking the trail status.",
          "verdict": "avoid",
          "outcome": "A broad permission change is made without evidence that the destination rejected delivery.",
          "explain": "The account may not be covered or the relevant Region may be outside scope. Preserve the current evidence and identify the failing boundary first."
        },
        {
          "label": "Check member status, organization-trail coverage and Region scope, then compare the account’s last delivery status with a working member.",
          "verdict": "best",
          "outcome": "The analyst can determine whether the account is outside the trail or its records fail at delivery.",
          "explain": "Both coverage and delivery can explain missing objects. Comparing the same settings and status against a working member narrows the cause.",
          "next": "repair"
        }
      ]
    },
    "repair": {
      "prompt": "The trail covers the member and Region, but its delivery status reports a bucket policy denial. What should follow?",
      "choices": [
        {
          "label": "Change organization-wide Region settings because the bucket error mentions delivery.",
          "verdict": "avoid",
          "outcome": "The change targets scope even though the recorded failure is at the destination.",
          "explain": "Use the error to select the correction. A bucket policy denial calls for a narrow destination fix, not an unrelated coverage change."
        },
        {
          "label": "Make a scoped correction for the organization trail writer and confirm a fresh management event arrives centrally.",
          "verdict": "best",
          "outcome": "The repaired policy is validated with new evidence from the previously missing member.",
          "explain": "A delivery error points to the destination boundary. Correct only the required writer condition and verify new object arrival and ongoing delivery."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Changing the S3 policy for every missing event.** Separate S3 status from CloudWatch Logs status and account coverage.
- **Assuming multi-Region means every Region is enabled.** Check opt-in Region enrollment for the trail home Region.
- **Treating a service-linked role as immune to explicit deny.** Inspect organization resource policies when the role's permissions look adequate.
- **Reading an empty error field as proof of delivery.** Correlate status, timestamps, trail details, and destination data.
- **Replacing a bucket before preserving the diagnostic.** Capture the error and trail configuration first, then make the narrow correction.
- **Closing the incident after policy change alone.** Confirm a new event reaches the intended destination.
:::

:::exam-lens Exam focus
- Use `get-trail-status` to identify which delivery channel reports an error.
- Distinguish S3 bucket permissions from CloudWatch Logs role permissions.
- Check opt-in Region enrollment when organization trail activity is missing for a member account.
- Consider organization resource policies that can conflict with CloudTrail's service-linked role.
- Validate recovery with a new event and destination evidence.
:::

## Summary

- CloudTrail S3 and CloudWatch Logs delivery paths have distinct diagnostics.
- `LatestDeliveryError` points to an S3 delivery issue; the CloudWatch Logs field identifies its separate path.
- An organization trail can omit a member account because of Region enrollment or organization policy.
- A fresh successful delivery is stronger recovery evidence than a policy edit alone.
