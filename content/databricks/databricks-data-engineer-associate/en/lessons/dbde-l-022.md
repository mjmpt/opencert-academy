---
id: dbde-l-022
exam: databricks-data-engineer-associate
exam_version: Exam published 2026-05-04, guide updated 2026-08-06
objective_ids:
- dbde-cicd-2
lang: en
title: Configure bundle variables and target overrides safely
summary: Configure bundle variables and target overrides safely.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/dev-tools/bundles/variables
  title: Substitutions and variables in Declarative Automation Bundles
  checked: '2026-12-13'
  expect:
  - --var
- url: https://docs.databricks.com/aws/en/dev-tools/bundles/settings
  title: Declarative Automation Bundles configuration
  checked: '2026-12-13'
  expect:
  - targets
  - target deployment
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
A regional grocery company maintains a Lakeflow Job that loads daily sales data into a governed catalog. The same definition must run in a developer workspace, a quality workspace, and production, each with a different catalog and warehouse. A release review found that a developer had hard-coded the production catalog in one task. The data platform team needs environment-specific values with a predictable resolution path and a safe way to inspect the effective configuration before deployment.
:::

## What you need to know

### Keep the shared definition portable

Declarative Automation Bundles use a YAML configuration, commonly `databricks.yml`, to describe resources and deployment targets. A target represents a context for deployment, including workspace settings and target-specific resource details. Put stable resource structure in shared configuration. Put values that legitimately vary by environment in target settings or variables. That boundary makes a single reviewed job definition usable in multiple workspaces without copying and diverging entire configurations.

A custom variable is declared in the top-level `variables` mapping and referenced with `${var.name}`. A variable can have a description and a default. Define a useful non-production default only when it is safe for an operator who forgets to select a target. If a value must always be supplied, omit the default so validation or deployment exposes the missing input. Never make a production catalog the accidental fallback for an unspecified target.

Bundle variables are resolved at deployment time. They are appropriate for differences such as a catalog name, an existing warehouse ID, or an environment-specific path. They do not automatically become per-run overrides. If a pipeline must use a different business date on each run, model that as a job parameter rather than embedding it as a deployment variable. This distinction prevents a common operational surprise: changing a bundle variable at run time does not rewrite the already deployed resource configuration.

### Understand the resolution order

Databricks CLI resolves a variable from the first source it finds. Command-line `--var` values have the highest precedence, followed by environment variables prefixed `BUNDLE_VAR_`, a target-specific `variable-overrides.json` file, target variable mappings, and finally the top-level default. A release system can therefore accidentally mask the value committed in `databricks.yml` if an old environment variable remains in its runner environment.

Treat precedence as part of the release design. For each variable, record its intended owner. A pipeline should not quietly combine a stale runner variable, a local override file, and a target mapping without anyone knowing which one wins. Prefer one deliberate mechanism for routine environment configuration. Use command-line values for short-lived explicit overrides, not as an undocumented substitute for versioned target configuration.

The override file path is `.databricks/bundle/<target>/variable-overrides.json`. It can hold values without changing the main bundle files, which is useful for local setup, but this also means it may be untracked or machine-specific. Do not rely on an operator’s private file for a value required by CI. Keep secrets in an approved secret mechanism and use sensitive bundle variables only for supported sensitive fields. Do not commit credentials as ordinary variable values.

### Use substitutions for deployment context

Some values do not need custom variables. Bundle substitutions expose context such as `${bundle.name}`, `${bundle.target}`, `${workspace.host}`, and `${workspace.current_user.userName}`. A workspace root path can include the bundle name and target so that deployments have distinct locations. That reduces accidental overlap between a development deployment and a production deployment of the same bundle.

Substitutions and variables solve related but different problems. A substitution retrieves known deployment context or a resource field. A custom variable supplies an input chosen for the deployment. Use the target name itself when it is the meaningful environment discriminator. Do not create a custom variable that duplicates a built-in substitution without a clear reason, because two values that appear to mean the same thing can drift apart.

## How it works in practice

A data team defines a common job and chooses catalog and warehouse values by target. The following fragment is intentionally limited to configuration structure. The workspace hosts and IDs must match the team’s actual approved workspaces.

```yaml
bundle:
  name: sales_ingestion

variables:
  destination_catalog:
    description: Catalog receiving this environment's sales tables
    default: sales_dev
  warehouse_id:
    description: Existing SQL warehouse for this deployment

targets:
  dev:
    default: true
    variables:
      destination_catalog: sales_dev
      warehouse_id: 1111111111111111
  prod:
    variables:
      destination_catalog: sales
      warehouse_id: 2222222222222222
```

A job resource can then refer to `${var.destination_catalog}` rather than naming a production catalog directly. The team first validates the intended target and checks the reported target and workspace identity. It can supply a missing value through the target mapping or explicitly on a command. For example, `databricks bundle validate -t prod` selects the production target, while `databricks bundle validate -t prod --var="warehouse_id=2222222222222222"` provides a one-command value. If both are present, the command-line value wins.

The operator should test the exact resolution path used by deployment. If CI relies on `BUNDLE_VAR_destination_catalog`, the same variable must be set in the deploy step, and the runner must not inherit a stale value from a previous job. If a local override file is used, inspect whether it is part of the repository and decide whether that is the team’s intended source of truth. A successful validation under one environment says nothing about another target that was not selected.

Before promoting the change, review the target mapping and confirm that the resource uses the variable at the intended property. A variable declared but never referenced has no operational effect. A reference with a misspelled name can fail validation. A variable that sets the wrong catalog can pass syntax checks while still directing writes to the wrong governed location. Configuration validation is a useful structural check, not a substitute for checking identity, access, and destination semantics.

| Configuration mechanism | Best fit | Review concern |
|---|---|---|
| Top-level default | Safe common or local fallback | Must not point accidentally at production |
| Target variable mapping | Versioned dev, test, or production values | Check target selection and resource references |
| `--var` option | Explicit short-lived override | Highest precedence can mask committed values |
| `BUNDLE_VAR_` environment variable | CI-provided deployment input | Inspect runner environment and secret handling |
| Target override JSON | Local or target-scoped override file | May be absent from version control and CI |
| Bundle substitution | Context such as bundle target or workspace host | Avoid duplicating context as a custom input |

:::predict The release mapping sets `destination_catalog` to `sales`, but the runner still exports `BUNDLE_VAR_destination_catalog=sales_dev`; `databricks bundle validate -t prod` resolves `sales_dev`. Which source wins, and what should be corrected before deployment?
The environment variable has higher precedence than the target mapping, so validation is resolving the configured runner value. Remove or deliberately update that stale variable, rerun validation for `prod`, and confirm the effective catalog and workspace. Do not deploy while the resolved destination differs from the approved production value.
:::

:::warning Common pitfalls
- **Treating a bundle variable as a job-run parameter.** Variables resolve during deployment. Use a job parameter for values that change for each run.
- **Assuming the target mapping always wins.** Command-line and environment values have higher precedence. Inspect the complete execution environment.
- **Using production as the default.** Choose a safe default or require an explicit value so an omitted target cannot write to production unnoticed.
- **Relying on an untracked override file in CI.** Put required environment values in a controlled and repeatable configuration source.
- **Assuming validation proves the destination is correct.** Confirm the selected target, workspace identity, catalog, and permissions separately.
- **Storing credentials in ordinary variables.** Use the platform’s supported secret handling and restrict who can access deployment credentials.
:::

:::exam-lens Exam focus
- Select bundle variables for values that differ by deployment environment.
- Recognize that variables are resolved during deployment, while job parameters can vary at run time.
- Apply the precedence order when multiple sources define the same variable.
- Distinguish custom variables from built-in substitutions such as `${bundle.target}`.
- Diagnose why a CI deployment resolves a different value than the committed target mapping.
:::

## Summary

- Keep shared resource structure in the bundle and environment-specific values in target configuration.
- The CLI checks command-line values, environment variables, target override JSON, target mappings, and defaults in that order.
- Bundle variables are deployment inputs, not automatic per-run job parameters.
- Validate the selected target and effective values before deployment.
- Keep secrets out of ordinary YAML and confirm the workspace and destination independently.
