---
id: soa-l-3.1
exam: soa-c03
exam_version: "exam guide revision history lists 1.0 (2025-09-30), 1.1 (2026-06-01), 1.2 (2026-10-29)"
objective_ids: [soa-3.1]
lang: en
title: "Provisioning and changing resources with CloudFormation stacks"
summary: "Templates, stacks, change sets and drift detection, and how to change infrastructure through reviewed changes instead of console edits."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/Welcome.html
    title: "What is AWS CloudFormation"
    checked: 2026-12-08
    expect: ["stack", "template"]
  - url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/using-cfn-updating-stacks-changesets.html
    title: "Updating stacks using change sets"
    checked: 2026-12-08
    expect: ["change set", "preview"]
  - url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/using-cfn-stack-drift.html
    title: "Detecting unmanaged configuration changes to stacks and resources"
    checked: 2026-12-08
    expect: ["drift detection", "drift"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
The payments team has a test environment that was built by hand two years ago. Nobody can say which security group rules were added by a developer during an incident, and a new engineer cannot rebuild the environment from documentation. The change ticket asks you to bring the environment under AWS CloudFormation, so that every future change is a reviewed template change, and to find out what has already drifted from the code.
:::

## What you need to know

### Templates and stacks

A **template** is a file, in JSON or YAML, that describes AWS resources and the values that connect them. A **stack** is the set of resources that CloudFormation creates from one template. You create, update and delete stacks, and CloudFormation carries out the changes in the right order, based on the dependencies it reads from the template.

The stack is the unit of ownership. Resources created by a stack carry the stack's name in their history, and deleting the stack deletes the resources it created. This is useful for a test environment and dangerous for a production database. Use deletion policies and stack policies to protect stateful resources, and review them before a delete.

Templates should contain parameters for values that change between environments, such as the instance size or the VPC ID. Hard-coded values make a template work once. Parameters make it work in test, staging and production.

### Change sets

Updating a stack by editing the template and running an update immediately can replace or delete resources that you did not intend to touch. A **change set** solves this. A change set is a preview of the update. It shows which resources will be added, modified, replaced or removed, and it does not change anything until you execute it.

The documentation describes change sets as a way to preview the update before applying it. Use change sets for every production update, and attach the change set output to the change ticket. A replacement is the risk to read first, because a replaced database or a replaced load balancer can mean downtime or new endpoints.

### Drift detection

**Drift** happens when a resource in a stack is changed outside CloudFormation, for example by a console edit. The stack still describes the old configuration, so the template no longer matches reality. **Drift detection** compares the actual configuration of the stack's resources with the configuration that CloudFormation expects. The result shows which resources are in sync and which have drifted, with the property that differs.

Drift detection does not fix anything. It reports. Before you update a drifted stack, decide whether the manual change is right, and put it into the template. If it is wrong, the next stack update will overwrite it, and that is usually the goal. Run drift detection on a schedule, not only during an incident.

### Comparing ways to change infrastructure

| Method | Repeatable | Preview before change | Audit trail |
|---|---|---|---|
| Console edit | No | No | Only the console log |
| CloudFormation stack update | Yes | Yes, with a change set | Template history and events |
| Custom scripts with the CLI | Depends on the script | Only if the script adds it | Depends on the logs |

## How it works in practice

The team imports the test environment into a new stack, then checks drift.

1. Write the template for the security group and the instances, with a parameter for the VPC ID.
2. Create the stack from the template, with the parameter values for the test environment.
3. Run drift detection on the stack, and read the result for each resource.
4. For any drifted resource, decide whether the manual change is kept. If it is kept, edit the template to match, and update the stack through a change set.

With the AWS CLI v2:

```bash
aws cloudformation create-stack \
  --stack-name payments-test \
  --template-body file://payments-test.yaml \
  --parameters ParameterKey=VpcId,ParameterValue=vpc-0a1b2c3d4e5f67890

aws cloudformation detect-stack-drift --stack-name payments-test

# Use the StackDriftDetectionId from the previous output
aws cloudformation describe-stack-drift-detection-status \
  --stack-drift-detection-id DRIFT-DETECTION-ID

aws cloudformation describe-stack-resource-drifts \
  --stack-name payments-test \
  --stack-resource-drift-status-filters MODIFIED DELETED
```

The last command lists the resources whose configuration changed outside the stack. Read the property differences in the output. A security group rule added by hand appears as a modified resource.

To apply a reviewed change, create a change set, read it, then execute it:

```bash
aws cloudformation create-change-set \
  --stack-name payments-test \
  --change-set-name close-port-8080 \
  --template-body file://payments-test.yaml \
  --parameters ParameterKey=VpcId,ParameterValue=vpc-0a1b2c3d4e5f67890 \
  --change-set-type UPDATE

aws cloudformation describe-change-set \
  --stack-name payments-test \
  --change-set-name close-port-8080

aws cloudformation execute-change-set \
  --stack-name payments-test \
  --change-set-name close-port-8080
```

Review the `describe-change-set` output before the execute command. If it shows a replacement you did not expect, do not execute. Change the template, create a new change set, and read it again.

### The template as the record

A template is also documentation. When a new engineer asks how the test environment is built, the answer is the template and its parameter file, not a list of console steps that nobody updated. The template states the resources, their relationships and the values they use. Because the template lives in version control, every change has an author, a reason and a review. The stack events show what CloudFormation did with each change, and together these records answer the questions an auditor or an incident review will ask.

This is why the team should not treat a template as a one-time export. Each resource the team changes should go back into the template, and the template should be the only route for a change. If a change must be made in an emergency, the team records it, then brings it into the template through a change set before the next normal update, so the stack and the code agree again.


## Investigating drift without losing the reason for it

The payments test stack reports drift on a security group and a subnet route table. The stack template allows HTTPS from the test application range. The live security group also contains a temporary rule added during an outage, while the route table differs because a network engineer corrected a stale next hop. The first explanation is that both changes are unauthorized. The second is that one is emergency access and the other is a deliberate correction not yet recorded in the template. Drift detection identifies differences from expected properties; it does not establish intent or decide whether a change is safe.

Review the change ticket, CloudTrail event history, resource properties, and owner confirmation for each difference. The outage ticket confirms who added the temporary rule and when, but it has no expiry or removal record. The network change record identifies the intended route and the approved destination. This evidence supports different resolutions. Remove the temporary rule through a reviewed template change or an approved controlled remediation. Update the template for the route correction, then use a change set to preview the update. A single blanket rollback would erase a valid correction. A blanket template update would preserve emergency access that has no continuing justification.

Before execution, inspect whether the change set proposes replacement of a stateful or connected resource. If the preview differs from the intended update, stop and revise the template. After execution, run drift detection again and compare the affected properties. The stack is the managed collection, but not every resource property is necessarily drift-detectable. Record limitations and verify critical settings directly. That gives the next operator a clearer trail than a simple “stack green” status.

:::predict Drift shows an outage security rule with no expiry and a route correction backed by an approved network ticket. What is the appropriate resolution?
Handle each difference according to its evidence: remove or formally constrain the temporary rule, and encode the approved route correction in the template after reviewing a change set. Drift reports differences, not intent, so a blanket revert or blanket adoption would be unjustified.
:::

```oca-lab
{
  "id": "soa-c03-l31-drift-resolution",
  "type": "branch",
  "title": "Review two CloudFormation drift findings",
  "prompt": "Use the audit trail and change set evidence to choose safe stack administration steps.",
  "start": "classify-drift",
  "nodes": {
    "classify-drift": {
      "prompt": "Drift detection finds a temporary security rule from an outage ticket with no expiry and a route correction in an approved network ticket. What should the stack owner do?",
      "choices": [
        {"label": "Treat both as unapproved and revert every live property to the current template immediately.", "verdict": "avoid", "outcome": "The approved route correction would be discarded", "explain": "The network ticket documents an approved route change. Drift detection reports difference, so each property needs intent review."},
        {"label": "Resolve the temporary rule separately and encode the approved route correction in the template for a reviewed update.", "next": "preview-update", "verdict": "best", "outcome": "Each drift item follows its own evidence", "explain": "The outage rule lacks continuing approval, while the route correction has a valid record. Separate handling preserves the supported network change."}
      ]
    },
    "preview-update": {
      "prompt": "The template now contains the approved route, and the change set proposes a subnet replacement that the ticket did not request. What should happen next?",
      "choices": [
        {"label": "Stop execution, inspect the template and dependencies, and create a corrected change set that matches the approved route update.", "verdict": "best", "outcome": "An unexpected replacement is prevented", "explain": "The preview conflicts with the ticket and could disrupt dependent resources. Correct and review the proposed change before execution."},
        {"label": "Execute the change set because the route itself has an approved ticket, then inspect the replacement afterward.", "verdict": "avoid", "outcome": "The preview warning is ignored", "explain": "Approval of the route does not approve an unrelated subnet replacement. The change set must be corrected before execution."}
      ]
    }
  }
}
```

:::warning Common pitfalls
1. **Console edits on a stack.** The next update silently reverts them, or drift grows. Make changes in the template only.
2. **Executing without reading the change set.** A replacement can recreate a database. Read the change set before executing.
3. **Drift check only during incidents.** Drift builds up over months. Schedule the check.
4. **Deleting a stack with stateful resources.** Deleting the stack can delete the data. Protect stateful resources with policies before any delete.
5. **Hard-coded values.** A template with fixed IDs works once. Use parameters for environment-specific values.
:::

:::exam-lens Exam focus
- Create a stack from a template with parameters, and explain the stack as the unit of ownership.
- Use a change set to preview an update, and identify a replacement before it happens.
- Run drift detection and interpret the results for modified and deleted resources.
- Decide whether a drifted configuration should be kept in the template or reverted.
- Explain why production changes should go through templates and change sets.
:::

## Summary

- A template describes resources. A stack is the set of resources created from it.
- Use parameters so one template works in several environments.
- A change set previews an update, including replacements, before it is executed.
- Drift detection reports changes made outside the stack. It does not fix them.
- Decide for each drifted resource whether to keep the change in the template or revert it.
- Protect stateful resources before deleting a stack.
