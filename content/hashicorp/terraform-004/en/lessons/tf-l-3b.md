---
id: tf-l-3b
exam: terraform-004
exam_version: Terraform 1.12
objective_ids:
- tf-3b
lang: en
title: Initialize a working directory before operating on it
summary: Initialize a working directory before operating on it.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/terraform/cli/init
  title: Initialize the Terraform working directory
  checked: '2026-12-12'
  expect:
  - downloading and installing provider plugins
  - downloading modules
- url: https://developer.hashicorp.com/terraform/language/providers/configuration
  title: Provider block reference for the Terraform configuration language
  checked: '2026-12-12'
  expect:
  - provider blocks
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
A data engineering group has checked out an infrastructure repository on a new build runner. The configuration declares a provider and a reusable module, but no dependency cache exists. The first job fails because it invokes validation before preparing the directory. The runbook needs a repeatable initialization step and a clear rule for dependency changes.
:::

## What you need to know

### Initialization prepares a working directory

`terraform init` prepares a Terraform working directory for other commands. It identifies required providers and modules, downloads or installs them as needed, and configures the selected backend. It is normally the first command after obtaining a configuration. Running it does not create resources declared in the configuration. It makes dependencies and state access ready for validation and planning.

Provider requirements specify source addresses and version constraints. A constraint describes the versions Terraform may select; it is not the exact installed version. For providers, Terraform records selections and checksums in `.terraform.lock.hcl`. In a root configuration, teams generally commit this lock file so fresh environments can reproduce provider selections. Review lock file diffs because they can alter the code Terraform executes and the schema available to configuration.

Module sources are retrieved according to source declarations and version information. A clean runner is a useful check that the repository contains enough information to initialize without a developer's personal cache. Local plugin caches can reduce downloads, but they are optimizations. They should not hide missing declarations or turn a runner's private contents into an undocumented dependency.

### Dependency updates and backend choices need deliberate review

A routine `terraform init` uses existing provider selections when possible. The `-upgrade` option asks Terraform to consider newer versions that satisfy constraints and update selections. Use it as an intentional dependency change, then review the lock file and test the configuration. Avoid combining a provider upgrade with unrelated production edits because new behavior becomes harder to isolate.

A backend controls state storage. If backend settings change, initialization may explain that existing state can be migrated or that the backend can be reconfigured. These choices are not interchangeable. Migration copies state from the previous backend to the new one. Reconfiguration initializes with current settings without migrating prior state. Before selecting either, identify source and destination, verify backups, coordinate with other state users, and follow the change procedure. A wrong backend can make otherwise valid configuration operate on the wrong state history.

### Diagnose the layer that failed

Initialization can fail because a registry cannot be reached, authentication is unavailable, a module source is wrong, a provider address is invalid, or the backend cannot be contacted. Read the failure text and determine which dependency or backend step failed. Repeated validation will not repair missing provider packages. Likewise, adding a local cache entry is not a sound fix for a bad version constraint or inaccessible module source.

A successful initialization is evidence that Terraform prepared a directory with its current declarations and execution environment. It does not show that configuration is internally consistent, that credentials can read target infrastructure, or that a plan is safe. Continue with formatting, validation, and planning as distinct gates. In CI, initialize from a clean checkout and keep output and lock-file changes available for review.

## How it works in practice

A clean runner checks out a root module. Its configuration declares the AWS provider and a reusable networking module. The version constraint below is illustrative and should match versions tested by the team. The module source and version must also be verified for the repository's actual dependency.

```hcl
terraform {
  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 5.0"
    }
  }
}

provider "aws" {
  region = "us-west-2"
}

module "network" {
  source  = "example-org/network/aws"
  version = "2.4.0"

  name       = "analytics"
  cidr_block = "10.70.0.0/16"
}
```

The runner enters the root directory and executes initialization before structural checks:

```sh
terraform init
terraform fmt -check -recursive
terraform validate
```

The first command prepares dependencies and the configured backend. It does not imply the remaining commands succeeded. If the provider lock file changes unexpectedly, the job should expose that diff instead of silently committing or discarding it. A maintenance job that intentionally upgrades providers can run `terraform init -upgrade`, inspect `.terraform.lock.hcl`, and submit the result for review. Routine deployment jobs should use committed selections rather than upgrading on every run.

Suppose a backend endpoint changed because a team is moving state to a new approved location. The operator does not accept a prompt just to unblock CI. First the state owner verifies the old backend, new backend, backup, access policy, and absence of concurrent operations. The team then chooses migration if it intends to move state, or reconfiguration if it is intentionally abandoning the previous backend association. The exact action depends on the migration plan, not whichever option dismisses the prompt. A fresh plan after initialization confirms which state Terraform now reads.

| Initialization concern | What Terraform prepares | Operator review |
|---|---|---|
| Provider requirements | Provider packages and selected versions | Source address, constraint, lock file |
| Module sources | Reusable module code at declared sources and versions | Publisher, source, version, expected inputs |
| Backend settings | Access to the configured state location | Correct environment, migration or reconfiguration intent |
| Plugin cache | Faster access to previously downloaded providers | Cache is optional and not a substitute for declarations |
| Upgrade request | New eligible provider selections | Lock file diff and compatibility testing |


### Diagnostic review

### Worked diagnostic: initialization fails at the backend boundary

A new CI runner reports that `terraform init` cannot access the configured remote backend. The diagnostic names an authorization failure for the state container. The provider registry is reachable, and no provider download error appears. A developer proposes deleting `.terraform` and rerunning initialization with a broader cloud role. The evidence points to backend access, but deleting local metadata or widening permissions would not establish which identity the job should use.

Capture the runner identity, backend address and settings, workspace key, Terraform CLI version, exact diagnostic, and initialization log with secret values redacted. Compare the identity used by the successful pipeline run and check the backend service’s audit record for the denied operation. Confirm that the job is in the intended repository and environment and that its identity has only the required backend permissions. If the backend configuration changed, review that change and follow the migration procedure rather than silently initializing against a different state location. If credentials are missing or expired, repair the approved identity reference without printing or committing secret values.

After correcting the specific access issue, rerun initialization and confirm it connects to the intended backend and workspace. Then inspect state context before planning. Initialization may install providers and modules and configure backend access, but it does not create resources. Keep registry errors, module-source errors, and backend errors separate in the runbook because each belongs to a different dependency and owner.
A useful comparison is to run the same backend initialization from the approved CI identity in a non-mutating diagnostic step and compare only the redacted endpoint, workspace key, and audit result. If local initialization works but CI does not, focus on runner identity and injected configuration rather than the state contents. If both fail with the same backend response, the backend owner should confirm service reachability and configuration. Keep provider installation status separate: a cached provider plugin can make one machine appear healthy while backend access remains broken. Do not copy a local `.terraform` directory into another runner as a substitute for reproducible initialization.

:::predict Evidence: `terraform init` reports a denied request to the configured state container, while provider downloads succeed. What should be inspected before changing permissions or deleting local metadata?
Check the runner identity, backend settings, workspace key, and backend audit event against a known-good run. Correct only the approved identity or configuration issue, then verify the intended state context.
:::
:::warning Common pitfalls
- **Running validation before initialization on a fresh checkout.** Initialize the intended root directory so provider and module schemas are available.
- **Assuming the version constraint is the installed version.** Review `.terraform.lock.hcl` to see selected provider versions and checksums.
- **Using `-upgrade` in every deployment job.** Reserve upgrades for planned dependency changes and review the resulting selections.
- **Treating reconfiguration as state migration.** Confirm whether state should move and choose the backend action that matches that decision.
- **Letting a local cache mask incomplete dependency declarations.** Test from a clean runner with repository-controlled inputs.
- **Ignoring the backend selected by initialization.** Verify state location and environment before planning.
:::

:::exam-lens Exam focus
- State the purpose of `terraform init` and place it before validation or planning in a new directory.
- Distinguish provider constraints from selected versions recorded in the lock file.
- Identify provider and module retrieval as initialization work.
- Explain why backend migration and reconfiguration have different effects.
- Recognize that initialization does not provision infrastructure or establish plan safety.
:::

## Summary

- Initialization prepares provider, module, and backend dependencies for a working directory.
- It does not create resources described by configuration.
- The dependency lock file records selected provider packages for reproducible use.
- Upgrade operations should be deliberate and their lock-file changes reviewed.
- Backend migration changes where state is stored and requires coordination.
- A prepared directory still needs validation, planning, and change review.
