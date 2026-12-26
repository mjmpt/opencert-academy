---
id: ghf-l-028
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-6.3
lang: en
title: Govern managed identities and Copilot policy
summary: Choose Enterprise Managed Users when identity boundaries require it, and trace how enterprise and organization
  Copilot policies combine.
origin: ai-draft
sources:
- url: https://docs.github.com/en/enterprise-cloud@latest/admin/concepts/enterprise-fundamentals/choose-an-enterprise-type
  title: Choosing an enterprise type for GitHub Enterprise Cloud
  checked: '2026-12-13'
  expect:
  - Enterprise Managed Users
  - personal accounts
- url: https://docs.github.com/en/enterprise-cloud@latest/admin/managing-iam/understanding-iam-for-enterprises/abilities-and-restrictions-of-managed-user-accounts
  title: Abilities and restrictions of managed user accounts
  checked: '2026-12-13'
  expect:
  - identity provider
  - private and internal repositories
- url: https://docs.github.com/en/copilot/how-tos/administer-copilot/manage-for-organization/manage-policies
  title: Managing policies and features for GitHub Copilot in your organization
  checked: '2026-12-13'
  expect:
  - cannot override
  - organization owners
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
A regional bank is moving engineering teams into GitHub Enterprise Cloud. Its identity team requires company-controlled accounts, while two teams still contribute to public open-source projects. Separately, security wants Copilot features enabled for a pilot group without letting an organization setting weaken an enterprise decision.
:::

## What you need to know

### Enterprise Managed Users set an identity boundary

Enterprise Managed Users (EMU) lets an enterprise manage member accounts through an identity provider (IdP). The identity provider controls the user lifecycle and authentication. This design suits organizations that need centrally governed identities and want enterprise membership to define where those identities can contribute.

Managed accounts have significant constraints. They can contribute to private and internal repositories within their enterprise, and to their own private repositories. They have read-only access to the wider GitHub community. They cannot be invited into organizations or repositories outside the enterprise. They also cannot create public repositories, gists, or externally visible GitHub Pages sites. These constraints affect collaboration plans, not just sign-in.

The public contribution requirement is therefore a design checkpoint. A managed account cannot simply be granted access to an unrelated public repository. A developer who needs both company-managed work and external collaboration may need a separate personal account, with clear account switching and data-handling procedures. The enterprise type selection has migration implications too. An existing enterprise using personal accounts cannot be converted in place to EMU; adopting EMU requires a new enterprise account and migration planning.

EMU does not mean every enterprise setting is automatically safe. Enterprise owners still configure identity, organization membership, repository visibility, and access policy. Evaluate the intended collaboration model before selecting this account type. A restriction can prevent an accidental disclosure, but it can also block a legitimate workflow if teams rely on public repositories, external forks, or community participation.

### Copilot policy has an enterprise and organization layer

GitHub Copilot availability can be governed at the enterprise and organization levels. Organization owners can configure policies and features for their organization when the plan supports organization administration. However, an organization cannot override a specific policy selected by its enterprise owner. If the enterprise mandates a feature enabled, disabled, or enabled only for selected organizations, a lower-level organization control cannot contradict that choice.

This hierarchy matters when troubleshooting. If a Copilot option is unavailable in organization settings, first determine whether an enterprise policy is controlling it. Then check the organization’s plan, assigned licenses, and the organization-level policy. A setting visible at one level does not necessarily mean that level has authority to change the effective result.

Policy scope also differs by feature. GitHub’s organization policy pages distinguish feature availability and model availability. A feature policy controls whether eligible licensed users can use the feature. Model controls address which models are available. For Copilot in the cloud, repository access can further limit which repositories are included. A team may have a license while access to a particular capability or repository remains restricted by policy.

### Separate identity, license, and authorization questions

When a user reports that a workflow is blocked, classify the control before changing it. Authentication answers who the person is. EMU links that identity lifecycle to an IdP. Licensing determines whether the user is assigned an eligible Copilot product. Enterprise and organization policies determine which capabilities are enabled. Repository permission controls whether the user can read or write the target repository. These controls answer different questions and do not replace one another.

For example, granting write access to a repository does not grant a Copilot license. Assigning a license does not make an enterprise-disabled feature available. Enabling a Copilot feature does not expand the user’s repository permissions. Keeping these checks separate prevents an administrator from broadening access to solve a problem caused by a higher-level policy.

## How it works in practice

The bank documents two populations before rollout: employees who work only in enterprise repositories, and maintainers who contribute to public projects. The identity team confirms whether the second population can use separate personal accounts under an approved process. If public contribution must use the same managed identity, EMU does not meet that requirement. The architecture decision is recorded before accounts are provisioned.

For Copilot, the administrator starts at the enterprise policy and writes down the effective decision for the pilot feature. The organization owner then checks the organization policy page and confirms that it is consistent with the enterprise choice. The team verifies that intended pilot users have licenses and that repository access includes only the approved repositories.

```text
Enterprise policy: Copilot feature enabled for selected organizations
Organization policy: Copilot feature enabled
Organization license: assigned to pilot developers
Repository access: selected repositories only

Effective review:
1. Is this organization included by the enterprise policy?
2. Is the user assigned an eligible license?
3. Is the feature enabled at the organization level?
4. Is the repository included and accessible to the user?
```

The administrator navigates to the organization, opens **Settings**, and selects **Copilot** under **Code, planning, and automation**. **Policies** controls features and privacy-related policy options; **Models** controls model availability. For a cloud feature, the relevant policy page may also provide a repository access choice. The labels can change over time, so the operator follows the current GitHub Docs page and records the policy decision, not a screenshot alone.

Before enabling a larger group, the bank tests one pilot account against one approved repository and one excluded repository. It confirms the user can access the intended capability only in the permitted context. The test distinguishes licensing failure from policy and repository access. The change record identifies the owner who can reverse the setting and the enterprise policy that constrains it.

| Control | Question it answers | Example administrative check |
|---|---|---|
| Identity provider and EMU | Which enterprise-managed identity is signing in? | Confirm the account belongs to the enterprise and follows the IdP lifecycle. |
| Copilot license | Is the user assigned an eligible Copilot plan? | Check license assignment for the pilot user. |
| Enterprise policy | What organization-level choices are permitted? | Check whether the organization is included and which value is mandated. |
| Organization policy | Which features and models are enabled locally? | Review the organization’s Copilot Policies and Models pages. |
| Repository permission and scope | Can the user access this repository, and is it in feature scope? | Compare repository access with the pilot and excluded repository test. |

:::predict Evidence: a pilot user has an eligible Copilot license and can read the approved repository, but the enterprise policy excludes that organization from the feature; organization settings show it enabled. Which control explains the result, and can the organization override it?
Answer: the enterprise policy controls the effective feature availability, and the organization cannot override that specific enterprise decision. Confirm enterprise inclusion before changing the lower-level setting.
:::

:::warning Common pitfalls
- **Selecting EMU only because centralized sign-in is desired.** Map public contribution, external collaboration, gists, and Pages needs before choosing the enterprise type.
- **Assuming a managed account is an ordinary personal account.** Check its enterprise-only contribution limits and plan account switching where external work is required.
- **Changing an organization setting to countermand an enterprise policy.** Identify the enterprise owner’s decision first because a specific enterprise choice cannot be overridden below it.
- **Treating a Copilot license as complete authorization.** Check policy scope and repository access as separate controls.
- **Disabling a policy to troubleshoot one user.** First compare the user’s license, organization membership, repository permission, and effective enterprise policy.
:::

:::exam-lens Exam focus
- Recognize EMU as identity-provider-managed accounts with enterprise-scoped collaboration limits.
- Identify when public or external collaboration conflicts with managed account restrictions.
- Explain that a specific enterprise Copilot policy takes precedence over organization settings.
- Distinguish feature policy, model availability, license assignment, and repository access.
- Trace the effective policy before changing an organization-level setting.
:::

## Summary

- EMU connects enterprise member accounts to an identity provider and restricts where they can contribute.
- Public contributions and outside collaboration require careful design when EMU is used.
- Enterprise Copilot choices constrain what an organization can configure.
- Licenses, policies, and repository permissions are separate checks.
- Test both an allowed and excluded repository before expanding a Copilot rollout.
