---
id: tf-l-6c
exam: terraform-004
exam_version: Terraform 1.12
objective_ids:
- tf-6c
lang: en
title: Configure and migrate a remote backend
summary: Move state to a shared backend with a reviewed configuration, secure credentials,
  and a verified migration.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/terraform/language/backend
  title: Backend Configuration
  checked: '2026-12-12'
  expect:
  - backend defines where Terraform stores its state data files
- url: https://developer.hashicorp.com/terraform/language/state
  title: Terraform State
  checked: '2026-12-12'
  expect:
  - Terraform expects a one-to-one mapping between configured resource instances and
    remote objects.
- url: https://developer.hashicorp.com/terraform/language/state/locking
  title: State Locking
  checked: '2026-12-12'
  expect:
  - State locking happens automatically on all operations that could write state.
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
A small infrastructure team has one Terraform state file on an engineer's laptop. A CI runner now needs to deploy the same environment, and another engineer needs to review plans. They decide to use a remote backend. The migration must preserve the state-to-object mapping, prevent secret leakage, and ensure the runner and humans target the same workspace.
:::

## What you need to know

A backend defines where Terraform stores state and how Terraform performs state operations. A remote backend keeps state outside the local working directory and can make it available to multiple authorized users or automation. Backend types have different configuration fields, authentication methods, workspace models, encryption and locking capabilities. “Remote” is a category, not a guarantee that every backend behaves identically.

A backend block belongs inside the top-level `terraform` block. Backend configuration is intentionally static. It cannot refer to input variables, locals, data sources, or resource attributes because Terraform must initialize the backend before evaluating the rest of the configuration. This ordering means environment-specific backend values are commonly supplied through partial configuration, command-line configuration files, environment credentials, or the backend service's identity mechanism.

Credentials should not be embedded in version-controlled backend configuration. Prefer the backend's documented environment or identity mechanism, such as a workload identity for automation or a credential chain appropriate to the provider. Keep access least-privileged and separate read or plan access from write permissions where the backend supports it. State may contain sensitive values, so protect access to the state object and its history, not only to the source repository.

Initialization configures a backend for the working directory. When the backend block changes, Terraform detects a backend configuration change during initialization. The operator can reconfigure or migrate state depending on the intended operation. Migration copies existing state to the newly configured backend; it does not recreate infrastructure. The source and destination must be unambiguous. Preserve a backup and inspect the resulting state location before enabling concurrent team use.

A remote backend's workspace behavior matters. Some backends map Terraform workspaces to separate keys or named workspace objects. Others provide their own workspace model. Confirm how the selected backend identifies each state before choosing environment names. A production run using the development workspace can be dangerous even when credentials and configuration are otherwise correct. CI should make workspace selection visible in logs and approvals.

Partial backend configuration lets a team keep non-secret, stable settings in configuration while supplying environment-specific values during `terraform init`. A backend configuration file can be passed with `-backend-config=...`; treat files containing credentials as secrets and avoid committing them. Some backend settings are persisted in local `.terraform` metadata after initialization. Do not assume a clean working directory contains no sensitive backend details; follow the backend's credential recommendations and protect runner workspaces.

Backend migration is a state operation and deserves a change record. Freeze writes to the old state, back it up, initialize the new backend, approve state copying, then verify the destination and current workspace. Make sure no second runner can write to the old location. Only after a no-change plan from the new backend and access checks succeed should the team reopen deployments. If a migration is interrupted, do not blindly repeat it. Establish which copy is authoritative and reconcile deliberately.

## How it works in practice

For a backend that uses a top-level `backend` block, the structure is generally:

```hcl
terraform {
  backend "remote" {
    organization = "example-org"
    workspaces { name = "payments-prod" }
  }
}
```

The example uses the remote backend. Its organization and workspace names are configuration, not credentials. The exact backend type and fields must match the team's chosen service. Never put a real token in this file. Configure credentials using the backend's current official guidance and the runner's secret or identity facility.

A controlled migration can be staged as follows:

1. Announce a short write freeze for the old workspace and stop CI applies.
2. Save a protected state backup and record the old workspace and backend identity.
3. Add the reviewed backend configuration and run `terraform init` from the intended root directory.
4. Review the migration prompt and confirm the source and destination. Use the documented `-migrate-state` flow when migrating existing state; use `-reconfigure` when intentionally changing backend metadata without copying state.
5. Run `terraform workspace show` and inspect a plan from the new location. Confirm it does not propose recreating the managed estate.
6. Update CI credentials and workspace selection, then test access using the minimum required role.
7. Resume writes only after the team agrees which location is authoritative.

`-migrate-state` and `-reconfigure` serve different purposes. The former attempts to copy state to the newly configured backend. The latter discards the local cached backend configuration and initializes the current configuration again. Neither is a substitute for a backup or for understanding the current and destination states. If Terraform reports a mismatch or ambiguous state, stop and investigate.

## Comparison

| Backend concern | Configuration decision | Verification evidence |
|---|---|---|
| State identity | Backend type, organization, bucket or key, workspace | Team can name the exact production state target |
| Credentials | Environment, workload identity, or provider credential chain | No token appears in Git or command history |
| Migration | Copy state or only reconfigure local metadata | Source backup and destination state are accounted for |
| Locking | Confirm support and behavior for the selected backend | Concurrent write test or documented backend behavior |
| Access | Define who can read, plan, and write | Runner and human roles are least-privileged |
| Recovery | Define backup and restore process | Restore procedure has been reviewed without competing writers |

Backend selection is both a configuration decision and an operations design. A syntactically valid block alone does not establish availability, security, or correct environment isolation.

### Worked diagnostic: prove the backend destination before migration

A local configuration is being connected to a remote workspace, and `terraform init` offers to migrate state. The destination workspace already has a state version from an earlier pilot. Do not accept the prompt based only on the workspace name. Confirm the organization, backend or workspace identity, existing state owner, and whether the pilot objects overlap with the local state. Capture the approved source and destination and follow the selected backend's migration procedure. If the destination belongs to another configuration, stop and resolve ownership rather than merging or overwriting state. After migration, verify the workspace selection and inspect a plan before apply. Treat backend credentials as protected inputs, not values to paste into configuration or a ticket.

:::predict `terraform init` offers to migrate local state to a remote workspace, but that workspace already has a state version from a pilot. What must be verified before accepting the migration?
Verify the exact organization and destination workspace, inspect who owns its existing state and whether it overlaps the local objects, and confirm the approved migration path. If ownership is unclear, stop. After migration, verify the selected workspace and review a plan before any apply.
:::

:::warning Common pitfalls
- Putting credentials into the backend block and committing them. Use a protected identity or secret mechanism.
- Referencing variables in backend configuration. Backend initialization precedes normal expression evaluation.
- Choosing a remote backend without checking how it names workspaces. Confirm state identity for each environment.
- Running `init -reconfigure` when state must be copied. Select the migration behavior that matches the actual goal.
- Allowing old and new backends to accept writes during migration. Freeze the old location and establish one authority.
- Treating migration success as proof of correct access. Confirm the workspace and plan from the destination.
:::

:::exam-lens Exam focus
- Identify the role and placement of a backend block.
- Explain why backend configuration cannot use ordinary Terraform expressions.
- Choose an appropriate credential delivery method without committing secrets.
- Distinguish copying state during migration from reconfiguring backend metadata.
- Plan a migration with a backup, write freeze, destination verification, and clear workspace identity.
:::

## Summary

- Backends control state storage and state operations.
- Backend configuration initializes before normal Terraform expressions.
- Credentials and state access require separate security controls.
- Migration must preserve a single authoritative state and verified workspace.
- Confirm the selected backend's locking, workspace, and recovery behavior.
