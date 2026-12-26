---
id: ghadmin-l-002
exam: github-admin
exam_version: GH-100 skills measured as of July 2026
objective_ids:
- gha-1.2
lang: en
title: Deploying SAML SSO and two-factor requirements safely
summary: Test SAML sign-in and review member, contractor and bot access before enforcing authentication policies.
origin: ai-draft
sources:
- url: https://docs.github.com/en/enterprise-cloud@latest/organizations/managing-saml-single-sign-on-for-your-organization/enabling-and-testing-saml-single-sign-on-for-your-organization
  title: Enabling and testing SAML single sign-on for your organization (GitHub Docs)
  checked: 2026-12-13
  expect:
  - enable SAML single sign-on to add an extra layer of security to their organization
  - This test uses Service Provider initiated (SP-initiated) authentication and must be successful before you can
    save the SAML settings
- url: https://docs.github.com/en/organizations/keeping-your-organization-secure/managing-two-factor-authentication-for-your-organization/requiring-two-factor-authentication-in-your-organization
  title: Requiring two-factor authentication in your organization (GitHub Docs)
  checked: 2026-12-13
  expect:
  - require organization members, outside collaborators, and billing managers to enable two-factor authentication
  - If any outside collaborators are removed from the organization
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
A digital services firm has enabled SAML for its GitHub organization, but enforcement is still off while users test the connection. A compliance review now requests mandatory SAML and two-factor authentication (2FA). The membership list includes employees, outside maintainers, billing managers, and a bot account without an IdP identity. The administrator must prepare the rollout so the policy does not unexpectedly remove people needed for an active release.
:::

## What you need to know

### SAML enablement and enforcement are different states

Enabling SAML configures the connection between GitHub and an identity provider. It allows members to authenticate through the IdP when accessing organization resources. When SAML is enabled but not enforced, members who have not yet used SAML may remain members. This staged period allows administrators to test the connection and help users link their GitHub accounts to external identities.

Enforcement changes the access requirement. Members must authenticate through the IdP to reach organization resources. GitHub warns that members and administrators who have not authenticated through the IdP can be removed from the organization. Bots and service accounts without external identities can also be removed. Administrators should therefore treat enforcement as a membership-impacting change, not merely a login preference.

A sound sequence is to configure, test, prepare, and then enforce. The SAML configuration test must succeed before settings can be saved. Administrators should review who has authenticated, check external identities, communicate the change, and plan for recovery. GitHub provides SSO recovery codes so owners can access the organization if the IdP is unavailable. Store those codes securely and ensure the owner group knows the recovery procedure.

### SAML and 2FA address different layers

SAML SSO sends the user to the IdP to verify access to organizational resources. 2FA adds a second authentication factor to the user's GitHub account. If both are required, users sign in to their GitHub account with 2FA and use SSO to access the organization. Tokens used for API or Git access must also be authorized for SSO where required.

An organization 2FA requirement applies to personal accounts in eligible organizations. GitHub's current guidance notes that the organization-level requirement is unavailable for organizations in an Enterprise Managed Users enterprise on Enterprise Cloud. That is because managed-user authentication follows a different account model. Check the organization type before designing a policy that depends on this toggle.

Requiring 2FA can affect members and outside collaborators who have not enabled it. GitHub may remove noncompliant outside collaborators, while members and billing managers can retain membership but may be unable to access organization resources until they meet the requirement. If the organization requires only secure 2FA methods, people using a method outside the allowed secure set may also be affected. Inventory people and accounts before selecting the policy.

| Control | What it verifies | Typical impact to plan for |
|---|---|---|
| SAML SSO | IdP authentication for organization resource access | Unauthenticated members may be removed at enforcement |
| GitHub 2FA requirement | Second factor on personal GitHub account | Noncompliant outside collaborators may be removed; others may lose access until compliant |
| EMU authentication | Managed identity authentication through configured IdP | Different account model; organization 2FA requirement is unavailable in this configuration |

## How it works in practice

The administrator first checks the organization plan and account model. Then they export or review the membership roster, paying attention to owners, outside collaborators, billing managers, bots, and service accounts. Each identity gets an owner and a disposition: configure SAML, enroll 2FA, replace an unattended identity with an approved managed pattern, or remove obsolete access.

For organization SAML, an owner navigates to the organization settings, opens **Security** and **Authentication security**, selects **Enable SAML authentication**, enters the IdP sign-on URL and certificate details, and runs **Test SAML configuration**. The test uses service-provider-initiated authentication and must pass before saving. Keep the enforcement checkbox off during the pilot. Have representative members authenticate and confirm that their account links to the expected external identity.

The rollout checklist can record measurable gates:

```text
[ ] SAML test passes
[ ] Every current owner has authenticated through the IdP
[ ] Release and bot identities have a documented access plan
[ ] Recovery codes are stored in the approved credential vault
[ ] Members and outside collaborators received the change notice
[ ] 2FA status has been reviewed for each affected population
[ ] Enforcement change has an owner and rollback contact
```

After the gates pass, schedule enforcement with the IdP team available. Review the affected-member list shown by GitHub before confirming. For 2FA, use the organization authentication security settings to require it, then confirm the impact presented by GitHub. Avoid combining a new SAML enforcement, a 2FA requirement, and a large membership cleanup in one unobserved change window. Separate changes make failures easier to diagnose.

If a user reports access failure, classify the point of failure. A failed GitHub account login suggests a 2FA or account issue. A successful login followed by an SSO prompt or denial points toward SAML or IdP assignment. A user who authenticates successfully but cannot see a repository likely has an authorization or membership problem. Do not weaken the whole organization policy to solve one user's stale group assignment. Verify identity mapping and access grants first.

Document the recovery procedure without publishing recovery codes in tickets or source control. Test that owners know how to use the recovery mechanism. Confirm token-based automation separately because an interactive browser login does not guarantee that a token or app can access SSO-protected resources.

### Change-window controls

For a production rollout, define a stop condition before opening the settings page. Examples include an owner who cannot complete the IdP flow, an unexpected service identity in the removal list, or a mismatch between the intended and displayed organization. The change owner should capture the current policy, the test result, the planned enforcement time, and the contact who can restore IdP service. This does not guarantee that rollback is immediate. It gives the response team a concrete record of what changed and which population is affected.

After enforcement, check the result using ordinary user paths. Ask a member to sign in, complete SSO, open a repository they should be able to read, and perform a permitted task. Separately check an outside collaborator and an automation identity. Record whether each test failed at GitHub sign-in, the IdP, organization access, or repository authorization. That distinction prevents a common overreaction: disabling a control that is working correctly when the actual problem is a missing role or stale identity assignment.

At the change review, the IdP connection test succeeds and a pilot member can sign in through SAML. A second member can still use an existing GitHub session without being redirected. The team has enabled SAML but has not yet enforced it. One proposal is to switch enforcement on immediately; another is to verify recovery and linked identities first. The evidence supports a staged decision. Confirm that the pilot population is correctly linked, that members know how to authorize personal accounts, and that the organization has documented recovery access before enforcement. Test the member experience with a fresh session and record which step redirects to the IdP. Existing session behavior alone is not proof that SAML is broken. Enforcement changes the access requirement and can affect members who have not linked or authorized their accounts. Keep the rollout audience narrow while support staff observe sign-in results. If a member fails, capture the exact account, organization, time, and SAML response context available to the administrator. Resolve identity linking or IdP assignment before broad enforcement. The change ticket should state the current mode, target mode, pilot evidence, recovery owner, and rollback decision. This separates a successful connection test from readiness to require SAML for everyone.

```oca-lab
{
  "id": "github-admin-l-002-case",
  "type": "branch",
  "title": "SAML enforcement readiness",
  "prompt": "Use the evidence visible in each node to select the best administrative action.",
  "start": "review",
  "nodes": {
    "review": {
      "prompt": "An IdP connection test succeeds. Two pilot members can sign in; one member has not completed authorization. Enforcement is off. What should happen before rollout?",
      "choices": [
        {
          "label": "Resolve the unlinked member path and verify recovery ownership before enforcement.",
          "next": "verify",
          "verdict": "best",
          "outcome": "The known access gap is addressed",
          "explain": "A connection test does not establish member linkage or readiness."
        },
        {
          "label": "Enforce now because the connection test proves every member can enter.",
          "verdict": "avoid",
          "outcome": "The known gap remains",
          "explain": "The test does not establish all member accounts are linked."
        }
      ]
    },
    "verify": {
      "prompt": "All pilot members now complete fresh sign-ins. What evidence should close the readiness check?",
      "choices": [
        {
          "label": "Record fresh sign-ins, target population coverage, recovery owner, and current and target enforcement states.",
          "verdict": "best",
          "outcome": "The change record captures readiness evidence",
          "explain": "These observations document the pilot and the access requirement being changed."
        },
        {
          "label": "Treat no support complaints as proof every account is linked.",
          "verdict": "avoid",
          "outcome": "Coverage remains unverified",
          "explain": "Silence does not prove that the target population completed setup."
        }
      ]
    }
  },
  "trademark": "Illustrative GitHub administration exercise. GitHub is a trademark of GitHub, Inc. OpenCert Academy is not affiliated with or endorsed by GitHub."
}
```

:::predict The SAML pilot succeeds for everyone except one member. What should happen before enforcement?
SAML works for the pilot, but one member is not authorized. Resolve that gap and confirm recovery ownership before enforcement.
:::

:::warning Common pitfalls
- **Enforcing before checking who has authenticated.** Unlinked members may be removed. Pilot and review the impact list first.
- **Confusing authentication with authorization.** A valid SAML session does not automatically grant repository permissions.
- **Assuming 2FA replaces SAML.** The controls protect different parts of the access path and may both apply.
- **Ignoring service and bot identities.** Identities without the expected external identity or second factor can disrupt automation or be removed.
- **Losing recovery codes.** Store them securely and make the recovery owner known before enforcement.
- **Applying personal-account 2FA guidance to EMU.** Confirm the enterprise account model and feature eligibility.
:::

:::exam-lens Exam focus
- Explain the difference between enabling and enforcing SAML.
- Predict membership and access effects of SAML and 2FA enforcement.
- Sequence configuration testing, user enrollment, recovery preparation, and enforcement.
- Separate IdP authentication failures from organization or repository authorization failures.
:::

## Summary

- Test SAML successfully before saving and enforcing the configuration.
- Enforcement can remove members who have not authenticated, including unconfigured service identities.
- SAML SSO and GitHub 2FA protect different steps and can both be required.
- Review user populations, notify them, and protect recovery codes before policy changes.
- Check account model and token authorization when diagnosing access problems.
