---
id: saa-l-1.1c
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.1]
lang: en
title: "Multi-account security: Organizations, SCPs, Control Tower, Identity Center and federation"
summary: "Design a security strategy for many AWS accounts with Organizations, service control policies, Control Tower, IAM Identity Center and directory federation."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/organizations/latest/userguide/orgs_manage_policies_scps.html
    title: "Service control policies (AWS Organizations)"
    checked: 2026-11-23
    expect: ["service control policies"]
  - url: https://docs.aws.amazon.com/organizations/latest/userguide/orgs_introduction.html
    title: "What is AWS Organizations?"
    checked: 2026-11-23
    expect: ["organizational unit"]
  - url: https://docs.aws.amazon.com/controltower/latest/userguide/what-is-control-tower.html
    title: "What is AWS Control Tower?"
    checked: 2026-11-23
    expect: ["landing zone", "guardrails"]
  - url: https://docs.aws.amazon.com/singlesignon/latest/userguide/what-is.html
    title: "What is IAM Identity Center?"
    checked: 2026-11-23
    expect: ["iam identity center"]
  - url: https://docs.aws.amazon.com/ram/latest/userguide/what-is.html
    title: "What is AWS Resource Access Manager?"
    checked: 2026-11-23
    expect: ["resource share"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A fintech company grew from 3 to 40 AWS accounts in two years. Each account has its own IAM users. Some teams turned off CloudTrail to save money, one account runs in an unapproved Region, and the audit team cannot get a list of who can access what. The CISO asks for a structure where new accounts come with guardrails already in place, staff sign in once, and certain actions are blocked for everyone, including account administrators.

## What you need to know

### Why multiple accounts

An AWS account is the strongest isolation boundary for permissions, quotas, billing and blast radius. Companies split accounts by environment (production, test), by workload, by team and by function (security, logging, shared services). A compromise or a mistake in one account does not spill into another. The cost is management overhead, which AWS Organizations, Control Tower and IAM Identity Center are built to remove.

### AWS Organizations

AWS Organizations lets you create or invite accounts into one **organization** with a **management account** at the top. Accounts sit in **organizational units (OUs)**, which can be nested. You attach policies to the root, an OU or an account, and the policies are inherited downward. Organizations also gives consolidated billing, so one payer account receives the combined bill and volume discounts apply across accounts. Organizations supports several policy types, among them service control policies, tag policies, backup policies and AI services opt-out policies.

A common layout has OUs such as Security, Infrastructure, Workloads (with Prod and NonProd below), Sandbox and Suspended. The management account should hold no workloads. Keep it for billing and organization administration.

### Service control policies

An SCP is a guardrail on the maximum permissions available to the IAM users and roles in member accounts. Important properties:

- SCPs never grant permissions. An identity needs both an allow in its own policies and no block from the SCP.
- SCPs apply to every principal in the member account, including the account's root user. They do not apply to the management account.
- They do not affect service-linked roles.
- Effective permissions are the intersection of the SCPs on every level from the root down to the account.
- Two common strategies exist. The **deny list** keeps the default `FullAWSAccess` policy and adds explicit denies. The **allow list** removes `FullAWSAccess` and lists only the allowed services. Deny lists are simpler to maintain.

Typical SCP uses: block leaving the organization, prevent disabling CloudTrail, GuardDuty or Config, restrict Regions with `aws:RequestedRegion`, require encryption, and stop creating IAM users with access keys.

### AWS Control Tower

Control Tower sets up and governs a multi-account environment, called a **landing zone**, using best practice blueprints. It creates the OU structure, a log archive account and an audit account, enables CloudTrail and Config across accounts, and sets up IAM Identity Center. **Controls** (formerly called guardrails) are preventive (implemented as SCPs, or as resource control policies), detective (implemented with AWS Config rules) or proactive (CloudFormation hooks). **Account Factory** provisions new accounts that follow the baseline. Choose Control Tower when you want a governed baseline without building it yourself, and Organizations alone when you need custom structure and will manage the baseline in code.

### IAM Identity Center

IAM Identity Center is the recommended way to give your workforce single sign-on access to AWS accounts and applications. It sits on top of Organizations. You connect an identity source: the built-in Identity Center directory, Active Directory (through AWS Managed Microsoft AD or an AD Connector), or an external identity provider that speaks SAML 2.0 with SCIM provisioning. You then create **permission sets**, which are templates of policies, and assign users or groups to accounts with a permission set. Identity Center creates a role in each target account and users get short-lived credentials through the access portal or the CLI (`aws sso login`).

### Federation and directory services

Use federation when identities already live in a corporate directory. Two paths:

| Need | Choice |
|---|---|
| Workforce access to many accounts and apps | IAM Identity Center with the corporate IdP or AD |
| One account, an existing SAML IdP, no Identity Center | IAM SAML identity provider and a role per group |
| Windows workloads need Active Directory in AWS | AWS Managed Microsoft AD, with a trust to on-premises AD if needed |
| Proxy sign-ins to an existing on-premises AD without copying data | AD Connector |
| Customers of your app sign in | Amazon Cognito (a different problem from workforce access) |

### Sharing resources across accounts

AWS Resource Access Manager (RAM) shares resources such as VPC subnets, Transit Gateway attachments, Route 53 Resolver rules and License Manager configurations with other accounts or OUs, without copying them. Sharing inside the organization can be enabled once, and no invitations are needed. A shared services account owns a VPC and shares its subnets with workload accounts, so each team launches resources in subnets it does not own.

## How it works in practice

Example SCP that blocks actions outside two approved Regions, with exceptions for global services, and protects the security services from being turned off. It is attached to the Workloads OU.

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "DenyOutsideApprovedRegions",
      "Effect": "Deny",
      "NotAction": ["iam:*", "organizations:*", "route53:*", "cloudfront:*", "support:*", "sts:*"],
      "Resource": "*",
      "Condition": {
        "StringNotEquals": { "aws:RequestedRegion": ["eu-west-1", "eu-central-1"] }
      }
    },
    {
      "Sid": "ProtectSecurityServices",
      "Effect": "Deny",
      "Action": ["cloudtrail:StopLogging", "cloudtrail:DeleteTrail", "guardduty:DeleteDetector", "config:StopConfigurationRecorder"],
      "Resource": "*"
    }
  ]
}
```

Rollout steps:

1. Enable Control Tower in the management account and choose the home Region and governed Regions.
2. Move existing accounts into the new OUs (enroll them) so they receive the baseline.
3. Connect the corporate identity provider to IAM Identity Center and enable SCIM so groups sync.
4. Create permission sets (ReadOnly, Developer, Admin) and assign groups to accounts.
5. Attach the SCP to the Workloads OU after testing it on a Sandbox OU. A wrong SCP can lock out an entire account.
6. Delete the old IAM users after confirming SSO access.

## Common pitfalls

- **Expecting an SCP to grant access.** It only limits. Without an allow in IAM, nothing works.
- **Attaching a strict SCP at the root first.** Test in a sandbox OU. A bad deny blocks everything below it.
- **Forgetting that SCPs skip the management account.** Keep workloads out of it.
- **Using IAM users in each account instead of Identity Center.** That multiplies credentials and audit work.
- **Confusing Cognito with Identity Center.** Cognito is for customers of your application, Identity Center is for your workforce.
- **Allow list SCP without enough services.** It breaks new services silently. Prefer deny lists unless the compliance regime demands an allow list.

## Exam focus

- Recommend Organizations with OUs and SCPs for organization-wide guardrails.
- Choose Control Tower for a governed landing zone and Account Factory for new accounts.
- Choose IAM Identity Center for workforce SSO, and the right directory option (Managed AD, AD Connector, external IdP).
- Predict effective permissions as the intersection of IAM policies and SCPs.
- Select RAM to share resources such as subnets without copying them.

## Summary

- Many accounts give isolation. Organizations adds structure, consolidated billing and policies.
- SCPs cap permissions for every principal in member accounts, including root, but never grant.
- Control Tower builds and governs a landing zone with preventive, detective and proactive controls.
- IAM Identity Center gives workforce SSO with permission sets across accounts.
- Pick the directory option that matches the existing identity system.
- RAM shares resources across accounts without duplication.
