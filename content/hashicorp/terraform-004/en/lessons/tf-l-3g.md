---
id: tf-l-3g
exam: terraform-004
exam_version: Terraform 1.12
objective_ids:
- tf-3g
lang: en
title: Format Terraform configuration
summary: Use terraform fmt to apply canonical Terraform style and check formatting
  in local and CI workflows.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/terraform/cli/commands/fmt
  title: terraform fmt command reference
  checked: '2026-12-12'
  expect:
  - terraform fmt command formats Terraform configuration file contents so that it matches the canonical format and style
- url: https://developer.hashicorp.com/terraform/language/style
  title: Terraform configuration style guide
  checked: '2026-12-12'
  expect:
  - Run terraform fmt and terraform validate before committing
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
A platform repository has several contributors editing HCL with different editor settings. Reviewers spend time on whitespace changes mixed with logic changes, and CI reports inconsistent files. The team adopts terraform fmt before review and a non-writing formatting check in CI so diffs stay readable and style is predictable.
:::

## What you need to know

### Purpose and decision boundary

terraform fmt formats Terraform configuration files to the canonical style recognized by the Terraform CLI. It applies a subset of Terraform language style conventions and other readability adjustments. It is intentionally opinionated and has no customization options. Teams can therefore rely on a common formatter instead of arguing over alignment or hand-editing whitespace.

### Operational behavior

With no target argument, terraform fmt scans configuration files in the current directory. A target can be a directory or a specific file. The -recursive option includes subdirectories; without it, Terraform processes the specified or current directory only. This distinction matters in a repository with nested modules. A root-only formatting command may miss a child module unless the workflow walks recursively.

The default behavior rewrites files that need formatting and lists affected paths. This can be used locally before staging a change. The -check option checks formatting and exits with status zero when input is formatted, otherwise non-zero. It implies -write=false, so CI can fail a pull request without modifying the checkout. The -diff option displays proposed textual changes, which helps identify formatter-only adjustments.

### Inputs, scope, and review

Formatting is not validation. terraform fmt does not prove that provider references exist, expressions are valid for the intended values, or a plan has acceptable effects. Use terraform validate after initialization for configuration validation, and terraform plan to inspect intended infrastructure changes. A clean formatter result addresses presentation consistency only.

For the platform repository, developers run terraform fmt -recursive from the root module before committing. CI runs terraform fmt -check -recursive and reports any unformatted file. Because check mode does not rewrite files, a contributor can reproduce the issue locally and commit the formatter output. The code review then focuses on logic and resource changes rather than incidental whitespace.

## How it works in practice

The platform team has several module directories and wants CI to enforce canonical formatting. It formats the owned tree locally, then checks the same scope without rewriting CI files.

```shell
# Format files in the current module tree.
terraform fmt -recursive

# CI verification without rewriting the checkout.
terraform fmt -check -recursive

# Inspect the changes that formatting would make to one file.
terraform fmt -diff main.tf
```

A formatter may change alignment or line wrapping across several files. Review its diff and keep formatting changes separable from behavior changes when that improves review. Avoid treating every formatting rewrite as semantic, but do inspect nearby HCL edits to make sure a manual change did not alter a value. The formatter handles syntax-aware formatting, yet human review remains responsible for intent.

### Interpret the result

Formatting conventions can evolve between Terraform versions. HashiCorp recommends proactively running fmt after upgrading Terraform to adopt changes. A repository should use a known CLI version in local instructions and CI to reduce noisy differences. A formatter update can create a mechanical diff, so communicate the tool version and keep that cleanup easy to review.

Standard input can be used by supplying a single dash as the target. In that case Terraform does not overwrite the source stream. This is useful for editor integrations, but most repositories should prefer file-based commands for clear CI behavior. Use -no-color where a log consumer cannot interpret terminal formatting sequences.

### Review evidence and handoff

Common mistakes include running fmt from the wrong directory, forgetting nested modules, assuming fmt validates syntax, and using write mode in CI. The corrective action is simple: specify the repository scope, include -recursive when needed, use -check for a gate, and run validation separately. A formatter check should not be confused with a plan review or provider initialization.

The exam tests whether you know the purpose and behavior of terraform fmt. It normalizes source style; it does not apply infrastructure. Recognize -check as a non-writing verification mode and -recursive as the option for nested directories. Do not invent configurable style flags because the command is intentionally opinionated.

For a large repository, run the formatting check against the same directory tree that the deployment workflow uses. A module copied into a separate path or generated after the check can escape the gate, so keep the checked scope explicit. CI output should identify files needing changes and provide enough context for the contributor to reproduce the result. A formatter should be deterministic for a pinned Terraform CLI. If upgrading the CLI changes formatted output, treat that as a deliberate maintenance change, review the diff, and update the local and CI versions together. Keep the formatter gate separate from plan approval so a style failure cannot be mistaken for an infrastructure failure. Teams can fix formatting and rerun the check without changing provider credentials or contacting a remote API. This separation makes the signal from each job easier to diagnose. Keep logs retained.

## Comparison

| Command | Writes files? | Typical purpose |
| --- | --- | --- |
| terraform fmt | Yes | Format current directory |
| terraform fmt -recursive | Yes | Format nested modules too |
| terraform fmt -check -recursive | No | Fail CI when any nested file is unformatted |
| terraform fmt -diff FILE | No implied rewrite for diff output | Review formatting changes |

### Operational review

A formatting-only review should show whitespace and canonical layout changes, not changes to expressions or resource values. If the diff includes semantic edits, separate them before approval so the reviewer can assess behavior independently. On a branch with several modules, use the repository's intended root and check the formatter version used by automation. A clean formatter result is evidence of style consistency, not a substitute for `terraform validate` or a plan.


### Diagnostic review

### Worked diagnostic: CI passes formatting but misses a nested module

The root module’s `terraform fmt -check` passes in CI, but a reviewer finds a formatting-only diff in `modules/network/main.tf`. Local instructions tell contributors to run recursive formatting from the repository root. The CI job invoked the default command from a subdirectory, so its scope did not include the nested module. This is a gate-scope mismatch, not evidence that the file is already formatted. The pull request also changes a resource argument, so the reviewer must keep mechanical formatting separate from behavioral edits.

Record the CI working directory, exact Terraform CLI version, formatter command, and file tree covered by that job. Run a non-writing diff check against the intended module tree with the same CLI version. Have the contributor format the owned files locally with the expected recursive scope, inspect the diff, and separate formatter-only changes if that helps reviewers isolate the HCL behavior change. Update CI to use the documented repository root and recursive check if nested modules are in scope. Rerun the gate on the exact revised commit; do not infer scope from the workflow label.

Then run validation separately and use a plan for infrastructure effects. Formatting checks canonical layout only. A clean formatter result does not prove syntax validity, provider compatibility, or safe actions. Keep the output clear about the checked directory and Terraform version so future maintainers can reproduce the result. If generated or vendored Terraform files exist, explicitly document whether the formatter owns them before expanding the scope.
:::predict Evidence: CI reports a clean root formatting check, but `modules/network/main.tf` fails the same-version local recursive check. What should be corrected?
Align CI’s working directory and recursive scope with the repository’s intended tree, format and review the owned files, and rerun the gate on the revised commit. Run validation and planning as separate checks.
:::
:::warning Common pitfalls
`terraform fmt -check -recursive` is suitable for CI because it reports files that need formatting without rewriting the checkout. Run `terraform fmt -recursive` locally when you intend to change files, then inspect the diff. Formatting does not validate expressions, initialize providers, or contact the remote API. A CI job that only checks formatting should report that scope plainly.
:::

:::exam-lens Exam focus
Formatting can create a large diff when previously inconsistent files are included. Keep mechanical formatting separate from semantic edits when review clarity matters, and include only the module tree intended by the change. If generated or vendored Terraform files are present, choose the directory scope deliberately so the command does not rewrite files the team does not own.
:::

## Summary

- terraform fmt applies Terraform CLI formatting to configuration files.
- Use -check in CI when the checkout should remain unchanged.
- Choose the directory scope deliberately in repositories with multiple modules.
- Review formatting diffs separately from changes to expressions or values.
- Formatting does not replace validation, planning, or provider checks.
