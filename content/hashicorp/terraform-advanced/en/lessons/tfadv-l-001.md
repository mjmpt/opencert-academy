---
id: tfadv-l-001
exam: terraform-advanced
exam_version: Terraform 1.6
objective_ids:
- terraform-advanced-1a
lang: en
title: Initialize provider requirements reproducibly
summary: Prepare a Terraform working directory, install required providers, and preserve
  provider selections for a reviewed change.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/terraform/cli/commands/init
  title: terraform init command reference (HashiCorp)
  checked: '2026-12-13'
  expect:
  - initializes a working directory containing Terraform configuration files
  - searches the configuration for both direct and indirect references to providers
- url: https://developer.hashicorp.com/terraform/language/providers/requirements
  title: Provider Requirements (HashiCorp)
  checked: '2026-12-13'
  expect:
  - source address
  - version constraint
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
A platform team receives a pull request that adds a cloud provider to an existing network stack. The pipeline fails on a clean runner because the provider package is missing, while one engineer's laptop succeeds. The change manager needs a repeatable initialization process before reviewing the plan.
:::

## What you need to know

### What initialization prepares

Terraform operates on a working directory containing configuration. Before normal planning or application, `terraform init` prepares that directory for use. It discovers required providers, obtains their packages, prepares modules referenced by the configuration, and initializes the backend when one is configured. The command is safe to run again after ordinary configuration updates. Re-running initialization is part of adopting changes to provider requirements, module sources, or backend settings.

Initialization does not create the infrastructure described by resources. It does not replace `terraform plan` as a review step, and it does not apply the proposed changes. This distinction matters in a pull request pipeline. A clean runner can initialize the configuration and then calculate a plan without changing managed infrastructure. A successful init means dependencies and working-directory setup succeeded, not that the configuration is valid in every operational sense or that a plan is safe.

A directory can contain several `.tf` files. Terraform treats the top-level files in that directory as one module. Run the command from the intended root directory, or pass its path as the positional directory argument. Running it from the wrong root can initialize a different configuration and select a different backend. Confirm the working directory in automation, especially when a repository contains separate environment roots.

### Provider source and version constraints

A provider is a plugin through which Terraform reads and manages a particular API. The `required_providers` block declares the provider's source address and acceptable version range. Terraform uses the source to identify the provider namespace and the version constraint to choose compatible releases. A local provider name such as `cloud` is a module-level name. Its source address identifies the actual provider package.

For shared configuration, declare requirements explicitly. The root module's provider requirements are especially important because Terraform must select a package before it can configure an instance or evaluate resources. Child modules should declare their own provider requirements as well. A child module can use the root's provider configuration, but its source and compatibility requirements still need to be stated. A typo or an incorrect namespace may cause initialization to fail while resolving the package.

Version constraints express compatibility policy. For example, a constraint that permits compatible releases within a major version gives Terraform some room to select updates. A narrow constraint can limit unexpected changes but can also make security updates unavailable until maintainers revise it. The exact syntax should match the intended range. Do not copy a constraint without understanding its lower and upper bounds. The `.terraform.lock.hcl` file records selected provider versions and package checksums for reproducibility. It is generated or updated during initialization and is normally committed for root configurations.

The lock file governs provider package selection. It does not lock Terraform CLI versions, module versions, variable values, or remote API state. A team needs separate controls for those items. Reviewing the lock-file diff helps identify provider upgrades. If a change intentionally selects a new provider version, reviewers can evaluate the package change together with the configuration and resulting plan.

### Initialization options and their purpose

`terraform init` accepts options that alter setup behavior. The `-upgrade` option asks Terraform to upgrade modules and providers within the constraints in configuration. Use it deliberately because the selected provider version or downloaded module version may change and should be reviewed. It is not a general repair switch for every initialization failure.

`-backend=false` skips backend initialization. This can be useful for a workflow that needs to validate configuration without connecting to a backend, but commands that need state cannot then run normally against the intended remote state. Do not silently use it in a deployment pipeline that is expected to plan against shared state.

`-reconfigure` tells Terraform to disregard the existing backend configuration and use the settings now present in the configuration, without attempting to migrate existing state. `-migrate-state` instead asks Terraform to migrate existing state to a newly configured backend when the backend changes. These choices have different operational consequences. Treat a backend change as a state-management change, and review it with the team that owns the state. Do not guess which option is appropriate based only on an error message.

Initialization also supports non-interactive use and input controls. For an automated pipeline, pass flags that make the intended behavior explicit and provide configuration values through the approved mechanism. Avoid embedding credentials in command lines or committed backend files. Backend authentication and provider authentication are separate concerns. Successful provider package installation does not prove that provider credentials can access a target account.

### Local files and shared automation

Terraform stores working data under `.terraform` in the root directory by default, and maintains provider selections in `.terraform.lock.hcl`. The working directory data is generally recreated by initialization, so it is not a substitute for source-controlled configuration. Teams commonly exclude `.terraform` from version control and commit the lock file for a root module. Verify the repository's ignore rules rather than assuming generated files are excluded.

A local cache or provider mirror can reduce downloads and support controlled installation, but it does not change the declared provider source requirements. The CLI installation configuration controls installation behavior. In managed environments, administrators can configure approved mirrors and restrict direct network access. The team should distinguish configuration errors from network, mirror, or credential failures by reading the initialization error and checking the relevant path.

### Comparison

| Choice | What it controls | Review point |
|---|---|---|
| `required_providers` | Provider source and allowed versions | Confirm namespace and compatibility range |
| `.terraform.lock.hcl` | Selected provider packages and checksums | Review intentional provider changes |
| `-upgrade` | Re-selection within configured constraints | Inspect dependency changes and re-plan |
| `.terraform` directory | Local working data | Recreate with init, do not treat as shared state |
| Provider credentials | Access to provider APIs | Configure separately from package installation |

## How it works in practice

The platform team adds a provider requirement to the root configuration. The source address below is illustrative; use the actual provider namespace and version policy selected for the project.

```hcl
terraform {
  required_version = ">= 1.6.0"

  required_providers {
    cloud = {
      source  = "example/cloud"
      version = "~> 4.0"
    }
  }
}
```

In a real configuration, replace `example/cloud` with the provider's published source address. The `required_version` constraint applies to the Terraform CLI and is separate from the provider constraint. `~> 4.0` permits compatible releases in the 4.x series under Terraform's pessimistic constraint rules. The team verifies that the organization's installed Terraform version satisfies its chosen CLI range and that the provider address is correct before opening the pull request.

A clean checkout can initialize from the root directory:

```sh
cd infrastructure/network
terraform init -input=false
```

The pipeline captures the command result and retains the lock-file diff as a build artifact or source change, according to repository policy. A maintainer can ask Terraform to refresh provider selections intentionally:

```sh
terraform init -upgrade -input=false
```

That command may update provider selections within the declared constraints. The maintainer reviews `.terraform.lock.hcl`, reads provider release notes through the project's normal change process, and creates a new plan. The pipeline should not add `-upgrade` to every routine run if the goal is to use the committed selections consistently.

If the provider package cannot be obtained, inspect the reported source address, version constraint, network access, and configured installation method. If initialization succeeds but a later plan reports authorization errors, investigate provider credentials. Changing the provider version is not a substitute for granting the correct account access. If the lock file changed unexpectedly, compare the command flags and Terraform version with the pipeline's documented behavior.

The team then runs validation and planning as separate steps. Initialization must complete first because Terraform needs the provider plugin and module data to interpret the configuration. The plan is reviewed for its target workspace, resource actions, and expected scope. No apply should be inferred from init success. Record which revision and lock-file selection produced the reviewed plan so another operator can reproduce the setup.

:::predict The provider constraint changed from the approved range, and a fresh runner has no cached provider package. The lock file still records the approved selection. What should the reviewer verify before initialization proceeds?
Confirm the configured source and version constraint, then inspect the lock file and the proposed provider selection. A fresh runner must obtain the locked package when it satisfies the constraint. If the constraint excludes that selection, resolve the reviewed requirement change and regenerate the lock file intentionally. Do not remove the lock file to make initialization pass because that discards reproducibility evidence.
:::

:::warning Common pitfalls
- **Using an ambiguous provider name.** Declare the correct source address so Terraform resolves the intended package.
- **Treating a constraint as an exact pin.** Read its bounds and use the lock file to record the selected provider package.
- **Running `-upgrade` on every pipeline execution.** Upgrade intentionally, review dependency changes, and calculate a fresh plan.
- **Committing `.terraform` data.** Keep generated working data out of source control and commit the root lock file where team policy requires it.
- **Assuming init proves account access.** Provider installation and provider authentication are different steps.
- **Using backend flags to hide a state issue.** Confirm whether the workflow should reconfigure or migrate state before changing backend behavior.
:::

:::exam-lens Exam focus
- Identify the role of `terraform init` in preparing a working directory.
- Distinguish provider source addresses, version constraints, and lock-file selections.
- Decide when an intentional `-upgrade` is appropriate and what must be reviewed afterward.
- Recognize that initialization installs dependencies but does not apply infrastructure changes.
- Separate provider installation failures from provider authentication failures.
:::

## Summary

- Run initialization in the intended root module before planning.
- Declare provider sources and version constraints explicitly.
- Commit and review provider lock-file changes for shared root configurations.
- Use `-upgrade` as a deliberate dependency update and plan again afterward.
- Treat backend setup and provider authentication as separate operational concerns.
