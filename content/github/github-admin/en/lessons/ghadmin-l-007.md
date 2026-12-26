---
id: ghadmin-l-007
exam: github-admin
exam_version: GH-100 skills measured as of July 2026
objective_ids:
- gha-1.7
lang: en
title: Designing team boundaries for repository access
summary: Create teams that mirror stable work ownership while keeping inherited access and team visibility understandable.
origin: ai-draft
sources:
- url: https://docs.github.com/en/enterprise-cloud@latest/organizations/organizing-members-into-teams/about-teams
  title: About organization teams
  checked: '2026-12-13'
  expect:
  - cascading access permissions
- url: https://docs.github.com/en/enterprise-cloud@latest/organizations/organizing-members-into-teams/creating-a-team
  title: Creating an organization team
  checked: '2026-12-13'
  expect:
  - Organization owners can create teams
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
A regional health analytics company has twelve repositories and three engineering groups. A new platform team needs access to deployment code, while a privacy response team must remain unlisted to ordinary organization members. The administrator must create a structure that grants useful access without accidentally giving every child group the parent team’s broad permissions.
:::

## What you need to know

### Teams are access principals
An organization team is a group of organization members. Owners and team maintainers can grant teams repository access at roles such as read, write, or admin, and team mentions can reach the group. Outside collaborators cannot be team members. That distinction matters during onboarding: if a consultant is not an organization member, granting a team membership is not the supported route. The repository owner must decide whether to add the person as an organization member or grant individual outside collaborator access under policy.

Treat a team as both a collaboration object and a permission principal. A team called `platform` is more useful when its membership has a stable meaning and its repository grants match that meaning. A team built only to solve a temporary ticket tends to accumulate unrelated members and access. Before creating one, name the population, the repositories it needs, who maintains membership, and whether the name and membership can be visible across the organization.

### Independent and nested structures
Independent teams have no parent relationship. Nested teams can represent a durable hierarchy such as `Engineering > Data Platform > Warehouse`. A child team has one parent, and a parent can have multiple children. Child teams inherit parent repository permissions. Thus, granting the parent write access also gives that access to members of descendant teams. A child team can receive additional, more specific repository access, which makes the model useful for broad baseline permissions plus narrow specialist access.

Inheritance is a convenience only when the parent grant is safe for every descendant. For example, a parent called `Engineering` with write on all engineering repositories might be appropriate. A parent with admin access to a production secrets repository is rarely appropriate if many nested teams include rotating developers. Start high in the hierarchy with permissions safe for the entire branch, then add narrow grants nearer the leaves.

Visibility is separate from repository authorization. Visible teams can be viewed and mentioned by organization members. Secret teams are visible only to team members and organization owners. Secret teams cannot be nested and cannot have child teams. A secret team can hide its roster from ordinary members, but a mention can still expose the secret team name in mention text. Do not promise anonymity from team visibility settings.

### Membership ownership and synchronization
Organization owners can create teams and control whether members may also create them. A team can be synchronized with identity provider groups when the organization uses the corresponding synchronization arrangement. The team creation flow also supports connecting an identity provider group for Enterprise Managed Users. Choose one authoritative membership process and make it known to team maintainers. Manual additions mixed with provider synchronization can create confusing lifecycle expectations. When a role changes in the identity provider, verify which system is expected to add or remove the person.

Team maintainers can update team details and manage tasks allowed to them. Owners remain accountable for organization policy and broad access. Keep the team description operational: state the service owned, its contact route, and the repositories whose access the group normally needs. Avoid putting incident secrets or client names into a description that is visible more broadly than the team itself.

### Permissions, mentions, and code ownership
A team can receive repository access and can be requested for pull request review when it has read access to that repository. A team can also be named in a `CODEOWNERS` file for particular paths. These behaviors are related but not identical. Repository role access controls what members can do; code ownership routes review responsibility; a mention sends a notification. A team’s presence in `CODEOWNERS` does not itself grant repository access.

| Need | Suitable design | Check before rollout |
|---|---|---|
| Group-wide baseline access | Parent team with least required role | Every descendant member is eligible |
| Specialist access to one repository | Child team with a narrower grant | Parent inheritance is still safe |
| Hidden incident roster | Independent secret team | Secret name may appear in mention text |
| Temporary external reviewer | Individual collaborator path | Organization policy and license impact |

## How it works in practice

A ticket requests that the platform group maintain shared deployment workflows while privacy responders retain a private roster. The administrator first maps current teams and grants, then identifies a stable platform membership group and the exact repositories it owns. The proposed structure is:

```text
Engineering (visible, read on shared engineering docs)
├── Platform (visible, write on deployment tooling)
└── Analytics (visible, write on data pipeline)
Privacy Response (secret, read on incident playbooks)
```

This is a design sketch, not a command that creates teams. In GitHub, an organization owner opens the organization, selects Teams, chooses New team, supplies the name and description, optionally chooses a parent, selects visibility and team mention notification behavior, then creates the team. If identity provider group synchronization is configured, connect the appropriate group during creation or according to the organization’s established workflow. After creation, use the repository access management flow to grant only the needed role.

For this case, `Platform` gets write on the deployment repository and read on the shared standards repository. It does not get admin merely because it owns a service. A repository administrator retains responsibility for destructive settings. `Privacy Response` is independent because it must be secret. The administrator verifies that its membership is limited to the incident roster and that its repository grant does not flow from a visible parent.

Before nesting existing teams, inventory each team’s direct membership and repository access. Create a table of current grants, proposed parent, and effective inherited access. Review every descendant member against each parent grant. If a parent permission is too broad, remove or redesign the grant before creating the hierarchy. Do not assume a team member displayed beneath a parent is a direct member of that parent; nested membership and direct membership are distinct.

After rollout, verify with a representative member of each team and inspect the repository’s access list. Ask whether the person can read, contribute, or administer as intended. Test a mention or review request in a low-risk repository if notification routing is part of the change. Record the owner, membership source, repository grant, and review date in the access register. Revisit the design when a group’s service boundary changes.

A repository owner sees that a departing contractor still appears in a team that grants write access to six repositories. The team is also used for issue routing and has nested project responsibilities, so deleting it would break useful coordination. The competing explanation is that the team itself is the problem, or that removing one person from the source group is sufficient. Trace membership and grants separately: confirm the person’s organization membership, the team’s member list, the repositories and roles attached to the team, and whether membership is synchronized from an identity provider. Preserve the team for its valid operational purpose while correcting the individual’s membership through the authoritative management path. Then inspect effective access in each repository, including any direct grant that could remain after team removal. Have the team owner confirm that the contractor has no remaining project duty. Validate that the contractor is absent from the team and that the team’s required members retain their existing repository access. Do not broadly downgrade the team to read as a shortcut; that would disrupt current contributors without addressing other direct grants. Record the owner, source of membership, repositories in scope, and completion evidence. The resolution is a narrow identity lifecycle correction plus a review for alternate access paths.

```oca-lab
{
  "id": "github-admin-l-007-case",
  "type": "branch",
  "title": "Team membership and repository grants",
  "prompt": "Use the evidence visible in each node to select the best administrative action.",
  "start": "review",
  "nodes": {
    "review": {
      "prompt": "A contractor is confirmed in a write team granting access to six repositories. The team is valid, but the contractor assignment ended. What is the narrowest first action?",
      "choices": [
        {
          "label": "Downgrade the team to read in all six repositories.",
          "verdict": "avoid",
          "outcome": "Active contributors lose needed access",
          "explain": "A broad downgrade disrupts everyone and does not remove the individual assignment."
        },
        {
          "label": "Remove the contractor through the authoritative team membership process, then check for direct grants in the six repositories.",
          "next": "verify",
          "verdict": "best",
          "outcome": "The individual assignment is addressed while valid team access remains",
          "explain": "This preserves the team and checks for alternate direct access paths."
        }
      ]
    },
    "verify": {
      "prompt": "The contractor is absent from the team but remains listed as a direct collaborator in one repository. What closes the review?",
      "choices": [
        {
          "label": "Remove the direct collaborator grant through the approved process and verify the current access view.",
          "verdict": "best",
          "outcome": "Both team and direct access paths are reviewed",
          "explain": "The current view must confirm removal of the independent grant."
        },
        {
          "label": "Close the ticket because team removal proves there is no remaining access.",
          "verdict": "avoid",
          "outcome": "A direct grant remains active",
          "explain": "The direct collaborator entry is an independent access path."
        }
      ]
    }
  },
  "trademark": "Illustrative GitHub administration exercise. GitHub is a trademark of GitHub, Inc. OpenCert Academy is not affiliated with or endorsed by GitHub."
}
```

:::predict A contractor leaves the team. Which access checks are still needed before the sponsor closes the ticket?
Remove the contractor through the authoritative team process and inspect direct repository grants before closing the review.
:::

:::warning Common pitfalls
- **Giving a parent broad write access without checking descendants.** Calculate the effective membership first and grant only what is safe for all descendants.
- **Trying to nest a secret team.** Secret teams cannot have parents or children. Keep a sensitive roster independent.
- **Treating a team mention as proof of repository access.** Check the team’s actual repository role and the requested review requirements.
- **Adding outside collaborators to a team.** They cannot be organization team members. Use the approved individual access workflow.
- **Assuming a child’s members are direct parent members.** Distinguish inherited access from direct membership in audit records.
:::

:::exam-lens Exam focus
- Select independent or nested teams based on hierarchy and permission inheritance.
- Predict which descendant members receive a parent team’s repository grant.
- Distinguish team visibility from repository authorization.
- Choose an appropriate route for organization members and outside collaborators.
:::

## Summary

- Teams group organization members for access and collaboration.
- Child teams inherit parent repository permissions, so parent grants must be safe for every descendant.
- Secret teams cannot participate in nesting, and their names can appear in mention text.
- Repository access, review routing, and code ownership solve different needs.
- Audit membership and effective grants before and after restructuring.
