---
id: dbmlp-l-2.2c
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids: [dbmlp-2.2]
lang: en
title: Test ML pipeline boundaries and failure behavior
summary: Verify schemas, missing data, and failure handling at pipeline boundaries before an ML workflow reaches production.
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/machine-learning/mlops/mlops-workflow
    title: MLOps workflow
    checked: '2026-12-19'
    expect: [unit tests, integration tests]
  - url: https://docs.databricks.com/aws/en/machine-learning/model-serving/model-serving-pre-deployment-validation
    title: Model Serving pre-deployment validation
    checked: '2026-12-19'
    expect: [validation, endpoint]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

## Scenario

A health analytics group has unit tests for its model function, but a production scoring job fails after an upstream team renames a column. The model still passes a notebook test because that test uses a cached DataFrame. The ML engineer adds boundary tests that verify incoming schema, feature construction, prediction output, and failure behavior with the same interfaces used by the scheduled pipeline.

## What you need to know

### A boundary is where one component hands data to another

ML workflows combine ingestion, feature computation, model scoring, and output writing. Each handoff has an input contract. That contract includes required columns, data types, null semantics, key uniqueness, timestamp meaning, and expected output. A test that checks only the model's mathematical function can miss an incompatibility at the handoff.

Unit tests isolate a small function and check behavior on controlled inputs. They are fast and should cover ordinary values, edge conditions, and invalid inputs. A feature transformation unit test can verify that a missing category maps correctly or that a timestamp is interpreted in the expected zone. A prediction unit test can verify output dimensions and a known fixture. Keep fixtures small and synthetic where possible.

Integration tests run connected components together. They can test that a feature pipeline produces columns accepted by the model, that the saved model loads, and that the output writer receives the expected schema. They are slower than unit tests, so use them to cover realistic component boundaries rather than duplicating every unit case. An end-to-end test can validate a representative path through the complete workflow.

### Test contracts and failure modes

Schema tests should catch missing, extra, or incompatible fields according to the intended interface. Decide whether an extra field is allowed or should fail. Explicitly handle nullable values. If an input column becomes a string where a number is expected, do not rely on implicit casting unless that behavior is deliberate and tested. A silent cast can change values or hide an upstream regression.

Data quality checks should include key constraints and time semantics. For point-in-time features, test that the selected feature value is available at the prediction timestamp. For a batch scoring pipeline, verify that each entity has the expected number of outputs and that duplicate keys do not multiply records unexpectedly. If late-arriving rows are valid, define how the pipeline updates its output.

Failure tests are part of the interface. Check that invalid data produces a useful error and that a transient service failure does not silently produce a placeholder prediction. Test retry boundaries, duplicate processing, and idempotent output where applicable. A pipeline should not mark an incomplete output as a successful complete batch. Record enough context to identify the failed stage without logging secrets or unnecessary personal data.

### Separate test layers by what they prove

Static checks and unit tests can catch errors before cluster execution. Integration tests validate the saved model and dependent feature logic in a representative environment. Serving pre-deployment validation examines deployment readiness for a serving configuration. None of these alone proves that production data is valid or that the model achieves business outcomes. Production monitoring remains necessary.

Use the same code and artifact that will be released. If tests run against a notebook copy while deployment loads a registered model version, there is a gap. Record the model version, dependency environment, feature version, and test fixture or dataset snapshot. Reproducibility helps determine whether a later result changed because of code, data, environment, or model artifact.

| Test layer | Example assertion | What it does not prove |
|---|---|---|
| Unit | Transformation returns expected value for a fixture | Other components call it correctly |
| Integration | Feature output loads into saved model with expected schema | Production distribution is healthy |
| End to end | Workflow writes one valid result per input key | Long-term business quality |
| Pre-deployment | Serving configuration passes readiness checks | Predictions are accurate for users |
| Monitoring | Production metrics remain within expectations | Every rare failure was detected |

## How it works in practice

The engineer starts with the production pipeline's input schema and writes tests at the transformation boundary. A fixture includes a typical entity, a missing optional field, a null value, a previously unseen category, and a timestamp near a feature update. The tests state expected behavior for each case. The team adds an integration test that loads the logged model, passes the feature output, and checks prediction count, schema, and finite values.

```python
def test_scoring_contract(scoring_fn, feature_rows):
    result = scoring_fn(feature_rows)
    assert len(result) == len(feature_rows)
    assert "risk_score" in result.columns
    assert result["risk_score"].notna().all()

def test_missing_required_column_fails(scoring_fn, feature_rows):
    broken = feature_rows.drop(columns=["income"])
    try:
        scoring_fn(broken)
    except ValueError as exc:
        assert "income" in str(exc)
    else:
        raise AssertionError("Expected a schema error")
```

The test code is illustrative and should match the project's framework and model signature. The important behavior is that a missing required field fails clearly, rather than producing a plausible but invalid score. The engineer runs unit tests for every change and a smaller integration suite on the exact artifact proposed for deployment.

The workflow records test results with the candidate version. If a failure occurs, the output points to the boundary and fixture that failed. The release pipeline stops before deployment. After deployment, monitoring checks data freshness, schema changes, serving errors, and delayed model quality. When an incident reveals an untested boundary, the engineer adds a regression test that reproduces that class of failure.

## Common pitfalls

- **Testing only the model estimator.** Test preprocessing, feature handoffs, and output writing.
- **Using stale notebook data.** Build fixtures from the current input contract and schema.
- **Ignoring nulls and unseen values.** Define and test their intended handling.
- **Treating a successful endpoint validation as quality evidence.** It checks deployment readiness, not outcomes.
- **Testing a different artifact from the release candidate.** Load the registered version and its dependencies.
- **Returning placeholder outputs after errors.** Fail clearly when required inputs or dependencies are missing.

## Exam focus

- Distinguish unit, integration, end-to-end, and deployment validation.
- Select assertions for schemas, keys, timestamps, and model outputs.
- Test invalid inputs and failure handling, not only happy paths.
- Use the exact saved model artifact in release tests.
- Explain why production monitoring is still required after tests pass.

## Summary

- Component boundaries define what each test must verify.
- Unit tests isolate logic; integration tests validate connected contracts.
- Test nulls, schema drift, duplicate keys, and invalid inputs deliberately.
- Release checks should load the artifact that will actually be deployed.
- Tests reduce known risks, while monitoring detects behavior after release.
