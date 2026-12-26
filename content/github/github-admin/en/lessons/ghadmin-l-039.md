---
id: ghadmin-l-039
exam: github-admin
exam_version: GH-100 skills measured as of July 2026
objective_ids:
- gha-5.5
lang: en
title: Reduce license and resource waste with evidence
summary: Distinguish current seat use from billable activity and test a reversible way to reduce costs.
origin: ai-draft
sources:
- url: https://docs.github.com/en/billing/concepts/enterprise-billing/billing-for-enterprises
  title: Billing for GitHub Enterprise
  checked: '2026-12-13'
  expect:
  - number of unique users across your deployments
- url: https://docs.github.com/en/billing/concepts/enterprise-billing/usage-based-licenses
  title: Usage-based billing for enterprise licenses
  checked: '2026-12-13'
  expect:
  - Pending invitations to join an organization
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
A company is preparing its annual GitHub Enterprise renewal and has also seen Actions storage grow. The administrator must recommend practical changes while preserving access for active staff and keeping required workflows reliable. The review covers unique-user licenses and metered resource use separately.
:::

## What you need to know

### Treat licenses and metered products as separate resource classes

GitHub Enterprise licensing is based on unique users across the covered deployments. One person who belongs to multiple organizations in the same cloud deployment does not automatically represent multiple licenses. A user working across Enterprise Server and Cloud may require license usage synchronization so that the same person is not counted twice. Review identity matching and synchronization before concluding that a duplicate represents waste.

A consumed license and a billable license can differ under usage-based billing. The current count answers who is using a license now. The billing-cycle measure can include unique users who consumed one during the period even if they later stopped. Adding or removing access therefore has a security and cost effect that depends on the billing model and timing. Pending invitations do not consume a license. Do not promise an immediate credit from removing someone; check the current billing-cycle rule and agreement.

Metered products such as Actions, Codespaces, or other paid features are a different analysis. A license report identifies people and license types. A metered usage report describes product quantities and financial values. Combining both in one spreadsheet without preserving the units can create false comparisons. Set separate owners and review cadences if the organization has both license and resource consumption to control.

### Optimize by testing a specific hypothesis

A good recommendation names a cause, an owner, a change, and a measure of success. For example, “Repository A stores obsolete workflow artifacts beyond the release retention period; ask its maintainers to review retention and compare storage usage next month.” This is safer than “reduce all artifact retention.” Preserve operational and compliance requirements. For runner changes, first test representative workflows and compare queue time, run time, failure rate, and usage. A cheaper-looking configuration can cost more engineering time if it makes feedback unreliable.

For licensing, reconcile accounts across deployments, identify inactive access through the organization’s normal access review, and confirm whether people still need access before removal. For usage, use reports to identify a specific SKU or repository, then inspect the associated workflow or feature configuration. The evidence supports a targeted change, not a blanket downgrade. Document the baseline and revisit after one comparable period.

## How it works in practice

Begin with the license usage view for the enterprise and the relevant period. Review license type and deployment context. If a person appears more than once, check whether Cloud and Server usage are synchronized and whether identity matching is correct. Do not remove accounts simply because names look similar. Match the user through the approved identity process, confirm employment or contract status, and ask the service owner about current access needs.

Then use a separate metered usage report for resource questions. Suppose the Actions usage view shows that a particular repository’s cache storage grew in the last month. Ask the maintainers to inspect cache keys, invalidation behavior, and whether caches are being recreated unnecessarily. If artifacts are responsible, check retention requirements before reducing retention. Record current usage and run a controlled adjustment on a representative workflow. Compare storage usage, build duration, and reliability over a comparable period.

A licensing scenario may show 100 currently consumed users and 108 unique users who consumed a license during the month. That difference does not prove that eight seats are stale or improperly charged. It may reflect normal joins and departures during the billing period. Verify the billing model and cycle. Usage-based license docs distinguish currently consumed licenses from billable licenses during the cycle, and mid-cycle changes can have specific treatment. Do not apply a blanket rule from a single snapshot.

| Decision area | Evidence to inspect | Safe next action |
|---|---|---|
| Duplicate license concern | User identity and synced deployment records | Reconcile identity, then rerun the report |
| Inactive access | Approved access review and manager confirmation | Remove only access no longer required |
| Actions growth | SKU, repo, workflow, and run cadence | Test a workflow-specific optimization |
| Storage growth | Cache or artifact source and retention need | Adjust one policy and compare outcomes |

For every proposed optimization, write down the service owner, risk, baseline, expected effect, and rollback path. A cost reduction that breaks release evidence or delays incident fixes is not a sound optimization. Keep access removal distinct from billing interpretation, and resource tuning distinct from license-seat cleanup. The report identifies where to investigate; accountable owners decide what can safely change.

| Decision | Evidence to examine | How to check the outcome |
|---|---|---|
| Reassign an unused seat | Current assignment, activity and confirmation from the owner | Check access for the replacement user. |
| Estimate the next bill | Billing model, unique users and cycle boundaries | Reconcile the following invoice with the usage report. |
| Reduce workflow consumption | Metered minutes, triggering events and failed runs | Compare cost and build reliability across similar workloads. |
| Remove old outputs | Storage usage and retention obligations | Test retrieval of the releases users still need. |

### Make the recommendation reversible

Resource controls should have an owner and a review date. A budget can alert administrators to a threshold, but a budget policy is not a substitute for understanding the workload. If an account enables a stop-usage behavior, determine which workflows or services could be blocked when the limit is reached. For production automation, pair any limit with an escalation contact and a tested exception process. The exact setting and its effect should be confirmed in the account’s current billing interface before a change window.

For licenses, include the identity team when matching duplicate-looking accounts across deployments. A mistaken merge or removal can disrupt a person’s access, while an unsynchronized record can distort the count. Keep the evidence limited to authorized administrators and record the reason for an access change. The strongest optimization is one that can be explained, tested, and reversed without disrupting a valid development or security process.

:::predict The enterprise license view shows 100 users currently consuming licenses and 108 unique users during the billing cycle. Separately, a metered report shows artifact storage growth in one repository after a release. The repository owner confirms the artifacts are retained for audit retrieval. What is the evidence-based recommendation?
Do not label the eight-user difference as waste: current consumption and unique users during a billing cycle are distinct measures, and the evidence does not identify stale access. Reconcile identity and cycle rules before making a license claim. For storage, the repository is a specific contributor, but the owner's audit requirement means a blanket retention reduction is not justified. Ask the owner to identify which artifacts must remain retrievable and assess whether any identified outputs are redundant under that requirement. Establish a baseline and test one approved, reversible adjustment only if the owner confirms the retention need is met. Review storage and retrieval outcomes afterward. Keep the license investigation and resource optimization separate because their measures and decision owners differ.
:::

:::warning Common pitfalls
- **Counting each organization membership as another person.** Enterprise license measurement uses unique users across deployments. Reconcile identity and synchronization.
- **Treating current consumption as the whole billing period.** A snapshot can differ from billable usage accumulated during the cycle. Check the billing model and dates.
- **Removing access to force a desired invoice.** Access revocation and billing adjustments follow separate rules. Confirm the cycle behavior before making a cost claim.
- **Mixing seats and metered resources.** Licenses and Actions usage have different units and reports. Analyze them independently.
- **Reducing retention without checking obligations.** Artifacts may be evidence needed for release or audit processes. Confirm policy before changing retention.
- **Applying a broad runner change.** A configuration that lowers measured usage may increase queue time or failures. Pilot it and retain a rollback path.
:::

:::exam-lens Exam focus
- Distinguish unique-user licensing from metered product usage.
- Explain why consumed and billable license counts may differ during a cycle.
- Choose a targeted license or resource optimization supported by evidence.
- Preserve access, reliability, and retention requirements while testing a change.
:::

## Summary

- Separate assigned seats from the number of users billed during a cycle.
- Confirm an account is no longer needed with its owner before changing access.
- Identify the particular workflow or storage policy driving a metered charge.
- Pilot a reversible change and keep the original settings available for rollback.
- Compare both cost and service quality in the next review period.
