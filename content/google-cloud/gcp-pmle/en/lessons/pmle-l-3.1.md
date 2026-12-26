---
id: pmle-l-3.1
exam: gcp-pmle
exam_version: "Professional Machine Learning Engineer exam guide with Gemini Enterprise Agent Platform"
objective_ids: [pmle-3.1]
lang: en
title: "Choosing the build path by task: API, BigQuery ML, AutoML, custom or foundation model"
summary: "Task shape and data advantage select the build path. Cost, complexity, latency and scale trade together. Managed paths fit standard tasks without custom data. Custom training fits proprietary signals and logic. Prototype shortlists under operating constraints."
origin: ai-draft
sources:
  - url: https://docs.cloud.google.com/bigquery/docs/bqml-introduction
    title: "Introduction to ML in BigQuery (Google Cloud)"
    checked: 2026-12-10
    expect: ["Introduction to ML in BigQuery"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/machine-learning/training/automl-training-overview
    title: "AutoML training overview (Gemini Enterprise Agent Platform)"
    checked: 2026-12-10
    expect: ["AutoML training overview"]
  - url: https://docs.cloud.google.com/gemini/platform/models/model-garden
    title: "Model garden overview (Gemini platform)"
    checked: 2026-12-10
    expect: ["Model garden overview"]
  - url: https://docs.cloud.google.com/vision/docs/drag-and-drop
    title: "Try the Cloud Vision API (Google Cloud)"
    checked: 2026-12-10
    expect: ["Cloud Vision API"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A manufacturer asks for five capabilities in one programme: read invoice fields, classify defect photos, forecast spare part demand, summarise maintenance notes and score failure risk from sensor tables. The architecture lead must assign each capability to a build path and defend the choices on cost, complexity, latency and scalability. Training everything from scratch would exhaust the team, and buying everything as an API would miss the risk model that uses proprietary sensor history.
:::


:::predict A product team needs a nightly customer ranking table, accepts a four-hour completion window, and has no interactive caller; the prototype uses a supported managed model but its custom endpoint estimate includes idle replicas, what path should the architecture review prefer and why?
Answer: Prefer scheduled batch prediction if the model and workflow fit the managed batch path, because the caller needs completed table results rather than request-time responses and the endpoint's idle capacity adds cost without meeting a stated need.
:::

## What you need to know

### Start from task shape and data ownership

Each capability has a different input, output and data advantage. Invoice fields are structured extraction from documents, defect photos are image classification with company specific labels, spare part demand is time series forecasting, maintenance notes need language understanding, and failure risk is tabular prediction from proprietary sensors. Managed APIs fit standard extraction and language tasks. AutoML fits labelled image and tabular tasks without custom code. BigQuery ML fits tabular tasks where data already lives in BigQuery. Custom training fits when feature logic or architecture must be yours. Foundation models fit open ended language generation and reasoning over provided context.

The deciding question is where your advantage lives. If the value sits in proprietary labelled data, train on it. If the value sits in workflow integration, use a managed capability and invest in the surrounding system. If neither, the managed path usually wins on time to value. Exam stems embed that advantage in one clause, such as labelled examples only this company owns, or a standard task with no company specific data. Read for the advantage before debating algorithms.

### Cost, complexity, latency and scalability together

Build path choices trade four constraints at once. Cost includes per request API charges, training compute, endpoint replicas and the engineering time to operate each option. Complexity includes code, data pipelines and on call burden. Latency includes network calls, model size, token counts and batching behaviour. Scalability includes how each option behaves at ten times the traffic or data volume. A custom model that wins a benchmark in a notebook can still lose the programme decision when its endpoint needs expensive replicas to meet a response deadline.

Make the trade off explicit with a small scoring sheet per capability. Estimate monthly request volume, required response time, expected training cadence and team operating capacity. Then score each candidate path against those numbers instead of against abstract quality. The largest domain weight in this exam, scaling prototypes into models, repeatedly tests exactly this sheet. Answers that name the most powerful model regardless of constraints are usually wrong, and answers that pick the cheapest option regardless of latency or data fit are wrong for the mirror reason.

### Prototyping the shortlist before committing

Build the cheapest credible version of the top two paths per capability and compare them on representative data with the metric the business will judge. For invoices, compare a document extraction API against a small custom parser on the same forms. For defect photos, compare a general vision API against an AutoML classifier trained on company labels. The comparison usually reveals whether company data carries signal the generic path misses. Keep the loser findings, because they justify the winner to finance and stop repeat debates next quarter.

Prototype scope must include the operating shape, not only the model. A batch forecast can tolerate minutes of compute. A risk score inside a control loop cannot tolerate a slow endpoint. Test the shortlisted path at realistic concurrency and payload sizes, and record latency and error behaviour alongside quality. Promotion decisions made on quality alone routinely fail at load, and the failure arrives after the team has committed its architecture. Shortlist prototyping with operating constraints included is the cheapest insurance in the whole programme.

## How it works in practice

The lead records the decision sheet before any training starts. The code block is a simple scoring calculation the team repeats per capability, using their own volume and latency estimates.

```python
capabilities = [
    {"name": "invoice_fields", "path": "document_api",
     "requests_per_month": 40000, "max_latency_s": 5},
    {"name": "defect_photos", "path": "automl_image",
     "requests_per_month": 12000, "max_latency_s": 3},
    {"name": "failure_risk", "path": "bigquery_ml",
     "requests_per_month": 250000, "max_latency_s": 1},
]
for cap in capabilities:
    print(cap["name"], cap["path"],
          cap["requests_per_month"], "requests")
```

The sheet is deliberately plain: capability, chosen path, monthly volume and latency ceiling. Those four fields force the conversation the programme needs. Failure risk scores a quarter million times a month inside operations systems, so a per request managed API with a slow call would fail the shape even if its quality looked good. Defect photos carry company labels, which justifies AutoML training. Invoice extraction is a standard document task, so the managed API path starts. Revisit the sheet whenever volume estimates change by an order of magnitude, because the right path at prototype scale can become the wrong path at production scale.

The decision sheet earns its keep when volumes change, which they always do. Suppose defect photo volume grows from twelve thousand monthly images at launch to two hundred thousand after a second plant joins. The AutoML choice survives, because labels remain the company advantage, but the serving shape changes: batch labelling of inspection uploads may replace online calls, and managed dataset growth becomes a labelling operations problem with staffing attached. Invoice extraction volume doubling changes unit economics between per request pricing and a custom parser, yet the custom path still needs labelled forms the company may now accumulate as a byproduct. Failure risk scoring seeded at a quarter million monthly requests inside operations systems keeps favouring a trained tabular model, while a new requirement to explain scores to auditors may add explanation artefacts to the design. Revisit the sheet on volume triggers and requirement triggers alike, recording the deciding constraint each time. Teams that treat the first assignment as permanent folklore eventually operate yesterday architecture at tomorrow scale. Teams that revisit with the same four constraints keep the programme aligned as the business moves.

### Comparison

| Capability | Likely path | Deciding constraint |
| --- | --- | --- |
| Standard document fields | Managed extraction API | No proprietary labels needed |
| Company labelled photos | AutoML image model | Label definitions are the advantage |
| Forecast from tables | BigQuery ML or AutoML forecast | Data already in BigQuery |
| Open ended note summaries | Foundation model with grounding | Language behaviour, not a fixed label |
| Sensor risk score at volume | Trained tabular model on endpoint | Latency and per request cost |

The path follows from data advantage plus operating constraints. Write the deciding constraint beside each choice so future teams can revisit the decision when volumes change. A choice without its deciding constraint recorded becomes unchallengeable folklore.

```oca-lab
{
  "id": "pmle-3-1-serving-shape-branch",
  "type": "branch",
  "title": "Choose a prediction path from caller evidence",
  "start": "caller_need",
  "nodes": {
    "caller_need": {
      "prompt": "A service must score a request in 150 ms and has a measured tenfold peak. Which architecture path should the design review test?",
      "choices": [
        {
          "label": "A scheduled batch job that writes a table overnight",
          "outcome": "The output arrives after the caller needs its decision.",
          "verdict": "avoid",
          "explain": "Batch fits asynchronous table consumption. It cannot satisfy a request-time response contract, so choosing it would leave the stated caller without a timely score."
        },
        {
          "label": "An online endpoint sized and tested for peak demand",
          "next": "endpoint_gate",
          "outcome": "The serving option matches the interactive caller and measurable peak.",
          "verdict": "best",
          "explain": "The latency target and burst shape make online serving the candidate to validate. Capacity, feature access, and failure behavior still need measurement before launch."
        }
      ]
    },
    "endpoint_gate": {
      "prompt": "The endpoint meets latency in a quiet test but times out during the forecast peak. What should the owner do before launch?",
      "choices": [
        {
          "label": "Raise the timeout and declare the endpoint ready",
          "outcome": "Longer waits can hide overload without meeting the caller contract.",
          "verdict": "avoid",
          "explain": "Changing a timeout does not demonstrate throughput or a safe caller experience. Keep the gate open until peak behavior and the response contract are both addressed."
        },
        {
          "label": "Validate capacity and fallback behavior at representative peak load",
          "outcome": "The launch gate now covers both normal response and degraded behavior.",
          "verdict": "best",
          "explain": "A quiet test does not establish peak readiness. Test the expected load, confirm capacity settings, and verify that callers have an approved fallback when scoring is unavailable."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Training custom models for standard tasks that managed APIs already solve.
- Buying API behaviour for a task whose value lies in proprietary labels.
- Choosing on benchmark quality while ignoring latency at real volume.
- Forgetting operating cost and on call burden in the comparison.
- Never revisiting the choice when volume grows by an order of magnitude.
:::

:::exam-lens Exam focus
- Assign build paths from task shape and data advantage.
- Score cost, complexity, latency and scalability together.
- Prototype the top two paths on representative data.
- Include operating shape in prototype tests.
- Record the deciding constraint for each choice.
:::

## Summary

- Task shape and data advantage select the build path.
- Cost, complexity, latency and scale trade together.
- Managed paths fit standard tasks without custom data.
- Custom training fits proprietary signals and logic.
- Prototype shortlists under operating constraints.
