---
id: ghactions-l-018
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-consume-6
lang: en
title: Tell starter workflows, reusable workflows, and composite actions apart
summary: Classify each shared automation component by where it is stored, how a caller invokes it, and whether it
  is copied or executed centrally.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/concepts/workflows-and-actions/reusing-workflow-configurations
  title: Reusing workflow configurations (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Each reusable workflow is a single file
  - action.yml file
- url: https://docs.github.com/en/actions/how-tos/reuse-automations/reuse-workflows
  title: Reuse workflows (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - workflow_call
  - directly within a job
- url: https://docs.github.com/en/actions/tutorials/create-actions/create-a-composite-action
  title: Creating a composite action (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - single job step
  - "build a composite action"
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
A media company has three kinds of shared automation in its repositories. New projects select a prebuilt test workflow from the Actions page. Release workflows call one centrally maintained deployment pipeline. Individual jobs also reuse a small setup sequence that installs a command-line tool and writes an output. During an audit, an engineer labels all three mechanisms “workflow templates,” which hides who owns updates and where each runs.
:::

## What you need to know

### Starter workflows are copied into a repository

GitHub starter workflows and organization workflow templates help repository maintainers start with a working workflow file. A user selects one from the Actions setup experience and configures it for the repository. The destination commits its own workflow. After that, the repository can change its copy without changing the source template. Conversely, updates to the source do not automatically revise copies already in use.

This helps onboarding and consistent setup. A template is a design-time aid, not a service invoked during each run. Comments and placeholders can guide configuration, but maintainers must review generated behavior, tool assumptions, and secret names.

Organization workflow templates use a `.github` repository with a `workflow-templates` directory. A template workflow has a companion metadata file that controls how it is shown. GitHub also offers public starter workflows for common ecosystems. Both routes help create a workflow, but the organization route gives an organization a way to tailor choices for its repositories.

### Reusable workflows are invoked at job level

A reusable workflow is a complete workflow file with jobs. It is stored directly in `.github/workflows` and declares `workflow_call` under `on`. A caller adds a job whose `uses` value identifies the workflow. Inputs and secrets form a defined boundary between the caller and called workflow. The called workflow then executes in the caller's run.

It can define runners, steps, job dependencies, and outputs. The caller does not paste those steps into its file. Use it when a platform team owns a release sequence or compliance check shared across repositories.

Invocation placement is a useful diagnostic. A job with `uses: owner/repo/.github/workflows/file.yml@ref` calls a workflow, not a step. References may use a branch, tag, or commit SHA. A SHA is stable, while a same-repository relative call uses the caller's commit. Review input types and required secrets as an API contract. Missing values can cause validation failure or an empty secret, depending on the declaration.

### Composite actions are invoked at step level

A composite action packages multiple steps into one action. Its metadata file uses `runs.using: composite` and lists the steps. A workflow invokes it within a job's `steps` array through the action `uses` syntax. It can accept inputs and define outputs. The outer job still chooses its runner and determines where this step sits relative to checkout, build, and test steps.

Composite actions fit repeated step sequences, such as reading an input, installing a tool, and exposing a version output. They cannot replace a caller's job graph. An action can live in its own repository or a caller directory, commonly under `.github/actions`.

These distinctions are about the reusable unit, not merely its file extension. All three mechanisms may involve YAML. The strongest clue is the caller interaction: selection and copy for a starter, job-level `uses` for a reusable workflow, and step-level `uses` for a composite action.

| Property | Starter workflow or organization template | Reusable workflow | Composite action |
|---|---|---|---|
| Primary purpose | Seed a repository with workflow configuration | Reuse a centrally maintained workflow | Reuse a set of steps |
| When used | During setup or authoring | During a workflow run | During a workflow run |
| Caller location | Select from the Actions workflow chooser | A job with `uses` | A step with `uses` |
| Main content | Workflow file copied into caller repository | Workflow file with `workflow_call` | Action metadata with `runs.using: composite` |
| Owns complete jobs | The copied file can define jobs | Yes, the called workflow defines jobs | No, caller defines the job |

These three reuse mechanisms operate at different points in an engineering process. A starter workflow is a repository template that helps a team create an initial workflow file; after copying, the repository owns its copy. A reusable workflow remains a callable workflow file and can centralize job-level logic for callers. A composite action packages a sequence of steps behind action metadata and is used from a step. This distinction affects ownership and updates. A change to a starter template does not automatically rewrite repositories that already copied it. A change to a centrally hosted reusable workflow or action can affect callers that track a mutable reference, so release and review practices matter. When deciding between them, ask whether the team needs scaffolding, a complete job pipeline, or a reusable step sequence. Then check access rules, required inputs, secrets, permissions, and version references. Clear naming and documentation should tell a caller which boundary it is adopting.

## How it works in practice

The audit engineer opens three files and traces how a repository reaches each component. The first file was created by selecting a setup template. Its current path is `.github/workflows/ci.yml`, and it is an ordinary workflow now owned by that repository. No run-time reference points back to the original starter.

The second file contains a reusable workflow declaration:

```yaml
name: Shared release
on:
  workflow_call:
    inputs:
      environment:
        required: true
        type: string
jobs:
  deploy:
    runs-on: ubuntu-latest
    steps:
      - run: ./deploy.sh "$ENVIRONMENT"
        env:
          ENVIRONMENT: ${{ inputs.environment }}
```

The caller has a job-level reference:

```yaml
jobs:
  release:
    uses: media-platform/automation/.github/workflows/release.yml@v2
    with:
      environment: production
```

This evidence indicates a reusable workflow. The called file owns a job and its steps. The caller supplies the input. The reviewer now checks who can change the referenced repository, what `v2` resolves to, and whether the caller and callee use the intended permissions. If a stricter immutable reference is required, the team can use a reviewed full commit SHA.

The third component has action metadata and appears among a job's steps:

```yaml
jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v6
      - uses: ./.github/actions/setup-cli
        with:
          version: '4.2'
      - run: cli-tool test
```

Inside the action directory, `action.yml` declares `runs.using: composite` and describes its steps. This is a composite action because the caller places it in `steps`. The `test` job still owns `runs-on`, and the caller controls ordering around checkout and the test command. The reviewer confirms that action inputs are mapped safely and that any script path is resolved from the action's own directory when required.

Use a trace table during incident review:

| Evidence found | Classification | Operational consequence |
|---|---|---|
| Maintainer chose a workflow in the setup UI and committed the resulting file | Starter or organization template | Later template edits do not update this repository's copy |
| Job contains a reference to a file in `.github/workflows` | Reusable workflow | Shared workflow runs as part of the caller run |
| Step contains a reference to a folder with composite action metadata | Composite action | Reused steps run inside the caller's job |

This classification assigns ownership after a failure. Compare a copied CI file with its current template. For a reusable workflow, inspect its revision and caller inputs. For a composite action, inspect metadata, scripts, and runner context. Similar errors can have different owners.

Before standardizing, decide how centrally managed the component must be. Templates leave teams free to customize. Reusable workflows share jobs but need a stable interface and reference policy. Composite actions share steps while callers compose their own jobs. Document the source owner and change process.

### Worked diagnostic: classify by what the caller invokes

The quickest classification is to inspect the caller, not the shared file's extension. A workflow selected in the Actions setup experience is a starter or organization template copied into a repository. A job whose uses value points to a workflow under .github/workflows and declares workflow_call invokes a reusable workflow. A step whose uses value points to an action directory or repository invokes an action, including a composite action. These can all contain YAML, so file format alone is not enough.

This distinction also locates the maintenance boundary. A copied template is edited in each destination. A reusable workflow centralizes a job sequence while callers provide inputs and secrets through its interface. A composite action packages steps but leaves the caller's runner and job graph in place. If an audit labels a setup sequence as a reusable workflow simply because it is shared, check whether it is called under a job or inside a job's steps.

:::predict Evidence: an audit finds one workflow copied from the Actions chooser, a caller job with uses pointing to media-platform/automation/.github/workflows/release.yml@v2 where that file declares workflow_call, and a setup bundle invoked by uses inside steps. Which of these is the reusable workflow?
The job-level call to media-platform/automation/.github/workflows/release.yml@v2 is the reusable workflow. The Actions chooser item is a copied starter, and the steps-level call is an action such as a composite action. Classify each component by where and how the caller invokes it, not by whether its implementation uses YAML.
:::

```oca-lab
{
  "id": "gha-018-reuse-boundary",
  "type": "branch",
  "title": "Classify workflow reuse by caller boundary",
  "prompt": "Synthetic audit evidence: one workflow came from the Actions chooser and was committed as a copy. Another caller job uses media-platform/automation/.github/workflows/release.yml@v2, whose file declares workflow_call. A setup bundle is invoked through uses inside a job steps list. Choose which mechanism is centrally executed, then classify the step bundle.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Which item is the reusable workflow?",
      "choices": [
        {
          "label": "The workflow copied from the Actions chooser.",
          "verdict": "avoid",
          "outcome": "The destination owns a copied workflow file after selection.",
          "explain": "A starter template seeds a repository; it is not invoked as shared execution."
        },
        {
          "label": "The caller job using media-platform/automation/.github/workflows/release.yml@v2, where the target declares workflow_call.",
          "verdict": "best",
          "outcome": "The job-level call invokes the workflow file as part of the caller run.",
          "explain": "Job-level uses and workflow_call identify the reusable-workflow boundary.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "How should the setup bundle invoked inside steps be classified?",
      "choices": [
        {
          "label": "As a step-level action, such as a composite action, because the caller invokes it inside the job.",
          "verdict": "best",
          "outcome": "The action packages steps while the caller retains its job and runner.",
          "explain": "The invocation location, not the YAML format, identifies the reusable unit."
        },
        {
          "label": "As another reusable workflow because it is shared by repositories.",
          "verdict": "avoid",
          "outcome": "Sharing alone does not make it a workflow; the caller uses it inside steps, not as a job.",
          "explain": "Use job-level versus step-level placement to distinguish the mechanisms."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Calling every reusable file a template.** Check whether the file is copied during setup or called during a run.
- **Mistaking an action step for a workflow job.** A composite action belongs in `steps`; a reusable workflow belongs on a job.
- **Expecting starter template updates to propagate.** Existing repositories own committed copies and must update them deliberately.
- **Expecting a composite action to create the full job graph.** The surrounding workflow still chooses the runner and job dependencies.
- **Ignoring interface values.** Validate required inputs, data types, secret passing, and outputs at the workflow boundary.
- **Assuming YAML determines the component type.** Determine the mechanism from its metadata and invocation location.
:::

:::exam-lens Exam focus
- Infer component type from a workflow file and its caller.
- Identify `workflow_call` as the reusable workflow declaration.
- Distinguish job-level workflow calls from step-level action calls.
- Explain that templates create independent workflow copies.
- Select a composite action for shared steps and a reusable workflow for shared jobs.
:::

## Summary

- Starter workflows help create a repository-owned workflow file during setup.
- A reusable workflow declares `workflow_call` and is referenced by a job.
- A composite action declares composite metadata and is referenced from a step.
- Templates, workflows, and actions package different levels of automation.
- Check the invocation point, interface, source owner, and reference before troubleshooting.
