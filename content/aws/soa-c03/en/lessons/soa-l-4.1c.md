---
id: soa-l-4.1c
exam: soa-c03
exam_version: "exam guide revision history lists 1.0 (2025-09-30), 1.1 (2026-06-01), 1.2 (2026-10-29)"
objective_ids: [soa-4.1]
lang: en
title: "Securing multi-account environments with Organizations, IAM Identity Center and AWS Config"
summary: "Service control policies, IAM Identity Center permission sets, Config conformance packs and Trusted Advisor security checks, and how they work together across accounts."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/organizations/latest/userguide/orgs_manage_policies_scps.html
    title: "Service control policies (SCPs)"
    checked: 2026-12-08
    expect: ["management account", "explicit"]
  - url: https://docs.aws.amazon.com/singlesignon/latest/userguide/what-is.html
    title: "What is IAM Identity Center?"
    checked: 2026-12-08
    expect: ["IAM Identity Center", "permission sets"]
  - url: https://docs.aws.amazon.com/config/latest/developerguide/conformance-packs.html
    title: "Conformance packs for AWS Config"
    checked: 2026-12-08
    expect: ["conformance pack", "remediation"]
  - url: https://docs.aws.amazon.com/awssupport/latest/user/trusted-advisor.html
    title: "AWS Trusted Advisor"
    checked: 2026-12-08
    expect: ["Trusted Advisor", "close security gaps"]
review:
  expert: { by: "", date: "" }
status: draft
---

:::brief Scenario
Your company moved from one AWS account to twelve. Finance, development, and production each have their own account, and a shared logging account holds the audit trail. An auditor asks for three things: proof that nobody can turn off CloudTrail in production, proof that engineers sign in with company identities and not IAM users, and a report that shows which accounts break the encryption baseline. The change window is a single weekend, and the production team cannot stop services.

This lesson covers how the multi-account controls fit together. AWS Organizations sets the outer limit for each account through service control policies. IAM Identity Center gives people access to accounts with permission sets. AWS Config checks resource settings against rules, and conformance packs bundle those rules. Trusted Advisor adds security checks at the account level. Each control answers a different question, and the exam tests whether you pick the one that fits.
:::

## What you need to know

### Service control policies set the outer limit

A service control policy (SCP) is a policy type attached at the root, an organizational unit, or an account in AWS Organizations. An SCP does not grant permissions. It limits the maximum permissions that identities in the affected accounts can use. The current documentation says that a permission is blocked when it is not included in an Allow statement at a level above the account, or when a Deny statement includes it. A user cannot use that permission, even if the user's own IAM policy allows it.

SCPs affect member accounts only. They do not restrict users or roles in the management account. That is a common exam point. A guardrail that blocks `cloudtrail:StopLogging` in every member account does not stop an administrator in the management account. You protect the management account with other controls, such as a small number of people, MFA, and monitoring.

A typical guardrail denies actions that disable the audit trail, such as `cloudtrail:StopLogging` and `cloudtrail:DeleteTrail`, in all member accounts.

### IAM Identity Center for workforce access

IAM Identity Center provides single sign-on to AWS accounts and to supported applications. You connect it to an identity source. If you have no existing identity provider, you can create and manage users directly in Identity Center. People sign in once and choose an account and role. The main concept is the permission set. A permission set is a template that IAM Identity Center turns into an IAM role in each account where you assign it. You assign a group to an account with a permission set, and people in that group can sign in to that account with the role.

This is the answer to "engineers should not use IAM users." Access comes from groups and permission sets, and the sign-in is central. Long-term access keys are not needed for people.

Identity Center works with Organizations. You enable it in the management account, and it can be delegated to another account for administration.

### AWS Config rules and conformance packs

AWS Config records configuration items and evaluates them against rules. A config rule can be managed by AWS or custom. A conformance pack is a collection of Config rules and remediation actions that you deploy as one entity. AWS managed conformance packs are predefined. Custom conformance packs use a YAML template that lists the rules.

A conformance pack deployed to an account and a Region produces compliance results for each rule. For the audit request, you deploy the same pack to each account, then read the compliance summary. A rule that is noncompliant tells you which resource breaks the baseline, such as an unencrypted volume.

Config is a detection tool first. A remediation action can fix the setting, but you must decide whether automatic remediation is safe for production.

### Trusted Advisor for account-level checks

AWS Trusted Advisor inspects the environment and recommends actions. Its checks are grouped into categories, including Service Limits, Security, and Fault tolerance. The Security and Fault tolerance categories hold the checks that point to security gaps. Your support plan decides which checks you can use. The documentation says a Basic Support plan gets all Service Limits checks and selected Security and Fault tolerance checks, and that the full set is available with Business Support, Enterprise Support, and Unified Operations. A check result is a recommendation. It does not enforce a setting.

### Comparison of the four controls

| Control | Scope | What it does | Enforces or detects |
|---|---|---|---|
| Service control policy | Organization, OU, or account | Limits the maximum permissions in member accounts | Enforces |
| IAM Identity Center | Workforce sign-in to accounts | Gives people temporary role sessions through permission sets | Enforces access |
| Config conformance pack | Account and Region | Evaluates resource settings against a rule bundle | Detects, can remediate |
| Trusted Advisor | Account | Recommends fixes in its categories, such as Security and Service Limits | Recommends |

## How it works in practice

For the CloudTrail guardrail, create an SCP that denies the actions that stop or delete the trail. Save this policy as `deny-cloudtrail-changes.json` and attach it to the production organizational unit.

```json
{
  "Version": "2012-10-17",
  "Statement": [{
    "Sid": "DenyAuditTrailChanges",
    "Effect": "Deny",
    "Action": [
      "cloudtrail:StopLogging",
      "cloudtrail:DeleteTrail",
      "cloudtrail:UpdateTrail"
    ],
    "Resource": "*"
  }]
}
```

```bash
aws organizations create-policy \
  --name deny-cloudtrail-changes \
  --type SERVICE_CONTROL_POLICY \
  --description "Protect the audit trail in member accounts" \
  --content file://deny-cloudtrail-changes.json

aws organizations attach-policy \
  --policy-id p-examplepolicyid \
  --target-id ou-exampleroot-exampleou
```

The policy ID and OU ID above are placeholders. Check the result with `aws organizations list-policies-for-target` before you assume the guardrail is in force.

For the Identity Center requirement, list the permission sets and the account assignments for the engineers group. This shows whether people already sign in through Identity Center.

```bash
aws sso-admin list-permission-sets --instance-arn arn:aws:sso:::instance/ssoins-exampleinstance
```

For the encryption report, deploy an AWS managed conformance pack to each account and Region in scope, then read the compliance summary for the pack.

```bash
aws configservice describe-conformance-packs
aws configservice describe-conformance-pack-compliance \
  --conformance-pack-name Operational-Best-Practices-for-Encryption
```

The pack name above is an example. Use the name that your deployment returns. Each noncompliant rule lists the resources that fail, and that list becomes the change plan for the production team.

:::warning Common pitfalls
- **Assuming an SCP stops the management account.** SCPs do not affect the management account. Protect it with separate controls.
- **Using an SCP to grant permissions.** An SCP only limits. Identities still need an allow in their own policy or in a resource policy.
- **Creating IAM users for engineers after Identity Center is live.** Users with long-term keys bypass the central sign-in and the session expiry.
- **Reading a Config rule as a fix.** A noncompliant result is a finding. Remediation needs a decision about production impact.
- **Using Trusted Advisor as a full audit.** Its checks are recommendations, and the available checks depend on the support plan.
- **Deploying a conformance pack to one account only.** An audit of twelve accounts needs the pack in each account and Region in scope.
:::

:::exam-lens Exam focus
- Choose an SCP to set the maximum permissions for member accounts, and remember that it does not affect the management account.
- Pick IAM Identity Center for workforce access with permission sets.
- Know that Config conformance packs bundle rules and that they detect noncompliance, which remediation can then fix.
- Recognize that Trusted Advisor gives recommendations in categories, and that the checks you can use depend on the support plan.
- Match a multi-account requirement to the right control without granting permissions through the wrong one.
:::

```oca-lab
{
  "id": "org-guardrail-review",
  "title": "Trace the organization control",
  "type": "branch",
  "start": "org",
  "nodes": {
    "org": {
      "prompt": "Finance receives the permission set, but a service operation is denied. The permission set allows it; the account is under an OU SCP with an explicit deny. Which layer should the review address?",
      "choices": [
        {
          "label": "Trace the account’s OU policy inheritance and review the explicit SCP deny through the organization change path.",
          "verdict": "best",
          "outcome": "The inherited restriction becomes visible.",
          "explain": "The SCP limits the maximum permissions available in the account. An identity permission set cannot override its explicit deny.",
          "next": "verify"
        },
        {
          "label": "Add the action to the permission set again and create a second user assignment.",
          "verdict": "avoid",
          "outcome": "The extra assignment leaves the denial intact.",
          "explain": "The permission set already allows the action. Duplicating the assignment does not change the organization level boundary."
        }
      ]
    },
    "verify": {
      "prompt": "The SCP is confirmed as the blocker. The service owner documents a valid need for the action in one workload account. What should the administrator verify before rollout?",
      "choices": [
        {
          "label": "Remove the SCP from the whole organization so the workload can retry immediately.",
          "verdict": "avoid",
          "outcome": "Unrelated accounts lose the guardrail.",
          "explain": "Organization wide removal exceeds the documented account need and removes a guardrail for unrelated workloads."
        },
        {
          "label": "Review the proposed SCP scope and account placement, then verify the permission set still grants only the required task after the guardrail change.",
          "verdict": "best",
          "outcome": "The exception can be tested within its intended account.",
          "explain": "Changing the organization boundary and the identity grant are separate decisions. Confirm both the intended account scope and the least privilege identity permission."
        }
      ]
    }
  }
}
```

:::predict A user receives a permission set for the finance account, yet an attempted service configuration change is denied. The permission set includes the action, and the account is in an organizational unit with an SCP denying that service. What layer explains the result?
The SCP sets the maximum available permissions for principals in the account. It does not grant the action, and an allow in the permission set cannot override an applicable explicit deny. Confirm the account and OU policy path, then revise the governance control through the approved organization change process if the action is justified.
:::

## Summary

- SCPs in AWS Organizations limit maximum permissions for member accounts. They do not grant permissions and they do not affect the management account.
- IAM Identity Center gives people role access through permission sets, which removes the need for IAM users.
- AWS Config conformance packs bundle rules and remediation actions, and they report which resources are noncompliant.
- Trusted Advisor recommends fixes in its categories, and the checks you can use depend on the support plan.
- Use the controls together: guardrails to prevent, Config to detect, Trusted Advisor to recommend.
