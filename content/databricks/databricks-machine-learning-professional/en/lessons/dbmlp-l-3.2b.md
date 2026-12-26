---
id: dbmlp-l-3.2b
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids: [dbmlp-3.2]
lang: en
title: Package custom PyFunc models with reproducible dependencies
summary: Capture a custom model's code, dependencies, signature, and artifacts so it can be validated and served consistently.
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/machine-learning/model-serving/model-serving-quickstart
    title: Model Serving quickstart
    checked: '2026-12-19'
    expect: [MLflow, Unity Catalog]
  - url: https://docs.databricks.com/aws/en/machine-learning/model-serving/deploy-custom-python-code
    title: Package your model for Model Serving
    checked: '2026-12-19'
    expect: [PythonModel, load_context]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Scenario
A logistics company has a ranking model that combines a scikit-learn estimator with a hand-written normalization step. The estimator alone performs well in a notebook, but the serving team cannot reproduce the notebook's Python environment or locate a required vocabulary file. The model owner packages the prediction code and dependencies with MLflow, logs it, and registers the artifact in Unity Catalog so the deployed version has a traceable source.
:::

## What you need to know

### A PyFunc model defines a prediction contract

MLflow's Python model flavor supports custom inference logic through a Python model implementation. The model's loading logic can use its context to access artifacts and dependency information. Its prediction method receives input data and returns predictions in a supported representation. The interface lets a serving system load a model artifact without needing to know the internal estimator implementation.

The contract includes more than a Python class. It includes the expected request columns and types, output structure, preprocessing behavior, artifacts, and libraries needed to run inference. A signature can describe input and output schemas. An input example can document the expected shape and can help validate logging. Neither substitutes for integration tests against the actual serving interface.

Keep transformations that define model behavior inside the packaged inference path or in a separately versioned feature computation contract. If a notebook performs one-hot encoding, normalization, or vocabulary lookup before calling the estimator, omitting that code changes the model. A reproducible artifact should encode the same transformations used during training, or call a governed feature service whose behavior is explicitly part of the serving design.

### Dependencies and artifacts must be explicit

The package should state the libraries that are needed to load and execute the model. Pin compatible dependency versions when reproducibility depends on them. A package that uses a library from an interactive cluster without declaring it may work during development and fail in a clean serving environment. A clean-environment load is a useful check because it exposes hidden dependencies.

Artifacts are model inputs that are not Python code, such as a label mapping, tokenizer vocabulary, or calibration data. Log them with the model rather than relying on a workspace path that may disappear or change. In custom Python models, the context exposes logged artifacts to the loading code. Avoid storing secrets in model artifacts. Credentials belong in an appropriate secret or identity mechanism at runtime.

Unity Catalog registration provides a governed model identity and version history. It helps connect a deployed model to its artifact and permission boundary. Registration does not prove that the model is safe, accurate, or compatible with production requests. Evaluation, approval, and deployment controls remain separate responsibilities.

### Test loading, serialization, and serving behavior

The model must survive logging and loading, not merely run while the training notebook is alive. Test the saved artifact in a clean process. Check that the loader reconstructs the model, resolves its artifacts, and returns predictions with the expected number of rows and output columns. Include null values, boundary values, and representative categorical values in tests when those inputs are valid.

Version changes in Python or dependencies can affect serialization. Prefer a supported serialization mechanism and retain the recorded environment. If the custom model wraps a non-Python runtime or external service, identify that dependency and validate network access, identity, timeout, and failure handling separately. A packaged model cannot make an unavailable external dependency reliable.

| Package component | Purpose | Validation question |
|---|---|---|
| Python model code | Implements loading and prediction | Does it reproduce the trained preprocessing and output? |
| Dependency specification | Declares runtime libraries | Can a clean environment install compatible versions? |
| Logged artifacts | Supplies auxiliary inference data | Are all referenced files included and versioned? |
| Signature and example | Describes the request and response shape | Do real client payloads satisfy the contract? |
| Unity Catalog model version | Provides governed identity and lineage | Can the deployment identity read the approved version? |

## How it works in practice

The model author first writes a wrapper that loads its estimator and vocabulary from logged artifacts. The wrapper validates the expected columns and returns a prediction column with stable names. During model logging, the author records an input example, signature, and dependency environment. The exact logging API depends on the MLflow version supported in the workspace, so the project pins that version and uses its matching API reference.

```python
import mlflow
import pandas as pd
from mlflow.pyfunc import PythonModel

class RiskModel(PythonModel):
    def load_context(self, context):
        self.vocabulary = pd.read_parquet(context.artifacts["vocabulary"])

    def predict(self, context, model_input, params=None):
        required = {"income", "region"}
        missing = required.difference(model_input.columns)
        if missing:
            raise ValueError(f"Missing input columns: {sorted(missing)}")
        # Apply the same versioned preprocessing and estimator logic used in training.
        return pd.DataFrame({"risk_score": score_rows(model_input, self.vocabulary)})
```

Before registration, the team tests representative input through the logged model, not just through the original in-memory object. It compares predictions against a known fixture and checks that output rows align to inputs. The fixture records expected behavior, not a copy of private training data. The team then registers the validated artifact to the intended Unity Catalog catalog and schema with controlled write permissions.

The release pipeline records the registered model name and version. A separate deployment identity receives read permission for the approved version and deploys it to the target serving endpoint. The team sends a request using the documented endpoint input format and verifies the response schema. They also verify that a missing required field produces a controlled error rather than a misleading score.

:::predict The package lists the correct library versions. Loading works on the author’s machine but fails on a clean worker because the vocabulary file is missing. What must be captured separately?
Include the vocabulary as a model artifact and resolve it through the loaded model context. A dependency list describes installable software. It cannot reconstruct the exact token order learned during training. Record which vocabulary belongs to this version, then load the package in an environment without the author’s home directory. Score a known phrase and compare its output with the recorded result. A file with the same name and a different token order could pass a simple existence check while changing every feature index.
:::

:::warning Common pitfalls
- **Packaging only the estimator.** Include preprocessing and auxiliary files that affect predictions.
- **Relying on cluster-installed libraries.** Declare and test the dependency environment.
- **Using workspace paths for model artifacts.** Log required artifacts with the model or use a governed service.
- **Assuming the signature guarantees correctness.** Test semantic behavior and representative payloads too.
- **Treating Unity Catalog registration as model approval.** Apply evaluation and release gates separately.
- **Testing only in the training notebook.** Load the saved artifact in a clean process before deployment.
:::

:::exam-lens Exam focus
- Identify the code, dependencies, artifacts, and signature needed by a custom PyFunc model.
- Explain why training-time preprocessing must be available at inference.
- Distinguish model registration and governance from model evaluation.
- Validate a logged artifact in a clean environment and through its serving contract.
- Keep runtime permissions separate from the model's packaged files.
:::

## Summary

- PyFunc packages custom loading and prediction behavior behind a model interface.
- Reproducible inference requires dependencies and auxiliary artifacts to be explicit.
- A signature documents request and response shape but does not replace tests.
- Unity Catalog versions support governance and lineage, not quality approval by themselves.
- Test the saved artifact and endpoint request path before release.
