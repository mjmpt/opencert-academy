---
id: ghadmin-l-010
exam: github-admin
exam_version: GH-100 skills measured as of July 2026
objective_ids:
- gha-2.1
lang: en
title: Triage an Enterprise Cloud incident before opening a case
summary: Triage an Enterprise Cloud incident before opening a case. Learn the administration decisions through a
  concrete enterprise scenario.
origin: ai-draft
sources:
- url: https://docs.github.com/en/enterprise-cloud@latest/support/contacting-github-support
  title: Contacting GitHub Support
  checked: '2026-12-13'
  expect:
  - use the GitHub Support portal to contact GitHub Support
- url: https://docs.github.com/en/enterprise-cloud@latest/support/contacting-github-support/creating-a-support-ticket
  title: Creating a support ticket
  checked: '2026-12-13'
  expect:
  - copy exact wording of all error messages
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
A regional software company reports that pull requests and Actions pages are intermittently slow for several teams. Repository administrators can reproduce some failures, while other users see normal behavior. The enterprise administrator must decide what to inspect locally and when GitHub Support has the evidence needed to investigate.
:::

## What you need to know

### Separate service symptoms from local configuration
Start by defining the failure precisely. Record the affected feature, enterprise or organization, repositories, user groups, approximate start time, region if relevant, and whether the problem is continuous or intermittent. “GitHub is slow” is not a useful incident description. “Pull request pages in two organizations time out for users in one office, while Git operations and Actions remain available” gives the responder something testable.

An administrator can investigate configuration and access that the enterprise controls. Examples include a changed organization policy, a new ruleset, a permission change, an identity provider outage, or a network path used by a particular office. GitHub Support can investigate a service-side problem or product behavior that the customer cannot inspect. The boundary is about evidence and control, not job title. An enterprise owner should not send every confusing result to Support before checking the status page and the scope of impact.

### Check shared signals before changing settings
GitHub Status reports incidents affecting GitHub services. Compare the incident’s component and time window with the report. A matching incident is strong reason to avoid risky local changes that could obscure evidence. A clear status page does not prove that the cause is local. It only removes one public signal. Continue with a controlled comparison across affected and unaffected users, repositories, networks, and features.

For Enterprise Cloud, inspect the relevant enterprise and organization settings, audit events, recent changes, and support entitlement. If only one repository is affected, compare its rulesets and configuration with a working repository. If users in one identity group are affected, confirm whether they can authenticate and whether the issue occurs after sign-in. If all users see a product-wide failure and the status page has no incident, prepare a support case with timestamps and reproducible steps.

### Choose a safe escalation point
Support is appropriate when the failure appears to involve GitHub’s service or a product defect, when documented controls do not explain behavior, or when Support asks to investigate a case. Support is not a substitute for administering a customer-owned identity provider, network, or repository policy. For a third-party Marketplace application, GitHub documentation directs users to the app’s support team for app-specific issues.

Before opening an enterprise ticket, verify that the selected account is the enterprise and that the person has the required support entitlement. Enterprise owners and billing managers have entitlement automatically; an owner can grant it to members. The available support options depend on plan and entitlement. Do not promise a response time based on a plan label without checking the account’s actual support coverage.

A strong case includes the exact error text, full relevant URLs, repository names, usernames where appropriate, reproduction steps, expected result, observed result, impact, and when the problem began. Include a ticket number in later correspondence. Screenshots should show the relevant page and URL, but must be reviewed for secrets and personal data. Uploaded media may be accessible through an anonymized URL, including media connected with private repositories. Use an approved private channel for sensitive evidence.

## How it works in practice

The administrator opens GitHub Status and finds no active incident for pull requests. They compare two affected repositories with a working repository, review recent audit events, and find no policy change. The issue reproduces for users on a second network. They create a case associated with the enterprise and provide timestamps in UTC, exact failing URLs, affected users, one successful comparison, browser and network scope, and the full error text. They avoid changing rulesets while Support investigates.

If the evidence instead showed that only one team lost access after a role change, the admin would first inspect repository and organization permissions. If a third-party app alone failed, the admin would consult that app’s maintainer. If GitHub Status already showed a matching incident, the admin would preserve evidence and follow the incident updates rather than making speculative enterprise-wide changes.

Use a short incident record:

```text
Started: 2026-12-13 09:14 UTC
Affected: pull request pages, org-a/repo-x and org-b/repo-y
Unaffected: git fetch, Actions runs, org-a/repo-z
Scope: users in two networks, three accounts tested
Recent local changes: none found in audit review
Status page: no matching incident at 09:32 UTC
Reproduction: open PR URL, wait, record exact error
```

This record does not claim that GitHub has a service incident. It captures observations and the checks already completed. Update it when scope changes. If Support requests logs or a diagnostic, attach only the requested material and follow the account’s data-handling procedure.

### Decision comparison

| Signal | First owner | Useful next step |
|---|---|---|
| Matching public service incident | GitHub service team, with enterprise admin coordinating | Track status updates and preserve timestamps |
| One repository or team affected | Enterprise or organization admin | Compare permissions, rulesets, audit events, and a working peer |
| Customer identity provider unavailable | Identity or enterprise admin | Check the IdP and SAML flow, then escalate product-specific behavior if needed |
| Repeatable product behavior across networks | GitHub Support, with admin evidence | Open an entitled enterprise case with reproduction details |
| Marketplace app defect | App publisher support | Provide app version, scope, and reproducible failure |

A useful standard is “local checks first, product escalation with evidence.” It does not mean waiting through a severe outage. For production impact, start the support process promptly while parallel administrators check local causes. Keep one incident lead, one evidence log, and a clear record of changes. Avoid several responders making simultaneous policy edits.

At 09:14 UTC, pull request pages time out for three users in two organizations. Git fetch and Actions remain available, one user on a second network reproduces the page failure, and the status page lists no matching incident at 09:32. Audit review finds no recent ruleset or role changes. The competing explanations are an organization-specific control, an office network path, and a product-side issue. The successful Git and Actions checks narrow the symptom but do not prove the service is healthy. Reproduction from a second network makes a single office path less likely, while the unchanged audit evidence weakens the recent-policy-change explanation. Preserve the exact URLs, full error text, account names, UTC timestamps, browser details, and one successful comparison. Open an entitled enterprise support case with this evidence and continue a bounded local review in parallel. Do not change rulesets merely because the incident is unexplained; an unrelated edit could add noise. If Support requests logs, provide only the requested material through the approved channel and inspect screenshots for private data. The case is ready when another responder can follow the same steps and observe the same result. Revisit the status page during the incident because its state can change after the initial check.

:::predict Users on different networks report the same page timeout while Git fetch still works. Which evidence belongs in the support case?
The repeat across networks and lack of local changes support a product-side case with precise reproduction evidence; continue local checks without speculative policy edits.
:::

:::warning Common pitfalls
- Treating a blank status page as proof that the customer caused the issue. It only means no matching public incident was found at that time.
- Sending a vague ticket without timestamps or reproduction steps. Record one exact path to failure and one comparison that succeeds.
- Opening the ticket against a personal account when enterprise-level support is needed. Select the enterprise and confirm entitlement.
- Changing access policies during diagnosis without recording the change. Preserve the original state and make one controlled change at a time.
- Uploading secrets or personal data in screenshots. Redact them and use approved private storage for sensitive evidence.
- Sending an app-specific Marketplace failure to the wrong support team. Identify whether the failing component is GitHub or the third-party app.
:::

:::exam-lens Exam focus
- Distinguish customer-controlled configuration from service-side behavior using scope and reproducibility.
- Check GitHub Status before escalating, while recognizing that no posted incident does not resolve the diagnosis.
- Select an appropriate Support path and verify enterprise support entitlement.
- Prepare a concise case with exact errors, URLs, impact, timestamps, and reproduction steps.
- Handle screenshots and attachments as potentially accessible evidence.
:::

## Summary

- Troubleshooting starts with precise scope and a comparison between affected and working cases.
- Enterprise administrators own the settings and integrations they control.
- GitHub Status is an important signal, not a complete diagnostic verdict.
- GitHub Support is appropriate for product-side investigation with reproducible evidence.
- Enterprise account selection and support entitlement affect ticket access.
- Attachments should contain only approved, necessary information.
