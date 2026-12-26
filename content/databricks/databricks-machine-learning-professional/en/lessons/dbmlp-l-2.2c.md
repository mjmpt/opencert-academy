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

:::brief Scenario
A health analytics group has unit tests for its model function, but a production scoring job fails after an upstream team renames a column. The model still passes a notebook test because that test uses a cached DataFrame. The ML engineer adds boundary tests that verify incoming schema, feature construction, prediction output, and failure behavior with the same interfaces used by the scheduled pipeline.
:::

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

### Worked example: Locate a scoring contract failure

A nightly scoring run begins returning fewer rows than it received. The model loads successfully, the cluster reports no resource error, and the job's final task is green because it wrote the rows that remained. Those facts do not establish a valid batch. The operator compares the source key count with the feature output and scoring output at each boundary, then checks the exact artifact and feature code versions. The investigation finds that one producer began sending an optional field as an empty string. A transformation treated the value as present, while a later numeric conversion rejected the row. The failure is therefore at a data contract boundary, not in the model's prediction function.

The team preserves the raw source value, entity key, event timestamp, and rejection reason in an approved quarantine path. It checks whether the contract defines the field as optional, whether empty string and null should mean the same thing, and whether the conversion can be made explicit without changing valid values. A small unit test covers the normal number, null, empty string, malformed text, and a boundary value. An integration test then runs the exact logged model with representative transformed rows and checks output schema, finite scores, and one result per accepted key. The team does not replace rejected scores with a default, because that would make an incomplete result look complete.

Before retry, the owner verifies whether the writer is idempotent and whether any partial output already exists. The repair is tested against a fixed input snapshot, then the affected keys are replayed under the approved procedure. Reconciliation checks accepted plus rejected counts against source count, confirms no key was written twice, and compares the repaired values with expected fixtures. The deployment record links the code revision, model version, input snapshot, test evidence, and output location. This sequence distinguishes a correct model from a correct end-to-end batch and gives the next reviewer enough information to reproduce the decision.

:::predict The scoring job reports a green final task but wrote 7,842 rows from 8,000 input keys; the missing rows all have an empty-string `income` value after the latest producer change. Which boundary evidence should the release owner inspect before accepting the batch?
Compare source, feature, accepted, and rejected key counts; preserve the raw values and rejection reasons; then verify the declared null and empty-string contract with tests against the exact candidate artifact. A green writer task proves only that the retained rows were written.
:::

```oca-lab
{
  "id": "dbmlp-2-2c-score-contract",
  "type": "branch",
  "title": "Triage a scoring contract mismatch",
  "start": "boundary",
  "nodes": {
    "boundary": {
      "prompt": "A scoring run writes 7,842 rows from 8,000 source keys. The missing rows have empty-string income values, and the model artifact loads successfully. What should the operator check first?",
      "choices": [
        {
          "label": "Fill each missing score with zero and mark the batch complete",
          "verdict": "avoid",
          "outcome": "The output would contain invented predictions and hide the failed rows.",
          "explain": "An empty input value has not been shown to mean a zero risk score. Preserve the rejects and investigate the contract before producing replacements."
        },
        {
          "label": "Compare key counts and rejection records at the source, feature, and scoring boundaries; preserve raw values and the candidate version",
          "verdict": "best",
          "outcome": "The failure is localized without disguising incomplete output.",
          "explain": "The green write task and successful model load do not account for 158 missing keys. Boundary counts and rejection details test the data contract directly.",
          "next": "repair"
        }
      ]
    },
    "repair": {
      "prompt": "The contract says income may be null, but the latest producer sends an empty string. A partial write may already exist. How should the repair be validated?",
      "choices": [
        {
          "label": "Test explicit empty-string handling on a fixed snapshot, confirm writer idempotency, then replay affected keys and reconcile counts and values",
          "verdict": "best",
          "outcome": "The targeted repair is checked for completeness, correctness, and duplicate writes.",
          "explain": "The test preserves the distinction between null and empty string, while a scoped replay and key reconciliation show whether the corrected path behaves as intended."
        },
        {
          "label": "Retry the full batch immediately and check only the final row count",
          "verdict": "avoid",
          "outcome": "A retry could duplicate prior rows or retain invalid conversions.",
          "explain": "The partial write and idempotency behavior are unknown. Row count alone does not establish key uniqueness or correct scores."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Testing only the model estimator.** Test preprocessing, feature handoffs, and output writing.
- **Using stale notebook data.** Build fixtures from the current input contract and schema.
- **Ignoring nulls and unseen values.** Define and test their intended handling.
- **Treating a successful endpoint validation as quality evidence.** It checks deployment readiness, not outcomes.
- **Testing a different artifact from the release candidate.** Load the registered version and its dependencies.
- **Returning placeholder outputs after errors.** Fail clearly when required inputs or dependencies are missing.
:::

:::exam-lens Exam focus
- Distinguish unit, integration, end-to-end, and deployment validation.
- Select assertions for schemas, keys, timestamps, and model outputs.
- Test invalid inputs and failure handling, not only happy paths.
- Use the exact saved model artifact in release tests.
- Explain why production monitoring is still required after tests pass.
:::

## Summary

- Component boundaries define what each test must verify.
- Unit tests isolate logic; integration tests validate connected contracts.
- Test nulls, schema drift, duplicate keys, and invalid inputs deliberately.
- Release checks should load the artifact that will actually be deployed.
- Tests reduce known risks, while monitoring detects behavior after release.
