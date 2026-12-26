---
id: dbmlp-l-3.2c
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids: [dbmlp-3.2]
lang: en
title: Validate model serving requests and response interfaces
summary: Choose and test the supported request path for a registered model and isolate interface failures from model failures.
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/machine-learning/model-serving/model-serving-quickstart
    title: Model Serving quickstart
    checked: '2026-12-19'
    expect: [endpoint, REST API]
  - url: https://docs.databricks.com/aws/en/machine-learning/model-serving/score-foundation-models
    title: Query a model serving endpoint
    checked: '2026-12-19'
    expect: [input data, serving endpoint]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Scenario
A product group registers a custom ranking model and deploys it to a serving endpoint. The data science notebook sends a pandas DataFrame, while the application sends a JSON payload with a nested object. The first request returns a score, but production requests fail validation. The owner must determine whether the problem is model logic, request encoding, permissions, or endpoint availability before changing the model.
:::

## What you need to know

### The request shape is part of the deployed model

A deployed model has an interface between the caller and the prediction code. The caller must send data in a format supported by the endpoint and consistent with the model's declared schema. Column names, value types, null handling, and row structure all matter. A request can be syntactically valid JSON and still fail because it does not match the model signature.

Databricks Model Serving provides supported ways to query a serving endpoint, including its REST interface and client integrations. Choose the interface based on the calling application and its identity model. A server application may call the endpoint with a service principal or another supported credential mechanism. Avoid embedding a personal access token in source code or a client-side application. Use the organization's approved secret and identity practices.

For tabular models, understand whether the endpoint expects split-oriented data, records, or another documented format for the serving configuration. The encoding must preserve the types and columns expected by the model. For text or custom PyFunc models, the custom prediction code and signature determine how the input object is interpreted. Do not infer the request schema from a notebook cell alone. Use the model signature, serving documentation, and endpoint response errors together.

### Separate transport, authorization, and prediction failures

An HTTP failure may occur before the model runs. A network timeout, endpoint not ready, missing permission, or invalid credential is different from a model exception. Record the status code, response body, request identifier if available, and time. Never log access tokens or sensitive payload fields in a support ticket.

Once the request reaches the model, validation errors often identify missing or unexpected columns. A prediction error can also come from a dependency problem, an artifact load failure, or a code exception. Compare the failing request with a known-good fixture. If the fixture fails too, inspect the model package or serving environment. If the fixture succeeds and the live request fails, inspect serialization and the caller's payload construction.

The response contract matters as much as the request contract. Confirm the number of predictions, output field names, value types, and any row ordering assumptions. A client should not silently associate predictions with the wrong source records. Include a stable request identifier or preserve row order where the interface guarantees it. Validate response parsing in the client integration test.

### Keep production calls observable and bounded

Callers should handle transient failures according to the endpoint's documented behavior and the application's retry policy. Blind retries can duplicate downstream actions or increase load. For a scoring call with no side effect, a bounded retry may be appropriate. For a payment decision or workflow action, ensure idempotency is handled at the application layer.

Timeouts should reflect the product's user experience and the service's latency behavior. A client timeout that is shorter than normal model startup or execution can create repeated failures even when the endpoint eventually responds. Conversely, an unbounded wait can tie up application resources. Measure p50 and tail latency under realistic payload sizes, concurrency, and endpoint scaling conditions.

| Failure layer | Typical evidence | First check |
|---|---|---|
| Caller encoding | Schema or payload validation error | Compare JSON fields and types with signature |
| Identity and permission | Authorization response | Check caller identity and endpoint access |
| Endpoint state or network | Timeout or unavailable response | Inspect endpoint status, routing, and network path |
| Model loading | Startup or dependency error | Load saved artifact and review dependency environment |
| Prediction logic | Model exception or malformed output | Reproduce using a minimal valid fixture |

## How it works in practice

The release owner stores a sanitized example request alongside the integration test. The test reads the registered model signature and builds a request with the documented fields. It calls a nonproduction endpoint using the same identity path as the application, parses the response, and checks that every input row has the expected output. It includes a missing-field case to verify that errors are visible and actionable.

```python
import requests

response = requests.post(
    endpoint_url,
    headers={"Authorization": f"Bearer {token}"},
    json={"dataframe_records": [
        {"income": 72000.0, "region": "north"},
        {"income": 51000.0, "region": "west"},
    ]},
    timeout=30,
)
response.raise_for_status()
payload = response.json()
assert len(payload["predictions"]) == 2
```

The exact request envelope depends on the deployed model's supported interface. The example is illustrative and must match the endpoint's current documentation and the model signature. Production code obtains credentials from an approved runtime identity or secret store. It does not print the token or store it in a notebook.

When a test fails, the engineer records whether the request reached the endpoint. They compare the payload to the signature and then replay a sanitized request against a test deployment. They inspect serving logs and endpoint metrics for latency or errors. If the model returns a valid response to the fixture, they fix the client serializer. If both fixture and client fail, they inspect packaging, model code, and dependency loading.

The deployment gate includes a smoke test after endpoint configuration changes. It verifies a valid request, an invalid request, output parsing, and the calling identity. It checks endpoint health separately from model output correctness. The release owner records the model version and interface version so a rollback restores a compatible application contract.

:::predict A client sends two records. The response contains two valid numbers, but the client assigns the scores to the wrong accounts. Which test would expose the defect?
Choose two fixtures with distinguishable expected scores. Run them individually and then together in both orders. Verify the association of each result with its input according to the agreed response contract. A count and type check alone would pass in both orders.
:::

```oca-lab
{
  "id": "dbmlp-3.2c-review",
  "type": "branch",
  "title": "Test batch response handling",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A single request for A yields 0.12 and B yields 0.91. The interface promises positional results. What should a request ordered B, A return?",
      "choices": [
        {
          "label": "Check for 0.91 followed by 0.12.",
          "verdict": "best",
          "outcome": "The assertion checks both positions.",
          "explain": "The first score belongs to the first submitted record under this contract.",
          "next": "second"
        },
        {
          "label": "Sort the two scores before comparing them.",
          "verdict": "avoid",
          "outcome": "A swapped response can pass.",
          "explain": "Sorting discards the association that the client depends on."
        }
      ]
    },
    "second": {
      "prompt": "The raw response is correct. The application still shows A with 0.91. Where should the next test run?",
      "choices": [
        {
          "label": "Retrain the model on the two examples.",
          "verdict": "avoid",
          "outcome": "The assignment error remains untested.",
          "explain": "Both predictions already match their individual references before the application processes them."
        },
        {
          "label": "Replay the captured response through the client mapping code.",
          "verdict": "best",
          "outcome": "The test isolates the assignment step.",
          "explain": "A known response lets the engineer reproduce the mapping without changing the model."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Treating all request failures as model defects.** Identify whether transport, authorization, validation, or prediction failed.
- **Assuming notebook input equals endpoint JSON.** Test the actual wire format used by the client.
- **Ignoring output shape.** Verify prediction count, names, types, and row association.
- **Putting credentials in client code or logs.** Use an approved runtime identity and protect tokens.
- **Retrying every failure without limits.** Use bounded retries and preserve application idempotency.
- **Testing only endpoint health.** A ready endpoint can still receive invalid requests or return wrong outputs.
:::

:::exam-lens Exam focus
- Recognize the model signature as a contract for input and output structure.
- Distinguish serving, authorization, serialization, and model execution failures.
- Select a supported API or interface for the caller and its identity.
- Test production-like requests and response parsing before rollout.
- Monitor latency and errors while protecting credentials and request data.
:::

## Summary

- Request encoding and model signature must agree.
- A serving error can occur before prediction code executes.
- Test both valid and invalid payloads using the real client interface.
- Validate response schema and row alignment, not just HTTP success.
- Keep credentials out of notebooks, source control, and logs.
