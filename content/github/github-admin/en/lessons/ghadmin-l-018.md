---
id: ghadmin-l-018
exam: github-admin
exam_version: GH-100 skills measured as of July 2026
objective_ids:
- gha-3.2
lang: en
title: Use security overview to direct defensive work
summary: Combine enterprise security visibility, feature coverage, alert context, and access boundaries to prioritize
  remediation and protect repository data.
origin: ai-draft
sources:
- url: https://docs.github.com/en/code-security/concepts/security-at-scale/security-overview
  title: Security overview
  checked: '2026-12-13'
  expect:
  - identify repositories that require intervention
  - Security overview displays active alerts raised by security features
  - metrics can change for the same historical time period
- url: https://docs.github.com/en/enterprise-cloud@latest/admin/enforcing-policies/enforcing-policies-for-your-enterprise/enforcing-policies-for-code-security-and-analysis-for-your-enterprise
  title: Enforcing policies for code security and analysis for your enterprise
  checked: '2026-12-13'
  expect:
  - policies to manage the use of security features
  - does not disable the features for repositories where the features are already enabled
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
A retail company’s security team finds an exposed credential report and several repositories with overdue code alerts. The enterprise owner needs a defensible way to find the affected repositories, determine whether missing results mean missing risk or missing coverage, and assign remediation without exposing repository details to people who lack access.
:::

## What you need to know

### Security overview is a visibility and prioritization tool

Security overview gives an organization or enterprise a view of security findings and trends, helping teams identify repositories that need intervention. Depending on the account and enabled products, views can include alert types and information about detection, remediation, and prevention. Filters narrow the data to a selected organization, repository set, alert type, or other supported attributes. The results are useful for triage and reporting, but they describe data visible to the current user and features that have produced alerts.

Security overview does not prove that a repository is secure. It displays active alerts raised by security features. A repository with no alerts might have no detected issues, but the relevant feature may not be enabled, or a weakness may remain undetected. The first operational question is therefore not simply “How many alerts?” It is “Which repositories are covered by which security capabilities, and what do the visible alerts tell us?” A dashboard is a starting point for investigation, not a certificate of safety.

### Interpret views with their data model in mind

Security overview includes different views for broad trends and specific alert categories. The overview view can show trends in detection, remediation, and prevention. Risk views help teams examine vulnerability, code weakness, and leaked-secret risk. Filters change the displayed data and metrics. Many views use default branches of repositories the viewer can access. That scope matters when comparing results: a report filtered to a subset or a user with narrower access is not equivalent to an enterprise-wide review.

The dashboard combines historical alert status with current repository attributes in ways that can make historical reports appear different later. If a repository is archived or deleted, or an advisory changes, a report for an earlier period may not match the value seen on a previous date. For consistent compliance evidence, GitHub documentation recommends using the audit log rather than relying on security overview as an immutable record. Capture the date, filters, account scope, and export when a repeatable point-in-time review is required.

### Access controls shape what the administrator can see

Organization owners and security managers can view security data across repositories in their organization. Organization members generally see repositories for which they have access to security alerts. Enterprise owners can see aggregated enterprise data for organizations where they are organization owners or security managers; repository-level detail requires the appropriate role in the organization. A blank or absent repository row may therefore reflect permissions, filters, or feature coverage. Check those conditions before concluding that the data is missing or that an owner should be granted broader access.

Exports can help with analysis, but the exported data still needs controlled handling. Security overview supports downloading CSV data from several pages. Store exports in an approved location, limit access to people with a work need, and avoid circulating repository names, alert details, or leaked-secret metadata in broad channels. An export is a snapshot of the view and permissions at the time, not a substitute for an incident case or an audit record.

### Feature policy, enablement, and remediation are separate

Enterprise policies can govern whether organizations or repository administrators may use or change security features. A policy decision does not itself close alerts. Disallowing repository administrators from enabling a product for additional repositories also does not necessarily turn off features already enabled. Organization owners and security managers may retain authority under particular policies. Likewise, a policy that allows a security product does not guarantee it is enabled in each repository.

A useful coverage register records each repository’s owner, criticality, required feature, current enablement, last observed alert status, and exception. Use an enterprise policy to set governance boundaries, then verify the product’s availability and activation, then assign alerts to teams that can remediate them. For leaked credentials, the response process also needs containment and rotation through the credential owner’s systems. Closing or dismissing an alert in GitHub does not by itself invalidate a credential that is still active elsewhere.

| Observation | Possible interpretation | Next defensive check |
|---|---|---|
| Open alert appears in a repository | A security feature detected a condition requiring review | Assign an owner, validate severity, and track remediation |
| No alert appears | No active alert is shown in this view | Confirm access, filters, feature enablement, and coverage |
| Enterprise total differs by viewer | Access or organization role may differ | Compare roles, scope, and filters before expanding access |
| Historical metric changed | Repository or alert history may have changed | Use audit log evidence for consistent compliance reporting |
| Policy allows a feature | Local activation may still be required | Verify policy, prerequisites, and repository state |

## How it works in practice

The retail company’s security manager receives a report from a developer who may have committed a credential. The manager opens the enterprise Security and quality area and reviews the security overview. The manager records the date and filters, then narrows to secret scanning findings. A specific repository and alert are visible. The manager opens the alert through the approved workflow, assigns the repository owner, and follows the company’s credential incident process to revoke or rotate the exposed value. The dashboard identifies work; the incident process contains the credential.

The same view shows several repositories with no active alerts. The manager does not label them clean. The team compares the repository list with a maintained inventory of production repositories and checks which security features are enabled. Two repositories are absent because the manager lacks repository-level visibility. The enterprise owner confirms that the organization has not assigned the manager a role that grants that detail. Rather than grant broad enterprise access, the owner routes those repositories to the appropriate organization security manager for validation.

A third repository is visible but has no code scanning alerts. The owner checks whether the feature is enabled and whether its prerequisites are available. The organization’s GitHub Actions policy is restrictive, so the owner checks whether the workflow that runs code scanning can operate. The team identifies a policy and enablement gap, gets the organization owner’s approval, and schedules the change. After activation, they verify that scans run on the intended default branch and that results appear in the expected view. The absence of a prior alert is documented as unknown coverage, not as evidence of no vulnerabilities.

For monthly reporting, the team filters to production repositories and downloads the supported CSV data. It records the filter scope, date, and viewer role with the export. A compliance analyst asks why a metric for the previous month changed after a repository was archived. The security manager explains that repository attributes can reflect current state while alert status is historical. For a consistent audit trail, the analyst retrieves the relevant audit log evidence rather than treating the changing dashboard as an immutable month-end record.

A practical review worksheet is concise:

```text
Repository: inventory identifier and organization
Visibility: reviewer role and filters used
Coverage: required feature, enabled state, and last successful run
Finding: alert type, owner, due date, and incident reference if needed
Evidence: dated export or audit log reference
```

### Evidence review: an empty security view is not a clean bill of health

In a monthly review, a security manager sees no active alerts for a production repository. The repository inventory marks it as critical, but the manager’s view omits some repository detail. A second repository appears with an alert total of zero, although its code scanning setup was recently changed. A third has a visible secret scanning alert assigned to an owner. These observations are not equivalent. One is an access limitation, one is uncertain coverage, and one is visible remediation work.

The team considers competing explanations for the first empty result. The repository may have no active alerts. The feature may not be enabled, the manager may lack a role that exposes detail, or a filter may hide the repository. For the second, a changed setup may not yet have produced a successful analysis. The owner checks repository inventory, role scope, filters, feature state, and analysis status. A zero in a view is recorded as “no active alert shown under these conditions” until those checks establish broader coverage.

The visible secret alert is routed to its repository owner and handled through the credential response process. The security manager does not place alert content in a broad report. The enterprise owner avoids granting blanket access just to simplify the dashboard; the relevant organization security manager can validate repositories outside the current role. This keeps access proportionate while closing the evidence gap.

For reporting, the team saves the selected filters, viewing role, observation time, and export. It explains that historical metrics can change as repository and alert state changes. When an auditor needs a stable record of a past administrative action, the team uses the appropriate audit evidence rather than treating a dashboard snapshot as immutable. The case therefore produces three separate outcomes: one access question, one feature coverage check, and one alert remediation assignment. Only after those are resolved can the organization characterize coverage with confidence.

:::predict ghadmin-l-018-predict What should the manager verify before interpreting the zero alert count for the recently changed repository as evidence of coverage?
Verify that the repository is in scope, the manager’s access and filters expose it, the feature is enabled, and a successful current analysis is present. A zero alert count without those checks describes only what the current view shows, not whether the repository was scanned.
:::

:::warning Common pitfalls
- **Calling a repository safe because no alert appears.** Confirm feature coverage, permissions, filters, and default-branch scope.
- **Treating the dashboard as a fixed audit ledger.** Use audit logs for consistent compliance evidence when historical metrics can change.
- **Giving broad access to explain a missing row.** Check organization roles and route detail review to an authorized security manager.
- **Assuming a policy activates or fixes a feature.** Verify policy, product availability, enablement, and actual scan activity separately.
- **Closing an exposed-secret alert without rotating the credential.** Complete containment and rotation through the credential owner’s systems.
:::

:::exam-lens Exam focus
- Use security overview to find and prioritize repositories with active findings.
- Recognize that no alert can mean missing coverage or limited visibility.
- Account for role-based access, filters, and default-branch scope when interpreting dashboards.
- Separate enterprise policy, feature enablement, detection, and remediation evidence.
:::

## Summary

- Security overview helps teams locate intervention needs and view alert trends.
- It reports active alerts raised by enabled security features, not every possible weakness.
- The user’s permissions and selected filters affect the displayed information.
- Historical dashboard metrics can change; use audit log evidence when consistency matters.
- Protect exported data and connect findings to accountable remediation and incident processes.
