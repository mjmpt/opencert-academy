---
id: cnpa-l-014
exam: cnpa
objective_ids:
- cnpa-3.1
lang: en
title: Designing a dependable continuous integration pipeline
summary: Designing a dependable continuous integration pipeline.
origin: ai-draft
sources:
- url: https://docs.gitlab.com/ci/pipelines/
  title: CI/CD pipelines (GitLab Docs)
  checked: '2026-12-13'
  expect:
  - CI/CD pipelines are the fundamental component of GitLab CI/CD
  - Stages run in sequence
- url: https://docs.gitlab.com/ci/jobs/ci_job_token/
  title: CI/CD job token (GitLab Docs)
  checked: '2026-12-13'
  expect:
  - unique token
  - valid only while the job is running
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

## Scenario

A platform team supports six application squads that run tests differently and discover failures late in release week. The team wants a common pipeline that gives quick feedback, preserves evidence, and blocks deployment when required checks fail. It must remain understandable when a job fails or a runner is unavailable.

## What you need to know

### Pipeline, job, and runner
Continuous integration (CI) combines frequent source changes with automated validation. A pipeline is the configured sequence or graph of work triggered by a source event. Jobs perform individual tasks such as compiling, testing, scanning, or packaging. Runners execute those jobs. A pipeline definition is code, so it should be version controlled, reviewed, and changed with the same care as application code.

The objective is not to maximize the number of jobs. A useful pipeline gives fast, reliable feedback about a change and produces repeatable outputs. Start with the checks that catch common defects cheaply, then run more expensive integration or security checks. Define required checks clearly. A status that is optional or attached to the wrong commit does not protect the merge. Keep the build reproducible by fixing tool and dependency versions and by controlling inputs that otherwise change over time.

### Triggers and dependency graph
Choose events that match the workflow. A push can validate a branch; a merge request can test proposed integration; a scheduled run can discover changes in external dependencies or perform periodic checks. Manual triggers are useful for controlled operations, but they should not be the only validation for routine changes. Avoid duplicate triggers that run the same expensive pipeline without adding useful coverage.

Model dependencies explicitly. Independent lint and unit-test jobs can run concurrently. Packaging should wait for the checks that establish the package is valid. Deployment should depend on successful tests, a protected source revision, and any approval required by policy. In GitLab CI, stages run in order while jobs within a stage can run in parallel. Other systems offer dependency graphs or workflow needs. The concepts are similar, but syntax and failure behavior are platform-specific, so verify the selected system's current documentation.

A failed required job should prevent downstream release work. A noncritical report can be allowed to fail only when the team understands the consequence and tracks the issue separately. Retries are appropriate for known transient infrastructure faults, not for hiding flaky tests. Track flaky tests, assign an owner, and make the result visible. If an unavailable runner prevents a required check from running, do not report the change as validated.

### Inputs, outputs, and repeatability
A CI job should declare what it consumes and produces. Inputs include the checked-out revision, dependencies, configuration, and environment variables. Outputs can include test reports, packages, logs, or images. Keep these boundaries explicit. Caches speed up repeated work but should not become an unreviewed source of executable files. Cache keys should include inputs that determine compatibility, such as lockfiles or tool versions. Do not place secrets in caches or artifacts.

Artifacts should be named and associated with the source revision that produced them. Downstream jobs can consume those artifacts instead of rebuilding from changed inputs. Retention and access settings should fit the sensitivity and recovery need. A test report can help diagnose a failure, while a production image should have stricter write access. CI variables are configuration, and secret variables require protected access and careful handling in logs.

### Feedback and operational measures
Fast feedback encourages small changes. Separate a quick validation path from slower integration checks when both remain required before release. Make failure output actionable: preserve test reports, identify the failing command, and avoid dumping unrelated environment details. Keep pipeline definitions modular enough for teams to reuse, while ensuring a shared template does not hide permissions or failure conditions.

Monitor more than elapsed time. Measure how often pipelines fail for code reasons versus infrastructure reasons, how long changes wait for a runner, and whether retries conceal a reliability problem. A faster pipeline that misses critical validation is not an improvement. Capacity planning should consider parallel jobs, runner limits, and peak merge periods. When a runner fleet is saturated, adding parallelism can increase queue time rather than reduce it.

## Comparison

| Pipeline element | Purpose | Typical failure response |
|---|---|---|
| Lint or static check | Catch simple issues early | Fix source or configuration |
| Unit test job | Validate isolated behavior | Diagnose test or implementation |
| Integration job | Validate component interactions | Inspect dependencies and test environment |
| Package job | Produce a versioned artifact | Keep release blocked until corrected |
| Deployment job | Promote an approved artifact | Require authorization and retain evidence |

## How it works in practice

A service repository uses GitLab CI. The team separates a quick validation stage from packaging and deployment. In the first stage, lint and unit tests can run in parallel. Packaging waits until the stage succeeds. Deployment is restricted to the protected release branch and consumes the package produced earlier.

```yaml
stages:
  - validate
  - package
  - deploy

lint:
  stage: validate
  script: make lint

unit_tests:
  stage: validate
  script: make test

package:
  stage: package
  script: make package
  artifacts:
    paths:
      - dist/service.tar.gz

deploy:
  stage: deploy
  script: ./deploy.sh dist/service.tar.gz
  rules:
    - if: '$CI_COMMIT_BRANCH == $CI_DEFAULT_BRANCH'
```

This excerpt demonstrates stage ordering and parallel validation jobs. Production use should also define appropriate artifact retention, protected variables, deployment approvals, and environment configuration. Confirm the semantics of rules and protected branches for the GitLab version in use. The example does not assume that a branch name alone is sufficient authorization; repository settings must protect that branch.

When a pipeline reports a failed unit test, retain the report and mark the required status as failed. The package and deploy stages should not proceed. If the runner disappeared before the test began, classify the result as infrastructure failure and rerun under the team's policy. Record the failure category so recurring capacity issues are visible. Do not convert an unavailable validation job to success simply to clear a merge queue.

A useful rollout begins with one service. Compare its old manual steps with pipeline jobs, verify artifact contents, and test failure behavior deliberately in a nonproduction branch. Confirm that a failing test blocks packaging, that the deployment job receives only the intended variable, and that artifact access is limited. Then publish the shared template and migration guidance for other squads. Keep an escape path for emergencies, but log its use and follow it with a review.

## Common pitfalls

- **Putting all work in one long job.** Split clear tasks so independent checks can run concurrently and failures are easier to diagnose.
- **Deploying after a skipped check.** Require the correct statuses and treat unavailable checks as unvalidated.
- **Rebuilding an artifact downstream.** Pass the tested artifact forward and associate it with its source revision.
- **Caching sensitive or stale files.** Use deliberate cache keys and keep secrets out of caches.
- **Retrying every failure.** Distinguish transient runner problems from reproducible code defects.
- **Measuring only duration.** Track queue time, failure causes, and reliability alongside speed.

## Exam focus

- Distinguish pipelines, jobs, stages, and runners.
- Select triggers and dependencies that provide useful feedback without unsafe release paths.
- Explain how failed checks should gate packaging and deployment.
- Describe artifact and cache roles in repeatable delivery.

## Summary

- CI automates validation of source changes through configured jobs executed by runners.
- Explicit dependencies allow independent checks to run concurrently and protect later stages.
- Required failures must block release work, while infrastructure failures need visible handling.
- Artifacts should be tied to the tested revision and passed forward with suitable access controls.
- Pipeline speed, queueing, failure causes, and reliability should be reviewed together.
