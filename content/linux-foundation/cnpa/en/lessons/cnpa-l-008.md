---
id: cnpa-l-008
exam: cnpa
objective_ids:
- cnpa-1.6
lang: en
title: Build a dependable continuous integration loop
summary: Connect shared source changes to repeatable build and test checks that report useful results before merge.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/get-started/continuous-integration
  title: Continuous integration (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - continuously build and test the code
  - Frequent code updates also make it easier to merge changes
  - results of each test in the pull request
- url: https://docs.gitlab.com/ci/pipelines/
  title: CI/CD pipelines (GitLab Docs)
  checked: '2026-12-13'
  expect:
  - Pipelines are configured in a .gitlab-ci.yml file
  - Stages run in sequence
  - the jobs in a stage run in parallel
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Current CNCF CNPA curriculum, unversioned
---

:::brief Scenario
A logistics company maintains a service that assigns delivery routes. Developers merge large batches near the end of each week, and a production issue recently came from a change that passed a local build but failed an integration test. The team needs a repeatable check for every shared change, with results visible to reviewers before they approve a merge.
:::

## What you need to know

### The continuous integration idea

Continuous integration (CI) is a development practice in which contributors integrate changes into a shared codebase frequently and run automated checks against those changes. The aim is to find integration problems while the change is still small and its author can investigate them. A CI system does not guarantee that software has no defects. It provides consistent evidence from a defined set of checks.

A typical CI loop starts when code is pushed or a pull request is opened or updated. A workflow checks out the source, prepares the required toolchain, builds the application, and runs tests or other checks. The system reports status and logs. A reviewer can use those results with the code diff and design context. The team chooses which checks are required for merge based on risk and maintenance needs.

Frequent integration reduces the distance between a change and the rest of the code. If a team waits until many branches have diverged, a conflict or test failure can involve changes from several people. Smaller changes make it easier to narrow down when a failure began. Frequency alone is not enough: a workflow should run relevant checks, produce understandable output, and be maintained when the project changes.

### Pipelines, jobs, and feedback

A pipeline is a defined execution path for automation. It is often divided into jobs, such as compile, unit test, static analysis, and package. A runner or build worker executes the commands. A workflow event decides when the pipeline starts. The exact names and configuration model vary by CI product, but the principles transfer across systems.

A pipeline can have stages. Jobs in one stage may run concurrently when they do not depend on one another. Later stages can wait for earlier results. This structure balances speed and dependency order. For example, independent lint and unit test jobs can run after checkout, while packaging waits for both. If jobs need generated files from an earlier job, define how those files are passed rather than relying on an accidental shared workspace.

Choose checks for the failure modes they catch. Compilation finds syntax and type errors. Unit tests check small behavior. Integration tests exercise interactions such as a service and its database. Linters enforce formatting or detect common mistakes. Dependency or security checks can identify issues in external components or configuration. A test name alone does not establish its coverage, so document what it verifies and keep critical paths represented.

A fast initial signal is useful, but a very broad check suite can make every small change wait. Teams can split quick, deterministic checks from longer integration or release checks, while ensuring the required merge gates still cover the important risks. Do not mark a failing required check as optional just to clear a queue. Diagnose whether the failure is a code defect, a flaky test, an unavailable dependency, or a broken runner, then repair or deliberately redesign the check.

| CI element | Purpose | Example for a route service |
|---|---|---|
| Trigger | Selects the event that starts work | Pull request opened or updated |
| Job | Runs a unit of commands on a worker | Compile the service |
| Test | Checks expected behavior | Verify a route avoids a closed road |
| Artifact | Preserves output for a later job or review | A compiled binary or test report |
| Status | Communicates a result to contributors | Required test passed or failed |

### CI is not the whole delivery process

CI builds and checks integrated changes. Continuous delivery (CD) extends the process toward producing or deploying releasable software. A team may run deployment automation after CI, but a passing CI check is not the same as production approval. Production release can require an approval, environment-specific configuration, staged rollout, or rollback plan. Keep the boundary clear so a developer understands what a green result authorizes.

Reliable feedback depends on reproducibility. Record the runtime and tool versions needed for the build, keep test inputs controlled, and avoid depending on a developer’s untracked local file. Protect credentials used by automation and grant jobs only the access they need. Logs should help diagnose failures without exposing secrets. These operational details make a CI result trustworthy and safe to share with reviewers.

## How it works in practice

The logistics team selects a pull request event for its first CI workflow. Each run checks out the proposed branch, installs a pinned runtime, installs project dependencies, runs the unit test command, and publishes the exit status to the pull request. The workflow does not deploy to production. That separation lets reviewers evaluate code quality without granting every test job release authority.

A compact GitHub Actions workflow might look like this. The team replaces the example commands with the repository’s supported setup and test instructions.

```yaml
name: route-service-ci
on:
  pull_request:
jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - name: Set up runtime
        uses: actions/setup-go@v5
        with:
          go-version: '1.27.5'
      - name: Run unit tests
        run: go test ./...
```

The trigger selects pull requests. The job runs on a hosted runner, and its steps execute in order. A nonzero test result makes the job fail, so the status is visible to the team. In a real repository, action versions and runtime versions should follow its update policy, and tests should reflect the codebase. This snippet is an illustration of workflow shape, not a universal security or release configuration.

The team then adds a separate static analysis job because it needs no test database. Since it is independent of the unit tests, both jobs can run at the same time. It keeps an integration test in a later job because that test uses a containerized database and takes longer. If a workflow platform supports artifacts, the build job can pass a compiled output or report to a later job explicitly. The pipeline graph should show the dependency rather than relying on job start order.

A pull request changes how a route handles a road closure. The unit test fails and reports the expected and actual route. The author inspects the test and code, corrects the behavior, and pushes a small update. CI reruns and reports success. The reviewer still checks whether the implementation meets the request and whether the test represents the important case. A green check is evidence from automation, not a substitute for review or operational judgment.

For broader teams, define the expected checks in repository policy and document who owns the workflow. Review failed runs for patterns. A test that fails only on one worker may indicate environment assumptions. A test that fails intermittently may be nondeterministic or rely on an external service. Stabilize the check or isolate the dependency; otherwise contributors learn to distrust the status and may repeatedly rerun without understanding the cause.


### Worked case: a green check with an incomplete signal

At 09:12, a route-service pull request shows a passing compile job and a failed integration job. The compile log records commit `4f82c1a`; the integration report is empty, and its runner log ends before the test command. The author says the change is safe because the unit tests passed. The release coordinator sees a red required status and asks whether to retry, merge, or repair the test.

There are at least three explanations. The code may have broken the route behavior. The integration environment may have failed before the test ran. Or the report upload may have failed after a completed test. Separate these using the available evidence. The runner log ending before command execution supports an infrastructure interruption. It does not show a passing integration test. The empty report alone is ambiguous, since a test could fail before writing it. Compare job timestamps, runner allocation events, command start markers, and the commit SHA shown in both jobs. Here the integration job never starts its command, while a second run on the same SHA completes and reports a route assertion failure for a closed-road fixture. The first run was infrastructure failure; the reproducible second result is a code defect.

The team keeps the merge blocked, assigns the assertion to the route author, and records the first run separately as runner availability data. It does not label both failures flaky or let a retry erase the evidence. After the fix, the same fixture passes on the same source revision, and the required status becomes green. This sequence shows why a useful CI loop preserves logs and reports, ties results to a revision, and distinguishes “not executed” from “executed and passed.” A reviewer can now explain exactly what the green status establishes: the configured checks ran against the reviewed commit and produced successful results.

:::predict Given the timestamps, missing report, and second run’s assertion failure, what should the reviewer conclude before approving this change?

The first attempt is an infrastructure failure because its command never started. The second is an executed test failure, so the change remains blocked until the route assertion is fixed and the required check passes on the reviewed revision.
:::

```oca-lab
{
  "id": "cnpa-008-ci-diagnosis",
  "type": "branch",
  "title": "Classify the CI failure",
  "prompt": "Use the job timeline and test evidence to decide whether the route change is ready to merge.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Evidence: compile passed on 4f82c1a. The first integration job ended before the test command and has no report. A second run on the same revision started the test and failed the closed-road assertion. What should happen now?",
      "choices": [
        {
          "label": "Merge because compile passed and the first integration report is empty.",
          "verdict": "avoid",
          "outcome": "Required behavior remains unvalidated",
          "explain": "Compile success does not establish route behavior. The second run provides a real failing test result."
        },
        {
          "label": "Keep the required check blocked and fix the reproducible route assertion.",
          "next": "second",
          "verdict": "best",
          "outcome": "The code defect remains visible",
          "explain": "The second run executed and failed on the same revision. A retry does not erase a reproducible assertion failure."
        }
      ]
    },
    "second": {
      "prompt": "After a code change, the closed-road test passes on revision 4f82c1b. The required integration job ran to completion and uploaded its report. What is the appropriate release evidence?",
      "choices": [
        {
          "label": "Record the completed pass on 4f82c1b and retain the first attempt as runner failure evidence.",
          "verdict": "best",
          "outcome": "The tested revision and failure categories are clear",
          "explain": "The final pass is tied to the reviewed revision. Keeping the initial runner failure preserves operational evidence."
        },
        {
          "label": "Delete earlier records and mark the whole sequence as flaky.",
          "verdict": "avoid",
          "outcome": "Useful diagnostic history is lost",
          "explain": "The first attempt never ran the test, while the next run exposed a reproducible defect. Those are distinct outcomes."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Integrating only at release time.** Merge small changes regularly and run checks against the shared result.
- **Treating a green badge as proof of correctness.** Confirm the workflow includes meaningful tests for the changed behavior.
- **Running unrelated jobs serially.** Use dependency relationships so independent checks can provide feedback concurrently.
- **Hiding flaky failures with retries alone.** Find the nondeterminism or dependency problem and make the result dependable.
- **Putting deployment credentials in every job.** Limit permissions to the task and separate validation from release authority.
- **Calling a test pipeline a production release.** CI validates changes; CD and release controls govern delivery and deployment.
:::

:::exam-lens Exam focus
- Describe how frequent commits and automated checks support integration.
- Identify triggers, jobs, runners, tests, results, and artifacts in a pipeline.
- Decide which jobs can run concurrently and which need an earlier result.
- Explain why actionable feedback and reliable tests matter to team trust.
- Distinguish CI checks from continuous delivery and production deployment.
:::

## Summary

- CI integrates changes frequently and runs repeatable automated checks.
- Pipelines organize jobs and their dependencies, with independent jobs often able to run concurrently.
- Test results help authors and reviewers find integration problems while changes are small.
- Reproducible environments, useful logs, and stable tests make results dependable.
- A passing CI pipeline does not by itself approve or perform a production deployment.
