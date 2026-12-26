---
id: awsdop-l-006
exam: aws-devops-pro
exam_version: DOP-C02
objective_ids:
- awsdop-1-2
lang: en
title: Make test gates reliable under load and failure
summary: Use exit status, bounded scale tests, and least-privilege AWS test integrations.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/devops-engineer-professional-02/devops-engineer-professional-02-domain1.html
  title: 'Content Domain 1: SDLC Automation'
  checked: '2026-12-13'
  expect:
  - running load/stress tests
  - measuring application health based on application exit codes
  - invoking AWS services in a pipeline for testing
- url: https://docs.aws.amazon.com/codepipeline/latest/userguide/action-reference-CodeBuild.html
  title: AWS CodeBuild build and test action reference
  checked: '2026-12-13'
  expect:
  - run builds and tests as part of your pipeline
  - strongly discourage the use of environment variables to store sensitive values
- url: https://docs.aws.amazon.com/codebuild/latest/userguide/build-spec-ref.html
  title: Build specification reference for CodeBuild
  checked: '2026-12-13'
  expect:
  - strongly discourage the storing of sensitive values
  - secrets-manager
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
A logistics company deploys a routing service to several AWS accounts. Unit tests pass, but the service fails under the first seasonal traffic spike because a downstream queue policy is wrong. The team adds a staging test that invokes AWS APIs and a bounded load test, but its first version uses a broad role and reports success even when a shell pipeline masks the test process exit code. The release owner needs a safe gate that measures the right behavior and fails closed on required checks.
:::

## What you need to know

### Exit status is an operational signal

A test stage needs a machine-readable pass or fail signal. CodeBuild executes commands from the buildspec, and pipeline automation uses the build result to decide whether downstream actions can proceed. A test runner should return a failing exit code when a required assertion fails. Shell wrappers can accidentally change that result. For example, a command that captures only the final command in a pipeline may return the status of a log formatter rather than the test process. A script may also catch an error, print a warning, and exit zero. Either case creates a green status that does not represent test health.

Check the complete command path, not only the test framework. In a controlled branch, force one assertion to fail and observe the CodeBuild and CodePipeline result. If the action remains successful, inspect shell behavior, command chaining, and wrapper logic. Keep report upload and cleanup steps separate from the required test outcome. Diagnostic collection is useful, but a diagnostic command must not overwrite the failure status that should block promotion.

### Load and stress tests need controlled boundaries

A load test applies a defined workload and observes behavior such as response time, throughput, and errors. A stress test pushes beyond an expected operating range to learn how the system behaves when capacity is constrained. Performance benchmarking compares a measured result against a baseline or target. Application testing at scale can expose queue backlogs, retry storms, connection limits, or resource contention that small functional tests do not reveal.

These checks should use a controlled environment and an agreed workload. Document request rate, duration, data shape, and pass thresholds before running the test. Do not point an uncontrolled load generator at a production endpoint. If the staging environment differs greatly from production, treat the result as directional evidence rather than a direct capacity guarantee. Scaling a test also increases cost and can create writes, notifications, or downstream work. Set a stop condition and monitor the systems that receive the traffic.

A performance gate should measure service health rather than merely the load generator’s completion. A client can send the planned requests while the application accumulates errors or latency. Capture both the client-side result and relevant service signals. Decide which thresholds block release and which results are diagnostic. A target that changes with each run is not an effective gate.

### Invoking AWS services from tests

Some tests need to invoke AWS services to check integration behavior. A test might publish a message to a test queue, verify that a worker processes it, and inspect a result in a test data store. The pipeline action can pass artifacts into CodeBuild, and the buildspec commands execute within its container. The test environment therefore needs a defined identity, network path, and resource scope.

Use a dedicated build service role with only the permissions required for the test. Separate test resources from production resources and make cleanup idempotent. Scope resource access to the intended account, region, and resource names where possible. Avoid using long-lived access keys embedded in source or plain-text environment variables. AWS documentation for the CodePipeline CodeBuild action discourages environment variables for sensitive values and identifies Secrets Manager or Parameter Store variable types for stored values. The buildspec reference similarly documents secrets-manager and parameter-store mappings and warns that transformed secret values may not be masked in logs.

Do not assume masking makes a secret safe to print. A secret that is encoded or combined with other output may no longer match the exact stored string and can appear in logs. Prefer tests that do not need production secrets. If a credential is necessary, retrieve it through the documented secret mechanism, grant access only to the appropriate build role, and keep it out of command arguments and diagnostic output.

### Keep the gate proportional to the release risk

A pipeline should provide early checks and later high-fidelity checks. The cost of a late integration test can be justified when it validates a boundary that cheaper checks cannot. But running every expensive load test for every documentation edit wastes capacity and lengthens feedback. Use change scope or pipeline purpose to select appropriate checks while preserving required release controls. Do not let a path filter bypass a critical test when the changed component affects the dependency under test.

## How it works in practice

The logistics team tests a routing worker using a dedicated queue and test database in a nonproduction account. The build role can send and receive messages on that queue and write to the designated test table. It cannot read production records or change production routing configuration. Each execution tags created resources with a run identifier, and a cleanup step deletes only resources carrying that identifier.

The integration test submits a known route request, waits within a bounded interval for the expected worker result, and checks that the result matches the fixture. The test command returns nonzero on timeout, assertion failure, or service error. The load test runs separately against staging with a fixed request profile and a documented error and latency threshold. If the threshold is breached, the release action fails and promotion does not proceed.

A buildspec can make the required checks visible as explicit commands:

```yaml
version: 0.2
phases:
  build:
    commands:
      - ./ci/unit-tests.sh
      - ./ci/aws-integration-tests.sh
      - ./ci/check-test-exit-status.sh
```

The script names above represent repository-owned scripts, not AWS commands. Their contract should be documented: nonzero means a required check failed. If the shell captures a command’s output, preserve the original status before running formatters or cleanup. Then test the failure path deliberately. Confirm that CodeBuild marks the build failed and CodePipeline prevents the next promotion action from running.

Before enabling the AWS integration test, validate its identity and target configuration. Make the account and region visible in nonsecret logs, and fail if either differs from the intended test environment. Keep secret values out of the log. Exercise a cleanup path after intentionally failing an assertion, then verify that it cannot delete resources from another execution. For load testing, use a small initial workload to validate instrumentation before increasing traffic to the agreed profile.

Record the source revision, artifact, environment, workload, and result so operations can compare later incidents with the tested release. If a critical test is skipped, document the reason and approved alternative control.

## Comparison

| Check | Signal to inspect | Safe operating control |
|---|---|---|
| Unit test | Assertion result and process exit code | Isolated inputs and deterministic fixtures |
| AWS integration test | API result and end-to-end application behavior | Dedicated role and nonproduction resources |
| Load test | Latency, throughput, and error behavior | Fixed workload, thresholds, and stop condition |
| Security scan | Finding status against defined policy | Versioned rules and review of exceptions |
| Cleanup | Resources remaining after a run | Unique run tags and narrowly scoped deletion |

### A bounded service test

A team validates a new queue consumer in a dedicated staging account. The test plan sets a fixed duration, a target message rate, and an agreed stop condition. The CodeBuild role can publish only to the test queue and read the metrics required for the run. The script compares observed processing time and error counts with the acceptance limits, then returns a nonzero exit status if either limit is exceeded or the data is incomplete. Operators confirm the test stopped at the planned boundary and that the staging queue drained before another run. This produces a clear gate result while protecting shared services from unbounded traffic. If a metric is missing, the test reports an inconclusive failure rather than treating missing data as a healthy service. The run record includes the configuration and observed values needed to reproduce the check safely.

:::predict Evidence: A load test in the shared staging account is generating traffic beyond its approved window, and the test process still exits with status zero. Should the pipeline mark the gate healthy?
No. Stop within the approved bounds, verify the expected load and service health signals, and return a failing status when the test cannot establish its acceptance criteria.
:::

:::warning Common pitfalls
- **Trusting a green build without testing failure behavior.** Force a controlled failing assertion and verify the pipeline blocks promotion.
- **Masking the test exit code in a wrapper.** Preserve and return the test process status after diagnostics.
- **Running load tests against production without controls.** Use a controlled target, workload, threshold, and stop condition.
- **Giving an integration test an administrator role.** Scope the role to dedicated nonproduction resources.
- **Printing secrets because logs claim to mask them.** Keep secret values out of command output and avoid transformed values in logs.
- **Sharing mutable test resources across concurrent executions.** Use unique run identifiers and isolated fixtures.
:::

:::exam-lens Exam focus
- Explain how application exit codes affect pipeline test health and promotion.
- Choose an appropriate place for load, stress, benchmarking, and application-at-scale tests.
- Identify the controls needed when tests invoke AWS services.
- Recognize why plaintext credentials and broad build roles are poor test designs.
- Distinguish a real service health result from a test generator’s successful completion.
:::

## Summary

- Required tests must return a failure signal that the pipeline honors.
- Load and stress testing need a defined workload, thresholds, and safe target.
- AWS integration tests should use dedicated identities and nonproduction resources.
- Keep secrets out of source, plaintext variables, and logs.
- Record revision, artifact, environment, and test result so release evidence is actionable.
