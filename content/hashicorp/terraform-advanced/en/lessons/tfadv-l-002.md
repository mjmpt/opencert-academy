---
id: tfadv-l-002
exam: terraform-advanced
exam_version: Terraform 1.6
objective_ids:
- terraform-advanced-1a
lang: en
title: Initialize modules and backend changes safely
summary: Install module sources and prepare a configured backend while controlling the risks of changing either
  dependency.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/terraform/cli/commands/init
  title: terraform init command reference (HashiCorp)
  checked: '2026-12-13'
  expect:
  - root configuration directory
  - retrieves the source code for referenced modules
  - -reconfigure
- url: https://developer.hashicorp.com/terraform/language/modules/sources
  title: Module Sources (HashiCorp)
  checked: '2026-12-13'
  expect:
  - run terraform init to download the module files
  - change the source argument
- url: https://developer.hashicorp.com/terraform/language/settings/backends/configuration
  title: Backend Configuration (HashiCorp)
  checked: '2026-12-13'
  expect:
  - must run terraform init again
  - validate and configure the backend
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
A regional operations team is moving a service configuration into a shared repository. The root module now calls a versioned network module, and the team plans to move its state from a local file to an approved remote backend. Operators need to initialize dependencies and handle the backend transition without losing track of which state is authoritative.
:::

## What you need to know

### The root module coordinates initialization

Terraform treats the configuration in a root directory as the starting point for a run. A module block declares a child module and its source. That source can identify a local path, a registry module, or a supported repository location. `terraform init` retrieves module source code and stores working copies in the local working data area. Planning and application then evaluate the root module together with its child modules.

When a module source changes, initialization must run again so Terraform can obtain the new source. A source change can represent a material infrastructure change even if the root resource declarations barely change. A new module version may alter resources, defaults, or outputs. Review the source and version change, then run a fresh plan. Do not treat successful retrieval as proof that the module's behavior is acceptable.

Registry modules often allow a version to be selected in the module block. For sources that do not support version selection in the same way, teams need another versioning control, such as a repository reference. Keep source and version choices visible in configuration. A floating branch or moving source can make separate initialization runs retrieve different contents. The design should let reviewers identify exactly what code a deployment uses.

A module downloaded during init is dependency material. It is not a second independently managed state by default. The root configuration still determines the state context for resources in the module. This matters when comparing module reuse to a separate root configuration: separate roots can have separate backends and state, while child modules are called within their caller's configuration and state context.

### Backend initialization and state identity

A backend determines where Terraform stores state and how state operations are performed. The backend configuration belongs to the root module. During init, Terraform reads that configuration and prepares the selected backend. A backend can be configured with values in code or with partial configuration supplied during initialization. Keeping credentials out of configuration files is essential; use the backend's supported credential mechanism and the organization's approved secret handling.

Changing backend settings is different from changing a provider or module. Existing state identifies objects Terraform manages. If the team changes where that state is stored, it must establish whether the state is being migrated or whether Terraform should configure a backend without migration. Terraform's init options make this distinction explicit. `-migrate-state` asks Terraform to move existing state to the newly configured backend. `-reconfigure` discards the prior backend configuration association and configures the working directory for the new settings without migrating existing state.

Use `-migrate-state` when the operational intent is to move the existing state and preserve the resource mapping in the new backend. Confirm the source state, destination, access permissions, and team coordination before starting. Use `-reconfigure` when the intended backend configuration should be selected and existing state migration is not the task. This can leave the working directory connected to a backend that does not contain the expected objects if chosen carelessly. If state is missing, stop and investigate rather than creating duplicate infrastructure from an empty state.

Terraform stores backend initialization metadata in the local `.terraform` directory. That metadata is local operational context, not a shared state backup or an authoritative record for teammates. Each operator or runner initializes its own working directory. Team members must use the same intended backend settings and access the correct state location. A repository can therefore be clean while an operator's initialized working directory points to an old backend selection. Re-run init after backend configuration changes and verify the workspace and state target before planning.

### Options that change what initialization does

Initialization normally installs providers and modules and configures a backend if present. The options alter selected parts of this setup. `-backend=false` skips backend initialization, which can support workflows that intentionally need local-only checks. It is unsuitable when a later plan is expected to use shared state. `-get=false` skips module installation, so commands that need those modules cannot proceed as intended.

`-reconfigure` and `-migrate-state` are important for backend transitions. They should not be combined casually with other setup changes in a single opaque automation command. Separate the decisions so the operator can tell whether dependencies were upgraded, modules changed, or state moved. The `-upgrade` flag requests newer compatible provider and module selections, which may introduce an additional change during initialization. If the team is changing backend and upgrading dependencies at once, diagnosis and review become harder. Prefer one controlled change at a time.

A backend change can require remote credentials even when provider credentials are not yet used. Initialization can fail because the runner lacks backend access. This is different from provider package installation failing or a later plan being denied by a cloud API. Read the failure stage and correct the relevant access path rather than placing a credential in the backend block or lock file.

### Comparison

| Situation | Initialization choice | State consequence to verify |
|---|---|---|
| New working directory, unchanged backend | `terraform init` | Confirm the intended backend was selected |
| New backend should receive current state | `-migrate-state` | Verify state copy and destination access |
| Re-select backend settings without moving state | `-reconfigure` | Confirm expected state already exists there |
| Module source or version changed | `terraform init` | Inspect module diff, then create a fresh plan |
| Skip backend for an isolated check | `-backend=false` | Do not mistake the result for a shared-state plan |

## How it works in practice

The regional team first makes the desired module source explicit. This example uses a registry-style module source; the actual namespace and version must be chosen from the team's reviewed dependency policy.

```hcl
module "network" {
  source  = "example-org/network/cloud"
  version = "2.4.0"

  network_name = var.network_name
  cidr_block   = var.cidr_block
}
```

The root configuration also declares its backend according to the selected backend's documented syntax. Backend blocks are intentionally omitted here because their arguments vary by backend. The team obtains credentials through the supported environment or identity mechanism. It does not place access keys in the repository.

For an unchanged backend and module update, an operator runs:

```sh
terraform init -input=false
```

Terraform installs missing modules, providers, and backend configuration needed by this working directory. The operator reviews source and lock-file changes, then validates and calculates a plan. If the intent is to upgrade compatible dependencies as well, the team calls that out and uses `terraform init -upgrade -input=false` in a separate reviewed change.

For a planned backend migration, the team first confirms that the current state is readable and the destination backend is available. The responsible operator updates the backend configuration, runs initialization with migration intent, and carefully answers any prompts according to the approved change record. In automation, the approved flags and input behavior should be explicit. The command can be expressed as:

```sh
terraform init -migrate-state -input=false
```

After migration, the operator confirms the destination state and workspace using the backend's supported workflow, then produces a plan. The plan should reflect existing resources rather than propose wholesale creation. An unexpectedly empty plan context or large set of creates is a stop signal. Do not apply until state selection, workspace, and configuration have been reconciled.

If the team is intentionally switching to a backend whose state is already provisioned and does not want to migrate the old state, it can configure the directory again:

```sh
terraform init -reconfigure -input=false
```

This selects the configured backend without migration. The operator must independently verify that this is the intended state location and that it contains the expected mappings. A configuration that initializes successfully can still point at an empty or wrong state. The follow-up plan and backend identity checks catch this operational error before apply.

The change record should identify the root directory, source revision, module source and version, backend target, migration decision, and resulting plan. It should not include secret values. For incident response, this record lets another operator tell whether a problem came from module retrieval, backend initialization, provider installation, or API authorization.

:::predict A module source was changed and the backend block now points to a different state location. The directory already has initialization metadata from the old backend. What must the operator establish before reinitializing?
Verify the intended backend destination and the state currently stored there, then choose the documented migration or reconfiguration path for this change. A changed module source requires initialization to retrieve the module, while a changed backend can alter which state Terraform reads. Treating both as routine cache refresh could direct later plans at the wrong environment.
:::

```oca-lab
{
  "id": "terraform-advanced-002-case-branch",
  "type": "branch",
  "title": "Reinitialize after source and backend evidence",
  "prompt": "The module source and backend settings changed. Inspect the evidence before choosing the initialization sequence.",
  "start": "evidence",
  "nodes": {
    "evidence": {
      "prompt": "Given the evidence below, what is the best next action?\n• The module source changed in configuration.\n• The backend destination is different from the one recorded in the existing initialization metadata.\n• The change request says the destination state has been provisioned and reviewed.",
      "choices": [
        {
          "label": "Run terraform init and verify the initialized module and backend match the reviewed change.",
          "next": "result",
          "verdict": "best",
          "outcome": "The initialized backend and module are checked before planning.",
          "explain": "Initialization retrieves modules and configures the backend. The destination evidence is already reviewed, so verify both results before planning."
        },
        {
          "label": "Run terraform apply immediately because init applies the new module.",
          "verdict": "avoid",
          "outcome": "The backend change remains unresolved.",
          "explain": "Initialization prepares dependencies and backend configuration. It does not apply resource changes."
        }
      ]
    },
    "result": {
      "prompt": "The reviewed destination is correct, but the next plan reports a resource action not explained by the module change. What should happen before any apply?",
      "choices": [
        {
          "label": "Apply the plan because the backend check succeeded, then investigate the extra action.",
          "verdict": "avoid",
          "outcome": "The plan can change a resource outside the ticket.",
          "explain": "The unexplained action could affect unrelated infrastructure, so the complete plan needs investigation."
        },
        {
          "label": "Treat initialization as successful preparation only, then resolve the unexplained plan action and obtain review of the corrected plan.",
          "verdict": "best",
          "outcome": "The unexplained action goes back to review.",
          "explain": "Initialization does not authorize or apply resource actions. The unexpected action must be resolved against the approved scope."
        }
      ]
    }
  },
  "trademark": "Terraform is a trademark of HashiCorp, Inc. OpenCert Academy is not affiliated with or endorsed by HashiCorp."
}
```

:::warning Common pitfalls
- **Editing a module source without reinitializing.** Run init again so the working copy matches the declared source.
- **Assuming a module version is harmless.** Review the changed module code and generate a new plan.
- **Using `-reconfigure` to move state.** Reconfigure does not migrate state; select migration when moving existing mappings.
- **Migrating before validating the destination.** Confirm access, target identity, and current state before the change window.
- **Treating `.terraform` as shared state.** It is local working metadata; use the configured backend for state.
- **Combining backend migration and dependency upgrades without a reason.** Separate decisions to make the plan and any failure easier to review.
:::

:::exam-lens Exam focus
- Explain how init retrieves referenced module sources for the root configuration.
- Recognize that source or version changes require reinitialization and a fresh plan.
- Distinguish backend reconfiguration from migration of existing state.
- Identify the risks of skipping backend initialization in a shared deployment workflow.
- Separate backend access failures from provider installation and provider API errors.
:::

## Summary

- The root module's module blocks and backend settings influence initialization.
- Re-run init after changing module sources, versions, or backend configuration.
- Use migration only when existing state should move to a new backend.
- Reconfigure selects backend settings without transferring the prior state.
- Verify backend identity and expected state before relying on a plan or applying changes.
