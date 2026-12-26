---
id: tf-l-3e
exam: terraform-004
exam_version: Terraform 1.12
objective_ids:
- tf-3e
lang: en
title: Apply infrastructure changes
summary: Understand interactive apply, saved-plan apply, approval boundaries, and
  post-apply verification.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/terraform/cli/commands/apply
  title: Terraform apply command reference
  checked: '2026-12-12'
  expect:
  - terraform apply command executes the operations proposed in a Terraform plan
- url: https://developer.hashicorp.com/terraform/cli/commands/plan
  title: Terraform plan command reference
  checked: '2026-12-12'
  expect:
  - You can use the optional -out=FILE option to save the generated plan to a file
    on disk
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
A service team has an approved change to increase a test environment capacity. The operator must make sure the right workspace is selected, inspect the final actions, approve the change, and confirm the resulting resources. The same configuration is also used by a pipeline, where a reviewed saved plan provides a clear handoff between planning and execution.
:::

## What you need to know

### Purpose and decision boundary

terraform apply executes operations proposed in a Terraform plan. When invoked without a plan file, Terraform creates a new plan, presents it, and asks for approval before performing the indicated operations. The operator should read the proposed actions before entering approval. The prompt is a control point, not a substitute for review: workspace, account, region, variables, and resource addresses still need confirmation.

### Operational behavior

In saved-plan mode, the command receives a plan file created earlier by terraform plan -out. Terraform applies the recorded operations without asking for confirmation. This mode supports automation where a reviewer approves the plan artifact before a deployment job consumes it. The saved plan already contains planning decisions, so additional planning modes and options cannot be specified alongside it.

Automatic approval with -auto-approve removes the interactive prompt. It does not make the change safer or validate business intent. Use it only when a controlled process supplies the necessary review and prevents uncoordinated infrastructure edits. HashiCorp cautions that reducing unpredictability requires infrastructure changes to flow through the Terraform workflow. A CI job should therefore enforce source review and environment controls before it invokes this flag.

### Inputs, scope, and review

Apply is not an all-or-nothing transaction across a cloud environment. A provider operation can fail after earlier operations succeeded. Terraform records progress in state and reports errors, but an operator must inspect what completed and create a new plan to determine remaining actions. Do not assume that a failed command restored every prior object. Avoid manually repeating provider actions until the current state and actual remote objects are understood.

For the capacity change, the operator starts from the repository revision approved by change control and selects the test workspace. An interactive apply is reasonable for a supervised change. In a pipeline, the plan stage emits a restricted artifact, and a protected approval gate permits the apply stage to consume it. The two paths share the same review obligation even though their prompt behavior differs.

## How it works in practice

The operations team is changing test capacity during a scheduled window. It chooses interactive apply for a supervised change and a saved plan when approval must attach to a pipeline artifact.

```shell
# Supervised interactive workflow
terraform apply -var-file="test.tfvars"

# Reviewable pipeline workflow
terraform plan -out="capacity.tfplan" -var-file="test.tfvars"
terraform show "capacity.tfplan"
# A protected approval gate occurs here.
terraform apply "capacity.tfplan"
```

After apply, verify the outcome using Terraform output, state-aware commands, and the service platform’s operational checks. A successful Terraform process reports that its requested operations completed, but application readiness or traffic health is a separate concern. Check the attributes relevant to the change, such as instance count or endpoint configuration, and run the service smoke check. Capture the run identifier and result in the change record.

### Interpret the result

If configuration changes between planning and applying, an interactive apply without a saved file creates a fresh plan from the current configuration. Saved-plan apply instead uses the earlier planned operations. That is why the plan artifact must be bound to the reviewed revision and protected from substitution. If the code changes after approval, regenerate and review a plan rather than assuming the earlier artifact covers the new code.

Variables influence planned values and may affect the target or resource shape. Use an explicit variable file for repeatable environments, and ensure the same intended inputs are used at planning time. With a saved plan, those choices are embedded in the plan. Avoid placing credentials directly in command history or publicly visible pipeline logs; use the approved secret input mechanism for the environment.

### Review evidence and handoff

A plan that proposes deletion, replacement, or changes outside the ticket should be treated as a stop condition until explained. The person applying should not use -target or an ad hoc variable change to force a green result without a new review. Return to the configuration, state context, and provider inputs. Then produce a new plan that clearly reflects the approved intent.

The exam distinction is between approval behavior and execution. Plain apply plans and prompts; auto-approve suppresses the prompt; a saved plan is applied directly without another planning decision. Select the workflow based on where review occurs. Be able to explain why an approved saved plan is useful in automation and why exposing that plan file can expose sensitive values.

Approval should be attached to a specific environment and change window. A person seeing a plan for staging must not assume it applies to production, even when both use the same module. Keep workspace selection visible in pipeline output and establish credentials from the environment’s protected configuration. After an apply, compare the actual change with the approved scope. If the run reports partial failure, preserve its logs and create a new plan after diagnosis. The next plan, rather than a repeated command from memory, is the reliable way to see what Terraform still intends to do.

## Comparison

| Mode | Approval behavior | Operational consideration |
| --- | --- | --- |
| Interactive apply | Shows a new plan and prompts for approval | Operator must inspect context and actions |
| Auto approve | Executes without the interactive prompt | Requires external review and controls |
| Saved plan | Executes the recorded plan without prompting | Protect artifact and bind it to reviewed code |


### Diagnostic review

### Worked diagnostic: apply failed after the first resource changed

A supervised apply adds a test subnet and updates a route table. The subnet creation succeeds, then the provider reports a timeout while updating the route. The operator’s terminal shows a nonzero exit, but a read-only cloud query confirms the subnet now exists. Treating the command as an all-or-nothing transaction would be unsafe. Terraform may have recorded some completed graph operations, while the remote route outcome remains uncertain.

Preserve the command output, state snapshot metadata, run identifier, workspace, backend, resource addresses, and provider request identifiers. Use provider read-only inspection and audit events to establish whether the route update completed. Inspect current state through Terraform’s supported commands and compare it with the remote objects. Do not repeat `apply -auto-approve` from shell history or make a manual API change before identifying the current condition. Once the remote outcome is clear, resolve the provider error, create a new plan from the current state, and review the remaining actions. If the subnet was created but the route was not updated, the next plan should expose the outstanding work without repeating completed operations unnecessarily.

After the recovery apply, verify both the Terraform mapping and service-level routing behavior. Record which operations completed during the failed run and which completed during recovery. This gives reviewers a truthful timeline and helps distinguish provider availability from configuration intent. A failed command is a diagnosis point, not evidence that no change occurred.
:::predict Evidence: apply returned an error after subnet creation, and a read-only query confirms the subnet exists while route status is unknown. What should happen before retrying?
Preserve logs and request identifiers, inspect current state and provider audit results, and determine whether the route update completed. Then produce and review a fresh plan from current state.
:::
:::warning Common pitfalls
Interactive apply creates a fresh plan and asks for approval. Applying a saved plan executes the actions already encoded in that file and does not prompt again; passing the file is the approval boundary in that workflow. Therefore, the reviewer must inspect the exact artifact that the pipeline will apply. A later source change requires a new plan rather than reusing the prior approval.
:::

:::exam-lens Exam focus
A failed apply can leave some graph operations complete while others fail. Read the diagnostics and state after failure, then plan again from the current context. Do not blindly rerun a command with auto-approve, especially when the provider may have completed a request before the connection failed. Post-apply checks should verify resource attributes and the service-level outcome named in the change request.
:::

## Summary

- Interactive apply creates a plan and pauses for confirmation before execution.
- Applying a saved plan executes its recorded operations without another prompt.
- Automatic approval removes the interactive confirmation step.
- Review the exact artifact and workspace that the deployment job will use.
- After failure, inspect state and remote results before planning again.
