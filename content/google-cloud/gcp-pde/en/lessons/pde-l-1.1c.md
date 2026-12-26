---
id: pde-l-1.1c
exam: gcp-pde
exam_version: "standard exam guide v4.2 (version taken from the PDF title; no date printed)"
objective_ids: [pde-1.1]
lang: en
title: "Compliance evidence: audit logs, policy guardrails and access reviews"
summary: "Admin Activity logs show changes; Data Access logs show reads and writes. Data Access logging must be enabled deliberately for regulated data. Organization policies prevent risky calls before they succeed. Scheduled reviews remove grants that drift over time. Evidence must survive in a sink outside the owners reach."
origin: ai-draft
sources:
  - url: https://cloud.google.com/logging/docs/audit
    title: "Cloud Audit Logs overview (Google Cloud)"
    checked: 2026-12-10
    expect: ["Audit Logs"]
  - url: https://cloud.google.com/resource-manager/docs/organization-policy/overview
    title: "Organization policies overview (Google Cloud)"
    checked: 2026-12-10
    expect: ["organization policies"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
Six months after a clean review, a regulator asks a harder question: prove who read the customer dataset last quarter, prove the pipeline could not write to a personal bucket, and prove that access removed for a departed employee actually stopped. The data platform keeps no such evidence in one place. Logs expire quickly, three teams granted access by chat message, and nobody can list which organization policies apply. The lead engineer must build evidence by design so the next audit becomes a collection exercise instead of an investigation.
:::

## What you need to know

### Audit logs record administration and access

Cloud Audit Logs record API activity in Google Cloud. Admin Activity logs capture control plane changes such as policy edits, dataset creation, and IAM grants, and they are retained by default for a longer period. Data Access logs capture reading or writing data itself, such as a BigQuery query or a storage object read, and they are off by default for many services because of volume. That default matters in exam scenarios: a team that cannot produce evidence of dataset reads may simply never have enabled the log type that records reads. System Event logs record Google side events, and Access Transparency logs record access by Google staff in supported cases, which helps answer who at the vendor touched support cases. The design task is to enable Data Access logging deliberately for regulated datasets, route logs to a sink the dataset owners cannot alter, and keep them for the period the regulation requires. Logs that expire in days cannot prove a quarter of access.

### Organization policies set guardrails

Organization policies constrain what any project under the policy can do, even when an IAM binding would allow it. A policy can require that buckets use uniform bucket level access, restrict which service account keys may be created, limit resources to approved locations, or require customer managed keys for certain resources. The value for a data platform is preventive: a tired engineer at midnight cannot create a public bucket or a long lived key in a regulated folder because the policy refuses the call. Policies apply at organization, folder, or project level and inherit downward, so placing regulated data projects in a dedicated folder gives the guardrails a clean scope. Exam stems that describe a one off human error caught too late often expect a preventive policy rather than another review meeting. Stems that describe a policy blocking a legitimate new pattern expect a scoped exception in a separate folder, not removal of the guardrail for the whole organization.

### Access reviews close the loop

Bindings drift. People change teams, vendors finish contracts, and test grants survive launches. An access review compares current bindings with the intended list per dataset and workload, then removes or revalidates each entry. For data platforms the review list is short enough to be real: dataset readers and writers, bucket object admins, service accounts with keys, and anyone holding primitive roles. Automating the comparison matters because a spreadsheet copied once goes stale immediately. A scheduled job can export policy bindings, diff them against the approved baseline, and alert on additions. IAM policy change events in Admin Activity logs provide the same signal in near real time, so a new grant to a personal account page the platform owner the same day. The exam contrast is between detective evidence, which audit logs provide, and preventive control, which organization policies provide. A complete design uses both, plus the periodic review that removes grants neither control could foresee.

### Evidence packages for auditors

Auditors rarely accept a screenshot of a console. They accept a reproducible package: log extracts covering the period, the policy list for the folder, the binding history, and a short narrative tying each control to a requirement. Building that package by design means log sinks write to a locked bucket in a separate project, policy exports run on a schedule, and dataset documentation names the owner who can explain each grant. Retention alignment is part of the package: if the regulation demands evidence for twelve months, log retention and export schedules must cover twelve months, and lifecycle rules on the evidence bucket must match. The common failure is confident staff with weak archives. They know access was correct, but the logs that proved it were deleted on a thirty day cycle. When a stem asks for proof months later, check log retention and sink destination before discussing perfect IAM design, because unretained evidence fails the audit regardless of intent.

### Log retention and sink design as audit infrastructure

Evidence quality depends on boring infrastructure choices made before any audit. Log sinks route Admin Activity and Data Access entries to Cloud Storage or BigQuery datasets in a security project that dataset owners cannot modify, which prevents the audited party from editing its own record. Retention follows the regulatory horizon with margin, because an auditor may request thirteen months when the rule says twelve. Sink filters select the regulated folders and services, so volume stays affordable while coverage stays complete. Export jobs to the evidence bucket add immutability through retention policies where the regulation demands tamper evidence. Time synchronisation and complete principal fields make timeline reconstruction possible without joining three partial extracts. Exam scenarios that show logs expiring in thirty days or living in an editable project are infrastructure faults, not analyst faults. Fix the sink, retention, and ownership first, then the queries that read them become trivial. The same infrastructure serves incident response, since a trustworthy timeline is the first asset responders need during any investigation.

## How it works in practice

The engineer creates a log sink for the regulated folder, enables Data Access logging for BigQuery and Cloud Storage in the data projects, and exports IAM bindings weekly into the evidence bucket. The query below reads one week of audit entries for a protected dataset from the sink target, using a placeholder dataset name.

```sql
SELECT
  timestamp,
  protoPayload.authenticationInfo.principalEmail AS actor,
  protoPayload.requestMetadata.callerIp AS caller_ip,
  resource.labels.table_id AS table_id
FROM `evidence-prod-01.audit_exports.cloudaudit_googleapis_com_data_access`
WHERE timestamp >= TIMESTAMP_SUB(CURRENT_TIMESTAMP(), INTERVAL 7 DAY)
  AND resource.labels.table_id = 'customer_orders'
ORDER BY timestamp DESC
```

The export shows the loader service account, two analyst identities, and one unexpected personal account that received a grant two weeks earlier. The grant is removed the same day, and the Admin Activity extract explains who added it and why the ticket said temporary support. The next audit package therefore contains the read evidence, the grant change record, and the removal record with dates that line up. Nothing in the package depends on someone remembering a chat message.

Building the evidence store, the engineer creates a locked bucket in the security project, routes folder audit logs through two sinks for storage and warehouse exports, and sets retention beyond the regulatory horizon. A test query reconstructs one quarter of reads for the protected dataset in minutes, including the grant change and removal that answered the regulator. The monthly binding export lands in the same bucket with its own retention rule, so policy evidence and access evidence share one governed home. Auditors now receive extracts produced by scheduled infrastructure, and the team stops assembling screenshots under deadline.

### Comparison

| Control kind | Example | Moment it acts |
| --- | --- | --- |
| Preventive | Organization policy refuses a public bucket | At the moment of the API call |
| Detective | Data Access log records a dataset read | After the call, as evidence |
| Corrective | Access review removes a stale grant | On the review cycle or alert |
| Perimeter | VPC Service Controls blocks an external copy | At the boundary during the call |

Match the control kind to the stem verb: prevent, prove, or remove. Offering proof when the stem asks for prevention, or the reverse, loses the mark.

:::predict An auditor asks who changed a BigQuery dataset policy last month. Data Access logs are enabled, but the team cannot find the event in its central review project. The project audit shows an export sink filter that excludes that dataset. What should the administrator do?
Correct the sink filter to include the relevant dataset events, verify the destination permissions and retention, then generate a harmless test policy change in an approved test environment and confirm it arrives. Existing log enablement does not prove central collection. Preserve the source audit records and document the gap rather than claiming the missing event never occurred.
:::

:::warning Common pitfalls
- Assuming Data Access logs exist by default for every regulated dataset.
- Keeping audit logs in the same project the dataset owners can delete or alter.
- Relying on a one time spreadsheet instead of a scheduled binding export.
- Removing an organization policy for everyone when a scoped folder exception would do.
- Shortening log retention below the period an auditor may request.
:::

:::exam-lens Exam focus
- Name which audit log type records reads versus administration changes.
- Choose organization policies for prevention and audit logs for proof.
- Design log sinks and retention around the audit period, not the default period.
- Close drift with scheduled access reviews and change alerts.
:::

## Summary

- Admin Activity logs show changes; Data Access logs show reads and writes.
- Data Access logging must be enabled deliberately for regulated data.
- Organization policies prevent risky calls before they succeed.
- Scheduled reviews remove grants that drift over time.
- Evidence must survive in a sink outside the owners reach.
