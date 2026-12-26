---
id: tf-l-2d
exam: terraform-004
exam_version: Terraform 1.12
objective_ids:
- tf-2d
lang: en
title: Use state to connect configuration with managed objects
summary: Use state to connect configuration with managed objects.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/terraform/language/state
  title: State
  checked: '2026-12-12'
  expect:
  - mapping between configured resource instances and remote objects
  - state
- url: https://developer.hashicorp.com/terraform/intro/core-workflow
  title: Overview of the core Terraform workflow
  checked: '2026-12-12'
  expect:
  - core Terraform workflow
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
A platform team receives an alert after a runner stops during an infrastructure apply. The cloud account contains the new database, but the next plan proposes creating another one. The on-call engineer needs to understand what state records, where it is stored, and why it must be handled as sensitive operational data before taking another action.
:::

## What you need to know

### State establishes Terraform's object mapping

Terraform state records the relationship between resource instances in configuration and remote objects managed by Terraform. For a resource such as `aws_db_instance.primary`, state records which remote database belongs to that address. The address identifies the configuration instance; the provider's remote identifier identifies the object in the platform. Terraform also stores metadata needed to track dependencies and instance details between runs.

State is not a complete cloud inventory. Objects created outside Terraform may be absent, and a state entry may refer to an object someone deleted manually. Configuration says what Terraform should manage. State says which real objects Terraform currently associates with those configured addresses. During planning, Terraform uses configuration, state, and refreshed information from the provider to calculate proposed actions. If the mapping is missing or stale, Terraform cannot safely guess that an unrelated object is the intended one.

That distinction explains the duplicate database alert. A resource existing in the console does not mean Terraform has adopted it. If the resource address has no state mapping, Terraform may propose creation. Before accepting that plan, identify the expected remote object and determine whether it belongs under this configuration. Import workflows can create the association, but they require choosing the correct address and remote identifier and then reviewing a plan.

### Backend, workspace, and locking identify the active record

A backend controls where Terraform stores state. Local execution commonly stores it in the working directory. A remote backend provides shared storage and may support coordination features such as locking. Teams must determine which backend and workspace a particular run selected. A local `terraform.tfstate` file can be irrelevant if the initialized directory is configured to use a remote backend. Likewise, a plan from one workspace says nothing about another workspace that manages a different environment.

Before recovery, compare the backend configuration, workspace, repository revision, and run identity. Look at the backend's run history or state version history where available. If another operation holds a lock or is still running, coordinate instead of forcing progress. Locking reduces conflicting writes; it does not resolve human disagreement about which change is correct. Never run two independent copies against the same objects with divergent state histories.

### State is sensitive and should be changed through Terraform

State can include resource attributes that are marked sensitive in configuration. Sensitivity normally affects display behavior; it does not mean the underlying value is absent from state. Treat raw state, backups, crash artifacts, and saved plan files as restricted operational data. Use the narrowest approved access, store backups in protected locations, and avoid pasting state into tickets or chat. A redacted excerpt or selected address and identifier is safer when it is enough to diagnose the issue.

Do not edit state JSON manually. Terraform state has internal structure and references that commands manage together. A direct text edit can leave invalid lineage, serial, dependencies, or instance data. Use documented commands for inspection, import, movement, or removal, and read each command's effect before running it. State manipulation can change Terraform's future decisions even when it makes no provider API call, so it still needs a controlled change record and backup strategy.

## How it works in practice

For the interrupted apply, the incident lead pauses any retry and confirms whether another Terraform process is active. The team checks the backend and workspace used by the failed run, then looks for the expected database address and remote identifier. This fragment shows how a resource address might be declared. It does not import an existing database or prove that this provider schema is suitable for the team's database.

```hcl
resource "aws_db_instance" "primary" {
  identifier        = "orders-primary-example"
  engine            = "postgres"
  instance_class    = "db.t3.medium"
  allocated_storage = 20
}
```

A real configuration must use arguments and values appropriate to the selected AWS provider version, account, engine, and service requirements. The snippet exists to distinguish the Terraform address `aws_db_instance.primary` from the remote identifier. The team first establishes whether the object in the account is the intended database and whether it is safe for this root module to manage it.

A read-only inspection step can show addresses currently represented in state:

```sh
terraform workspace show
terraform state list
terraform state show aws_db_instance.primary
```

`terraform state show` requires that the address already exist in the selected state. If it reports no matching instance, that does not prove the database is absent from the account. It proves only that this selected state has no matching address. The team then compares the provider's remote identifier and the run's account context with the cloud inventory. If the object is confirmed and the team decides to manage it here, use the provider's documented import workflow for the resource and Terraform version. Then inspect a fresh plan. Do not copy a command from a different provider version without checking its import syntax.

In this incident, the backend history shows that the apply's state write did not commit, while the database creation request succeeded. The team identifies the object by account, region, and identifier, confirms no other root owns it, and imports it to the address chosen by the configuration. A plan afterward should clarify whether Terraform proposes no change or additional configuration changes. If it proposes replacement or deletion, stop and compare lifecycle settings and remote attributes before proceeding. The final incident record captures the relevant state address, backend version, object identifier, and plan outcome, but excludes raw state contents.

| Evidence | What it answers | What it cannot answer alone |
|---|---|---|
| Configuration address | Which declared instance is intended | Which remote object currently matches it |
| State listing | Which addresses exist in the selected state | Whether an absent object exists in the account |
| Provider inventory | Which remote objects the identity can see | Whether Terraform owns or should manage them |
| Plan | Proposed actions from current inputs and state | Whether the proposed ownership decision is approved |
| Backend history | Which state revisions were stored | Whether a partially completed API operation occurred |


### Diagnostic review

### Worked diagnostic: state points to the wrong workspace

An operator expects a plan to update a managed subnet, but Terraform proposes creating the subnet and several related objects as new. `terraform state list` in the active context does not show their addresses. A teammate’s run record shows that the objects were previously managed from a different workspace using the same configuration. The symptom is consistent with a different state mapping, not proof that the live objects disappeared. Applying this plan could create duplicates or collide with existing names.

Stop before apply. Record the repository revision, backend identity, workspace, state lineage and serial where available through supported commands, provider account identity, and resource addresses from the prior run. Compare the current state context with the team’s authoritative run record. Use read-only cloud inventory to confirm whether the remote objects still exist and who owns them. Do not run `state rm`, `state push`, or import commands as a guess. If the active workspace is wrong, select the authorized workspace and plan again. If state migration or import is genuinely required, follow the documented process with a backup and explicit ownership approval.

Once the mapping is restored, create a fresh plan and confirm the resources are treated as the existing managed objects with only the requested changes. State connects Terraform addresses to remote identifiers; it is not a full live inventory and should be handled as sensitive data. Keep workspace and backend details visible in the run record so the next operator can reproduce the context without exposing state contents.
:::predict Evidence: the current state lists no subnet addresses, a prior run used another workspace, and live inventory shows the subnet still exists. What should be checked before planning a create?
Verify the authoritative backend and workspace against the prior run, then use read-only inventory to confirm ownership. Select the correct context or follow an approved state reconciliation process before producing a new plan.
:::
:::warning Common pitfalls
- **Assuming the cloud console is Terraform's inventory.** Compare remote objects with the selected state and configuration addresses separately.
- **Retrying after an interrupted apply without checking outcomes.** Verify process status, backend history, and remote side effects before another operation.
- **Inspecting the wrong state file.** Confirm backend and workspace before interpreting local files or state commands.
- **Hand-editing state JSON.** Use supported Terraform state workflows, preserve a backup, and review the plan afterward.
- **Sharing raw state for convenience.** State may contain sensitive attributes; provide restricted, minimal evidence instead.
- **Using force operations to clear uncertainty.** Coordinate with state owners and understand the lock or lineage issue before any override.
:::

:::exam-lens Exam focus
- Describe state as the mapping between configured resource instances and remote objects.
- Distinguish configuration, state, and the platform's full inventory.
- Predict why missing state can make Terraform propose creation for an existing object.
- Identify backend and workspace as necessary context for state inspection.
- Treat import and other state edits as controlled operations followed by plan review.
:::

## Summary

- State connects Terraform resource addresses to remote object identities.
- It is a management record, not a complete cloud inventory.
- A plan relies on configuration, selected state, and provider refresh information.
- Backend and workspace must be known before diagnosing a missing mapping.
- State can hold sensitive values, even when output marks them sensitive.
- Use supported state commands and inspect the resulting plan before applying.
