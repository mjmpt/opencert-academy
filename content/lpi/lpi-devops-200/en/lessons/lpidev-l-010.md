---
id: lpidev-l-010
exam: lpi-devops-200
exam_version: 2.0 (objectives 2.0.0)
objective_ids:
- lpi-devops-200-701.4
lang: en
title: Build a dependable pipeline from a change event
summary: Trace a source change through automated checks and decide where a pipeline should stop.
origin: ai-draft
sources:
- url: https://docs.gitlab.com/ci/pipelines/
  title: CI/CD pipelines (GitLab)
  checked: '2026-12-13'
  expect:
  - Pipelines can run automatically for specific events
  - Stages run in sequence, while the jobs in a stage run in parallel
- url: https://www.jenkins.io/doc/book/pipeline/
  title: Pipeline (Jenkins)
  checked: '2026-12-13'
  expect:
  - A continuous delivery (CD) pipeline is an automated expression
  - The definition of a Jenkins Pipeline is written into a text file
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
A regional insurance company maintains a customer document service. A small change to its upload validation passed on a developer laptop, but a production release later failed because a required library was missing. The platform team needs every proposed change to trigger the same build and checks before it can move toward release. They also need a clear failure point that prevents a broken revision from reaching deployment.
:::

## What you need to know

### Integration and delivery are related practices

Continuous integration (CI) means developers integrate changes frequently and use automation to check the shared codebase. The automation does not guarantee that software is correct. It makes selected checks repeatable and returns evidence near the change that introduced a problem. A useful CI pipeline checks out a specific revision, prepares its dependencies, builds it, runs tests, and reports a result that reviewers can inspect.

Continuous delivery (CD) extends that path by preparing a validated change for release. In a delivery model, production release may still require an authorized person to approve it. Continuous deployment removes that release decision for changes that pass the defined controls. Teams sometimes use “CD” for both terms, so ask whether production publication is automatic or gated. The distinction matters when describing an approval boundary.

### Events, jobs, stages, and dependencies

A pipeline starts because of an event such as a push, merge request, schedule, or manual request. The event determines the revision and context being checked. Running checks for a merge request gives reviewers feedback before integration. A separate default-branch pipeline can validate the merged result. Avoid treating a green run on one commit as proof for a later commit: the code and dependencies may have changed.

A job performs work on an execution worker. A stage groups jobs that represent a phase. Jobs in one stage may run concurrently, while stages generally have an ordering. A dependency graph can make this ordering more selective. For example, documentation lint and unit tests can run at the same time after checkout. Packaging should wait for both. Deployment should require the package and policy checks to pass. That relationship is a gate, not simply a visual label.

A pipeline definition stored with the application is often called pipeline as code. Jenkins uses a `Jenkinsfile`; GitLab uses `.gitlab-ci.yml`; GitHub Actions uses workflow YAML under `.github/workflows`. Each tool has its own syntax and semantics. The shared idea is to review automation changes alongside application changes and retain a history of how the process evolved.

### Feedback and failure handling

A failed test should make the pipeline status unambiguous. A command that exits unsuccessfully should not be hidden by a later command that succeeds. Reports should preserve test names and useful failure details. A job that is allowed to fail can be appropriate for an advisory scan during adoption, but a release-critical test should not be advisory by accident.

Fast checks should normally run before expensive integration or deployment work. This reduces wasted worker time and shortens feedback. However, ordering is a design choice, not a universal rule. Independent checks can run concurrently to shorten elapsed time, if the workers and external systems can support the load. A database migration test that depends on a built image cannot run before that image exists.

## How it works in practice

The document service team writes a small GitLab pipeline. The application uses a tested `make` target for build and test commands, so local and automated runs share the same entry points. Two checks run in the test stage. A release stage comes later and only runs after the earlier stage succeeds.

```yaml
stages:
  - verify
  - package

lint:
  stage: verify
  script:
    - make lint

unit_tests:
  stage: verify
  script:
    - make test

package:
  stage: package
  script:
    - make package
  artifacts:
    paths:
      - dist/
```

This example groups lint and tests in one stage, so the runner can execute them independently. The package stage follows the verify stage. If either verification job fails, the normal stage flow stops before packaging. In a real project, confirm runner capacity and artifact retention rules. Also ensure `make package` consumes the source revision from the current pipeline rather than downloading a mutable “latest” build from another run.

When a pipeline unexpectedly deploys an unmerged feature branch, inspect event and branch filters first. When a pipeline runs twice for one change, inspect whether both push and merge request events match the same revision. Duplicate work may be intentional, but it should be understood. Record the expected trigger matrix, such as merge request checks, default-branch integration, and tag-based release, then exercise each path with a harmless change.

A team can add a required status check in its repository hosting service so that reviewers cannot merge until selected jobs succeed. That protection depends on correct branch policy and the exact status names. It does not replace review: a passing test only covers what the test actually checks. A change to the pipeline file itself deserves particular scrutiny because it can weaken the checks or alter credentials and deployment behavior.

### Choosing a useful pipeline boundary

| Design choice | Useful when | Control to verify |
|---|---|---|
| Run on merge requests | Reviewers need feedback before integration | The tested revision includes the proposed changes |
| Run on the default branch | Validate the integrated result | Deployment uses the result from this exact revision |
| Run on a schedule | Detect time-based drift or dependency changes | Scheduled runs cannot silently publish unreviewed changes |
| Manual pipeline | A controlled operator action is needed | Inputs and permissions are constrained |


### Worked diagnostic: packaging ran after a failed test

A pipeline report shows `unit_tests` failed, but the package job still produced an artifact. The job graph places both jobs in the same verification stage, and the package job is configured as allowed to fail or otherwise lacks a dependency on the required test result. The application code is not yet the only concern; the pipeline's control flow may have allowed an unverified artifact to be treated as releasable. A passing package command proves that packaging completed, not that tests passed.

Capture the event type, commit identifier, job statuses, pipeline definition revision, and artifact identifier. Check whether the test is marked advisory, whether the package job has an explicit dependency rule, and whether a later release job accepts the artifact despite the failed status. Do not promote the package while the gate is ambiguous. Have the pipeline owner make the smallest reviewed change so the required test status blocks packaging or marks the pipeline failed before release. Then rerun on the same commit and verify the negative path: force a harmless test failure in a controlled branch and confirm no releasable artifact is produced. Also verify the positive path when tests pass.

Keep test reports and job logs attached to the run. Protect the pipeline definition with review and status checks, because changing the automation can weaken the release boundary. Record which status names are required so repository policy cannot silently point to a similarly named advisory job.
:::predict Evidence: `unit_tests` failed, but a package artifact was created and the release job can still select it. Which gate should be checked before any promotion?
Check the job dependency and allowed-failure settings, plus the release job's artifact eligibility rule. Hold promotion, then verify both failure-blocking and successful paths on the same commit.
:::

```oca-lab
{
  "id": "lpidev-l-010-pipeline-failure-gate",
  "type": "branch",
  "title": "Trace a failed test through the pipeline",
  "prompt": "Decide whether an artifact can be promoted from job and dependency evidence.",
  "start": "failed",
  "nodes": {
    "failed": {
      "prompt": "The required unit test failed, but packaging created an artifact. What should the release owner do first?",
      "choices": [
        {
          "label": "Promote because packaging completed successfully.",
          "verdict": "avoid",
          "outcome": "A built artifact is treated as validated even though its required test failed.",
          "explain": "Packaging success is not evidence that the test gate passed."
        },
        {
          "label": "Hold promotion and inspect allowed-failure, dependency, and artifact eligibility rules for this exact pipeline revision.",
          "verdict": "best",
          "outcome": "The ambiguous release boundary remains closed while evidence is checked.",
          "explain": "Record the commit and job statuses, then determine why the failed test did not block the artifact.",
          "next": "verify"
        },
        {
          "label": "Delete the test job so future pipelines report a simpler status.",
          "verdict": "avoid",
          "outcome": "The pipeline loses a control without correcting the dependency.",
          "explain": "Keep the required test and repair the smallest gate configuration."
        }
      ]
    },
    "verify": {
      "prompt": "The gate is corrected. What verifies it protects both normal and failure cases?",
      "choices": [
        {
          "label": "Run only a successful pipeline and assume the dependency works.",
          "verdict": "avoid",
          "outcome": "The test does not prove that a failure blocks release.",
          "explain": "A positive path alone cannot validate a failure gate."
        },
        {
          "label": "Rename the status check to match the package job and allow either status.",
          "verdict": "avoid",
          "outcome": "Repository policy may accept the wrong result.",
          "explain": "Require the exact intended test status and preserve clear job identity."
        },
        {
          "label": "On the same commit, verify a controlled test failure blocks releasable output, then verify the passing path.",
          "verdict": "best",
          "outcome": "Both failure and success behavior are demonstrated.",
          "explain": "Check job dependencies, reported status, and which artifact the release job can select."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Treating a green pipeline as a guarantee.** It proves only that configured jobs passed for a particular revision. Keep checks aligned with actual failure modes.
- **Testing a different revision than the one released.** Tie packages and deployment records to a commit or immutable version.
- **Making release checks advisory.** Review allowed-failure settings and required status policies for every critical job.
- **Serializing independent checks.** Parallelize jobs that have no dependency when capacity and test isolation permit it.
- **Triggering production work on every event.** Separate validation events from release events and restrict deployment conditions.
- **Editing pipeline logic without review.** Pipeline code can change security and release controls; require the same review discipline as application code.
:::

:::exam-lens Exam focus
- Distinguish CI checks from the later delivery or deployment path.
- Explain the purpose of events, jobs, stages, and job dependencies.
- Determine which failed check should prevent a later phase from running.
- Identify why pipeline definitions belong in version control.
:::

## Summary

- CI provides repeatable automated feedback on a particular source revision.
- CD prepares validated changes for release, with either a human gate or automatic deployment.
- Events select when and against which revision work runs.
- Jobs contain work, while stages and dependencies express ordering and gates.
- A successful status is evidence about configured checks, not a broad guarantee.
