---
id: tfadv-l-025
exam: terraform-advanced
exam_version: Terraform 1.6
objective_ids:
- terraform-advanced-3b
lang: en
title: Configure remote state for a shared Terraform root
summary: Choose and configure a remote backend so a team and its automation use one controlled state location.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/terraform/language/backend
  title: Backend block configuration overview
  checked: '2026-12-13'
  expect:
  - defines where Terraform stores its state data files
  - A configuration can only provide one backend block
  - cannot refer to named values
- url: https://developer.hashicorp.com/terraform/language/backend/s3
  title: S3 backend reference
  checked: '2026-12-13'
  expect:
  - State locking is an opt-in feature of the S3 backend
  - use_lockfile
  - highly recommended that you enable Bucket Versioning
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
A regional logistics company has three engineers maintaining the same production network. Each laptop currently has a local `terraform.tfstate`, so plans differ depending on who last applied a change. The platform team has an approved S3 bucket and wants a single state object, protected against simultaneous writes and recoverable after an accidental overwrite. You must configure the root module and define the operational checks that make the shared location safe.
:::

## What you need to know

### State records Terraform's view of managed objects

Terraform state connects resource addresses in configuration to real objects and stores attributes needed for later operations. It is not simply a plan cache. If two operators work from separate local state copies, each copy can have a different view of the same infrastructure. That creates risk: an operator may propose recreating a resource another person already manages, or fail to account for a recent change.

A backend determines where Terraform reads and writes this state. The default `local` backend stores it on the machine running Terraform. A remote backend makes the selected state available to the people and automation authorized to use it. It does not make the configuration itself collaborative. The team still needs version control, review, credentials, and a process that prevents unsafe applies.

Terraform configuration can declare one backend in the top-level `terraform` block. Backend arguments are interpreted while Terraform initializes the working directory. They cannot use normal input variables, locals, or data source results because those values require Terraform's configuration evaluation and state context. Treat backend selection as bootstrap configuration. Keep environment-specific values in separate root configurations or provide supported partial backend settings at initialization time.

### Select a backend by its operational properties

Remote backends differ in locking behavior, access controls, workspace handling, and recovery features. Choose one the organization can operate reliably. A backend that stores bytes remotely but cannot coordinate writers may still allow concurrent operations to conflict. A backend with locking should be used with locking enabled and its permissions tested.

The S3 backend stores state as an object identified by a bucket and key. For non-default CLI workspaces, Terraform derives additional object paths from a workspace key prefix and the workspace name. This means changing workspace names or prefixes changes which state object is selected. Verify the actual workspace and expected object path before planning against production.

S3 state locking is optional. Current configuration can enable it with `use_lockfile = true`. The lockfile prevents cooperating Terraform operations from modifying the state at the same time. It does not block a person with direct cloud permissions from changing infrastructure or deleting the state object. Lock permissions and bucket permissions are separate concerns. Avoid disabling Terraform's state locking to work around an unexplained lock. First check whether another run is active and follow the team's stale-lock procedure.

### Separate backend configuration from credentials

Do not put cloud access keys, session tokens, or other credentials in Terraform configuration. Backend configuration can be retained in local initialization metadata, logs, or automation artifacts. HashiCorp recommends leaving credential arguments unset and using the target system's conventional credentials files or environment variables. In production automation, use the platform's short-lived identity mechanism where available and grant only the needed backend permissions.

The backend needs permission to find and read the selected state object, write updated state, and create or remove lock information when locking is enabled. Restrict access to the relevant bucket and key prefix. Engineers who can modify state can influence later plans, so state access is a production privilege. State can contain sensitive values even when output is marked sensitive. Protect it like other operational secrets, encrypt storage according to organizational policy, and avoid copying it into tickets or repositories.

### Backups and versioning support recovery

State is critical data. For an S3 backend, HashiCorp recommends enabling bucket versioning so a previous object version can be recovered after deletion or human error. Versioning is a recovery control, not a substitute for access restrictions, locking, or tested restore procedures. Confirm who can read old versions, how recovery is approved, and whether the restored version corresponds to the configuration and infrastructure that the team intends to manage.

The state object key should be stable and tied to one root configuration and environment. Avoid ambiguous keys shared by unrelated systems. A path such as `network/prod/terraform.tfstate` makes review and access policies easier. Terraform cannot infer that an operator intended a different environment.

## How it works in practice

The logistics team uses a dedicated bucket that already exists, with versioning enabled by its cloud platform group. Its root module configures the backend and provider separately. The backend block identifies storage; the provider block configures infrastructure operations. They serve different purposes and may use different permissions.

```hcl
terraform {
  required_version = "~> 1.6"

  backend "s3" {
    bucket       = "oca-logistics-tfstate-prod"
    key          = "network/prod/terraform.tfstate"
    region       = "us-east-1"
    use_lockfile = true
  }
}

provider "aws" {
  region = "us-east-1"
}
```

The bucket name, region, and key are illustrative. Replace them with approved values. They are static settings, not expressions. The bucket must exist before initialization and have the required controls.

The team uses the cloud identity configured on the workstation or CI runner. No credentials appear in this file. A deployment identity should have access only to the backend location and to the infrastructure resources required by this root. The exact IAM policy depends on the selected key, workspace model, and lockfile use. Ask the platform team to validate those permissions rather than copying a broad administrator policy.

For a new root, initialize from a clean checkout and confirm the backend before any plan:

```sh
terraform init
terraform workspace show
terraform plan -out=network-prod.tfplan
```

The first command configures the working directory to use the declared backend. The workspace command confirms which state namespace the CLI will select. The plan is saved for review; a reviewer checks the target account, region, workspace, and expected resource actions. A saved plan is not permission to apply it later regardless of context. Follow the organization's approval and plan freshness procedure.

Before enabling automation, test the permissions with the intended service identity. Confirm that it can read and write the correct state object and acquire the lock, while an unauthorized identity cannot. Run a harmless plan in a non-production environment first. Observe that concurrent Terraform operations do not proceed against the same locked state. Also verify the bucket versioning control through the cloud team's approved procedure.

| Design choice | Remote S3 state | Local state | Review question |
|---|---|---|---|
| Location | Shared bucket object | File on one machine | Can all approved runners reach the intended state? |
| Coordination | Optional S3 lockfile | Local process coordination | Is locking enabled and are lock permissions tested? |
| Recovery | Bucket version history when enabled | Local backup process | Can an authorized operator recover a prior state version? |
| Access | Cloud identity and bucket policy | Filesystem permissions | Who can read or alter state? |
| Environment split | Distinct key or workspace path | Separate directories or files | Does the path unambiguously identify production? |

The team records the bucket, key, workspace, owning group, and recovery contact in its runbook. It excludes credentials and state contents. A backend location change is a state migration, not a routine string refactor.

:::predict Two engineers plan the same root from separate local state files. One plan proposes creating a subnet that the other engineer created yesterday. The approved S3 bucket has versioning enabled, but the backend configuration omits state locking. Is versioning enough to make concurrent operations safe?
No. Versioning gives the team recovery history for object versions, but it does not serialize concurrent Terraform state operations. Separate local state copies explain why each plan has a different view, and the missing lock configuration leaves simultaneous writes uncontrolled. Move the root to the shared backend through the documented initialization workflow, enable the S3 backend lock file option, and verify that the team uses the same backend configuration. Keep bucket versioning for recovery, and restrict bucket access because state can contain sensitive attributes. Before apply, compare the state lineage and reviewed plan against the authoritative shared state. The subnet proposal is a warning that one state copy is stale, not evidence that the subnet should be recreated.
:::

:::warning Common pitfalls
- **Assuming remote storage automatically prevents races.** Check the backend's locking support and explicitly enable the feature when required.
- **Sharing one object across unrelated roots.** Give each independently managed root a deliberate state key or workspace design.
- **Putting access keys in the backend block.** Use the approved credential chain and a scoped identity instead.
- **Treating a workspace as an access boundary.** Confirm the backend's path model and cloud policy. A name alone does not grant or restrict permissions.
- **Using `-lock=false` to clear a blockage.** Identify active runs and follow the lock recovery process before attempting another operation.
- **Assuming state is safe because outputs are hidden.** Restrict state access and use the backend's storage protections because state can contain sensitive attributes.
:::

:::exam-lens Exam focus
- Identify the purpose of a backend and distinguish it from a provider.
- Recognize the one-backend-per-configuration constraint and the static nature of backend arguments.
- Explain why shared state requires controlled access and writer coordination.
- Configure an S3 state object with a clear key and enabled lockfile.
- Pair remote state with recovery controls such as bucket versioning.
:::

## Summary

- A backend defines where Terraform stores and retrieves state.
- Remote state gives authorized operators and automation a shared state location.
- Backend configuration is bootstrap data and cannot reference ordinary Terraform values.
- S3 locking must be enabled with `use_lockfile = true` when the team relies on that protection.
- Keep credentials outside configuration and scope backend access to the required state path.
- Versioning and a tested recovery process reduce the impact of accidental state loss.
