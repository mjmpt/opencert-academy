---
id: pcd-l-2.3b
exam: gcp-pcd
exam_version: "English exam guide PDF, no version number or date printed"
objective_ids: [gcp-pcd-2.3]
lang: en
title: "Run cloud integration tests as an isolated build stage"
summary: "Use Cloud Build to provision or select test resources, run integration checks with a restricted identity, and clean up reliably."
origin: ai-draft
sources:
  - url: https://cloud.google.com/build/docs/overview
    title: "Cloud Build overview"
    checked: 2026-12-19
    expect: ["build config file", "Cloud Build executes your build"]
  - url: https://cloud.google.com/build/docs/securing-builds/configure-user-specified-service-accounts
    title: "Configure a user-specified service account"
    checked: 2026-12-19
    expect: ["service account", "least privilege"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A booking service passes unit tests but fails after deployment because its service account cannot publish to the configured Pub/Sub topic. The team wants an automated test that exercises the real service boundary before release. It adds a Cloud Build integration stage using a dedicated test project, a restricted identity, unique resource names, and a cleanup step that runs even when a test fails.
:::

## What you need to know

### Integration tests exercise connected components

An integration test checks that components work together through their actual interfaces. It may create a test topic, write a message, invoke a service, and verify a database result. These tests catch client configuration, serialization, IAM, and resource naming problems that unit tests cannot establish.

Cloud Build runs steps defined in a build configuration. An integration stage can run after unit tests and before image promotion. Separate stages keep fast failures early and make the cause of a failure easier to identify. Do not mix deployment to production into a test step that processes untrusted source changes.

Use a dedicated test project or isolated resources. Avoid shared mutable fixtures that allow parallel builds to interfere. Include a build ID or random suffix in temporary resource names. Ensure the test identity has only the required permissions and cannot access production data or secrets. A build configuration is executable code, so changes to it require review.

### Manage the test environment deliberately

Integration tests need predictable prerequisites. Decide whether the build creates resources, uses a controlled shared test environment, or runs local emulators. If it creates resources, use a cleanup process with clear ownership and labels. Test cleanup on both success and failure. A test that leaves subscriptions, databases, or buckets behind can incur cost or create a later false result.

Use synthetic data and separate project IDs from production. If a cloud resource charges by usage, set budgets or quotas and keep the test bounded. Avoid deploying publicly accessible test endpoints unless the test requires it. If external callbacks are involved, restrict ingress and use a temporary URL or allowlisted caller identity.

### Build identity and runtime identity can differ

The Cloud Build identity runs build steps and manages test resources. The application service account represents the deployed application. These identities may need different permissions. A test can validate runtime permissions by deploying a test instance with the runtime identity and making a request. Granting the build identity application data access can weaken the separation between release tooling and runtime behavior.

Use a user-specified Cloud Build service account when the organization needs precise control. Grant only the roles needed to build, access the test project, and publish artifacts. The build service account should not be a project owner. Review the identity and access grants when the test project or service configuration changes.

| Integration pattern | Benefit | Cost or limitation |
|---|---|---|
| Local emulator in Cloud Build | Fast and isolated, no cloud resource cleanup | Does not validate real IAM and all managed behavior |
| Dedicated test project | Exercises actual service configuration | Requires resource lifecycle and project controls |
| Shared test resources | Less setup time | Parallel builds can collide and contaminate results |
| Temporary deployed service | Checks runtime identity and deployment path | Adds build time, cost, and cleanup complexity |

## How it works in practice

The pipeline first runs unit tests. Next it deploys a test service in a nonproduction project using the same runtime service account pattern as production but with access only to test resources. The integration step publishes a synthetic event, calls the service, and verifies the expected result. The test names resources with the build identifier and removes them in a final cleanup step.

```yaml
steps:
  - name: "python:3.12"
    entrypoint: "bash"
    args: ["-c", "pytest -m unit"]
  - name: "gcr.io/cloud-builders/gcloud"
    args: ["builds", "submit", "--config=cloudbuild-integration.yaml"]
  - name: "gcr.io/cloud-builders/gcloud"
    args: ["run", "services", "describe", "booking-test", "--region=us-central1"]
```

The excerpt illustrates a pipeline shape, not a complete nested Cloud Build configuration. In practice, each step should have a clear exit status and the integration configuration should specify the correct test project, region, and service identity. Do not treat a `describe` command as an integration assertion; the test must call the service and verify behavior.

The pipeline stores sanitized test logs and reports the resource names. If a test fails, the cleanup step still removes temporary resources. A scheduled janitor job can remove leftovers tagged with expired build IDs, but it should not delete resources it cannot confidently identify as test-owned. The team monitors test project costs and resource counts.

Keep integration tests narrow enough to diagnose. A test that creates a topic, writes a message, invokes a service, reads a database row, and sends an email may fail for several unrelated reasons. Split independent boundaries into clear stages and keep one end-to-end flow for the main customer workflow. The test report should identify the failing component and preserve the request ID or resource name needed for follow-up.

Store test results with the commit and build identifier so a reviewer can tell which source revision passed. If a cloud integration test is flaky, record whether failure came from the application, service quota, shared infrastructure, or cleanup. Do not retry the entire test stage without capturing the first failure. Repeated retries can hide a real intermittent defect and make the pipeline look healthier than the application.

The team should schedule periodic cleanup audits in addition to per-run cleanup. It checks for resources labeled with expired test IDs and removes only those created by the test pipeline. A test project budget alert provides an additional signal if cleanup fails. These controls keep integration coverage useful without turning test infrastructure into an unmanaged production estate.

### Resolve the competing evidence

A connected test receives a publish acknowledgment, but its subscriber assertion times out. A handler defect, stale subscription configuration, and delivery identity failure are plausible. Verify the subscription, identity permissions, deployed revision, publish acknowledgment, and delivery logs. A successful publish proves acceptance by the publishing API, not consumer processing. Avoid broadening project permissions first, since that can conceal a mistaken identity binding. Use disposable test resources and bounded cleanup. Retain logs that distinguish environment setup from application behavior.

Integration evidence should identify the project, resource names, test identity, and time window. Remove temporary resources only after collecting the logs needed to explain a failure. Repeatedly retrying a broken setup can obscure the first useful error.

:::warning Common pitfalls
- **Running tests against production resources.** Use an isolated test project and synthetic data.
- **Sharing one mutable topic across concurrent builds.** Isolate names by build or use a clean emulator.
- **Giving Cloud Build broad project roles.** Use a dedicated least-privilege identity.
- **Testing only resource creation.** Exercise the real request and assert its result.
- **Skipping cleanup after failure.** Use cleanup logic and a bounded janitor process.
- **Using the build identity as the application identity.** Test the runtime account separately.
:::

:::predict A publish succeeds but the consumer assertion times out. Does that prove the handler is defective?
No. Check subscription wiring, delivery identity and logs before isolating handler behavior.
:::

:::exam-lens Exam focus
- Explain what integration tests verify beyond unit tests.
- Order unit and integration stages in Cloud Build.
- Select between emulators and real cloud test resources.
- Apply least privilege to build and runtime identities.
- Isolate test data and clean up resources reliably.
:::

## Summary

- Integration tests validate actual component boundaries and cloud configuration.
- Cloud Build can run tests as a repeatable pipeline stage.
- Isolate resources and synthetic data from production.
- Use separate, least-privilege build and runtime identities.
- Cleanup should run after both successful and failed test attempts.
