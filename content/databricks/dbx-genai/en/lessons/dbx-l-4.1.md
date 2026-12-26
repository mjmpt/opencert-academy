---
id: dbx-l-4.1
exam: dbx-genai
exam_version: "Exam published and guide updated 2026-03-18"
objective_ids: [gai-4.1]
lang: en
title: "Coding a chain as a pyfunc model with pre and post processing"
summary: "A pyfunc model turns notebook chain logic into a servable artefact. Pre processing resolves context deterministically in code. Post processing enforces the output contract before clients see results. Signatures and dependencies make serving reproducible. Each stage is unit testable without spending model calls."
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/machine-learning/model-serving/custom-models
    title: "Deploy custom models with Model Serving (Databricks docs)"
    checked: 2026-12-19
    expect: ["custom Python code", "model signature", "Unity Catalog"]
  - url: https://docs.databricks.com/aws/en/machine-learning/model-serving/deploy-custom-python-code
    title: "Package your model for Model Serving (Databricks docs)"
    checked: 2026-12-19
    expect: ["pyfunc", "predict", "input example"]
  - url: https://docs.databricks.com/aws/en/mlflow/models/
    title: "Log, load, and register MLflow models (Databricks docs)"
    checked: 2026-12-10
    expect: ["Python MLflow models", "Unity Catalog"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A retrieval chain works in a notebook, but serving needs one artefact that accepts a question plus optional context, cleans the input, calls the model logic, and returns a validated answer record. The team must package the chain as an MLflow Python function model with explicit pre processing and post processing stages, so the serving endpoint receives a stable signature instead of notebook state.
:::

## What you need to know

### A pyfunc model is a serving contract in Python form

The Python function flavour lets arbitrary Python code act as the model artefact that Model Serving invokes. The predict entry point receives tabular input according to the model signature and returns output the endpoint can serialise. Wrapping chain logic in that contract means retrieval calls, prompt building, and validation travel with the artefact instead of living in a notebook nobody serves. Pre processing belongs at the top of predict, converting raw input rows into the fields the chain needs. Post processing belongs at the end, converting raw generation into the agreed output shape. Exam stems describing notebook logic that cannot be served are asking for exactly this packaging move.

### Pre processing resolves context before the model call

Pre processing handles the deterministic work identified in domain three: extracting fields, resolving elliptical references, applying entitlement filters, and assembling evidence from the retriever. It should fail loudly on malformed input rather than passing hopeful blanks downstream. Keeping pre processing as a named function makes it unit testable with fixed rows, independent of any model call. The same function then runs inside evaluation, so offline and served behaviour share one code path. Stems that place context resolution inside prompt prose instead of code are describing the absence of this stage, and the correct design moves resolution into pre processing.

### Post processing enforces the output contract

Post processing parses the generation, validates required fields or citations, applies masking where policy requires it, and shapes the returned record to the signature. A generation that fails validation should produce a controlled outcome under the design, such as a structured refusal field or a logged repair attempt, not a malformed string pushed to clients. Separating post processing as its own function lets tests feed it canned generations and assert contract behaviour without spending model calls. This is the format contract from domain one, now living inside the served artefact. Exam options that return raw model text from predict skip the stage this objective exists to teach.

### Signature and dependencies make the artefact reproducible

A pyfunc artefact needs a model signature describing inputs and outputs, plus the Python dependencies the code imports, so the serving environment can reconstruct it. Input examples logged with the model double as documentation and smoke tests. When any dependency changes, the artefact is retested as a version, not edited in place on an endpoint. This reproducibility is what separates a deployable chain from a persuasive notebook. Stems mentioning version drift between notebook and endpoint point at missing signature and dependency discipline. Name the signature, the examples, and the dependency list whenever a packaging question appears.

## How it works in practice

The example shows pre processing, a placeholder model step, and post processing inside a pyfunc predict method. Retrieval and model calls are represented by helper functions a real artefact would fill with platform clients.

```python
import mlflow

def preprocess(question):
    cleaned = ' '.join(str(question).split())
    return {'question': cleaned}

def postprocess(raw_text):
    text = raw_text.strip()
    if not text:
        return {'answer': '', 'refused': True}
    return {'answer': text, 'refused': False}

class ChainModel(mlflow.pyfunc.PythonModel):
    def predict(self, context, model_input):
        outputs = []
        for row in model_input.to_dict('records'):
            request = preprocess(row['question'])
            raw = request['question']  # placeholder for the chain model call
            outputs.append(postprocess(raw))
        return outputs
```

Trace one row through the artefact. Pre processing cleans and structures the question, the placeholder marks where retrieval and the model call belong inside the same code path, and post processing returns a record matching the stated output shape. A unit test can call preprocess and postprocess directly with canned values, while an endpoint test calls predict with signature shaped input. That layered testing is the professional pattern the objective rewards. In the exam, identify the artefact flavour, then check that pre processing resolves context in code, post processing validates output, and signature plus dependencies are logged. Missing any piece locates the flaw.

One testing habit protects pyfunc artefacts from serving surprises. Load the logged model in a fresh environment during the pipeline and call predict with the exact input examples stored beside the signature, including optional field variations. Fresh loads expose missing dependencies and undeclared imports that notebook sessions hide through accumulated kernel state. The same smoke call in deployment pipelines catches signature drift before clients do. Exam stems describing artefacts that worked for the author and failed for everyone else are describing this missing clean load test. Treat author environment success as no evidence at all, and make the fresh load with examples the release gate for flavour, signature, and dependency claims together.

### Comparison

| Artefact element | Job | Failure when missing |
| --- | --- | --- |
| Pre processing | Resolve fields and evidence deterministically | Model guesses at context and inputs |
| Model step | Run retrieval, prompt, and generation | Notebook logic that cannot be served |
| Post processing | Validate and shape the returned record | Raw text breaking client contracts |
| Signature and dependencies | Reproducible serving environment | Endpoint drift from notebook behaviour |

The pyfunc contract carries deterministic stages in code and reserves the model call for the language task.

A batch contains two customer questions with different document permissions. Exercise the packaged model with both rows in one call. Verify that preprocessing preserves each request’s context and that the returned citations stay associated with the right row.

:::predict A notebook chain cleans a question, calls retrieval and a model, then returns raw text; the endpoint requires a validated answer record with optional context. What should the pyfunc artefact define?
Implement deterministic preprocessing and postprocessing around the chain call, declare a model signature and dependencies, and test the exact input and output examples in a fresh environment. Validate or refuse malformed output before serving so clients receive the declared record shape.
:::

```oca-lab
{
  "id": "dbx-genai-4-1-pyfunc-contract",
  "type": "branch",
  "title": "Package the chain as a serving contract",
  "start": "artefact",
  "nodes": {
    "artefact": {
      "prompt": "A notebook chain accepts a question and optional context, but serving needs a validated answer record. Which package design should the engineer test?",
      "choices": [
        {
          "label": "Deploy the notebook as-is and let the endpoint infer the output schema from raw text.",
          "verdict": "avoid",
          "outcome": "Notebook state and raw text can break the client contract",
          "explain": "A notebook does not itself declare the pyfunc signature, dependencies, or deterministic output shape required by serving."
        },
        {
          "label": "Wrap deterministic preprocessing, the retrieval and model call, and postprocessing in an MLflow pyfunc model with a signature and dependencies.",
          "verdict": "best",
          "outcome": "The served artefact defines the same input and output contract as the chain",
          "explain": "Preprocessing resolves inputs, the model step runs the chain, and postprocessing validates the record. Signature and dependencies support reproducible loading.",
          "next": "promotion"
        }
      ]
    },
    "promotion": {
      "prompt": "The registered artefact passes evaluation, but the promotion job proposes rebuilding it with current dependencies. What should the release process do?",
      "choices": [
        {
          "label": "Promote the evaluated registered version and run a fresh-load smoke test with its stored input examples.",
          "verdict": "best",
          "outcome": "The released artefact remains tied to its evaluation evidence",
          "explain": "Rebuilding can change dependencies and invalidate prior evaluation. A clean environment load tests the logged model, signature, and dependency set."
        },
        {
          "label": "Rebuild during promotion and assume the new package is equivalent because the notebook code is unchanged.",
          "verdict": "avoid",
          "outcome": "The deployed dependencies may differ from the tested artefact",
          "explain": "Notebook source equality does not prove the same dependency environment or model version. Promote the version that was evaluated."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Serving raw notebook cells instead of a signed pyfunc artefact with dependencies.
- Leaving context resolution to prompt prose instead of pre processing code.
- Returning raw generation text with no post processing validation step.
- Logging a model with no signature or input examples for clients to target.
- Testing only end to end and never unit testing pre and post processing alone.
:::

:::exam-lens Exam focus
- Package chain logic as a pyfunc model with a serving predict contract.
- Resolve fields and evidence in pre processing functions outside the model call.
- Validate and shape outputs in post processing before returning records.
- Log signature, dependencies, and input examples with the artefact version.
:::

## Summary

- A pyfunc model turns notebook chain logic into a servable artefact.
- Pre processing resolves context deterministically in code.
- Post processing enforces the output contract before clients see results.
- Signatures and dependencies make serving reproducible.
- Each stage is unit testable without spending model calls.
