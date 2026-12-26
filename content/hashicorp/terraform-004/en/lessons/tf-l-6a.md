---
id: tf-l-6a
exam: terraform-004
exam_version: Terraform 1.12
objective_ids:
- tf-6a
lang: en
title: Understand the local backend and local state
summary: Use local state knowingly, protect its file, and recognize when its single-machine
  workflow no longer fits.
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
A consultant prototypes a small test network in a disposable lab using one workstation. Terraform writes state beside the configuration, and the engineer assumes the file is merely a cache that can be deleted after each run. A later plan proposes recreating the network because the state file was moved. The team must understand what the local backend stores, where its limits appear, and how to preserve its state safely.
:::

## What you need to know

The backend determines where Terraform stores state and how operations access it. With no explicit backend block, Terraform uses the local backend. The local backend stores state on the local filesystem, commonly in `terraform.tfstate` in the working directory. State maps configured resource instances to remote objects and retains attributes Terraform needs for later planning. It is operational data, not a disposable cache and not the infrastructure itself.

The configuration and the state have different jobs. Configuration declares desired objects and relationships. State records Terraform's current association between resource addresses and remote identifiers, plus observed attributes. Terraform uses both, along with refreshed provider data, to calculate proposed changes. Removing the state file does not delete the cloud objects. It removes Terraform's record of which objects it manages, which can lead to attempted duplicate creation or require a careful import and recovery process.

The local backend suits learning, isolated experiments, and individual workflows where the state file can be kept and protected reliably. It is a poor fit when multiple operators or automated runners need shared, coordinated access. A copy on a laptop is not automatically visible to a CI runner. Copying state files by hand introduces ambiguity about which copy is authoritative and can lose updates. A shared backend centralizes the state location and can support locking, depending on backend capabilities.

The local backend supports state locking for operations on local state in the working directory. Locking prevents concurrent Terraform operations that could write the same state from proceeding at once. Locking has a narrower purpose than access control. It does not encrypt a state file, prevent a user from reading it, or stop someone from manually editing it outside Terraform. Filesystem permissions, backups, endpoint security, and secret handling remain necessary.

State can include sensitive values returned by providers even when configuration marks values as sensitive for display. A `sensitive` marker redacts normal CLI output in relevant contexts, but it should not be treated as encryption of the state file. Keep state outside source control, restrict access to the project directory, and use a secure storage mechanism for backups. Never paste state contents into a ticket or commit them as a debugging aid.

A local backend does not require a backend block. Backend blocks are special configuration and do not accept ordinary input variables or resource references. If the team later migrates to another backend, it changes backend configuration and reinitializes the working directory. Terraform can offer to copy existing state during migration. The operator must verify the destination and preserve a backup, because the state is the inventory Terraform uses to manage the real objects.

The local backend has no remote service's availability dependency, but that does not make it automatically durable. Disk failure, workstation loss, accidental deletion, and stale copies are local operational risks. A useful backup policy identifies one authoritative workspace, takes protected copies at planned points, and tests recovery without allowing two copies to run concurrently against the same objects. For production workflows, teams typically select a remote backend with shared state and documented access controls.

## How it works in practice

In an isolated lab, the operator confirms the active directory before planning and leaves the generated state file in place. The command sequence stays explicit:

```sh
terraform init
terraform validate
terraform plan -out=lab.tfplan
terraform show lab.tfplan
terraform apply lab.tfplan
```

The state file is generated by Terraform, so it is not authored as configuration. The operator adds local state and plan files to ignore rules rather than tracking them in Git. For example, `.gitignore` can include `*.tfstate`, `*.tfstate.*`, `.terraform/`, and `*.tfplan`. A team must verify its actual filenames and workflow before adopting ignore patterns, since ignoring a file does not itself back it up or protect a copy already committed.

If a laptop is replaced, restore the authoritative state backup to the expected working directory before running a plan. Then inspect the plan carefully. If the file is missing and a remote object remains, do not immediately apply the configuration. First determine whether the object is already managed elsewhere and follow a deliberate state recovery or import procedure. A no-change plan after restoration is evidence that the restored state and configuration align at that moment, not a substitute for checking ownership and workspace identity.

For a team that has outgrown local state, backend configuration is explicit, for example:

```hcl
terraform {
  backend "remote" {
    organization = "example-org"
    workspaces { name = "network-prod" }
  }
}
```

This is illustrative syntax for the remote backend. A real migration follows the chosen backend's documentation, credentials model, and workspace rules. Running `terraform init` after a backend change makes Terraform initialize that backend and may prompt to migrate state. Confirm the destination before accepting migration.

## Comparison

| Concern | Local backend | Shared remote backend |
|---|---|---|
| State location | Local filesystem in the working directory | Backend service or configured remote storage |
| Collaboration | Each copy must be managed manually | Central state location can serve a team |
| Locking | Local operations can lock the local state | Depends on the selected backend's locking support |
| Availability | Depends on the local machine and its disk | Depends on the remote service and network access |
| Main operational risk | Lost, stale, exposed, or competing file copies | Misconfigured access, backend availability, or permissions |

The comparison is about workflow, not a claim that every remote backend has identical security or locking. Check the selected backend's documentation and operational controls.

### Worked diagnostic: recover ownership before planning

An engineer replaces a laptop and finds the configuration repository but no local state file. The cloud account still contains the managed objects, and the team has a protected state backup from the previous workstation. Do not initialize a new empty local state and apply the configuration: Terraform could propose creating objects that already exist. Confirm the intended working directory and workspace, identify the authoritative backup and its timestamp, and check whether another operator or backend already owns the same objects. Restore through the team's state-recovery process, protect the file permissions, then inspect a plan before any apply. A no-change plan supports alignment at that moment; it does not prove that the correct account or ownership boundary was selected. If shared operation is now required, plan a deliberate backend migration rather than copying state between active workstations.

:::predict The configuration is present on a replacement laptop, but its local state file is missing. The cloud objects still exist and a protected backup is available. Should the engineer initialize an empty state and apply?
No. Confirm the authoritative state, working directory, and ownership first. Restore state through the approved recovery process, then inspect a plan against the intended workspace before any apply. Do not create a second owner for objects already managed elsewhere.
:::

:::warning Common pitfalls
- Deleting `terraform.tfstate` to “reset” infrastructure. That forgets Terraform's mapping; it does not remove remote objects.
- Committing state because the configuration is already in Git. State can contain sensitive attributes and should have a separate protected storage policy.
- Calling state a cache. Terraform relies on it to connect resource addresses to remote objects.
- Copying a state file between operators and letting both run. Establish one authoritative state location before enabling shared work.
- Assuming `sensitive = true` encrypts local state. It controls display behavior, not filesystem encryption.
- Accepting a backend migration prompt without checking which state and destination are involved. Back up first and verify the resulting workspace.
:::

:::exam-lens Exam focus
- Recognize the local backend as Terraform's default when no other backend is configured.
- Explain where local state is stored and why Terraform needs it.
- Distinguish state data from configuration and from the actual remote infrastructure.
- Identify collaboration, durability, and confidentiality limits of a local file.
- Describe why backend migration requires careful state handling.
:::

## Summary

- The local backend stores state on the local filesystem.
- State is Terraform's mapping between configuration instances and remote objects.
- Losing state does not delete managed infrastructure, but it disrupts future management.
- Local state needs access control, backups, and a single authoritative copy.
- Shared workflows often need a remote backend with documented collaboration controls.
