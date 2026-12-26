---
id: tfadv-l-010
exam: terraform-advanced
exam_version: Terraform 1.6
objective_ids:
- terraform-advanced-1e
lang: en
title: Import and move resources without losing their identity
summary: Bind existing objects to configuration and preserve state identity through safe refactors.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/terraform/cli/import
  title: Import existing infrastructure resources (HashiCorp)
  checked: '2026-12-13'
  expect:
  - import existing resources
  - manually write a resource configuration block
- url: https://developer.hashicorp.com/terraform/cli/commands/state/mv
  title: terraform state mv command reference (HashiCorp)
  checked: '2026-12-13'
  expect:
  - Moving Resources
  - state mv
- url: https://developer.hashicorp.com/terraform/language/state
  title: State (HashiCorp)
  checked: '2026-12-13'
  expect:
  - one-to-one mapping between configured resource instances and remote objects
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
A healthcare analytics team has a production object storage bucket created years ago by a deployment script. The bucket now needs encryption and lifecycle management through Terraform, but recreating it would interrupt data ingestion and risk retained records. In a separate cleanup, the team is renaming a Terraform resource to match a new module layout. Both changes require protecting the binding between a Terraform address and the existing remote object.
:::

## What you need to know

### Import adds a binding, not a complete design

Importing an object tells Terraform which remote object belongs to a configured resource instance. It does not automatically make the configuration a complete description of that object in every workflow. With the single-resource `terraform import` command, first write the resource block that describes the target address. The import operation then associates the provider-specific remote identifier with that address in state. The object remains in place during import.

HashiCorp documents more than one import workflow. The CLI command imports one resource and runs locally. Configuration import blocks can import multiple resources as part of the ordinary plan and apply workflow. They also allow generated configuration for review in supported workflows. Choose based on whether the job is a single controlled adoption or a repeatable, reviewable batch. In either case, check that the provider supports importing that resource type and consult its documentation for the required identifier format.

After import, run a normal plan and compare the result with the intended ownership boundary. If the HCL omits important non-default settings, Terraform may propose changing the object. Add the values that the team intends to manage, or explicitly decide that a field can remain provider-computed. Never apply an import followed by an unexplained destructive plan. The purpose of adoption is to establish controlled management, not to trigger an accidental recreation.

### Preserve one-to-one state relationships

Terraform expects each managed remote object to have one corresponding resource instance in state. Importing the same remote object into a second address can violate this relationship. Likewise, removing a binding does not delete the remote object, but leaving the object unmanaged may create an ownership gap. Before an import, search the correct workspace's state for the remote object and confirm that another configuration does not already own it.

Resource addresses can change during refactoring. For example, a top-level resource may move into a module. If Terraform sees only the old address disappear and a new address appear, it can interpret that as destroy and create. A state move communicates that the same remote object has a new address. For code refactors, a `moved` block can record the address transition in configuration so plans can recognize it. The CLI `terraform state mv` command is another controlled option, especially for state operations that cannot be represented in a configuration migration.

Treat address changes as coordinated changes. If one teammate applies configuration before the state has been migrated, Terraform may plan destructive replacement. Reviewers should confirm the old and new addresses, the selected backend, and the planned action. In shared environments, coordinate the refactor so another run does not operate with a partially migrated configuration. Keep a recoverable state version through the backend's normal process.

### Choose the state operation by intent

Import, move, remove, and refresh solve different problems. Import establishes management for an existing object that has no binding in the intended state. Move preserves management while changing the Terraform address. Remove forgets a binding while leaving the remote object alone. Refresh-only records externally changed values. Confusing these operations can lead to duplicate ownership, unexpected deletion proposals, or unmanaged production resources.

| Need | Appropriate operation | Remote object effect |
|---|---|---|
| Adopt an existing untracked object | Import | Keeps object; adds a state binding |
| Rename or relocate a managed address | `moved` block or `terraform state mv` | Keeps object; changes address binding |
| Stop managing an object but retain it | `removed` block or supported state removal workflow | Keeps object; removes binding |
| Record an intentional remote edit | Refresh-only plan and apply | Keeps object; updates state observation |
| Change remote values to match code | Normal plan and apply | Updates or replaces object as proposed |

## How it works in practice

Suppose the provider documents that the existing bucket is imported by its bucket name, `clinical-archive-prod`. The team writes a resource declaration and imports into the exact address intended for long-term ownership:

```hcl
resource "example_bucket" "archive" {
  name = "clinical-archive-prod"
}
```

```shell
terraform import example_bucket.archive clinical-archive-prod
terraform plan
```

The provider type and ID above are illustrative. In production, use the actual provider's import documentation because identifier formats differ. The plan is the important verification step. It reveals which attributes in configuration differ from the imported object and whether any action would update or replace it. The operator adds the intended encryption, retention, and tags in code, then reviews the next plan with the data owner. A successful import alone does not demonstrate that the resource is safely configured.

For a refactor, assume `example_bucket.archive` is moving into `module.storage`. A declarative migration can preserve identity:

```hcl
moved {
  from = example_bucket.archive
  to   = module.storage.example_bucket.archive
}
```

The exact module address depends on the module's resource labels. After adding the block and changing the configuration, run a plan. The expected result is a recognized move rather than an unrelated destroy and create. Keep the migration block for the period needed by the supported deployment fleet and team process. Do not remove it merely because one operator has applied it locally; other workspaces or branches may still need the mapping.

If the team uses the CLI state move, review the address spelling and workspace before executing it:

```shell
terraform workspace show
terraform state mv \
  example_bucket.archive \
  module.storage.example_bucket.archive
terraform plan
```

The state command changes Terraform's binding; it does not rewrite the HCL. Therefore both the configuration refactor and state transition must agree. Keep the sequence documented and avoid concurrent applies during the migration. If the resulting plan proposes replacement, stop and inspect addresses, provider identity, resource IDs, and the migration record. Do not try to repair an unexpected result by repeatedly importing the same object.

Use the state command interface instead of editing the JSON file. The state format is an implementation detail, and HashiCorp says the CLI insulates operators from internal format changes. Record the before and after addresses in the change request, and keep the plan output and state version according to access controls. State and plan artifacts can contain sensitive attributes even when terminal display hides them.

:::predict An existing bucket is present in the provider account, while the intended Terraform address is absent from state. A second workspace already lists the same bucket identifier. Is it safe to import into the first workspace?
Not until ownership is resolved. Terraform expects a one-to-one binding, and the other workspace evidence suggests the object may already be managed. Confirm the authoritative workspace and configuration owner, then select an adoption or ownership transfer process that avoids binding the same remote object twice.
:::

:::warning Common pitfalls
- **Assuming import writes complete HCL.** Define the intended resource and inspect a normal plan after import.
- **Using an undocumented ID format.** Check the specific provider resource page before importing.
- **Importing an already-managed object again.** Search state and confirm the owning workspace first.
- **Treating a state move as an HCL edit.** Update configuration and verify both addresses in the resulting plan.
- **Removing the old address without a migration.** Terraform may plan destruction and creation instead of recognizing a rename.
- **Editing state JSON manually.** Use documented commands and preserve backend recovery points.
:::

:::exam-lens Exam focus
- Select import for an existing object that lacks a binding in the intended state.
- Distinguish importing an object from generating or completing its desired configuration.
- Explain why state moves preserve identity through resource and module refactors.
- Recognize the risk of duplicate bindings or an unreviewed destroy and create plan.
:::

## Summary

- Import establishes a state binding for an existing remote object.
- Provider documentation defines resource import support and identifier formats.
- A post-import normal plan reveals configuration gaps and potential changes.
- State moves preserve object identity when addresses change during refactoring.
- Verify workspace, addresses, and plan actions before any state migration.
