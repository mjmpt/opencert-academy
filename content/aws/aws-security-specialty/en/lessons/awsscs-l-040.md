---
id: awsscs-l-040
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-governance-6.3
lang: en
title: Aggregate compliance findings across an AWS organization
summary: Centralize resource compliance evidence while preserving account, Region,
  and rule scope.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain6.html
  title: SCS-C03 Domain 6, Security Foundations and Governance
  checked: '2026-12-13'
  expect:
  - Implement a secure and consistent deployment strategy for cloud resources
- url: https://docs.aws.amazon.com/config/latest/developerguide/aggregate-data.html
  title: Aggregating AWS Config data
  checked: '2026-12-13'
  expect:
  - An aggregator is an AWS Config resource type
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
A manufacturing company has separate AWS accounts for production, engineering, and security. Internal audit asks whether required encryption controls pass in every production Region. Each account has local AWS Config rules, but account teams send different spreadsheets with inconsistent timestamps. The security team needs a central view that preserves the source account and Region so an owner can investigate each finding.
:::

## What you need to know

### Aggregation centralizes visibility

An AWS Config aggregator collects configuration and compliance data from source accounts and Regions into a central view. It is designed to provide organization-level or multi-account visibility without replacing the source account's Config recorder or rules. The source accounts still need to record relevant resources and evaluate the controls. Aggregation does not repair missing recording, create a rule in a source account, or make an unevaluated resource compliant.

An aggregator can use an AWS Organizations setup or explicit account and Region sources. Organization-based aggregation depends on the required permissions and authorization being configured. An authorized administrator can configure an organization aggregator for member accounts. For explicit sources, the central configuration identifies the accounts and Regions to include. In either model, confirm that the intended source population is represented and that newly added accounts are included by the chosen method.

Aggregated data is read-only in the aggregator context. To change a source rule, resource, or remediation setting, act in the source account with the appropriate authorization. This distinction supports centralized monitoring while leaving operational ownership in the workload account. A central analyst can identify a failing control and route it to the responsible team without silently taking control of its resources.

### Preserve dimensions when reporting

Compliance status should be examined with its dimensions: rule, resource type, account, Region, and time. A count of noncompliant resources can rise because the organization added accounts or enabled recording, even when no existing workload became less secure. A percentage can improve when an out-of-scope population disappears from the denominator. Good reporting documents the population and control definition alongside the metric.

The aggregator's freshness matters. Source data must be recorded and evaluated before it can appear centrally. Treat the central view as a collection point with a propagation interval, not as a synchronous global transaction. If a security incident requires immediate confirmation, query or inspect the source account through the approved response process as well as reviewing aggregated findings.

A central dashboard is useful for prioritization, but it is not itself proof that every account is covered. Compare the aggregator's source list with the authoritative account inventory. Check each required Region and the Config recording status. Validate a sample of findings in source accounts, especially after onboarding changes or a rule rollout.

### Combine aggregation with a deployment strategy

A consistent compliance program has distinct responsibilities. A governance team defines the control and its accepted exceptions. Platform owners deploy rules or conformance packs. Account teams remediate resources and retain change evidence. Security operations monitors findings and overdue items. AWS Config aggregation provides the shared evidence view, while Organizations and deployment tooling can help establish coverage. These mechanisms complement one another but solve different problems.

An organization aggregator can collect data from accounts managed through AWS Organizations when the required setup is complete. A delegated administrator may manage relevant security services centrally, subject to service-specific configuration. Do not infer that merely enabling an organization or assigning a delegated administrator has deployed every Config rule. Verify both the collection path and the evaluation controls in each source environment.

## How it works in practice

The manufacturing company defines the population as production accounts in approved Regions. It compares that list with AWS Organizations and its account inventory. It then verifies the Config recorder, encryption rule, and data flow for a pilot account. After the pilot confirms the expected source account and Region appear in the central aggregator, the team expands deployment and validates the final coverage.

A review workflow can be organized as follows:

1. Inventory source accounts, required Regions, and in-scope resource types.
2. Select organization-based or explicit source configuration based on account governance and operational ownership.
3. Configure the aggregator in the designated security account and complete any required authorization.
4. Confirm that each source account records the relevant configuration items and has the intended rule deployed.
5. Inspect aggregated compliance by account, Region, rule, and resource, then compare the included population with the inventory.
6. Route each actionable finding to the source account owner with the resource identifier and evidence timestamp.
7. Investigate unknown or stale results in the source account before reporting a pass or breach.
8. Reconcile coverage after account creation, closure, Region expansion, or baseline changes.

The account owner should fix the resource through the normal change process. The security team then checks for a new evaluation result and confirms that it has propagated to the aggregator. If an exception is approved, document its owner, scope, rationale, expiration or review date, and any compensating control. Do not mark the resource compliant by changing a dashboard or excluding the account informally.

| Reporting view | Strength | Limitation to account for |
|---|---|---|
| Source account Config console | Direct view of local rules and resource evaluation | Requires access to each account and Region |
| Config aggregator | Central account and Region comparison | Depends on source recording, evaluation, and aggregation setup |
| Security Hub central findings | Consolidated findings from integrated security services | Findings depend on enabled standards, controls, integrations, and source data |
| Spreadsheet export | Easy to attach to a fixed audit package | Can become stale and lose scope or timestamp context |

Use the tool whose evidence matches the requirement. An aggregator is suited to Config data. Security Hub organizes findings from supported security services and standards. They can complement each other, but a Security Hub finding does not automatically substitute for a specific AWS Config rule result. A spreadsheet can preserve a point-in-time package, but only when it records the export time, source population, rule identifiers, and relevant status details.

### Interpret exceptions and incomplete coverage

A missing account can be more serious than a visible noncompliant resource because it hides the state of an entire workload. Track coverage exceptions separately from control failures. A useful report has at least three categories: evaluated and compliant, evaluated and noncompliant, and not evaluated or unavailable. The exact status values should remain visible where the product exposes them rather than collapsing all states into a single pass rate.

When a source account is newly enrolled, allow for recorder setup and evaluation. During that interval, report onboarding as incomplete. When a Region is not used, document the reason and the rule that determines whether it is excluded. When a resource type is not recorded, decide whether it is irrelevant to the control or a genuine gap. These decisions belong in the control design, not as ad hoc interpretation during an audit.

:::predict The aggregator omits a production account that appears in the organization inventory. Can the central encryption report claim full coverage?
No. Reconcile source configuration and authorization, verify recorder and rule coverage in that account and Region, and mark the report incomplete until its data arrives.
:::

:::warning Common pitfalls
- **Assuming the aggregator deploys controls.** Verify that every source account has the intended recorder and rule or conformance pack.
- **Treating a central dashboard as complete coverage.** Reconcile source accounts and Regions against the authoritative inventory.
- **Routing a finding without source context.** Include account, Region, rule, resource identifier, status, and evaluation time.
- **Reporting a pass rate without its denominator.** State the population and distinguish missing evaluations from passing results.
- **Changing an exception in a report only.** Record formal approval and implement the approved scope in the source control process.
:::

:::exam-lens Exam focus
- Explain how an AWS Config aggregator centralizes source account and Region data.
- Distinguish collection of data from deployment and evaluation of rules.
- Identify the need for source recording, rule coverage, and authorization.
- Evaluate organization-wide compliance with account, Region, rule, and freshness context.
- Route remediation to the resource owner and verify the resulting evaluation.
:::

## Summary

- Aggregators provide central visibility into AWS Config data from source accounts and Regions.
- Aggregation does not deploy rules or compensate for missing source recording.
- Coverage must be reconciled against an authoritative inventory.
- Preserve status, source, scope, and timestamp when reporting compliance.
- Workload owners remediate source resources; central teams monitor and verify.
- Keep incomplete evaluation and approved exceptions distinct from compliant results.
