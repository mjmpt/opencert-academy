---
id: awsscs-l-035
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-governance-6.1
lang: en
title: Build account boundaries around security responsibilities
summary: Organize AWS accounts and delegated services so teams can operate independently
  under central governance.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/organizations/latest/userguide/orgs_getting-started_concepts.html
  title: Terminology and concepts for AWS Organizations (AWS)
  checked: '2026-12-13'
  expect:
  - collection of AWS accounts
  - management account
  - organizational units
- url: https://docs.aws.amazon.com/controltower/latest/userguide/what-is-control-tower.html
  title: What Is AWS Control Tower? (AWS)
  checked: '2026-12-13'
  expect:
  - multi-account environment
  - Account Factory
  - centralized governance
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
A regional health provider has grown from one AWS account to twelve. Application teams share production resources with experiments, finance cannot attribute costs cleanly, and the security team has no isolated place to run organization-wide tools. The cloud lead must set account boundaries that let teams deploy while central staff retain governance and audit access.
:::

## What you need to know

### Why accounts are security boundaries

An AWS account is a container for AWS resources and an administrative and billing boundary. Separating workloads into accounts limits the scope of many configuration mistakes and makes cost allocation and ownership clearer. An account is not an IAM identity. A member account can contain multiple users and roles, while an organization centrally manages how accounts are grouped and governed.

AWS Organizations places accounts in a hierarchy. The organization has one management account and may have member accounts and organizational units (OUs). OUs group accounts for policy application. A security OU can contain accounts that run centralized security tooling. Workload OUs can represent production, development, or business units. Nested OUs inherit applicable policies from their ancestors, so a change at a parent can affect every descendant account.

Use the management account for organization administration, billing, and tasks that require organization ownership. Keep application workloads out of it. It has ultimate control over the organization, and organization-wide tools should generally have a separate security account or delegated administrator. Delegation lets a supported service operate from a member account without making that account the management account.

### Choosing a governance model

AWS Organizations provides the basic hierarchy, consolidated management, and policy attachment points. Its all-features mode supports organization policies and integration with other AWS services. Consolidated billing alone does not provide those administrative features. Confirm that the organization has the required feature set before designing controls around service control policies or trusted service integrations.

AWS Control Tower adds a landing-zone orchestration layer. It coordinates services including Organizations, Service Catalog, and IAM Identity Center to establish a governed multi-account environment. Account Factory provides a configurable account template for consistent account provisioning. Controls can be preventive, detective, or proactive, and the dashboard helps central administrators review accounts and nonconforming resources. Control Tower does not replace the underlying account hierarchy. It supplies workflows and controls over it.

A delegated administrator is a member account authorized to manage a specific supported service for the organization. Choose a dedicated security account for security services when the service supports that pattern. Keep delegated scope narrow, document which team owns the integration, and preserve access for incident response. Delegation reduces routine reliance on the management account but does not remove the need to protect that account.

### Policy layers and their limits

Service control policies (SCPs) define the maximum permissions available to IAM users and roles in member accounts. They do not grant permissions. A user still needs an identity-based or resource-based policy that allows the requested action. The effective result is constrained by both the account's permission grants and the applicable organization guardrails.

SCPs apply to member accounts, including their root users, but do not affect identities in the management account. This exception is a reason to protect the management account carefully, not a reason to put workloads there. An SCP attached to the organization root applies to member accounts throughout the hierarchy. More targeted policies can be attached to OUs or accounts. Test broad restrictions before applying them across production.

Account hierarchy should follow stable security and operational boundaries. Avoid creating a new OU for every temporary project if a smaller number of policy profiles will work. Conversely, do not place accounts with materially different controls in the same OU merely to simplify the tree. Map each OU to a clear policy intent, such as production workloads, sandbox workloads, or security tooling.

### Comparison of account patterns

| Pattern | Appropriate use | Governance consideration |
|---|---|---|
| Management account | Organization ownership and administration | Keep ordinary workloads and users out; protect high-impact credentials |
| Security member account | Central security services and investigations | Delegate only supported service administration; preserve audit records |
| Production OU | Accounts with shared production controls | Test inherited controls against deployment and recovery workflows |
| Sandbox OU | Lower-risk experimentation | Keep boundaries explicit; do not assume sandbox data is harmless |
| Separate workload account | Strong cost, access, or blast-radius boundary | Define baseline logging and access before onboarding workloads |

## How it works in practice

The provider creates a security account for its central detection team, separate production accounts for patient services, and a sandbox OU for experiments. Before moving accounts, staff inventory required services, service-linked roles, billing ownership, log destinations, and cross-account access. They choose OU names that express control intent rather than reporting structure alone.

A reviewable account map might look like this:

```text
Organization root
├── Security OU
│   └── Security tooling account
├── Production OU
│   ├── Patient portal account
│   └── Claims account
└── Nonproduction OU
    ├── Development account
    └── Sandbox account
```

First, create or confirm the organization with all features enabled. Next, establish the security and workload OUs. For a Control Tower environment, provision new accounts through Account Factory so they receive the configured account baseline and are enrolled in governance. AWS recommends that organizations managed by Control Tower use Account Factory or its APIs for new accounts. An account created directly through Organizations may not be enrolled automatically.

Before applying an SCP to an OU, collect the API actions used by deployments and operations. Use a test account or a small pilot OU to check whether the policy blocks required workflows. Keep permissions distinct: the SCP caps actions, while IAM policies grant the specific work each role needs. A deployment role might receive permissions to update an application, while the OU policy prevents disabling an organization-required service. Verify both sides of that decision.

A centralized security service may need organization-wide visibility. Enable its trusted access using the service's own documented setup when available. That flow can initialize required resources and roles. Then designate the security account as delegated administrator if the service supports it. Record the service principal, owning team, audit trail, and removal procedure. Avoid disabling trusted access with Organizations alone when the integrated service provides its own cleanup workflow.

For an existing member account, agree on the target OU and inspect the policies it will inherit before moving it. Then move a low-risk account first, verify sign-in, logging, deployment, and incident-response paths, and proceed in small groups. Keep an account inventory with owner, purpose, data classification, environment, OU, delegated services, and recovery contact. This inventory makes later restructuring safer and supports investigations.

At closeout, test from the account itself. Confirm that central staff can assume approved roles, workload owners can complete expected tasks, and logging arrives in its central destination. Check CloudTrail events for account creation and organizational changes. A successful account move proves that the hierarchy changed; it does not prove that every integration or operating procedure still works.

:::predict The provider needs isolated security tooling and cost ownership across twelve accounts. Where should the cloud lead place shared security operations?
Use a dedicated member security account for supported shared tools, with organization governance and audit access managed through explicit roles.
:::

:::warning Common pitfalls
- Putting shared security tooling in the management account increases the impact of routine mistakes. Use a dedicated member account where supported.
- Treating an SCP as an allow policy leads to missing permissions. Attach the required IAM grants as well.
- Assuming SCPs constrain management-account users is incorrect. Protect that account with separate identity and operational controls.
- Creating accounts directly in Organizations under Control Tower can leave them outside Control Tower enrollment. Use Account Factory or its API for governed provisioning.
- Applying a root-level deny without a pilot can break required services across the organization. Test on a pilot OU and inspect service usage first.
- Building OUs only around departments can mix production and development controls. Organize around policy and operational needs, then use tags for reporting detail.
:::

:::exam-lens Exam focus
- Select a multi-account structure that separates management, security tooling, and workloads.
- Distinguish Organizations account hierarchy from Control Tower landing-zone orchestration.
- Recognize the difference between an SCP permission ceiling and an IAM permission grant.
- Account for OU inheritance when planning where a policy will apply.
- Provision accounts through the governance workflow used by the organization.
:::

## Summary

- Accounts create useful administrative, billing, and isolation boundaries.
- OUs group accounts so shared policies can follow a predictable hierarchy.
- The management account owns the organization and requires stronger protection.
- A security member account can host delegated service administration.
- Control Tower adds landing-zone workflows, account provisioning, controls, and oversight.
- SCPs constrain member-account permissions but never grant access by themselves.
- Pilot organization changes and verify both security services and workload operations.
