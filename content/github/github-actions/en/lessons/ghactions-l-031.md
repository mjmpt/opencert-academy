---
id: ghactions-l-031
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-enterprise-6
lang: en
title: Place configuration at the narrowest useful scope
summary: Choose organization, repository, or environment scope for encrypted secrets and non-sensitive variables,
  then review who can use them.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/how-tos/write-workflows/choose-what-workflows-do/use-secrets
  title: Using secrets in GitHub Actions
  checked: '2026-12-13'
  expect:
  - create secrets at the repository, environment, and organization levels
  - secrets are not passed to the runner when a workflow is triggered from a fork
- url: https://docs.github.com/en/actions/concepts/workflows-and-actions/variables
  title: Variables
  checked: '2026-12-13'
  expect:
  - non-sensitive configuration information
  - organization, repository, or environment level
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
A software company runs workflows in 24 repositories. Every build needs the same package registry URL, but only two deployment repositories should receive the production credential. Staging and production also use different endpoints. The platform team needs a scope design that reduces duplication without granting every repository access to deployment credentials.
:::

## What you need to know

### Secrets and variables hold different kinds of data

GitHub Actions secrets are for sensitive values such as credentials. GitHub stores them so workflows can reference them without placing the value in workflow source. A secret is not a general-purpose encrypted file store. Workflows should pass it only to the step that needs it and avoid printing it. Masking helps prevent accidental display, but it does not make an unsafe workflow safe. A step that can read a credential can send it elsewhere, so permissions and trusted code still matter.

Configuration variables are intended for non-sensitive values such as a package endpoint, deployment region, or feature setting. GitHub exposes custom configuration variables through the `vars` context. Variables can be defined at organization, repository, or environment scope. They are rendered unmasked in build output by default. If a value would cause harm when copied into a public log, store it as a secret instead.

The two systems can have similar names, but their purpose differs. A variable communicates configuration. A secret protects a credential or other confidential value. Neither should be used as a substitute for workflow permissions. A deployment token should have only the required permissions and should be made available to only the relevant job or step.

### Scope controls reuse and exposure

An organization-level value is useful when multiple repositories need the same setting. Organization secrets can be made available to all repositories, private repositories, or selected repositories, subject to the organization policy and the caller's permissions. Organization variables can likewise use repository access policy. A broad setting reduces repeated administration, but it increases the number of repositories that may use the value.

A repository-level value belongs to one repository and is available to workflows there. Use it for a repository-specific credential or configuration that does not need to be shared. Repository scope limits accidental sharing across the organization, though it still makes the value available to workflows in that repository according to GitHub's rules.

An environment-level value belongs to a named deployment environment, such as `staging` or `production`. The workflow job must declare that environment to use its environment secrets and variables. This lets a team associate production-only configuration with a deployment job and use environment protections such as required reviewers or deployment branch restrictions. The value is not a replacement for the protection settings. Configure both the scope and the environment's controls.

### Resolve overlap deliberately

If the same configuration variable name exists at multiple levels, the narrower level takes precedence. Repository scope takes precedence over organization scope. Environment scope takes precedence over both when the job runs in that environment. This supports a shared default with specific overrides, but it can also hide a stale value. A reviewer should inspect the effective context for the target job rather than assuming the organization default is in use.

Secret selection is not a fallback strategy. Select the level that matches the intended access boundary. Organization policy determines which repositories may access an organization secret. Repository secrets are tied to the repository. Environment secrets are tied to a declared environment and are subject to environment availability and protection behavior. Keep the names clear, and remove old values when the credential or deployment model changes.

| Scope | Good fit | Review question |
|---|---|---|
| Organization | Shared non-sensitive defaults or a credential deliberately shared by several repositories | Is repository visibility limited to the required set? |
| Repository | A value used by workflows in one repository | Can any workflow in this repository reach it? |
| Environment | Deployment-specific values for staging or production | Does the job declare the intended protected environment? |

Select scope by identifying the smallest group of workflows that needs the value. An organization secret can support shared automation, but broad availability increases the number of repositories and maintainers that must be included in the trust review. A repository secret is appropriate when one repository owns the integration. An environment secret belongs to a deployment boundary and can be withheld until that environment's protection rules are satisfied. Variables hold configuration that is not confidential, such as a service endpoint or deployment region; they should not be used to conceal credentials. When values of the same name exist at multiple scopes, make the intended precedence visible in the workflow and avoid accidental shadowing. Keep names descriptive and remove entries that no longer have an active consumer. For an audit, record the owner, purpose, scope, and rotation or review process. This makes it possible to reduce access when a repository, team, or deployment responsibility changes.

## How it works in practice

For the package URL, the platform team defines an organization variable named `PACKAGE_REGISTRY_URL` and limits it to repositories that build packages. Each repository can inherit the common value. If one repository uses a migration endpoint, its repository variable with the same name overrides the shared value for that repository.

The production credential is different. The team creates a `production` environment in each deployment repository, configures its protection rules, and adds a `PROD_PUBLISH_TOKEN` environment secret. The deployment job names the environment. The build job does not. This makes the credential unavailable to unrelated build steps and gives the production deployment its own approval boundary.

```yaml
name: Publish
on:
  workflow_dispatch:

jobs:
  build:
    runs-on: ubuntu-latest
    steps:
      - run: echo "Building package for ${{ vars.PACKAGE_REGISTRY_URL }}"

  publish:
    needs: build
    runs-on: ubuntu-latest
    environment: production
    steps:
      - name: Publish approved package
        env:
          REGISTRY_URL: ${{ vars.PACKAGE_REGISTRY_URL }}
          PUBLISH_TOKEN: ${{ secrets.PROD_PUBLISH_TOKEN }}
        run: ./scripts/publish.sh
```

The example passes values through step environment variables rather than embedding them in a command string. The workflow source shows which step receives the token. The publish script must still avoid logging the token, and the repository should restrict who can change that script or workflow. A public pull request should not be able to alter the trusted deployment path and obtain a production secret.

Before rollout, inventory every repository and environment that consumes each name. Confirm that organization visibility is selected appropriately, repository overrides are intentional, and the production job declares `environment: production`. Run a staging deployment and inspect the workflow log for accidental credential output. Rotate any credential that has already appeared in logs or source history.

:::predict Evidence: `PACKAGE_REGISTRY_URL` is an organization variable limited to package repositories, but a migration repository has a repository-level value of the same name; its job log shows the migration endpoint. Which value should the operator expect, and what should be documented?
Answer: the repository-level value takes precedence in that repository. Document the intended override, owner, and scope, and check the effective context before changing the organization default.
:::

:::warning Common pitfalls
- **Putting a credential in a variable.** Variables are normally visible in output. Store sensitive values as secrets and restrict the steps that receive them.
- **Sharing an organization secret with every repository by default.** Choose selected repository access when only a subset needs the credential.
- **Assuming an environment secret is available to every job.** The job must target the environment, and its protection rules can govern access.
- **Creating the same variable at several scopes without documenting precedence.** The narrower value can override the shared default. Remove unintended overrides.
- **Treating a masked secret as harmless to expose.** Masking does not stop a workflow from transmitting a value or encoding it in a different form.
- **Using a secret to solve an authorization problem.** A secret supplies a value. Workflow and token permissions still define what actions are authorized.
:::

:::exam-lens Exam focus
- Choose organization scope for controlled reuse across repositories.
- Distinguish non-sensitive configuration variables from sensitive secrets.
- Select repository scope when a value belongs to one repository.
- Select environment scope for deployment-specific values and connect the job to the environment.
- Evaluate organization repository access policies and variable precedence.
:::

## Summary

- Use secrets for sensitive values and variables for non-sensitive configuration.
- Organization scope can centralize values but requires deliberate repository access policy.
- Repository scope confines a value to one repository.
- Environment scope attaches deployment values to a named environment and its protections.
- A narrower configuration variable overrides a value with the same name at a broader scope.
- Limit which jobs receive credentials and review the code that can use them.
