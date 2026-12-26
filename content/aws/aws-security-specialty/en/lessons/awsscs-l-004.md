---
id: awsscs-l-004
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-detect-1.2
lang: en
title: Centralize organization activity with CloudTrail
summary: Design an organization trail and protected S3 destination that gives investigators
  consistent account and Region coverage.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain1.html
  title: 'Content Domain 1: Detection (AWS)'
  checked: '2026-12-13'
  expect:
  - Design and implement logging solutions
  - Configure logging for AWS services and applications
- url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/creating-trail-organization.html
  title: Creating a trail for an organization (AWS CloudTrail)
  checked: '2026-12-13'
  expect:
  - organization trail
- url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/create-s3-bucket-policy-for-cloudtrail.html
  title: Amazon S3 bucket policy for CloudTrail (AWS CloudTrail)
  checked: '2026-12-13'
  expect:
  - add an aws:SourceArn condition key
  - CloudTrail must have the required permissions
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
A regional healthcare software provider has a management account and 14 workload accounts in AWS Organizations. During an audit, investigators find that two accounts have no retained API history because each team configured trails differently. The security lead needs consistent activity records in a security-owned account, with a way to identify delivery failures and preserve evidence.
:::

## What you need to know

### Choose the right event source

AWS logging is not a single switch. CloudTrail records account activity through API events. Management events describe control-plane operations such as creating an IAM role or changing a security group. Data events describe operations on supported resources, such as object-level S3 activity or Lambda function invocations. Data events are configured separately and can generate a large volume, so scope them to resources that matter to the investigation. A trail that captures management events does not automatically tell you who read a sensitive object.

CloudTrail Event history is useful for recent management-event review in an individual account, but it does not replace a durable organization logging design. A trail delivers event files to selected destinations. CloudTrail Lake provides a queryable event data store for analysis. Amazon S3 supports long-term storage and integration with analytics such as Athena. CloudWatch Logs supports operational searches, metrics, and alerting. These services solve related but different problems. Decide which record is needed, how quickly an analyst must search it, and how long it must be retained.

### Organization and Region coverage

An organization trail can log events for the management account and member accounts. Creation requires the Organizations management account or a delegated administrator with the required permissions. AWS console-created organization trails are multi-Region and cover enabled Regions. A single-Region design is possible through the CLI, but captures only that home Region. Opt-in Region behavior also matters. Confirm enabled Regions and partitions rather than assuming a central trail sees every future workload automatically.

CloudTrail creates a copy of the organization trail in member accounts. Members can inspect details and status, but cannot turn off or change the organization trail. That division helps prevent a workload administrator from silently disabling central collection. New member accounts receive the organization trail integration. When an account leaves, its prior objects remain in the destination bucket, so the organization can preserve historical evidence under its retention policy.

### Protect delivery and evidence

The destination bucket must permit CloudTrail to write the expected object paths. A dedicated bucket reduces policy ambiguity. The bucket policy should constrain the CloudTrail service principal to the intended trail by using `aws:SourceArn`. For organization delivery, allow the organization’s account path structure and keep the prefix consistent with the trail configuration. Avoid broad public or cross-account read grants. Separate write permissions for the service from read permissions for investigators.

Delivery health is part of the logging solution. A trail can exist while a bucket policy, KMS key policy, SNS topic, or CloudWatch Logs role prevents delivery. Inspect trail status and validation errors after creation and after destination changes. AWS documents that a misconfigured destination can cause redelivery attempts for 30 days. Treat delivery errors as an incident in the monitoring account, not as a cosmetic console warning.

CloudTrail log file integrity validation adds digest files that let an investigator detect whether delivered log files were modified or deleted. Enabling the feature causes digest delivery; it does not itself run validation. The team must run validation with the AWS CLI or a suitable implementation and preserve the results. Integrity validation strengthens evidence handling but does not prove that every relevant event source was enabled. Coverage and integrity are separate controls.

| Need | Suitable design element | What it does not guarantee |
|---|---|---|
| Organization-wide API activity | Organization trail, usually multi-Region | Data events are not automatically selected for every resource |
| Durable event archive | S3 destination with controlled access and retention | Analysts do not automatically get fast interactive queries |
| Operational search and alerts | CloudWatch Logs integration | It does not replace the S3 archive or define event coverage |
| Evidence tamper detection | CloudTrail log file integrity validation | Enabling it does not execute validation or prove source completeness |

## How it works in practice

For the provider, the security team creates the trail from its delegated administrator account after confirming that the delegation and IAM permissions are in place. It selects a multi-Region organization trail, management events, and data-event selectors for the small set of sensitive S3 buckets and functions. The destination bucket is owned by a separate log archive account. The security team reviews both the trail configuration and the destination policies before enabling it.

The operator then checks the trail’s status in the console or with the CLI. A representative status command is:

```bash
aws cloudtrail get-trail-status \\
  --name arn:aws:cloudtrail:us-east-1:111122223333:trail/org-security
```

The returned status includes delivery state and error fields. The team checks those fields after changing a bucket or KMS policy, and routes failures to an alert. The command only checks trail status. It does not confirm that every desired event selector is present, so the team also reviews trail configuration and tests a harmless event from a member account.

For the S3 destination, reviewers inspect the policy for the CloudTrail service principal, the correct object path, and a source ARN condition that matches the organization trail. They verify encryption permissions independently. They do not solve an access-denied error by opening the bucket to all principals. Instead, they identify which policy layer rejected delivery, change that layer narrowly, and confirm a fresh log object arrives.

The archive account enables integrity validation on the trail. CloudTrail writes digest files alongside the event archive in a separate folder. During an investigation, an analyst validates the files where CloudTrail delivered them. If logs are copied to a different location, the analyst uses a validation method that supports that location. The case record includes the trail identifier, account and Region scope, event selectors, delivery status, validation output, and any known gaps.

The team also tests account lifecycle behavior. It creates a controlled test account in the organization, performs a non-sensitive API change, and confirms that the event appears under the expected account path. It checks an enabled Region and an opt-in Region only if that Region is part of its approved test scope. When a business unit requests a new account, the organization trail should cover it without a separate team-owned logging stack. The security team still confirms data-event selectors cover the resources that need object-level auditing.

For analysis, the provider sends selected events to CloudWatch Logs for near-term operational searches and retains the S3 archive for longer investigations. Analysts use CloudWatch Logs Insights for focused queries and Athena for archived records when appropriate. A query result is not the source of truth for event coverage. Before declaring an absence of suspicious activity, an investigator checks the trail’s time range, account and Region scope, event category, and delivery status. “No matching events” is meaningful only if the required source was logging and delivering during that interval.

:::predict Two of 14 workload accounts have no retained API history, although teams say they enabled trails differently; what organization-wide evidence design should the security lead use?
Use an organization trail that records the required management events across member accounts and Regions and delivers to a security-owned destination. Verify delivery status and object arrival centrally, then retain evidence under the approved policy with a monitored failure path rather than relying on each team's local trail configuration.
:::
```oca-lab
{
  "id": "awsscs-004-org-trail-gap",
  "type": "branch",
  "title": "Design the audit trail for a growing organization",
  "start": "coverage",
  "nodes": {
    "coverage": {
      "prompt": "Each workload team maintains its own trail. Audit needs consistent management event records from current and future member accounts across enabled Regions. Which design should the lead propose?",
      "choices": [
        {
          "label": "Keep the separate trails and request a screenshot from each team once a year.",
          "verdict": "avoid",
          "outcome": "New accounts can operate for months without the required records.",
          "explain": "An annual configuration review cannot fill gaps in the retained event history."
        },
        {
          "label": "Use a multi-Region organization trail with a security-owned destination.",
          "verdict": "best",
          "outcome": "The security team can manage the required coverage centrally.",
          "explain": "An organization trail covers member accounts without asking every workload team to recreate the same configuration.",
          "next": "delivery"
        }
      ]
    },
    "delivery": {
      "prompt": "The trail records bucket policy changes. Audit also needs evidence of object reads for one sensitive S3 bucket. What should the owner add?",
      "choices": [
        {
          "label": "Select S3 object data events for the required bucket and read operations, then verify delivery with an approved test read.",
          "verdict": "best",
          "outcome": "The reviewer can check an object read alongside management activity.",
          "explain": "Bucket policy changes and object reads are different event categories. A targeted selector limits collection to the requested scope."
        },
        {
          "label": "Keep only management events and extend their retention period.",
          "verdict": "avoid",
          "outcome": "The stored policy history covers more time but still omits object reads.",
          "explain": "Retention changes how long selected events are kept. It cannot add an event type that was never selected."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Assuming a trail is automatically organization-wide.** Check whether it is an organization trail and whether the intended Regions are included.
- **Treating management events as object access history.** Select data events for resources where object-level operations matter.
- **Ignoring delivery status after setup.** A trail resource can exist while its destination rejects writes.
- **Fixing delivery by broadening bucket access.** Correct the exact principal, resource path, encryption permission, or source ARN condition.
- **Enabling integrity validation and assuming the files are checked.** Schedule or perform validation and retain its output.
- **Using a query with no results as proof of no activity.** Establish event-source coverage and successful delivery for the time window.
:::

:::exam-lens Exam focus
- Distinguish management events from resource data events and select the needed coverage.
- Choose organization and multi-Region collection when centralized account coverage is required.
- Identify destination bucket policy and encryption permissions as delivery dependencies.
- Explain why CloudTrail integrity validation requires a separate validation action.
- Pair durable S3 storage with an appropriate search or analytics path.
:::

## Summary

- An organization trail can centralize events from management and member accounts.
- Multi-Region scope and opt-in Region status affect coverage.
- Data events require deliberate selection for resources that need detailed auditing.
- S3, CloudWatch Logs, and CloudTrail Lake support different storage and analysis needs.
- Delivery status, bucket policy, and encryption permissions must be checked continuously.
- Integrity validation detects changes to delivered files only when validation is run.
