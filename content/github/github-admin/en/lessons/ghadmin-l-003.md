---
id: ghadmin-l-003
exam: github-admin
exam_version: GH-100 skills measured as of July 2026
objective_ids:
- gha-1.3
lang: en
title: Separating SCIM provisioning from team synchronization
summary: Trace a missing repository permission from account provisioning through group synchronization and team
  access.
origin: ai-draft
sources:
- url: https://docs.github.com/en/enterprise-cloud@latest/admin/concepts/identity-and-access-management/enterprise-managed-users
  title: About Enterprise Managed Users (GitHub Docs)
  checked: 2026-12-13
  expect:
  - Partner IdPs provide authentication using SAML or OIDC, and provide provisioning with System for Cross-domain
    Identity Management (SCIM)
  - You control usernames, profile data, organization membership, and repository access from your IdP
- url: https://docs.github.com/en/enterprise-cloud@latest/admin/managing-iam/provisioning-user-accounts-with-scim/managing-team-memberships-with-identity-provider-groups
  title: Managing team memberships with identity provider groups (GitHub Docs)
  checked: 2026-12-13
  expect:
  - Connect IdP groups with teams on GitHub to manage team and organization membership through your identity provider
  - Once GitHub stores the group data at the enterprise level, it runs a daily reconciliation job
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
A software company uses an identity provider to manage employee access to GitHub Enterprise Cloud. When a new developer joins, the IdP creates the managed account, but the developer cannot see the platform team’s private repositories. An administrator proposes enabling SCIM and assumes this will automatically map all directory groups to GitHub teams. The access team needs to distinguish user provisioning from group-to-team synchronization and establish the right troubleshooting path.
:::

## What you need to know

### SCIM manages identity lifecycle data

System for Cross-domain Identity Management (SCIM) is a protocol for exchanging identity information between systems. In GitHub Enterprise Managed Users, a supported IdP can provision user accounts, update attributes, and suspend or otherwise manage account lifecycle. Authentication is a separate capability, commonly provided through SAML or OpenID Connect (OIDC). Using SCIM does not itself authenticate a user during sign-in, and a successful SAML or OIDC sign-in does not prove that the correct account or team membership was provisioned.

Think of the sequence as distinct control points. First, the IdP has a person and assigns that person to the GitHub integration. Next, provisioning creates or updates the managed GitHub identity. Authentication establishes that the person controls the IdP identity. Authorization determines which enterprise, organization, team, and repository resources the account can use. A gap at any stage can produce a different symptom, so administrators should not troubleshoot every “cannot access repository” incident as a SCIM failure.

For Enterprise Managed Users, GitHub says a single partner IdP should be used for both authentication and provisioning when possible. This simplifies configuration and support. Mixed or untested identity systems have narrower support expectations. Validate the supported integration path before production and avoid designing an undocumented split between one IdP for login and another for lifecycle provisioning.

### Team synchronization maps groups to teams

Team synchronization is a group-membership feature. An administrator connects a GitHub team to a group supplied by the IdP. GitHub uses the group data received through SCIM to maintain the mapped team's membership. That relationship can also affect organization membership: when a group change or new connection causes someone to join a team in an organization where they were not already a member, GitHub can add that user to the organization.

This is different from provisioning the user account itself. The existence of a managed account does not guarantee that the account is in the correct IdP group, that a group has been synchronized, or that a GitHub team is connected to that group. Conversely, changing team membership through the GitHub UI may be inappropriate for a team whose membership is managed by an IdP group. The source of truth for that membership is the IdP group.

GitHub processes group SCIM API calls and stores group data at the enterprise level. It runs a daily reconciliation and also reconciles when a group API call updates membership or an administrator links or unlinks a team. Administrators can inspect related group provisioning events in the enterprise audit log. A disconnected group can cause users who joined the organization only through that team membership to be removed from the organization. Users who have another independent membership path are treated differently.

Mapped teams have structural constraints. Teams connected to IdP groups cannot be nested as parent or child teams. The IdP-managed team also cannot assign a team maintainer role to one of its members. If the existing GitHub team structure depends on nesting or a maintainer assignment, redesign it before connecting the group rather than expecting synchronization to preserve incompatible features.

| Capability | SCIM user provisioning | IdP group team synchronization |
|---|---|---|
| Primary object | Managed user account and lifecycle attributes | Membership of a GitHub team mapped to an IdP group |
| Typical symptom | Account missing, stale, or suspended | User exists but lacks expected organization or team membership |
| Source of membership change | IdP assignment to the GitHub application | Membership of the mapped IdP group |
| GitHub evidence | Provisioning status and user lifecycle records | Group SCIM audit events and team mapping state |
| Key limitation | Does not perform interactive authentication | Mapped team cannot be nested or use a team maintainer role |

## How it works in practice

For the new developer, first confirm that the identity is assigned to the enterprise's GitHub application in the IdP. Check provisioning results and the managed account record. Next confirm that the user can authenticate using the configured SAML or OIDC flow. If the account exists and login succeeds, inspect the IdP group intended to grant platform-team access. Confirm that the group is sent to GitHub through SCIM and that the GitHub team is connected to the expected group.

A disciplined diagnostic sequence is:

```text
1. Is the person assigned to the GitHub enterprise application?
2. Did SCIM create or update the managed account successfully?
3. Can the user authenticate through the configured IdP flow?
4. Is the user a member of the intended IdP group?
5. Is that group connected to the expected GitHub team?
6. Does the team grant access to the repository or organization?
```

Each question points to a different owner. The identity team owns application assignment, group membership, and provisioning. The GitHub enterprise administrator owns group-to-team connections and GitHub organization policy. The repository owner owns repository-level permissions and rules. Keeping the handoff clear reduces risky workarounds such as granting a broad direct repository role to bypass a broken group mapping.

When configuring the mapping, navigate to the enterprise's identity provider group view, inspect the group, and connect it to the intended team. Check that the team is not nested and that its membership model does not depend on a team maintainer role. After linking, validate with a test account from the group and review audit events. A reconciliation may occur as part of the change, so do not assume that a manual refresh button or immediate UI update is always the only signal of success.

When offboarding, determine how the person became an organization member. If an administrator added them manually, the organization membership may require manual removal. If group membership supplied access, remove them from all mapped IdP groups associated with that organization. Suspending the managed account and removing organizational membership are related but distinct actions. Confirm that repository access has ended and preserve the audit trail according to the organization's process.

A departed employee remains in a GitHub team after the IdP account was disabled. The directory team says provisioning is enabled, while the repository owner believes team synchronization should remove the membership. These are two lifecycle paths with different responsibilities. First inspect whether the organization uses Enterprise Managed Users and whether its supported IdP SCIM integration is configured for provisioning. Then inspect whether the team in question is synchronized from the IdP or maintained directly in GitHub. A successful SAML sign-in proves authentication, not that deprovisioning or group membership synchronization completed. Record the IdP user state, provisioning event status, GitHub account state, team sync indicator, and current repository access. If the person remains an active GitHub organization member, follow the configured lifecycle workflow and verify the resulting membership after the change. If the team is not synchronized, correct the source group or the team’s management model instead of expecting SCIM to repair a manually maintained list. Preserve a before-and-after access record for the owner. The resolution is complete only when the identity lifecycle action and the effective repository membership agree. This case also shows why authentication, account provisioning, and team synchronization need separate health checks.

```oca-lab
{
  "id": "github-admin-l-003-case",
  "type": "branch",
  "title": "Provisioning and team synchronization",
  "prompt": "Use the evidence visible in each node to select the best administrative action.",
  "start": "review",
  "nodes": {
    "review": {
      "prompt": "The IdP account is disabled, but GitHub still lists the user. The affected team is marked synchronized. What should be verified first?",
      "choices": [
        {
          "label": "Delete the entire team because synchronized teams cannot retain useful membership.",
          "verdict": "avoid",
          "outcome": "Unrelated team access is disrupted",
          "explain": "Deleting the team does not diagnose the user lifecycle event."
        },
        {
          "label": "Inspect the provisioning event and account lifecycle status, then verify team membership after the lifecycle action.",
          "next": "verify",
          "verdict": "best",
          "outcome": "Downstream lifecycle evidence is checked",
          "explain": "A disabled source account alone does not establish that downstream changes completed."
        }
      ]
    },
    "verify": {
      "prompt": "Provisioning reports success, but the user remains in a second manually managed team with repository access. What resolves the remaining exposure?",
      "choices": [
        {
          "label": "Remove the user through the approved access workflow and inspect direct grants plus manual team membership.",
          "verdict": "best",
          "outcome": "Remaining access paths are reviewed",
          "explain": "The second team is manual, so verify and remove that membership and any direct grants."
        },
        {
          "label": "Repeat the IdP disable and assume every GitHub access path will update.",
          "verdict": "avoid",
          "outcome": "Manual membership remains unchecked",
          "explain": "Provisioning success does not establish that a separate manual team changed."
        }
      ]
    }
  },
  "trademark": "Illustrative GitHub administration exercise. GitHub is a trademark of GitHub, Inc. OpenCert Academy is not affiliated with or endorsed by GitHub."
}
```

:::predict Provisioning succeeded, but a manual team still grants repository access. What will close this gap?
A successful provisioning event cannot remove membership from a separate manually managed team; remove and verify that remaining access path.
:::

:::warning Common pitfalls
- **Treating SCIM as a sign-in protocol.** SCIM provisions identity data; SAML or OIDC handles authentication.
- **Assuming a provisioned account belongs to every team.** Group membership and team mapping must also be correct.
- **Editing IdP-managed team membership in GitHub.** Make the change in the IdP group that is the source of truth.
- **Ignoring reconciliation behavior.** Review audit events and allow the documented reconciliation process to update membership.
- **Connecting a nested team without redesign.** IdP-mapped teams cannot be parent or child teams.
- **Removing a user from one group only.** Check all mapped groups and any separate manual membership path.
:::

:::exam-lens Exam focus
- Distinguish user lifecycle provisioning from SAML or OIDC authentication.
- Explain how SCIM-delivered groups synchronize GitHub team and organization membership.
- Identify where to investigate an account, sign-in, team, or repository access problem.
- Recognize membership removal behavior and structural limitations of mapped teams.
:::

## Summary

- SCIM exchanges identity and group data; it is separate from interactive authentication.
- Provisioning a user account does not automatically establish every team or repository grant.
- IdP group synchronization manages mapped GitHub team membership and can affect organization membership.
- Audit events and reconciliation help administrators verify group updates.
- Check mapped-team constraints and the user's original membership path during changes and offboarding.
