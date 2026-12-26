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

:::brief Scenario
A team laptop image was rebuilt, and the Terraform directory no longer contains its cached plugins. The configuration uses AWS and random providers, and a routine update unexpectedly proposes a newer provider release on another developer machine. The team needs deterministic provider selection, a clear upgrade procedure, and a way to restore a working directory safely.
:::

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


### Diagnostic review

### Worked diagnostic: initialization changes the locked provider

A workstation was rebuilt and the operator ran `terraform init -upgrade` to restore plugins. The resulting lock-file diff changes the AWS provider selection, while the ticket requested only a network tag update. A subsequent plan now proposes replacing an existing resource. The configuration constraint accepts both provider versions, so the upgrade command may have selected an eligible package; that does not make the resulting behavior an approved part of the tag change.

Pause the plan review and preserve the old and new lock files, Terraform CLI version, provider source and selected versions, checksums, and plan output. Confirm that the provider source address and constraint are unchanged and inspect the provider release notes for the selected version. Reinitialize from the committed lock file without requesting an upgrade, then compare the plan using the same workspace and variables. If the tag change is still proposed without the replacement, separate the provider upgrade into its own change. Test the upgrade against a representative workspace, review any state or schema effects, and merge the lock update with explicit approval. Do not hand-edit checksums or remove the lock file to force the old selection.

A lock file is part of the root module’s reproducibility record. It records the selected provider package and checksums; the version constraint defines the allowed range. Keep routine initialization distinct from a maintenance upgrade, and retain the platform-specific checksums needed by the supported runners through Terraform’s documented workflow.
:::predict The tag-only request is followed by `terraform init -upgrade`, a changed lock selection, and a replacement in the plan. What should be isolated before reviewing the infrastructure change?
Restore initialization from the committed lock file and regenerate the plan in the same context. Review the provider upgrade separately, including release notes and representative plan effects; do not hand-edit lock checksums.
:::

```oca-lab
{
  "id": "tf-l-2a-provider-lock-upgrade-review",
  "type": "branch",
  "title": "Separate a provider upgrade from a resource change",
  "prompt": "Use lock and plan evidence to decide how to review the provider selection.",
  "start": "lock",
  "nodes": {
    "lock": {
      "prompt": "A tag-only change is accompanied by `terraform init -upgrade`; `.terraform.lock.hcl` changes and the plan now replaces a resource. What should happen first?",
      "choices": [
        {
          "label": "Separate the provider upgrade from the tag request and re-plan from the committed lock file in the same context.",
          "verdict": "best",
          "outcome": "The infrastructure request can be evaluated without mixing in an unreviewed provider change.",
          "explain": "Preserve both lock selections and determine whether the replacement is caused by the upgrade.",
          "next": "upgrade"
        },
        {
          "label": "Edit the checksum line by hand to restore the previous provider package.",
          "verdict": "avoid",
          "outcome": "The lock record may no longer correspond to a verified package.",
          "explain": "Use Terraform’s supported initialization workflow for lock-file changes."
        },
        {
          "label": "Accept the replacement because the constraint allowed the selected provider version.",
          "verdict": "avoid",
          "outcome": "A permitted version is not automatically an approved behavior change.",
          "explain": "Review provider selection and its plan effects as a maintenance change."
        }
      ]
    },
    "upgrade": {
      "prompt": "The separate provider update is proposed. What evidence should accompany its review?",
      "choices": [
        {
          "label": "Only confirmation that initialization completed without an error.",
          "verdict": "avoid",
          "outcome": "Successful installation does not establish safe resource behavior.",
          "explain": "Initialization prepares dependencies but does not assess operational plan effects."
        },
        {
          "label": "The lock-file diff, source and version, release notes, checksums, and representative plans.",
          "verdict": "best",
          "outcome": "The provider selection and observable effects can be reviewed together.",
          "explain": "Test the selected version against representative environments before merging."
        },
        {
          "label": "A deleted lock file so each runner can choose its own eligible version.",
          "verdict": "avoid",
          "outcome": "Runners may select different packages within the accepted range.",
          "explain": "Keep the committed root-module lock file as the repeatable selection record."
        }
      ]
    }
  }
}
```
:::warning Common pitfalls
- **Putting provider version under required_version.** These are separate constraints.
- **Deleting the lock file during an incident.** It can select different provider packages.
- **Using -upgrade in every routine initialization.** Reserve upgrades for reviewed maintenance.
- **Assuming a constraint pins an exact release.** A range allows multiple eligible versions.
:::

:::exam-lens Exam focus
- Distinguish CLI and provider version constraints.
- Explain source addresses, version ranges, and the dependency lock file.
- Choose normal initialization or a deliberate upgrade workflow.
:::

## Summary

- Terraform CLI constraints and provider constraints control different versions.
- A version range permits eligible releases rather than selecting one exact release.
- The dependency lock file records selected provider versions and checksums.
- Use ordinary initialization for locked versions and review deliberate upgrades.
- Inspect the lock-file diff before merging a provider update.
