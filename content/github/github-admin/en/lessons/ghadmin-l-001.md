---
id: ghadmin-l-001
exam: github-admin
exam_version: GH-100 skills measured as of July 2026
objective_ids:
- gha-1.1
lang: en
title: Choosing managed or personal GitHub accounts
summary: Choose an account model that meets both identity ownership and external collaboration requirements.
origin: ai-draft
sources:
- url: https://docs.github.com/en/enterprise-cloud@latest/admin/concepts/identity-and-access-management/enterprise-managed-users
  title: About Enterprise Managed Users (GitHub Docs)
  checked: 2026-12-13
  expect:
  - manage the lifecycle and authentication of your users on GitHub.com or GHE.com from an external identity management
    system
  - Managed user accounts cannot create public content or collaborate outside your enterprise
- url: https://docs.github.com/en/enterprise-cloud@latest/admin/managing-iam/using-saml-for-enterprise-iam/configuring-saml-single-sign-on-for-your-enterprise
  title: Configuring SAML single sign-on for your enterprise (GitHub Docs)
  checked: 2026-12-13
  expect:
  - members of your organization will continue to sign into their personal accounts on GitHub.com
  - SAML SSO does not replace the normal sign-in process for GitHub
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
A medical software company is consolidating two engineering groups into one GitHub Enterprise Cloud account. One group needs employees to use identities provisioned and controlled by the company, while the other includes contractors who contribute to public repositories and maintain existing personal profiles. The identity team asks whether enabling SAML for the enterprise makes every GitHub identity company-owned. The administrator must choose an account model before migrating membership, repositories, and automation.
:::

## What you need to know

### Personal accounts with SAML SSO

With ordinary GitHub accounts, each developer signs in to GitHub using a personal account. SAML single sign-on (SSO) links that account to an identity at the organization or enterprise identity provider (IdP). When the user accesses protected organization resources, GitHub redirects the session to the IdP for authentication. The IdP confirms identity, and GitHub maps that external identity to the GitHub account.

SAML therefore centralizes the authentication decision for protected resources, but does not turn the personal account into an account created and owned by the enterprise. The person still uses their normal GitHub account. Existing personal projects and public collaboration remain associated with that account. The enterprise controls access to its resources through membership, SAML policy, and repository permissions. Removal from a company organization does not imply deletion of the person's GitHub account or unrelated public work.

This distinction matters during workforce transitions. A company can remove a departing worker from its organization and revoke the linked access path, while the worker retains the personal account. Administrators should inventory outside collaborators, automation identities, and account ownership before moving a repository. A successful SAML login alone does not grant repository access. The account must also have the relevant organization membership and authorization.

### Enterprise Managed Users

Enterprise Managed Users (EMU) changes the lifecycle model. The enterprise connects an identity management system and provisions managed user accounts for access to its enterprise. The IdP supplies identity attributes and controls lifecycle events, including account creation and suspension. Managed accounts authenticate through the configured IdP and are intended to work within the enterprise boundary.

This is not just SAML turned on for personal accounts. GitHub usernames and profile information for managed accounts are derived from IdP data. The IdP controls the account profile and enterprise membership. Managed user accounts cannot create public content or collaborate outside their enterprise. That boundary can fit an organization that needs centrally owned identities and predictable employee lifecycle management. It can conflict with a business requirement to preserve broad personal GitHub identities or allow users to contribute externally under the same account.

The account model affects migration planning. Repository transfer, package ownership, existing app authorizations, and service identities should be reviewed before adopting EMU. A managed identity is not interchangeable with an employee's personal account. Validate which resources need to remain under personal ownership and whether the business accepts the managed account restrictions. GitHub notes that EMU is not the best solution for every customer, so the decision should follow requirements rather than a blanket assumption that stronger centralization is always preferable.

### How the models differ

| Decision area | Personal accounts with SAML | Enterprise Managed Users |
|---|---|---|
| Account lifecycle | User maintains a personal GitHub account | IdP provisions and controls managed account lifecycle |
| Sign-in | GitHub account sign-in plus SAML for protected organization access | Authentication is controlled through the connected IdP |
| Profile ownership | User's personal profile remains theirs | IdP supplies managed profile information |
| External collaboration | Personal account can participate outside the enterprise | Managed accounts cannot collaborate outside the enterprise |
| Best fit | Organization access control while retaining personal GitHub identities | Central ownership and lifecycle control for enterprise-only users |

## How it works in practice

The administrator records requirements before selecting the model. For the employee group, the business requires IdP-driven account creation, centrally managed profile attributes, and no external collaboration from company identities. That points toward EMU. For contractors, the requirement is to retain their existing GitHub identities and contribute to public projects while receiving controlled access to private company repositories. Those needs align with personal accounts protected by SAML and organization membership.

The administrator should not promise that both sets of requirements can be met by simply enforcing SAML on a single organization. First identify the enterprise account type and whether it uses managed users. GitHub's enterprise SAML setup instructions for personal accounts explicitly say to use a different procedure when the enterprise has managed users. That is a sign that model selection affects configuration paths, not only user communications.

A safe planning record might look like this:

```text
Group: internal employees
Identity requirement: IdP creates and disables accounts
External public collaboration: not required
Candidate: Enterprise Managed Users

Group: external maintainers
Identity requirement: preserve personal GitHub identity
External public collaboration: required
Candidate: personal accounts with SAML protected enterprise access
```

This record is not a GitHub configuration file. It is a decision aid for architecture review. The enterprise should validate current product eligibility and supported IdP integrations before deployment. For EMU, GitHub recommends a single partner IdP for authentication and provisioning when available. Do not mix providers casually: support coverage and tested behavior may differ. For personal-account SAML, confirm which organizations are covered and whether enforcement is enterprise-wide or organization-specific.

After the model is chosen, pilot a representative cohort. Confirm the login path, account mapping, repository access, and offboarding result. Test an owner account and a non-owner account. Confirm that service identities have a documented owner and do not depend on a departing employee's personal credentials. Record exceptions and recovery procedures before moving production repositories. Keep the migration reversible until teams have verified repository ownership and integrations.

### Account boundary and continuity

Before a transition, list what the person owns and what the organization merely authorizes. A personal account may own public repositories, packages, or app connections that are unrelated to the employer. A managed account belongs to an enterprise identity lifecycle and is intended for enterprise work. Conflating those ownership boundaries can strand automation or erase a maintainer path during offboarding. Ask repository owners to name a second maintainer, verify organization ownership of critical assets, and document which integrations use the account. These checks turn an identity decision into an operationally safe migration plan.

A product group reports that two engineers can reach a private repository from a managed laptop, while a contractor with a valid organization invitation receives an SSO authorization prompt. The audit record shows the contractor has not completed the organization authorization step. The competing explanation is that the invitation failed or the repository role is missing. Compare account identity, organization membership, SSO authorization, and repository permission as separate facts. The laptop’s device management state does not establish any of them. Ask the contractor to sign in to the intended personal account, complete the organization’s SSO authorization flow, and retry the same repository URL. Then compare the repository access view with a known working member. If authorization succeeds but access remains denied, investigate membership and role. Do not remove and recreate the account as a first response, since that can obscure the identity mapping and disrupt attribution. Record the account name, organization, repository, timestamp, and exact prompt in the ticket. The resolution is supported when the same account completes SSO and reaches the repository at its existing role. If it still fails, the remaining evidence points to authorization mapping or repository access rather than a generic browser issue.

:::predict A contractor has a valid invitation but still sees the SSO prompt. What should the administrator verify before changing the repository role?
The contractor has not completed SSO authorization; have them authorize the intended account, then verify membership and repository role if access still fails.
:::

:::warning Common pitfalls
- **Treating SAML as account provisioning.** SAML authenticates a user. It does not by itself create a managed identity or define all repository permissions.
- **Assuming an EMU account is a company-flavored personal account.** Managed accounts have a controlled lifecycle and cannot collaborate outside the enterprise.
- **Choosing one model for every population without checking use cases.** Contractors, employees, and public maintainers may have different identity requirements.
- **Moving repositories before checking ownership and integrations.** Inventory packages, app installations, automation, and outside collaborators before migration.
- **Assuming successful IdP sign-in grants repository access.** Authentication and authorization are distinct. Verify membership and repository role separately.
:::

:::exam-lens Exam focus
- Distinguish SAML linked personal accounts from IdP-provisioned managed accounts.
- Identify lifecycle and profile attributes controlled by the IdP in EMU.
- Match external collaboration requirements to the account model.
- Recognize that SAML authentication does not replace authorization or normal personal-account sign-in.
:::

## Summary

- SAML for personal accounts links an existing GitHub identity to an IdP identity.
- Enterprise Managed Users delegates managed account lifecycle and profile control to an IdP.
- Managed user accounts are constrained to the enterprise and cannot collaborate externally.
- Account model choice affects migration, ownership, authentication paths, and support.
- Verify group requirements and pilot identity mapping before production migration.
