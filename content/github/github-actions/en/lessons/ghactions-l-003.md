---
id: ghactions-l-003
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-author-3
lang: en
title: Job dependencies and conditional workflow paths
summary: Model job dependencies and conditions so required checks gate releases and diagnostics handle failures.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax
  title: Workflow syntax for GitHub Actions
  checked: '2026-12-13'
  expect:
  - jobs.<job_id>.needs
  - if conditional
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/contexts
  title: Contexts reference
  checked: '2026-12-13'
  expect:
  - Contains the outputs of all jobs that are defined as a dependency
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
A medical scheduling company publishes a web application from a monorepo. Its current workflow runs unit tests, packages the application, and deploys a preview for every pull request. A packaging failure does not stop deployment because the jobs have no dependency relationship. The release manager needs tests to gate packaging, and packaging to gate preview deployment, while still running a diagnostic job after failures.
:::

## What you need to know

### Jobs and steps have different roles

A workflow contains jobs, and each job contains ordered steps. A step can run a shell command or invoke an action. Steps in one job share the runner workspace, but each step runs in its own process. That process boundary matters: changing a shell variable in one step does not make it an environment variable in the next step. Use an environment file or an explicit output when a later step needs a computed value.

Jobs are separate units scheduled on runners. They can run concurrently unless the workflow declares dependencies. `jobs.<job_id>.needs` names prerequisite jobs. A dependent job normally waits until its prerequisites succeed. A dependency graph can express a release sequence without forcing unrelated checks to wait. If `package` needs `test`, and `deploy` needs `package`, the order is clear. A lint job independent of those jobs can execute at the same time.

The `needs` context exposes results and outputs from prerequisite jobs. A job can read a named output only when the producing job declares it as an output. A job dependency does not copy files between runners. If one job creates a package and another job needs its bytes, use artifact management; a dependency only establishes ordering and provides job metadata.

### Conditions select work

The `if` key evaluates an expression to decide whether a job or step should run. GitHub evaluates the condition before dispatching that unit to the runner. A condition can refer to contexts such as `github`, `needs`, or `vars`, subject to the context availability documented for that key. Shell environment variables exist on the runner and are not automatically available while GitHub is deciding whether to dispatch a job.

A skipped job reports a skipped result. This can affect downstream jobs because dependencies normally require successful completion. The status functions `success()`, `failure()`, `cancelled()`, and `always()` let a workflow express behavior around prior work. They are not interchangeable. A diagnostic or cleanup action that should run after a failed dependency needs a condition that permits that outcome, often with `always()` plus a more specific guard. Use `always()` carefully for work that should really run even when earlier tasks failed or were cancelled. A deployment should not use it to bypass a failed test gate.

For `if` conditionals, the `${{ }}` wrapper is optional in the documented conditional position. In most other workflow fields, expressions use the wrapper. Keep expression syntax explicit when it helps reviewers distinguish expression evaluation from literal YAML text. A condition such as `if: github.ref == 'refs/heads/main'` is evaluated by Actions, not by Bash. Writing `if: $BRANCH == main` does not invoke shell evaluation.

### Failure policy belongs in the graph

A workflow should make its failure policy visible. `continue-on-error` on a step or job allows execution to proceed despite a failure, but it changes the outcome semantics. `strategy.fail-fast` affects matrix jobs, not an ordinary chain of jobs. A robust release graph makes required gates explicit and limits tolerated failures to work that is truly optional, such as a non-blocking compatibility report.

A job that needs multiple prerequisites waits for the required dependency results. A condition may override the default success behavior, so the expression must be reviewed together with `needs`. If a job uses `always()` without checking upstream outcomes, it might publish despite a failed build. Conversely, an audit job that should capture logs after failure can be made to run while the deployment remains gated.

## How it works in practice

The release manager defines tests, packaging, preview, and diagnostics. The `needs` links encode the required order. The diagnostics job is allowed to run after the test job finishes, regardless of its result. The preview has no such override, so a failed package blocks it.

```yaml
jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - run: ./scripts/test.sh

  package:
    needs: test
    runs-on: ubuntu-latest
    steps:
      - run: ./scripts/package.sh

  preview:
    needs: package
    runs-on: ubuntu-latest
    steps:
      - run: ./scripts/deploy-preview.sh

  diagnostics:
    needs: test
    if: ${{ always() }}
    runs-on: ubuntu-latest
    steps:
      - run: ./scripts/collect-diagnostics.sh
```

This simple sample demonstrates ordering, but it does not transfer a package from `package` to `preview`. If the commands run on separate hosted runners, the package job must upload an artifact and the preview job must download it. Otherwise, each job starts with its own runner filesystem. The team should also decide whether diagnostics need a checkout, credentials, or only run metadata. Giving diagnostics deployment secrets would create unnecessary access.

During review, trace both success and failure paths. On a successful test, packaging starts and then preview starts. On a test failure, packaging is skipped and preview cannot deploy. Diagnostics still starts after the test result is known. If a user cancels the run, the diagnostic policy may need to distinguish cancellation from failure. The selected status function should match that policy rather than acting as a general bypass.

A deployment often needs a branch or event condition in addition to job dependencies. For example, pull request runs can build previews while only a protected branch can publish production. Keep the event or ref condition at the deployment boundary. Do not rely on a preceding job to make an unsafe deployment impossible if the deployment job itself can be invoked under another event.

### Choosing a structure

| Requirement | Workflow mechanism | Operational meaning |
|---|---|---|
| Order jobs | `needs` | Wait for prerequisite jobs and inspect their results |
| Select a job or step | `if` | Evaluate an expression before runner execution |
| Keep optional analysis from blocking | `continue-on-error` | Record failure while allowing configured work to proceed |
| Preserve files across jobs | Upload and download artifacts | Move data between isolated runner environments |

### Review both paths through the dependency graph

For the scheduling workflow, make a small run table before changing YAML. Record what should happen when tests pass, when tests fail, and when the run is cancelled. On success, the dependency chain permits packaging and then preview deployment. On test failure, the default dependency behavior prevents packaging, so preview cannot proceed. The diagnostics job has a different purpose and may run after the test result is known. Its condition should be narrow enough to collect evidence without becoming an alternate deployment route.

A skipped job is not the same as a failed job. A required check that is skipped because a path filter or condition did not match may need different handling from a job that ran and returned a failure. Review the branch protection expectations alongside workflow conditions so a skipped release gate cannot be mistaken for successful validation. If a job uses outputs from `needs`, confirm that the producer actually ran and declared the output. If a later job needs a package file, transfer it with an artifact rather than assuming the dependency graph copied the runner workspace.

After a change, inspect a success run and a controlled failure run in a non-production context. Confirm that diagnostics run as intended, preview stays blocked when the package job does not succeed, and no secret-bearing job is reachable through a condition intended only for reporting. This path review is more precise than testing only a green build.

:::predict Evidence: `preview` needs `package`, `package` needs `test`, and `diagnostics` needs `test` with `if: ${{ always() }}`. When `test` fails, which jobs should proceed?
Answer: `package` and `preview` remain gated by the unsuccessful prerequisite, while `diagnostics` may run after the test result to collect evidence; `always()` must not be added to deployment.
:::

:::warning Common pitfalls
- **Assuming jobs run sequentially because YAML lists them in order.** Add `needs` for every required dependency; declaration order alone does not establish a job graph.
- **Assuming `needs` carries a build directory forward.** Jobs can use different runners. Transfer files as artifacts or rebuild them deliberately.
- **Using `always()` on deployment.** This can let later work proceed after a failed prerequisite. Restrict it to diagnostics or cleanup and guard the deployment with successful gates.
- **Putting shell syntax in an Actions condition.** Conditions are expressions evaluated by Actions before runner dispatch. Use the correct context and expression operators.
- **Setting `continue-on-error` on a required gate.** That changes whether a failure blocks downstream work. Keep mandatory checks blocking and document optional checks.
:::

:::exam-lens Exam focus
- Read a workflow as a graph of jobs rather than as a top-to-bottom script.
- Identify the role of `needs` and the metadata available through `needs`.
- Predict whether `if` conditions run at workflow orchestration time or on the runner.
- Distinguish a skipped or failed prerequisite from an artifact transfer.
- Select a status function that supports diagnostics without bypassing a deployment gate.
:::

## Summary

- Steps are ordered inside jobs, while jobs need explicit dependencies for ordering.
- Jobs do not share runner filesystems automatically.
- Conditions are evaluated by GitHub Actions before the selected work runs.
- Status functions can permit diagnostics after failures, so use them narrowly.
- A release graph should make mandatory gates and optional checks easy to inspect.
