---
id: awsdop-l-004
exam: aws-devops-pro
exam_version: DOP-C02
objective_ids:
- awsdop-1-2
lang: en
title: Place tests where they provide fast, useful feedback
summary: Choose a test stage by cost, dependencies, and the risk it can detect.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/devops-engineer-professional-02/devops-engineer-professional-02-domain1.html
  title: 'Content Domain 1: SDLC Automation'
  checked: '2026-12-13'
  expect:
  - different types of tests
  - reasonable use of different types of tests
- url: https://docs.aws.amazon.com/codepipeline/latest/userguide/action-reference-CodeBuild.html
  title: AWS CodeBuild build and test action reference
  checked: '2026-12-13'
  expect:
  - run builds and tests as part of your pipeline
  - commands specified in the buildspec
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
A regional payment company merges application changes several times each day. Its current pipeline runs a slow end-to-end suite before every commit can merge, so developers wait while unrelated shared test accounts are reset. A production defect still escaped because the suite did not test a newly changed authorization branch. The release manager asks for a staged test plan that finds common defects early and reserves scarce environments for checks that need them.
:::

## What you need to know

### Different tests answer different questions

A pipeline is a sequence of checks and controlled transitions. Automated testing is useful when each check has a defined question and a clear result. A unit test asks whether a small piece of code behaves as intended under controlled inputs. It usually runs without deployed infrastructure, so it can execute frequently and return feedback quickly. A unit suite can verify boundary cases such as a payment limit, rejected currency, or authorization decision. It cannot prove that a deployed application can reach a real database or that the database permissions are correct.

An integration test asks whether components work together across a boundary. That boundary may be an application and a database, a service and an API, or a worker and a queue. Integration tests need representative configuration and dependencies. They can detect serialization mismatch, incorrect permissions, and protocol assumptions that unit tests do not exercise. They also need cleanup and isolation. A test that leaves records in a shared account can make later runs fail for reasons unrelated to the change.

Acceptance tests evaluate a user-visible workflow against stated behavior. A browser test that checks an authorized operator can issue a refund is an example. User-interface tests can cover critical interactions, but they tend to depend on browser state, test data, and network timing. They are more expensive to diagnose than a focused unit test. Security scans and configuration tests check other properties. A static scan can identify a known unsafe dependency before deployment, while a runtime check can verify that the deployed service rejects an unauthorized request. Neither type replaces a business behavior test.

### Match stage to feedback and risk

For a pull request, start with checks that are cheap, repeatable, and local to the changed code. Syntax checks, unit tests, and policy validation are common early checks. They let a contributor fix a narrow failure before a shared environment is allocated. Then run component integration tests when the branch is merged or when a pull request requires them. Put tests that need a deployed service later, after the build artifact exists and can be identified.

This ordering is not a rule that unit tests must always precede every other test. The useful question is whether a stage gives a decision maker timely evidence for its cost. A mandatory security check may run early if it is fast and blocks unsafe changes. A long performance test may run against a release candidate because it needs representative infrastructure. A critical smoke test may run immediately after deployment because it verifies the actual target environment. Use parallel actions only when their resource use and test data are independent.

A successful earlier stage does not make later checks redundant. A unit test can verify a retry branch with a fake dependency. An integration test can reveal that the deployed queue policy denies the worker. Acceptance tests can verify that a customer workflow remains usable. Each stage should report which revision, artifact, and environment it tested. Without that identity, a green result may refer to a different build from the one being promoted.

### Tests are pipeline controls

A CodePipeline CodeBuild action executes the commands from its buildspec in a CodeBuild container. The pipeline action can be configured as a build or test action. Input artifacts become available in that container, and output artifacts can be passed to later actions. This makes the test stage part of the release decision rather than a separate manual activity. The pipeline should stop promotion when a required test action fails.

Keep test responsibilities explicit. A build stage can compile and package the application. A test stage can run validation against the same source revision or artifact. A deployment stage should consume the artifact that passed the selected gates. If deployment rebuilds from a moving branch, it may deploy content different from what tests approved. Record the source revision and artifact identity in logs or metadata so incident responders can correlate results.

## How it works in practice

A team has a service that calculates refunds and stores them in a relational database. It adopts three checkpoints. The pull-request check runs formatting, static analysis, and isolated unit tests. The merge pipeline starts an integration stage against a disposable database, then builds a versioned package. The release pipeline deploys that package to a staging environment, invokes a small set of customer-path acceptance tests, and runs a bounded load test before production promotion.

The distinction is practical. The unit test can exercise a refund of zero, a refund equal to the original charge, and a request above the remaining balance without creating real transactions. The integration test can verify that a transaction rollback leaves no partial refund record when a simulated database error occurs. The acceptance test can verify the operator’s workflow, including the displayed confirmation and audit record. The load test can check latency and error rate under an agreed workload. Each test has a different failure signal and owner.

The test action should use the exact artifact or source revision intended for the next stage. The following simplified stage list shows the decision path:

```text
Pull request: unit tests + static checks
Merge:        integration tests + package artifact
Release:      deploy artifact to staging
Staging:      acceptance + bounded load test
Promotion:    require all release gates to pass
```

If a slow test is unstable, do not silently make it informational while leaving the release rule unchanged in documentation. Identify whether the failure comes from the application, test data, an external dependency, or environment capacity. A useful test result includes the test name, revision, timestamps, logs, and enough context to reproduce the failure. Retry policy should distinguish a known transient environment fault from a deterministic application failure. Repeated retries can hide a regression and consume build capacity.

A pull-request test should not receive production credentials merely because a later integration test needs AWS access. Use an isolated environment and grant the build role only the actions and resources required by that test. For a test that calls an AWS service, make the target account and cleanup behavior explicit. A test that creates cloud resources should have bounded scope, tagged resources, and a cleanup path even when an assertion fails. This keeps tests safe to rerun and limits the impact of faulty code.

## Comparison

| Test category | Main question | Typical stage | Main operational cost |
|---|---|---|---|
| Unit | Does a small code path behave correctly? | Pull request | Low, if dependencies are isolated |
| Integration | Do cooperating components exchange valid data? | Merge or pre-release | Test environment and cleanup |
| Acceptance or UI | Does a user workflow meet its requirement? | Staging | Browser state and realistic test data |
| Load or performance | Does the system meet a workload target? | Release candidate | Representative capacity and controlled traffic |
| Security or configuration scan | Does code or configuration violate a defined rule? | Early and pre-release | Finding triage and rule maintenance |

:::predict Evidence: A pull request has a fast unit test and a slower integration test that needs a shared test service. The unit test fails on the proposed revision. Should the pipeline still spend time provisioning the integration environment?
No. Fail at the fast unit test stage first. Run the integration test after inexpensive checks pass, and preserve its service dependency and cleanup boundary.
:::

```oca-lab
{
  "id": "awsdop-004-branch",
  "type": "branch",
  "title": "Choose the next release control",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A unit test fails before an integration stage that provisions a shared endpoint. What should the pipeline do?",
      "choices": [
        {
          "label": "Stop at the failed fast check and report the failing test.",
          "verdict": "best",
          "outcome": "The team gets an early result and avoids needless provisioning.",
          "explain": "Later checks cannot make a failing required unit test acceptable.",
          "next": "second"
        },
        {
          "label": "Continue to provision the endpoint and ignore the unit result.",
          "verdict": "avoid",
          "outcome": "The pipeline spends time while a required gate is already red.",
          "explain": "Keep required checks as gates."
        }
      ]
    },
    "second": {
      "prompt": "Unit tests pass, but the integration endpoint returns inconsistent results because test data is shared. What is the next improvement?",
      "choices": [
        {
          "label": "Isolate or reset the test data and rerun the integration check.",
          "verdict": "best",
          "outcome": "The result can be tied to a controlled test condition.",
          "explain": "Shared mutable data makes outcomes hard to interpret."
        },
        {
          "label": "Remove the integration stage because the unit tests passed.",
          "verdict": "avoid",
          "outcome": "The real endpoint contract remains unverified.",
          "explain": "The integration stage covers behavior the unit test does not."
        }
      ]
    }
  }
}
```

### Ordering checks for useful feedback

A service team changes request validation. The pipeline first runs formatting and unit tests that need no external systems. If they pass, it builds the package and runs an integration test against a controlled test endpoint. A later stage deploys to a representative environment and sends a small smoke request. This ordering makes a syntax or logic failure visible before the slower environment is reserved. The integration stage still matters because mocks cannot prove the real endpoint contract. Its result is useful only when the endpoint version, test data, and cleanup are controlled. The team records which failure each stage can detect and keeps the stages independent where possible. A green fast test is an early signal, not a substitute for checks that cover network behavior or deployment configuration.

:::warning Common pitfalls
- **Putting every test in one long gate.** Split checks by the evidence they provide and the dependencies they need.
- **Treating a unit suite as proof of integration.** Add a test at the real component boundary for critical interactions.
- **Running browser tests against shared mutable data.** Give each run isolated records or a disposable environment.
- **Promoting a newly rebuilt package.** Promote the same identifiable artifact that passed the tests.
- **Retrying every failure without classification.** Preserve clear failures and investigate flaky infrastructure separately.
- **Giving pull-request builds broad cloud permissions.** Limit test credentials and resources to the minimum required scope.
:::

:::exam-lens Exam focus
- Select unit, integration, acceptance, UI, security, and performance tests based on the risk each can detect.
- Place fast feedback near code changes and environment-dependent checks where their dependencies are available.
- Recognize that a pipeline test must evaluate the revision or artifact that will be promoted.
- Use isolated and repeatable test environments when a check creates data or infrastructure.
:::

## Summary

- A test stage is useful when it answers a defined question and returns an actionable result.
- Early checks can reduce feedback time, while integration and acceptance checks validate boundaries and workflows.
- Performance testing needs a representative workload and a controlled environment.
- Promote the same identified artifact that passed required gates.
- Limit test credentials and clean up resources created by automated checks.
