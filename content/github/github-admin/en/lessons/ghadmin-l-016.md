---
id: ghadmin-l-016
exam: github-admin
exam_version: GH-100 skills measured as of July 2026
objective_ids:
- gha-2.7
lang: en
title: Read license consumption across an enterprise
summary: Use licensing reports and deployment context to explain user consumption, investigate anomalies, and plan
  an evidence-based cleanup.
origin: ai-draft
sources:
- url: https://docs.github.com/en/enterprise-cloud@latest/billing/how-tos/manage-plan-and-licenses/view-enterprise-usage
  title: Viewing usage for your GitHub Enterprise plan
  checked: '2026-12-13'
  expect:
  - Click Licensing to show detailed information on license use
  - number of consumed licenses is shown
- url: https://docs.github.com/en/enterprise-cloud@latest/billing/how-tos/troubleshooting/enterprise-license-usage
  title: Troubleshooting license usage for GitHub Enterprise
  checked: '2026-12-13'
  expect:
  - auditing license reports
  - same email address is associated with all of the user's accounts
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
A software company’s finance team sees its GitHub Enterprise Cloud license count rise after a merger. The platform team also runs GitHub Enterprise Server for a restricted development group. Finance asks whether duplicate accounts, invitations, or the Server deployment explain the change before the next renewal forecast is prepared.
:::

## What you need to know

### Consumption is an account-level observation

A license report is evidence about the account’s recorded use, not a personnel roster or a complete identity audit. An enterprise owner or billing manager can inspect enterprise usage in GitHub Enterprise Cloud. On the enterprise page, Billing and licensing leads to Licensing, where the administrator can review consumed counts and available detail. The report can be downloaded for reconciliation. The information shown varies with the enterprise setup, including whether Server usage has been synchronized.

A consumed count should be interpreted with the billing model in mind. The Cloud licensing page can show consumed licenses and, for usage-based billing, an estimated monthly payment assuming no further changes. For volume billing, it can show available licenses and subscription expiration. These figures answer related but different questions. One describes current consumption. Another concerns the subscription allowance or a projection. Do not treat an estimate as a final invoice or a seat limit as the count of active employees.

### Cloud and Server must be reconciled

A GitHub Enterprise license can cover use of both Enterprise Cloud and Enterprise Server. To see combined license details and avoid counting the same person separately across deployments, usage needs to be synchronized. GitHub Connect can synchronize usage automatically, or an administrator can use the documented manual upload process. The enterprise Licensing page reports timestamps and status for the Server synchronization. A never-synced state means the configured connection has not produced a successful usage update. It does not prove that the Server deployment has no users.

When reconciliation is needed, start with the enterprise report and sync timestamp. On Server, an administrator with access to licensing can export license usage. A manual process carries the exported file to the Cloud enterprise’s Licensing area. Automatic synchronization is a separate choice. Follow the organization’s change controls and data handling rules for either method. The documentation explains that synchronization transmits user IDs and email addresses for Server accounts to Cloud. That data flow should be understood before enabling or changing the method.

### Duplicate identity records are a common cause

An unexpected count can result when the same person has accounts that do not match in the way the licensing system expects. GitHub’s troubleshooting guidance points administrators toward verified domains and accounts without an email address from a verified domain, then toward checking whether the same email address is associated with the user’s accounts. After an identity correction, inspect the last license sync job. If it predates the correction, the report may not yet reflect the updated identity relationship.

Privacy limits matter during investigation. Enterprise owners cannot directly access user account details for this troubleshooting purpose unless the enterprise uses Enterprise Managed Users. A count anomaly does not authorize an administrator to bypass that boundary. Use reports and permitted identity administration workflows, and involve the account owner or the appropriate support channel when the documented evidence is insufficient.

### Reports support decisions, not automatic deletion

A CSV or detailed report can help sort records by deployment, status, or user attributes exposed to the administrator. It does not decide whether a person still needs access. Before removing a user or changing an identity, check the employment or vendor record, repository ownership, team responsibilities, automation dependencies, and retention requirements. A dormant user may still be a member or owner in an organization. Any cleanup should use an access review and documented approval.

| Evidence | What it helps answer | What it does not establish |
|---|---|---|
| Licensing summary | Current consumed count and account context | Which business owner approved every user |
| Downloaded license details | Which records contribute to the report | That each record is unnecessary |
| Server sync timestamp | Whether Server usage has recently reached Cloud | That every person was matched correctly |
| Verified-domain review | Whether account email identity needs investigation | That an account can be deleted safely |

## How it works in practice

The platform administrator receives a ticket with a 14-seat rise and a request to recover unused seats. The company has a Cloud enterprise, two organizations acquired in the merger, and one Server instance. The administrator first records the observation date, the billing model shown, and the reported count. They avoid comparing a usage-based estimate with an older volume entitlement as if they were the same measure.

Next, the administrator opens the enterprise’s Billing and licensing page, selects Licensing, and downloads the license details. The first review checks whether the report includes Server usage and whether its synchronization timestamp is current. The Server row says the last sync is three weeks old. That fact changes the investigation: the total cannot yet be treated as a fresh combined view.

The Server administrator exports its license usage through the instance’s licensing settings. The Cloud owner follows the approved manual synchronization process, uploads the usage file, and records the completion time. If the organization instead uses GitHub Connect, the administrator verifies that its automatic weekly synchronization is enabled and reviews the displayed sync event. They do not perform both methods casually, because the goal is a clear, auditable state and a known refresh time.

After synchronization, the owner downloads a current report and groups possible duplicate identities for review. Several records have email addresses outside the company’s verified domains. The owner asks the identity team to compare those accounts with the merger’s identity roster. They check whether the same person’s Cloud and Server accounts use matching email addresses. They do not infer identity from a similar username alone.

A user’s email address is corrected through the normal account process. The license owner notes the change time and checks the last sync job. Because the job predates the correction, they trigger the documented refresh or wait for the next scheduled sync according to the chosen method. They then obtain a new report. The resulting evidence supports a smaller duplicate count, while a remaining rise is assigned to the acquired organizations for access review.

The cleanup ticket is not closed by deleting every account in the candidate list. Organization owners confirm repository ownership and team coverage. The manager confirms that external consultants have completed their work. The platform owner removes only approved access through the normal offboarding process and checks the following report to understand the resulting license view. Finance receives the report date, count, billing context, sync state, and a short explanation of pending items. This keeps the forecast auditable without presenting a provisional identity match as a saving.

A concise record might look like this:

```text
Observation: 2026-12-13, Licensing page, Enterprise Cloud count increased
Billing context: usage-based estimate, no forecast treated as invoice
Server usage: manual upload completed, timestamp recorded
Review: possible duplicate identities sent to verified-domain identity review
Action: access changes require organization owner and manager confirmation
Follow-up: download a new report after license sync
```

This process deliberately separates measurement, identity matching, access authorization, and billing interpretation. Each step has its own owner. It also gives finance a repeatable comparison: report date against report date, same account scope, and known Server synchronization status.

### Evidence review: two accounts appear to consume two seats

An administrator reviews an enterprise licensing report and sees two accounts that appear to belong to one employee. The employee says one is used for daily work and the other for an acquired organization. The report shows both identities in the enterprise view, while a manager’s spreadsheet lists the person only once. The mismatch is not enough to conclude that the report is wrong or that one account can be removed safely.

The administrator compares the account identities and associated email addresses, checks whether the person participates in multiple organizations, and reviews the documented enterprise license troubleshooting guidance. One explanation is that separate accounts are being associated with the same person in a way that affects consumption. Another is that the spreadsheet is stale or scoped to only one organization. A third is that the second identity has a legitimate access need that would be disrupted by cleanup. The report is current evidence of consumption; it is not, by itself, a people directory or an authorization to delete access.

The response begins with an owner confirmed account mapping. The employee and identity team verify which accounts are active, what each is used for, and whether the same email address is associated with the accounts as required by the cited troubleshooting material. The enterprise owner compares the licensing report before and after any approved identity correction. If one account is no longer needed, its access is removed through the normal identity and repository ownership process, then the report is checked again. If both remain necessary, the organization records why rather than treating the second seat as waste.

For forecasting, the administrator separates confirmed users from unresolved identities and reports the time of each observation. A change in the count after cleanup is useful evidence, but it does not prove that the earlier report was defective. It reflects the state observed at each point. A controlled reconciliation preserves access continuity and gives finance a defensible number instead of a speculative savings estimate.

:::predict ghadmin-l-016-predict What must be verified before the administrator removes the second account shown for one employee?
Verify the account mapping, associated email information, active use, and repository or organization access with the employee and identity owner. The licensing report proves both accounts are counted in its view, but it does not establish that either account is unnecessary. Remove access only through the approved identity process.
:::

:::warning Common pitfalls
- **Treating a count as a list of people to remove.** Use an access review and confirm business ownership before changing memberships.
- **Comparing different billing measures.** Record whether the page shows usage-based billing or volume billing and explain what the figure represents.
- **Ignoring an old Server sync.** Confirm the synchronization status and refresh the evidence before claiming a combined count.
- **Matching users by display name.** Follow the documented email and verified-domain checks instead of guessing from similar names.
- **Assuming the owner can inspect all account details.** Respect the privacy boundary and use permitted identity workflows.
:::

:::exam-lens Exam focus
- Find enterprise license use through Billing and licensing, then Licensing.
- Explain why Cloud and Server usage needs synchronization for a combined view.
- Interpret sync timestamps and account identity mismatches as possible causes of unexpected consumption.
- Distinguish usage estimates from available volume licenses and from a final bill.
:::

## Summary

- Enterprise owners and billing managers can review enterprise usage in Cloud.
- Detailed license reports help explain consumption but do not authorize account removal.
- Cloud and Server records need a current synchronization for combined license review.
- Verified domains and consistent account email addresses can help investigate duplicate consumption.
- Recheck the report after an identity correction and a successful sync.
