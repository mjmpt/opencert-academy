---
id: tfadv-l-005
exam: terraform-advanced
exam_version: Terraform 1.6
objective_ids:
- terraform-advanced-1c
lang: en
title: Applying reviewed infrastructure changes safely
summary: Choose an apply workflow that matches the review, approval, and operational
  controls for a change.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/terraform/cli/commands/apply
  title: terraform apply command reference (HashiCorp)
  checked: '2026-12-13'
  expect:
  - executes the operations proposed in a Terraform plan
  - auto-approve option
- url: https://developer.hashicorp.com/terraform/cli/commands/plan
  title: terraform plan command reference (HashiCorp)
  checked: '2026-12-13'
  expect:
  - creates an execution plan, which lets you preview the changes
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
A regional health services company must add a private endpoint to a production storage account during a scheduled change window. The pull request is approved, but the platform team still needs to confirm which Terraform actions will run and who may authorize them. The on-call engineer wants a procedure that avoids applying a different set of actions from those reviewed.
:::

## What you need to know

### Apply connects a plan to provider operations

Terraform configuration describes the intended objects and relationships. `terraform plan` evaluates that configuration against state and provider observations, then proposes changes. `terraform apply` executes actions proposed by a plan. Without a saved plan filename, apply creates a fresh plan, presents it, and normally waits for approval at the terminal. That interactive flow is useful for a person who has reviewed the new plan in the current working directory.

An apply is not a general confirmation that the source code is correct. The operator must identify the active directory, workspace or remote backend, variable values, and credentials before approving. The same configuration can affect different infrastructure when the backend, workspace, or inputs differ. The plan is the concrete statement of what Terraform intends to do under those conditions. Read resource addresses and action symbols, especially replacements and deletions. A small HCL diff can produce a large operational change when a provider requires replacement for an attribute update.

### Interactive and automated approval

In a terminal workflow, Terraform displays the proposed plan and asks for approval. This provides a final operator checkpoint after evaluation. It does not replace code review, a change ticket, peer approval, or an organization’s required maintenance approval. The person approving should verify the intended account and environment, inspect destructive actions, and compare the plan to the approved scope.

Automation often cannot answer a terminal prompt. The `-auto-approve` option allows apply to proceed without that interactive confirmation. It is appropriate only when the automation pipeline supplies equivalent controls, such as a protected branch, reviewed changes, environment authorization, restricted credentials, and a reliable record of the plan and result. If someone can edit production outside the Terraform workflow, a plan reviewed earlier can become unsafe to apply. Keep the provider permissions narrow and preserve a route to stop a run before provider operations begin.

### Inputs and scope are part of the change

Apply behavior depends on configuration and its inputs. Variable files, environment variables, workspace selection, and command-line options can alter which resources are planned. Use explicit, documented inputs in automation. Avoid relying on a developer’s shell environment or an untracked local file. If an operator uses `-target`, `-replace`, or a destroy mode, these options affect scope or lifecycle and deserve specific review. They are not routine shortcuts for making a confusing plan look smaller.

A successful command reports that Terraform completed its requested operations. It does not prove that an application is healthy, a backup is restorable, or a service meets its performance target. Operational verification remains separate. Monitor the affected service and compare observed behavior with the change ticket. If provider operations partially fail, inspect the reported errors and the resulting state before retrying. Do not blindly repeat an apply when a provider may have completed an operation whose response was lost.

### Applying saved and unsaved plans

A plain `terraform apply` performs planning and approval as one command. A saved plan is produced separately with `terraform plan -out=...`; the file can then be passed to apply. This lets a review process inspect a particular plan artifact and later execute it. The two-stage workflow is useful in automation and controlled change windows, but the artifact is sensitive: it can contain configuration and values, including secrets. Store it in a restricted artifact system and remove it according to the team’s retention policy.

A saved plan represents decisions based on the configuration, state, and planning options used to create it. Terraform can reject a plan that is stale relative to state. Even where it remains applicable, an operator must confirm that the approved inputs, environment, and change window still match. If the source, state, or external infrastructure changed, create and review a new plan. Do not assume that applying a saved plan refreshes approval after those changes.

| Workflow | Approval point | Suitable operational control |
|---|---|---|
| `terraform apply` | Operator reviews the newly generated plan in the terminal | Human-led change with a live review checkpoint |
| Saved plan then apply | Review occurs between plan creation and execution | Controlled handoff with protected plan artifact |
| Automated apply with `-auto-approve` | No terminal prompt | Pipeline authorization and equivalent recorded review |

## How it works in practice

For the private endpoint change, the engineer first confirms the repository revision, production backend, selected workspace, and intended variable set. They run a normal plan and inspect whether the endpoint, DNS integration, and storage settings are created or changed. If the plan includes an unrelated storage replacement, they stop and investigate rather than approving the entire output as a routine endpoint addition.

For an interactive operation, use the normal apply flow:

```shell
terraform plan
terraform apply
```

Apply generates a current plan and asks the operator to approve the displayed actions. The operator checks the address, account, and destructive effects, then enters the requested confirmation. If the plan differs from the pull request’s expected scope, the correct response is to cancel, correct the inputs or configuration, and plan again.

For a review handoff, create a saved plan using the same workspace and explicit variable inputs intended for execution:

```shell
terraform plan -var-file=production.tfvars -out=reviewed.tfplan
terraform show reviewed.tfplan
terraform apply reviewed.tfplan
```

The review system should associate the plan with the source revision, target environment, and ticket. Restrict access to the plan file because it may expose sensitive values. Terraform applies the saved actions rather than prompting to create a different plan. If Terraform reports that the plan is stale, generate a fresh plan and obtain review for the new actions. Do not bypass that signal by switching to an unreviewed apply.

In a pipeline, the no-prompt option is not a substitute for approvals:

```shell
terraform apply -auto-approve
```

Use this only after the pipeline has enforced the organization’s approval policy and selected the intended execution context. For example, a protected production deployment stage can wait for an authorized approver before running the command. The pipeline should retain run identity, source revision, plan evidence where available, command outcome, and provider error details. It should also prevent concurrent changes through the chosen backend or orchestration system. The engineer then checks the endpoint from the application network and confirms the storage account still meets its access policy.

A disciplined apply sequence has distinct decisions: verify context, inspect planned effects, authorize execution, observe completion, and verify service behavior. Assign one owner to each decision in the runbook. In a small team one person may hold more than one role, but the record should still show what was reviewed and when. If the plan contains actions outside the approved ticket, stop and request a new review. This simple boundary prevents urgency from converting an unrelated change into an implicit approval.

:::predict A saved plan was reviewed yesterday. Since then, another approved run changed the same workspace state. Can the old plan be applied as the approved change?
Do not assume it remains applicable. Recheck the plan against current state by creating and reviewing a fresh plan in the intended workspace. The intervening apply is relevant evidence that the earlier proposal may be stale or may no longer represent the requested transition.
:::

:::warning Common pitfalls
- **Treating a green pipeline as proof of the right environment.** Confirm the backend, workspace, account, and inputs before authorizing a production stage.
- **Using `-auto-approve` to avoid a slow review.** Build approval into the pipeline before enabling noninteractive execution.
- **Assuming the saved plan is a harmless text report.** Restrict and protect it because it may include sensitive configuration values.
- **Applying after the plan has gone stale.** Regenerate the plan and review its new actions instead of forcing the old approval.
- **Reviewing only added resources.** Inspect replacements, deletes, and dependent resources as well as the object named in the ticket.
- **Calling apply success a service acceptance test.** Check application access and operational health after Terraform finishes.
:::

:::exam-lens Exam focus
- Distinguish an interactive apply that creates a plan from applying a saved plan file.
- Explain why noninteractive approval requires safeguards outside the CLI prompt.
- Identify context and input choices that can change the scope of an apply.
- Recognize when stale plans or unexpected destructive actions require a new review.
:::

## Summary

- Apply executes actions from a Terraform plan, and a plain apply first creates a plan for review.
- Saved plans provide a handoff artifact but can contain sensitive data and become stale.
- `-auto-approve` removes a terminal prompt, so the surrounding workflow must enforce authorization.
- Verify workspace, backend, inputs, and destructive effects before execution.
- Validate service behavior after Terraform reports completion.
