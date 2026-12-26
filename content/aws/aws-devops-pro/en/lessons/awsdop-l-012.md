---
id: awsdop-l-012
exam: aws-devops-pro
exam_version: DOP-C02
objective_ids:
- awsdop-2-2
lang: en
title: Automate secure account onboarding at scale
summary: Combine Organizations, Control Tower, IAM, SCPs, and StackSets to onboard accounts and distribute a reviewed
  baseline.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/devops-engineer-professional-02/devops-engineer-professional-02-domain2.html
  title: DOP-C02 Domain 2 task statements
  checked: '2026-12-13'
  expect:
  - Deploy automation to create, onboard, and secure AWS accounts
  - Applying IAM solutions for multi-account
- url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/stacksets-concepts.html
  title: CloudFormation StackSets concepts
  checked: '2026-12-13'
  expect:
  - service-managed permissions
  - automatic deployments to accounts
- url: https://docs.aws.amazon.com/controltower/latest/userguide/what-is-control-tower.html
  title: What Is AWS Control Tower?
  checked: '2026-12-13'
  expect:
  - set up and govern an AWS multi-account environment
  - Account Factory
- url: https://docs.aws.amazon.com/organizations/latest/userguide/orgs_manage_policies_scps.html
  title: Service control policies
  checked: '2026-12-13'
  expect:
  - SCPs do not grant permissions
  - maximum available permissions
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
A software company acquired three business units, each with existing AWS accounts and different operating practices. The central cloud team must onboard new accounts consistently, apply baseline controls in two Regions, and avoid giving the automation broad permanent access. The design must distinguish account governance from deploying resources into accounts.
:::

## What you need to know

### Organization and account lifecycle

AWS Organizations groups accounts into an organization and organizational units (OUs). The management account owns the organization and should be reserved for organization-level tasks. Delegated administration lets supported services use a designated member account for service administration. A well-structured organization separates workloads or environments where that separation improves policy, billing, or operational boundaries.

AWS Control Tower can establish and govern a multi-account landing zone using integrated services. Account Factory provides a standardized account provisioning workflow, while controls apply preventive, detective, or proactive governance. Control Tower is an orchestration layer, not a replacement for understanding Organizations, IAM, logging, and service configuration. Existing accounts may need enrollment and remediation before they conform to the landing-zone baseline.

Account creation and account onboarding are separate stages. Creating an account establishes the AWS account. Onboarding attaches it to the intended organization structure, applies baseline controls, configures access and logging, and verifies that the account is ready for workloads. Automate the sequence with clear ownership and a recorded state for retries. A partially completed workflow should resume from observed state rather than create duplicate accounts or assume every step succeeded.

### Policies, roles, and deployment permissions

Service control policies (SCPs) set permission boundaries for member account principals. They do not grant permissions. An IAM role policy or other applicable permission policy must still allow the action, and the effective permission is constrained by all applicable controls. SCPs do not affect principals in the Organizations management account, which is one reason to limit routine workload operations there.

Cross-account automation should assume a role in the target account with a narrowly scoped trust policy and permissions. The central deployment identity needs permission to assume that role, and the target role’s trust relationship must allow the intended principal. Use temporary role sessions and separate deployment roles by purpose or environment. An organization-wide role is convenient but increases the impact of a compromised pipeline credential.

### Regional rollout with StackSets

CloudFormation StackSets deploy a common template to stacks in selected accounts and Regions. Service-managed permissions integrate with AWS Organizations and can automatically deploy to accounts added to the organization. Self-managed permissions rely on roles that the operator configures in the administrator and target accounts, and can be used for accounts outside the organization when the required trust is established.

A StackSet is regional. Operators must know which Region contains the StackSet definition. Stack instances represent the target account and Region combinations. Operation preferences control rollout behavior, including concurrency, failure tolerance, and Region ordering. A safe rollout begins with a limited target set, observes failures and health, then expands. Automatic deployment is useful for standardized baselines but must be paired with template review, OU targeting, and tested failure handling.

| Need | Appropriate mechanism | What it does not do by itself |
|---|---|---|
| Organize and govern accounts | AWS Organizations | Configure every workload resource |
| Provision standardized accounts | Control Tower Account Factory | Prove every existing account is compliant |
| Set a maximum permission boundary | SCP | Grant an IAM principal permission |
| Deploy shared regional resources | CloudFormation StackSets | Guarantee every target stack succeeds |
| Configure a target account deployment identity | Cross-account IAM role | Remove the need for central and target trust review |

## How it works in practice

The company first classifies accounts into OUs such as security, infrastructure, and workloads. It pilots the Control Tower baseline and identifies existing accounts that need enrollment. Account metadata, owners, environment, and required Regions are recorded in the provisioning workflow. The process creates or selects an account, places it in the approved OU, configures access, and checks that required logging and controls are present before marking onboarding complete.

For a resource baseline deployed across member accounts, the team activates trusted access for CloudFormation StackSets in Organizations and uses service-managed permissions. It targets a pilot OU and a small set of Regions. The template is reviewed and versioned. The StackSet operation is monitored, and failed stack instances are investigated before expanding target coverage. Automatic deployment for accounts added later is enabled only after the account placement rules and baseline behavior are understood.

The deployment role is not the same thing as an SCP. A role trust policy answers which principal may assume the role. The role’s permission policy answers what that session may do. An SCP limits the maximum actions available to member account principals. For example, the central policy can block use of an unapproved Region, while the deployment role grants CloudFormation permissions needed for the baseline. Both controls must permit the intended action.

A rollout plan can be expressed operationally as follows:

```text
1. Select the approved OU and pilot accounts.
2. Confirm target Regions and StackSet administrator Region.
3. Review template version, parameters, and required service roles.
4. Start the StackSet operation with conservative concurrency.
5. Inspect operation status and each failed stack instance.
6. Correct permission, quota, or template causes in the pilot.
7. Expand to the next account cohort and record the result.
```

When a new business unit requests an account, the workflow should be idempotent. It checks whether the account already exists, confirms its organization membership and OU, and compares current baseline status with desired status. If a prior run created the account but failed before StackSet enrollment, the retry continues from that known state. Avoid placing unverified accounts directly into a production OU solely to trigger policies; first confirm the implications of inherited SCPs and controls.

SCP changes need staged validation. AWS recommends testing rather than attaching an unreviewed SCP to the organization root. Create a test OU, move a small number of accounts, and examine service usage and CloudTrail activity. Confirm that required deployment, logging, recovery, and support workflows still function. Keep a documented recovery path, and remember that an SCP allow does not create access that IAM has not granted.

:::predict The onboarding workflow created an account and placed it in the pilot OU, but the StackSet operation reports a failed instance in one Region. Should the workflow mark the account ready?
No. Keep the account in an incomplete onboarding state. Inspect the failed stack instance and its operation status, then check target role permissions, regional service constraints, and template parameters. Repair the cause and retry the deployment against the existing account and approved OU. Mark onboarding complete only after required controls, access, logging, and baseline resources are verified across the intended Regions.
:::
```oca-lab
{
  "id": "awsdop-012-onboard-branch",
  "type": "branch",
  "title": "Resolve an incomplete account onboarding",
  "start": "failure-review",
  "nodes": {
    "failure-review": {
      "prompt": "A new account is in the approved pilot OU, but its StackSet instance failed in the second Region. What is the next safe step?",
      "choices": [
        {
          "label": "Inspect the failed instance and its operation details.",
          "verdict": "best",
          "outcome": "The onboarding record stays incomplete while the cause is identified.",
          "explain": "A failed instance can reflect a regional permission, quota, or template issue.",
          "next": "retry-check"
        },
        {
          "label": "Mark the account ready because the first Region succeeded.",
          "verdict": "avoid",
          "outcome": "The readiness record hides a missing regional baseline.",
          "explain": "The account must meet the approved rollout scope before workloads rely on it."
        }
      ]
    },
    "retry-check": {
      "prompt": "The failure was a missing target role permission, now corrected. How should the team proceed?",
      "choices": [
        {
          "label": "Create another account and abandon the failed instance.",
          "verdict": "avoid",
          "outcome": "The organization gains an unnecessary account and unresolved deployment state.",
          "explain": "The permission issue is fixed, so the existing onboarding should be reconciled."
        },
        {
          "label": "Retry the reviewed StackSet operation for the existing account and verify both Regions.",
          "verdict": "best",
          "outcome": "The same account can complete its baseline with a recorded retry.",
          "explain": "Retrying from observed state avoids duplicate account creation and confirms the full scope."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Using an SCP as an access grant.** It only limits maximum permissions; IAM and resource policies still provide grants.
- **Targeting every account and Region on the first StackSet operation.** Pilot first and expand after checking stack instance results.
- **Assuming Control Tower automatically makes every legacy account compliant.** Enrollment and remediation are explicit operational work.
- **Confusing role trust with role permissions.** Both the caller’s ability to assume and the target role’s trust and permissions must align.
- **Putting routine operations in the management account.** Keep it focused on organization-level administration and use delegated administration where supported.
- **Retrying account creation without checking state.** Make onboarding idempotent and resume from observed account and baseline status.
:::

:::exam-lens Exam focus
- Select Organizations, Control Tower, SCPs, IAM roles, or StackSets according to whether the task concerns account governance, provisioning, authorization, or resource rollout.
- Explain how service-managed StackSets use Organizations and how automatic deployment affects newly added accounts.
- Plan a staged multi-account and multi-Region deployment with operation monitoring.
- Distinguish permission boundaries from IAM grants and role trust relationships.
- Build a recoverable account onboarding sequence that handles partial completion.
:::

## Summary

- Organizations provides the account hierarchy; Control Tower orchestrates a governed landing zone and account provisioning.
- Account creation, enrollment, baseline deployment, and readiness verification are separate lifecycle steps.
- SCPs constrain member account permissions and never grant permissions.
- Cross-account roles require reviewed trust and scoped permissions.
- StackSets deploy common templates across accounts and Regions, with operation preferences and observable stack instances.
- Pilot and verify each rollout stage before enabling broad automatic coverage.
