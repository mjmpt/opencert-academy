---
id: dbmlp-l-2.2
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids: [dbmlp-2.2]
lang: en
title: Test ML functions and integrated pipelines
summary: Place unit and integration tests at appropriate stages and exercise the complete path from feature creation to inference.
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/machine-learning/mlops/mlops-workflow
    title: MLOps workflows on Databricks
    checked: '2026-12-19'
    expect: ["unit and integration tests", "feature engineering, model training, inference, and monitoring"]
  - url: https://docs.databricks.com/aws/en/machine-learning/mlops/mlops-stacks
    title: "MLOps Stacks: model development process as code"
    checked: '2026-12-19'
    expect: ["unit tests and integration tests", "isolated staging Databricks workspace"]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Scenario
A logistics company changes the feature transformation used by its delivery-delay model. The notebook runs successfully on a sample, but the team has no checks for missing values, training data shape, endpoint input compatibility, or scheduled job behavior. A later production run could fail after reading a full daily batch. The ML engineer must add tests that catch local logic errors quickly and integration checks that cover the system boundaries before release.
:::

## What you need to know

### Unit tests isolate a function or small component

A unit test checks one small piece of code against known inputs and expected outputs. An ML pipeline may have testable functions for parsing dates, calculating a feature, validating a schema, choosing a threshold, or formatting a prediction response. Unit tests should be quick and deterministic. They should not depend on production data, a live endpoint, or a full cluster when a small fixture is enough.

Test normal cases and edge cases that matter to the function's contract. A date feature can be tested at a month boundary. A categorical encoder can be tested with a previously unseen category. A threshold function can be tested just below, exactly at, and just above its boundary. A schema validator can be tested with a missing required column. These cases are more useful than repeating many ordinary inputs that exercise the same branch.

Keep production logic in functions that can be imported and tested. If every transformation is embedded in a long notebook cell, tests must either execute the entire notebook or duplicate its code. Modular functions reduce that coupling. A notebook can call the same package functions used by jobs, while tests import them directly. The module and notebook should use the same dependency versions as the deployed task.

### Integration tests exercise component boundaries

An integration test checks that components work together. An ML system can include feature engineering, training, model evaluation, model registration, deployment, inference, and monitoring. The test should cover the components affected by a change and the interfaces between them. A feature transformation change may require checking the produced schema and the model's training input. A model hyperparameter change may require training, evaluation, and deployment checks while leaving an unchanged source feature pipeline untouched.

Integration testing requires a realistic environment but not necessarily production volume for every run. A staging workspace can test governed table access, job configuration, model registration, and an endpoint using small or representative data. A temporary endpoint can validate request and response shape. Full scale load testing may be necessary when the change affects serving capacity or latency. Choose fidelity based on failure impact, cost, and the behavior being tested.

Use the test environment to discover permission and configuration problems before production. A unit test cannot prove that a service principal can read a Unity Catalog table or deploy an endpoint. An integration test with the intended deployment identity can exercise those permissions. Keep test outputs isolated in a staging catalog or temporary location so test cleanup does not affect production assets.

### Put tests in the right lifecycle stage

Developers can run fast unit tests while changing code and again in continuous integration when they open a pull request. Integration tests run after the relevant project resources can be deployed to a test environment. Staging should resemble production in important ways, such as runtime, dependency versions, data access pattern, and endpoint configuration. Exact parity may be too costly, so document which behavior the test does and does not cover.

Production monitoring is not a replacement for pre-release tests. Production checks observe real behavior and can reveal changes in data or workload that tests did not anticipate. The release gate should still catch known regressions before release. Conversely, tests cannot guarantee that production data will remain stable. Keep monitoring and alerting after deployment.

Choose tests according to change impact. A change to a feature definition can affect historical training and online serving. A change to a model parameter can affect evaluation and rollout decisions. A change to an endpoint request schema can affect client integration. A change to dashboard formatting may not require a retraining run. This impact map avoids both skipping relevant checks and rebuilding every expensive component unnecessarily.

| Test type | Typical target | Suitable place | Main limitation |
|---|---|---|---|
| Unit | One function or transformation | Developer workflow and pull-request CI | Does not prove workspace permissions or service integration |
| Integration | Connected pipeline components | Isolated staging environment | May use reduced data or traffic |
| End-to-end smoke | Deployed model request and response | Staging after deployment | Small request count does not establish capacity |
| Load | Throughput, latency, and error behavior under load | Dedicated test window or staging environment | Can incur cost and disturb shared test resources |
| Production monitoring | Real data, endpoint, and quality trends | Production | Detects behavior after exposure has begun |

### Make assertions observable and actionable

A useful test has a clear expectation and failure message. For feature output, assert required columns and types, row counts, null behavior, and key uniqueness. For model evaluation, assert that the metric is present and computed from the intended label and prediction columns. A threshold should reflect an agreed release criterion, not an arbitrary number added to silence failures. For deployment, verify endpoint readiness and a representative request, then inspect the returned schema and values.

Keep test fixtures small and synthetic when they can expose the behavior without sensitive information. If data realism matters, select an approved staging dataset and limit access. Use fixed seeds or deterministic inputs for tests that depend on randomized operations. When exact numeric equality is inappropriate, assert a documented tolerance. Avoid asserting incidental details such as autogenerated IDs unless those details are part of the interface.

Capture the code revision, environment, test result, and relevant model version. When a pipeline fails, the team should know which stage failed and what was expected. A single “pipeline passed” record is less useful than stage-level results that identify whether feature computation, model evaluation, deployment, or inference failed.

## How it works in practice

The logistics team separates feature logic into a Python package. Unit tests use small records with fixed event timestamps to verify a rolling delivery-delay feature, including an empty history and a late event. The model function tests verify that it rejects a missing required input column and returns a prediction column with the expected type. These checks run in local development and in pull-request CI.

After the code passes unit tests, the CI workflow deploys a test target into an isolated staging workspace. A small integration job reads a staging feature table, builds a training set, fits a reduced candidate, evaluates it on held-out rows, and logs the candidate to a staging catalog. It then deploys a temporary endpoint and sends a valid request and an invalid request. The test verifies successful prediction for the valid case and a clear error for the invalid case.

```python
def test_delay_bucket_handles_missing_history():
    row = {"prior_delay_minutes": None}
    assert make_delay_bucket(row) == "no_history"


def test_prediction_input_contract_rejects_missing_column():
    with pytest.raises(ValueError, match="customer_id"):
        validate_inference_frame(pd.DataFrame({"order_id": [17]}))
```

The integration test writes only to the staging catalog and runs under the same service principal configured for the release workflow. The test report includes the Git revision, runtime configuration, model URI, evaluation metrics, endpoint name, and request results. If the feature transformation changes, the team runs the feature and downstream training checks. If only a documentation typo changes, it does not retrain the model. The test plan is tied to dependency impact rather than a blanket rebuild.

Before production, the release process checks the complete staging report and verifies that the approved model artifact or production training job is the one being promoted. After deployment, monitoring checks data quality, model behavior, endpoint errors, and latency. If those signals move outside agreed bounds, operations can pause rollout or trigger a controlled rollback while preserving test and deployment evidence.

:::predict A unit test confirms that `normalize_features` handles null values, while staging rejects a request because the endpoint cannot resolve the feature key. Which test boundary is missing?
Add an integration or endpoint test that runs the request through the configured feature lookup and model signature in an isolated staging environment. Preserve the unit test, but do not use it as evidence that identity, permissions, schema, and serving components work together.
:::

### Case review: test the failure at its boundary

The null-handling unit test gives useful evidence about one deterministic function. The staging failure concerns a different boundary: a request key must be accepted, the serving identity must be authorized to perform the lookup, the feature result must match the model signature, and the endpoint must serialize the response. Build a synthetic fixture with a known key and expected feature values, then exercise that chain in staging. Capture the model URI, schema, serving identity, and response fields so the failure can be localized.

If the integration test fails, split the evidence into stages. Confirm the feature row exists under the exact normalized key; then check whether the serving principal can read it; then compare feature names and types with the logged model signature. Keep the fixture isolated from production tables and use a test endpoint or controlled staging resource. A passing integration test does not establish model quality, so retain separate evaluation gates and production monitoring. Likewise, a model-quality result cannot prove that a deployed endpoint can resolve a feature. Each test should state its boundary, expected result, and observable evidence so a green status has a precise meaning.

:::warning Common pitfalls
- **Writing only notebook-level tests.** Extract reusable logic into importable functions and test those functions directly.
- **Using unit tests to claim a service integration works.** Exercise workspace permissions, table access, model registration, and endpoints in staging.
- **Using production tables as test scratch space.** Keep integration outputs isolated and use approved test data.
- **Testing only the happy path.** Include missing, malformed, boundary, duplicate, and late-arriving inputs where relevant.
- **Re-running every expensive stage for every change.** Map each change to affected components and test their dependencies.
- **Treating a green test as proof of production quality.** Keep post-deployment monitoring for live data, model, and endpoint behavior.
:::

:::exam-lens Exam focus
- Distinguish a fast isolated unit test from a multi-component integration test.
- Place unit and integration tests in an appropriate CI and staging flow.
- Design tests that cover feature engineering, training, evaluation, deployment, and inference boundaries.
- Select staging fidelity based on the risk and behavior under test.
- Use explicit assertions and test evidence to support release decisions.
:::

## Summary

- Unit tests check small, deterministic functions with known inputs and expected outputs.
- Integration tests validate interactions among data, feature, model, deployment, and inference components.
- Staging should reproduce the production behaviors that matter while keeping test assets isolated.
- The tests that run should match the components affected by a code or configuration change.
- Test logs should identify the revision, environment, model, expected behavior, and outcome.
- Production monitoring remains necessary after a release because real data and traffic continue to change.
