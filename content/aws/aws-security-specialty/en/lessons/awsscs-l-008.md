---
id: awsscs-l-008
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-detect-1.3
lang: en
title: Repair Lambda log delivery by checking role and log group
summary: Diagnose Lambda logging by verifying the execution role permissions, destination
  group, and evidence timing.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain1.html
  title: 'Content Domain 1: Detection (AWS Certified Security Specialty)'
  checked: '2026-12-13'
  expect:
  - Remediate misconfiguration of resources
  - troubleshooting missing logs
- url: https://docs.aws.amazon.com/lambda/latest/dg/monitoring-cloudwatchlogs.html
  title: Sending Lambda Event Function logs to CloudWatch Logs
  checked: '2026-12-13'
  expect:
  - logs:CreateLogGroup
  - logs:CreateLogStream
  - logs:PutLogEvents
  - 5 to 10 minutes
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
A payment service team deploys a Lambda function to inspect suspicious transaction metadata. The function returns successful invocations, but its CloudWatch Logs group is empty during an incident review. The platform engineer must determine whether the function is not emitting logs, lacks upload permissions, or writes to a different configured group.
:::

## What you need to know

### The producer and destination

Lambda automatically captures invocation logs and sends them to CloudWatch Logs when the function execution role has the required permissions. The default log group name is `/aws/lambda/<function-name>`. A function can be configured to use a different log group, so an empty default group is not sufficient evidence that delivery failed. Start with the function configuration and the execution role actually attached to the deployed version or alias.

AWS documents three required CloudWatch Logs actions for Lambda log upload: `logs:CreateLogGroup`, `logs:CreateLogStream`, and `logs:PutLogEvents`. Each addresses a different step. A role might be able to create a stream but not write events, or it might be unable to create the group on first use. Adding broad administrative permissions conceals which action is missing and expands the function's authority unnecessarily. Compare the effective role policy with the required actions and the resource scope used by the configured log group.

The managed `AWSLambdaBasicExecutionRole` policy is one documented way to provide these permissions. In a tightly controlled environment, an equivalent least-privilege policy can be managed by the organization. The important diagnostic is not the policy name alone. Confirm that the function assumes the intended execution role and that its effective permissions allow the upload operations for the selected group and streams.

### Distinguish absent logs from delayed visibility

AWS notes that logs can take 5 to 10 minutes to appear after an invocation. Record the invocation time and wait an appropriate interval before declaring loss. Check the function's configured log group, then query that group for the relevant time range. Also confirm that the invocation occurred in the expected account and Region. A successful invocation metric does not establish that its log events have been delivered, and an empty query against the wrong Region or group proves little.

If the log group exists but has no new streams or events, check role permissions and the function's runtime output. If there are events in a different group, the likely issue is an assumption in the monitoring search or dashboard. If only a new function lacks a group, inability to create the group can be the missing permission. If the group exists but the stream is absent or not updated, inspect stream creation and event write authorization.

Custom logging statements can add context to the runtime's captured output. Keep security logging useful and bounded: include correlation identifiers and failure categories, but do not write credentials, full payment data, or sensitive payloads into a general operational log. Logging repair should not create a data exposure incident. Where a function logs structured events, make sure the query and alert target the actual field names emitted by that version.

## How it works in practice

Use a controlled test invocation with a harmless request identifier. First read the function configuration and identify its execution role and log group. Then inspect the role policy and invoke the function once. After the documented visibility interval, query the identified group for the test timestamp.

```bash
aws lambda get-function-configuration --function-name risk-inspector --region us-east-1
aws iam get-role --role-name risk-inspector-execution
aws lambda invoke --cli-binary-format raw-in-base64-out --function-name risk-inspector --payload '{"requestId":"log-check-2026-12-13"}' response.json --region us-east-1
```

The response file describes the invocation result; it is not the log record. The analyst uses the returned function configuration to determine the destination group and checks the execution role for the three required Logs actions. The deployed execution role matters, not a similarly named role attached to a development function.

A narrowly scoped correction can add only the missing log action for the expected log resources. If the function uses a custom log group, verify that its configuration and policy agree. If the basic managed policy is selected, check that it is attached to the role currently used by the function. Avoid editing a human operator's role because the producer assumes its execution role during invocation.

After the policy repair, invoke the function again and search for the new request identifier. Confirm the event timestamp, group, and stream. If the group is populated but the security alert still does not fire, move to the alert query, metric filter, or alarm configuration. Producer delivery and downstream detection are separate stages. A successful log upload does not prove that a query recognizes the event or that an alarm action is valid.

### Diagnostic comparison

| Observation | Check | Interpretation |
|---|---|---|
| No default group, custom destination is configured | Function logging configuration | Search may be using the wrong group |
| New function has no group after invocation | `CreateLogGroup` permission and effective role | Initial destination creation may be blocked |
| Group exists, no event stream appears | `CreateLogStream` and invocation time | Stream creation or timing issue |
| Stream exists but no event is written | `PutLogEvents` and runtime output | Write permission or producer behavior |
| Logs appear after several minutes | Query time range and ingestion delay | Visibility lag, not necessarily loss |

### Use a controlled comparison

When the function has multiple published versions or aliases, compare the logging configuration and execution role for the version that actually received traffic. Teams sometimes repair the role attached to `$LATEST` while production invokes a numbered version with a different role configuration. Check the invocation target, the function version, and the role ARN together. A test against the unqualified function name may exercise a different configuration from an event source mapping or API integration that uses an alias.

For a concise evidence trail, capture the function name and version, Region, invocation timestamp, execution role ARN, configured log group, and the test request identifier. Redact payloads and credentials. If the role was updated, record the policy change and test only after the new configuration is active. Then confirm that the matching event appears in the destination stream. This prevents a false recovery claim based on logs from a different deployment or a manual invocation that did not follow the production route.

### Log review: follow the producer and destination separately

Successful invocation status confirms that the handler returned, not that a log record reached the group being reviewed. Inspect the function's configured Region and log group name, and verify whether the function creates or uses a different group. Check the execution role for the required CloudWatch Logs actions and resource scope, then inspect recent errors that would indicate denied writes. A broad permission grant is not the first diagnostic step. Compare a controlled invocation that emits a distinctive, non-sensitive marker with the expected group and timestamp. If the marker appears elsewhere, correct the destination assumption or configuration; if no record appears and a permission error is present, make the smallest approved role change and test again. Do not write secrets or transaction data into diagnostic output. Keep the review focused on whether the producer emitted, the role could deliver, and the reviewer queried the right destination.

:::predict Lambda invocations succeed, but the expected CloudWatch Logs group is empty during review; what should the platform engineer compare before changing permissions?
Check whether the function emits to standard output or the logging library, inspect its configured log group and Region, and compare the execution role's log permissions with recent delivery errors. Confirm the expected group and a fresh invocation before concluding that missing permissions are the cause.
:::

:::warning Common pitfalls
- **Inspecting only the default group.** Read the function's configured destination because it can be changed.
- **Granting broad Logs access immediately.** Identify which required action is missing and scope the repair.
- **Checking the developer role.** Lambda uses its execution role, so inspect the role attached to the deployed function.
- **Searching immediately after invocation.** Account for the documented 5 to 10 minute visibility interval.
- **Confusing invocation success with log success.** Runtime execution and CloudWatch delivery have separate evidence.
- **Logging sensitive input to prove delivery.** Use a harmless correlation marker and keep payload data out of diagnostic logs.
:::

:::exam-lens Exam focus
- Identify the Lambda execution role and configured CloudWatch log group.
- Recall the three upload permissions: create group, create stream, and put log events.
- Distinguish role authorization failures from a wrong group, Region, or time window.
- Allow for the documented delay before logs appear.
- Verify delivery with a fresh, non-sensitive test event.
:::

## Summary

- Lambda logging depends on permissions attached to the function execution role.
- The default destination is `/aws/lambda/<function-name>`, but another group can be configured.
- Group creation, stream creation, and event writing require distinct Logs actions.
- Confirm new evidence after a safe test invocation before closing the issue.
