---
id: pmle-l-2.3
exam: gcp-pmle
exam_version: "Professional Machine Learning Engineer exam guide with Gemini Enterprise Agent Platform"
objective_ids: [pmle-2.3]
lang: en
title: "Tracking experiments with Agent Platform Experiments"
summary: "Experiments group runs with parameters, metrics and artefacts. Init names the experiment for the session. Autologging covers supported frameworks, manual logging covers the rest. Data identifiers make metrics auditable. Promotion cites the winning run record."
origin: ai-draft
sources:
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/machine-learning/experiments/intro-vertex-ai-experiments
    title: "Introduction to Gemini platform Experiments (Google Cloud)"
    checked: 2026-12-10
    expect: ["Introduction to Gemini platform Experiments"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/machine-learning/experiments/run-training-job-experiments
    title: "Run training job with experiment tracking (Google Cloud)"
    checked: 2026-12-10
    expect: ["Run training job with experiment tracking"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/machine-learning/model-registry/introduction
    title: "Introduction to Model Registry (Gemini platform)"
    checked: 2026-12-10
    expect: ["Introduction to Model Registry"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A lending team runs dozens of notebook experiments a month and promotes models by memory. Nobody can say which feature set produced the model now scoring applications, or which run the champion metrics came from. The lead adopts Agent Platform Experiments: every serious run logs parameters, metrics and artefacts under a named experiment. The team needs the logging pattern for notebooks and training jobs, plus rules for naming runs so comparisons stay meaningful.
:::


:::predict Run `trial-17` has the best validation score, but its record omits the feature table version while `trial-12` has a slightly lower score and complete data, parameter, metric, and model artifact links; which run is promotion-ready and what must happen next?
Answer: Neither score alone makes a run ready. Re-run the candidate using an identified feature table and comparable held out evaluation, then register that exact reproducible artifact and connect its experiment run to the promotion ticket.
:::

## What you need to know

### Experiments, runs and what to log

Agent Platform Experiments helps track and analyse model architectures, hyperparameters and training environments, letting you track steps, inputs and outputs of an experiment run. The hierarchy is simple: an experiment groups related runs, and each run records parameters, metrics and artefacts for one attempt. Log the parameters that define the attempt, such as feature table version, split dates and model settings, and the metrics that judge it on held out data. Artefacts include the trained model files or references and reports the team reviews. A run record should let a reviewer rebuild the attempt or at least understand exactly what was tried.

Initialisation names the experiment for the session. In Python, aiplatform.init can carry the experiment name, and ExperimentRun records the individual attempt within it. Manual logging through the SDK logging calls suits custom scripts, while automatic logging supports several popular frameworks so parameters and metrics flow without hand written calls at every step. Choose manual logging deliberately for the metrics your framework does not capture, such as a business cost metric computed on the evaluation set. The point is completeness of the run record, not the mechanism used to fill it.

### Autologging and manual logging

Automatic logging captures framework parameters and metrics for supported libraries including scikit learn, XGBoost, LightGBM, PyTorch Lightning and Keras according to the tracking documentation. That coverage makes adoption cheap for teams already using those frameworks in training jobs. Manual logging through aiplatform.log_params and aiplatform.log_metrics covers everything else and the metrics that matter most, which are usually computed by your evaluation code rather than by the framework. Many strong setups combine both: framework autologs the training curve, and manual calls log the held out business metric and data version identifiers.

Logging discipline beats logging volume. Record the data identifiers first, because a metric without its dataset version is unauditable. Then record model parameters, then held out metrics, then artefacts worth keeping. Avoid logging secrets, raw customer rows or credentials as parameters. Run names should state the change being tested, such as a feature table version or a threshold setting, so the experiment view reads like a lab notebook. A run named final version two tells the next engineer nothing, and months later that silence costs a rebuild.

### Comparing runs and promoting winners

Experiments earn their keep at comparison time. Sort runs by the held out metric that matches the business decision, inspect the parameter differences behind the best few, and check that the winner did not win by leakage or a lucky split. Pipeline runs and training jobs can attach to experiments as well, so promoted production training follows the same record keeping. When a run wins, register that exact model version in Model Registry and reference the run record in the promotion ticket. The chain from experiment run to registry version to endpoint deployment is the audit trail reviewers ask for.

Comparisons also need a stop rule. If the last several runs move the metric within noise, more tuning is theatre and the team should improve data or accept the current model. Keep the losing runs: they document paths already explored and stop repeat experiments. Prune artefacts by storage policy, but keep the parameter and metric records that explain decisions. Experiment tracking is institutional memory with a query interface, and its value compounds exactly when staff rotate.

## How it works in practice

The snippet initialises an experiment, creates a run, and logs parameters and held out metrics manually. The same calls work in a notebook session and inside a training script.

```python
import aiplatform

aiplatform.init(
    project="lending-project",
    location="us-central1",
    experiment="default-risk-baseline",
)
run = aiplatform.ExperimentRun.create("features-v3-split-2026-10")

aiplatform.log_params({
    "feature_table": "applications_features_v3",
    "train_until": "2026-09-30",
    "model": "logistic_regression",
})
aiplatform.log_metrics({
    "eval_recall_at_budget": 0.61,
    "eval_precision": 0.44,
})
aiplatform.log_params({
    "model_artifact_uri": "gs://lending-models/run-model-v3",
})
```

Read the run record back in the console before trusting it. The parameter set should name the feature table and split boundary, the metrics should be the held out values the team reviewed, and the artefact reference should resolve to the exact model file. If any piece is missing, fix the logging in the training script rather than annotating the console by hand. The promotion ticket then cites this run name, and Model Registry receives the model from this artefact, keeping one auditable chain from experiment to production candidate.

Run naming and parameter completeness decide whether the experiment service remains useful after the first month. A run named with the change under test, such as a feature table version or a threshold setting, lets the next engineer filter history by idea instead of opening every run. Parameter records should begin with data identifiers, because a metric attached to the wrong feature table version is worse than no metric: it looks authoritative while describing a different experiment. The team also logs the split boundary dates, since a run trained through September and evaluated in October cannot be compared with a run trained through August without noting the difference. Artefact references close the record by naming the exact model file produced, stored in a location other runs cannot overwrite. When a reviewer asks which run to trust for promotion, those four fields answer the question in one view. Teams that log only scores discover the cost later, during an incident or audit, when reconstruction depends on chat history and personal memory. The logging habit is cheap at run time and expensive to retrofit, which is why the lead enforces it from the first serious run rather than after the first promotion dispute.

### Comparison

| Record | Example content | Why reviewers ask |
| --- | --- | --- |
| Parameters | Feature table version, split dates, model settings | Rebuild or challenge the run |
| Held out metrics | Recall at the operating budget | Judge promotion honestly |
| Artefacts | Model reference and reports | Promote the exact tested file |
| Run naming | Change under test in the name | Read history without archaeology |
| Losing runs | Kept parameter and metric records | Stop repeat experiments |

A useful experiment record answers four questions without asking the author: what data, what settings, what held out result, and which exact artefact. Teams that log those four can promote, rollback and explain. Teams that log only a final score can do none of the three reliably.

```oca-lab
{
  "id": "pmle-2-3-run-review-branch",
  "type": "branch",
  "title": "Review the candidate run record",
  "start": "run_record",
  "nodes": {
    "run_record": {
      "prompt": "The leading run has the highest metric, but its feature table version is blank. What should the reviewer do first?",
      "choices": [
        {
          "label": "Promote the top metric and add the data version later",
          "outcome": "The promotion decision cannot be reproduced from the run record.",
          "verdict": "avoid",
          "explain": "A later note cannot prove which data produced the model already selected. Keep the candidate out of promotion until the run context is complete."
        },
        {
          "label": "Identify the data version and rerun comparable evaluation",
          "next": "promotion_check",
          "outcome": "The candidate record becomes auditable before its score is compared.",
          "verdict": "best",
          "explain": "A metric without a data identifier cannot establish what was trained or whether the comparison used equivalent rows. Resolve lineage and run the fixed evaluation before relying on rank."
        }
      ]
    },
    "promotion_check": {
      "prompt": "The rerun is reproducible and ties the baseline on the agreed held out metric. What should the lead do?",
      "choices": [
        {
          "label": "Start a much wider search immediately",
          "outcome": "The team spends more without evidence that extra tuning matters.",
          "verdict": "avoid",
          "explain": "A tie on the agreed gate does not justify an unbounded search. Preserve both records and review data or feature gaps before setting a new, budgeted study."
        },
        {
          "label": "Keep the incumbent and record the stopping decision",
          "outcome": "The current production choice remains supported and the next step is explicit.",
          "verdict": "best",
          "explain": "When the candidate does not clear the promotion criterion, retain the incumbent and document the evidence and stop rule. A new experiment needs a specific hypothesis and budget."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Promoting models from memory with no run record linking data and artefact.
- Logging training metrics while omitting the held out business metric.
- Run names that conceal the change under test.
- Logging secrets or raw sensitive rows as run parameters.
- Deleting losing runs and repeating experiments the team already ruled out.
:::

:::exam-lens Exam focus
- Log data identifiers, parameters, held out metrics and artefacts.
- Use autologging where supported and manual logging for business metrics.
- Name runs by the change under test.
- Promote the exact artefact from the winning run.
- Keep losing run records as institutional memory.
:::

## Summary

- Experiments group runs with parameters, metrics and artefacts.
- Init names the experiment for the session.
- Autologging covers supported frameworks, manual logging covers the rest.
- Data identifiers make metrics auditable.
- Promotion cites the winning run record.
