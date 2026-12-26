---
id: dbde-l-024
exam: databricks-data-engineer-associate
exam_version: Exam published 2026-05-04, guide updated 2026-08-06
objective_ids:
- dbde-cicd-4
lang: en
title: Validate and deploy bundles with the Databricks CLI
summary: Validate and deploy bundles with the Databricks CLI.
origin: ai-draft
sources:
- url: https://docs.databricks.com/gcp/en/dev-tools/cli/bundle-commands
  title: bundle command group
  checked: '2026-12-13'
  expect:
  - databricks bundle validate
  - Deploy a bundle to the remote workspace
- url: https://docs.databricks.com/aws/en/dev-tools/ci-cd/flows
  title: CI/CD workflows on Databricks
  checked: '2026-12-13'
  expect:
  - Validate notebook and workflow functionality with tools, such as Databricks CLI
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
A logistics company’s release pipeline deploys a bundle that defines a shipment ingestion job and a monitoring pipeline. A recent merge passed YAML parsing but failed during deployment because a resource field was misspelled. The pipeline also selected the developer workspace when the release operator expected staging. The platform engineer must establish a repeatable Databricks CLI sequence that catches configuration problems early, makes target selection visible, and records a controlled deployment result.
:::

## What you need to know

### Use the CLI lifecycle deliberately

The Databricks CLI provides bundle commands for validating configuration, deploying configured resources, and running bundle resources. Validation checks whether bundle configuration files are syntactically correct and returns a summary of bundle identity, target, workspace, and path. It can also issue warnings when a property is not present in the corresponding object schema. A validation success is valuable evidence, but it does not prove that every runtime behavior or business rule is correct.

The `bundle deploy` command deploys the bundle’s configured resources to the selected target. The `bundle run` command runs a resource declared in bundle configuration, such as a job or pipeline. These commands have different effects. A team should not use a command that runs a resource when the release request only asks for configuration validation. Similarly, a successful deployment does not establish that the job’s data quality checks pass.

Use the explicit `-t` target option in automation. A default target can be convenient for local development, but CI should state its intended environment in each command. A command with no explicit target can use whichever target is configured as default. That behavior is easy to overlook when a developer’s machine and a CI runner have different configuration or files. Repeating the target in validation and deployment makes the release record easier to inspect.

### Validate identity and source before deploying

A robust pipeline starts from a known repository revision and a controlled working directory containing `databricks.yml`. It authenticates through the organization’s approved mechanism, selects the target, and validates. Review the validation output for the bundle name, target, workspace host, and deployment path. A syntactically valid bundle directed at the wrong workspace is still an unsafe release.

The CLI may use configured authentication profiles or environment-based credentials. Keep credentials outside the repository and scope them to the task. Avoid echoing secrets into build logs. Use separate production credentials or approval gates if required by the organization’s access policy. A release pipeline should fail closed if authentication or target resolution is ambiguous. Do not use a successful login as evidence that the identity has the correct or intended permissions.

Validation cannot prove all runtime outcomes. It does not replace code review, integration tests, data quality checks, or an operational review of resource changes. The pipeline should perform the checks appropriate to the release: configuration validation before deployment, deployment to the intended workspace, and separate runtime or data checks after deployment. Preserve command output and commit identity in the release record, while avoiding sensitive output.

### Treat warnings and failures as actionable signals

The CLI validation command can warn about properties not found in an object schema. Such warnings can indicate a typo, an unsupported property, or a mismatch between the intended resource and the bundle schema. Do not silence or ignore a warning simply because the command exits successfully. Check the current resource configuration reference and fix the source or document the intentional reason for the warning.

When validation fails, do not deploy by skipping the step. The failure should block the release until the bundle is corrected and validated again. When deployment fails partway through, inspect the command output and workspace state before retrying. Avoid starting overlapping releases that might race to update the same resources. The run log should distinguish validation, deployment, and post-deployment checks so operators know which phase failed.

## How it works in practice

The logistics team uses one release job for a staging deployment. The simplified sequence below assumes the repository has already checked out the reviewed commit and the CLI has been installed and authenticated using a secured pipeline mechanism.

```bash
set -euo pipefail

# Confirm configuration and selected staging destination.
databricks bundle validate -t staging

# Deploy configured assets only after validation succeeds.
databricks bundle deploy -t staging

# Run a declared job when the release procedure calls for it.
databricks bundle run -t staging shipment_ingest
```

The team captures the commit hash before this sequence and retains the command status and useful output with the release record. It checks that validation reports `staging`, the expected workspace host, and the expected bundle path. If the target or workspace does not match the ticket, the release stops before deployment. If validation reports an unknown property, the engineer compares the key with the supported object schema and corrects the bundle rather than treating the warning as a harmless cosmetic issue.

The post-deployment job run is a separate operational action. Some releases may deploy resources without immediately running a production job, especially when the schedule controls its execution. A staging check can explicitly run the bundle job, then inspect its run state and outputs. A production release should follow the approved execution policy and protect production data. The command line should not smuggle secrets as `--var` arguments because command arguments can be exposed in process listings or logs. Use secure credential delivery and keep variable values non-secret where possible.

If the bundle defines multiple targets, validate and deploy with the same explicit target. Do not validate `staging` and then deploy with no target, because a default might point elsewhere. For a production release, use `databricks bundle validate -t prod` followed by `databricks bundle deploy -t prod`, with an approval step between them if policy requires it. Revalidate after any source change; a validation result for an earlier revision does not approve later edits.

| CLI action | Main purpose | What it does not prove |
|---|---|---|
| `databricks bundle validate -t staging` | Check bundle configuration and show deployment identity | Runtime success, correct business logic, or safe data outcome |
| `databricks bundle deploy -t staging` | Deploy configured bundle resources to selected target | That a job run or data quality check succeeded |
| `databricks bundle run -t staging shipment_ingest` | Run a declared resource | That another target was deployed or tested |
| Review command output | Confirm target and investigate warnings | That credentials or permissions are appropriate by themselves |

:::predict The release ticket names `staging`, but `databricks bundle validate -t staging` reports a workspace host that belongs to the development workspace and warns about an unknown resource property. No deployment has run yet. What should the operator do before continuing?
Stop before deployment. Verify the effective host and authenticated identity against the ticket, then compare the unknown property with the supported resource schema and correct the bundle or target configuration. Revalidate the same explicit target and source revision. A valid command exit alone does not establish that the intended workspace or resource configuration is correct.
:::

:::warning Common pitfalls
- **Validating without naming the target in CI.** State the target explicitly so a configured default cannot change the destination silently.
- **Treating validation as an integration test.** Run the required job or pipeline checks separately and inspect their outcomes.
- **Ignoring schema warnings.** Verify whether a property is supported and correct misspellings before deployment.
- **Deploying after a failed validation.** Make the validation gate block the deployment step.
- **Validating one revision and deploying another.** Tie both steps to the same reviewed commit and rerun checks after changes.
- **Printing sensitive command values in logs.** Use secured credential handling and keep secret material out of command output.
:::

:::exam-lens Exam focus
- Distinguish validation, deployment, and execution commands by their effects.
- Use the Databricks CLI bundle commands with an explicit target in automation.
- Interpret validation output and warnings as configuration signals.
- Identify which checks must occur outside bundle validation, including runtime and data checks.
- Build a release sequence that blocks deployment when validation fails.
:::

## Summary

- `bundle validate` checks configuration and reports bundle, target, and workspace identity.
- `bundle deploy` deploys resources, while `bundle run` executes a declared resource.
- Explicit target selection makes automation more predictable and reviewable.
- Validation is necessary but does not prove runtime correctness or data quality.
- Preserve the source revision and release evidence, and keep credentials out of logs.
