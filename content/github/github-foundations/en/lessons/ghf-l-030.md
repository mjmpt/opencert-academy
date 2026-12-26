---
id: ghf-l-030
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-6.5
lang: en
title: Administer organization settings, teams, and roles
summary: Use organization defaults, teams, and scoped roles to grant enough access for work while limiting administrative
  reach.
origin: ai-draft
sources:
- url: https://docs.github.com/en/organizations/managing-peoples-access-to-your-organization-with-roles/roles-in-an-organization
  title: Roles in an organization
  checked: '2026-12-13'
  expect:
  - sets of permissions
  - Organization owners have complete administrative access
- url: https://docs.github.com/en/organizations/organizing-members-into-teams
  title: Organizing members into teams
  checked: '2026-12-13'
  expect:
  - cascading access permissions
  - team maintainer role
- url: https://docs.github.com/en/organizations/managing-user-access-to-your-organizations-repositories/managing-repository-roles/setting-base-permissions-for-an-organization
  title: Setting base permissions for an organization
  checked: '2026-12-13'
  expect:
  - apply to all members
  - do not apply to outside collaborators
- url: https://docs.github.com/en/organizations/managing-organization-settings/restricting-repository-creation-in-your-organization
  title: Restricting repository creation in your organization
  checked: '2026-12-13'
  expect:
  - Organization owners can always create
  - does not prevent changing the visibility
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
A manufacturing company has added several product teams to its GitHub organization. Engineers need write access to their own repositories, release coordinators need to manage issues and pull requests, and a small platform group administers organization settings. The current setup gives every organization member broad base access and allows unrestricted repository creation.
:::

## What you need to know

### Roles bundle permissions at different scopes

A permission is the ability to perform an action. A role is a set of permissions assigned to a person or team. GitHub has organization-level roles for managing organization resources, team-level roles for managing teams, and repository-level roles for work within a repository. The role scope matters: repository write access does not make someone an organization owner, and team maintenance does not automatically grant full organization administration.

Organization owners have complete administrative access to the organization and its repositories. GitHub recommends limiting this role while maintaining at least two owners for continuity. Members have a default non-administrative role and can have baseline capabilities such as creating repositories or projects, depending on the organization settings. Additional predefined or custom roles can grant narrower organization duties. Custom organization roles are available only on GitHub Enterprise Cloud.

Repository roles provide more granular work access. Read is suitable for people who need to view or discuss. Triage supports issue, discussion, and pull request management without write access to code. Write is for active contributors. Maintain supports project administration without sensitive or destructive actions. Admin includes full repository control, including sensitive settings and deletion. The least powerful role that still supports the task is usually easier to review and audit.

### Teams express group membership and access

Teams group organization members around the way work is organized. A team can receive access to repositories, and nested teams can reflect a hierarchy. Cascading access permissions let child teams inherit access associated with parent teams. This can reduce duplicated assignments, but the hierarchy should reflect actual access boundaries. A team tree designed only to mirror reporting structure may unintentionally make permissions harder to predict.

Team maintainers can manage team membership and settings without becoming organization owners. Owners and team maintainers can add members to a team. Owners can also invite non-members to join a team and the organization. Team visibility can be visible or secret. Team visibility controls whether the team itself is discoverable; it is not a replacement for repository access checks.

When a person changes jobs, remove obsolete team memberships and verify direct repository grants as well. A user may receive repository access through a team, a base permission, or a direct assignment. Removing one route does not necessarily remove the others. Access reviews should examine effective access rather than one membership list.

### Organization settings define defaults and guardrails

Organization owners configure member privileges, repository creation, base repository permissions, and other administrative settings. Base permissions apply to organization members across repositories, while outside collaborators are excluded from that base. A higher repository permission granted by an administrator overrides the base permission for that repository. Changes to base permissions affect both new and existing members, so changing a default can have a broad effect.

Repository creation settings control whether members and GitHub Apps may create repositories and what visibility they may choose. Organization owners can always create repositories. On GitHub Enterprise Cloud, administrators can restrict members to creating private repositories only. This setting governs creation options; it does not by itself prevent an existing repository from changing visibility. Separate controls govern visibility changes for existing repositories.

Defaults are efficient when they match the common case. A broad default can be dangerous when a company has repositories with very different sensitivity. Use a conservative baseline and explicit team or repository grants for exceptions. Then document who can approve an exception and how it is reviewed. Settings should reduce routine administrative work without hiding the effective access path.

## How it works in practice

The manufacturing company first maps recurring duties. Product engineers need write access to assigned product repositories. Release coordinators need triage or maintain capabilities depending on whether they must change repository settings. Platform administrators own organization policy. The company creates teams for these functions and grants the teams access to only the repositories they support.

An owner opens the organization’s **Settings** and reviews **Member privileges**. The owner selects a base permission that fits the organization’s least-privilege baseline, then separately sets which member roles may create repositories. If the organization requires all new repositories to begin private and the plan supports that option, the setting is configured there. The owner does not assume this prevents later visibility changes, so a separate visibility-change policy is reviewed.

```text
Organization: factory-platform
Base repository permission: read
Repository creation: limited to approved member roles

Teams:
  product-line-a: write on product-a and product-a-docs
  release-coordinators: triage on assigned product repositories
  platform-admins: organization owner role, two named continuity owners

Quarterly review:
  compare team membership, direct grants, and effective repository roles
```

The names and values are a planning example, not product defaults. In particular, owner access should be granted to a small, accountable group, with at least two owners so that the organization is not dependent on one account. Teams are assigned repository roles through the repository’s access settings. For nested teams, administrators review parent grants because those can flow to child teams.

When onboarding a release coordinator, the owner adds the person to the appropriate team and checks the resulting access in each required repository. If the person needs only issue and pull request handling, triage may be enough. If they must manage repository settings without destructive authority, maintain may fit. The owner avoids granting admin solely because a role name sounds operationally convenient.

The quarterly review compares three paths: organization base permissions, team grants, and direct repository grants. It also checks outside collaborators separately because they are not covered by the member base permission. A change to the base setting is treated as an organization-wide change and reviewed for its effect on existing members as well as future ones.

| Scope | Example role or setting | Use it for | Boundary to remember |
|---|---|---|---|
| Organization | Owner, member, or custom organization role | Organization-wide administration or a narrow organization duty | Owners have broad administrative control; custom roles require Enterprise Cloud. |
| Team | Team maintainer | Managing team membership and settings | It does not equal organization ownership. |
| Repository | Read, triage, write, maintain, admin | Assigning work access to a person or group | Higher repository grants can exceed the organization base. |
| Organization default | Base permissions and repository creation | Setting the baseline for members and new repositories | Base permission excludes outside collaborators; creation rules do not govern later visibility changes. |

:::predict Evidence: product engineers need to write code in assigned repositories, release coordinators manage issues and pull requests but do not change repository settings, and platform staff administer organization settings. Which access design keeps duties scoped?
Answer: grant engineers repository write through the relevant teams, give coordinators the least powerful repository role that supports their issue and pull request work, and reserve organization owner access for the platform administrators with continuity coverage.
:::

:::warning Common pitfalls
- **Giving owner to everyone who manages a project.** Assign a repository role or narrow organization role when the person does not need full administrative control.
- **Assuming team maintainer means organization owner.** Use it for team administration and grant organization duties separately.
- **Removing a user from one team and assuming access is gone.** Check direct grants, other teams, base permissions, and every affected repository.
- **Setting a broad base permission for convenience.** Remember it affects existing and new members across repositories.
- **Using repository creation restrictions as visibility-change controls.** Creation settings do not prevent an existing repository from changing visibility.
- **Forgetting outside collaborators during a base permission change.** Their access is managed through their repository assignments, not the member base.
:::

:::exam-lens Exam focus
- Distinguish organization, team, and repository role scopes.
- Select repository roles based on whether the task needs viewing, triage, code writing, maintenance, or full administration.
- Explain how teams group members and can carry cascading repository access.
- Identify which organization settings govern defaults, member privileges, and repository creation.
- Recognize the effects of base permissions on existing and new members and the exclusion of outside collaborators.
:::

## Summary

- Roles are permission bundles, and the level where a role applies is essential.
- Organization owners administer the organization; team maintainers administer team settings and membership.
- Teams can grant access to repositories, including through nested structures.
- Base permissions apply to organization members and can affect current as well as future members.
- Repository creation restrictions do not stop later visibility changes to existing repositories.
- Review effective access across defaults, teams, and direct grants.
