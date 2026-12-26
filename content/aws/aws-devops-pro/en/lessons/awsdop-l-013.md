---
id: awsdop-l-013
exam: aws-devops-pro
exam_version: DOP-C02
objective_ids:
- awsdop-2-1
lang: en
title: Detect and reconcile infrastructure drift
summary: Use CloudFormation drift detection and controlled updates to keep deployed resources aligned with reusable
  infrastructure definitions.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/using-cfn-stack-drift.html
  title: Detect unmanaged configuration changes to stacks and resources with drift detection (AWS CloudFormation)
  checked: '2026-12-13'
  expect:
  - Detect unmanaged configuration changes to stacks and resources with drift detection
  - IN_SYNC
  - NOT_CHECKED
- url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/using-cfn-updating-stacks.html
  title: Update stacks directly (AWS CloudFormation)
  checked: '2026-12-13'
  expect:
  - Update stacks directly
  - Monitor stack progress
- url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/using-cfn-updating-stacks-changesets.html
  title: Update CloudFormation stacks using change sets (AWS CloudFormation)
  checked: '2026-12-13'
  expect:
  - change sets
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
A regional healthcare software provider uses CloudFormation stacks for application databases and network controls. After an urgent console edit, an audit finds that a database setting differs from the template, and the next routine update could overwrite it. The platform team needs to identify observable drift, decide whether to retain the edit, and make the approved result repeatable.
:::

## What you need to know

### Desired state and observed state

A CloudFormation template describes the resources and properties that CloudFormation manages. A stack records the deployed resources associated with that template. Drift detection compares supported properties in the stack with their current values and reports whether the observed configuration matches the expected configuration. This gives an operator a scoped way to investigate changes made outside the normal deployment process.

Drift detection is not a complete security audit or an inventory of every property in an AWS service. CloudFormation can only compare resource types and properties that support drift detection. A resource may be `NOT_CHECKED` when it is not supported or cannot be evaluated. A stack reported as `IN_SYNC` means the checked properties match the expected template values. It does not prove that every service setting, dependent resource, or business requirement is correct. Treat the status as evidence with a defined scope.

A drift result also does not tell you why a difference exists. The change could be an approved emergency repair, an operator error, an automated process outside the stack, or an incomplete template. Before changing anything, identify the affected resource and property, compare the observed value with the template, and find the change record or incident that explains it. This prevents a well-intentioned update from undoing a required operational fix.

### Reconcile before updating

When an out-of-band change is valid, update the template or the owning automation so that future deployments preserve the intended value. If it is invalid, use a reviewed stack update to restore the declared configuration. In either case, inspect the proposed impact. A property change can modify a resource in place, require replacement, or cause dependent resources to change. The effect depends on the resource type and property, so use the resource documentation and the stack update preview rather than guessing from the template diff.

A change set records proposed actions for a stack update before those actions are executed. Review additions, modifications, removals, and replacements. Check whether a replacement could interrupt a service, discard data, or change a resource identifier that other systems depend on. A change set is not a transaction guarantee: the stack can still encounter an error during execution, and the environment can change after the preview. Keep the approved template version and the executed update associated with the ticket.

### Reusable configuration and ownership

A reusable template or module only improves operations when ownership is clear. Establish which stack owns each resource, who may update it, and how emergency changes return to the source repository. Avoid managing the same resource independently in two stacks or in both a stack and a separate automation tool. Multiple controllers can overwrite one another or produce misleading drift results.

Drift detection is most useful when run as a deliberate control. Teams can schedule checks for important stacks or run a check after a suspected console edit. A detected difference should create a review task with the stack name, logical resource, property, observed value, and intended resolution. Do not copy sensitive values into broadly visible tickets. Use role-based access and approved evidence storage for details that might expose credentials or regulated data.

### Comparison

| Method | What it tells you | Good use |
|---|---|---|
| Template code review | What the proposed source change says | Review intent before deployment |
| Drift detection | Whether supported live properties differ from the stack template | Investigate out-of-band changes |
| Change set | Which stack actions an update proposes | Review update impact before execution |
| Service inventory or audit | Broader configuration evidence, depending on the tool | Check controls beyond stack-managed properties |

## How it works in practice

A platform operator receives a ticket about an altered database backup window. The operator first identifies the stack and confirms that the intended template is the version currently deployed. In the CloudFormation console, the operator opens the stack, chooses **Drift detection**, and waits for the detection operation to finish. The stack and resource drift status show which supported properties match or differ. The operator records the logical resource and the exact property, then checks the incident record before deciding whether the console change should remain.

For an approved change, update the source template and review it in version control. Generate a change set using the intended stack and template. In the console, choose the stack update workflow and review the change set details. Check replacement indicators and the affected resource properties. In a controlled CLI workflow, the operations follow this shape:

```sh
aws cloudformation detect-stack-drift --stack-name production-data
aws cloudformation describe-stack-drift-detection-status \
  --stack-drift-detection-id DETECTION_ID
aws cloudformation describe-stack-resource-drifts \
  --stack-name production-data
```

The detection identifier comes from the first command's response. The operator polls the status until detection completes, then interprets the returned resource drift details. The identifiers above are placeholders. Run these commands with an approved AWS CLI profile and the permissions required for the stack. Do not paste credentials into a shell command or ticket.

After editing the template, create a change set with a unique name and the selected template input. Review it before execution. If its result includes a replacement of a stateful resource, stop and confirm the migration or data-retention plan with the service owner. If the proposed actions match the approved ticket, execute the change set and monitor stack events until the update reaches a terminal state. If execution fails or rolls back, inspect the events and address the reported cause before preparing another reviewed update.

For a resource that cannot be checked for drift, use another approved control such as service configuration history or a compliance rule. Record the limitation instead of interpreting `NOT_CHECKED` as either compliant or noncompliant. Confirm that the alternative source observes the specific property under review. This distinction keeps a narrow CloudFormation result from being presented as a broad assurance claim.

:::predict An urgent console edit changed a database property, and drift detection reports the resource as modified before a routine stack update. What should the owner establish first?
Determine why the edit was made and whether the changed property is observable and managed by CloudFormation. Compare the live value with the template and change record, then consult the service owner before choosing the desired state. If the change was an approved emergency correction, update the template and review its change set. If it was accidental, plan a controlled reconciliation. Do not execute an update simply to make the drift report disappear.
:::

:::warning Common pitfalls
- **Treating `IN_SYNC` as proof that the whole service is compliant.** It only covers properties CloudFormation checked for that stack.
- **Assuming `NOT_CHECKED` means no drift.** Confirm resource-type support and choose another source for that property.
- **Restoring the template value before investigating an emergency edit.** Establish the change's purpose and owner first.
- **Reviewing only the template diff.** Inspect the change set for replacement and dependent-resource effects.
- **Running two independent controllers against one resource.** Assign a single lifecycle owner and document exceptions.
- **Executing a change set long after approval.** Recheck the target stack and ticket when the environment may have changed.
:::

:::exam-lens Exam focus
- Distinguish declared template values from observed resource configuration.
- Explain what drift detection can and cannot establish.
- Choose a change set when proposed update actions need review.
- Evaluate replacement and service impact before executing a stack update.
- Route unsupported drift checks to a suitable complementary control.
:::

## Summary

- Drift detection compares supported live properties with expected stack configuration.
- Status results have a defined scope and do not replace a broader audit.
- Investigate why drift exists before reconciling the template and resource.
- Change sets expose proposed stack actions for review before execution.
- Monitor update events and preserve the ticket, template revision, and result together.
