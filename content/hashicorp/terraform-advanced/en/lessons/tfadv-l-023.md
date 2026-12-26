---
id: tfadv-l-023
exam: terraform-advanced
exam_version: Terraform 1.6
objective_ids:
- terraform-advanced-3a
lang: en
title: Constrain Terraform CLI and provider versions
summary: Set compatible Terraform and provider version ranges, then use the lock file to make provider selections
  repeatable.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/terraform/language/block/terraform
  title: Terraform block reference
  checked: '2026-12-13'
  expect:
  - Specifies which version of the Terraform CLI is allowed to run the configuration
  - applies only to the version of Terraform CLI and not versions of provider plugins
- url: https://developer.hashicorp.com/terraform/language/providers/requirements
  title: Provider requirements
  checked: '2026-12-13'
  expect:
  - Each Terraform module must declare which providers it requires
  - the dependency lock file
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
A platform team is preparing a production change in a repository used by engineers and a CI runner. Recent workstation and runner upgrades selected different provider releases, and a new Terraform CLI version is not yet approved. The team needs constraints that state compatibility clearly while keeping provider selections reviewable and repeatable.
:::

## What you need to know

### Three version controls solve different problems

Terraform configurations can describe acceptable versions of the Terraform CLI, provider plugins, and modules. A constraint is a compatibility rule. It does not mean that Terraform will always install one exact version. Distinguish the rule from the specific dependency selection and from the executable installed on a workstation or runner.

The `required_version` argument belongs inside the root module's `terraform` block. It applies to the Terraform CLI itself. If the running CLI does not satisfy the constraint, Terraform stops before taking actions. The setting does not install Terraform and does not choose provider versions. A version manager, package process, or controlled runner image can install the binary, while the configuration states which versions are acceptable.

Provider constraints go in `required_providers`, also nested in the `terraform` block. Each provider requirement identifies a local name, a global source address, and an optional version constraint. The source address matters because local names such as `cloud` do not uniquely identify a publisher's provider. A correct-looking type name with a missing or incorrect source can resolve to a different provider than intended.

The root module's constraints are considered along with constraints from child modules. Terraform must select a provider version acceptable to all requirements. A child module can therefore make a root selection impossible if its minimum is newer than the root's maximum. Resolve the incompatibility by evaluating actual feature and compatibility needs, then change and review the constraint deliberately. Do not mask a conflict by deleting a child module requirement.

### Read constraint operators precisely

A constraint can specify one version, a lower or upper bound, or a range. Commas combine conditions. The pessimistic operator `~>` sets an upper boundary based on the number of version components. For example, `~> 5.4.0` permits patch versions from 5.4.0 up to but not including 5.5.0. `~> 5.4` permits versions from 5.4 up to but not including 6.0.0. The number of components changes the upgrade range, so do not treat these forms as interchangeable.

A root module is an executable configuration. Its owners can set a tested range that limits surprise upgrades. A reusable child module should generally state the minimum version it needs, not impose a narrow maximum on every consumer. Consumers may combine many modules, and one shared module's unnecessary ceiling can prevent an otherwise safe provider upgrade across the whole configuration.

A constraint also does not replace a tested upgrade process. A broad range can be appropriate when teams run compatibility checks and review dependency changes. A narrow range may reduce change frequency, but it can postpone security fixes or block needed provider features. Choose the policy that matches the repository's release process, and record upgrades through normal code review.

### The lock file records selected provider packages

Terraform uses `.terraform.lock.hcl` to remember provider selections and package checksums for a configuration. It is maintained by Terraform during initialization and belongs in version control for a root configuration. The constraints describe what is allowed; the lock file records the selected provider version and checksums used by later initialization.

A normal `terraform init` honors existing provider selections when they remain compatible. If there is no selection yet, it chooses an eligible version and records it. `terraform init -upgrade` asks Terraform to disregard prior selections and consider newer versions that still satisfy constraints. That command is a dependency update operation. Review the lock file diff, test the affected configuration, and include the change in a reviewable commit.

The lock file covers providers, not remote modules. Module versions need their own control in the module source declaration, discussed in the next lesson. A committed provider lock file does not freeze every dependency in a repository. This distinction matters when a clean runner obtains modules and providers during the same initialization.

## How it works in practice

A service team supports a stable provider minor line and has tested Terraform 1.6 features. The root configuration expresses those policies. Version values below are illustrative and must match the versions that the team has actually tested.

```hcl
terraform {
  required_version = "~> 1.6.0"

  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 5.4.0"
    }
  }
}
```

The operator first checks that the runner image contains a compatible Terraform CLI. The constraint will reject an incompatible CLI, but it will not download or install the binary. The operator then runs `terraform init` from the root module directory. Terraform resolves the provider source and constraints, installs the selected provider, and creates or updates `.terraform.lock.hcl`.

The team reviews that lock file together with the configuration. It confirms the source address, selected version, and checksums are expected, then commits the file. Other engineers and CI use the same committed selection during ordinary initialization. If the team plans a provider update, the owner adjusts the constraint if needed and runs `terraform init -upgrade` in a dedicated change. The resulting selection and checksum changes are visible for review before any production plan is applied.

If a reusable module depends on AWS features available from version 5.2 onward, it can declare `version = ">= 5.2.0"` in its own provider requirements. The root module still controls its overall acceptable range. Terraform must find a version that satisfies both. If the child later needs a feature from a newer release, update its minimum and test consumers rather than silently relying on an undeclared provider behavior.

| Control | Applies to | What it expresses | What makes it repeatable |
|---|---|---|---|
| `required_version` | Terraform CLI | CLI versions accepted by the configuration | Runner or workstation installation process |
| Provider `version` constraint | Provider plugin | Versions compatible with a module | Root configuration constraint and committed lock file |
| Provider source address | Provider identity | Which provider distribution supplies a local name | Review the namespace and type in `required_providers` |
| `.terraform.lock.hcl` | Provider selection | Selected package version and checksums | Commit it and initialize without `-upgrade` |
| `terraform init -upgrade` | Provider selection refresh | Re-evaluate eligible versions | Intentional reviewed dependency change |

:::predict A pull request changes the provider constraint from a bounded compatible range to a broad range. The lock file still selects the prior provider release, and CI reports that its Terraform CLI is outside the root module required_version constraint. An engineer proposes deleting the lock file to fix CI. What explains the failure?
The CLI constraint explains the immediate failure. The root module required_version applies to the Terraform executable, while the provider constraint and lock file govern provider selection. Deleting the lock file cannot make an unsupported CLI satisfy required_version and would discard the recorded provider selection used for repeatable initialization. Keep the reviewed lock file, provision a runner with a CLI version inside the configured range, and inspect the provider constraint change as a separate compatibility decision. If the provider update is intended, regenerate the lock selection deliberately with the supported workflow and review the resulting diff. The evidence separates a runner image mismatch from a provider upgrade question, so changing both at once would obscure which decision fixed or introduced behavior.
:::

:::warning Common pitfalls
- **Treating `required_version` as an installer.** Provision the CLI in the runner or workstation separately, then let the constraint reject unsupported binaries.
- **Assuming the CLI constraint controls providers.** Declare provider sources and version constraints in `required_providers`.
- **Reading `~> 5.4` as a patch-only range.** Check the number of components and resulting upper boundary before choosing it.
- **Pinning every reusable module to a narrow maximum.** State a necessary minimum in shared modules and let root configurations manage overall upgrade policy.
- **Leaving `.terraform.lock.hcl` out of source control.** Commit provider selections so new working directories use the reviewed versions.
- **Running `terraform init -upgrade` in every deployment job.** Upgrade intentionally, review the lock file change, and test before using the updated selection.
:::

:::exam-lens Exam focus
- Identify the difference between the CLI version, a provider version constraint, and a selected provider package.
- Place `required_version` and `required_providers` inside the `terraform` block.
- Interpret `~>` using its component count and recognize combined bounds.
- Explain how root and child module constraints combine during provider selection.
- Recognize that the lock file records provider selections and checksums, while an upgrade run can change them.
:::

## Summary

- `required_version` restricts the Terraform CLI and does not install it.
- Provider requirements identify a provider source and acceptable version range.
- All module constraints must be compatible with the selected provider version.
- Root configurations can manage upgrade ceilings; reusable modules generally state needed minimums.
- `.terraform.lock.hcl` records provider selections and checksums and should be reviewed in version control.
- `terraform init -upgrade` deliberately refreshes eligible provider selections.
