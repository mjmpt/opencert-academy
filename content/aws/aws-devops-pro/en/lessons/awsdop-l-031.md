---
id: awsdop-l-031
exam: aws-devops-pro
exam_version: DOP-C02
objective_ids:
- awsdop-5-2
lang: en
title: Respond to events with controlled infrastructure changes
summary: Use event context, scoped permissions, and bounded Automation to change infrastructure safely.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/devops-engineer-professional-02/devops-engineer-professional-02-domain5.html
  title: DOP-C02 Domain 5 task statements
  checked: '2026-12-13'
  expect:
  - Implement configuration changes in response to events
- url: https://docs.aws.amazon.com/systems-manager/latest/userguide/automation-troubleshooting.html
  title: Troubleshooting Systems Manager Automation
  checked: '2026-12-13'
  expect:
  - get-automation-execution
  - FailureMessage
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
A regional payments team receives an alert that a worker fleet has exhausted its approved disk threshold. The service owner permits a narrowly scoped remediation that expands a data volume and records the action. The existing response script sometimes runs twice and occasionally targets the wrong environment, so the team needs a controlled event path with visible execution evidence.
:::

## What you need to know

### Translate an event into an approved change
An event-driven response has three separate parts: detection, decision, and action. A metric alarm or service event supplies evidence that a condition occurred. A rule or workflow decides whether that event matches a response policy. An action changes a resource or creates work for an operator. Keeping those roles distinct helps diagnose both missed responses and unwanted changes.

For AWS operations, Amazon EventBridge can match events and route them to targets. AWS Systems Manager Automation runs runbooks that coordinate API calls and operational steps. Run Command is suited to commands on managed nodes. Lambda can implement application-specific logic, while an Automation runbook can make a sequence of service operations auditable. Select the least complex mechanism that satisfies the procedure, permissions, and rollback needs.

Do not treat every event as authorization to mutate production. Match stable fields such as account, Region, resource type, and approved tags. Reject events without a resource identifier or environment label. For high impact changes, route the event to an OpsItem or approval workflow first. An automated action should have a defined scope, a maximum target count, and a way to stop future invocations.

### Make execution safe to repeat
Event delivery and operational workflows can produce retries. Design the action so that a repeated invocation either observes the desired state or exits without causing additional harm. A volume expansion workflow should read the current volume size and requested target, then change only a volume that is smaller than the approved target. It should not shrink a volume or infer a target from untrusted event text.

Use explicit runbook parameters instead of embedding resource identifiers in scripts. Validate the resource and its tags before calling a modifying API. An Automation execution role should permit only the required reads and the exact operation on eligible resources. The principal that starts the execution and the role assumed by Automation are separate permission checks. A successful start does not prove that later steps have the required access.

Event patterns should be narrow and tested against both expected and near-miss events. For example, an alarm transition into ALARM can be distinguished from OK and INSUFFICIENT_DATA. Missing data should not be treated as proof that a resource is unhealthy. A rule should avoid triggering destructive action on an unverified signal.

### Compare response mechanisms

| Mechanism | Good fit | Operational control |
|---|---|---|
| EventBridge to SNS | Notify a team about a state change | Human decides whether to act |
| EventBridge to Systems Manager Automation | Repeatable multi-step AWS resource change | Runbook inputs, execution role, step history |
| CloudWatch alarm EC2 action | Specific supported EC2 stop, reboot, terminate, or recover action | Alarm threshold and supported instance action |
| Lambda target | Custom decision logic or integration | Function code, role, retries, and idempotency |

A direct alarm action is not interchangeable with a remediation workflow. It is useful for a clearly defined EC2 action, but it does not provide arbitrary sequencing. If the response must inspect tags, open a record, and then modify a resource, use an orchestration path that can represent those steps.

## How it works in practice

A platform team implements a controlled response for approved development instances with a high storage utilization alarm. First, the alarm publishes state changes. The EventBridge rule matches the intended alarm and account. Its target starts a version-controlled Automation runbook with the instance ID and an approved target size. The runbook validates that the resource is in the development account, has the expected ownership tag, and has a volume below the requested size.

A safe runbook sequence is conceptually:

```text
1. Read the instance and attached volume metadata.
2. Assert account, Region, environment tag, and volume identity.
3. Compare current capacity with the approved target.
4. If current capacity is lower, request the increase.
5. Wait for the volume modification state to settle.
6. Record the execution result and notify the service owner.
```

The sequence is a design sketch, not a paste-ready runbook. The exact Automation action schemas and API parameters must match the selected AWS document and service API. Keep the approved target in a validated parameter or controlled configuration, not in an arbitrary event description. Give the runbook an execution role and restrict its trust policy to the Systems Manager service as documented for the deployment.

Before enabling the production rule, replay representative event examples in a test account. Include an event from the wrong account, one without an instance ID, an OK transition, and a repeated ALARM transition. Verify that only the intended case reaches the modifying step. Use a harmless test resource to confirm the role can read metadata but cannot modify an unrelated resource.

Set an execution concurrency limit appropriate to the fleet and define what happens when the same resource already has an active execution. Monitor Automation execution status and preserve the execution identifier in the incident record. A useful record includes the original event, rule name, target parameters, runbook version, execution ID, step outputs, and final resource state. This lets a responder separate a bad event match from a permission error or service API failure.

### Change and rollback boundaries
Some operations are naturally monotonic, such as increasing a supported volume size, while others can interrupt service or remove data. The response design must state what can be undone. If a rollback requires a separate operation, test it before production use. Avoid automatic rollback that simply repeats a failed change without understanding its partial effects.

Use a dry-run or preview step where the service supports one. Where it does not, first perform read-only checks and constrain the eligible targets. A runbook should stop when assumptions fail, rather than trying increasingly broad actions. For an event that indicates a production outage, an OpsItem with diagnostics may be safer than an immediate infrastructure mutation.

:::predict The disk alert includes the approved account, Region, environment tag, and volume identifier, but the delivery log shows the same event twice. What should the response workflow do before expanding storage?
Validate the resource against the allowlist and use an idempotency key or execution record so the duplicate cannot repeat the change; then record the outcome.
:::

:::warning Common pitfalls
- **Matching only on a broad event source.** Add account, Region, resource, and state conditions so unrelated events do not invoke the target.
- **Assuming the starter role performs every step.** Check both permission to start Automation and the execution role's permissions.
- **Trusting event text as an operation parameter.** Validate resource IDs and approved values against controlled sources.
- **Ignoring repeat delivery.** Make the operation idempotent and guard against duplicate concurrent executions.
- **Using a destructive response for missing telemetry.** Treat missing data distinctly and require positive evidence before high impact actions.
- **Skipping an audit trail.** Save the event and Automation execution details with the incident record.
:::

:::exam-lens Exam focus
- Separate event detection, matching, and remediation action.
- Choose Automation when a response needs an auditable sequence of AWS operations.
- Restrict runbook inputs and the permissions of the assumed execution role.
- Design responses to tolerate retries without repeating harmful changes.
:::

## Summary

- EventBridge routes matching events; a target performs or coordinates the response.
- Systems Manager Automation provides ordered, inspectable runbook steps.
- Validate resource identity and environment before changing infrastructure.
- Keep permissions narrow and design for duplicate invocations.
- Preserve event and execution evidence for incident review.
