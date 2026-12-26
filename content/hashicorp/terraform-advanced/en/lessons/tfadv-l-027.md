---
id: tfadv-l-027
exam: terraform-advanced
exam_version: Terraform 1.6
objective_ids:
- terraform-advanced-3c
lang: en
title: Build a reviewable Terraform automation workflow
summary: Design noninteractive Terraform automation that preserves plan identity, approval, and sensitive artifacts.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/terraform/tutorials/automation/automate-terraform
  title: Running Terraform in automation
  checked: '2026-12-13'
  expect:
  - terraform init -input=false
  - terraform plan -out=tfplan -input=false
  - The plan file contains a full copy of the configuration
- url: https://developer.hashicorp.com/terraform/cli/commands/plan
  title: terraform plan command reference
  checked: '2026-12-13'
  expect:
  - The plan command alone does not actually carry out the proposed changes
  - -out=PATH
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
A regional healthcare software team deploys network and application changes through pull requests. A recent pipeline paused for a terminal prompt, then a different runner generated a fresh plan at apply time. The platform lead needs a predictable workflow that stops for human review and applies only the reviewed proposal.
:::

## What you need to know

### Make CLI behavior explicit in a noninteractive runner

Terraform commands can run in a terminal where a person answers questions. CI workers usually have no such person. HashiCorp documents `-input=false` for automation so a command fails when required input is missing instead of waiting for an answer that never arrives. Supply required values through the configuration, environment, or approved variable files. Do not put credentials in ordinary variable files that are committed or archived.

Initialize the working directory before planning. Initialization configures the backend and installs the providers and modules selected by the configuration. A typical automation call is `terraform init -input=false`. Provider selections should be reproducible through the dependency lock file, and the runner should use the Terraform version intended by the project. If the run depends on a backend, ensure the identity has only the required backend permissions.

### Separate proposal creation, approval, and execution

`terraform plan` evaluates configuration against state and provider information to propose actions. It does not carry out those actions. In an automated approval model, create a saved plan with `terraform plan -out=tfplan -input=false`, publish a reviewable summary, and require an authorized approval before executing `terraform apply -input=false tfplan`. Passing the plan file to apply directs Terraform to execute that saved plan rather than calculate a new proposal.

This sequence creates an important boundary. If the configuration or inputs change after planning, the saved proposal may no longer correspond to the code reviewers approved. Bind the artifact to the commit, workspace, variable set, and run metadata. A changed commit should create a new plan and require a new review. Do not let a generic deployment job silently substitute a fresh plan after approval.

Some teams use HCP Terraform to manage the run and approval lifecycle. Other teams use a CI system and the Terraform CLI. The product choice differs, but the control objective is the same: the approver must understand which configuration and proposed actions will be applied. For HCP Terraform remote operations, a local saved plan is not the mechanism for applying a remote run. Use the platform's run workflow and review interface.

### Keep artifacts and credentials under control

A saved plan is not a harmless text report. HashiCorp documents that it includes a full copy of the configuration, state used by the plan, and variables passed to the command. Those contents may include sensitive values. Treat the plan and the archived initialized working directory as restricted artifacts. Set access, retention, and deletion rules accordingly. Avoid attaching raw plan files to broadly visible pull requests or logs.

Provider credentials should be delivered through the runner's secret mechanism or environment where supported, rather than persisted in the plan artifact. Restrict the identity used to plan and apply. A read-only planning identity and a more privileged apply identity can be useful, but verify that both identities address the same account and resources. Terraform cannot infer that two credentials point to equivalent targets.

When plan and apply happen on different machines, the automation guide describes additional constraints. The initialized working directory must be made available to apply, including its `.terraform` directory, and extracted at the same absolute path. The operating system and CPU architecture should match the plan environment. Terraform and provider plugins must remain identical. A pipeline that discards initialization data or upgrades plugins between stages can make the saved plan unusable or unsafe to interpret.

### Know when automatic approval is appropriate

`-auto-approve` removes the interactive approval step. HashiCorp recommends manual review for production when destructive changes are possible, and limits automatic approval to noncritical infrastructure where downtime from unintended changes is tolerated. A development preview environment may qualify if it is isolated, disposable, and covered by an owner who accepts that risk. Production routing, identity, data storage, and shared network changes normally need explicit review.

Automation also needs concurrency controls. Two pipelines operating on the same state can race. Prefer a remote backend that supports state locking, or use HCP Terraform's centralized run queue. Locking serializes operations against the same state; it does not decide whether a plan is desirable. Review and policy gates still matter.

## How it works in practice

The platform team receives a pull request changing a staging subnet. It chooses the commit after required checks pass, initializes using the repository's pinned Terraform and provider selections, and creates a saved plan. A simplified job is:

```sh
terraform version
terraform init -input=false
terraform plan -input=false -out=tfplan -var-file=staging.tfvars
terraform show -no-color tfplan > plan-review.txt
```

The exact variable file is controlled and contains no credentials. The pipeline stores `tfplan` as a restricted artifact and exposes the human-readable review output to the change approvers. The approval record refers to the source commit and the artifact identifier. A separate apply job retrieves the artifact and uses the same Terraform version, operating system, architecture, initialized directory, provider packages, and absolute path.

```sh
terraform apply -input=false tfplan
```

If the artifact expired, the commit changed, the provider lock file changed, or the execution environment cannot be reproduced, the job stops. It regenerates the plan from the approved revision and requests review again. It does not fall back to `terraform apply -auto-approve`.

For a small noncritical test stack, the team may instead use `terraform apply -input=false -auto-approve` after validation. The stack has no production data, isolated credentials, and an automatic cleanup policy. That decision is a risk choice, not a way to remove review from a production change window.

| Workflow choice | What it provides | Main control to preserve |
|---|---|---|
| Plan then apply saved plan | Applies the exact saved proposal | Protect artifact and reproduce its environment |
| Fresh plan during apply | Calculates actions at execution time | Approval must occur after the new plan exists |
| Automatic approval | Removes interactive approval | Restrict to accepted low-impact environments |
| HCP Terraform remote run | Centralizes runs, state, and approvals | Review the remote run and its workspace context |

:::predict A pull request pipeline saves a plan artifact after review. The apply job starts on another runner, checks out the same commit, and creates a new plan immediately before applying. The second plan differs because a shared network changed during the approval wait. The team says the commit identity guarantees the approved change. What does the evidence show?
The commit identity does not guarantee plan identity. A saved plan captures the proposal produced from the configuration and observed infrastructure at planning time, while a later planning run observes a changed network and creates a different proposal. The apply job should apply the reviewed saved plan when the workflow requires approval of that exact proposal, with the artifact protected because it can contain sensitive data. If the environment has changed enough to invalidate the review, stop and generate a new plan for approval. Retain the commit, plan artifact identity, review record, and apply result together. The changed network is evidence that re-planning altered the proposed operation, so the second plan cannot inherit approval merely because source control stayed on the same commit.
:::

```oca-lab
{
  "id": "terraform-advanced-027-branch",
  "type": "branch",
  "title": "Preserve the reviewed plan",
  "prompt": "The approved saved plan was created from commit abc123. Before apply, the shared network changes. The apply job checks out abc123 but generates a new plan with different actions. What is the correct decision?",
  "start": "review",
  "nodes": {
    "review": {
      "prompt": "The approved saved plan was created from commit abc123. Before apply, the shared network changes. The apply job checks out abc123 but generates a new plan with different actions. What is the correct decision?",
      "choices": [
        {
          "label": "Stop for renewed review because the new plan is not the approved saved proposal.",
          "verdict": "best",
          "outcome": "Evidence-based response selected",
          "explain": "Infrastructure changed between planning and apply, so identical source does not mean identical proposal.",
          "next": "followup"
        },
        {
          "label": "Apply the new plan because its source commit matches the reviewed commit.",
          "verdict": "avoid",
          "outcome": "The operational risk remains",
          "explain": "Source identity cannot make a newly generated proposal equal to the approved plan."
        }
      ]
    },
    "followup": {
      "prompt": "The new proposal is reviewed and approved, and its saved plan artifact is access restricted. What should apply consume?",
      "choices": [
        {
          "label": "Run plan again during apply and use the fresh result without review.",
          "verdict": "avoid",
          "outcome": "The operational risk remains",
          "explain": "A fresh plan could contain actions that were never reviewed."
        },
        {
          "label": "Apply the newly approved saved plan artifact and retain its review and run identity.",
          "verdict": "best",
          "outcome": "Applying the saved reviewed plan preserves proposal identity.",
          "explain": "A fresh plan could differ from the artifact the reviewer approved."
        }
      ]
    }
  },
  "trademark": "Terraform is a trademark of HashiCorp, Inc. OpenCert Academy is not affiliated with or endorsed by HashiCorp."
}
```

:::warning Common pitfalls
- **Leaving prompts enabled in CI.** Use `-input=false` and provide required inputs through controlled channels.
- **Approving a summary, then applying a different plan.** Tie approval to the plan artifact and source revision.
- **Publishing raw plans to broad audiences.** Restrict artifacts because they can contain state and variable data.
- **Planning and applying with different provider packages.** Preserve the initialized directory and dependency selections.
- **Switching accounts between plan and apply without checking.** Confirm both identities target the same intended account and resources.
- **Using `-auto-approve` to avoid pipeline design.** Keep it for isolated environments where unintended changes and downtime are accepted.
:::

:::exam-lens Exam focus
- Select noninteractive flags and input sources for an automated run.
- Distinguish plan generation from applying a saved plan.
- Identify why plan artifacts and initialized directories need restricted, reproducible handling.
- Recognize the effects of changing Terraform, provider plugins, platform, or working directory between stages.
- Choose manual review or automatic approval based on environment impact and accepted risk.
:::

## Summary

- CI should fail clearly when required input is missing, rather than wait for a prompt.
- A saved plan allows apply to use the proposal that was reviewed.
- Plans and initialized workspaces can hold sensitive configuration and state information.
- Cross-machine apply requires a compatible, reproducible execution environment.
- Production changes with destructive potential should retain human review.
- State locking coordinates concurrent runs but does not approve their actions.
