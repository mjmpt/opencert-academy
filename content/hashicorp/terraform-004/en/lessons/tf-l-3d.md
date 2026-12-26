---
id: tf-l-3d
exam: terraform-004
exam_version: Terraform 1.12
objective_ids:
- tf-3d
lang: en
title: Generate and review an execution plan
summary: Use speculative and saved plans to inspect intended changes, detect risk,
  and pass an approved plan to automation.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/terraform/cli/commands/plan
  title: Terraform plan command reference
  checked: '2026-12-12'
  expect:
  - terraform plan command creates an execution plan, which lets you preview the changes
- url: https://developer.hashicorp.com/terraform/cli/commands/apply
  title: Terraform apply command reference
  checked: '2026-12-12'
  expect:
  - terraform apply command executes the operations proposed in a Terraform plan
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
A regional operations team changes a production network module to add a subnet for a new application tier. The pull request is approved, but the release engineer must prove that the proposed run changes only the intended network objects. A speculative plan supports review, while a saved plan is appropriate when a controlled pipeline must apply the reviewed operations.
:::

## What you need to know

### Purpose and decision boundary

Terraform plan is a decision point between configuration and action. Terraform compares configuration with prior state and refreshed remote objects, then proposes operations. The plan is not a promise that the remote system will remain unchanged. An operator can make an out-of-band edit after the plan, and a later planning step can produce a different result. Treat a plan as evidence tied to a moment, a configuration revision, input values, workspace, and backend.

### Operational behavior

A speculative plan is produced when terraform plan runs without -out. It describes the expected effect and does not itself execute changes. This makes it suitable for a pull request where reviewers need to see additions, updates, replacements, and deletions before approval. A saved plan is produced with -out=FILE. The file is opaque, and terraform show can render it for inspection. Passing that file to terraform apply executes its planned operations without a second approval prompt.

Read the action markers and the resource addresses, then inspect consequential attributes. A replacement can be more disruptive than an in-place update because it can interrupt service or change an address. A deletion can be hidden among many additions in a large plan. Confirm the selected workspace and variables, and correlate the plan with the intended change request. Use a fresh final plan when a speculative review is old or the target may have changed.

### Inputs, scope, and review

Saved plan files are sensitive artifacts. The plan may contain full configuration and values for sensitive attributes even when terminal output masks them. Store it in a restricted pipeline artifact location, limit retention, and avoid attaching it to a broadly visible issue. A plan filename is a local convention, not a standardized interchange format. Avoid a .tf suffix because Terraform treats that extension as configuration source.

The plan command accepts options that affect planning decisions, such as -var-file and -replace. Those options belong on the planning command. In saved-plan mode, apply accepts the plan file and does not accept additional planning options because the plan already records the decisions. Mixing fresh flags with a saved artifact would undermine the review boundary.

## How it works in practice

The operations team is reviewing a network change before its maintenance window. Generate a speculative plan first, then save the candidate artifact for the gated job.

```shell
terraform plan -var-file="production.tfvars"
terraform plan -out="network-change.tfplan" -var-file="production.tfvars"
terraform show "network-change.tfplan"
# In the gated deployment job, after review:
terraform apply "network-change.tfplan"
```

For the network change, the engineer runs terraform plan in the correct root module and checks the summary and each address. Reviewers verify that the expected subnet is added, existing route tables are not replaced, and no unrelated object is destroyed. Once the source commit and plan artifact are associated, the pipeline can consume that artifact. If review requests configuration edits, discard the artifact and create a new plan from the revised commit.

### Interpret the result

A plan can include unknown values that will only be known after provider operations. Unknown does not mean incorrect, but it affects the review: identify which downstream attributes depend on those values and whether they can alter scope. A plan also reflects provider behavior and state available at planning time. It does not replace policy checks, application tests, or an approval process for production access.

Targeting a resource is not a general way to make a plan safer. It can leave related configuration changes unapplied and create an incomplete view of the desired graph. Use normal whole-configuration planning for routine changes. Reserve exceptional targeting for narrowly understood recovery situations and follow it with a normal plan to reconcile the full configuration.

### Review evidence and handoff

When a plan is unexpectedly large, stop before apply. Check that the backend and workspace are correct, that state is present, and that provider versions and variables match the expected environment. A missing or wrong state context can make existing infrastructure appear new or unmanaged. Do not solve a context problem by accepting a large plan; determine why Terraform sees that context first.

A review record should identify the commit, workspace, plan summary, notable replacements or deletes, and the approval. This makes the decision auditable without pretending that a plan is immutable truth about future infrastructure. In an automated workflow, bind the plan artifact to the exact source revision and protect it like configuration data that may expose secrets.

A useful review separates the operation count from the significance of each operation. One deletion of a shared route can matter more than ten harmless tags, while a replacement of an address-bearing resource may change downstream references. Read the full action and the changed attributes for every important address. Confirm whether an in-place update is supported by the provider and whether the service tolerates its effect. If a replacement is proposed unexpectedly, compare the configured identity fields with the prior configuration and inspect whether a value became unknown or changed. This turns the plan from a colored summary into a change analysis tied to service behavior.

## Comparison

| Command form | Effect | Good fit |
| --- | --- | --- |
| terraform plan | Creates a speculative plan and displays proposed changes | Pull request review |
| terraform plan -out=FILE | Writes an opaque plan artifact for later use | Controlled automation |
| terraform show FILE | Displays a saved plan in readable form | Artifact inspection |
| terraform apply FILE | Executes operations recorded in that saved plan | Approved deployment |


### Diagnostic review

### Worked diagnostic: the saved plan targets the wrong workspace

A reviewer approved a saved plan for the staging network. The deployment job is configured to apply the file, but the run log shows the workspace is `production`. The plan summary includes a subnet deletion and no staging resource addresses. A saved plan is an executable record of previously calculated operations; the operator should not assume that a friendly filename or approval comment changes its target. The workspace discrepancy is a stop condition.

Prevent the apply and preserve the plan digest, run ID, source commit, backend identity, workspace output, variable-file identity, and rendered `terraform show` output. Verify the plan’s target through the workflow records and compare it with the staging change ticket. Do not attempt to alter the saved plan or add planning flags to the apply command. If the plan was created in production by mistake, quarantine it and notify the reviewer. Select the staging context, generate a fresh plan, inspect all resource actions, and bind approval to that new artifact. Ensure the apply job uses the same source revision and context and cannot substitute another file.

A plan review should include environment identity, important addresses, action markers, and artifact identity. Store the saved plan in a restricted location because it may contain sensitive values. After apply, verify the intended staging objects through both Terraform state and provider inspection. If the plan and workspace cannot be tied together confidently, the correct decision is to stop and reproduce the evidence, not to infer the target from its filename.
:::predict Evidence: the approved file is called `staging.tfplan`, but the apply job log says workspace `production` and the plan shows a subnet deletion. What should happen next?
Block apply and preserve the plan and run context. Verify where it was created; quarantine a mismatched artifact, then generate and review a new plan in staging and bind apply to that exact file.
:::

```oca-lab
{
  "id": "tf-l-3d-saved-plan-wrong-workspace",
  "type": "branch",
  "title": "Stop a saved plan with the wrong target context",
  "prompt": "Use the run record and plan contents to establish the correct target before execution.",
  "start": "workspace",
  "nodes": {
    "workspace": {
      "prompt": "The approved file is named `staging.tfplan`, but the deployment log says workspace `production` and its plan shows a subnet deletion. What should the operator do?",
      "choices": [
        {
          "label": "Apply because the filename and approval comment both say staging.",
          "verdict": "avoid",
          "outcome": "The verified execution context contradicts the filename.",
          "explain": "Names and comments do not prove which state and operations the saved plan contains."
        },
        {
          "label": "Add `-var-file=staging.tfvars` to `terraform apply` to override the plan context.",
          "verdict": "avoid",
          "outcome": "Saved-plan apply executes recorded operations and does not accept fresh planning decisions.",
          "explain": "Do not try to repair an artifact by adding planning options at apply time."
        },
        {
          "label": "Block execution, preserve the plan and context, verify its origin, then create a fresh staging plan if needed.",
          "verdict": "best",
          "outcome": "No destructive operation proceeds while target identity is inconsistent.",
          "explain": "Bind approval to the exact plan artifact and verified workspace.",
          "next": "artifact"
        }
      ]
    },
    "artifact": {
      "prompt": "A new staging plan is generated. What must be checked before the gated apply consumes it?",
      "choices": [
        {
          "label": "Its source revision, backend, workspace, inputs, resource actions, and digest match the reviewed run.",
          "verdict": "best",
          "outcome": "The apply job is tied to the exact reviewed operations and environment.",
          "explain": "Protect the artifact and prevent substitution between review and execution."
        },
        {
          "label": "The filename matches the prior plan, regardless of digest.",
          "verdict": "avoid",
          "outcome": "A reused filename can identify different contents.",
          "explain": "Use immutable run and artifact identity, not a local name alone."
        },
        {
          "label": "Only that `terraform show` exits successfully.",
          "verdict": "avoid",
          "outcome": "Readable output does not establish correct target or acceptable actions.",
          "explain": "Review the target and each consequential operation against the approved request."
        }
      ]
    }
  }
}
```
:::warning Common pitfalls
A speculative plan is useful during code review because it describes the effect of a revision without applying it. It can become stale when configuration, inputs, state, provider behavior, or remote objects change. A saved plan created with -out is the artifact an automation workflow can review and pass to apply. Inspect it with terraform show, protect it because it may contain sensitive data, and bind approval to the same revision and context.
:::

:::exam-lens Exam focus
For an unexpected deletion, follow the resource address into its configuration and compare the relevant key or lifecycle argument with prior state. A rename can appear as destroy plus create unless Terraform can associate the old and new addresses. Decide whether this is a real migration, a key change, or a wrong workspace before approval. The plan's action symbol is a prompt for investigation, not a substitute for impact analysis.
:::

## Summary

- A speculative plan previews proposed actions without applying them.
- A saved plan records operations for later review and execution.
- Resource addresses and action markers help identify replacement or deletion risk.
- Bind approval to the same code, workspace, and inputs used to create the plan.
- Protect saved plans because they can contain sensitive values.
