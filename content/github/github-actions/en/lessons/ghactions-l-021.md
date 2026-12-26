---
id: ghactions-l-021
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-actions-2
lang: en
title: Diagnose custom action failures from the runner outward
summary: Trace a failed custom action through metadata, runtime setup, inputs, execution, and logs.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/how-tos/troubleshoot-workflows
  title: Troubleshooting workflows (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Each workflow run generates activity logs
  - workflow execution involves any issues seen after the workflow was triggered
- url: https://docs.github.com/en/actions/how-tos/monitor-workflows/enable-debug-logging
  title: Enabling debug logging (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Step debug logging increases the verbosity
  - runner diagnostic logging provides additional log files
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
A release team adds a JavaScript action that tags a build and publishes a summary. It works in a test repository, but the production run fails. The on-call engineer must identify whether GitHub loaded the action, started its runtime, or received an error from its code, while keeping the publishing token out of logs.
:::

## What you need to know

### Find the failure boundary first

A custom action is one step inside a job, but its failure can originate before its code runs. Begin in the workflow run summary. Confirm the triggering event, selected workflow, job, runner, and exact failing step. No run suggests a trigger or policy problem. A queued job points toward runner availability or labels. A red action step does not prove that its entry point began.

Open the failing step and read its first error, not only the final failure line. Then compare preceding steps. Checkout can be missing for a local action. A public action reference can point to an unavailable repository or ref. Metadata can select a runtime that is unsupported by the runner. A JavaScript entry file can be absent from the packaged action. These cases look different in logs, so preserving the first error matters. The GitHub troubleshooting guidance distinguishes trigger issues from execution problems and recommends using run logs as the first evidence source.

Record the run URL, event, commit SHA, runner label, action ref, and failing step. Share a short, redacted excerpt instead of copying an environment dump that may contain credentials.

### Check metadata and the package

Every custom action needs a metadata file named `action.yml` or `action.yaml`. The metadata declares its inputs and how it runs. For a JavaScript action, `runs.using` selects the Node runtime and `runs.main` identifies the entry file. Check spelling and case for the path, then verify that the referenced file is actually committed in the action package. A source file in `src/` does not satisfy a metadata reference to `dist/index.js` unless the distribution file is generated and included.

The metadata file is also where an action declares inputs. The workflow's `with` keys must correspond to input IDs, including hyphens and underscores exactly. Required metadata is a user-facing contract, but do not assume `required: true` guarantees automatic runtime rejection when a caller omits it. The action code should validate values that it depends on and return an error that identifies the missing input without printing sensitive values. Composite actions access their declared inputs through the `inputs` context rather than receiving the same automatic input environment variables as JavaScript and Docker actions.

Dependencies create another packaging boundary. GitHub downloads and executes a JavaScript action as a packaged unit. If runtime code imports packages that are not present in the distribution, the action may fail with a module resolution error. A built action commonly includes a bundled entry file and package metadata. The `node_modules` directory is not a suitable substitute for a documented release package. Verify the exact ref used by the workflow contains the files referenced by its metadata.

### Read logs as a sequence

Treat logs as a timeline. Setup errors occur before the action's main code. Input errors occur when arguments are read or validated. Runtime errors occur while the entry file executes. A downstream step can fail after the action succeeded, for example when it expects an output with the wrong name. The step summary and job graph help identify which boundary failed; the expanded log gives details.

When normal logs lack detail, enable step debug logging by setting `ACTIONS_STEP_DEBUG` to `true` as a secret or variable in the repository containing the workflow. This increases verbosity in step logs. Runner diagnostic logging uses `ACTIONS_RUNNER_DEBUG` and adds runner process and worker process logs to the downloaded log archive. Those logs help with coordination and setup issues that action code logs cannot explain. Both settings can expose more operational detail, so restrict access to the run and turn off temporary diagnostic settings after collection.

Do not start by enabling every diagnostic mode for every repository. First capture the ordinary step logs and identify the gap. If the action starts and prints a specific validation error, runner diagnostics are unlikely to help. If a hosted or self-hosted runner never starts the job, step logging inside the action cannot help because the action has not run. Select diagnostics that match the suspected boundary.

## How it works in practice

A team maintains a local action in `.github/actions/publish-tag`. The caller checks out the repository before invoking the directory. The action declares `action.yml`, requires `tag-name`, and points to a bundled Node entry file. A production run fails with “Cannot find module” before the step prints its first application message. The engineer proceeds in a fixed order.

1. Open the run and confirm the failing step uses `./.github/actions/publish-tag` at the expected commit.
2. Confirm checkout succeeded in the same job. A local action is read from the checked-out workspace.
3. Open `action.yml`. Compare `runs.using` with the intended runtime and inspect the `runs.main` path.
4. Inspect the commit tree for the exact entry file. Confirm the build process produced it and the commit includes it.
5. Check the entry file imports. If it imports packages, confirm they are bundled or otherwise available in the shipped package.
6. Rerun after correcting the package. If setup is still unclear, enable runner diagnostics for a single controlled rerun.

A JavaScript action metadata file declares its runtime and entry point. For example:

```yaml
name: Publish tag
description: Create a release tag after validation
inputs:
  tag-name:
    description: Tag to publish
    required: true
runs:
  using: node24
  main: dist/index.js
```

If the first error instead says the tag name is empty, the entry point has probably started. Inspect the caller's `with` mapping and the action's input read. If a later step cannot find `steps.publish.outputs.tag`, compare the output identifier declared or set by the action with the caller's reference. Debug each handoff at the producer before changing the consumer.

For a failing remote action, inspect the `uses` reference and repository availability. Confirm the selected ref exists and contains the action metadata and runtime files. A temporary branch test can distinguish an upstream release packaging problem from a caller workflow problem. Do not silently switch to a floating branch as a workaround in a release workflow, because that changes which code is executed.

### Evidence to capture

| Symptom | Likely boundary | First evidence to inspect |
|---|---|---|
| Workflow has no run | Trigger or policy | Event conditions, default branch, skipped checks |
| Job does not start | Runner assignment | Queue state, labels, runner availability |
| Action cannot load | Reference or metadata | `uses` path, ref, action metadata filename |
| Entry file cannot load | Package or runtime | `runs.main`, committed files, module imports |
| Input is empty | Caller contract or validation | `with` keys, input ID, action validation |
| Later step lacks a value | Output handoff | Output ID, action result, step ID reference |

### Worked diagnostic: tell package loading from action-code failure

The first error locates the likely boundary. If the log says Cannot find module before the action prints its first application message, compare runs.main with the committed package and inspect whether dependencies are bundled. If the action prints a validation error that the tag name is empty, the entry point likely started; inspect the caller's with mapping and the exact input ID. If a later step cannot find an output, compare the producer's output identifier with the consumer's reference before changing the runtime.

Capture the exact run, commit, runner, action reference, and first failing line. Redact secrets rather than sharing a broad environment dump. Enable step or runner diagnostics only when ordinary logs leave a specific gap: action-level validation output calls for code or input inspection, while a job that never starts needs runner evidence. Diagnostic settings increase operational detail, so limit access and turn temporary settings off after collection.

:::predict Evidence: the publish-tag step fails with Cannot find module before its first application message, and metadata points runs.main to dist/index.js. What boundary should be checked first, and which observation would instead point toward input validation?
Check whether the exact committed action package contains dist/index.js and whether its imported dependencies are bundled or available. An empty tag-name validation message would indicate that the entry point likely started, so then compare the caller's with key and the action's input read.
:::

:::warning Common pitfalls
- **Reading only the last red line.** The root cause often appears earlier. Start at the first error and preserve nearby context.
- **Assuming the action code ran.** A load or runtime setup error can fail before the entry point. Look for an application log marker before debugging business logic.
- **Changing the workflow and action together.** Change one boundary at a time so the rerun tests a clear hypothesis.
- **Printing the entire environment.** It can reveal secrets. Log only the specific non-sensitive input name or state needed to diagnose the defect.
- **Enabling runner diagnostics for an input typo.** Use logs that match the suspected layer. Runner process logs are for runner behavior.
- **Treating a green local test as proof of the published package.** Verify the actual ref contains the runtime files and dependencies used in CI.
:::

:::exam-lens Exam focus
- Distinguish trigger, runner assignment, action loading, runtime, input, and downstream output failures.
- Locate the metadata fields that select a JavaScript runtime and entry file.
- Choose step debug logging or runner diagnostics based on the failure boundary.
- Use run logs as evidence while protecting secrets and narrowing the change under investigation.
:::

## Summary

- The first error and the workflow boundary identify where to investigate.
- Custom action metadata and the committed package must agree on filenames and runtime.
- Validate required inputs in action code and compare caller keys with metadata IDs.
- Enable step or runner debug logs only when ordinary logs leave a specific gap.
- Redact logs and avoid broad environment dumps during incident handling.
