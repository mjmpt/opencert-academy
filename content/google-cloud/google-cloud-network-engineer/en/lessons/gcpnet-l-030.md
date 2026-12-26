---
id: gcpnet-l-030
exam: google-cloud-network-engineer
exam_version: Course based on Professional Cloud Network Engineer exam guide v2.6
objective_ids:
- gcp-nw-5.1
lang: en
title: Enable network audit logs for operational evidence
summary: Enable Data Access audit logs deliberately, preserve access to them, and distinguish API audit evidence
  from network flow telemetry.
origin: ai-draft
sources:
- url: https://cloud.google.com/logging/docs/audit/configure-data-access
  title: Enable Data Access audit logs
  checked: '2026-12-13'
  expect:
  - Data Access audit logs are disabled by default
  - Private Logs Viewer
- url: https://cloud.google.com/logging/docs/audit
  title: Cloud Audit Logs overview
  checked: '2026-12-13'
  expect:
  - Admin Activity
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
A managed services provider receives an audit finding after an analyst cannot determine which identity read sensitive service data. The project has Admin Activity entries, but the investigator expected records of data reads. The network operations lead must enable the right audit category, preserve visibility for responders, and avoid confusing API audit evidence with packet flow records.
:::

## What you need to know

### Audit categories answer different questions

Cloud Audit Logs record administrative and data access activity for Google Cloud resources. Admin Activity logs capture actions that modify resource configuration or metadata. Data Access logs cover API calls that read configuration or metadata and user-driven calls that create, modify, or read user-provided data. A question about who read data points to Data Access logging, not VPC Flow Logs.

Data Access logging is disabled by default for most services, with documented exceptions. An operator must enable it for the services and scope where evidence is needed. The configuration can be applied at organization, folder, or project scope. A parent policy can affect child resources. A project administrator should inspect inherited configuration before assuming a local change will enable or disable a category.

Data Access records can have significant volume. Decide which services need this evidence, who reviews it, and how long it must remain available. Route logs to the required destination if central retention or analytics is part of the control. Retention and routing should be planned together with expected log volume.

### Access and interpretation

The ability to change logging configuration does not automatically grant the ability to read every resulting log. Access to Data Access entries in the `_Default` bucket requires the appropriate permissions. Google documents the Private Logs Viewer role as including the permissions needed to view Data Access audit logs there. A responder who can view ordinary logs may still lack access to private log categories.

When investigating, preserve the project, principal, service, time range, and operation in the ticket. Filter for the relevant resource and actor, then inspect the audit record fields. Avoid treating the presence of an entry as proof that an application request succeeded. Audit records show API activity; application logs and service metrics may be needed to establish outcome and latency.

### Audit logs versus network telemetry

VPC Flow Logs provide network flow telemetry for supported resources. Firewall rule logging records matching firewall decisions when configured. Audit logs show control-plane or data access API operations. These data sources answer different questions and have different activation controls.

For example, an audit log can identify an identity that changed a route configuration. A flow record can show traffic between addresses. A firewall log can help explain an allowed or denied connection. Combining them in an incident timeline is useful, but one source cannot stand in for another.

## How it works in practice

During a quarterly control review, the provider chooses to enable Data Access logs for a sensitive storage service across its production folder. The team first checks the organization and folder policy, confirms the exact service category, and assigns a logging administrator to update the policy. Responders receive a role that permits access to the resulting private log entries.

Use the console's IAM Audit Logs page to review service categories and scope. After the change, generate a controlled read using an approved test identity. Search the resulting log entry and record the actor, method, resource, and timestamp. Confirm that a responder account can read the entry. Repeat after policy changes and when new projects enter the folder.

The operational record should state the enabled categories, the policy scope, log destination, retention expectation, and the role used by responders. This gives the next shift a reproducible check. If the expected entry is missing, verify whether logging is enabled for the service, whether an inherited policy applies, whether the principal is exempted, and whether the viewer has private-log permissions.

When a project is moved between folders, revisit the logging control. The effective policy can change even though the project identifier remains the same. Include folder placement in the review checklist and compare the resulting policy with the organization's control standard. A test read after a move can confirm that the policy is still effective. Record the test identity and timestamp so an auditor can distinguish a controlled validation from ordinary user activity.

Logging configuration should also have an owner. Assign a team to review policy changes, a separate operational role to investigate records, and a documented escalation path when a required category is unavailable. This prevents a common operational gap: a technically correct policy that nobody checks, or an available log that incident responders cannot access during an outage. Review access periodically and remove permissions when the on-call responsibility changes.

Make the verification repeatable. Keep a test procedure that names the approved service operation, expected principal, expected log category, and location where the record should appear. Use a non-sensitive test resource when possible. The procedure lets a new responder validate logging without improvising an operation against customer data. Store the procedure beside the control owner and escalation details, not only in an individual engineer's notes.

For network operations, correlate audit events with a maintenance window and the network change record. A route update may be followed by flow changes or connection failures, but the timing alone does not establish cause. Compare the actor and method in the audit entry with the approved change, then use route state and network telemetry to test the data-plane effect. This separation keeps the investigation evidence-based and avoids blaming an API action simply because it occurred near an incident.

| Source | Main question answered | Example evidence |
| --- | --- | --- |
| Admin Activity audit log | Who changed cloud configuration? | A route or firewall configuration update |
| Data Access audit log | Who read or changed service data through an API? | A data read by a principal |
| VPC Flow Logs | Which network flows were observed? | Source and destination addresses and traffic metadata |
| Firewall rule log | Which logged firewall rule matched traffic? | Allow or deny decision associated with a rule |

:::warning Common pitfalls
- Expecting Data Access entries without enabling them. Verify the service category and effective policy scope.
- Assuming project configuration overrides organization policy. Check inherited settings and exemptions.
- Granting broad project roles to investigators. Use an appropriate least-privilege log viewing role.
- Treating VPC Flow Logs as an identity audit trail. Use audit logs for API principal evidence.
- Enabling every category without estimating volume. Scope the requirement and plan routing and retention.
:::

:::predict An investigator sees an Admin Activity event for a service configuration change but no record of a later API data read; the service Data Access category is not enabled at the project. Does the missing read entry establish that nobody accessed the data?
No. Data Access logging is disabled by default for most services, so the absence of an entry is not evidence that no read occurred. Check effective organization, folder, and project audit policy, including exemptions, and enable the required category for future evidence. Confirm the investigator has permission to view private Data Access entries. Use application evidence for the earlier period and state the logging gap clearly in the incident record.
:::

:::exam-lens Exam focus
- Identify Data Access logs when a scenario concerns API reads or writes of user data.
- Recognize the default disabled state for most services.
- Understand that organization, folder, and project configuration scopes can interact.
- Match viewer permissions to private Data Access log visibility.
:::

## Summary

- Audit categories capture different kinds of activity.
- Data Access logs generally require explicit enablement.
- Parent policy and exemptions can affect project-level expectations.
- Private Logs Viewer provides permissions for Data Access logs in the default bucket.
- Flow logs, firewall logs, and audit logs provide complementary evidence.
