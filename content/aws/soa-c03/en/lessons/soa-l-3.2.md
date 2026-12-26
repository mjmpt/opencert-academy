---
id: soa-l-3.2
exam: soa-c03
exam_version: "exam guide revision history lists 1.0 (2025-09-30), 1.1 (2026-06-01), 1.2 (2026-10-29)"
objective_ids: [soa-3.2]
lang: en
title: "Automating operations with Systems Manager Automation and State Manager"
summary: "Automation runbooks that run multi-step changes on existing resources, and State Manager associations that keep a desired state on a schedule."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/systems-manager/latest/userguide/systems-manager-automation.html
    title: "AWS Systems Manager Automation"
    checked: 2026-12-08
    expect: ["runbook", "automation"]
  - url: https://docs.aws.amazon.com/systems-manager/latest/userguide/systems-manager-state.html
    title: "AWS Systems Manager State Manager"
    checked: 2026-12-08
    expect: ["association", "state manager"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
Every quarter, the operations team spends two days by hand on the same work: they stop a set of EC2 instances, resize them, start them again, and check the application. Each run has a different person and different mistakes. A second problem is the agent on the same instances. Some have an old version of the monitoring agent because nobody updated them. The change ticket asks you to automate the resize as a runbook that the team can run with approval, and to keep the monitoring agent at the approved version on every instance without someone checking by hand.
:::

## What you need to know

### Automation runbooks

AWS Systems Manager **Automation** runs a sequence of steps against AWS resources. The sequence is an **Automation document**, which the documentation and operators call a **runbook**. A runbook has parameters, such as an instance ID or an instance type, and steps. Each step calls an AWS action, runs a command, waits for a condition, or branches on the result. The runbook records its execution, with the step results and the outputs.

Automation changes existing resources in a controlled way. It can run without an open SSH port, and the actions are the same each time. That repeatability is the reason to use a runbook instead of a script run by hand. Runbooks can be AWS-owned, shared with your organisation, or written by your team. The documentation also lists ways to run an automation, including on a schedule, in a maintenance window, or from an event.

For changes that need a person to agree, the runbook can include an approval step. The execution waits at that step until an approver accepts or rejects it. The approval belongs in the runbook, so it is recorded with the execution and cannot be skipped by running the steps by hand.

### Designing a runbook for an existing resource

A runbook for an existing resource needs three things. First, it must read the current state, and fail if the state is not what it expects. Second, it must make one change. Third, it must check the result and roll back or stop if the check fails. For example, a resize runbook reads the instance state, stops the instance only if it is running, changes the type, starts it, and waits for the status checks to pass before the runbook reports success.

Write steps that are safe to repeat. If the runbook stops an instance that is already stopped, the step should skip, not fail with a confusing error.

### State Manager and associations

AWS Systems Manager **State Manager** keeps managed nodes in a defined state. You create an **association**, which links a document to a set of targets and a schedule. The association runs the document on the targets, and it can run again on a schedule to correct drift. For example, an association can install a specific version of the monitoring agent and check it every day. If a node drifts to an older version, the next run corrects it.

Associations differ from a one-off runbook in one key way. A runbook runs when you start it. An association runs on its schedule and on the targets that match its tags, so it keeps the desired state over time. Use a runbook for a change you want once. Use an association for a state you want to keep.

### Comparing the options

| Need | Use | Why |
|---|---|---|
| Resize instances with an approval | Automation runbook with approval step | Recorded, repeatable, with a check |
| Keep an agent at a version | State Manager association | Runs on a schedule and corrects drift |
| Run a fix on many instances once | Automation runbook with targets | Controlled, with a log per target |

## How it works in practice

The operations team creates two items: a resize runbook for the quarterly change, and an association that keeps the monitoring agent at the approved version.

1. The runbook `Custom-ResizeInstance` takes an instance ID and a target type. It checks the current type, stops the instance only if it is running, changes the type, starts the instance, and waits for both status checks to pass.
2. An approval step sits before the stop, so the change manager accepts the run.
3. A State Manager association links the agent document to all instances tagged `fleet=reporting`, on a daily schedule.

The commands below show how the team starts one run and checks its state.

```bash
aws ssm start-automation-execution \
  --document-name Custom-ResizeInstance \
  --parameters InstanceId=i-0abc1234def567890,InstanceType=m7g.large

aws ssm describe-automation-executions \
  --filters Key=DocumentNamePrefix,Values=Custom-ResizeInstance

aws ssm create-association \
  --name AWS-ConfigureAWSPackage \
  --parameters action=Install,name=AmazonCloudWatchAgent,version=LATEST \
  --targets Key=tag:fleet,Values=reporting \
  --schedule-expression "rate(1 day)" \
  --association-name reporting-agent-version
```

The `describe-automation-executions` output shows each run and its status. A `Success` status means every step passed. Check the step output for the instance before you close the change.

The association check runs on its schedule. To see the result for each node, read the association status with `aws ssm describe-association` and the node list. A node that shows an error needs a person to look at it, because the association will keep retrying the same failure.

Before the first quarterly run, test the runbook on a test instance. Confirm the instance starts again, the status checks pass, and the approval step blocks the run until someone accepts it.


## Distinguishing a failed run from recurring drift

After a quarterly resize, the automation execution shows that the instance type changed and the instance started, but the final status-check step timed out. The application owner reports that the service is responding normally. A second dashboard shows that one instance still runs the old monitoring agent version. These observations point to two separate questions. The runbook may have completed the change but failed to observe a healthy status within its wait period. The agent version is a standing configuration problem, not a one-time resize failure.

Inspect the Automation execution step output, EC2 instance state, status checks, and application health probe before deciding whether to rerun the resize. Repeating the entire runbook without checking current state may stop or alter an instance that is already at the target type. A safe runbook reads current state, skips completed actions where appropriate, and verifies the intended result. If the instance is healthy but the wait step was too short, adjust the document’s wait logic through review and test it on a nonproduction target. If EC2 status checks are actually failing, follow the instance recovery procedure instead of marking the automation successful based on the owner’s observation alone.

For the monitoring agent, a State Manager association can apply the chosen document to the intended tagged nodes on a schedule. Pinning a known approved version gives a clearer desired state than an unreviewed latest version when reproducibility matters. Check association compliance per node and confirm the target tag set before widening scope. An association that repeatedly fails on one node needs investigation; retries do not prove convergence. Keep the runbook execution record and association compliance report as separate evidence in the change ticket.

:::predict The resize execution changed the instance type and started it, but its final status-check step timed out; the application owner says it responds. One tagged node still has the old agent. What should the operator do?
Inspect instance status checks, application health, and the failed step output before deciding whether the resize needs action. Manage the agent separately with a scoped State Manager association at the approved version, then verify per-node compliance. These records indicate distinct one-time and recurring-state concerns.
:::

:::warning Common pitfalls
1. **A runbook that is not idempotent.** A second run fails on a step that already completed. Check the current state before each change.
2. **No check at the end.** A runbook that reports success without checking the instance can hide a failed start. Wait for the status checks.
3. **Using a one-off runbook for a standing state.** A runbook does not correct drift later. Use an association for the agent version.
4. **Approval outside the runbook.** An approval in a chat message is not recorded with the execution. Put the approval step in the runbook.
5. **Association targets too broad.** An association on all instances can change nodes that were not planned. Target by a specific tag.
:::

:::exam-lens Exam focus
- Create and run a runbook with parameters and an approval step for a change to an existing resource.
- Explain why a runbook should check state before it changes anything and check the result afterwards.
- Choose State Manager when the requirement is a state that must be kept over time.
- Read an execution record to find the step that failed.
- Target automation by tags so that only the intended resources change.
:::

## Summary

- Systems Manager Automation runs repeatable runbooks against existing resources and records each execution.
- A runbook should check the current state, make one change, and verify the result.
- An approval step inside the runbook makes the approval part of the record.
- State Manager associations keep a desired state on a schedule and correct drift.
- Use a runbook for a one-time change and an association for a standing state.
- Target by tags, and read the execution or association status after each run.
