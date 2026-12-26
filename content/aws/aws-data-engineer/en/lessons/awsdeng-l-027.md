---
id: awsdeng-l-027
exam: aws-data-engineer
exam_version: DEA-C01 Exam Guide, revision history through version 1.2 (2026-11-26)
objective_ids:
- awsdeng-security-4
lang: en
title: Build an audit trail for data platform activity
summary: Choose and connect AWS logging services so investigators can trace account actions, data access, and application
  events.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/cloudtrail-user-guide.html
  title: What Is AWS CloudTrail?
  checked: '2026-12-13'
  expect:
  - Actions taken by a user, role, or an AWS service are recorded as events
  - Trails capture a record of AWS activities
- url: https://docs.aws.amazon.com/lake-formation/latest/dg/what-is-lake-formation.html
  title: What is AWS Lake Formation?
  checked: '2026-12-13'
  expect:
  - Lake Formation permissions are enforced using granular controls at the column, row, and cell-levels across AWS analytics and machine learning services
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
A regional retailer finds that a sensitive sales table was queried by an unfamiliar role shortly before an export job failed. The security team needs to establish which identity made the request, what AWS API changes occurred, and what the application logged during the failure. Your task is to design a usable audit trail and a query path that preserves enough context for later review.
:::

## What you need to know

### Match the log source to the event

AWS CloudTrail records activity in an AWS account as events. The event record can identify the principal, action, time, source, and affected resource when those details are available for the event type. Console actions, AWS CLI calls, SDK calls, and service API calls can all appear. CloudTrail is therefore the right starting point when an investigator asks who changed a trail, altered a policy, started a job, or called a service API.

CloudTrail offers several ways to retain and work with events. Event history provides a regional, searchable view of recent management events. It is useful for quick investigation, but it is not a long-term centralized archive. A trail delivers selected events to an S3 bucket and can also deliver them to CloudWatch Logs or EventBridge. A multi-account organization can use an organization trail to collect account activity into a central security account. CloudTrail Lake stores selected events in event data stores and supports SQL-like queries for audit and security analysis. Retention and event selection must match the investigation and compliance requirements.

Do not treat every log source as interchangeable. CloudTrail answers questions about AWS API activity. Application logs explain application-level decisions, validation failures, and business identifiers that an API event may not contain. CloudWatch Logs is a destination and service for storing and querying application and service logs. Lake Formation access events can add useful evidence about attempts to access governed data through supported analytics services. For a table query, collect the relevant CloudTrail Lake Formation activity and the query engine's application or audit records when the investigation needs both the access decision and the query context.

### Preserve evidence with useful scope

An audit design starts with the questions investigators must answer. Identify which accounts, Regions, resources, and event classes matter. Management events describe control plane operations, such as changing configuration or starting a job. Data events can capture operations against supported data resources, such as object-level S3 activity, when selected. Data events are not automatically equivalent to every possible read or query log. Confirm that the event source and selector cover the behavior under review.

Central storage helps prevent one workload owner from being the only custodian of its own evidence. Deliver a trail to a security-controlled S3 bucket with appropriate encryption and restrictive write and delete permissions. Separate the ability to configure logging from the ability to administer the archive. Add lifecycle and retention controls only after policy owners specify how long evidence must remain available. A retention setting is an operational and legal requirement, not a guess based on storage convenience.

CloudTrail log file integrity validation can help detect modification or deletion of delivered log files by validating digest files. It does not prevent an authorized administrator from changing every part of the logging architecture, and it does not prove that the correct events were selected. Protect the trail configuration, monitor changes to it, and periodically verify delivery and coverage. A successful trail status alone does not demonstrate that the event selector includes the operation needed by an auditor.

### Connect identities and records

An event is useful only when the organization can interpret the principal. Role names should indicate their workload or administrative purpose, and role sessions should preserve traceable identity context where the identity provider and role assumption flow support it. Use a request or job identifier in application logs so investigators can correlate an API event with a pipeline run. Keep timestamps in a consistent, machine-readable format and retain account, Region, resource, and environment fields.

Avoid putting credentials, access tokens, or unnecessary personal data in application logs. An audit system can itself become a sensitive data store. Restrict who can query it, record access to the archive, and use redaction or minimization where the investigation goal does not require full payloads. Do not copy entire data records into an error message merely to make troubleshooting easier.

| Need | Suitable source or feature | Limitation to remember |
|---|---|---|
| Identify AWS API calls and principals | CloudTrail events | Event coverage depends on event class and selectors |
| Retain trail files for independent analysis | CloudTrail trail to S3 | Bucket security, retention, and integrity need configuration |
| Search a managed collection of events | CloudTrail Lake | Select event stores and retention for the investigation need |
| Diagnose application decisions | Application logs in CloudWatch Logs | The application must emit safe, useful context |
| Review governed lake access | Lake Formation audit activity through CloudTrail | Pair it with query or job context when needed |

## How it works in practice

The retailer's platform team receives an audit request covering three accounts and two Regions. They create or verify an organization trail in the delegated logging account, confirm the required management events, and select relevant data events for the lake's S3 locations. They deliver trail files to a dedicated S3 bucket. The bucket policy allows the CloudTrail delivery service to write and the security team to read, while ordinary data engineers cannot delete the archive. The team enables log file integrity validation and documents the required retention with the records owner.

For ongoing cross-account investigation, the team uses CloudTrail Lake event data stores. They choose selectors that include the relevant accounts and event classes, then run a focused query for the role and time range. The following is an illustrative query shape. Field availability depends on the selected event data store schema, so validate the column names against that store before using it:

```sql
SELECT eventTime, eventSource, eventName, userIdentity, resources
FROM event_data_store
WHERE eventSource = 'lakeformation.amazonaws.com'
  AND eventTime >= '2026-12-13 09:00:00'
  AND eventTime <  '2026-12-13 10:00:00'
ORDER BY eventTime;
```

The investigator uses the result to identify the principal and operation, then checks the corresponding query engine records for the job ID and table name. The analytics team reviews the Lake Formation grant and the role's IAM permissions to understand why access was allowed or denied. They correlate timestamps and identifiers rather than assuming a CloudTrail event contains the SQL statement or all application fields.

The pipeline owner separately reviews the application's CloudWatch Logs stream for the failed export. Each record includes a UTC timestamp, pipeline run identifier, component, severity, and a concise error code. It omits customer rows and credentials. A structured record might look like this:

```json
{
  "timestamp": "2026-12-13T09:34:11Z",
  "run_id": "daily-sales-20261213-01",
  "component": "export-validator",
  "severity": "ERROR",
  "error_code": "SCHEMA_MISMATCH",
  "table": "curated_sales"
}
```

The team links the CloudTrail event, Lake Formation access record, and pipeline run in the incident record. They note the query window, account, Region, principal, and source log locations. If an event is absent, they test the configuration against a controlled non-sensitive action, confirm selector coverage, and verify delivery. They do not infer that no activity occurred merely because one console view returned no match.

:::predict An unfamiliar role appears in a report query. The role is shared by several approved jobs. What evidence could connect the query to a specific run?
Correlate the role session, query identifier, timestamps and job execution records. Check the time zone and account before drawing conclusions. A shared role name alone cannot identify the originating workload.
:::

```oca-lab
{
  "id": "awsdeng-027-review",
  "type": "branch",
  "title": "Reconstruct a report run",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Two jobs used the role in the same hour. Only one execution log contains the query ID. Which record should the reviewer examine first?",
      "choices": [
        {
          "label": "Assign the query to whichever job started first.",
          "verdict": "avoid",
          "outcome": "The attribution depends on schedule order.",
          "explain": "Both jobs could issue queries during the overlap."
        },
        {
          "label": "Match the query ID with the session and execution time.",
          "verdict": "best",
          "outcome": "The review starts with a specific correlation.",
          "explain": "A shared hour is weaker evidence than a matching identifier.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "The query is accounted for. A separate export has no matching run record. How should the reviewer close the finding?",
      "choices": [
        {
          "label": "Document the verified query and investigate the export separately.",
          "verdict": "best",
          "outcome": "The unresolved operation remains visible.",
          "explain": "A query match cannot account for another operation."
        },
        {
          "label": "Mark every action by that role as explained.",
          "verdict": "avoid",
          "outcome": "The export loses its review trail.",
          "explain": "Role reuse requires evidence for each disputed action."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Relying only on Event history.** It is a useful recent view, not a complete long-term archive. Configure trail delivery or an event data store for required retention.
- **Logging management events while expecting object-level evidence.** Review whether the relevant data events are selected for the resource and account.
- **Assuming CloudTrail includes application details.** Add safe structured application logs and correlate with a job or request identifier.
- **Letting workload administrators control the only copy of their logs.** Place the archive in a separately administered account and restrict deletion.
- **Treating a green trail status as proof of coverage.** Check selectors, destinations, permissions, and recent delivery evidence.
- **Writing full payloads into logs.** Record the minimum useful context and keep credentials and sensitive data out of routine diagnostics.
:::

:::exam-lens Exam focus
- Select CloudTrail to track AWS API activity and identify principals, actions, and resources.
- Distinguish Event history, trails, and CloudTrail Lake by retention and analysis needs.
- Use CloudWatch Logs for application logs, not as a substitute for account API history.
- Recognize why data events and management events have different coverage.
- Combine Lake Formation access auditing with workload logs when an investigation needs both authorization context and processing details.
:::

## Summary

- CloudTrail records AWS account activity and supports operational, risk, and compliance review.
- Trails deliver selected events to S3 and optional analysis destinations.
- CloudTrail Lake centralizes selected events for retention and queries.
- Application logs supply business and job context that API records may not include.
- Logging coverage, archive security, and retention need explicit ownership and verification.
- Keep audit records useful by correlating identifiers while minimizing sensitive log content.
