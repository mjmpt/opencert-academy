---
id: ghf-l-027
exam: github-foundations
objective_ids:
- ghf-6.2
lang: en
title: Assign the right repository and organization role
summary: Match GitHub access to the task by distinguishing repository roles from organization roles.
origin: ai-draft
sources:
- url: https://docs.github.com/en/organizations/managing-user-access-to-your-organizations-repositories/managing-repository-roles/repository-roles-for-an-organization
  title: Repository roles for an organization (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - From least access to most access, the roles for an organization repository are
  - Organization owners can set base permissions that apply to all members
- url: https://docs.github.com/en/organizations/managing-peoples-access-to-your-organization-with-roles/roles-in-an-organization
  title: Roles in an organization (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Organization-level roles are sets of permissions that can be assigned to individuals or teams
  - Organization owners have complete administrative access to your organization.
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Skills measured as of January 2026
---

:::brief Scenario
A healthcare software organization is preparing a public documentation repository and a private deployment repository. A documentation contractor must triage incoming issues, a release team needs to push reviewed changes, and one security lead needs to manage security settings across repositories. The owner asks for access that supports each task without making every contributor an owner.
:::

## What you need to know

### Permissions are actions and roles are bundles

A permission grants an ability, such as changing a repository setting or pushing commits. A role groups permissions so an organization can assign a practical set of abilities to a person or team. Access exists at different scopes. A repository role governs a repository; an organization role governs organization-level resources and settings. A person can need one kind of access without needing the other.

For organization repositories, GitHub provides Read, Triage, Moderate, Write, Maintain, and Admin roles, ordered from least to most access. Read suits people who need to view or discuss work. Triage supports managing issues, discussions, and pull requests without write access. Moderate adds moderation capabilities. Write suits people who actively push. Maintain allows repository management without sensitive or destructive actions. Admin includes full repository control, including sensitive settings and deletion.

Choose a role from the task. Someone who must classify and assign issues but should not push code usually needs Triage. A contributor who must push changes needs Write. A project manager who maintains a repository but should not control destructive settings may fit Maintain. Reserve Admin for people who must manage access or security settings and accept the related risk.

### Organization roles have broader scope

Organization-level roles can manage organization resources, teams, settings, or specific capabilities. The member role is the usual non-administrative baseline. Owners have complete administrative access to the organization and admin access to every repository it owns. GitHub recommends limiting owners, while retaining at least two people for continuity. A security manager role can delegate security policy and alert work without making its assignee an owner.

Do not confuse an organization-level role with a repository role that happens to apply across many repositories. Predefined roles include all-repository access options, such as all-repository read or write, and specialized roles such as security manager. Their scope and abilities differ. Check the current permissions table before assigning a role, particularly for settings that may be restricted by plan or organization configuration.

### Base permissions and direct grants interact

Organization owners can set base permissions for organization members across repositories. They can also manage individual and team access to a specific repository. Teams provide a manageable way to grant the same repository role to a group. A base permission establishes the default floor for members; it does not mean every external collaborator has identical access. Review effective access for the repository and the person or team involved.

Access reviews should include teams, individual assignments, outside collaborators, and organization-wide roles. Removing someone from one team may not remove access if another team or direct assignment still grants it. The repository roles documentation also warns that a deploy key’s private key can continue to provide repository access even after a user is removed from the organization. Credential revocation is therefore a separate part of offboarding. Record the review date and approver so the next audit can compare changes against an accountable decision. Keep the approved role matrix with the access review record for the next reviewer.

| Need | Likely access choice | Why broader access is unnecessary |
|---|---|---|
| View or discuss a repository | Read | No push or repository administration needed |
| Triage issues and pull requests | Triage | Can coordinate without pushing code |
| Push reviewed changes | Write | Supports active contribution without settings administration |
| Manage routine repository work | Maintain | Avoids sensitive destructive controls |
| Manage all organization settings | Owner | Broad authority requires strict limitation |
| Manage security policy and alerts | Security manager, where available | Delegates security work without full ownership |

## How it works in practice

For the documentation contractor, grant access only to the public documentation repository and choose Triage if they need to label, assign, and organize issues. If they only need to read and comment, Read is enough. Do not add them as an organization owner simply because they are a contractor working with the organization.

For the release team, create or use a team whose membership is maintained through the organization’s access process. Grant that team Write on the private deployment repository. Confirm that its members can push but do not need to manage repository settings. If a team member’s task changes, adjust team membership or the team’s repository role instead of accumulating direct grants.

For the security lead, determine whether the required work is organization-wide policy and alert management or only one repository’s settings. Where the security manager role provides the required organization-wide security capabilities, assign that role rather than Owner. If the work requires a repository-specific action that security manager does not provide, grant the narrow repository role for that repository and document why. Verify the current role permissions before making the assignment.

To audit the deployment repository, open its settings and review access. Compare direct people, teams, outside collaborators, and inherited organization permissions with the approved access list. Check the organization’s base permission and identify any all-repository roles. Then inspect automation credentials such as deploy keys separately. When removing a departing release engineer, remove team and direct access, then rotate or remove any keys and tokens they could use.

Finally, confirm that a second owner remains available for continuity, and avoid using owner access for routine issue triage or code review. A least-privilege model is not a one-time configuration. Review access after team changes, repository transfers, and changes to responsibilities.

### Worked diagnostic: separate repository work from organization security

Map each responsibility to its narrowest scope. A documentation contractor who triages issues but should not push changes fits Triage on the public documentation repository. The release team needs Write on the private deployment repository to push reviewed changes, not routine Admin access. A security lead who manages organization-wide policy and alerts may fit the security manager role where available; verify current capabilities and grant a repository-specific role only for tasks that role does not cover.

Review effective access, not only one direct assignment. Check teams, outside collaborators, inherited base permissions, direct grants, and automation credentials such as deploy keys. Removing a person from one team does not revoke access granted elsewhere, and key revocation is a separate offboarding step. Keep at least two organization owners for continuity, while reserving owner access for organization administration.

:::predict Evidence: a documentation contractor must label and assign issues but must not push code; the release team must push reviewed changes to a private deployment repository. Which repository roles fit these tasks, and should the contractor receive organization Owner?
Use Triage for the contractor on the documentation repository and Write for the release team on the private deployment repository. Do not grant the contractor organization Owner; that role includes broad organization and repository administration beyond issue triage.
:::

:::warning Common pitfalls
- **Making every contributor an owner.** Use repository roles for repository tasks and reserve ownership for organization administration.
- **Using Write for issue triage.** Triage grants collaboration management without push access.
- **Assuming repository roles control organization settings.** Select an organization role for organization-level work.
- **Forgetting inherited and team access.** Review all grants when auditing a person’s effective permissions.
- **Removing a user but retaining credentials.** Revoke deploy keys and other credentials as part of offboarding.
:::

:::exam-lens Exam focus
- Distinguish repository-level roles from organization-level roles.
- Select Read, Triage, Write, Maintain, or Admin based on required actions.
- Recognize that owners have broad organization and repository access.
- Consider base permissions, team access, and direct assignments during an access review.
:::

## Summary

- Permissions describe actions; roles bundle permissions at a defined scope.
- Repository roles range from Read through Admin and support different work needs.
- Organization owners have broad administrative access and should be limited.
- Team grants and base permissions affect effective repository access.
- Offboarding includes removing credential-based access as well as role assignments.
