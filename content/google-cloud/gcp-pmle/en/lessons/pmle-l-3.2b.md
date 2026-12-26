---
id: pmle-l-3.2b
exam: gcp-pmle
exam_version: "Professional Machine Learning Engineer exam guide with Gemini Enterprise Agent Platform"
objective_ids: [pmle-3.2]
lang: en
title: "Hyperparameter tuning and metric driven training decisions"
summary: "Tuning searches defined settings within a budget. The promotion metric must match the business decision. Untouched data guards against tuning overfitting. Study winners still pass the promotion gate. Stop rules protect training budget."
origin: ai-draft
sources:
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/machine-learning/training/hyperparameter-tuning-overview
    title: "Overview of hyperparameter tuning (Gemini platform)"
    checked: 2026-12-10
    expect: ["Overview of hyperparameter tuning"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/machine-learning/evaluation/introduction
    title: "Model evaluation in Gemini platform (Google Cloud)"
    checked: 2026-12-10
    expect: ["Model evaluation in Gemini platform"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/machine-learning/experiments/intro-vertex-ai-experiments
    title: "Introduction to Gemini platform Experiments (Google Cloud)"
    checked: 2026-12-10
    expect: ["Introduction to Gemini platform Experiments"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A credit model improves a little every week as engineers tweak settings by intuition. Compute spend climbs, reviewers cannot reproduce the champion and finance asks when tuning stops. The ML lead introduces a tuning study: a defined search space, a trial budget, the held out metric that governs promotion and a parallel or sequential strategy chosen for wall clock time. The study must end with a setting the team can defend, not merely a number nobody can reproduce.
:::


:::predict A tuning study's champion improves the selected validation metric by 0.4 points after 80 trials, but an untouched time period shows no gain over the default; should the lead expand the search budget?
Answer: No. Treat the apparent gain as unsupported on the untouched period, keep the simpler default unless further evidence changes the decision, and redirect the budget toward data or evaluation gaps rather than expanding a search that has not cleared its promotion margin.
:::

## What you need to know

### Search spaces and trial budgets

Hyperparameter tuning searches the settings a model family exposes, such as learning rate, regularisation strength, tree depth or layer sizes, within ranges you define. Each trial trains and evaluates one configuration, and the study keeps the best by the chosen metric. The platform tuning overview frames the job as automating that search across trials. Budget the search deliberately: trials cost training time and money, and wide ranges over many parameters multiply cost quickly. Start with the parameters prior experiments suggest matter, and widen only where evidence supports it.

Trial count and early stopping interact. A study that trains every trial to full epochs wastes budget on poor configurations. Where the framework supports it, intermediate metrics can prune weak trials. Define the promotion metric on held out data before the study starts, so nobody tunes toward training loss or a convenient metric discovered afterwards. Record the full search space and budget in the experiment record. A champion setting without its search context cannot be judged for luck, and lucky settings often regress on the next data period.

### Choosing strategies and metrics

Parallel trials finish faster in wall clock time and cost more simultaneously. Sequential trials learn from earlier results before choosing later ones, which suits expensive training and adaptive search methods. The right choice follows trial cost, deadline and budget rather than fashion. Metrics need equal care. Classification studies should optimise the metric tied to the operating decision, such as recall at a fixed false positive budget or the cost weighted error. Regression studies should optimise error in units the business feels, and forecasting studies should compare against the seasonal baseline.

Guard against tuning overfitting. A search that evaluates hundreds of configurations on one held out set gradually overfits that set, because the winner exploits its quirks. Keep a final untouched test period for the promotion decision, or rotate evaluation periods between study rounds. Report the champion alongside a simple default configuration on the untouched data. If the tuned champion barely beats the default there, the honest conclusion is that tuning bought little and the simpler setting should ship with its lower operational risk.

### From study winner to production setting

The study output is a configuration, not a model deployment. Retrain the winning configuration on the approved training data, register the artefact as a version, and evaluate through the normal promotion gate. Log the study identity, search space, budget and winning parameters in the experiment record so the setting remains auditable. Production retraining later should reuse the documented configuration unless a new study justifies a change. Silent setting changes during retrains are a common cause of unexplained quality movement.

Stop rules protect budget. Predeclare the improvement margin that justifies another study round, such as beating the incumbent by a stated amount on untouched data. When rounds stop clearing the margin, redirect spend to data quality, features or evaluation coverage, which usually buy more quality per unit cost than additional search breadth. The exam rewards this stopping judgement: tuning is a tool with diminishing returns, and recognising the flat part of the curve is a senior engineer skill.

## How it works in practice

The study plan is written as configuration before any trial runs. The snippet shows the governance record the lead attaches to the experiment, with the search space, budget and promotion metric fixed in advance.

```python
study = {
    "experiment": "credit-risk-tuning",
    "promotion_metric": "recall_at_fixed_flag_rate",
    "search": {
        "learning_rate": [0.03, 0.1, 0.3],
        "max_depth": [4, 6, 8],
    },
    "max_trials": 18,
    "final_check": "untouched_2027q1_period",
}
print(study["promotion_metric"], study["max_trials"], "trials")
```

The record fixes the metric and trial budget before results exist, which prevents metric shopping after the fact. Eighteen trials over the stated grid give the team a bounded study whose cost finance can approve. The final check field names an untouched period reserved for the promotion decision, protecting against tuning overfitting. When the study completes, log the winning parameters and the study record identifier in the experiment run, retrain the winner as a registered version, and evaluate it on the untouched period. If the margin over defaults is small there, ship the default configuration and record why.

Search strategy choice deserves a worked comparison because trial cost dominates study budgets. Suppose one full training trial takes two hours on the chosen shape. A grid of eighteen trials run sequentially consumes thirty six hours of wall clock time and the same accelerator hours. Running trials in parallel cuts wall clock time sharply while keeping accelerator hours similar, provided quota supports the concurrency. Adaptive sequential strategies can reach a given quality with fewer trials by learning from earlier results, which matters when each trial is expensive and the deadline is fixed. The lead therefore chooses strategy from three numbers: cost per trial, deadline pressure and available quota. The study record states the choice and rationale beside the search space and budget. Metric choice receives the same care: a threshold dependent metric such as recall at a fixed flag rate should be computed on held out data per trial, at the budget the business can staff, rather than optimised on a ranking metric nobody operates. Studies governed this way end with settings that survive untouched data and finance review alike.

### Comparison

| Study element | Fixed in advance | Failure it prevents |
| --- | --- | --- |
| Promotion metric | Held out business metric | Tuning toward training loss |
| Search space and budget | Parameters, ranges, trial count | Unbounded compute spend |
| Strategy | Parallel or sequential by cost | Deadline missed by the search |
| Final check data | Untouched later period | Winner overfits the tuning set |
| Stop rule | Margin for another round | Endless tuning theatre |

Good tuning governance is mostly decided before the first trial. Metric, budget, untouched check data and stop rule turn a search into an auditable experiment. Teams that fix those four items get defensible settings; teams that improvise get expensive opinions.

:::warning Common pitfalls
- Optimising training loss or a metric nobody uses for the decision.
- Unbounded search spaces that burn budget on flat returns.
- Selecting the winner on the same data used for hundreds of trials.
- Retraining the winner with silently changed settings.
- Running study after study with no predeclared stop margin.
:::

:::exam-lens Exam focus
- Define search space, budget and promotion metric in advance.
- Choose parallel or sequential trials from cost and deadline.
- Reserve untouched data for the final promotion check.
- Log the study context beside the winning parameters.
- Stop when rounds stop clearing the improvement margin.
:::

## Summary

- Tuning searches defined settings within a budget.
- The promotion metric must match the business decision.
- Untouched data guards against tuning overfitting.
- Study winners still pass the promotion gate.
- Stop rules protect training budget.
