---
id: dbde-l-023
exam: databricks-data-engineer-associate
exam_version: Exam published 2026-05-04, guide updated 2026-08-06
objective_ids:
- dbde-cicd-3
lang: en
title: Promote bundle resources across workspace targets
summary: Promote bundle resources across workspace targets.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/dev-tools/bundles/settings
  title: Declarative Automation Bundles configuration
  checked: '2026-12-13'
  expect:
  - databricks.yml
  - databricks bundle deploy -t prod
- url: https://docs.databricks.com/aws/en/dev-tools/bundles/overrides
  title: Override with target settings
  checked: '2026-12-13'
  expect:
  - takes precedence over
  - target settings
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
A healthcare analytics team has approved a daily claims pipeline in its development workspace. The team now needs to test the same resource definitions in a quality workspace and later promote them to production. Previous releases copied notebooks and job settings manually, which left different schedules and retry policies in each workspace. The release manager wants one declarative bundle, explicit deployment targets, and a clear separation between promoting configuration and moving data.
:::

## What you need to know

### A bundle describes deployable resources

A Declarative Automation Bundle groups configuration and source assets for deployment. Its root `databricks.yml` defines the bundle and can include resource configuration files. Resources can describe jobs, pipelines, and other supported workspace assets. Keeping those definitions in version control allows the team to review their changes alongside application code and deploy the reviewed revision to more than one workspace.

A target is a named deployment context. It can provide workspace connection settings and target-specific values or overrides. Targets are not independent copies of a project. They are selections that combine shared configuration with settings for a particular destination. A bundle can have a default target, but a production deployment should still make the target explicit in a controlled release step. The command should identify the intended destination, and the credential or service principal used by that step should have only the permissions needed for its work.

Targets let an organization separate development, test, and production workspaces, but a target name alone does not prove that the correct workspace is configured. A mistaken host or profile can direct a valid bundle to the wrong place. Review both the logical target and the effective workspace identity. Give each environment a distinct deployment path where appropriate. Bundle substitutions such as `${bundle.target}` can help make paths distinct and reduce collisions when several targets deploy the same bundle name.

### Promotion means deploying the same reviewed revision

A safe promotion process advances a versioned source revision through environments. The team validates and deploys a commit to the test target, runs its acceptance checks, then deploys that same commit to production after approval. Rebuilding or editing files between test and production weakens the evidence: the production deployment is no longer the artifact that passed the earlier checks.

A bundle deployment manages the configured workspace resources. It does not copy the source data from development into production, and it does not make production data safe for testing. Data promotion, schema migration, and workspace resource deployment are separate concerns. Use environment-specific catalogs and storage locations so an integration test cannot overwrite production tables. A configuration promotion should be paired with an explicit data strategy where the application needs seeded or representative data.

Bundle target settings can override shared values. For example, a target may change a workspace path, variable, job cluster setting, or artifact setting. The target-level setting takes precedence when the same supported setting is defined at both levels. Some resource settings are combined using matching keys, such as a task key or job cluster key. A typo in the matching identifier may prevent the intended settings from joining. Validate the bundle and inspect the resolved configuration rather than assuming that visually similar YAML keys are merged as intended.

### Plan access and lifecycle carefully

A deployment identity should be managed by the organization’s approved authentication process. Do not place a personal access token in source control or an ordinary bundle variable. Separate identities across environments when policy requires different approval or access boundaries. Limit write access to production resources and preserve the release log linking the commit, target, approver, and deployment outcome.

A target deployment can update workspace resources described by the bundle. Removing a resource from configuration or changing identity-related settings can have consequences beyond a simple edit. Review the CLI’s documented lifecycle behavior and the proposed change carefully before using commands that remove deployed resources. Production rollouts should include an explicit rollback or recovery plan for the data pipeline, not just a previous YAML file. For stateful data, reverting code cannot necessarily reverse already written records.

## How it works in practice

Suppose the claims team defines one job and one pipeline in the bundle. The target settings choose workspace and catalog for each environment. The abbreviated example illustrates the target structure; use actual workspace and resource identifiers only in the team’s secured configuration.

```yaml
bundle:
  name: claims_curated

workspace:
  host: ${var.workspace_host}

variables:
  workspace_host:
    description: Workspace URL for selected deployment target
  claims_catalog:
    description: Governed catalog for the selected environment

targets:
  test:
    variables:
      workspace_host: https://test-workspace.example
      claims_catalog: claims_test
  prod:
    variables:
      workspace_host: https://prod-workspace.example
      claims_catalog: claims
```

The resource definition references the catalog variable. On a release candidate, CI checks out the approved commit, authenticates to the test workspace, and runs bundle validation for `test`. The reviewer confirms the output names the expected bundle, target, and workspace. The pipeline deploys with `databricks bundle deploy -t test`, then runs non-production acceptance checks against the test catalog. If a check fails, the team fixes the source, reviews a new commit, and repeats the test deployment.

After approval, production promotion checks out the same tested commit. CI uses the production deployment identity, validates with `-t prod`, and confirms the reported workspace before deployment. The release log records the commit hash, target, identity, and result. The pipeline is then observed for successful startup and expected table writes. If the deploy succeeds but the data quality check fails, the incident response should account for data already written. A source rollback may restore a prior job definition, but it does not automatically undo table changes.

The distinction between promoting workspace assets and promoting data is important. A bundle may deploy a job that references a catalog, but it does not transform a development dataset into a production dataset simply because the resource was deployed. Keep production credentials and data permissions out of the test stage. Use synthetic or approved test data in lower environments and verify catalog resolution before any write operation.

| Release activity | What advances | Evidence to retain |
|---|---|---|
| Validate target | Configuration and selected deployment context | CLI output, target, workspace identity |
| Deploy to test | Bundle resources in test workspace | Commit, deploy result, test report |
| Approve promotion | Tested source revision | Review and release approval |
| Deploy to production | Same bundle revision in production | Commit, target, identity, deploy result |
| Verify operation | Runtime behavior and data outcomes | Job run, data checks, incident record if needed |

:::predict Commit `a71c9d2` passed acceptance checks in the test workspace, but a follow-up edit changed the job retry policy before the production command. The release log still references `a71c9d2`. What evidence is missing, and what should happen next?
The production source no longer matches the tested revision, so the existing acceptance result does not cover the edited retry policy. Create and review a new commit, deploy that same revision to test, repeat acceptance checks, then promote it after approval. Keep the production deployment stopped until the tested and deployed commit match.
:::

```oca-lab
{
  "id": "dbde-023-promotion-branch",
  "type": "branch",
  "title": "Promote the reviewed bundle revision",
  "start": "test",
  "nodes": {
    "test": {
      "prompt": "Commit a71c9d2 passed test acceptance, but the branch now contains an untested retry-policy edit. What should the release manager do?",
      "choices": [
        {
          "label": "Deploy the edited branch to production because the bundle already passed validation.",
          "verdict": "avoid",
          "outcome": "Production would receive an untested revision",
          "explain": "Validation and acceptance for a71c9d2 do not cover the later retry-policy edit. A successful configuration check is not evidence that the changed behavior passed test."
        },
        {
          "label": "Create and review a new commit, deploy that same commit to test, and repeat the acceptance checks.",
          "verdict": "best",
          "outcome": "Test evidence can be tied to the candidate revision",
          "explain": "Promotion is defensible when the tested source revision is the one approved for production. The changed retry policy needs its own acceptance evidence.",
          "next": "production"
        }
      ]
    },
    "production": {
      "prompt": "The new commit passes test. The production target reports an unexpected workspace host during validation. What is the next release action?",
      "choices": [
        {
          "label": "Stop, confirm the target host and identity against the release ticket, then validate again before deploy.",
          "verdict": "best",
          "outcome": "The production destination is checked before mutation",
          "explain": "A target label does not prove workspace identity. Resolve the host mismatch while no production resources have been changed."
        },
        {
          "label": "Deploy anyway and confirm the workspace after resources appear.",
          "verdict": "avoid",
          "outcome": "A valid bundle could be applied to the wrong workspace",
          "explain": "Post-deployment inspection is too late to prevent an unintended target write. Confirm effective identity before deployment."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Copying resources by hand between workspaces.** Deploy the reviewed bundle revision to each intended target.
- **Assuming the target label identifies the workspace.** Verify the effective host and authenticated identity before deploying.
- **Treating resource promotion as data promotion.** Manage datasets, schemas, and test fixtures with a separate data plan.
- **Testing one commit and deploying another.** Promote the same reviewed source revision that passed acceptance checks.
- **Giving the test pipeline production write access.** Use environment-specific catalogs and least-privilege deployment identities.
- **Assuming every target override merges automatically.** Match resource keys correctly and inspect the resolved configuration.
:::

:::exam-lens Exam focus
- Explain how bundle targets represent deployment contexts.
- Choose an approach that promotes reviewed resources across workspaces consistently.
- Identify why workspace identity and target selection both need verification.
- Distinguish workspace asset deployment from data movement or data migration.
- Describe how target-level settings affect shared resource configuration.
:::

## Summary

- A bundle keeps resource definitions in a versioned project that can be deployed to multiple targets.
- A target combines shared configuration with environment-specific workspace and resource settings.
- Promote the same tested source revision through each environment and retain deployment evidence.
- Resource deployment does not move or sanitize the underlying data.
- Verify workspace identity, access boundaries, and data effects before production writes.
