---
id: awsscs-l-025
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-iam-4.1
lang: en
title: Centralize workforce sign-in with federation
summary: Choose an identity federation pattern for workforce users and trace its authentication
  path into AWS accounts.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/singlesignon/latest/userguide/what-is.html
  title: What is IAM Identity Center?
  checked: '2026-12-13'
  expect:
  - connect your existing identity provider
  - permission sets
  - AWS access portal
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_roles_providers_saml.html
  title: SAML 2.0 federation
  checked: '2026-12-13'
  expect:
  - without you having to create an IAM user
  - AssumeRoleWithSAML
  - temporary security credentials
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_credentials_mfa.html
  title: AWS Multi-factor authentication in IAM
  checked: '2026-12-13'
  expect:
  - phishing-resistant MFA
  - Passkeys and security keys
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
A regional bank has twelve AWS accounts and a workforce of engineers, analysts, and auditors. Each account contains local IAM users, and staff retain access after moving teams because account owners update users on different schedules. The security team wants one workforce sign-in, centrally assigned account access, and a reliable way to remove access when a person leaves.
:::

## What you need to know

### Authentication and account access are separate decisions

Authentication establishes who signed in. Authorization decides what that identity may do. An external identity provider (IdP) can authenticate an employee with the bank's existing directory, single sign-on, and multi-factor authentication. AWS still needs a defined path that turns that authenticated identity into a session with permissions in a target AWS account. Treating the two steps separately makes troubleshooting clearer: a successful corporate sign-in does not prove that the user has an AWS account assignment or an allowed action.

IAM Identity Center connects workforce users to AWS accounts and supported applications. It can synchronize users and groups from an existing identity source or manage users in its own store. With an organization instance, administrators create permission sets for job functions, provision them across accounts, and assign them to people or groups. Permission sets become IAM roles in assigned accounts. The AWS access portal presents those accounts and applications to users.

The bank can place engineers in a synchronized group, assign that group a permission set for selected accounts, and remove a user from the group at the identity source. Administrators must still understand synchronization and review permission scope. Centralization does not make an overbroad permission set safe.

### Federation with IAM roles

SAML 2.0 federation is another way for an organization IdP to provide AWS access. The IdP authenticates the user and issues a signed SAML assertion. AWS IAM has a SAML identity provider configuration that represents the trusted IdP. A role trust policy identifies the provider and allowed federation action. AWS Security Token Service (STS) validates the assertion through the configured trust and returns temporary credentials for the role. The role's permissions policy determines the permitted AWS actions.

In this flow, employees do not need an individual IAM user in every AWS account. That reduces duplicated passwords and access keys. It also makes trust configuration important. A SAML provider entry, role trust policy, assertion attributes, and role permission policy each solve a different part of the path. If users authenticate successfully but cannot assume a role, check the provider and role trust relationship before editing the role's permissions policy. If users assume the role but receive access denied, inspect the effective permissions and resource policies.

IAM Identity Center and direct IAM SAML federation are related workforce patterns, but they are not interchangeable labels for the same configuration. Identity Center offers centralized account assignments and an access portal. Direct IAM SAML federation can fit an existing organization sign-in portal or a specific federation integration that assumes roles. Select the pattern that fits how accounts and users are administered, then document where groups, role assignments, and deprovisioning are controlled.

### Strengthen the sign-in step

Multi-factor authentication (MFA) adds an additional authentication factor. The organization's IdP may enforce MFA before it issues a federation response. IAM Identity Center also has MFA capabilities, depending on the configured identity source and policy. Avoid assuming that enabling MFA on one entry point automatically covers every alternate sign-in path. Inventory the root user, break-glass identities, workforce federation, and any remaining IAM users separately.

AWS recommends phishing-resistant factors such as passkeys and security keys when possible. A time-based one-time password (TOTP) application is still a second factor, but it can be entered into a deceptive sign-in page. A FIDO credential is tied to the legitimate relying party and helps resist that class of phishing. Keep recovery and replacement procedures for authenticators, since strong MFA without an operational recovery path can create an availability problem during an incident.

### Trust, permissions, and lifecycle

For every federation path, confirm the trusted principal, the attributes or assignments that determine the role, and the permissions that limit its session. Constrain trust, scope permissions to required accounts and resources, and remove assignments when a person's business need ends.

Federated sessions are temporary. Temporary credentials reduce dependence on long-lived IAM user keys, but they are still sensitive while valid. Do not copy session keys into tickets, shell history, or source repositories. Use supported credential tools and short-lived sessions appropriate to the workflow. Monitoring should retain enough identity context to connect an AWS action to the original workforce identity, the selected account, and the assumed role.

## How it works in practice

For the bank, begin with an account and group inventory. Map each workforce group to a small set of job functions, then map those functions to permission sets and specific accounts. Avoid assigning every employee to every account just because the portal makes accounts easy to display. Use a pilot group and a nonproduction account to confirm the sign-in, assignment, role session, and removal lifecycle before broad deployment.

An administrator configures the organization instance in IAM Identity Center, selects the existing identity source, and verifies that expected users and groups are present. The administrator creates a permission set for the engineering function, provisions it to the required development accounts, and assigns the engineering group. A user signs in to the AWS access portal and selects an assigned account and role. The resulting console session is a role session in that account, not a local IAM user login.

For a direct SAML role integration, the operational sequence is different. Register AWS as a service provider with the IdP, configure the IAM SAML provider from trusted metadata, and create a role whose trust policy names that provider. Configure the IdP to send the expected role information and verify the assertion attributes. Test with a low-privilege role first. Confirm the role session identity in AWS and check CloudTrail events to ensure the expected federated identity is attributable.

When a contractor leaves, disable or remove the contractor at the source identity system and remove any direct assignments that are not group-derived. Then test that a fresh sign-in fails and review existing sessions according to the response procedure. Expiration limits future use, but do not assume that removing a user from a group instantly invalidates credentials already issued. A security incident may require additional steps to constrain the role's permissions or address active sessions.

| Pattern | Authentication source | AWS account assignment | Useful fit |
|---|---|---|---|
| IAM Identity Center organization instance | Identity Center store or connected identity source | Central permission sets and assignments | Workforce access across multiple organization accounts |
| Direct SAML federation to IAM roles | Organization SAML IdP | Role trust and the IdP's role selection | Existing SAML portal or a defined direct federation integration |
| Individual IAM users | IAM user credentials in each account | Local IAM policies and groups | Limited cases that specifically require an IAM user identity |

:::predict Evidence check: An engineer changes teams, but local IAM users remain in several accounts and access removal happens on different schedules. What control addresses the lifecycle gap?
Centralize workforce authentication with the organization’s identity provider and assign account access through centrally managed federation. Remove the departed employee’s provider assignment and verify that account access is revoked. Review any separately provisioned IAM users because federation does not remove those identities automatically.
:::

:::warning Common pitfalls
- **Treating a successful IdP login as proof of AWS authorization.** Check the account assignment, role trust, and role permissions as separate stages.
- **Keeping one IAM user per employee in every account.** Prefer a workforce federation path to reduce duplicate long-term credentials and scattered lifecycle updates.
- **Granting a broad permission set because it is centrally managed.** Central provisioning can distribute excessive access just as efficiently as appropriate access.
- **Confusing a SAML provider with a role permission policy.** The provider and trust policy establish who may assume a role; the role policy grants actions.
- **Assuming group removal cancels issued sessions immediately.** Follow the incident process for active temporary credentials and validate deprovisioning behavior.
- **Using a single weak recovery path for privileged sign-in.** Protect high-impact identities with strong MFA and test recovery without weakening the normal control.
:::

:::exam-lens Exam focus
- Distinguish workforce authentication from AWS role authorization.
- Choose centralized IAM Identity Center assignments for workforce access across accounts.
- Trace SAML authentication through an IdP, trusted IAM role, STS, and temporary credentials.
- Diagnose whether a failure is in identity source, account assignment, role trust, or permissions.
- Select MFA and lifecycle controls that preserve secure and attributable access.
:::

## Summary

- Federation lets workforce users access AWS without a separate IAM user in each account.
- IAM Identity Center centralizes workforce account assignments through permission sets and an access portal.
- Direct SAML federation uses a trusted provider, a role trust policy, and STS temporary credentials.
- Authentication, trust, permissions, and user lifecycle are distinct control points.
- MFA protects sign-in, while session monitoring and deprovisioning complete the operational design.
