---
id: dbmlp-l-3.2
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids: [dbmlp-3.2]
lang: en
title: Package and query custom PyFunc models
summary: Wrap custom inference logic and artifacts as an MLflow PyFunc model, register it in Unity Catalog, and query its serving endpoint.
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/machine-learning/model-serving/deploy-custom-python-code
    title: Package your model for Model Serving
    checked: '2026-12-19'
    expect: ["custom Python model", "load_context", "Unity Catalog"]
  - url: https://docs.databricks.com/aws/en/machine-learning/model-serving/glossary
    title: Model Serving overview
    checked: '2026-12-19'
    expect: ["REST API endpoints", "MLflow Deployments SDK"]
  - url: https://docs.databricks.com/aws/en/machine-learning/feature-store/feature-function-serving
    title: Feature Serving endpoints
    checked: '2026-12-19'
    expect: ["predict() API", "machine-to-machine OAuth tokens"]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Scenario
A fraud team uses a classifier from a framework that MLflow does not package with the preprocessing it needs. Each request must apply a log transform, load a calibration artifact, and return a probability with a review label. The engineer needs one deployable model object that preserves the code and files required at inference, can be registered in Unity Catalog, and can be queried through a supported serving interface.
:::

## What you need to know

### Choose a custom PyFunc when the model needs custom behavior

MLflow's `pyfunc` flavor provides a common prediction interface for models. A custom PyFunc can wrap a supported estimator when it needs preprocessing or postprocessing, use a framework that lacks a native MLflow flavor, or implement request-specific logic. If the framework already has a suitable MLflow flavor and needs no custom behavior, use that native flavor where possible. A custom wrapper adds code and dependencies that the team must test and maintain.

A custom Python model implements `predict`. That method runs for inference requests and should perform request-specific work. It can validate the incoming columns, apply transformations, call the underlying estimator, and format outputs. If the model needs to load weights or a lookup artifact, implement `load_context` to load it once as the model initializes. Loading the same file on every request adds unnecessary latency and I/O.

Package required code and artifacts with the model. An artifact can include weights, a tokenizer, a calibration file, or another input needed at prediction time. MLflow records the artifact and provides its packaged path through the model context. Shared code can also be included when it is needed by the inference implementation. Avoid relying on a developer's notebook filesystem or a mutable remote file that is not part of the model's recorded dependencies.

### Register and govern the model in Unity Catalog

Registering the model in Unity Catalog creates a governed model identity and version. The model name uses the catalog, schema, and model name. Registration supports access control, lineage, and discovery across workspaces. The identity used for registration needs the required catalog, schema, and model creation privileges. A user who can query an endpoint does not necessarily need broad write access to the model registry.

The logged model should include an input example and signature where appropriate. A signature makes the expected input and output structure explicit and helps detect incompatible requests. Test that the logged model loads and predicts locally or in a notebook before endpoint creation. Then validate it in an environment that uses the serving dependencies. A model that imports successfully in the training notebook can still fail when serving because a package, artifact, or Python version is missing.

### Deploy and query through supported interfaces

Model Serving deploys a registered model version behind an endpoint. The team can create and manage endpoints through the Serving UI, Databricks CLI, REST API, or MLflow Deployments SDK. Once the endpoint is ready, applications submit the documented JSON payload and receive predictions. The payload must follow the model input signature and endpoint interface. Test representative values, missing fields, and output shape before integrating downstream systems.

The MLflow Deployments SDK provides a Python client for querying an endpoint. Its `predict` API is marked experimental in the documented Feature Serving example, so teams should account for API changes when choosing it. A REST request is an alternative when the integration already uses HTTP. The UI can also query the endpoint during development and show generated request examples. Choose the supported method that fits the client and operational needs.

Use the approved authentication method for automated applications. Databricks recommends machine-to-machine OAuth tokens for production automation. Do not place access tokens in query strings, notebooks, model inputs, or checked-in configuration. Keep secrets in the supported runtime or service configuration, restrict endpoint permissions, and rotate credentials according to the organization's process. These are controls for protecting the serving interface and the model's data.

### Design request and response behavior

The model's `predict` implementation should treat every request as untrusted input. Validate required columns and types, handle only documented optional values, and return a predictable structure. This is defensive input validation, not a vulnerability discovery workflow. Avoid returning internal stack traces or file paths to callers. Log enough operational context to troubleshoot failures without retaining unnecessary sensitive payloads.

Prediction output should match the downstream consumer's contract. A risk scoring API may return a probability and a decision label. A batch process may need a DataFrame with an output row for each input row. Stable field names and types make client integration more reliable. If one input can produce multiple outputs, define their order or keys explicitly.

| Component | Responsibility | Validation check |
|---|---|---|
| `predict` | Validate input, transform, infer, format output | Known input produces expected fields and types |
| `load_context` | Load packaged artifacts once when model initializes | Required files are available in serving environment |
| MLflow model signature | Describe expected input and output schema | Endpoint request matches the signature |
| Unity Catalog model | Govern model identity and versions | Correct catalog, schema, privileges, and lineage |
| Model Serving endpoint | Expose the deployed version for inference | Endpoint is ready and responds within service requirements |
| Client or REST integration | Send valid payload and handle response | Authentication, payload, response, and errors are handled |

## How it works in practice

The fraud model wrapper loads a serialized classifier from the packaged artifacts, transforms input columns, and returns a probability and label. The wrapper is logged as a PyFunc model and registered to the team's Unity Catalog model name. An input example is used to establish the request structure. The team then loads the registered version and checks predictions before creating the endpoint.

```python
import mlflow
import numpy as np
import pandas as pd


class FraudScorer(mlflow.pyfunc.PythonModel):
    def load_context(self, context):
        import joblib
        self.classifier = joblib.load(context.artifacts["classifier"])

    def predict(self, context, model_input):
        required = {"amount", "miles_from_home"}
        missing = required.difference(model_input.columns)
        if missing:
            raise ValueError(f"Missing required input columns: {sorted(missing)}")
        features = np.log1p(model_input[["amount", "miles_from_home"]])
        score = self.classifier.predict_proba(features)[:, 1]
        return pd.DataFrame({"fraud_score": score})
```

The actual logging call supplies the model object, the packaged classifier artifact, an input example, dependencies, and a Unity Catalog registered model name. The team follows the current MLflow API version in its Databricks Runtime and validates the resulting registered model version. It creates a Model Serving endpoint for that version and waits until the endpoint reports that it is ready.

From Python, the application creates a Databricks Deployments client using its configured workspace credentials, then calls the documented prediction operation with the endpoint name and payload. The application obtains credentials through its approved OAuth configuration. It handles timeouts and service errors, and it records a request correlation ID without placing secrets or unnecessary raw customer data in logs. The endpoint response is validated against the declared output contract.

```python
import mlflow.deployments

client = mlflow.deployments.get_deploy_client("databricks")
response = client.predict(
    endpoint="fraud-scoring",
    inputs={
        "dataframe_records": [
            {"amount": 125.0, "miles_from_home": 3.4}
        ]
    },
)
```

The endpoint should be tested with a small valid request, a missing-column request, and representative boundary values. The engineer checks endpoint metrics and inference logs after deployment. If the model requires an updated artifact or preprocessing rule, the team logs and registers a new model version and deploys it through the release workflow rather than modifying files behind the current version.

:::predict A custom model returns probabilities in a notebook and class names through its packaged prediction method. Which output should an integration test inspect?
Load the packaged model through its PyFunc interface and call the prediction method with representative input. Compare the returned names, shape and types with the client contract. Notebook probabilities exercise a different path.
:::

:::warning Common pitfalls
- **Writing custom code for a framework that already has an adequate native flavor.** Use custom PyFunc only when custom behavior or framework support requires it.
- **Loading artifacts inside every prediction call.** Load reusable files in `load_context` and package them with the model.
- **Depending on notebook-local files or undeclared packages.** Package code and artifacts and validate the serving environment.
- **Registering without a clear input contract.** Include and test an input example and model signature.
- **Assuming the endpoint is queryable before it is ready.** Check readiness and send a representative request after deployment.
- **Putting credentials in source or request data.** Use approved machine authentication and keep credentials in protected runtime configuration.
:::

:::exam-lens Exam focus
- Select a custom PyFunc when preprocessing, postprocessing, unsupported frameworks, or request logic require it.
- Distinguish per-request work in `predict` from one-time artifact loading in `load_context`.
- Explain how packaged artifacts and Unity Catalog registration support deployment and governance.
- Query a Model Serving endpoint through the UI, REST API, or supported SDK.
- Verify model schema, endpoint readiness, authentication, and response behavior.
:::

## Summary

- Custom PyFunc packages Python inference behavior behind MLflow's common model interface.
- `predict` handles each request and `load_context` can load artifacts once during initialization.
- MLflow artifacts and dependencies must be available in the serving environment.
- Unity Catalog records governed model identity and versions.
- Model Serving endpoints accept requests through supported UI, CLI, REST, and SDK paths.
- Secure authentication, schema checks, and endpoint monitoring are part of production deployment.
