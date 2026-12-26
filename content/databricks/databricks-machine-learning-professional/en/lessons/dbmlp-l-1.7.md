---
id: dbmlp-l-1.7
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids: [dbmlp-1.7]
lang: en
title: Design online and request-time feature computation
summary: Choose precomputed online features, streaming computation, or request-time features according to freshness and latency needs.
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/machine-learning/feature-store/online-workflows
    title: Use features in online workflows
    checked: '2026-12-19'
    expect: ["Databricks Feature Serving", "on-demand features"]
  - url: https://docs.databricks.com/aws/en/machine-learning/feature-store/automatic-feature-lookup
    title: Model Serving with automatic feature lookup
    checked: '2026-12-19'
    expect: ["automatic feature lookup", "Online Feature Store"]
  - url: https://docs.databricks.com/aws/en/machine-learning/feature-store/on-demand-features
    title: On-demand feature computation
    checked: '2026-12-19'
    expect: ["computed at inference time", "request-time inputs"]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Scenario
A food delivery service needs to rank restaurants for each user. The model uses a customer's recent order totals, which update throughout the day, and the distance from the customer to each restaurant, which depends on the location in the current request. The online team has a strict response-time target and cannot wait for a Spark job on each request. The ML engineer must decide which features belong in an online store, which can be computed continuously, and which should be calculated on demand.
:::

## What you need to know

### Separate precomputed and request-time values

An online feature lookup retrieves a value that was computed earlier and published to an online feature store. This is appropriate when the value can be prepared from available source data and the request needs it quickly. Examples include an account's 30-day order count or a product's current category. The online copy is an operational serving representation, so the system must maintain its freshness and access controls.

An on-demand feature is calculated when inference occurs because its value depends on current request inputs or information that cannot be materialized usefully in advance. A distance from a supplied device location to a restaurant is a simple example. Databricks documents on-demand feature computation using Python user-defined functions. The function and its input bindings become part of the feature contract. Request-time logic should be deterministic for the same inputs and should validate missing, malformed, or out-of-range values.

Streaming feature computation processes new events as they arrive and updates a feature representation for subsequent predictions. This can reduce the age of a precomputed feature when the source has a continuous event flow. It does not mean that each scoring request queries the full event stream. A streaming pipeline still needs a defined key, event-time policy, aggregation window, late-data handling, and output destination. The online lookup reads the maintained result.

These patterns can be combined. A prediction request may use online feature lookup for recent order history and on-demand computation for distance. The model's input contract then contains both the entity key needed for lookup and the current request fields needed by the custom feature function. The application and model serving configuration need to agree on which fields are caller-supplied.

### Choose the serving interface by the consumer

Databricks Model Serving can perform automatic feature lookup for models logged through the Feature Engineering client. This keeps feature lookup associated with the model and can retrieve values from a supported online feature store. The serving request includes the entity identifiers required for lookup. The model receives the feature values that were captured in its training and logging process.

Feature Serving endpoints are useful when a consumer outside Databricks needs features directly, such as an externally hosted model or a rules engine. A feature serving endpoint can return pre-materialized values and combine them with on-demand computation when configured for that workflow. Direct queries to an online database can be a fit for specific latency-sensitive use cases, but have their own supported feature and key constraints. Choose the supported interface for the consumer instead of building ad hoc access to underlying storage.

The serving path is part of the security boundary. Give callers permission to invoke the endpoint they need, and govern source feature tables and functions through Unity Catalog. Do not send access tokens in query strings or include credentials in a feature payload. The model should receive the minimum feature inputs needed for the prediction. Logs and inference tables should avoid retaining personal fields that are not needed for monitoring.

### Plan freshness and failure behavior

An online value is only as fresh as the process that publishes it. A feature refresh can be triggered by a table update, a schedule, or another supported mechanism. If the source stops changing, a materialized value may not advance merely because wall-clock time has passed. Define an acceptable maximum age and monitor the pipeline that maintains the value. For high impact decisions, decide what the endpoint should do when a required value is missing or stale.

Freshness is not the same as correctness. A newly published value can still use the wrong entity key, time window, or business rule. Compare online values with the governed source for a sample of entities. Test stale records, new entities, and duplicate source events. On-demand computation should be tested for input validation, latency, dependencies, and consistent behavior with the training path.

Serving latency includes more than model execution. It can include network transit, feature lookup, request-time feature computation, model loading, and response formatting. Measure the complete path with representative request payloads and concurrency. If a feature function calls a slow remote service, the feature may dominate the endpoint's response time. Move stable work to a maintained online value when that is compatible with the feature's semantics.

| Feature requirement | Pattern | Operational concern |
|---|---|---|
| Reusable value keyed by customer | Online feature lookup | Publication cadence and maximum acceptable age |
| Value derived from incoming events | Streaming feature computation | Event time, late data, state, and pipeline recovery |
| Value depends on current request fields | On-demand feature computation | Payload validation and request latency |
| External consumer needs governed features | Feature Serving endpoint | Endpoint access and feature specification |
| Model uses captured feature metadata | Model Serving automatic lookup | Correct feature logging and entity keys |

### Keep training and serving definitions aligned

The model should use the same feature meaning during training and serving. A training column called `orders_30d` must not represent a calendar month in one environment and a rolling 30-day period in another. Store definitions and lineage with the model where supported. Version the feature code and its dependencies. Test that the request-time function returns the expected value for cases also represented in offline training data.

When feature definitions change, evaluate whether the new values are compatible with the model that consumes them. A renamed or redefined feature may require model retraining and a coordinated deployment. Do not silently update a production feature function while leaving a dependent model and its training baseline unchanged. Record the change and validate it through the deployment process.

## How it works in practice

For restaurant ranking, the team maintains a customer-order aggregate keyed by `customer_id`. An event pipeline updates the aggregate from order events. A supported materialization workflow publishes the feature for online use. The serving endpoint uses the logged model's feature metadata to look up this value. The application supplies the customer's current location and the restaurant identifier needed to retrieve location data for the distance calculation.

The request-time distance is represented by a governed feature function with explicit input bindings. The model's training set includes corresponding values calculated from historical request fields, not future data. The team tests known locations and verifies expected distances before registering the feature. During serving, it measures the request path with the feature lookup and the on-demand computation enabled.

```text
Order events -> streaming aggregation -> governed feature definition
             -> online feature materialization -> Model Serving lookup

Current request location + restaurant key -> on-demand distance function
                                           -> model input -> ranking response
```

The operations dashboard tracks online publication runs, feature age, missing lookup rates, request latency, and endpoint errors. If the online publication stalls, the team can alert on stale feature age rather than assuming that a successful model response means its inputs are current. If the distance function begins to fail, the service surfaces a defined error or approved fallback. It must not silently substitute a fabricated distance.

Before a rollout, the team checks three cases: a user with sufficient order history, a new user without stored history, and a request with an invalid location. It verifies the feature lookup keys, output schema, on-demand function behavior, and the endpoint response. It also checks that monitoring records contain the model version and necessary feature data without unnecessary personal information.

:::predict A fraud endpoint receives the request key, but its latest profile feature was refreshed after the training snapshot and the response omits a required field. What should the owner check before changing the model?
Check the serving contract: which values are request-time inputs, which are looked up, the freshness expected for the profile, and the required response schema. Compare deployed feature and model definitions with the training path before attributing the result to model quality.
:::

### Case review: separate model output from feature readiness

A serving incident can originate in the model, the feature path, or the contract between them. Capture a representative request, the feature values resolved for its entity, and the response schema. Then compare those values with definitions used during training. A model can load and return a prediction while still receiving stale or missing inputs. Conversely, an unavailable feature lookup does not prove the model artifact itself is defective.

For each input, classify whether the caller supplies it, the serving layer looks it up, or the model computes it at request time. Confirm that the lookup uses the intended key and that freshness matches the application's stated need. Check behavior for a missing key or null value before broadening fallback logic. A permissive default may create a valid-looking response from incomplete evidence. If the endpoint contract requires a field, keep that field and its type explicit in a test request. Compare the response against the expected schema and inspect error and latency evidence separately. A targeted feature or contract repair is safer than replacing the model when the observed mismatch is upstream. Record the model version and feature definition that produced the response so the incident can be reproduced.

:::warning Common pitfalls
- **Starting a distributed batch job for every online request.** Use a serving path designed for low-latency requests and precompute reusable values.
- **Calling a feature current without measuring its age.** Monitor publication cadence and define an acceptable freshness threshold.
- **Using a precomputed value that depends on a request-only input.** Compute request-dependent values on demand with validated input bindings.
- **Treating a streaming pipeline as a serving endpoint.** Streaming maintains features; the serving interface retrieves or computes them for inference.
- **Changing a feature definition without coordinating its model.** Version the feature and validate compatibility with training and serving.
- **Ignoring latency from feature lookups and custom functions.** Measure the complete request path under representative conditions.
:::

:::exam-lens Exam focus
- Distinguish online lookups, streaming feature computation, and on-demand feature calculation.
- Select Model Serving automatic lookup or Feature Serving according to the consumer.
- Identify the freshness, key, and request-schema requirements of each path.
- Explain why feature logic should be captured and governed with the trained model.
- Evaluate the full serving path for latency and explicit handling of missing or stale values.
:::

## Summary

- Online stores serve reusable values that a pipeline has already computed and published.
- Streaming computation updates features from arriving events, while serving reads the maintained result.
- On-demand features use request-time values that cannot be prepared in advance.
- Databricks offers model serving lookups and feature serving endpoints for different consumers.
- Freshness, correctness, and low latency require separate checks.
- Training and inference must share the same feature definitions and input contract.
