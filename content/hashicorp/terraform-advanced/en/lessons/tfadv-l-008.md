---
id: tfadv-l-008
exam: terraform-advanced
exam_version: Terraform 1.6
objective_ids:
- terraform-advanced-1d
lang: en
title: Controlling destroy scope and approval in automation
summary: Design unattended cleanup with explicit scope, review, and approval controls.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/terraform/cli/commands/apply
  title: terraform apply command reference (HashiCorp)
  checked: '2026-12-13'
  expect:
  - executes the operations proposed in a Terraform plan
  - auto-approve option
- url: https://developer.hashicorp.com/terraform/cli/commands/destroy
  title: terraform destroy command reference (HashiCorp)
  checked: '2026-12-13'
  expect:
  - forces the selection of the "destroy" planning mode
  - terraform plan -destroy
- url: https://developer.hashicorp.com/terraform/cli/commands/plan
  title: terraform plan command reference (HashiCorp)
  checked: '2026-12-13'
  expect:
  - preview the changes that Terraform plans to make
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
A software company runs isolated review environments for pull requests and removes each environment after merge. The cleanup job must run without an interactive terminal, while production infrastructure remains protected in a separate workspace. The platform engineer needs a reliable plan and approval design that does not confuse unattended execution with safe execution.
:::

## What you need to know

### What unattended destruction changes

Automation changes who or what supplies approval, not the consequences of the operation. Terraform's `-auto-approve` option instructs apply-style commands to proceed without an interactive confirmation prompt. This is useful for a non-interactive pipeline, but it does not independently establish that a run is authorized, points to the intended environment, or contains only expected deletions. The pipeline must enforce those controls before it invokes execution.

The direct `terraform destroy` command is a convenience alias for `terraform apply -destroy`. It selects destroy planning mode and does not accept a plan file argument. That makes it useful for an interactive teardown, but a team that separates planning and execution should create a destroy-mode plan with `terraform plan -destroy -out=...` and later pass the artifact to `terraform apply`. The saved plan lets the execution stage use the proposal reviewed earlier, provided the artifact is protected and still applicable.

A speculative plan is not a promise that execution will succeed. It represents the actions Terraform calculated from configuration, state, and provider observations at planning time. Remote changes, credential expiration, policy failures, provider errors, or a stale state can affect execution. The pipeline should stop on errors and preserve enough run information for an operator to diagnose the partial result.

### Scope is an architecture decision

The strongest safeguard is to give temporary environments a clear lifecycle boundary. Use a dedicated root configuration, workspace, backend state, or other supported isolation model appropriate to the team's access and ownership requirements. Avoid mixing a short-lived review app with production resources in one state merely because they share a provider account. A destroy command uses the selected Terraform context. It cannot infer that an object is “temporary” from a name unless configuration and state represent that distinction.

Workspace selection deserves explicit attention. In the CLI, `terraform workspace show` displays the current CLI workspace. Teams using remote execution or HCP Terraform should verify the workspace selected by that workflow as well. A working directory can also select a backend, and credentials can identify a different cloud account than expected. Checking only the workspace name is insufficient if names are reused across accounts or environments.

Use a pipeline identity with permissions limited to the intended environment. This reduces the damage possible from an incorrect run, but it does not replace plan review. Keep production credentials and state access separate from ephemeral cleanup credentials where feasible. Restrict who can change the workflow, select the target, approve the plan, and access saved plan artifacts. These are control points around Terraform, not options that Terraform's destroy flag supplies automatically.

### Saved plans and approvals

A common design has a planning stage that produces a destroy plan, a review stage that checks its contents, and an execution stage that applies the artifact. The artifact should be associated with the commit, environment identifier, request, and approving actor. The review should verify the planned resource addresses and actions, not just whether the command exited successfully. If policy requires a human approval, put that gate between plan and apply.

Terraform commands do not implement an organization's whole change-control process. A plan is an input to that process. The pipeline system can require a reviewer, protect the main branch, restrict deployment permissions, and retain an audit log. Terraform's `-auto-approve` removes only the CLI prompt. It does not satisfy those external requirements by itself.

| Control | What it establishes | What it does not establish |
|---|---|---|
| `-auto-approve` | No interactive confirmation is requested | Correct target, safe actions, or authorization |
| Saved destroy plan | The proposed actions can be reviewed and then applied | That the plan is still appropriate after environment changes |
| Separate state and credentials | A narrower operational boundary | That every resource in the boundary is safe to remove |
| Protected pipeline approval | A named review gate and recorded decision | Provider success or absence of partial failure |

## How it works in practice

For each pull request, the platform creates a temporary environment from a dedicated root configuration. A cleanup job starts only after the merge event and retrieves an environment identifier that was recorded when the environment was created. It checks out the matching configuration revision and selects the corresponding state. In a real deployment, the workflow should obtain credentials from a secure workload identity or secret store, not from a committed file.

The plan stage writes a unique artifact rather than reusing a fixed filename across concurrent jobs:

```sh
terraform workspace show
terraform plan -destroy -out="cleanup-${ENVIRONMENT_ID}.tfplan"
terraform show "cleanup-${ENVIRONMENT_ID}.tfplan"
```

The commands illustrate the Terraform operations, not a complete shell safety wrapper. The workflow must validate `ENVIRONMENT_ID`, select the intended workspace and backend, and fail if those checks do not match the recorded environment. Concurrent jobs should not overwrite each other's plans. Review tooling should show the addresses marked for deletion and associate them with the change request.

After the approval gate passes, an execution job can run:

```sh
terraform apply -auto-approve "cleanup-${ENVIRONMENT_ID}.tfplan"
```

For a saved plan, the argument identifies the plan file to execute. The plan itself carries the planned actions, so the job should not regenerate a different plan and then assume the earlier approval covers it. If Terraform reports that the plan cannot be applied, stop. Recreate the plan from current state and require review again. Do not respond by running a fresh auto-approved destroy, because that changes the proposal after approval.

Some teams instead run `terraform destroy -auto-approve` directly after workflow checks. That creates a new plan and bypasses the interactive prompt. It can be reasonable for disposable resources when scope is deliberately constrained, identity and workspace are validated, and the workflow's authorization is sufficient. It is weaker when the team expects separate human review of the exact set of actions, because no saved proposal is passed through a review stage.

### Handling failure and retention

A destroy can fail after some actions have succeeded. Terraform state may reflect completed operations, but the remaining resources and provider state should be inspected with a fresh plan. Build retries around error classification and human visibility. Blind retries can repeat API calls or operate on a changed target. Record the failure output securely, since diagnostics may contain sensitive infrastructure details.

Some resources have retention requirements or external dependencies that Terraform cannot decide. For example, an application team may require a final database export before deleting a test database. Put that prerequisite in the workflow or ticket procedure. A destroy plan helps identify Terraform actions, but it does not prove that the organization has satisfied backup, retention, notification, or service-owner requirements.

Avoid turning every cleanup rule into an exception list in a shared production configuration. If one resource must outlive a short-lived environment, it may belong in a different state or ownership boundary. Lifecycle rules can alter Terraform's response to changes, but they are not a general approval system. Choose the configuration model that reflects who owns and removes each object.

:::predict An automated destroy plan is scoped to a workspace whose name resembles the short-lived test environment, but the backend account identifier in the run log is production. Should approval continue?
No. The account evidence contradicts the intended environment. Stop the run, verify backend and workspace identity using the authorized operational records, and regenerate the destroy plan only after the target is unambiguous. A familiar workspace name does not override a production account identifier.
:::

:::warning Common pitfalls
- **Equating non-interactive with authorized.** `-auto-approve` controls prompting only. Enforce identity, target selection, and policy separately.
- **Applying a different plan after approval.** Bind the reviewed artifact to its environment and commit. Require fresh review if it becomes stale.
- **Trusting a workspace name alone.** Confirm backend and cloud identity too. Names can be repeated across accounts.
- **Sharing one state across unrelated lifecycles.** Separate resources with different owners or teardown schedules.
- **Retrying partial cleanup blindly.** Inspect the current state and generate a new plan before retrying.
- **Assuming the plan handles retention policy.** Confirm backups, exports, and service-owner approvals outside the resource graph.
:::

:::exam-lens Exam focus
- Explain what `-auto-approve` changes and what controls remain external.
- Compare direct destroy execution with a saved destroy plan followed by apply.
- Select isolation boundaries that make lifecycle and access scope clear.
- Recognize that provider errors or environmental changes may require a fresh reviewed plan.
:::

## Summary

- Automation removes interactive prompts but does not make destruction safe by itself.
- A saved destroy plan supports review of specific actions before a separate execution stage.
- Verify backend, workspace, account identity, and permissions for every run.
- Keep temporary and production infrastructure within distinct ownership boundaries.
- Replan and review after a stale plan or partial failure.
- Include retention and service-owner requirements in the surrounding workflow.
