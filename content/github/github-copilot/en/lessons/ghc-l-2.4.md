---
id: ghc-l-2.4
exam: github-copilot
exam_version: "skills measured as of August 7, 2026"
objective_ids: [ghc-2.4]
lang: en
title: "Organization-wide policy management and feature availability"
summary: Configure enterprise and organization Copilot policies, enable Copilot code review including license-free reviews, and manage surface availability across IDEs and GitHub.com.
origin: ai-draft
sources:
  - url: https://docs.github.com/en/copilot/how-tos/administer-copilot/manage-for-organization/manage-policies
    title: "Managing policies and features for GitHub Copilot in your organization (GitHub Docs)"
    checked: 2026-12-18
    expect: ["cannot override that setting at the organization level", "opt in to preview features", "copilot policies"]
  - url: https://docs.github.com/en/copilot/how-tos/administer-copilot/manage-for-organization/enable-copilot-code-review
    title: "Enabling GitHub Copilot code review in your organization (GitHub Docs)"
    checked: 2026-12-18
    expect: ["allow reviews without a copilot license", "ai credit paid usage", "copilot code review"]
  - url: https://docs.github.com/en/copilot/reference/supported-surfaces-for-policies
    title: "Supported surfaces for GitHub Copilot policies (GitHub Docs)"
    checked: 2026-12-18
    expect: ["supported surfaces", "copilot in github mobile", "mcp servers in copilot"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An enterprise administrator manages three GitHub organizations under one GitHub Enterprise Cloud account: `core-payments`, `internal-tools`, and `sandbox-labs`. Compliance requires blocking suggestions matching public code everywhere, keeping MCP servers disabled in `core-payments` while allowing `sandbox-labs` to test them, enabling Copilot code review even for contractors without an individual Copilot seat, and preventing preview features from appearing in production teams' IDEs. You need to configure enterprise and organization policies accurately.
:::

## What you need to know

### Enterprise vs organization policy hierarchy and conflict resolution

Under **Copilot Business** and **Copilot Enterprise**, governance begins at the enterprise level (**Enterprise > AI controls**) and flows down to organizations (**Organization Settings > Copilot > Policies**). Understanding policy precedence is essential for GH-300:

- **Enterprise three-state controls**: For most policies, an enterprise owner chooses **Enabled** (forced on for all orgs), **Disabled** (forced off for all orgs), or **Let organizations decide** (delegates the toggle to each organization owner). When an enterprise forces `Enabled` or `Disabled`, organization owners see the locked setting and cannot override it.
- **Enterprise-assigned seats**: Users granted Copilot directly at the enterprise level rather than through an organization are not governed by "Let organizations decide"; instead, the enterprise setting **Policies for enterprise-assigned users** defines their default state.
- **Multi-organization and multi-enterprise conflicts**: If a developer holds Copilot seats from multiple organizations inside the *same* enterprise and those organizations set conflicting policies, the **least restrictive** policy generally wins (with documented exceptions). Conversely, if a user receives seats from *different* enterprises, the **most restrictive** policy across enterprises almost always applies. When a personal subscriber is added to a Business or Enterprise plan, their individual plan is cancelled so personal preferences cannot bypass corporate policy.

### Enabling Copilot code review policies

Organizations can turn on **Copilot code review** under **Organization Settings > Copilot > Policies** (unless locked by the enterprise) and optionally allow reviews even for pull request authors who do not hold a Copilot license:

1. Ensure the organization (or enterprise) has a Copilot plan and billing method on file; assigning paid Copilot seats is not strictly required just to enable organization-paid code reviews.
2. Under **Billing**, set **AI credit paid usage** to **Enabled** (or **Enabled for selected products** and opt in to Copilot AI Credits paid usage).
3. Set **Copilot code review** to **Enabled**.
4. Set **Choose how members with a Copilot license are billed** to **Organization** (so reviews do not stall when a developer's personal Pro credits run out).
5. Enable **Allow reviews without a Copilot license** so pull requests from unlicensed organization contributors still receive AI reviews billed to the organization's AI credits.

### Managing feature availability across IDEs and GitHub.com

Separate policies govern distinct Copilot surfaces and capabilities:

- **IDE and editor capabilities**: Policies control **Editor preview features**, **Suggestions matching public code**, **MCP servers in Copilot** (disabled by default), **Configure models / custom models**, **Copilot Memory**, and **Copilot CLI** vs **The GitHub Copilot app** (which are separate policies).
- **GitHub.com and Mobile**: **Copilot in GitHub.com** governs web chat and repository assistance, and exposes two additional Business/Enterprise toggles when enabled: **Opt in to user feedback collection** and **Opt in to preview features**. **Copilot in the cloud** governs cloud agent sessions (cloud sandboxes and GitHub Actions) and has a child policy, **Copilot in GitHub Mobile**, which requires both the parent cloud policy and the mobile child policy to be enabled for mobile access to work.
- **Surface coverage differences**: Not every policy applies identically on every surface. For example, Copilot in the cloud spans cloud sandboxes (default for interactive sessions) and GitHub Actions (used when assigning issues or mentioning `@Copilot` in a PR), and MCP verified connectors work in cloud sandboxes but not in GitHub Actions sessions.

| Governance requirement | Policy level and setting | Effect on developers |
| --- | --- | --- |
| Block public code matches company-wide | Enterprise: `Suggestions matching public code` = `Disabled` (Blocked) | Locked across all orgs; org owners cannot allow matches |
| Allow MCP testing in one org only | Enterprise: `MCP servers in Copilot` = `Let organizations decide`; `sandbox-labs` = `Enabled` | Only `sandbox-labs` members can connect MCP servers |
| Enable Copilot on GitHub Mobile | Enterprise/Org: `Copilot in the cloud` = `Enabled` AND `Copilot in GitHub Mobile` = `Enabled` | Both parent and child policies must allow access |
| Prevent unvetted IDE/web beta features | Org: `Editor preview features` = `Disabled`; `Opt in to preview features` = unchecked | Users only see generally available features |
| Review PRs from unlicensed authors | Org: `Copilot code review` = `Enabled`, billed to `Organization`, `Allow reviews without a Copilot license` = on | Organization AI Credits pay for every PR review |

## How it works in practice

Implement the enterprise scenario step by step from Enterprise AI controls down to organization policies.

First, at the **Enterprise** level (**Enterprise > AI controls > Copilot > Policies**):

1. Set **Suggestions matching public code** to **Disabled** (block matching public code) so no organization can relax IP safeguards.
2. Set **MCP servers in Copilot** to **Let organizations decide** so `core-payments` stays off while `sandbox-labs` can opt in.
3. Set **Editor preview features** to **Disabled** (or **Let organizations decide** if only `sandbox-labs` should pilot previews).

Second, configure `core-payments` (**Organization Settings > Copilot > Policies**):

1. Confirm **MCP servers in Copilot** is **Disabled**.
2. Confirm **Copilot in GitHub.com** is **Enabled**, with **Opt in to preview features** unchecked.
3. Under **Billing**, enable **AI credit paid usage**, enable **Copilot code review**, set billing for licensed members to **Organization**, and turn on **Allow reviews without a Copilot license**.
4. Under **Copilot > Models**, allow only approved production models and disable unapproved experimental models.

Third, verify policy inheritance on a test account in `core-payments` by opening VS Code and checking that preview features and MCP tools remain unavailable while pull requests opened by an unlicensed teammate still trigger Copilot code review.

:::predict `core-payments` is configured with enterprise-enforced public-code matching set to Disabled; `sandbox-labs` needs MCP testing, and production teams must not see editor previews. Which settings belong at enterprise level, and which remain organization choices?

**Answer:** Keep public-code matching Disabled at enterprise level so organizations cannot relax it. Set MCP to Let organizations decide, then leave it Disabled in `core-payments` and enable it only for `sandbox-labs`. Keep editor previews disabled for production organizations.
:::

:::warning Common pitfalls
- **Setting `Copilot in GitHub Mobile` to Enabled while `Copilot in the cloud` is Disabled**: Because Mobile is a child policy of `Copilot in the cloud`, users still lose mobile access unless both policies are enabled.
- **Expecting org owners to override an enterprise `Enabled` or `Disabled` choice**: Only `Let organizations decide` permits organization-level customization.
- **Assuming `Copilot CLI` policy also controls `The GitHub Copilot app`**: GitHub manages those two surfaces with separate policies.
- **Leaving Copilot code review billing on individual licenses**: If members use personal credits or lack a Copilot license, reviews stop when credits deplete or skip unlicensed PR authors unless the organization pays and enables reviews without a license.
- **Assuming two orgs in the same enterprise pick the strictest setting**: Within the same enterprise, conflicting org policies usually resolve to the *least* restrictive setting, whereas cross-enterprise conflicts resolve to the *most* restrictive setting.
:::

:::exam-lens Exam focus
- Know the three enterprise policy options (**Enabled**, **Disabled**, **Let organizations decide**) and conflict resolution rules (least restrictive across orgs in the same enterprise vs most restrictive across separate enterprises).
- Sequence the steps to enable **Copilot code review** for all PRs, including enabling AI credit paid usage, billing to the organization, and turning on **Allow reviews without a Copilot license**.
- Recognize surface-specific policies (`Copilot in GitHub.com`, `Opt in to preview features`, `Opt in to user feedback collection`, `Copilot in the cloud` and its `Copilot in GitHub Mobile` child policy, `MCP servers in Copilot`, separate CLI vs app policies).
- Check the supported surfaces matrix when deciding where a policy applies (IDEs, cloud sandbox, GitHub Actions, CLI, Copilot app, code review).
:::

## Summary

- Enterprise policies sit above organization policies and can lock features globally or delegate via `Let organizations decide`.
- Organizations enable Copilot code review, including license-free PR reviews, by turning on AI credit paid usage and organization billing.
- Separate policies govern IDEs, CLI, the Copilot app, GitHub.com, cloud sandboxes/Actions, GitHub Mobile, MCP servers, models, and previews.
- Policy conflicts resolve to the least restrictive setting across organizations in one enterprise, and the most restrictive setting across distinct enterprises.
