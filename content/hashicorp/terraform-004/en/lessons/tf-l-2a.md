---
id: tf-l-2a
exam: terraform-004
exam_version: Terraform 1.12
objective_ids:
- tf-2a
lang: en
title: Provider installation and version selection
summary: Initialize provider dependencies and review how version constraints and the
  lock file control repeatable installs.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/terraform/language/providers/requirements
  title: Provider Requirements (HashiCorp)
  checked: '2026-12-12'
  expect:
  - required_providers
- url: https://developer.hashicorp.com/terraform/cli/commands/init
  title: terraform init command (HashiCorp)
  checked: '2026-12-12'
  expect:
  - the terraform init command initializes a working directory containing terraform
    configuration files
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

## Scenario

A team laptop image was rebuilt, and the Terraform directory no longer contains its cached plugins. The configuration uses AWS and random providers, and a routine update unexpectedly proposes a newer provider release on another developer machine. The team needs deterministic provider selection, a clear upgrade procedure, and a way to restore a working directory safely.

## What you need to know

### The working model

Providers are installed plugins. A required_providers block declares each provider’s local name, source address, and version constraint. The source address identifies where Terraform obtains the provider, commonly from the public registry. A constraint describes acceptable versions, while the dependency lock file records the selected version and checksums for the working platform. The lock file makes normal initialization repeatable across team members and CI when it is committed.

### Operational decision points

For the rebuilt laptop, restore the repository including the lock file, then initialize with network access to the configured registry or an approved mirror. Initialization is not an apply. It installs dependencies and prepares the directory; it does not create the declared infrastructure. If a platform differs, Terraform may need checksums for that platform added to the lock file through the documented workflow. Review that change rather than hand-editing checksum records. A constraint should communicate compatibility policy. A patch-level range may receive fixes automatically when initialization updates the lock selection, while a wider major range can admit larger behavior changes. Teams should understand the exact constraint operator they choose and test provider upgrades against representative plans. CI should use the committed lock file to avoid selecting a newer release unexpectedly.
### Selecting a version policy

A provider constraint expresses which releases the configuration accepts, not which release is installed at every moment. The lock file stores the selected version and checksums so initialization can reproduce the dependency selection. Commit that file for root modules used by a team. Review lock changes as code changes because the provider package contains implementation that interprets resource configuration and remote objects. If a platform is newly introduced, the lock file may need the package checksums for that platform. Use Terraform’s supported initialization workflow to add them rather than editing the file by hand.

A maintenance update should be a small, observable change. Review the release notes for the provider version, update the selection under the configured constraint, and run plans against representative environments. Compare not only whether the plan succeeds, but also whether it proposes replacements or changes to defaulted attributes. Run automated checks before merging. If the update changes behavior unexpectedly, revert the lock selection or adjust the constraint through review. A lock file should make the choice explicit, not prevent all future maintenance.

Provider installation also depends on source availability and platform support. Organizations may configure a provider mirror for restricted networks. A workstation can fail initialization because of DNS, registry access, a checksum mismatch, or an incompatible platform package. These errors have different remedies. Verify source address and network path before widening constraints or deleting the lock file. Initialization prepares local plugin dependencies; it does not prove that the configured credentials can create resources. A later plan is needed to exercise provider refresh and planning behavior.

### How this pattern affects the team

terraform init installs providers required by the configuration and prepares the working directory. With a lock file present, normal initialization selects the locked provider version when it satisfies configuration constraints. The -upgrade option asks Terraform to consider newer versions that meet those constraints and update selections. It should be used as a reviewed maintenance action because a provider release can change behavior or expose new diffs. The lock file includes checksums to verify downloaded packages.

### Comparison

| Setting | Controls | Typical location |
|---|---|---|
| required_version | Terraform CLI compatibility | terraform block |
| version constraint | Allowed provider releases | required_providers |
| lock file | Selected provider and checksums | Repository root |
| init -upgrade | Re-evaluates allowed selections | Maintenance command |

## How it works in practice

The Terraform CLI has its own version constraint in the terraform block. It is separate from required_providers, which lists provider dependencies. A version constraint such as ~> 5.0 accepts versions in the compatible 5.x range under Terraform constraint semantics. A fixed exact version is narrower and can slow routine updates. Teams choose a constraint that allows desired upgrades, then use an intentional upgrade workflow and review the resulting lock-file changes.

A root module should constrain provider versions to a range that the team has tested, then commit .terraform.lock.hcl so initialization selects a repeatable package. A constraint expresses compatibility; the lock file records the selected provider version and checksums. Review a lock-file change as a dependency upgrade, because a wider constraint alone does not communicate which package CI will install.

For a provider upgrade, inspect the lock-file diff, provider release notes, and the plan produced after initialization. An unchanged resource diff does not prove that a provider schema migration is irrelevant; Terraform may update state representation during refresh. Test against a representative workspace, and keep the old revision available for recovery rather than deleting the lock file to force a fresh selection.

### Change record checklist

This lets child modules preserve caller flexibility while root modules make an explicit operational choice. The useful policy depends on module role. A reusable child module should state the minimum versions it needs without unnecessarily narrowing consumer choice. A root module controls a deployment and can set the tested range more tightly. If constraints from modules have no compatible intersection, Terraform cannot select a provider version; adjust the incompatible requirement deliberately instead of repeatedly running init.

### Operational review

When constraints are changed, compare the selected version before and after the edit with `terraform providers` and the lock-file diff. A constraint such as `~> 5.0` permits a different range than `~> 5.0.0`; read the operator and version precision rather than guessing from the shared prefix. Test the resulting selection before merging, especially when multiple modules declare requirements for the same provider.

## Common pitfalls

- **Putting provider version under required_version.** These are separate constraints.
- **Deleting the lock file during an incident.** It can select different provider packages.
- **Using -upgrade in every routine initialization.** Reserve upgrades for reviewed maintenance.
- **Assuming a constraint pins an exact release.** A range allows multiple eligible versions.

## Exam focus

- Distinguish CLI and provider version constraints.
- Explain source addresses, version ranges, and the dependency lock file.
- Choose normal initialization or a deliberate upgrade workflow.

## Summary

- Terraform CLI constraints and provider constraints control different versions.
- A version range permits eligible releases rather than selecting one exact release.
- The dependency lock file records selected provider versions and checksums.
- Use ordinary initialization for locked versions and review deliberate upgrades.
- Inspect the lock-file diff before merging a provider update.
