---
id: awsdop-l-014
exam: aws-devops-pro
exam_version: DOP-C02
objective_ids:
- awsdop-2-2
lang: en
title: Roll out account baselines with Organizations and StackSets
summary: Combine account governance with controlled StackSet deployments to provision consistent controls across
  an AWS organization.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/stacksets-concepts.html
  title: StackSets concepts (AWS CloudFormation)
  checked: '2026-12-13'
  expect:
  - service-managed permissions
  - automatic deployments to accounts
  - operation preferences
- url: https://docs.aws.amazon.com/organizations/latest/userguide/orgs_manage_policies_scps.html
  title: Service control policies (AWS Organizations)
  checked: '2026-12-13'
  expect:
  - SCPs do not grant permissions
  - maximum available permissions
- url: https://docs.aws.amazon.com/controltower/latest/userguide/what-is-control-tower.html
  title: What is AWS Control Tower (AWS Control Tower)
  checked: '2026-12-13'
  expect:
  - set up and govern an AWS multi-account environment
  - Account Factory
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
A national logistics company has separate AWS accounts for development, staging, and production in several Regions. Each new account must receive a logging bucket policy, baseline alarms, and approved configuration rules, while a central team restricts actions that violate organization policy. The team needs repeatable onboarding and safe rollout controls without manually rebuilding each baseline.
:::

## What you need to know

### Account lifecycle and guardrails

An AWS account is an isolation and administration boundary, but creating an account does not automatically implement every workload control. AWS Organizations lets an organization group and govern member accounts. Service control policies (SCPs) define the maximum permissions available to identities in affected accounts. An SCP does not grant an identity permission by itself. A user or role still needs an applicable identity policy, and other permission controls can narrow the result further.

Use SCPs for organization-wide guardrails, such as preventing use of services that are not approved or limiting actions outside governed Regions. Test the policy against required operations before attaching it broadly. An SCP can affect the organization management structure and workloads in member accounts, so rollout should include a small test scope and a recovery path. Do not treat a deny rule as a replacement for least-privilege role policies. The role policy describes allowed work; the SCP bounds what that work may do.

AWS Control Tower provides a way to set up and govern a multi-account environment using an organizational landing zone. Account Factory automates account provisioning within that governed environment. Account vending should establish the intended organizational placement and baseline process. It does not remove the need to verify account-specific ownership, network connectivity, delegated administration, workload access, or compliance evidence. Confirm how existing accounts are enrolled and governed before assuming they already follow the same lifecycle as newly provisioned accounts.

### StackSets across accounts and Regions

CloudFormation StackSets extend CloudFormation stack deployments across specified AWS accounts and Regions. A StackSet holds the template and deployment configuration, while stack instances represent deployments into target account and Region combinations. This is useful for repeating a baseline such as a configuration recorder, a monitoring role, or a required operational parameter. It centralizes rollout without requiring an operator to manually create each stack.

With service-managed permissions, StackSets integrates with AWS Organizations for deployment to organization accounts. This model can automatically deploy to accounts that are added to selected organizational units when automatic deployment is configured. Self-managed permissions use administrator and execution roles that the organization provisions and maintains. Choose the permission model that matches the organization integration and trust design. The deployment mechanism does not make an unsafe template safe, and organization membership alone does not ensure every target is ready.

StackSet operation preferences control rollout behavior, including the number of accounts that can perform stack operations concurrently and how failures affect the operation. Region ordering and concurrency matter when the template touches shared services or when a baseline change could disrupt workloads. Start with a limited target set, observe stack events, and expand after confirming the change. A StackSet may report failures for individual stack instances even if the operation continues elsewhere, so inspect per-account and per-Region status.

### Put the controls together

A secure onboarding path has distinct layers. Account Factory or an approved Organizations workflow creates or enrolls the account. Organizational placement applies the intended SCP guardrails. StackSets deploys reusable infrastructure controls into chosen accounts and Regions. Account roles and identity policies grant administrators only the tasks they need. Monitoring checks whether the expected resources and settings remain present.

These layers solve different problems. An SCP limits the maximum authority. StackSets distributes resources. Control Tower coordinates a governed account environment. A configuration or audit service can inspect settings after deployment. Keeping these roles separate makes failures easier to diagnose. For example, an account can be within an SCP boundary yet still lack the logging resource because StackSet deployment failed. Conversely, a logging role can exist while an overly broad role policy violates the intended access design.

### Comparison

| Capability | Primary purpose | Operational evidence |
|---|---|---|
| AWS Control Tower Account Factory | Provision accounts in a governed landing zone | Account provisioning and organizational placement |
| AWS Organizations SCP | Bound maximum permissions for affected accounts | Policy attachment and evaluated authorization behavior |
| CloudFormation StackSets | Deploy templates to accounts and Regions | Stack instances and operation status |
| AWS Config or another audit control | Evaluate resource configuration against rules | Compliance evaluation results and history |

## How it works in practice

The logistics platform team defines a baseline template in version control. It creates only the resources the account needs, such as an AWS Config rule or an operations role with a narrow trust policy. The central administrators validate the template in a test organizational unit. They confirm that the target services are available in each selected Region and that execution roles or service-managed permissions are configured as required.

The team configures a StackSet with service-managed permissions and selects the organizational units that should receive the baseline. It enables automatic deployment only for the intended account lifecycle, then sets conservative operation preferences. A canary organizational unit with a small number of nonproduction accounts provides the first rollout. Operators inspect operation status and each stack instance, including failures, before adding production organizational units. When the template changes later, the same review and staged rollout process applies.

The account onboarding checklist separately attaches the approved SCP set. The security team verifies that the policies bound the maximum permissions without blocking required provisioning and recovery work. An administrator tests representative allowed and denied actions using the intended role. The team also verifies that the account's identity policies grant the operational permissions required to install and maintain the baseline. If a necessary action is denied, the response is to review the guardrail and role policy together, not to remove controls blindly.

A simplified rollout record can capture the intended controls:

```text
Account request approved
  -> Provision or enroll account in the correct organizational unit
  -> Confirm organization guardrails and required identity roles
  -> Deploy baseline StackSet to selected Regions
  -> Review every target stack instance and its status
  -> Confirm audit evidence before workload handoff
```

This is a sequence of checks, not a single AWS command. The exact APIs and console paths depend on whether Control Tower or a separate Organizations process owns account vending. Record that ownership so operators do not provision accounts through an ungoverned path. Keep the StackSet template revision, operation identifier, target list, exceptions, and completion result with the change record.

If a new account is not receiving the baseline, first verify organizational placement, StackSet target configuration, permission model, and operation history. Check whether automatic deployment applies to that organizational unit and whether the relevant Region is selected. If a stack instance failed, diagnose its event and permissions before retrying. Do not assume that a successful account creation means that every StackSet resource deployed successfully.

:::predict A StackSet baseline targets a new production OU in three Regions, and the first pilot operation shows failures in one Region while the others succeed. Should the team expand the rollout?
Pause expansion and inspect the failed account and Region instances. Confirm operation status, target role access, Region-specific service constraints, and the template inputs. Keep the pilot scope and approved policy unchanged while fixing the cause, then retry and verify the baseline in every required account and Region. A successful majority does not establish that the rollout is complete or that the failed cohort is safe to skip.
:::
```oca-lab
{
  "id": "awsdop-014-stackset-branch",
  "type": "branch",
  "title": "Control a regional baseline rollout",
  "start": "pilot-result",
  "nodes": {
    "pilot-result": {
      "prompt": "The pilot StackSet operation succeeds in two Regions and fails in the third for one account. What should the operator do next?",
      "choices": [
        {
          "label": "Add every production account because most instances succeeded.",
          "verdict": "avoid",
          "outcome": "The same unresolved failure can spread across the production OU.",
          "explain": "Partial success is not evidence that the full target scope is ready."
        },
        {
          "label": "Hold the rollout and inspect the failed account and Region instance.",
          "verdict": "best",
          "outcome": "The deployment remains limited to the known pilot scope.",
          "explain": "The failure may reveal a permission or regional constraint that affects later accounts.",
          "next": "scope-decision"
        }
      ]
    },
    "scope-decision": {
      "prompt": "The failed instance lacks an approved target role permission. After the role is corrected, what is the sound rollout decision?",
      "choices": [
        {
          "label": "Retry the pilot, verify all required Regions, then expand by a reviewed cohort.",
          "verdict": "best",
          "outcome": "Expansion follows verified baseline coverage and a recorded change.",
          "explain": "Small cohorts make failures visible before they affect the whole organization."
        },
        {
          "label": "Raise concurrency and ignore the failed instance.",
          "verdict": "avoid",
          "outcome": "The missing baseline remains while more accounts are exposed to the rollout.",
          "explain": "Concurrency does not fix a target role permission problem."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Treating an SCP as an allow policy.** It only bounds permissions; identity policies and other controls still determine access.
- **Assuming every new member account inherits deployed resources automatically.** Verify StackSet targets and automatic deployment settings.
- **Using self-managed and service-managed permissions interchangeably.** Select the model that fits the role and Organizations integration.
- **Deploying a baseline to every account at once.** Test in a limited organizational unit and review operation status.
- **Treating successful StackSet operation status as proof that all instances are healthy.** Inspect account and Region results.
- **Assuming Account Factory replaces access design.** Verify role trust, identity policies, network, logging, and workload ownership separately.
:::

:::exam-lens Exam focus
- Separate account provisioning, permission guardrails, and resource deployment responsibilities.
- Explain why an SCP does not grant permissions to a role.
- Select service-managed StackSets permissions when organization-integrated deployment is required.
- Use automatic deployment and operation preferences deliberately for organization-wide rollout.
- Verify target stack instances and failures after a multi-account operation.
:::

## Summary

- Govern account creation and organizational placement as part of onboarding.
- SCPs bound maximum permissions but do not grant access.
- StackSets distributes CloudFormation templates across accounts and Regions.
- Service-managed permissions integrate StackSets with AWS Organizations.
- Staged rollout and per-instance checks expose failures before workload handoff.
