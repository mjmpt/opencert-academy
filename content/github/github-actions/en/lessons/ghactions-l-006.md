---
id: ghactions-l-006
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-author-6
lang: en
title: Matrix strategies for controlled coverage
summary: Expand job variants deliberately, adjust combinations with include and exclude, and control failure and
  concurrency behavior.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/how-tos/write-workflows/choose-what-workflows-do/run-job-variations
  title: Running variations of jobs in a workflow (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - A matrix strategy lets you use variables in a single job definition
  - use jobs.<job_id>.strategy.matrix.include
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax
  title: Workflow syntax for GitHub Actions (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - jobs.<job_id>.strategy.fail-fast
  - jobs.<job_id>.strategy.max-parallel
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
A desktop product team supports three operating systems and two compiler releases. Its workflow currently duplicates six nearly identical jobs. A seventh job is added by copying one block, but its artifact name still says Linux, so the release bundle silently overwrites the wrong output. The team wants a single job definition that expresses the supported combinations, excludes one unsupported pairing, adds a special diagnostic build, and limits runner use during a busy release week. They also need to know whether one failure should stop the other variants. A matrix strategy handles this compactly, but only when the team understands how the combinations are constructed and what failure controls actually mean.
:::

## What you need to know

### Cartesian product and job identity

A matrix strategy creates multiple runs of one job from arrays of values. With `os: [ubuntu-latest, windows-latest]` and `compiler: [clang, gcc, msvc]`, GitHub creates the Cartesian product: every operating system paired with every compiler, six runs. Matrix values are available through the `matrix` context, for example `${{ matrix.os }}`. Use them for `runs-on`, setup inputs, labels, and artifact names so each generated job describes its own variant.

Count the combinations before adding more axes. If there are four operating systems, three language versions, and two database versions, the base product contains 24 jobs. Each additional axis multiplies the number of runs. A matrix is not a loop that shares one machine between iterations: each combination is a separate job run with its own runner allocation, steps, logs, and outputs. That makes independent testing straightforward while raising capacity and cost considerations.

### Include augments without blindly multiplying

`include` is a list of objects applied to the original matrix combinations. An include object can add metadata to combinations when doing so does not overwrite existing matrix values. It can selectively add values to combinations that match its non-conflicting fields. If an include object cannot be added to any original combination without replacing an existing value, GitHub adds it as a new combination. Include entries are processed in order, and later entries can overwrite values added by earlier entries where they match an original combination.

This behavior matters for special builds. To add an `experimental: true` property to every combination, an include object containing only that new property can be applied broadly. To add an extra platform value that conflicts with an existing axis value, include may create an additional configuration instead of replacing existing combinations. Review the expanded matrix after changes, especially when several include entries overlap. A syntactically valid workflow can still produce more jobs than the release plan expects.

### Exclude removes matching combinations

`exclude` lists partial or full matrix combinations to remove from the expanded set. A combination is excluded when its specified key and values match. This is useful for unsupported combinations such as an operating system and compiler pair that cannot build the product. It is often clearer to declare the meaningful test axes first and then remove specific unsupported combinations than to encode complex conditional skips inside every step.

An exclusion should document a real compatibility or support boundary. Overusing exclusions can hide a gap in intended coverage. Check whether an exclusion removes only one pairing or several when it omits an axis. Review the final job list in the workflow run or validate the matrix logic before relying on it. If the set of supported variants changes, update the exclusion with the support decision so future maintainers understand why that combination is absent.

### Failure policy and parallel cap

By default, matrix fail-fast behavior cancels queued or in-progress matrix jobs when a non-continue-on-error job fails. Setting `fail-fast: false` lets the remaining combinations finish, which is useful when every platform's failure details are needed. It does not make a failed job successful and does not change the result of the failing combination. `continue-on-error` can be used to designate a job as experimental so that its failure does not trigger the same fail-fast response, but use that status carefully: it changes how workflow failure is reported.

`max-parallel` limits how many matrix jobs run at the same time. It does not reduce the total number of combinations. If a matrix expands to 12 jobs and `max-parallel` is 3, all 12 can still run, with no more than three matrix jobs executing concurrently. Use it to avoid exhausting a limited self-hosted runner pool or to reduce pressure on a shared test service. A low cap can lengthen the workflow, so set it based on capacity and release deadlines.

### Compare the controls

| Setting | Changes | Does not change |
|---|---|---|
| `include` | Adds properties to compatible configurations or adds configurations | Automatically replace an existing conflicting axis value |
| `exclude` | Removes matching configurations | Skip only one job step while preserving the matrix job |
| `fail-fast` | Cancels other matrix jobs after a failure when enabled | Repair the failing configuration or make its result pass |
| `max-parallel` | Caps simultaneous matrix jobs | Reduce the total number of matrix combinations |

## How it works in practice

The team supports Ubuntu with Clang and GCC, and Windows with MSVC. A macOS diagnostic build is useful but does not publish an artifact. Ubuntu with MSVC is unsupported. They want complete failure information from all required platforms and no more than three concurrent jobs. The matrix expresses the base axes, removes the unsupported pair, then adds a diagnostic configuration. The step uses the matrix values for tool selection and artifact naming.

```yaml
jobs:
  build:
    runs-on: ${{ matrix.os }}
    strategy:
      fail-fast: false
      max-parallel: 3
      matrix:
        os: [ubuntu-latest, windows-latest]
        compiler: [clang, gcc, msvc]
        exclude:
          - os: ubuntu-latest
            compiler: msvc
          - os: windows-latest
            compiler: clang
          - os: windows-latest
            compiler: gcc
        include:
          - os: macos-latest
            compiler: clang
            diagnostic: true
    steps:
      - uses: actions/checkout@v4
      - name: Build
        run: ./scripts/build.sh "${{ matrix.compiler }}"
      - name: Name output
        run: echo "artifact=${{ matrix.os }}-${{ matrix.compiler }}" >> "$GITHUB_OUTPUT"
```

Before merging, enumerate the intended combinations: two required Linux builds, one required Windows build, and one diagnostic macOS build. The include object has a new OS value that cannot be merged into any original OS/compiler pair without overwriting `os`, so it adds a distinct configuration. The three exclusions leave the required pairs and remove unsupported ones. The parallel limit controls scheduling, not coverage. Since fail-fast is false, one compiler failure does not cancel the remaining configurations, which gives maintainers a complete platform report.

The example's shell command demonstrates using the selected compiler value, but production workflows should pass untrusted values carefully and keep artifact publication separate for diagnostic variants. In a real build, make artifact upload conditional on `matrix.diagnostic != true`, or include a matrix property such as `publish: false` for the diagnostic row. Avoid building artifact names from incomplete dimensions: include every value needed to make names unique. If two jobs upload the same artifact name, downstream collection can be ambiguous or fail according to the upload action's behavior.

When a matrix unexpectedly has too many jobs, first calculate the base product, then account for include additions and exclude removals. When it has too few, inspect broad exclusions and include objects that were assumed to overwrite a conflict. Treat the expanded job list as an operational artifact: a reviewer should be able to predict which platform and toolchain each run covers. For an expensive integration suite, consider splitting a large compatibility matrix from a smaller pull request matrix while preserving a scheduled full run.

:::predict Evidence: the base matrix has Ubuntu and Windows crossed with Clang, GCC, and MSVC; three unsupported pairs are excluded, a macOS diagnostic row is included, `fail-fast` is false, and `max-parallel` is 3. What coverage and concurrency should the team expect?
Answer: three supported base combinations remain and the conflicting macOS include adds one diagnostic combination; all four are scheduled, with at most three running at once, and one failure does not cancel the others.
:::

```oca-lab
{
  "id": "ghactions-l-006-matrix-review",
  "type": "branch",
  "title": "Predict matrix expansion and failure behavior",
  "prompt": "Use the synthetic supported-platform list and the stated release requirements.",
  "start": "expand",
  "nodes": {
    "expand": {
      "prompt": "The base axes are Ubuntu and Windows crossed with Clang, GCC, and MSVC. Exclusions remove Ubuntu/MSVC and Windows/Clang plus Windows/GCC. An include adds macOS/Clang with `diagnostic: true`. How many combinations remain?",
      "choices": [
        {
          "label": "Four: Ubuntu/Clang, Ubuntu/GCC, Windows/MSVC, and the additional macOS/Clang diagnostic combination.",
          "verdict": "best",
          "outcome": "The supported base pairs remain and the conflicting OS include adds a distinct row.",
          "explain": "The include cannot merge into a base row without replacing its OS value.",
          "next": "failure"
        },
        {
          "label": "Three, because `include` replaces one of the original operating systems.",
          "verdict": "avoid",
          "outcome": "The extra diagnostic configuration is omitted from the count.",
          "explain": "A conflicting include can add a new matrix combination instead of replacing an axis value."
        }
      ]
    },
    "failure": {
      "prompt": "The workflow sets `fail-fast: false` and `max-parallel: 3`. One required compiler job fails while all four combinations are scheduled. What should operators expect?",
      "choices": [
        {
          "label": "The other combinations can finish; no more than three matrix jobs run concurrently, and the failed combination remains failed.",
          "verdict": "best",
          "outcome": "The run gathers broader diagnostics without exceeding the concurrency cap.",
          "explain": "`max-parallel` limits simultaneous jobs, while `fail-fast: false` avoids cancelling the remaining variants."
        },
        {
          "label": "The matrix stops after three jobs because `max-parallel` limits the total job count.",
          "verdict": "avoid",
          "outcome": "The concurrency limit is mistaken for a coverage limit.",
          "explain": "All scheduled combinations remain; the cap only controls how many run at once."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Assuming matrix axes pair by position.** Multiple arrays form every possible combination.
- **Expecting `include` to replace a conflicting axis value.** It may append a new configuration instead.
- **Using broad exclusions without checking matches.** Enumerate the surviving combinations.
- **Confusing fail-fast with test success.** It controls cancellation of other matrix jobs.
- **Treating `max-parallel` as a job-count limit.** It caps concurrency while all combinations remain scheduled.
- **Reusing artifact names across variants.** Include enough matrix dimensions to make outputs unique.
:::

:::exam-lens Exam focus
- Calculate the number of jobs produced by several matrix axes.
- Predict when `include` modifies an original combination or adds a new one.
- Identify which configurations an `exclude` entry removes.
- Choose fail-fast behavior based on whether full diagnostics are needed.
- Use `max-parallel` to fit runner capacity without reducing test coverage.
:::

## Summary

- Matrix axes form a Cartesian product of job configurations.
- Include can enrich compatible combinations or add new ones when values conflict.
- Exclude removes combinations that match its declared values.
- Fail-fast controls cancellation after failures, while max-parallel caps simultaneous jobs.
- Distinct matrix values should drive runner selection and unique output names.
