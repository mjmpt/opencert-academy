---
id: dbmlp-l-2.2b
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids: [dbmlp-2.2]
lang: en
title: Test feature, model, and serving interfaces together
summary: Add contract tests and staging integration checks for schemas, feature lookup, model signatures, and prediction endpoints.
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/machine-learning/mlops/mlops-workflow
    title: MLOps workflows on Databricks
    checked: '2026-12-19'
    expect: [Integration tests run all pipelines, temporary endpoint]
  - url: https://docs.databricks.com/aws/en/machine-learning/model-serving/model-serving-pre-deployment-validation
    title: Validate a model before deploying it to Model Serving
    checked: '2026-12-19'
    expect: [clean environment, sample request]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Scenario
A health analytics team changed a feature transformation and the custom model wrapper in the same pull request. Unit tests for the transformation pass, but the staging endpoint rejects requests because a column name and type differ from the model signature. The release engineer needs tests that detect this contract failure before production traffic is affected.
:::

## What you need to know

### Match the test to the boundary

Unit tests check small, isolated functions. They are fast and can cover edge cases such as nulls, invalid categories, empty input, and threshold calculations. A unit test should state its input and expected output. It should not depend on a live production table, endpoint, or shared mutable environment. If the transformation is deterministic, a small fixture can make a schema or business-rule regression easy to detect.

Integration tests check that components work together. An ML pipeline may connect feature computation, training, model logging, inference, monitoring, and serving. A unit test can prove that a feature function returns the expected value for one row, but it does not prove that the registered feature lookup can resolve an entity key or that a model endpoint accepts its request schema.

End-to-end tests exercise a workflow through its deployed interfaces. These tests are slower and may require a temporary endpoint, catalog permissions, compute startup, and representative data. Run them in staging with isolated assets. Decide which stages can use a small dataset or fewer training iterations to reduce cost without omitting the integration boundary that caused prior failures.

### Test data and schema contracts

Schema tests should assert required columns, types, nullability where relevant, and stable output names. A feature pipeline can return all expected values but still break downstream code by renaming a column or changing `DOUBLE` to `STRING`. Use fixtures that represent valid data and likely invalid data. Include duplicate keys, missing values, unexpected categories, timestamp boundaries, and a group with few observations when these cases can affect the model path.

Do not make tests depend on exact row order unless the operation promises that order. Distributed transformations do not necessarily preserve ordering. Instead, compare keyed records, aggregates, sorted output where needed, or set equality. For floating-point results, use a tolerance justified by the numerical operation rather than a brittle exact comparison.

Feature lookups need contract checks too. A test should provide the entity keys and timestamps used by the training set or inference request. Verify the selected feature values against known source records. Include a case where the latest source value occurs after the observation timestamp, so a regression that leaks future information is detected. For online lookup, test an existing key and a missing key under the documented fallback or failure behavior.

### Validate the model package before endpoint creation

The serving environment is not necessarily the same Python environment as the training notebook. A clean-environment validation catches missing packages, package conflicts, model deserialization failures, and request payloads that do not match model inputs. The model signature describes the inputs and outputs the model expects. If a request omits a required field, changes its type, or uses the wrong format, a serving request can fail even though a local notebook prediction worked.

Create a sample request from the model’s recorded signature or input example. Test both a normal request and boundary cases that matter to the service, such as a minimum value, a null if supported, or an unknown category. Keep request examples synthetic or approved. Do not include production personal data in a test artifact without a documented need and access policy.

An endpoint integration test should inspect the response shape and expected data type, not only a successful HTTP status. A service can return a response while the wrong model version or output field is used. Record the endpoint configuration and model version tested. If a later deployment changes the model version, compute, package environment, or input schema, run the relevant integration checks again.

### Make CI failures actionable

Organize tests so fast unit checks run on each pull request, then integration checks use staging resources. A failed unit test should block the change. Integration results should be attached to the pull request or release record. Clean up temporary endpoints and tables after a run, while retaining logs and concise evidence. If a test fails because an external service is unavailable, report the dependency failure separately from a code assertion failure.

Tests should be repeatable. Pin or record relevant library versions, use fixed seeds where supported, and isolate temporary paths. When tests interact with shared tables, use a dedicated test schema and cleanup policy. Do not run destructive integration tests against production assets. Reuse a staging catalog only if test jobs cannot interfere with one another or leave ambiguous records behind.

| Test layer | Example assertion | Typical cost |
|---|---|---|
| Unit | Transformation returns expected schema and values | Low |
| Contract | Feature keys, model signature, and request fields agree | Low to medium |
| Integration | Feature, training, inference, and monitoring pipeline connect | Medium |
| Endpoint | Temporary serving endpoint accepts request and returns expected response shape | Medium to high |

## How it works in practice

The health team adds three checks. First, a unit test validates the changed normalization function using normal, null, and out-of-range values. Second, a contract test compares the transformed DataFrame schema with the model signature. Third, staging loads the model in a clean environment and sends a synthetic request to a temporary endpoint.

```python
def test_request_columns_match_signature(signature, request):
    expected = [field.name for field in signature.inputs]
    actual = list(request.keys())
    assert actual == expected

def test_normalization_handles_null():
    result = normalize_features(make_fixture(value=None))
    assert result.schema["normalized_value"].dataType.simpleString() == "double"
    assert result.count() == 1
```

The endpoint test records the model version, request schema, response status, and response fields. It compares prediction types and checks the expected number of rows. The team does not require the exact prediction of a nondeterministic model unless it fixes model state and runtime. It does require the endpoint to serve the tested artifact and return a compatible response.

:::predict The package test passes with a local fixture, but staging returns a response whose prediction field is absent for a request with a null feature. Which evidence should the team capture before changing the model?
Capture the tested model version, request and response schemas, feature lookup result, endpoint status, and runtime package details. Reproduce the null case with synthetic input in staging to distinguish input-contract, lookup, deserialization, and response-shape failures.
:::

### Case review: keep test evidence tied to the served contract

A local package test can show that a model loads and produces a result for a fixture. It does not show that the endpoint receives the same schema, resolves the same feature keys, or serializes the result as the consumer expects. Record the version and model URI used by the endpoint, the request fields and types, and the response fields and types. Use one synthetic request that exercises the null feature and one ordinary request as a comparison. This gives the reviewer an observable boundary without exposing personal data.

When a response field is missing, inspect the complete path rather than making an immediate model change. Confirm the feature lookup and fallback behavior, then check whether the input passed validation and whether the model package loaded the expected dependencies. Finally, compare the raw prediction object with the endpoint response shape. An integration test can assert key presence, type, and row count while avoiding exact output assertions for nondeterministic inference. Store the report with the tested version and environment. Clean up temporary staging resources after the check. This evidence makes failures actionable and prevents a passing notebook or local test from being mistaken for proof of endpoint readiness.

```oca-lab
{
  "id": "dbmlp-22b-serving-test-boundary",
  "type": "branch",
  "title": "Test the full serving boundary with synthetic evidence",
  "start": "load",
  "nodes": {
    "load": {
      "prompt": "A package test loads the model with a local fixture. In staging, a synthetic request with a null feature returns no prediction field. Which test should be added first?",
      "choices": [
        {
          "label": "Add an isolated endpoint test that records request schema, lookup result, response schema, and model version.",
          "verdict": "best",
          "outcome": "The failure is exercised across the serving boundary with evidence tied to the tested artifact.",
          "explain": "The local package test cannot cover endpoint lookup or serialization.",
          "next": "request"
        },
        {
          "label": "Repeat the package load test with a larger local fixture.",
          "verdict": "avoid",
          "outcome": "The same local boundary is tested again while the staging failure remains unexplained.",
          "explain": "A larger fixture does not exercise feature lookup or the endpoint response path."
        }
      ]
    },
    "request": {
      "prompt": "The endpoint test shows the feature lookup returned no row for the supplied key, while the model package loaded successfully. What should the team check next?",
      "choices": [
        {
          "label": "Change the model output field to a default value without recording a lookup miss.",
          "verdict": "avoid",
          "outcome": "The response could hide a key or freshness failure from monitoring.",
          "explain": "A fallback needs an explicit contract and observable use."
        },
        {
          "label": "Verify key normalization, staging feature-row presence, and the serving identity’s read access using synthetic data.",
          "verdict": "best",
          "outcome": "The team can distinguish a malformed key, absent test row, and authorization issue.",
          "explain": "These checks target the observed missing lookup and keep production data out of the test."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Treating passing unit tests as an end-to-end guarantee.** Add integration checks at feature and serving boundaries.
- **Testing only the happy path.** Include nulls, schema changes, missing keys, and boundary values.
- **Comparing unordered distributed output by row position.** Join by stable keys or compare sorted results.
- **Using the training notebook environment as the serving test.** Validate in a clean model environment.
- **Sending real personal data in request fixtures.** Use synthetic or approved test data.
- **Letting tests share production tables or endpoints.** Use isolated staging resources and cleanup.
:::

:::exam-lens Exam focus
- Distinguish unit, contract, integration, and endpoint tests.
- Choose representative fixtures for feature and inference edge cases.
- Validate schemas, feature lookup keys, model signatures, and response shape.
- Use a clean environment to detect package and deserialization issues.
- Design staging tests that catch integration failures without exposing production resources.
:::

## Summary

- Unit tests validate isolated functions; integration tests validate connected pipeline components.
- Test schemas and feature keys as explicit contracts.
- A model’s signature and package environment are part of serving readiness.
- Staging endpoint tests should use synthetic requests and record the tested version.
- Keep test data isolated, failures actionable, and temporary resources cleaned up.
