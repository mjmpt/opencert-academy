---
id: ghactions-l-020
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-actions-1
lang: en
title: Select a custom action type for the work
summary: Compare JavaScript, Docker container, and composite actions by runtime and packaging needs.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/concepts/workflows-and-actions/custom-actions
  title: About custom actions (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Docker container, JavaScript, and composite actions
  - metadata file to define the inputs, outputs, and runs configuration
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/metadata-syntax
  title: Metadata syntax reference (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - metadata file that uses YAML syntax
  - runs configuration for your action
- url: https://docs.github.com/en/actions/tutorials/create-actions/create-a-composite-action
  title: Creating a composite action (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - "series of workflow job steps into a single action"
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
A software team has three repositories that repeat the same release-note checks. One check needs only shell commands already present on the runner. A second requires a specific system library, while a third calls GitHub APIs and must run on Linux, macOS, and Windows. The platform engineer must choose action types that package each requirement appropriately without treating every repeated step as the same implementation problem.
:::

## What you need to know

### An action is a reusable task

An action is an individual task that a workflow can combine with other steps to complete a job. A custom action can interact with a repository, use GitHub APIs, or call another available API. It can define inputs, outputs, and environment variables. The action metadata file declares how GitHub should invoke it, and its filename is `action.yml` or `action.yaml`; GitHub documents `action.yml` as the preferred spelling.

There are three custom action types to recognize: JavaScript, Docker container, and composite. Select by the runtime boundary the work needs. A composite action bundles multiple workflow steps into one action call. JavaScript runs code directly on the runner. A Docker action packages code with a container environment and is limited to Linux runners. These distinctions affect portability, dependencies, and execution overhead.

### Composite actions package steps

A composite action is useful when a team wants to package several existing workflow steps, such as setting up a local tool, running a check, and writing a summary. It reduces repeated YAML while keeping the work as a sequence of steps executed by the runner. It does not provide a separate operating system image. The runner must still have the tools required by those steps, or the action must install them.

Composite metadata uses `runs.using: composite`, with individual steps underneath `runs.steps`. Inputs can be read through the `inputs` context in the composite. Do not assume that a composite action automatically receives the same `INPUT_<NAME>` environment variable convention as JavaScript or Docker actions. The metadata reference calls out this distinction.

### JavaScript actions run on the runner

JavaScript actions separate action code from the workflow environment and execute directly on the runner. GitHub documents them as faster than Docker container actions because they avoid container build and retrieval latency. For compatibility across GitHub-hosted Ubuntu, Windows, and macOS runners, the packaged JavaScript should be pure JavaScript and should not rely on extra binaries being present.

The `runs` metadata names a Node runtime and the packaged entry point, for example `using: node24` and `main: dist/index.js` in the current tutorial. Match the runtime and packaging to the action's supported environment. If the task depends on a native program that may not be installed across all target images, a JavaScript action cannot make that dependency appear merely by choosing the JavaScript type.

### Docker actions package an environment

A Docker container action is appropriate when the task needs a controlled operating system, dependencies, tools, or code bundled into an image. This can make the execution environment more consistent for consumers. The tradeoff is the latency of building and retrieving the container, which makes Docker actions slower than JavaScript actions in the documentation's comparison.

Docker container actions execute only on Linux runners. A self-hosted runner must use Linux and have Docker installed. This is a hard platform constraint, not just a performance preference. A workflow with a matrix that includes Windows or macOS cannot run a Docker action in every variant; the team must change the matrix, select another type, or split platform-specific work.

| Action type | Packaging and execution | Platform constraint | Good fit |
|---|---|---|---|
| Composite | Multiple workflow steps run on the runner | Uses runner platform and installed tools | Reuse existing commands and setup steps |
| JavaScript | Packaged JavaScript runs directly on runner | Pure JavaScript supports hosted Ubuntu, Windows, macOS | API logic with few external binary assumptions |
| Docker container | Code and dependencies run in a container | Linux runners; self-hosted runners need Docker | A controlled OS and dependency environment |

### Metadata describes the interface

All three types require action metadata in YAML. The file names the action and describes it. Optional inputs describe values the action expects at runtime. Outputs describe values a workflow can consume. The `runs` section identifies the execution model and entry point or steps. Reading this metadata is often enough to identify the action type before examining implementation files.

An input marked `required: true` is metadata for users and tooling, but GitHub does not automatically return an error simply because the input was omitted. The action implementation may need to validate the input. This matters when building safe reusable actions: define useful metadata, but also fail clearly when a required value is missing or malformed.

## How it works in practice

The release-note check consists of three commands that already work on the team's hosted runners. The engineer creates a composite action directory with an `action.yml` file and places its commands under `runs.steps`. The consuming workflow then calls the local action through `uses: ./.github/actions/release-check`. Its interface can accept a directory input through the `inputs` context, while individual steps continue to run on the selected runner.

The API annotator is implemented as a JavaScript action. Its metadata declares the Node runtime and a bundled `dist/index.js` entry point. The build process must include dependencies in the packaged output if the action needs them. To support all three hosted operating systems, the code avoids assuming that an unbundled external command is installed. A test matrix can then exercise the action on Ubuntu, Windows, and macOS.

The system-library checker requires a Linux distribution package that is not available consistently on runner images. The team packages the library and checker in a Docker action. The metadata points at its Dockerfile, and the Dockerfile installs the dependency and sets the entry point. The workflow runs this action only in the Linux job. The team accepts additional container startup time in exchange for an explicit environment.

An abbreviated composite action illustrates the metadata shape:

```yaml
name: Release note check
description: Validate release notes with runner tools
runs:
  using: composite
  steps:
    - name: Check release notes
      shell: bash
      run: ./scripts/check-release-notes.sh
```

Before sharing the action, the engineer reviews the boundary between caller and implementation. Inputs should be documented, outputs should have stable names, and the action should not assume access to secrets it does not need. For a composite action, specify a shell for each `run` step. For JavaScript or Docker, verify the `runs` fields point to the packaged file or container definition that is present in the repository.

The workflow reference uses a local path when the action lives in the same repository, or an owner/repository reference when it is published separately. Consumers should know whether they are invoking a workflow step bundle or code running in a runtime environment. When investigating a failing run, inspect the action type and metadata first, then inspect the relevant entry point, Dockerfile, or composite steps.

### Worked diagnostic: match the package to the runtime boundary

The three release-note checks in the scenario have different boundaries. Reusing existing shell commands on the selected runner fits a composite action; the caller still supplies the runner and the composite runs its steps there. A system-library check that needs a bundled Linux environment fits a Docker action, but it cannot cover Windows or macOS matrix variants. An API annotator intended for all three hosted operating systems fits a JavaScript action when its packaged code does not rely on extra binaries being present.

Do not choose JavaScript merely because it is described as faster. If an action depends on a native program that is not consistently installed on all target images, selecting JavaScript does not install that program. Likewise, do not choose Docker for a cross-platform matrix when the lesson's stated platform constraint limits Docker actions to Linux runners. Validate the metadata and the actual package entry point for the selected type.

:::predict Evidence: the team repeats three shell steps that already work on its runners, needs a system library available only in a bundled Linux image, and has an API annotator that must run on Ubuntu, Windows, and macOS without extra binary assumptions. Which action type fits each requirement?
Use a composite action for the repeated runner steps, a Docker container action for the system library on Linux, and a JavaScript action for the cross-platform API annotator. The caller still selects a runner for the composite action, Docker does not cover the Windows and macOS variants, and JavaScript is suitable here because the annotator avoids extra binary dependencies.
:::

```oca-lab
{
  "id": "gha-020-action-type-selection",
  "type": "branch",
  "title": "Choose an action type for each runtime need",
  "prompt": "Synthetic team evidence: repeated shell commands already work on each selected runner; another check needs a system library bundled in a Linux environment; an API annotator must run on Ubuntu, Windows, and macOS without extra binary assumptions. Choose a type for the repeated steps, then the cross-platform API logic.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Which type fits the repeated shell sequence that should run on the caller-selected runner?",
      "choices": [
        {
          "label": "A Docker action, because every reusable action needs its own environment.",
          "verdict": "avoid",
          "outcome": "Docker adds a container boundary and is limited to Linux runners in this lesson.",
          "explain": "Do not add an OS image when existing runner tools already meet the need."
        },
        {
          "label": "A composite action that packages the existing workflow steps.",
          "verdict": "best",
          "outcome": "The composite groups steps while the outer job continues to select its runner.",
          "explain": "Use a composite when the reusable unit is a sequence of runner steps.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "Which type fits the API annotator across Ubuntu, Windows, and macOS with no extra binary assumptions?",
      "choices": [
        {
          "label": "A JavaScript action with packaged pure JavaScript.",
          "verdict": "best",
          "outcome": "The supplied constraints match the documented cross-platform JavaScript fit.",
          "explain": "Confirm that the runtime package contains what the action imports."
        },
        {
          "label": "A Docker container action in every matrix variant.",
          "verdict": "avoid",
          "outcome": "Docker actions run only on Linux runners and cannot satisfy the Windows and macOS variants.",
          "explain": "Respect the platform boundary when choosing the action type."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Choosing Docker for a cross-platform job.** Docker container actions require Linux runners, so isolate them to Linux or use another design.
- **Assuming a composite action supplies an image.** It packages steps, and those steps still depend on runner tools.
- **Relying on external binaries in portable JavaScript.** Use pure JavaScript or explicitly constrain and provision the runtime environment.
- **Treating `required: true` as runtime validation.** Check inputs in action code and return a clear error for invalid values.
- **Pointing metadata at an unbundled entry point.** Confirm the declared main file exists in the packaged action.
:::

:::exam-lens Exam focus
- Identify JavaScript, Docker container, and composite actions from their `runs` metadata.
- Choose composite actions to bundle workflow steps that run on the host runner.
- Choose JavaScript for packaged code that should execute directly across supported hosted platforms.
- Apply the Linux-only constraint when selecting Docker container actions.
- Explain how the metadata YAML defines inputs, outputs, and execution configuration.
:::

## Summary

- Custom actions make a task reusable and declare their interface through an action metadata YAML file.
- Composite actions combine steps but do not package a separate operating system environment.
- JavaScript actions run directly on the runner and should avoid unsupported binary assumptions for portability.
- Docker actions package dependencies but require Linux runners and add container startup overhead.
- Select the action type based on dependencies, target platforms, and the runtime boundary required.
