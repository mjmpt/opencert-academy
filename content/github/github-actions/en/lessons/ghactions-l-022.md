---
id: ghactions-l-022
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-actions-3
lang: en
title: Build an action contract with metadata and a clear file layout
summary: Define action metadata, inputs, outputs, and runtime files so callers can use a stable contract.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/metadata-syntax
  title: Metadata syntax reference (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - action metadata files use YAML syntax
  - the metadata filename must be either action.yml or action.yaml
  - Specifies whether this is a JavaScript action, a composite action, or a Docker container action
- url: https://docs.github.com/en/actions/tutorials/create-actions/create-a-javascript-action
  title: Creating a JavaScript action (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Create a new file named action.yml
  - "basic components needed to create and use a packaged JavaScript action"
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
A platform team has copied a build label step into six repositories. Each copy accepts a different input name, and one repository points at a JavaScript file that is absent from the release. The team wants a reusable action with a clear directory layout and an interface that callers can understand and maintain.
:::

## What you need to know

### Metadata is the action's entry contract

A custom action needs a metadata file named `action.yml` or `action.yaml`. GitHub prefers `action.yml`. The file gives the action a name and description, declares optional inputs and outputs, and identifies how the action runs. It is not a workflow file. A workflow calls the action through a step, while metadata describes the action implementation that step invokes.

The `runs` section determines the implementation type and execution details. A JavaScript action specifies a runtime such as `node24` and a `main` file. A composite action uses `using: composite` and lists steps. A Docker action describes its image or Dockerfile and entry point. The metadata and implementation files must agree. Changing the runtime type is not a cosmetic edit. It changes what files and runtime setup the action needs.

Metadata is part of the caller contract. Input IDs must be unique within the input map and use supported identifier characters. Use stable, descriptive lowercase IDs such as `working-directory` or `report-path`. Give every input a useful description. Use `required` to communicate the expected caller contract and `default` when a safe default exists. Do not invent a default merely to hide missing configuration. The action implementation should still validate any value required for correct behavior.

For JavaScript actions, declared inputs are available through the documented input mechanism. Composite actions do not automatically receive the same `INPUT_<NAME>` environment variables. Their steps can read inputs through the `inputs` context. This distinction matters when adapting an action from one implementation type to another. A caller can pass a syntactically valid `with` key while the implementation reads a different mechanism or identifier, leaving a value empty.

### Outputs describe values a later step can consume

An action may expose outputs to subsequent steps. JavaScript and Docker actions can declare output identifiers and descriptions in metadata. Composite actions map an output value to a step output using an expression. The caller then references the action step ID and output ID, for example `steps.label.outputs.short-name`. Names must line up across the metadata, implementation, and workflow.

Keep outputs small and purposeful. Output a generated tag, report path, or decision value when later workflow steps need it. Do not use outputs as a way to transfer large build files. Artifacts are designed for files; outputs are for values. An output declaration documents the contract, while the implementation still has to set the corresponding value at runtime.

### Directory layout depends on how the action is consumed

A repository published as a JavaScript action commonly has `action.yml`, source code, a distribution bundle, package files, tests, and a README. Metadata points to the built file, often under `dist/`. The source directory is useful for maintainers, but GitHub must receive the packaged runtime file at the referenced path. Bundling dependencies into the distribution file avoids assuming that an end user will install packages during the workflow.

A local action can live in a repository directory such as `.github/actions/create-label`. The caller references that path with `uses: ./.github/actions/create-label` after checking out the repository. The folder should contain its metadata and the files required by its implementation. If checkout is absent or the path is wrong, GitHub cannot load the local action. A remote action is called using its repository and ref. Its release needs the same metadata and runtime files at that selected ref.

Use a README to explain the purpose, inputs, outputs, environment variables, secrets, and an example invocation. It does not replace machine-readable metadata. Keep the example aligned with the actual contract.

### Reuse should preserve predictable behavior

Avoid hidden assumptions about the caller's working directory, tools, operating system, or repository layout. Document assumptions or detect them. Define whether input paths are relative to the workspace or action folder, and validate restricted values.

Name outputs after the result, not its internal variable. The interface should survive a refactor from JavaScript to a composite implementation if callers do not depend on implementation details. Conversely, do not claim compatibility when the new implementation changes default behavior, input interpretation, or output meaning. Version changes should be reviewed against existing callers.

## How it works in practice

The platform team creates `.github/actions/build-label` as a local composite action because the work consists of two shell steps that are already available on the runner. The caller checks out source, invokes the action, and reads one output in a later step. The action directory includes `action.yml`, a README, and any script files referenced by its steps. Each run command specifies a shell, and script paths resolve from the action's directory or an explicit action path.

A simplified metadata contract is:

```yaml
name: Build label
description: Create a short label from a release name
inputs:
  release-name:
    description: Release name to normalize
    required: true
outputs:
  short-label:
    description: Normalized label for later steps
    value: ${{ steps.normalize.outputs.label }}
runs:
  using: composite
  steps:
    - id: normalize
      shell: bash
      env:
        RELEASE_NAME: ${{ inputs.release-name }}
      run: echo "label=${RELEASE_NAME}" >> "$GITHUB_OUTPUT"
```

This example demonstrates the mapping. A production action would also validate the input and encode output values safely for the format written to `GITHUB_OUTPUT`. Passing values through an environment variable avoids placing an expression directly into shell source. The workflow invokes the action with `uses: ./.github/actions/build-label`, assigns an ID such as `label`, and passes `release-name` under `with`. A subsequent step reads `steps.label.outputs.short-label`.

Before replacing the copies, the team standardizes identifiers and updates metadata, implementation, README, and sample calls together. A test workflow checks a valid value, a malformed value, and the output received by a later step.

If the team later converts the composite action to JavaScript, the public `with` input and output names can remain stable. Metadata changes the `runs` section to a supported Node runtime and points `main` to a bundled entry file. The JavaScript code reads the declared input and writes its output through the Actions toolkit or documented workflow commands. The distribution bundle and required packages must be included in the repository ref. The README should state any new runtime or platform assumptions.

| Contract part | Metadata or location | Caller interaction |
|---|---|---|
| Display name and description | `name`, `description` | Identifies the action in job logs |
| Input | `inputs.<id>` | Passed with the step's `with` map |
| Output | `outputs.<id>` and implementation | Read with the action step ID |
| Implementation type | `runs.using` | Determines action execution model |
| JavaScript entry file | `runs.main` | Must exist in the selected action ref |
| Composite steps | `runs.steps` | Executed as one step in a job |
| Human guidance | `README.md` | Explains use, behavior, and assumptions |

:::predict Evidence: six repositories call the same build-label action, but one copy uses a different input ID and another points `runs.main` to a file absent at the selected release ref. What must be corrected before callers migrate?
Answer: standardize the public input and output IDs, ensure the metadata entry file and packaged runtime files exist at the selected ref, and update the README and callers to the same contract.
:::

:::warning Common pitfalls
- **Treating `action.yml` like a workflow.** A workflow defines jobs and triggers. Action metadata defines inputs, outputs, and the action implementation.
- **Pointing metadata at source that is not shipped.** Confirm the exact entry file exists at the selected ref, including generated bundles.
- **Assuming composite inputs become environment variables automatically.** Read them through the `inputs` context or map them explicitly into `env` for a step.
- **Declaring an output without setting it.** Verify the implementation writes the output and the caller uses the matching ID.
- **Making every input required without validation.** Metadata communicates intent, while code should produce a useful error when required data is absent.
- **Documenting a different interface in the README.** Keep examples synchronized with IDs and defaults in metadata.
:::

:::exam-lens Exam focus
- Identify the required metadata filename and the purpose of `name`, `description`, `inputs`, `outputs`, and `runs`.
- Match JavaScript metadata to its runtime and `main` entry file.
- Distinguish the metadata structure for composite actions from a JavaScript action.
- Trace an input or output identifier from a workflow call through the implementation.
- Choose an appropriate directory and package layout for a local or released action.
:::

## Summary

- `action.yml` is the metadata contract for a custom action, not a workflow definition.
- The `runs` declaration identifies implementation type and required runtime files.
- Input IDs, output IDs, implementation code, and caller references must agree.
- Composite actions use their `inputs` context and map composite outputs from step outputs.
- Package the files named by metadata at the exact action ref callers use.
- Keep README examples aligned with the machine-readable contract.
