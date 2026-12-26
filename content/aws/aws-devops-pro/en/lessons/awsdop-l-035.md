---
id: awsdop-l-035
exam: aws-devops-pro
exam_version: DOP-C02
objective_ids:
- awsdop-6-1
lang: en
title: Federated human access across AWS accounts
summary: Design workforce access with IAM Identity Center, permission sets, and role sessions across an organization.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/devops-engineer-professional-02/devops-engineer-professional-02-domain6.html
  title: DOP-C02 Domain 6 task statements
  checked: '2026-12-13'
  expect:
  - Implement techniques for identity and access management at scale
  - Identity federation techniques
- url: https://docs.aws.amazon.com/singlesignon/latest/userguide/permissionsets.html
  title: Create, manage, and delete permission sets
  checked: '2026-12-13'
  expect:
  - Permission sets define the level of access that users and groups have to an AWS account
  - Each permission set that you create and assign to your user appears as an available role
- url: https://docs.aws.amazon.com/singlesignon/latest/userguide/assignusers.html
  title: Assign user or group access to AWS accounts
  checked: '2026-12-13'
  expect:
  - assign access directly to groups rather than to individual users
  - the policies specified in the permission set are attached to the role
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
A regional logistics company has acquired three business units, each with separate AWS accounts. Engineers currently share long-lived IAM users, and each account has slightly different console permissions. The platform team needs one workforce sign-in pattern with account-specific access that can be reviewed centrally.
:::

## What you need to know

### Federation and temporary access

Human access should follow the employee identity lifecycle. A workforce identity provider authenticates a person, then federation allows that identity to obtain temporary AWS role credentials. This avoids distributing long-term access keys to staff and gives administrators a central place to disable access when someone leaves or changes roles. Authentication and authorization remain separate decisions: the identity provider proves who the person is, while AWS policies determine what the resulting session can do.

AWS IAM Identity Center can connect workforce identities to AWS accounts in an organization. Administrators assign users or, preferably, groups to accounts through permission sets. A permission set describes a level of access and can be provisioned to one or more accounts. For an account assignment, IAM Identity Center creates and manages a corresponding IAM role in the target account and attaches the policies represented by the permission set. A person chooses an account and role in the AWS access portal, or uses the supported CLI sign-in flow, and receives temporary credentials for that session.

This structure separates identity lifecycle from account permissions. The directory owns users and group membership. IAM Identity Center owns the assignment relationship. The account role is the runtime principal used for AWS API requests. If an engineer moves from application operations to audit, move the user between groups or change the assignment, then adjust the associated permission set as needed. Avoid cloning a bespoke IAM user policy into every account.

### Permission sets and least privilege

Use separate permission sets for distinct tasks, such as read-only investigation, application deployment, and account administration. Assigning several permission sets to a user does not merge them into one permanent identity. The available roles remain distinct choices. The engineer should select the narrowest role that can complete the ticket. A deployment pipeline should use a machine role, not a human permission set.

Permission sets can include AWS managed policies, customer managed policies, and a permissions boundary. If a permission set refers to a customer managed policy, that policy must exist in each target account with the expected name and path. IAM Identity Center attaches the policy reference when it provisions the role; it does not create that customer policy in every account. This dependency matters in account vending pipelines. Create and validate the policy first, then assign the permission set.

Set session duration according to the operational task. IAM Identity Center documents a default AWS account session duration of one hour and allows a configured maximum of 12 hours. A longer session can reduce repeated authentication during a maintenance window, but it extends the time a stolen session can be used. Choose the shortest duration that fits ordinary work. Privileged break-glass processes need separate controls and should not become the everyday path.

### Trust, policies, and audit

An IAM role trust policy controls who or what can assume the role. The permission policies attached to the role control which actions the role session may perform. These are different policy jobs. A tightly scoped permission policy does not repair an overly broad trust relationship, and a restrictive trust policy does not reduce excessive permissions once a principal has assumed the role.

Use group assignments and stable job functions to reduce per-person exceptions. Then inspect the permission set policy, target accounts, and any resource policies involved. Cross-account access may require both the caller's permissions and a target resource or role policy. Record ownership for each permission set, the business reason for access, and the review date. CloudTrail records API activity in accounts, but it does not replace the identity source's authentication logs or an access review.

| Access pattern | Identity lifecycle | Typical use | Main review point |
|---|---|---|---|
| IAM user with access keys | Managed inside an AWS account | Legacy integration that cannot assume a role | Key age, storage, rotation, and removal |
| IAM Identity Center assignment | Workforce directory plus central account assignment | Employees and administrators | Group membership, permission set, and target account |
| IAM role assumed by a workload | Workload or AWS service identity | Applications and automation | Trust policy, attached permissions, and credential source |

## How it works in practice

The logistics team creates groups such as `Shipping-ReadOnly` and `Platform-Deploy`. It creates a read-only permission set and a deployment permission set. An organization provisioning workflow first ensures that the customer managed deployment policy exists in each account, then creates the account assignments for the appropriate groups. Access is tested in a nonproduction account before the same assignment pattern is extended to production.

The administrator reviews a proposed assignment as four linked objects: identity group, permission set, target account, and resulting role. If a developer needs to inspect a failed deployment, the read-only role should be sufficient. If the person must deploy, the platform group receives the scoped deployment permission set. The person signs into the access portal and selects the requested account and role. A CLI user can configure an IAM Identity Center profile and obtain temporary credentials through the CLI's SSO login flow. No static access key is placed in a shell profile.

For a new account, automation should apply prerequisites before assignments. The sequence is: establish account tags and organizational unit, create required customer policies, provision the permission set, assign groups, and run a test that confirms expected access and expected denial. A failed policy reference should stop provisioning rather than silently fall back to broad access. Store policy source and assignment inputs in the reviewed infrastructure repository, but never store identity-provider passwords or session tokens there.

When a staff member changes teams, update the directory group and check all remaining account assignments. Do not rely on disabling one IAM user in one account. For urgent termination, disable the workforce identity and revoke or expire active sessions according to the identity and AWS procedures in use. Then review recent activity for the affected identity and remove obsolete assignments. The incident record should include the person, groups, account roles, and time window examined.

During quarterly review, export assignments and compare them to the personnel roster and account owners. Investigate direct user assignments, unused permission sets, and administrator grants that lack a current ticket. Test a reduced permission set in a staging account before removing actions from a widely used role. This makes permission changes predictable and gives application teams a clear path to request access without preserving shared credentials.

:::predict The deployed artifact digest differs from the approved release record. Can it be promoted?
Stop promotion and investigate the provenance and digest mismatch against the approved record.
:::

:::warning Common pitfalls
- **Treating federation as authorization.** Authentication establishes identity; permission sets and policies still determine allowed actions.
- **Granting a broad administrator role by default.** Offer task-specific roles and require the least powerful role that meets the ticket.
- **Assigning users one at a time.** Use managed groups where possible so transfers and departures update access consistently.
- **Forgetting customer managed policy prerequisites.** Provision matching policies in each target account before assigning the permission set.
- **Confusing the trust policy with the permissions policy.** Review who may assume a role and what the session may do as separate questions.
- **Leaving shared IAM users for convenience.** Move humans to federated temporary sessions and track any unavoidable legacy exception.
:::

:::exam-lens Exam focus
- Select federation and IAM Identity Center for centralized workforce access across accounts.
- Explain how a permission set results in an IAM role in an assigned account.
- Distinguish identity authentication, role trust, and session permissions.
- Choose group-based, least-privilege assignments for changing teams.
- Identify when account-local customer managed policies must be prepared.
:::

## Summary

- Workforce federation reduces dependence on shared long-lived credentials.
- IAM Identity Center permission sets define account access and are provisioned as managed IAM roles.
- Group assignments make onboarding and transfer workflows easier to maintain.
- Trust policies control assumption; permission policies control allowed actions.
- Session duration and role selection should match the task and exposure window.
- Review assignments against current people, account ownership, and operational need.
