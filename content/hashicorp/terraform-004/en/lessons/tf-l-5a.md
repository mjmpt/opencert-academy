---
id: tf-l-5a
exam: terraform-004
exam_version: Terraform 1.12
objective_ids:
- tf-5a
lang: en
title: How Terraform obtains module code
summary: Choose registry, Git, and local module sources deliberately, then use initialization
  to install the selected module code.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/terraform/language/modules/configuration
  title: Use modules in your configuration
  checked: '2026-12-12'
  expect:
  - public or a private terraform registry
  - git repositories
- url: https://developer.hashicorp.com/terraform/language/block/module
  title: module block reference
  checked: '2026-12-12'
  expect:
  - source argument
  - version argument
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
A network team is preparing a regional VPC module for three product groups. One root configuration uses a public registry release, another points at a Git branch that can move, and a third uses a developer's absolute path that does not exist on CI. Before a release window, the maintainer must standardize module sources and confirm what initialization downloads, while leaving the resource changes for a separate reviewed plan.
:::

## What you need to know

### A module source identifies configuration files

A module is a collection of Terraform configuration files managed as a unit. The root module is the directory where an operator runs Terraform. A `module` block calls a child module and its `source` argument tells Terraform where to obtain that child module's files. Source selection determines retrieval behavior, trust boundaries, and which version controls are available.

Terraform supports modules from the public or private registry, Git repositories, object storage services, and the local filesystem. Registry addresses use a namespace, module name, and target provider. For example, `hashicorp/consul/aws` identifies a registry module address. Local paths are useful for a module developed in the same repository. Git and object storage sources help teams consume code from their existing release systems.

### Registry and repository sources have different version controls

For registry modules, a `version` argument accepts a version constraint. The registry protocol supports module versioning, and Terraform selects a release that satisfies the constraint. A constraint such as `~> 2.4` allows compatible releases in the 2.4 line according to Terraform's version constraint rules. A precise pin offers repeatability, while a bounded range can admit reviewed patch updates. The team must choose based on its update policy.

For Git sources, Terraform clones the repository and uses the default branch referenced by `HEAD` unless the source includes a Git ref selector. A moving branch can change without a change to the module block. A tag or commit reference gives a more reviewable selection, though teams still need to protect and verify repository release practices. Registry `version` constraints and Git `ref` selectors are not interchangeable syntaxes.

### `terraform init` installs modules into the working directory

Terraform initialization prepares a working directory. It installs provider plugins and downloads modules that the configuration references. The `.terraform` directory contains the installed module code and other initialization data. The dependency lock file records provider selections, but it does not lock registry module versions in the same way. Module source and version constraints belong in configuration and should be reviewed as dependency inputs.

After changing a module source, run `terraform init` again. If changing a registry module version constraint and wanting Terraform to select a newer allowed version for an already-installed module, use `terraform init -upgrade`. Inspect the resulting plan because a module update can change resources, addresses, or defaults. Initialization obtains code; it does not apply the module's infrastructure.

### Relative paths support repository-local development

A relative local source such as `../modules/network` resolves from the calling module's directory. It makes a monorepo module edit easy to test without publishing a release. The path must exist on each operator and automation runner. An absolute path couples configuration to one machine's directory layout and fails when the workspace moves. For reusable team modules, a registry or versioned repository source is usually easier to reproduce.

Local sources do not support the registry's version argument. A repository workflow can still pin the entire repository checkout outside Terraform, but the module block itself points to a path. Make the workspace checkout and module directory part of the CI contract.

### Source code is an input to the change review

A module can create, modify, and destroy many resources. Review its source, release notes, provider requirements, and interface before adoption. A familiar module name does not prove that it is the intended publisher's module. Use a trusted namespace, verify repository ownership, and treat source changes as code changes with normal review controls.

For large Git repositories, Terraform supports a `depth` query parameter for supported Git sources to request a shallow clone. This can reduce transfer time, but it does not replace selecting the correct ref. Keep source addresses stable and readable so operators can identify the origin quickly.

## How it works in practice

The team keeps a local module for active development and uses a registry release in production. These are two separate configurations so the production source remains explicit. The examples below show configuration only. No infrastructure is provisioned by running `terraform init`.

```hcl
module "network" {
  source  = "hashicorp/consul/aws"
  version = "~> 0.1"

  datacenter = var.datacenter
}

module "network_preview" {
  source = "../modules/network"

  environment = "test"
}

module "network_git" {
  source = "git::https://github.com/example/platform-modules.git//network?ref=v2.3.1"

  environment = var.environment
}
```

The registry example illustrates a registry source shape; confirm that the selected module version actually exposes the arguments shown before use. The local example resolves relative to the calling module. The Git example uses a repository subdirectory and a ref. These source forms cannot all share the same version syntax. In a real change, keep one active declaration for a given module responsibility and test the interface through validation and planning.

After adding the chosen block, run `terraform init`. Read the output to confirm the installed module path and source. Inspect `.terraform/modules/modules.json` when diagnosing which source Terraform installed. Then run `terraform validate` for configuration consistency and `terraform plan` with the intended input values. Review the plan before any apply. If the source or registry version constraint changes, initialize again; use `-upgrade` only when intentionally refreshing already-selected module releases.

| Source kind | Selection control | Typical use | Operational concern |
|---|---|---|---|
| Registry | `version` constraint | Published reusable module | Verify namespace and release |
| Git repository | `ref` query or repository HEAD | Internal module repository | Branch HEAD can move |
| Local path | Relative directory path | Monorepo development | Requires matching checkout layout |
| Object storage | Source URL supported by Terraform | Existing artifact distribution | Access and artifact provenance |

### Diagnostic follow-up

CI initializes a module from a Git source, but the source address points to a moving branch and the developer expected a registry version pin to control it. Inspect the module `source` syntax and the installed module selection in the working directory. Registry modules use `version`; Git sources select a repository ref in the source address. Review the exact ref and repository identity, then reinitialize and inspect the plan because changed module code can alter resources. Do not assume the provider lock file pins the module release. Initialization downloads configuration; it does not apply its infrastructure changes.

:::predict CI initializes from a Git branch that can move, while the module block has a registry-style version expectation. What should be checked before running a plan?
Inspect the source type, repository identity, and Git ref. Registry `version` constraints and Git `ref` selectors use different controls, and provider lock entries do not lock module versions. Reinitialize after the reviewed source change, then inspect the plan.
:::

:::warning Common pitfalls
- **Assuming `terraform init` provisions resources.** Initialization downloads dependencies. Planning and applying are separate operations.
- **Using a Git branch as an immutable release.** A branch can advance. Select a reviewed tag or commit when repeatability matters.
- **Adding `version` to a local module source.** Registry version constraints apply to registry modules, not local paths.
- **Using an absolute local path.** Other machines may not have the same directory. Prefer a repository-relative path for development.
- **Expecting the provider lock file to pin modules.** Review module source and version in configuration separately from provider selections.
- **Updating source without reviewing the plan.** New module code can change resource behavior and addresses.
:::

:::exam-lens Exam focus
- Identify the supported places Terraform can obtain modules.
- Distinguish registry version constraints from Git ref selection.
- Explain when initialization downloads or upgrades module code.
- Recognize the portability limits of local filesystem sources.
:::

## Summary

- The module `source` identifies where Terraform obtains child module files.
- Registry, Git, object storage, and local paths have different selection mechanisms.
- `terraform init` installs module code but does not provision infrastructure.
- Reinitialize after changing a source or registry constraint.
- A moving Git branch can select different code on different runs.
- Review module provenance and the plan before applying.
