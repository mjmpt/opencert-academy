---
id: ghactions-l-015
exam: github-actions
objective_ids:
- gha-consume-3
lang: en
title: Read matrix job expansions and compare variants
summary: Map each matrix job to its variable values, recognize exclusions and additions, and use reruns to isolate
  a failed variant.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/how-tos/write-workflows/choose-what-workflows-do/run-job-variations
  title: Running variations of jobs in a workflow
  checked: '2026-12-13'
  expect:
  - A matrix strategy lets you use variables in a single job definition
  - A job will run for each possible combination
- url: https://docs.github.com/en/actions/how-tos/manage-workflow-runs/re-run-workflows-and-jobs
  title: Re-running workflows and jobs
  checked: '2026-12-13'
  expect:
  - "Re-runs use the privileges of the actor who initially triggered the workflow"
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
---

:::brief Scenario
A software team supports its command line tool on Ubuntu and Windows, across three runtime versions. A workflow shows six jobs, and one Windows job failed while the other five passed. The release manager needs to identify the exact runtime and operating system combination, then rerun only the affected job after a runner-specific fix.
:::

## What you need to know

### A matrix expands one job definition

The workflow file contains a single job with a `strategy.matrix` map. GitHub Actions creates one job run for every combination of values across the matrix variables. If `os` has two values and `runtime` has three, the initial matrix contains six combinations. The run page displays these as separate jobs, often with labels derived from their matrix values.

Read the job definition before drawing conclusions from the run list. `runs-on: ${{ matrix.os }}` selects a runner for each expansion. A step may use `${{ matrix.runtime }}` to select a tool version. Job names can also include matrix expressions, which makes the value visible in the run summary. Without a custom name, inspect the job details and logs to determine the variant.

The order of the values in the matrix helps explain the initial expansion ordering, but do not use visual order as the identity of a variant. Match the displayed values to the matrix configuration. A rerun continues to use the configuration and event data for that workflow run. If a newer commit changed the matrix, the old run still represents its own version of the workflow.

### Count and identify combinations

For two independent variables, multiply their value counts. A matrix with operating systems `[ubuntu-latest, windows-latest]` and runtimes `[20, 22, 24]` has six base combinations. With three independent axes of two values each, there are eight combinations before exclusions or additions.

This calculation gives a useful check against the workflow graph. A lower number can be explained by `exclude`; a higher number can be explained by `include` entries that add new configurations. If a matrix is generated from a previous job's output, inspect that producer job and its output. The literal workflow may not contain the final list of values.

### Understand include and exclude

An `exclude` entry removes matching combinations from the original matrix. It can name some or all axis values. An exclusion that lists `os: windows-latest` and `runtime: 20` removes that pair for every other axis value unless another condition narrows the match. Compare the excluded fields with the original axes before assuming an entire operating system was removed.

`include` can add fields to existing combinations when those fields do not overwrite the original axis values. It can also add a new combination when it cannot be merged with any original combination without replacing an original value. The final set is therefore not always a simple Cartesian product. Review each include entry against the original combinations and prior includes.

Use the Actions run page to map names and status to matrix values. Open a job, then inspect its steps and logs. A job can fail because of the operating system, a runtime version, a test defect shared across variants, or an external dependency. Similar failure text across several variants points toward shared code or configuration. One isolated failure suggests a variant-specific cause, but logs still decide.

### Rerun at the right scope

GitHub provides rerun controls for a workflow run and for failed jobs. A failed-job rerun is useful when only one matrix expansion needs another attempt. The rerun uses the original run context, including its commit, event, and workflow configuration. It does not silently test the latest branch contents. To validate a fix committed afterward, create a new workflow run from that commit.

Rerunning a job can repeat its side effects. Before choosing it, consider whether the job deploys, publishes a package, changes an external system, or consumes a one-time resource. A failed test job is usually safe to repeat. A deployment job may need an operator to check whether the prior attempt partly succeeded before trying again.

| Run evidence | Likely interpretation | Next action |
|---|---|---|
| One OS and runtime pair fails | Variant-specific behavior or runner difference | Open that job's failed step and compare environment details |
| All pairs fail at the same step | Shared workflow, dependency, or code problem | Inspect the common step and recent shared changes |
| Fewer jobs than the product of axes | Exclusions or dynamically generated values | Read `exclude` and the matrix-producing job |
| More jobs than expected | Additional `include` combinations | Map include entries against original axes |
| Fix exists only in a later commit | Existing run still tests older contents | Start a new run for the fix commit |

## How it works in practice

Suppose a repository tests Node.js 20, 22, and 24 on Ubuntu and Windows. The workflow defines:

```yaml
jobs:
  test:
    name: Test ${{ matrix.node }} on ${{ matrix.os }}
    runs-on: ${{ matrix.os }}
    strategy:
      fail-fast: false
      matrix:
        os: [ubuntu-latest, windows-latest]
        node: [20, 22, 24]
        exclude:
          - os: windows-latest
            node: 20
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-node@v4
        with:
          node-version: ${{ matrix.node }}
      - run: npm test
```

The six base combinations lose `windows-latest` with Node.js 20, leaving five jobs. The custom name provides both axis values in the run list. If the Windows Node.js 24 job fails, select that named job and inspect the first failing step. Check whether setup succeeded and whether test output identifies a platform-specific path or command assumption.

After correcting a test command in a commit, rerun the workflow from that commit to validate the correction. A failed-job rerun on the earlier run only repeats the old commit. If the failure was a transient runner or dependency issue and no code changed, rerunning just the failed job may be appropriate. If the same deterministic assertion fails again, preserve the logs and fix the underlying test or implementation.

Before rerunning a job with side effects, inspect its steps. A build job that uploads an artifact behaves differently from a deployment job that updates production. Confirm whether an earlier attempt reached the side-effecting step. The matrix job name helps identify the target, but the job's permissions and steps determine the operational impact.

Use the run summary to compare siblings. If Ubuntu and Windows both fail at `npm test` for Node.js 24 with the same assertion, investigate shared code. If only Windows fails before tests begin, inspect runner setup, path handling, shell behavior, or a platform-specific dependency. Avoid concluding that a matrix axis is responsible solely because one variant failed. The failure step and its log evidence should support that diagnosis.

### Worked diagnostic: identify the failed matrix variant

In the sample matrix, the five displayed jobs are the result of six base combinations minus the excluded Windows and Node.js 20 pair. A failure in Windows with Node.js 24 does not mean every Windows job is broken, and the screen order does not identify a variant reliably. Match the job name to both axis values, then inspect the first failing step. If setup-node completed and npm test reports a path assertion, the test output is more relevant than the runner label alone.

Now compare the failed job with its siblings. If Ubuntu and Windows on Node.js 24 fail with the same assertion, investigate shared code or test assumptions. If only Windows fails and setup or path handling fails before tests begin, inspect platform-specific command behavior. Keep the distinction between diagnosis and validation: rerunning the failed job without a code change repeats the original workflow configuration and commit. To test a fix committed afterward, start a new run from that commit.

:::predict Evidence: the matrix run has five jobs because Windows with Node.js 20 is excluded. Windows with Node.js 24 fails at npm test, while the other four jobs pass. A test-command fix is committed after the run. Should the operator rerun only the failed job from the old run to validate that fix?
No. A failed-job rerun uses the original run context and commit, so it tests the old workflow contents. Start a new workflow run from the fix commit. First map the failure to the Windows and Node.js 24 variant, then use its first failed step and sibling results to decide whether the issue is platform-specific or shared.
:::

:::warning Common pitfalls
- Counting only one axis misses the Cartesian expansion. Multiply the number of values across axes before applying exclusions.
- Treating `include` as a simple append can misread entries that add fields to existing combinations. Check for collisions with original axis values.
- Reading a job's position in the graph as its identity is unreliable. Use explicit matrix values in the job name or inspect the job details.
- Rerunning an old job after a newer fix does not validate that fix. Start a new run for the commit containing the change.
- Repeating deployment work without checking partial effects can publish twice or alter a live environment. Inspect completed steps and deployment state first.
- Assuming one failed variant proves a runner defect skips application logs. Compare step output and environment evidence before assigning a cause.
:::

:::exam-lens Exam focus
- Calculate the number of matrix jobs from axis values, then account for `include` and `exclude`.
- Map a failed job to its operating system, runtime, or other matrix values.
- Distinguish a single-variant failure from a failure shared across expansions.
- Select a failed-job rerun when repeating only the failed expansion is appropriate.
- Recognize that a rerun uses the original run's commit and context.
:::

## Summary

- A matrix turns one job definition into separate job runs for value combinations.
- The run graph and job names expose the individual variants.
- Exclusions remove matching base combinations; includes can enrich or add combinations.
- Logs reveal whether a failure is shared or isolated to one variant.
- A rerun repeats the original run context, while a new commit needs a new run.
- Check side effects before repeating a job that deploys or publishes.
