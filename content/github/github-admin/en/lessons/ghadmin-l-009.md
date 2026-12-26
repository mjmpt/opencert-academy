---
id: ghadmin-l-009
exam: github-admin
exam_version: GH-100 skills measured as of July 2026
objective_ids:
- gha-1.9
lang: en
title: Applying organization policy and repository rulesets safely
summary: Set a consistent governance baseline while preserving narrow exceptions and a reviewable rollout path.
origin: ai-draft
sources:
- url: https://docs.github.com/en/enterprise-cloud@latest/repositories/configuring-branches-and-merges-in-your-repository/managing-rulesets/creating-rulesets-for-a-repository
  title: Creating rulesets for a repository
  checked: '2026-12-13'
  expect:
  - You can add rulesets to a repository to control how people can interact
- url: https://docs.github.com/en/enterprise-cloud@latest/organizations/managing-user-access-to-your-organizations-repositories/managing-repository-roles/repository-roles-for-an-organization
  title: Repository roles for an organization
  checked: '2026-12-13'
  expect:
  - From least access to most access
- url: https://docs.github.com/en/enterprise-cloud@latest/organizations/managing-organization-settings/setting-permissions-for-adding-outside-collaborators
  title: Setting permissions for adding outside collaborators
  checked: '2026-12-13'
  expect:
  - you can configure who can add outside collaborators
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
A financial technology organization discovers that several repositories allow unreviewed changes to release branches and that repository administrators can invite outside collaborators without a central approval. The security lead asks for a consistent baseline, but the platform team wants to measure impact before blocking existing workflows. The administrator needs to distinguish organization policy, repository roles, collaborator controls, and ruleset enforcement.
:::

## What you need to know

### Policy scope and local configuration
Organization and enterprise settings establish boundaries for repositories and members. Some settings are controlled centrally, and an enterprise owner may enforce a policy that an organization owner cannot override. Repository settings then operate within those boundaries. During troubleshooting, identify which layer owns the setting before changing a local value. A disabled or unavailable control may reflect an inherited policy rather than a user interface defect.

A policy should describe the required outcome and the permitted exception path. For example, require review on protected release branches, name the approved bypass actors, and define how exceptions expire. Avoid using a single broad administrator group as an undocumented bypass. Least privilege applies to governance too: role assignment should reflect the administrative tasks a person performs.

Organization repository roles provide different capabilities. Read is suitable for viewing and discussion. Triage enables issue and pull request management without write. Moderate permits additional moderation and editing without write. Write supports active contributors. Maintain supports repository management without sensitive or destructive actions. Admin includes full control and is the role that can manage repository settings, access, and rulesets. Organization owners have admin access to every repository in the organization. A maintain role should not be confused with admin simply because both sound managerial.

### Rulesets and enforcement stages
Rulesets control how people can interact with selected branches and tags. They can address who may push, commit metadata formats, tag operations, and repository renaming. Push rulesets can block pushes based on file extensions, path lengths, file and folder paths, and file sizes in supported contexts. Rulesets can also allow eligible actors to bypass specified rules. The bypass list is a governance decision, not a routine workaround. Keep it small and review it like privileged access.

A ruleset has enforcement status. Active enforces the rules. Evaluate does not enforce but records which actions would violate them in Rule Insights. Disabled is neither enforced nor evaluated. Evaluate is useful for finding existing workflows that conflict with a proposed rule. It does not fix those workflows, and it does not provide protection while in that state. Move to Active only after reviewing the observed impact and coordinating required changes.

Rulesets can target branches or tags and use patterns to select refs. Pattern behavior matters. For example, the `*` wildcard does not match directory separators in a branch pattern using the documented `fnmatch` behavior. A pattern such as `release/*` can match one path component after the slash but not necessarily a deeper ref like `release/2026/q4`. Validate the targeting behavior against representative ref names before activation.

### Roles, collaborators, and policy are separate controls
Repository role answers what an assigned actor can do in a repository. A team may have a role, and an individual may have one. Outside collaborators are people who are not organization members but have access to one or more organization repositories. By default, repository admins can invite outside collaborators. An Enterprise Cloud organization can restrict invitations to organization owners, unless an enterprise-level policy controls the setting. Adding an outside collaborator to a private or internal repository uses a paid license. This is both a security and governance consideration.

Rulesets do not replace role review. A user with write access may still violate a weak branch policy; a strict ruleset does not remove their ability to read repository content. A collaborator invitation policy does not automatically remove current collaborators. An organization-wide base permission does not express branch-specific review requirements. Use the control that matches the risk and verify the resulting effective behavior.

| Control | Governs | Example decision |
|---|---|---|
| Repository role | Actor capabilities in a repository | Give a release coordinator maintain instead of admin |
| Ruleset | Changes to selected branches or tags | Require review before updates to release refs |
| Collaborator setting | Who may invite outside collaborators | Restrict invitations to organization owners |
| Enterprise policy | Organization-level setting boundaries | Enforce a rule across owned organizations |

## How it works in practice

For the release branch change, inventory repositories and identify which use the same release naming convention. Create a pilot ruleset for one low-risk repository. Target the release branch pattern, select only the required protections, and set enforcement to Evaluate. The official interface path begins in repository Settings, then Rulesets, then New ruleset. An administrator or a custom role with the `edit repository rules` permission can create and edit repository rulesets.

During the evaluation period, monitor Rule Insights. Collect examples of legitimate actions that would violate the rule, such as a release automation account updating a tag or a maintainer using a documented emergency procedure. Confirm the actor and business purpose. Update the workflow or narrow the target pattern if the conflict reflects a genuine design issue. Do not add a bypass actor just to avoid fixing an obsolete automation path.

A rollout worksheet should capture exact target patterns, status, required review behavior, bypass actors, owner, and planned activation time. For a branch ruleset, test expected matches and non-matches:

```text
release/2026-q4     expected target: yes
release/2026/q4     check pattern depth before activation
main                expected target: no
```

The examples are inputs for validation, not a claim that every pattern string has identical semantics. Confirm the chosen `fnmatch` expression in the documented ruleset interface and test representative names. Once the insights show that expected work is compatible, obtain change approval and switch the pilot to Active in a scheduled window. Keep a rollback owner and a clear procedure for restoring the previous enforcement status if a critical workflow is blocked.

For collaborator governance, review the organization’s current setting and enterprise policy. If the organization is on Enterprise Cloud and no enterprise-level policy prevents the change, an owner can restrict invitation ability to organization owners in the organization’s Member privileges settings. Announce the process for requesting external access before removing the broad invitation path. Review existing outside collaborators separately, confirm their sponsor and need, then remove expired assignments through the appropriate access workflow.

Finally, review repository roles. Create a roster of admins, maintainers, write contributors, and teams. Ask whether each assignment matches current duties. Downgrade excess permissions only after confirming ownership and automation dependencies. Keep a small number of accountable administrators, and separate emergency access from everyday contribution. Record policy scope, exceptions, and the next review date so the control remains understandable after staff turnover.

A release team reports that a branch update was blocked after a ruleset entered Active. Rule Insights from the earlier Evaluate period shows expected violations from a release automation actor, but the bypass list is empty. A separate repository has no matching event because its branch name may fall outside the target pattern. The immediate request is to add the automation actor as a broad bypass. First compare the exact ref name with the configured pattern, then identify the rule and action recorded in Rule Insights. Determine whether the automation update is an approved workflow and whether the same behavior can be repaired to comply. Verify the target pattern against both expected matching and nonmatching refs. If the rule unexpectedly covers a nested ref, correct targeting during an approved change; if the workflow is legitimate and cannot comply, consider only a narrowly scoped, reviewed exception. Do not infer safety from the absence of an event in the second repository. The evidence-backed resolution is to address the specific mismatch, retest representative refs, and only then return to enforcement. Keep repository roles and outside collaborator policy in the review because neither is replaced by a ruleset. Document the observed event, the chosen correction, and the post-change behavior.

:::predict A branch update fails after a ruleset becomes active. What should you inspect before making an exception?
Use the exact Rule Insights event and ref pattern to repair targeting or workflow, then retest before considering a narrow bypass.
:::

:::warning Common pitfalls
- **Activating a ruleset before measuring impact.** Use Evaluate and review Rule Insights before enforcement.
- **Confusing Disabled with Evaluate.** Disabled yields no enforcement or evaluation data; Evaluate records would-be violations.
- **Assuming a ruleset replaces role review.** It governs selected refs, while roles govern broader repository capabilities.
- **Granting broad bypass to avoid repairing workflows.** Identify the specific blocked action and use a narrow, reviewed exception.
- **Assuming organization owners control every local setting.** Check whether an enterprise policy is enforced above the organization.
- **Forgetting existing collaborators when changing invitation policy.** The setting controls future invitations; audit current access separately.
:::

:::exam-lens Exam focus
- Choose the correct scope for a governance requirement: enterprise, organization, repository, role, or ruleset.
- Compare Active, Evaluate, and Disabled enforcement states.
- Predict how a ruleset target pattern applies to branches or tags.
- Select repository roles based on needed capabilities and risk.
- Explain the limits of outside collaborator invitation controls.
:::

## Summary

- Enterprise and organization policies constrain what repositories can configure locally.
- Repository roles govern actor capabilities; rulesets govern interactions with selected refs.
- Evaluate provides impact evidence without enforcement, while Disabled provides neither.
- Keep bypass access narrow and test target patterns before activation.
- Review existing collaborator access separately from invitation policy.
