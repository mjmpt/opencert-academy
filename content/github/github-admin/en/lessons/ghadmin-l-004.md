---
id: ghadmin-l-004
exam: github-admin
exam_version: GH-100 skills measured as of July 2026
objective_ids:
- gha-1.4
lang: en
title: Choose an identity provider and configure enterprise SAML
summary: Select an identity model that fits the enterprise, then configure, test, and recover SAML sign-in safely.
origin: ai-draft
sources:
- url: https://docs.github.com/en/enterprise-cloud@latest/admin/managing-iam/using-saml-for-enterprise-iam/configuring-saml-single-sign-on-for-your-enterprise
  title: Configuring SAML single sign-on for your enterprise (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - GitHub supports SAML SSO with IdPs that implement the SAML 2.0 standard
  - Test SAML configuration
- url: https://docs.github.com/en/enterprise-cloud@latest/admin/concepts/identity-and-access-management/enterprise-managed-users
  title: About Enterprise Managed Users (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - manage the lifecycle and authentication of your users
  - Partner IdPs provide authentication using SAML or OIDC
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
A regional engineering company is consolidating identity systems after acquiring a smaller firm. Its leaders want employees to use the corporate identity provider for GitHub access, while contractors keep personal GitHub accounts and receive access only to selected repositories. The administrator must choose whether to enforce SAML for existing accounts or adopt Enterprise Managed Users, then plan a configuration that can be tested and recovered.
:::

## What you need to know

### Start with the account model

An identity provider (IdP) proves who a person is. GitHub then evaluates what that identity may do. The first design decision is whether people continue using personal GitHub accounts or whether the enterprise owns and manages their GitHub identities. SAML single sign-on for an enterprise that uses personal accounts links each member's personal account to an external identity. Members still sign in to GitHub normally. When they access protected enterprise resources, GitHub redirects them to the IdP to authenticate.

Enterprise Managed Users (EMU) is a different operating model. The IdP provisions managed accounts, controls profile and membership lifecycle, and authenticates users. Managed accounts are restricted to the enterprise and cannot collaborate outside it or create public content. That can match a workforce requiring centrally governed identities, but it changes how users contribute to public projects and how contractors are represented. Treat the choice as an identity lifecycle and collaboration decision, not a toggle for stronger SSO.

Before changing settings, inspect the enterprise. GitHub's enterprise SAML configuration guidance says to confirm that the enterprise uses personal accounts. A visible “Users managed by” header indicates EMU and sends the administrator to the EMU-specific configuration path. Applying ordinary enterprise SAML instructions to a managed-user enterprise is a category error: the setup flow and identity lifecycle differ.

### Select a compatible provider and protocol

For enterprise SAML SSO with personal accounts, GitHub supports IdPs implementing SAML 2.0 and lists providers it tests, including Microsoft Entra ID, Okta, OneLogin, PingOne, AD FS, and Shibboleth. A provider absent from the internally tested list is not automatically incompatible if it implements the standard, but the organization should distinguish protocol support from GitHub-tested integration and from support commitments. Confirm the provider's current endpoint, issuer, signing certificate, and signature and digest algorithms with the identity team.

EMU supports a distinct set of choices. GitHub's partner integrations can provide authentication with SAML or OIDC and provisioning with SCIM. GitHub recommends using a single partner IdP for authentication and provisioning when possible. The right choice depends on the enterprise account type, the provider's capabilities, and required controls such as Conditional Access. Avoid assuming that a feature documented for EMU, including OIDC in its supported flow, is interchangeable with ordinary enterprise SAML SSO for personal accounts.

### Know what SAML does and does not do

SAML SSO controls authentication when a user accesses protected organization resources. It does not by itself grant repository permissions, create a team role, or decide which repositories a user may read. For a personal-account enterprise, users keep their GitHub accounts and SAML links an external identity to each account. API and Git access to protected resources also needs an authorized personal access token or SSH key. Browser sign-in succeeding does not prove that a command-line credential is authorized for the organization.

SAML configuration has operational consequences. Enforcing organization-level SAML can remove members who have not authenticated successfully. Enterprise-level enforcement has a different behavior: non-authenticated members are not removed immediately, but must authenticate on the next access. Enforcing SAML at enterprise scope also overrides existing organization-level configurations. Inventory current organization configurations and communicate the effect before changing scope.

### Compare identity patterns

| Design | Account lifecycle | Authentication path | Fit and tradeoff |
|---|---|---|---|
| Personal GitHub accounts with enterprise SAML | Users retain accounts; external identity is linked | Normal GitHub sign-in, then IdP authentication for protected resources | Supports existing personal identities and external collaboration, with additional linking and credential authorization steps |
| Enterprise Managed Users | IdP provisions and controls managed accounts | Users authenticate through the configured IdP | Centralizes lifecycle and access; managed accounts cannot create public content or collaborate outside the enterprise |
| SAML at organization scope | Organization owner configures the organization | IdP check applies to that organization's protected resources | Useful where policy is organization-specific; each organization needs appropriate configuration |
| SAML at enterprise scope | Enterprise owner configures all owned organizations | Enforcement applies across the enterprise | Central policy, but it overrides existing organization SAML configurations |

## How it works in practice

For the acquired company, the administrator first documents the intended populations: employees with existing personal accounts, staff needing access to many organizations, and contractors needing selected repositories. If the requirement is to preserve personal identities and allow controlled external collaboration, enterprise SAML for personal accounts is the candidate. If the requirement is for the IdP to create and own workforce accounts with no external collaboration, evaluate EMU and its provisioning model separately. The identity team must confirm whether its provider and desired protocol are supported for that model.

Next, determine scope. If all organizations should use one enterprise policy, review each organization's current SAML configuration before enabling enterprise enforcement. If only one organization is in scope, configure that organization and verify its own behavior. Record a pilot group, owner contacts, a scheduled change window, and a recovery path. Preserve the current access path for administrators until the new configuration has passed the vendor's test.

For personal-account enterprise SAML, an enterprise owner navigates to enterprise settings and Authentication security. The administrator supplies the IdP sign-on URL, optional issuer, public signing certificate, and matching signature and digest methods. These values come from the IdP configuration, not from assumptions about a provider brand. A regenerated signing certificate must be reflected on GitHub; a mismatch can block authentication.

Use the configuration test before saving. GitHub documents the test as SP-initiated and requires it to succeed before the SAML settings can be saved. Then save and retain the enterprise SSO recovery codes in an approved secure location. Recovery codes matter because an IdP outage or incorrect endpoint can otherwise strand administrators. Run a small pilot, test browser access to protected resources, and test the separately authorized Git or API credential path. Confirm that a standard member cannot reach a resource solely because they completed SAML authentication.

```text
Change record
1. Confirm account type: personal accounts or Enterprise Managed Users.
2. Confirm IdP, protocol, endpoints, issuer, certificate, and algorithms with the identity team.
3. Inventory organization-level SAML before enterprise enforcement.
4. Test the SAML configuration and verify the pilot sign-in.
5. Save, protect recovery codes, and validate browser plus Git/API access.
6. Monitor authentication failures and document rollback contacts.
```

If the pilot fails, compare the entered URL, issuer, signing certificate, and algorithms with the IdP's current configuration. Check whether the identity provider regenerated its certificate. Do not repeatedly broaden access or disable enforcement as a first response. Use the documented recovery path, make one controlled correction, and repeat the test. After success, tell users whether they should expect a linked SAML session and whether existing API tokens or SSH keys need authorization.

A newly acquired subsidiary has personal GitHub accounts, while the parent enterprise is planning an Enterprise Managed Users deployment. A procurement note says “move everyone to SAML,” but the project has not mapped existing repositories, account ownership, or collaboration needs. The competing choices are to adopt the managed-user model immediately or retain personal accounts while first validating requirements. The account model changes the identity boundary and should be selected before configuring SAML details. Inventory the organizations, repositories, outside collaborators, automation identities, and required collaboration across enterprise boundaries. Confirm which IdP and supported provisioning approach the organization intends to operate. Separate the question “who controls the account?” from “how does the person authenticate?” SAML is an authentication connection; it does not itself settle every lifecycle and ownership question. A controlled pilot should test account creation, sign-in, repository access, and the documented support path using representative users. Record any workflow that depends on a personal account or external collaboration. The resolution is a reviewed account-model decision with named owners and migration evidence, followed by configuration that matches it. This prevents an authentication setting from being used to conceal unresolved ownership and lifecycle choices.

:::predict The parent company requires SAML and the subsidiary collaborates outside the enterprise. Does SAML determine which account model to adopt?
Choose the account ownership model after mapping collaboration and lifecycle needs; SAML alone does not settle that decision.
:::

:::warning Common pitfalls
- **Treating SAML as the normal GitHub login for every account type.** With personal accounts, normal GitHub sign-in remains; SAML protects access to enterprise resources.
- **Choosing EMU only because the company wants SSO.** Evaluate lifecycle control, public contribution restrictions, contractor handling, and provider support first.
- **Assuming browser access authorizes Git or API credentials.** Test the token or SSH key authorization path separately.
- **Applying enterprise SAML without reviewing organization settings.** Enterprise enforcement overrides organization configurations.
- **Saving a configuration before testing it.** GitHub requires its SAML configuration test to succeed before saving.
- **Ignoring certificate rotation.** Update the GitHub public certificate when the IdP signing certificate changes.
:::

:::exam-lens Exam focus
- Select personal-account SAML or EMU based on the required account lifecycle and collaboration boundaries.
- Identify when an enterprise SAML workflow differs from an EMU workflow.
- Match SAML configuration fields to values supplied by the IdP.
- Explain why test, pilot, and recovery-code handling belong in a safe rollout.
- Separate IdP authentication from GitHub resource authorization.
:::

## Summary

- Determine the account model before selecting an IdP configuration path.
- Personal-account enterprise SAML links external identities and protects enterprise resources.
- EMU centralizes account lifecycle and restricts managed accounts to enterprise collaboration.
- Test endpoint and certificate settings before saving, then protect recovery codes.
- Browser authentication and Git or API credential authorization are separate checks.
- Enterprise enforcement can override organization SAML configuration, so inventory first.
