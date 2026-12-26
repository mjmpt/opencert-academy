---
id: tfadv-l-026
exam: terraform-advanced
exam_version: Terraform 1.6
objective_ids:
- terraform-advanced-3b
lang: en
title: Migrate and operate remote state safely
summary: Plan backend changes, migrate existing state deliberately, and diagnose access or lock failures without
  creating competing state histories.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/terraform/cli/commands/init
  title: terraform init command reference
  checked: '2026-12-13'
  expect:
  - Either -reconfigure or -migrate-state must be supplied
  - This command is always safe to run multiple times
  - Backend Initialization
- url: https://developer.hashicorp.com/terraform/language/backend
  title: Backend block configuration overview
  checked: '2026-12-13'
  expect:
  - A configuration can only provide one backend block
  - leave credential-related arguments unset
  - multiple people access the state data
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
A software company is moving a production Terraform root from a build server's local disk to an approved remote backend. The server has applied changes for two years, and the state maps critical database and network objects. A first attempt to edit the backend block caused `terraform init` to request a migration decision. The change manager needs a safe sequence that preserves the state history, stops concurrent writers, and provides evidence that the new location is authoritative.
:::

## What you need to know

### A backend change changes where Terraform finds state

Terraform initializes its backend from the root configuration. The backend is not an ordinary managed resource. Changing the backend declaration changes the location Terraform uses for state and requires an explicit initialization decision when an existing working directory has been initialized already.

Two options serve different intents. `terraform init -migrate-state` attempts to copy existing state to the newly configured backend. Use it when the team intends to move the existing state history to a new location. `terraform init -reconfigure` discards the prior backend association in the working directory and initializes against the new settings without migrating existing state. Use it only when the team intentionally wants to connect this working directory to a backend whose state is already correct, or otherwise has a documented reason not to migrate. Neither option should be selected just to make a prompt disappear.

Before either action, stop apply jobs and communicate a maintenance window to state users. Determine the source backend, destination backend, active workspace, state key, and whether state already exists at the destination. Make a protected backup of the source state through the approved procedure. Establish which copy is authoritative. If both locations contain state, compare their provenance and timestamps with the change history. Blindly overwriting either copy can cause Terraform to forget real objects or act on the wrong environment.

### Migration is an operational change

Migration changes the shared record Terraform consults for resource ownership. The change plan should name source and destination, operator, maintenance window, backup, rollback path, and validation steps. Ensure no automation initializes or applies the root midway through the move.

Use the backend's locking mechanism for regular operations and verify permissions before migration. Locking coordinates Terraform clients, not out-of-band changes or direct edits to state. Access control and coordination remain necessary. If a lock appears stale, prove that no run owns it before removing it.

After migration, initialize a clean checkout with the same settings. Verify the workspace and backend path, then inspect a plan for unexpected creates or deletes. A large plan can indicate Terraform read a different or empty state. Do not apply it. Compare state identity and backup, then correct the backend selection or restore the intended state.

### Keep backend configuration reproducible without secrets

Backend arguments cannot use variables, locals, or data sources. Teams often manage distinct environments with distinct root configurations or provide partial backend configuration during initialization. In either case, record the final backend identity in the deployment workflow and ensure every engineer and runner selects the same values. A developer's local metadata can retain previous settings, so a clean runner is a useful parity check.

Credentials should be supplied through the target platform's normal mechanisms, not stored in `.tf` files or committed backend configuration. Use the same identity model the team approved for provider operations only when that model has the necessary backend permissions. Provider access and backend access are separate: successful authentication to create a cloud resource does not prove that the runner can read or lock the state object.

Automation should fail closed if backend initialization cannot reach the expected state. It should not silently fall back to a local file or a different key. Review command output and logs for state identifiers and credentials. Do not publish raw state as an artifact. If saved plans are retained, apply the organization's access and retention controls because a plan can expose values derived from configuration and state.

### Diagnose backend problems by layer

An initialization error usually points to a specific layer: malformed backend settings, missing credentials, insufficient storage permissions, an unavailable endpoint, or an unexpected prior backend association. Read the error before changing configuration. Check the caller identity and target bucket or service, then validate read, write, and lock operations with the scoped identity.

A permission failure is not fixed by broadening the state key. A lock conflict is not fixed safely by disabling locking. A migration prompt does not mean state is corrupt. Check backend identity, authentication, and state contents separately to avoid creating another state lineage.

## How it works in practice

The company's existing local state is on the build server. The platform team provisions a destination bucket, enables versioning, and gives a migration identity permission to read the old state and write the destination. The infrastructure team pauses scheduled runs and confirms that no engineer is applying changes.

The root configuration changes from the default local backend to the destination:

```hcl
terraform {
  backend "s3" {
    bucket       = "oca-app-prod-state"
    key          = "payments/prod/terraform.tfstate"
    region       = "us-east-1"
    use_lockfile = true
  }
}
```

The values are examples and must match approved infrastructure. The S3 bucket is provisioned before Terraform initializes this root. Credentials come from the migration runner's environment or identity configuration, not from this block.

The operator first records the old workspace and confirms the current state backup. Then the operator runs:

```sh
terraform workspace show
terraform init -migrate-state
terraform workspace show
terraform plan -out=post-migration.tfplan
```

The first workspace check documents the active state. `init` migrates it when the operator confirms the displayed source and destination. The second check confirms workspace selection. The plan validates the move; it should not show broad creates or destroys solely because of the backend change.

If the run instead targeted a new, empty destination that already contains the correct state, the team might choose `-reconfigure` after verifying that fact. That option does not copy the old local state. The owner must explicitly decide what happens to the old copy and demonstrate that the new backend has the correct resource mappings. A reconfiguration is not a shortcut for moving state.

| Situation | Initialization choice | Required evidence before proceeding |
|---|---|---|
| Moving the current state to a new backend | `-migrate-state` | Source and destination identified, backup verified, writers paused |
| Connecting to an already-populated correct backend without copying local state | `-reconfigure` | Destination state identity and ownership confirmed |
| Unsure which copy is authoritative | Stop and investigate | Run history, backup, active workspace, and state provenance reviewed |
| A lock may belong to a live run | Wait and identify the run | Automation status and lock owner checked |
| Plan shows resources as new after migration | Do not apply | Backend path, workspace, and state object checked |

After the reviewed plan matches expectations, the change manager records the destination path and recovery procedure, then resumes automation. The platform group removes temporary migration access according to its access review. The previous state copy is retained or disposed of under the organization's data policy. This sequence gives the team a clear point to stop if the state identity is wrong.

:::predict During a backend migration, the old local state lists 42 managed objects and the destination backend shows no state. A teammate ran initialization with reconfiguration on their workstation and now sees a plan proposing many creations. Another person says the migration is complete because initialization succeeded. Which evidence is more important?
The empty destination and creation-heavy plan show that the authoritative state has not been established there. Successful initialization alone confirms backend setup, not that the existing state was copied. Reconfiguration changes which backend a working directory uses; it is not evidence of state migration. Stop all writers, preserve the old state and its backup, then repeat initialization with the explicit state migration path and review the prompts and result. Confirm the destination state contains the expected resource addresses before planning again. A plan that proposes recreating 42 known objects is a stop signal. Do not apply it to make the destination look populated, because that can create duplicates or disturb existing infrastructure.
:::

:::warning Common pitfalls
- **Choosing a migration option from the prompt without checking intent.** Decide whether state must move or whether the working directory should only be reconnected.
- **Migrating while a scheduled apply is running.** Pause writers and verify that no operation is active before changing the backend.
- **Reconfiguring to an empty destination and assuming state moved.** Confirm the destination's resource mappings before planning.
- **Applying a large plan after the move.** Treat unexpected creates and deletes as evidence of a wrong state selection, then investigate.
- **Assuming provider login proves backend access.** Test the backend identity and its specific read, write, and lock permissions.
- **Removing a lock because it looks old.** Identify and stop its owner through the run system before using the documented stale-lock process.
:::

:::exam-lens Exam focus
- Explain why a backend change requires a deliberate initialization action.
- Select `-migrate-state` when moving existing state and `-reconfigure` when intentionally reconnecting without migration.
- Identify the risks of concurrent operations and an incorrect destination state.
- Diagnose authentication and storage permission failures separately from provider failures.
- Use a post-migration plan as validation and stop when it indicates a different or empty state.
:::

## Summary

- Backend configuration determines which state location Terraform initializes.
- `-migrate-state` moves existing state to the new backend.
- `-reconfigure` initializes against new settings without copying the prior state.
- Pause writers, preserve a backup, and verify state identity before and after the change.
- A surprising plan after migration is a stop signal, not a reason to apply.
- Keep credentials outside backend configuration and test backend access directly.
