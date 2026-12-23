---
id: saa-l-1.1c
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.1]
lang: en
title: "Multi-account security: Organizations, SCPs, Control Tower, Identity Center and federation"
summary: "Separate account guardrails from user access and verify inherited controls along an AWS Organizations hierarchy."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/organizations/latest/userguide/orgs_manage_policies_scps.html
    title: "AWS Organizations service control policies"
    checked: 2026-12-23
    expect: ["management account", "service control policies"]
  - url: https://docs.aws.amazon.com/organizations/latest/userguide/orgs_manage_policies_rcps.html
    title: "AWS Organizations resource control policies"
    checked: 2026-12-23
    expect: ["maximum available permissions", "never grants permissions"]
  - url: https://docs.aws.amazon.com/controltower/latest/userguide/how-controls-work.html
    title: "How AWS Control Tower controls work"
    checked: 2026-12-23
    expect: ["detective", "proactive", "cloudformation hooks"]
  - url: https://docs.aws.amazon.com/singlesignon/latest/userguide/permissionsetsconcept.html
    title: "Manage AWS accounts with IAM Identity Center permission sets"
    checked: 2026-12-23
    expect: ["permission set", "collection"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/organizations/list-policies-for-target.html
    title: "AWS CLI reference: list-policies-for-target"
    checked: 2026-12-23
    expect: ["attached directly", "service_control_policy"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Two acquired AWS accounts must follow the production guardrails
A company acquires a service that uses two AWS accounts. Production resources must enter the existing logging and access design. Developers need broader experimentation permissions in a dedicated sandbox. The auditor asks how to tell whether a restriction is inherited from an organizational unit, whether the right engineers have account access and whether a deployment was blocked or merely flagged.
:::

## Define account boundaries and responsibilities

AWS Organizations groups accounts into organizational units (OUs). Start with groups based on shared requirements, such as production and sandbox. An account separates resource ownership and creates a boundary for many service quotas and permissions. An OU groups accounts for common policy management. Keep separate accounts for responsibilities such as log archival and auditing when the organization needs distinct operators and stronger separation. Determine where account creation, policy changes and delegated administration take place.

Use AWS Control Tower when the team needs a managed landing-zone setup and repeatable account enrollment. Account Factory supports standardized account provisioning. Define which baseline resources, authorized roles and logging settings must exist before a team receives its account. When enrolling an existing account, compare its existing resources and configuration against the landing-zone requirements and verify their compatibility. Record the exact OU and guardrails before moving it. Some applications depend on a permission that is allowed in one OU and constrained in another, so test their documented paths first.

| Question | Mechanism | Evidence |
|---|---|---|
| What can a covered principal in this member account attempt at most? | Service control policy | Direct and inherited SCPs and a verified request using the intended principal |
| What permissions remain possible on a covered organization resource? | Resource control policy | Supported service scope and the resource-side guardrails |
| Which employees can start an account session with an assigned role? | IAM Identity Center permission set and assignment | Group membership, account assignment and successful expected login |
| Can a template-provisioned supported resource pass a baseline before creation? | Proactive Control Tower control | The CloudFormation provisioning result for the tested template |
| Do already deployed resources comply with a rule? | Detective control | A finding or compliance result with a recorded response owner |

## Separate the guardrail from the actual grant

An SCP limits the maximum possible permissions of affected principals in member accounts. It does not grant those permissions. For example, an Identity Center permission set can provide permission to describe EC2 instances while an OU policy constrains actions outside the approved deployment design. Users and roles in the Organizations management account are not affected by SCPs. Use carefully scoped practice identities in a member account to test the guardrail and keep the management account for required organizational work.

An RCP sets the maximum permissions available on supported resources in the organization. RCPs are a separate policy type for the resource side of access. Check the current list of supported services before relying on one. An RCP does not by itself grant access to an engineer. Review resource authorization changes along with the IAM policies that grant permissions and the applicable account-level controls. A copied policy with broad resource scope may affect applications the original change ticket did not list. Start with a sandbox OU and test the approved application path and a refused request.

IAM Identity Center permission sets are reusable sets of policies for access to assigned AWS accounts. Assign a specific business group to the intended accounts with the relevant permission set. For the acquisition, give the operational team its expected production read access separately from sandbox deployment. A successful single sign-on only proves the identity provider admits the user. Confirm that the assigned session is available for the intended account and that another account is outside the assignment. Check the identity provider's group synchronization and MFA health against the approved login procedure.

## Inspect direct and inherited policies during the move

The [Organizations AWS CLI reference](https://docs.aws.amazon.com/cli/latest/reference/organizations/list-policies-for-target.html#examples) includes a sample that retrieves SCPs directly attached to an account. This read-only version uses an illustrative member account ID and selects identifiers and names. Run it from an authorized organization administration session in a sandbox.

```bash
aws organizations list-policies-for-target \
  --target-id 111122223333 --filter SERVICE_CONTROL_POLICY \
  --query 'Policies[].{PolicyId:Id,Name:Name}' --output json
```

A direct list can be empty or contain only a baseline policy while more restrictions are inherited. Inspect the account's parent OU and each ancestor up to the organization root. Use the same command with the OU or root ID to inspect direct attachments at those levels. Read the applicable rules and conditions in each policy. An attached policy name alone does not demonstrate which operations it permits. Preserve the hierarchy, direct policy IDs and exact verified operations in the change record.

For example, the production OU permits a read-only audit workflow in an approved Region, and the sandbox OU has a different baseline. When moving the acquisition account, inspect which parent policies will change, then use an approved synthetic deployment or read to verify the result in that account. Compare the permissions set used by the user with the role session identity in the request record. If the operation is denied, keep both the IAM permission statement and the applicable organization policy reference with the review. Do not rely on reproduction from the management account to determine whether a member-account SCP applies.

## Choose a Control Tower behavior for the assurance requirement

Preventive controls restrict selected operations. Detective controls can identify deployed resources whose configuration violates a rule and give the team evidence to investigate. Proactive controls can check supported resource declarations before provisioning through CloudFormation. Verify how the specific selected control is implemented and which accounts and Regions it covers. If an engineer creates a resource through a different path, a proactive control for CloudFormation does not by itself validate that deployment path.

Log the account's first production deployment and verify that the expected central logging destination receives its record. Assign an owner to act on a detective result and an owner to approve a temporary exception. Rehearse how the team will return the account to the prior approved state if enrollment or an OU move changes needed permissions unexpectedly. An account with a correct label can still have drift or a missing group assignment. Close the ticket with the observed application behavior and account controls.

:::exam-lens Locate permission grants and organizational limits
Organizations provides the hierarchy. SCPs and RCPs set limits in their supported scope, Identity Center assigns users and groups to permission sets, and Control Tower supplies landing-zone controls. Check the inherited policy path and the actual account session before judging the resulting access.
:::

## Record the move as a change

Take the account inventory before the move and record the policy attachments on both OU paths. Ask the workload owner to run a read-only production check and its normal test deployment in the appropriate testing account. The application owner can identify a failure caused by the new guardrail before other accounts follow the same route.
