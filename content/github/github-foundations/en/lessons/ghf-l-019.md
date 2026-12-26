---
id: ghf-l-019
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-4.3
lang: en
title: Choose Copilot plans by governance boundary
summary: Match Copilot plan controls to whether an individual, organization, or enterprise needs centralized policy and seat management.
origin: ai-draft
sources:
- url: https://docs.github.com/en/copilot/get-started/plans
  title: Plans for GitHub Copilot (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Made for organizations and enterprises, this plan offers centralized management and Copilot policy control
  - This plan includes all the features of Copilot Business
- url: https://docs.github.com/en/copilot/how-tos/copilot-in-your-ide/set-up-copilot
  title: Set up Copilot (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - access to GitHub Copilot through a free or paid plan, or through an organization or enterprise
  - configure it for your environment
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
A software company has 38 developers using personal Copilot subscriptions. Security staff cannot centrally control access or apply organization policies, and procurement wants licenses assigned through the company. The administrator must distinguish a personal plan from the organization and enterprise offerings before recommending a rollout.
:::

## What you need to know

### Individual access and organizational control

Copilot plan selection begins with who owns the subscription and who needs to administer it. Individual plans are designed around a person's own access. Pro provides an individual with broader access to models and a monthly AI credit allowance. Pro+ includes Pro features and a larger allowance. These plans suit a developer making an individual choice, subject to organization policies that may apply to their account.

Copilot Business is the organizational option for centralized management. Administrators can assign seats to organization members and manage policy and usage controls. That makes it relevant when procurement, security, and engineering need one governance boundary. The key distinction is administrative control, not a claim that every feature differs. Business provides many of the same kinds of coding assistance found in individual plans, while adding organization level control.

Copilot Enterprise is designed for enterprises using GitHub Enterprise Cloud. It includes the Business capabilities and adds enterprise capabilities. An enterprise owner makes the plan decision for organizations within the enterprise. Therefore, a team administrator should not treat an enterprise rollout as an isolated team purchase when the enterprise already governs Copilot access.

### Policies are part of the decision

Central management does not mean every feature is automatically available. Feature and model availability can be subject to administrator policies and spending controls. Administrators should confirm which capabilities are enabled, what usage rules apply, and who can grant seats. Individual users may see a feature that organization policy limits, or they may lack a feature available under a different plan.

A reliable comparison separates plan scope from feature names. Ask who pays, who assigns access, who sets policy, and whether the organization belongs to an enterprise. Then compare feature and model eligibility against current documentation. Avoid using plan names as shorthand for a particular model because availability changes and policies can further constrain it.

### Usage and cost controls

Organization and enterprise plans have seat based billing and AI credit arrangements described in the current plan documentation. Those figures can change, so administrators should consult the live billing page before budgeting. Operationally, define seat assignment rules and monitor usage controls before broad rollout. A pilot can reveal whether the policy model fits how teams work without granting access to every employee at once.

The license boundary also affects support. When a user leaves a team, an administrator can reclaim an organization managed seat according to the organization's process. An individual's personal subscription is managed by that individual. Establishing a clear owner reduces uncertainty during offboarding and audit review.

## How it works in practice

The company first confirms that its repositories and organization are hosted in GitHub Enterprise Cloud, then evaluates Business against Enterprise requirements. An administrator reviews the organization's Copilot settings, chooses the intended policy defaults, and grants seats to a pilot group. Developers receive access through the organization rather than purchasing individual subscriptions. The team checks approved models, usage controls, and support procedures before increasing the assigned seats.

A procurement comparison should record the actual decision criteria rather than a vague label:

## Comparison

| Need | Individual plan | Copilot Business | Copilot Enterprise |
| --- | --- | --- | --- |
| Person chooses own subscription | Fits the personal ownership model | Organization assigns access | Enterprise governs plan choice |
| Central organization policy | Not the primary plan boundary | Central management and policy controls | Includes Business capabilities |
| Enterprise-specific capabilities | Not the selection basis | Organization capabilities | Additional enterprise capabilities |
| Review before rollout | Check personal eligibility and policies | Confirm organization settings and seats | Confirm enterprise ownership and eligibility |

For this scenario, the administrator documents Business as the starting candidate because the stated need is organization-wide seat and policy control. The enterprise owner still checks whether enterprise-level requirements or an existing contract mean Enterprise is the appropriate scope. No one should infer the answer from headcount alone.

### Translate requirements into a plan review

A useful review starts by writing the required controls as observable checks. For example, “security must control access” should become a question about who grants and revokes seats, where policy is set, and whether an administrator can restrict features. “Enterprise reporting” should be validated against the current enterprise documentation rather than assumed from a plan label. This keeps the discussion tied to operational needs.

The plan comparison page is a living reference. It can change its feature matrix, model availability, allowances, and commercial terms. The stable reasoning pattern is to identify the account boundary first and then verify the feature that matters today. If a team requires a particular model, the administrator checks both plan eligibility and policy settings. If a workflow requires Copilot code review, they verify whether the plan and editor combination supports it.

Administrators should also distinguish seat assignment from access to a repository. A Copilot license does not grant GitHub repository permissions. Repository access continues to follow the organization or enterprise's normal roles and policies. Similarly, choosing a plan does not remove a team's responsibility to review generated changes, protect secrets, or follow secure development practices.

For a pilot, record the test group, intended policy, approval owner, and review date. Ask participants to confirm that the expected features appear in their supported editor. Collect evidence from settings and actual use, then adjust policies before wider assignment. When a user has access through multiple routes, clarify which organization owns the seat and which policies apply. This avoids attributing an account behavior to the wrong plan.

Pricing details are not a durable selection shortcut. They can vary by billing arrangement and change over time. The exam objective is the distinction between individual, Business, and Enterprise scopes, plus the role of policy. The production administrator must use current purchasing pages for exact amounts and eligibility.

### Worked diagnostic: map the governance need to the account boundary

The company has 38 developers and wants procurement to assign and reclaim access centrally. Headcount alone does not distinguish Business from Enterprise. First confirm whether the organization is already governed by GitHub Enterprise Cloud and whether enterprise-level capabilities or an existing contract are required. If the concrete need is organization-managed seats and policy controls, Business is a relevant starting candidate. Enterprise belongs in the comparison when the enterprise owner must govern organizations or the team needs a documented enterprise capability.

Before a pilot, write down the observable checks: who assigns and reclaims seats, where feature policy is set, which capabilities the pilot members can use, and how usage controls are monitored. Confirm the plan and policy combination against current documentation before promising model access or budgeting. Repository permissions remain a separate control; a Copilot seat does not grant access to repositories.

:::predict Evidence: procurement wants organization-assigned seats and centrally managed feature policy for 38 developers. The company already uses GitHub Enterprise Cloud, but the team has not established a need for additional enterprise capabilities. Is Enterprise automatically required by the headcount?
No. Headcount does not establish the plan boundary. Compare Business for the stated organization-level seat and policy controls, then ask the enterprise owner to verify whether enterprise-specific requirements or an existing contract make Enterprise the right scope. Confirm current feature eligibility and policy settings before rollout.
:::

:::warning Common pitfalls
- Treating Pro as an organization license because many employees use it. Separate individual ownership from centrally assigned seats.
- Assuming Business and Enterprise are interchangeable. Enterprise is intended for GitHub Enterprise Cloud customers and includes additional enterprise capabilities.
- Assuming every model or feature is enabled by default. Review administrator policies and spending controls.
- Budgeting from old screenshots or remembered prices. Consult the current plans and billing documentation.
- Granting access to all members before policy review. Pilot with a defined group and verify the actual experience.
:::

:::exam-lens Exam focus
- Identify whether the need is personal access, organization control, or enterprise capabilities.
- Recognize centralized management and policy control as a Business plan purpose.
- Recognize that Enterprise includes Business capabilities and adds enterprise features.
- Account for administrator policies and spending controls when evaluating feature availability.
:::

## Summary

- Individual plans are primarily owned and selected by a person.
- Business supports organization managed seats, policy and usage controls.
- Enterprise adds enterprise capabilities for eligible GitHub Enterprise Cloud customers.
- Enterprise owners make plan decisions for organizations within the enterprise.
- Verify current eligibility, policy and billing details before rollout.
