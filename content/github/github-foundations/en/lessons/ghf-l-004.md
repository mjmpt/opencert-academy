---
id: ghf-l-004
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-1.4
lang: en
title: Choose the GitHub account boundary that fits the team
summary: Compare user, organization, and enterprise accounts to place identity, shared ownership, and administration at the right level.
origin: ai-draft
sources:
- url: https://docs.github.com/en/get-started/learning-about-github/types-of-github-accounts
  title: Types of GitHub accounts
  checked: '2026-12-13'
  expect:
  - Every person who uses GitHub signs in to a user account
  - an enterprise account allows central management of multiple organizations
- url: https://docs.github.com/en/get-started/learning-about-github/githubs-plans
  title: GitHub's plans
  checked: '2026-12-13'
  expect:
  - GitHub Enterprise includes two deployment options
  - GitHub Free for organizations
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
A regional engineering company has eight product groups, each with its own repositories, owners, and release process. The security director needs central policy and billing across those groups, while developers need their individual contributions attributed correctly. The platform administrator must identify which account types provide each boundary before moving repositories.
:::

## What you need to know


### The person is represented by a user account

Every person signs in to a user account. Actions such as opening an issue or reviewing a pull request are attributed to that person’s account. A user account can own repositories and other resources directly, and a person can also participate in multiple organizations. This distinction matters during audits: an organization is not a shared login, and its members do not sign in as the organization.

### An organization groups people and shared work

An organization owns repositories, packages, and projects for a team. Members receive roles that grant different access. Teams can represent groups such as platform engineering or documentation, and can simplify access management. Organization owners administer organization settings and access. A repository can therefore belong to a durable team boundary even when its contributors change.

### An enterprise account coordinates organizations

An enterprise account is an administrative layer for multiple organizations. It provides a central place for enterprise administrators to manage policies and billing across those organizations. It does not replace the organizations as the owners of their repositories. This model suits a company with separate business units that need autonomy within centrally managed guardrails.

### Cloud and Server are deployment choices

GitHub Enterprise Cloud is hosted by GitHub. GitHub Enterprise Server is self-hosted by the customer. Enterprise features include broader security, compliance, authentication, and deployment controls. The exact feature set and configuration depend on the plan and deployment. Evaluate the management requirement first, then confirm current plan details rather than assuming that every account type includes every feature.

### Personal and managed user accounts differ

A personal account is created by the person. An Enterprise Managed User account is provisioned for the person by an enterprise and is governed by enterprise controls. GitHub documents restrictions for managed user accounts, including that they cannot create public content or contribute outside the enterprise. A company choosing managed users should account for those boundaries before inviting external collaboration.

## How it works in practice

The company should map identity, ownership, and control separately. A developer signs in as a personal or managed user account. Repositories for a division live in that division’s organization. The enterprise account coordinates cross-organization policy and billing. The following table records the intended mapping before migration:

| Requirement | Account boundary | Validation question |
|---|---|---|
| Attribute reviews to a person | User account | Does each staff member use their own sign-in? |
| Keep team repositories together | Organization | Which owners maintain access and settings? |
| Set policy across divisions | Enterprise account | Which policies are centrally governed? |
| Run GitHub on customer infrastructure | Enterprise Server | Who patches, operates, and backs up the deployment? |

Inventory current repository ownership and organization owners before any transfer. Identify external collaborators and integrations that depend on current organization names or identifiers. Trial the target configuration with a noncritical organization, verify sign-in and access, then document the migration sequence. For managed users, test representative tasks such as contributing to an outside public repository, since those accounts have documented restrictions. Review plan details for the required capabilities because plan features change over time. Do not select an account type solely because a product name contains “Enterprise”; match the control plane to the requirement.

A useful access review starts with a map of who owns each resource and who can administer it. Record the organization that owns each repository, its owners, and any teams that grant access. Then identify which controls should be consistent across divisions and which remain local. The enterprise account is relevant for the first category, while organization roles and repository permissions handle delegated work. This separation prevents a common design error: centralization does not mean every enterprise administrator should perform routine review work in every repository. Keep day-to-day contribution tied to named human accounts, so audit trails identify the responsible person. When a contractor leaves, remove or change that person’s membership and credentials instead of changing a shared password. For a managed user deployment, also define how account lifecycle is handled by the enterprise identity process. These are operational implications of the account model, not reasons to use an organization as a person.

 For example, an organization owner can resolve a membership problem without asking a developer to share credentials. Enterprise administrators can set cross-organization direction while preserving delegated repository work.



## Comparison

An engineering company has grown through acquisitions. Each division already has an organization with repository owners and local maintainers. During an access review, the security team finds that billing and several policies are administered separately. A proposal suggests converting each organization into a shared user identity. That would make attribution and individual account use confusing, and it would not create the intended central management layer. The better design preserves personal user accounts for people, keeps organizations as owners of divisional resources, and uses an enterprise account to coordinate the organizations. Before adopting managed users, the company should check whether restrictions on public contributions fit its open-source teams.

| Account type | Main purpose | Typical owner or administrator | Example use |
|---|---|---|---|
| User | Person’s identity and attributed activity | Individual, or enterprise for managed users | Developer reviews a pull request |
| Organization | Shared resource and collaboration boundary | Organization owners | Product team owns repositories |
| Enterprise account | Central management across organizations | Enterprise administrators | Company applies cross-organization policy |
| Enterprise Server | Self-hosted Enterprise deployment | Customer administrators | Company operates GitHub infrastructure |
| Enterprise Cloud | GitHub-hosted Enterprise deployment | GitHub and customer administrators | Organization uses hosted enterprise controls |

:::predict Three teams need one shared project owner even when the current maintainer leaves. Each contributor needs an individual identity. Which account should own the repositories?
Use an organization for shared ownership and give contributors access through their own accounts. Keep individual identities separate so a departure changes membership without transferring project ownership.
:::

```oca-lab
{
  "id": "ghf-004-review",
  "type": "branch",
  "title": "Plan ownership for a second team",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A new project will outlast its first maintainer. Two teams will manage it together. Where should they create it?",
      "choices": [
        {
          "label": "Create the repository under their shared organization.",
          "verdict": "best",
          "outcome": "Ownership stays with the group.",
          "explain": "The teams can manage access without relying on a single employee’s repository.",
          "next": "second"
        },
        {
          "label": "Use the first maintainer’s personal repository and share the password.",
          "verdict": "avoid",
          "outcome": "The project depends on a shared personal credential.",
          "explain": "That arrangement obscures individual actions and complicates departures."
        }
      ]
    },
    "second": {
      "prompt": "A contractor finishes an assignment. The other contributors must keep working. What should the owner review?",
      "choices": [
        {
          "label": "Review the contractor’s direct and team access and remove permissions no longer needed.",
          "verdict": "best",
          "outcome": "The review is scoped to the departing contributor.",
          "explain": "Individual accounts let the owner change access without replacing the project."
        },
        {
          "label": "Move the repository to the next maintainer’s personal account.",
          "verdict": "avoid",
          "outcome": "The move creates another individual ownership dependency.",
          "explain": "A personnel change does not require abandoning the shared owner."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Treating an organization as a login. People sign in with their own user accounts, and their actions remain attributed to those accounts.
- Using an enterprise account as the repository owner. Organizations own the team repositories; the enterprise account manages multiple organizations centrally.
- Assuming managed users behave like personal accounts. Confirm whether outside contributions and public publishing are needed.
- Assuming every enterprise feature is on every plan. Check current plan and deployment documentation.
- Granting organization owner to every team lead. Use organization roles and teams to assign only the required administrative access.
:::

:::exam-lens Exam focus
- Distinguish user, organization, and enterprise account responsibilities.
- Choose an organization when a team needs shared ownership and access management.
- Recognize enterprise accounts as the central management layer for multiple organizations.
- Compare Enterprise Cloud and Enterprise Server at the deployment level.
- Identify why managed user restrictions affect external collaboration.
:::

## Summary

- A user account identifies a person and attributes their actions.
- Organizations own shared repositories and coordinate members through roles and teams.
- Enterprise accounts centrally manage policy and billing across organizations.
- Enterprise Cloud is hosted; Enterprise Server is self-hosted.
- Managed user account restrictions should be checked against collaboration needs.
