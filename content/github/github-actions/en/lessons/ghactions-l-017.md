---
id: ghactions-l-017
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-consume-5
lang: en
title: Choose workflow templates for repeatable repository setup
summary: Select organization workflow templates, public starter workflows, or reusable workflows according to whether
  teams need a copy, a starting point, or centrally maintained execution.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/how-tos/reuse-automations/create-workflow-templates
  title: Creating workflow templates for your organization (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - create a new repository named .github
  - workflow-templates
- url: https://docs.github.com/en/actions/how-tos/write-workflows/use-workflow-templates
  title: Using workflow templates (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Choose a workflow
  - Click Configure
- url: https://docs.github.com/en/actions/how-tos/reuse-automations/reuse-workflows
  title: Reuse workflows (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - on must include workflow_call
  - directly within a job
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
A software group has 35 repositories, and new teams repeatedly omit the same test and permission settings when they create workflows. The platform team wants an approved starting configuration to appear in the Actions setup flow. It also wants shared build logic to receive bug fixes after teams have adopted it.
:::

## What you need to know

### Templates solve the first-run problem

A workflow template helps someone create a workflow file in a repository. It is a starting point that is copied into the destination repository. After creation, the destination owns its copy. Editing the original template later does not silently rewrite workflows already copied by other repositories. This makes templates useful for defaults and guided setup, but not for centrally enforcing future changes.

GitHub provides public starter workflow templates for common languages and tasks. A repository owner can select a suggested workflow from the Actions interface, inspect its comments and adjust its trigger, permissions, build steps, and secrets before committing. These are useful accelerators. They still need review because a template cannot know every repository's deployment target, branch policy, or secret names.

Organizations can provide their own templates through a repository named `.github` and a `workflow-templates` directory. Each template is a workflow file paired with a metadata file describing its presentation. The organization template appears as an option for repositories with compatible visibility. A public `.github` repository makes templates available to all repository types. An internal repository is available to internal and private repositories. A private template repository is available only to private repositories. Private or internal visibility therefore requires granting read access to intended users or teams.

The workflow file is the copyable configuration. Metadata supplies its display name, description, and category. Use `$default-branch` where the workflow should follow the destination's default branch. GitHub replaces the placeholder when it creates the file.

### Reusable workflows solve the shared-execution problem

A reusable workflow is a workflow called by another workflow. It remains at its source location and executes as part of the caller's run. A fix to the shared workflow can benefit callers after they use a reference that resolves to the new revision. The caller does not receive a detached copy of all its steps.

The called file must be in `.github/workflows` and declare `workflow_call` under `on`. The caller invokes it from a job using the `uses` key. This placement matters: a reusable workflow is a job-level unit, not an action used within a step. Inputs and secrets cross the boundary through the reusable workflow interface. Declaring typed inputs makes the contract visible and lets the called workflow reject missing required data.

For example, a central workflow can build and test a service while each repository supplies a runtime version. The central file owns the job sequence. The caller owns its trigger and supplies the input. If credentials are needed, pass only the required secret or use documented inheritance where supported. A copied template that references a secret still requires the destination repository to define it.

### Match the component to the change boundary

Choose a workflow template when you want to make it easier for a repository to install an initial workflow. Choose a reusable workflow when teams should execute shared jobs from one maintained definition. A composite action is a different reusable unit: it packages a sequence of steps and is invoked inside a job as a step. It does not own the caller's complete job, runner selection, or job-level dependency graph.

This boundary affects maintenance. Teams can customize template copies, but they may diverge. A reusable workflow keeps execution central, while callers depend on its interface and reference. A composite action fits repeatable steps, such as setting up a tool, while each caller keeps its job structure.

| Need | Suitable component | What the repository receives or invokes |
|---|---|---|
| Offer a recommended initial workflow in the Actions chooser | Organization or GitHub starter workflow template | A new workflow file copied into that repository |
| Keep a shared job sequence centrally maintained | Reusable workflow | A job that calls a workflow file through `uses` |
| Reuse a short sequence of steps inside different jobs | Composite action | A step that points to an action directory or repository |

## How it works in practice

The platform team wants every service to start with a test workflow, but wants deployment validation to stay centrally maintained. It creates an organization workflow template for basic CI, then publishes a reusable workflow in a controlled automation repository for deployment checks.

The organization template repository has this shape:

```text
.github/
└── workflow-templates/
    ├── service-ci.yml
    └── service-ci.properties.json
```

The workflow file can include a safe default trigger and test command. The metadata file gives the chooser a useful title and description. The exact build commands should be reviewed for the languages that the organization supports. The template should not contain a production credential or assume a secret exists. Its comments can tell repository maintainers which values to configure.

The organization uses a branch placeholder so the sample follows each destination's default branch:

```yaml
name: Service CI
on:
  push:
    branches: [$default-branch]
  pull_request:
jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v6
      - run: make test
```

When a maintainer selects the template, GitHub creates a workflow file in that repository. The maintainer checks that the project uses `make test`, reviews permissions and trigger behavior, and commits the file. Existing copies need deliberate updates unless the design changes to call shared automation.

For deployment validation, the team maintains a separate reusable workflow:

```yaml
name: Deployment checks
on:
  workflow_call:
    inputs:
      target:
        required: true
        type: string
jobs:
  validate:
    runs-on: ubuntu-latest
    steps:
      - run: ./scripts/validate-deployment "$TARGET"
        env:
          TARGET: ${{ inputs.target }}
```

A service calls it at job level:

```yaml
jobs:
  deployment-checks:
    uses: example-org/automation/.github/workflows/deployment-checks.yml@v1
    with:
      target: staging
```

The reference shown is a release tag example. For a security-sensitive dependency, review GitHub's secure use guidance and consider pinning an external workflow to a full commit SHA. When a caller uses a same-repository relative path, it uses the workflow at the same commit as the caller. A maintainer should also check the caller's effective permissions and the reusable workflow's needs before merging.

During rollout, inventory repositories by purpose and visibility. Keep the template catalog focused, use clear metadata, and test the copied workflow in a disposable repository. Separately test the reusable workflow with representative callers and missing optional inputs. A successful installation proves that a file was created, not that it fits every project.

### Worked diagnostic: distinguish a starter copy from shared execution

A new repository selects the platform team's starter workflow, changes the test command, and commits the file. A later fix to the original template does not update that repository's copy. If the team needs a centrally maintained deployment validation sequence, changing the starter template is the wrong maintenance boundary. Put the shared jobs in a reusable workflow and have callers invoke its documented interface. Keep the starter for helping a new repository create its initial workflow.

Before moving logic, identify what should remain local. The caller still owns its trigger and supplies declared inputs or required secrets. The called workflow owns its job sequence. Review the referenced revision and interface when changing the central file, because callers depend on that contract. A composite action is a better fit for a repeated sequence of steps inside a caller's job, not for central ownership of a full job sequence.

:::predict Evidence: repositories copied a starter workflow and then customized their test commands. The platform team now wants one deployment validation job to receive fixes centrally. Should the team update the original template, and what reusable boundary fits the requirement?
No. Updating the template will not rewrite copies already committed by repositories. Keep the template for initial setup and move the shared deployment job sequence into a reusable workflow called at job level. Document its inputs and secrets, and have each caller reference the intended revision.
:::

:::warning Common pitfalls
- **Expecting a template edit to update old copies.** A template creates a destination workflow. Use a reusable workflow when later central fixes must run for callers.
- **Putting a reusable workflow under a nested workflows directory.** Reusable workflow files belong directly in `.github/workflows`; subdirectories there are not supported.
- **Calling a workflow as a step.** Put the reusable workflow `uses` reference on a job, because it represents a job workflow rather than an action step.
- **Confusing a starter workflow with a reusable workflow.** Starter workflows seed a new file, while reusable workflows are invoked at run time.
- **Assuming the template repository's visibility grants access everywhere.** Check the documented visibility compatibility and read permissions for private or internal templates.
- **Leaving template-specific assumptions hidden.** Review branch names, runner labels, commands, secrets, and permissions after configuring the copied file.
:::

:::exam-lens Exam focus
- Decide whether a team needs a copied starting point or shared execution.
- Identify the `.github` repository and `workflow-templates` directory used for organization templates.
- Recognize the workflow plus metadata file pairing for an organization template.
- Explain when the `$default-branch` placeholder is useful.
- Distinguish template visibility from the access rules of a reusable workflow reference.
:::

## Summary

- Workflow templates help users add an initial workflow file through the Actions setup experience.
- Organization templates live in a `.github/workflow-templates` directory and include metadata.
- Template changes do not automatically alter copies already committed to other repositories.
- Reusable workflows centralize job-level execution and declare `workflow_call`.
- Composite actions package reusable steps, not complete caller jobs.
- Inspect commands, permissions, triggers, inputs, and secret assumptions before adoption.
