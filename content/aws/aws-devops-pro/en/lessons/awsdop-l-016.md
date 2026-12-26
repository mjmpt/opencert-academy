---
id: awsdop-l-016
exam: aws-devops-pro
exam_version: DOP-C02
objective_ids:
- awsdop-2-3
lang: en
title: Orchestrating safe operations at fleet scale
summary: Build staged, observable automation that handles partial failure across accounts, Regions, and managed
  nodes.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/devops-engineer-professional-02/devops-engineer-professional-02-domain2.html
  title: 'Content Domain 2: Configuration Management and IaC'
  checked: '2026-12-13'
  expect:
  - Developing AWS Lambda function automations for complex scenarios
- url: https://docs.aws.amazon.com/systems-manager/latest/userguide/systems-manager-state.html
  title: AWS Systems Manager State Manager
  checked: '2026-12-13'
  expect:
  - State Manager supports targeting AWS resources by using tags
- url: https://docs.aws.amazon.com/systems-manager/latest/userguide/systems-manager-inventory.html
  title: AWS Systems Manager Inventory
  checked: '2026-12-13'
  expect:
  - configure and view inventory data from multiple AWS Regions and AWS accounts by using Amazon Athena
- url: https://docs.aws.amazon.com/systems-manager/latest/userguide/patch-manager.html
  title: AWS Systems Manager Patch Manager
  checked: '2026-12-13'
  expect:
  - You can scan instances to see only a report of missing patches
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
A logistics company runs a dispatch service on EC2 in three AWS Regions. After a security update, a team discovers that some servers run an old monitoring agent and others missed a configuration change. The existing automation sends one command to every instance at once, has no durable compliance view, and gives operators no clear way to stop after a regional canary fails. The operations lead needs a controlled automation design that can scale without turning a routine correction into a fleet outage.
:::

## What you need to know

### Separate orchestration from the action

A reliable operational workflow separates the trigger, decision, action, and evidence. An EventBridge rule can react to supported AWS events. A Systems Manager Automation runbook can coordinate steps across AWS resources and managed nodes. A Lambda function can implement custom logic using AWS SDKs when the workflow needs application-specific decisions. A Systems Manager document or Run Command can carry out a bounded operation on managed nodes. The design should make each step observable and safe to retry.

Do not put every decision into a long shell script executed on every host. That pattern is hard to audit and often lacks a record of partial success. Central orchestration can validate prerequisites, select a cohort, invoke a known document, wait for results, and stop or branch on failure. The action document should have a narrow purpose. Its parameters should be validated, and its permissions should be scoped to the resources it needs.

### Use inventory and compliance as feedback

Systems Manager Inventory collects node metadata, while State Manager associations maintain defined configuration. Patch Manager reports patch compliance and can scan or install patches. These are complementary feedback mechanisms. Inventory can identify a missing agent; an association can remediate a known state; a later inventory or compliance check confirms the observed result. A workflow should not mark an instance compliant solely because a command returned success.

The fleet is rarely uniform. Operating system family, application role, account boundary, Region, maintenance window, and business criticality can all change the right action. Tagging is useful when tags are governed and current. Before acting, validate that the target set matches expectations. A stale tag may place an important node in the wrong cohort. A dry-run or count step can expose an unexpectedly large target set before the change begins.

### Design for partial failure

At scale, some nodes will be offline, under maintenance, or unable to meet prerequisites. Decide whether the workflow should continue for healthy nodes, retry transient failures, or stop the whole batch. Set an appropriate concurrency and error threshold for the chosen Systems Manager operation. Separate the control plane’s orchestration status from the business outcome. A run can be technically successful while the application remains unhealthy.

Use idempotent operations where possible. A command that checks the installed version and changes it only when needed is safer to retry than one that blindly overwrites files. Record the version of the runbook or document used, the execution identifier, selected targets, timestamps, and outcomes. If a rollback is possible, make it an explicit path rather than relying on an operator to improvise during an incident.

A multi-Region process needs a clear account and Region selection model. Central visibility does not mean every action should cross every boundary. Use delegated administration or cross-account roles that are explicitly trusted, and keep production deployment permissions separate from inventory read permissions. If the automation can change security groups, patch systems, or restart services, require a review of its IAM policy and execution role.

### Pick tools by workflow shape

| Workflow shape | Good fit | Key design check |
|---|---|---|
| Query software state on many nodes | Inventory with central aggregation | Data freshness and account or Region coverage |
| Maintain recurring node configuration | State Manager | Target tags, schedule, immediate first run, output handling |
| Run one command against a selected cohort | Run Command | Concurrency, error threshold, and retry behavior |
| Sequence AWS API steps with branching | Systems Manager Automation | Runbook permissions and explicit failure branches |
| Execute custom event-driven logic | Lambda with EventBridge | Idempotency, throttling, and operational alarms |

No single choice removes the need to test. Event-driven workflows should be safe when events arrive more than once. Batch jobs should handle partial completion. A human approval can be appropriate before a high-impact production action, but it should not be used to hide a poorly bounded target or unclear rollback.

## How it works in practice

The dispatch service team defines three tags: `Environment`, `RegionWave`, and `ServiceTier`. The first workflow stage reads the intended release version and queries Inventory for managed nodes with the dispatch role. It produces a target count by account and Region. If a count is outside the expected range, the run stops before any mutation and sends an operational notification.

The next stage uses a Systems Manager Automation runbook to process a canary group. The runbook verifies that each node is managed, checks available disk space, and invokes a versioned document that updates the agent. The document is idempotent: it compares the installed package version with the requested version and makes no change when they already match. The runbook waits for command completion and records the result for each node.

After the canary, the workflow checks application-level dispatch latency and error rate using the team’s existing alarm signals. A healthy canary advances to the next cohort. A failed command or service alarm ends the rollout, preserving results for diagnosis. The automation does not automatically retry an application failure by repeating a disruptive update. The on-call owner assesses whether a retry, repair, or rollback is appropriate.

For a broader rollout, the team uses separate execution roles for development and production. The production role can invoke only approved runbooks and documents against nodes with the service tag. It cannot change the runbook definition or grant itself additional access. Logs go to a protected destination, and the audit record links the change ticket, execution ID, document version, target set, and final compliance query.

A useful test plan covers duplicate events, an offline node, a malformed parameter, a node with insufficient disk, a failed canary alarm, and a partial Region outage. In each case, the expected behavior is explicit: do not expand after a failed gate, do not claim fleet completion while targets remain unresolved, and do not silently repeat a non-idempotent step. This makes the automation predictable under the conditions that matter most.

:::predict A Systems Manager command has started across three Regions, but the first cohort reports a spike in application errors after the configuration change. Should the orchestration continue to the remaining fleet?
Stop or pause the rollout at the configured control point and preserve the command and target status for review. Compare failures by Region and instance cohort, check the change against the approved configuration, and verify service health before deciding whether to roll back or correct the change. Resume only after a limited cohort demonstrates the intended state without the error increase. A command reaching many nodes is not proof that the resulting service state is healthy.
:::

:::warning Common pitfalls
- **Sending a fleet-wide command from a single trigger.** Add target validation, staged cohorts, bounded concurrency, and a stop condition.
- **Treating an AWS API success as business success.** Verify service-level health after the infrastructure action.
- **Ignoring duplicate or delayed events.** Make event-driven steps idempotent and record execution identifiers.
- **Using tags without ownership.** Define who maintains target tags and alert on missing or conflicting values.
- **Giving a runbook broad administrator access.** Scope the execution role to required actions and resources.
- **Reporting a partial run as complete.** Reconcile failed and unreachable targets before closing the change.
:::

:::exam-lens Exam focus
- Design automation with a clear trigger, orchestrator, bounded action, and evidence trail.
- Use Inventory, State Manager, and Patch Manager as feedback and remediation components.
- Plan for retries, duplicate events, offline nodes, partial failure, and safe stop conditions.
- Use separate account and Region permissions for fleet operations.
- Distinguish technical execution status from compliance and application health.
:::

## Summary

- Complex automation benefits from separating event handling, orchestration, node action, and verification.
- Idempotency and bounded target groups make fleet operations safer to retry and scale.
- Inventory and compliance data help establish what changed, but they have freshness limits.
- A rollout should stop on failed gates and retain enough evidence for repair and audit.
- Least privilege and explicit account or Region boundaries belong in the automation design.
