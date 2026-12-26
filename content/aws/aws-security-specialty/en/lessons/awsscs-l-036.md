---
id: awsscs-l-036
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-governance-6.1
lang: en
title: Provision accounts with tested organization guardrails
summary: Apply account vending, organization policies, and trusted service integrations
  without breaking required operations.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/organizations/latest/userguide/orgs_manage_accounts_create.html
  title: Creating a member account in an organization with AWS Organizations (AWS)
  checked: '2026-12-13'
  expect:
  - OrganizationAccountAccessRole
  - Member accounts can only be created in the root
  - Policies attached to the root immediately apply
- url: https://docs.aws.amazon.com/organizations/latest/userguide/orgs_manage_policies_scps.html
  title: Service control policies (SCPs) (AWS)
  checked: '2026-12-13'
  expect:
  - do not grant permissions
  - maximum available permissions
  - thoroughly testing the impact
- url: https://docs.aws.amazon.com/organizations/latest/userguide/orgs_integrate_services.html
  title: Using AWS Organizations with other AWS services (AWS)
  checked: '2026-12-13'
  expect:
  - trusted access
  - service-linked role
  - using only the trusted service's console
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
A logistics company is opening a new production account for a shipment-tracking service. The platform team needs a repeatable account baseline, the security team requires organization-level visibility, and the service team needs enough access to deploy. A rushed SCP rollout previously blocked a deployment role from reading a required configuration value, so the new account must be provisioned and tested with its inherited controls in view.
:::

## What you need to know

### The account creation path

AWS Organizations can create member accounts from the management account. AWS automatically creates the `OrganizationAccountAccessRole` in a new account unless a different role name is specified. This role enables users and roles in the management account to exercise administrative control in the member account, subject to applicable SCPs. The account is created in the organization root first and can then be moved into an OU.

Policies attached to the root immediately apply to the new member account. That makes account placement and inherited policy review part of provisioning, not a later cleanup task. If the organization is managed by AWS Control Tower, AWS recommends creating member accounts through Account Factory or Control Tower APIs. Creating an account directly with Organizations does not automatically enroll it in Control Tower.

Account vending is the process of turning an approved request into a configured account. A request identifies owner, purpose, environment, data classification, cost center, and service dependencies. A template standardizes contacts, baseline roles, tags, logging, and OU placement. Record exceptions with an owner and review date.

### Guardrails are ceilings, not grants

An SCP defines the maximum actions available to IAM users and roles in member accounts. It cannot grant an action. A deployment role needs an IAM policy that allows its deployment tasks, and the organization's SCPs must leave those actions available. If a parent OU blocks an action, an account-level administrator cannot restore it with an identity policy granting broad access.

This means troubleshooting needs both policy layers. An access denied event may come from an identity policy, resource policy, permissions boundary, session policy, or organization restriction. Inspect the action, principal, account, and policy path. Do not respond by attaching AdministratorAccess until you know which layer is responsible. An SCP is an organization-wide boundary, not a substitute for application-role design.

For deny-list designs, a policy can explicitly deny actions that must remain prohibited. For allow-list designs, allowed actions must be present in the applicable policy path. In either model, inspect the combined effect at root, parent OUs, child OUs, and account. A deny inherited from above cannot be canceled by a more permissive child policy. Keep management-account behavior separate in the analysis because SCPs do not affect its identities.

### Trusted access and delegated administration

Trusted access allows a supported AWS service to perform documented tasks in an organization and its accounts on the organization's behalf. The service may create service-linked roles as needed. This is a service integration, not a grant of arbitrary access to every service user. The integrated service's permissions and documentation define its operations.

When available, enable or disable trusted access through the integrated service's console, CLI, or API. That service-specific path can initialize or clean up resources. Disabling trusted access directly in Organizations can prevent operations on new accounts and stop some aggregation, while leaving historical configuration or resources behind. Understand the effects before changing an integration during incident response or service retirement.

A delegated administrator is a member account assigned to administer a supported service for the organization. This separates service administration from the management account. It does not remove the need for tightly scoped IAM permissions, audit logs, or a tested recovery path. Confirm service support and required prerequisites before making a security account the delegated administrator.

### Compare controls and provisioning components

| Component | Purpose | Does not do |
|---|---|---|
| Account Factory | Provision and enroll accounts using configured templates | Replace review of workload-specific access needs |
| SCP | Set maximum permissions for member-account identities | Grant IAM users or roles permissions |
| IAM policy | Grant identity permissions within its scope | Override an applicable SCP restriction |
| Trusted access | Let a supported service perform documented organization tasks | Make all service users administrators |
| Delegated administrator | Assign a member account to administer a supported service | Become the organization's management account |

## How it works in practice

The logistics platform team submits an account request. The security architect checks that the organization uses all features, confirms the production OU and its current policies, and verifies that the requested service integrations are approved. The account template supplies standard contact details, owner tags, baseline roles, and the intended OU. An approved exception, such as temporary access to an additional region, is recorded separately with an expiration and accountable owner.

Before provisioning, the team lists expected operations: application deployment, reading a parameter, writing logs, and assuming the incident-response role. It identifies the IAM permissions required for each role and compares them with the effective organization guardrails. The team tests the relevant policies in a pilot account. For a broad SCP change, AWS recommends using a test OU or moving accounts in small numbers and checking service usage before expanding.

For a Control Tower organization, the cloud administrator uses Account Factory to create the account. The account is provisioned under the organization root and then associated with the configured OU through the Control Tower workflow. The new account receives the governance controls configured by the landing zone. The team checks the Control Tower dashboard for the account and for enabled preventive and detective controls.

For an organization using Organizations directly, an authorized administrator creates the account from the management account and records the generated access role. The account initially inherits root policies, then the administrator moves it to the target OU. The team checks the CloudTrail event and confirms the account appears in the organization. Moving an account does not eliminate the need to test access and integrations after inherited policies change.

A policy review table can capture the intended permission path:

| Role | Required grant | Organization check | Test evidence |
|---|---|---|---|
| Deployment role | Update approved application resources | No inherited deny on required APIs | Pipeline deploy in pilot account |
| Runtime role | Read named configuration and write logs | Logging actions remain available | Application health and central log arrival |
| Incident role | Read evidence and isolate workload resources | Emergency actions are not unintentionally blocked | Controlled tabletop exercise |

After account creation, validate central visibility. Configure the supported security service using its own onboarding flow, enable trusted access if required, and designate the delegated administrator if supported. Check service-linked role creation and service status in member accounts. Document the integration's owner and the vendor-documented removal process. Avoid manually removing generated roles as a shortcut; first understand which integration owns them.

Finally, test with representative identities. Confirm that the deployment role can perform the intended limited action and cannot cross its intended boundary. Confirm that the incident role remains usable and that required logs reach the central account. Review denied calls for an unexpected inherited control. Keep the approved template, policy version, test results, and account owner together so later investigators can determine what was intended at creation time.

:::predict A new production account inherits an SCP that previously blocked a deployment role from reading a required configuration value. What belongs in the rollout gate?
Review inherited policies and required IAM grants, then test the account baseline and deployment role in the target organizational unit before workload launch.
:::

:::warning Common pitfalls
- Assuming a new account starts without organization restrictions misses policies attached to the root. Review the inherited path before creating it.
- Creating an account through Organizations in a Control Tower environment can leave it unenrolled. Use Account Factory or the supported Control Tower API.
- Adding a broad IAM allow does not overcome an SCP restriction. Identify and adjust the correct policy layer through review.
- Removing FullAWSAccess without replacing it in an allow-list design can block all member-account actions. Model the complete policy path before attachment.
- Disabling trusted access directly through Organizations may bypass service cleanup. Use the service's own disable workflow when available.
- Treating a green account-provisioning result as proof of readiness misses logging and operational failures. Test workload, security, and recovery paths.
:::

:::exam-lens Exam focus
- Choose a central account-provisioning workflow that matches the organization governance model.
- Predict the effect of inherited root and OU policies on a new member account.
- Diagnose the difference between missing IAM grants and an SCP restriction.
- Explain what trusted access and service-linked roles permit at a high level.
- Plan a safe rollout that tests organization policies before broad attachment.
:::

## Summary

- Member accounts are created in the organization root and can then be moved to OUs.
- Root policies apply immediately, so check inherited controls during provisioning.
- Use Account Factory or Control Tower APIs in a Control Tower-managed organization.
- SCPs limit member-account permissions and never supply the grants a role needs.
- Trusted access enables a documented service integration that can create service-linked roles.
- Prefer the integrated service's own workflow when enabling or disabling trusted access.
- Validate account access, logging, security integration, and recovery before declaring the account ready.
