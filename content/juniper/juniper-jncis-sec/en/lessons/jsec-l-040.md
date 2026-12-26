---
id: jsec-l-040
exam: juniper-jncis-sec
exam_version: Junos OS 24.4
objective_ids:
- jsec-sd-3
lang: en
title: Manage policy assignment and publication in Security Director
summary: Separate policy creation, scope assignment, device targeting, and deployment verification.
origin: ai-draft
sources:
- url: https://www.juniper.net/documentation/us/en/quick-start/security-director/sd-quick-start/topics/topic-map/id-step-2-up-and-running.html
  title: 'Step 2: Up and Running, Security Director Quick Start'
  checked: '2026-12-13'
  expect:
  - Assign Standard Policies to Domains
  - Publish and Update Policies on Devices
- url: https://www.juniper.net/documentation/us/en/software/nm-apps23.1/junos-space-security-director/topics/concept/junos-space-firewall-policy-overview.html
  title: Firewall Policies Overview, Junos Space Security Director
  checked: '2026-12-13'
  expect:
  - Device Policy
  - multiple group policies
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
A managed services team has a standard firewall policy for branch offices and a device-specific exception for a payment gateway. An engineer edits the standard rules during a change window and assumes the edit immediately reaches every firewall using the policy. The change lead needs to confirm scope, preserve the gateway exception, and publish the reviewed policy only to the intended branch group.
:::

## What you need to know

### A policy has definition and scope

Security Director separates creating a policy from making it active on a set of devices. For a standard firewall policy, an administrator creates the policy and its rules, assigns it to a domain, assigns devices, and then publishes and updates the policy on selected devices. This sequence gives the operator checkpoints to validate scope before changing device configuration. A saved policy object is not proof that a firewall has received it.

The quick start describes assigning a standard policy to a domain and notes that Security Director validates the assignment. A warning indicates that the proposed domain assignment needs attention. Do not ignore a validation warning merely to make the policy appear enabled. Check whether the domain is correct and whether another assignment or boundary explains the warning. Only one standard policy can be assigned at a time to a domain in this workflow, so resolve conflicts deliberately.

### Standard and device-specific policy use

Security Director documentation distinguishes a device policy, used for a unique firewall configuration per device, from group policies that can apply across devices. The product can associate a device with a device-specific policy and multiple group policies. This supports a shared baseline plus targeted rules, but policy order matters. In the documented policy ordering, rules applied before device-specific policies have priority and cannot be overridden by them. Rules applied after device-specific policies can be overridden by adding an overriding rule in the device-specific policy.

Use the shared policy for requirements that should remain consistent across the group. Reserve a device-specific policy for a justified difference, such as a gateway with a documented application path. Before publishing, determine how the device's assigned policies combine and which rules take precedence. A locally plausible exception can fail if a higher-priority shared rule already denies the traffic. Conversely, placing a mandatory baseline in a lower-priority position can allow an exception to weaken it.

### Publishing is an explicit operation

The quick start's workflow selects policies, opens the update action, chooses immediate execution or a later schedule, selects the target devices, and confirms publication. This is a separate operation from editing or assigning the policy. Treat the target list and schedule as a change boundary. Review the intended devices, expected impact, and maintenance window before confirmation. If the team has a formal approval system, Security Director's publish action does not replace that approval process.

After publication, inspect job status and verify the devices. A successful request submission is not the same as successful configuration on every target. Record which devices completed, which failed, and whether retries are safe. If only some devices succeed, keep the deployment record per device. Do not claim a group-wide change is complete while a target is pending or failed.

### Preserve ownership of rule bases

When a policy manages a rule base on a device, changing the managed scope can have consequences beyond the visible rule edit. Juniper's rule-base documentation warns that Security Director may delete policy configuration made out of band in a rule base that remains within its management scope. The same documentation explains that omitting a previously configured managed rule base in a modification workflow can result in removal of its rules on a later publish and update. This makes ownership and scope review essential when importing, editing, or narrowing a policy.

Before a change, identify the managed rule bases and whether local device changes are intentional. Import or reconcile existing configuration using the supported workflow, and preserve evidence of the intended result. Avoid using Security Director as if it were a passive viewer when it owns the security configuration. A later publish can enforce the manager's model and remove unmanaged differences.

## How it works in practice

For the branch rollout, the engineer opens Configure, Firewall Policy, Standard Policies and edits the shared policy. A second reviewer checks the rule order, address objects, and ticket. The engineer assigns the standard policy to the branch domain and resolves any validation warning before continuing. Then the engineer assigns only the approved branch devices. The payment gateway remains governed by its own documented exception and is not included in the branch target selection.

The operator selects the policy and chooses Update. In the update page, the operator selects Schedule at a later time for the approved window, checks the target list against the change record, and publishes. After confirmation, the team follows the job results for each firewall and verifies the effective configuration. If one branch firewall fails, the completion report says five of six succeeded and identifies the failed device. The owner investigates before retrying or declaring the change complete.

```text
Policy review sequence
1. Review rules and managed rule bases.
2. Assign policy to the intended domain.
3. Resolve domain validation warnings.
4. Assign the approved devices.
5. Select Update and confirm targets and timing.
6. Publish, inspect jobs, and verify device results.
```

The gateway exception is checked against policy precedence. Mandatory rules belong in the position that cannot be overridden by device-specific rules. A documented, approved exception can be placed where the policy model allows it to override lower-priority shared rules. The engineer tests the effective result against the intended traffic, rather than assuming that a rule's position in one screen describes its final precedence.

### Compare policy scopes

| Policy scope | Typical purpose | Review question |
|---|---|---|
| Standard or group policy | Common rules for a domain or device group | Are all assigned devices meant to share these rules? |
| Device-specific policy | Unique configuration for one device | Is the exception justified and correctly ordered? |
| Managed rule base | Configuration controlled through Security Director | Will publish remove out-of-band changes in this scope? |
| Published update | Deploys selected policy changes to devices | Are targets, timing, approvals, and job results recorded? |

:::predict The standard policy edit is saved, but the update job reports five branch devices successful and one failed; the payment gateway is also visible in the selector. What should the change lead report and do next?
Report a partial deployment with the five confirmed devices and identify the failed branch firewall. The saved definition is not proof of publication, and the gateway's visibility does not authorize adding it to this target set. Inspect the failed device's job and verify its effective configuration before deciding whether a retry is safe. Keep the gateway exception under its documented device-specific scope and check policy precedence separately. This account preserves the approved change boundary while distinguishing an incomplete job from an assignment or policy-definition problem.
:::

:::warning Common pitfalls
- **Assuming edit means deploy.** Use the explicit update and publish workflow.
- **Ignoring domain warnings.** Resolve assignment validation before treating a policy as active.
- **Selecting every visible device.** Match the deployment target list to the approved change scope.
- **Assuming device-specific rules always win.** Check the documented ordering of before and after policy groups.
- **Making out-of-band changes in a managed rule base.** Reconcile ownership because a later update can remove those changes.
- **Reporting success from job submission alone.** Verify results for every target device.
:::

:::exam-lens Exam focus
- Explain the difference between defining a policy, assigning it, and publishing it.
- Choose between shared group policy and device-specific policy scope.
- Predict the effect of policy ordering on override behavior.
- Identify why domain validation and target review are operational controls.
- Recognize the risk of out-of-band configuration in a managed rule base.
:::

## Summary

- Policy edits require deliberate domain and device assignment before publication.
- Security Director validates domain assignment and can warn about conflicts.
- Shared and device-specific policies can coexist, with documented precedence.
- Publishing selects devices and timing, then creates jobs whose results need review.
- Changes outside a managed rule base can be removed by a later update.
