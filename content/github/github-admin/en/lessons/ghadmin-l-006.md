---
id: ghadmin-l-006
exam: github-admin
exam_version: GH-100 skills measured as of July 2026
objective_ids:
- gha-1.6
lang: en
title: Assign organization and repository roles by scope
summary: Match an administrator's task to the narrowest GitHub role and verify effective access at the right level.
origin: ai-draft
sources:
- url: https://docs.github.com/en/enterprise-cloud@latest/organizations/managing-peoples-access-to-your-organization-with-roles/roles-in-an-organization
  title: Roles in an organization (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - A role is a set of permissions you can assign to individuals or teams
  - complete administrative access to your organization
  - security manager role
- url: https://docs.github.com/en/enterprise-cloud@latest/organizations/managing-user-access-to-your-organizations-repositories/managing-repository-roles/repository-roles-for-an-organization
  title: Repository roles for an organization (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - From least access to most access
  - 'Triage: Recommended for contributors'
  - 'Maintain: Recommended for project managers'
- url: https://docs.github.com/en/enterprise-cloud@latest/repositories/managing-your-repositorys-settings-and-features/managing-repository-settings/managing-teams-and-people-with-access-to-your-repository
  title: Managing teams and people with access to your repository (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - see an overview of every team or person with access
  - Direct access and Organization access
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
A medical-device company is reorganizing its GitHub teams before an audit. A release coordinator needs to manage issues and pull requests in one repository, a security team needs visibility across organizational alerts, and a finance analyst needs billing access without organization administration. The administrator must assign roles at the correct scope and confirm that inherited or direct access does not quietly exceed the request.
:::

## What you need to know

### A role bundles permissions at a scope

A permission is the ability to perform a specific action. A role groups permissions that can be assigned to an individual or team. GitHub has roles at enterprise, organization, team, and repository levels. These scopes answer different administrative needs. A repository role grants actions on a project. An organization role can govern settings, teams, and repositories across an organization. An enterprise role concerns enterprise settings and policies. Team maintainer permissions administer a team itself.

Do not treat role names as interchangeable across scopes. An organization member who has a repository's Admin role can manage that repository, but that is not the same assignment as organization owner. Organization owners have complete administrative access to the organization and admin access to its repositories. Enterprise owners can govern enterprise settings but do not automatically have access to organization settings or content until they join an organization. Always name the account and resource when discussing access.

### Choose the organization role for organization-wide duties

The default non-administrative organization role is member. Members have baseline capabilities, which can include creating repositories and projects depending on the organization configuration. Owners have broad organization administration and should be limited to a small, resilient group. The role documentation recommends no fewer than two owners to preserve continuity. Billing managers are appropriate when someone needs billing settings but does not normally need organizational control.

Other predefined roles delegate a narrow category. Security managers can view security alerts and manage security feature settings across an organization, along with read permission to all its repositories. This broad read access is material when classifying sensitive source code. GitHub App managers can manage designated app registration settings, but that role does not itself permit installing or uninstalling apps. A moderator manages public interactions, not repository source or organization-wide administration. For duties that need a subset of organization settings, a custom organization role can delegate a constrained permission such as viewing the organization audit log.

### Choose repository roles for project work

Repository roles provide an ordered range for members, outside collaborators, and teams. Read supports viewing and discussion. Triage adds proactive issue, discussion, and pull request management without write access. Moderate provides additional moderation actions without repository write access. Write is for contributors who push to a project. Maintain supports project management without certain sensitive or destructive actions. Admin includes full project access, including sensitive settings and deletion.

The requested task determines the least privileged suitable role, not the person's job title. A coordinator who must label, assign, close, and request reviews may need Triage. A contributor who must push code requires Write. A project manager who changes routine project configuration but should not manage security or delete the repository may fit Maintain. Repository Admin is reserved for people who need the sensitive actions it includes. Check the current permissions table when a task depends on an exact action, because a role label alone is not a complete permission inventory.

Organization owners can set base repository permissions for all organization members. A base permission can provide access before a team-specific grant is considered. Teams can then organize access across multiple repositories. Direct grants and team-derived grants may overlap. GitHub can flag conflicting access as “Mixed roles,” so an administrator must inspect the sources rather than assuming that the lower-looking assignment controls.

### Compare role scope

| Scope and role | Typical purpose | Important boundary |
|---|---|---|
| Organization owner | Manage organization settings, teams, members, and repositories | Broad administrative access; preserve owner continuity and restrict assignments |
| Billing manager | Manage organization billing settings | Billing duties without normal access to billing resources for every member |
| Security manager | View and manage organization security alerts and feature settings | Includes read access across organization repositories |
| Repository Triage | Manage issues, discussions, and pull requests without pushing code | Does not provide repository write access |
| Repository Maintain | Handle project management and repository maintenance | Excludes some sensitive or destructive actions available to Admin |
| Repository Admin | Manage all project settings and access, including sensitive actions | Highest repository role; includes deletion and security management actions |

## How it works in practice

For the release coordinator, translate the request into actions: assign labels, close and assign issues, request reviews, and monitor pull requests. If the person does not need to push commits, Triage is the initial candidate. If the coordinator needs to push changes or merge pull requests, compare Write and the relevant permission table. Avoid granting Maintain merely because the title contains “coordinator.”

For the security team, decide whether organization-wide alert visibility and security settings are needed. The security manager role is designed for this delegated function, but its all-repository read permission may be broader than the audit's confidentiality boundary. Confirm that the team is authorized to read every repository before assigning it. If the task is only to view audit logs, a custom organization role can provide a narrower permission rather than a general owner role.

For the finance analyst, assign billing manager at the organization level if billing configuration is the only requested duty. Do not make the analyst an owner to solve a billing access issue. At enterprise scope, use the corresponding enterprise billing role rather than assuming an organization role reaches enterprise billing. Verify the target account in the administration interface before making the change.

For repository access review, an administrator opens the repository, selects Settings, then Collaborators & teams under Access. The Manage access view shows teams and people. Use Direct access and Organization access to understand whether a person is added explicitly or receives access through organization membership or a team. Review any Mixed roles warning and trace each assignment to its source. Change the role dropdown only after confirming the intended effect and record the request and owner.

```text
Access review sequence
1. Name the resource: enterprise, organization, team, or repository.
2. Translate the request into concrete actions.
3. Select the least role that covers those actions.
4. Inspect base permission, team grants, and direct assignments.
5. Apply the role and verify the resulting access view.
6. Record the approver, reason, scope, and review date.
```

Offboarding follows the same scope logic. Remove direct repository access and review team membership or organization membership. Removing a person from a team may remove one path while a direct repository grant remains. Conversely, removing organization membership does not automatically erase every credential that can access a repository. The repository documentation warns that a deploy key's private key can continue to read or write according to its settings even after its holder leaves the organization. Include keys and app installations in a complete access review when relevant.

An operations coordinator needs to label and assign issues in three repositories, but does not need to push code or change repository settings. A team member proposes organization owner access because the coordinator supports multiple projects. That explanation confuses breadth of work with required privilege. Map each requested task to the narrowest role and scope that supports it. Triage can support issue and pull request management without write access, while repository settings and access management require stronger authority. Check whether the duties are performed in every repository or can be granted through a team. Review any existing direct and team grants so the effective access is understood before changing membership. Ask the repository owners to confirm the requested tasks and whether moderation capabilities are needed. Apply the smallest suitable assignment, then validate by viewing the access roster and having the coordinator perform an approved non-destructive task. Do not test permissions by attempting a destructive change. If a task is unavailable, identify the exact missing capability and adjust only that assignment. Record the reason, approver, scope, and review date. The result should let the coordinator complete issue triage while keeping code changes and administrative settings with their owners.

:::predict The coordinator must label and assign issues in three repositories without pushing code. Does that require organization ownership?
Start with Triage on the three repositories. Check existing team and direct grants, then verify that the coordinator can assign a test issue without gaining permission to push code.
:::

:::warning Common pitfalls
- **Granting organization owner for a repository task.** Use a repository role unless the person truly needs organization administration.
- **Confusing Triage with Write.** Triage manages project conversations but does not allow pushing code.
- **Assigning security manager without considering source visibility.** The role includes read access to all organization repositories.
- **Assuming billing roles are interchangeable at organization and enterprise scope.** Assign the role at the account that owns the billing settings.
- **Assuming offboarding removes credentials such as deploy keys.** Review keys and integrations separately from user roles.
:::

:::exam-lens Exam focus
- Distinguish enterprise, organization, team, and repository role scopes.
- Match billing, security, moderation, project management, and code contribution duties to roles.
- Compare Triage, Write, Maintain, and Admin by the actions they allow.
- Analyze base permissions, team membership, direct grants, and mixed roles.
- Recognize that removing a user does not necessarily remove every credential-based access path.
:::

## Summary

- A role is a set of permissions, and the scope determines which resources those permissions affect.
- Organization owner, billing manager, and security manager serve different administrative duties.
- Repository Triage is for project conversation management without code push access.
- Maintain allows project administration without some sensitive actions reserved for Admin.
- Check direct, team, base, and inherited access before concluding who can reach a repository.
- Review deploy keys and integrations as separate access paths during offboarding.
