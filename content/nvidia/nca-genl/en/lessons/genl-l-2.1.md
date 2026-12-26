---
id: genl-l-2.1
exam: nca-genl
exam_version: "not stated on the page"
objective_ids: [genl-2.1]
lang: en
title: "Comparing models with statistical performance metrics"
summary: "Metrics are error costs written formally; choose them from the decision, before seeing results. Loss functions shape training; explained variance compares against predicting the mean. Precision prices false alarms, recall prices misses, and F1 balances them. Honest comparisons freeze inputs and scoring, then report spreads and sample sizes. Decisions recorded with rules and margins can be revisited; preferences cannot."
origin: ai-draft
sources:
  - url: https://docs.nvidia.com/deeplearning/frameworks/
    title: "NVIDIA Deep Learning Frameworks (NVIDIA)"
    checked: 2026-12-10
    expect: ["pytorch", "tensorflow"]
  - url: https://www.nvidia.com/en-us/learn/certification/generative-ai-llm-associate/
    title: "NVIDIA Generative AI LLM Certification Exam (NCA-GENL) (NVIDIA)"
    checked: 2026-12-10
    expect: ["generative ai llm", "core machine learning and ai knowledge"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
Two candidate models summarise the same evaluation set. Model A wins on average score, Model B wins on the metric the business actually pays for, and each sponsor quotes the number that favours their preferred model. The senior scientist asks you to define the comparison properly: metrics matched to error costs, computed identically, with uncertainty stated.
:::

:::predict In a support classifier comparison, the new model raises overall accuracy from 88% to 90% on 500 tickets. The error table shows that 18 urgent tickets were mislabeled as routine, while the old model missed 7 urgent tickets. Which metric and decision evidence should guide the review?
Prioritize the cost of urgent false negatives and compare urgent-class recall and the confusion matrix, with uncertainty across the 500-ticket sample. The two-point accuracy gain can conceal a serious operational regression. Keep the new model out of the workflow until the urgent-ticket risk meets the agreed threshold.
:::

## What you need to know

### Metrics express error costs

A metric is a formal statement of what counts as a mistake and how much each mistake costs. Loss functions quantify prediction error during training and evaluation: squared error punishes large misses heavily, absolute error treats misses proportionally, and cross entropy suits probability outputs for classification. Proportion of explained variance, often reported as R squared for regression, states how much of the target variation the model captures compared with predicting the mean. Classification metrics separate error types. Precision counts false alarms among positive predictions. Recall counts missed positives among real cases. F1 balances the two when neither dominates. Choosing the metric is a business decision expressed mathematically: a fraud system fears misses, a spam filter fears false alarms, and a churn campaign fears wasted contacts. Metrics chosen after seeing results are advocacy, not analysis.

### Computing comparisons honestly

Honest comparison fixes the dataset, the inputs, and the scoring code before either model runs. Both candidates see identical cases under identical limits, and scoring is a script, not a manual judgement per model. Report the distribution, not only the mean: medians, spreads, and the worst segment reveal behaviour averages hide. State sample sizes, because a difference on thirty cases is noise wearing a lab coat. Where scoring involves human or model judges, measure judge agreement and keep the judge fixed across candidates. Record configuration hashes or version strings for both models so the comparison can be rerun after a dispute. The comparison artefact is a table a sceptic can reproduce. Anything less invites the sponsors to keep quoting favourite numbers.

### Explained variance and regression style tasks

Proportion of explained variance answers a specific question: how much better is this model than guessing the average every time. An R squared near one means the model captures most variation. Near zero means it barely beats the mean. Negative values mean it is worse than guessing the mean, which happens legitimately on shifting data and should be reported, not hidden. Related measures such as mean absolute error state error in the units of the target, which business readers often prefer. For LLM tasks scored numerically, such as quality ratings, explained variance style thinking still applies: compare against the trivial baseline of a constant rating before celebrating. A model that cannot beat the average answer has learned nothing measurable, however sophisticated its architecture sounds in a presentation.

### Deciding under uncertainty

Model selection rarely ends with a clean winner. Decide with the decision cost in view: if Model B costs three times more per call and wins by a margin inside judge noise, Model A is the rational choice. If the margin concentrates in the segment that matters, weight that segment explicitly and say so. Pre-register the selection rule where stakes justify it: the model with higher recall at the fixed precision floor wins, subject to latency and cost ceilings. Uncertainty belongs in the report as intervals or at least sample sizes and score spreads. A decision recorded with its rule and its numbers can be revisited when data grows. A decision recorded as preference cannot. Statistical comparison is how an associate level analyst earns a voice in model debates.

### Putting uncertainty inside the comparison

A metric difference without uncertainty is an invitation to argue about noise. Attach sample sizes to every score, and where the comparison matters, estimate how much the margin would wobble on a fresh sample of the same size. Simple resampling over the evaluation records gives a practical sense of that wobble without heavy machinery. Segment the comparison as well, because a candidate can win overall while losing badly in the one segment the business depends on. When human or model judges score outputs, measure judge agreement on a shared subset and keep the judge fixed across candidates, otherwise the comparison partly measures the judge. Record the selection rule before scoring where stakes justify it, including cost and latency ceilings beside the primary metric. Close the report with the margin stated against its uncertainty, not as bare decimal places. Senior scientists trust comparisons that admit their own limits. That trust is what gets the chosen model funded and shipped.

## How it works in practice

Settle the model dispute with a written comparison. First, agree the decision cost: executed actions, wasted contacts, or missed cases, and pick the primary metric that expresses it. Second, freeze the evaluation set and scoring script, then run both models under identical limits. Third, report primary and secondary metrics with sample sizes and segment breakdowns, plus cost and latency per thousand calls. Fourth, apply the pre-agreed selection rule and record the margin against judge or sampling noise. Fifth, file the comparison table, configurations, and the decision rule where the senior scientist can audit them. The sponsor debate ends because both sides agreed to the metric before seeing the numbers. That agreement, arranged in advance, is the analyst craft this objective examines.

```python
# Precision, recall, and F1 from confusion counts (illustrative)
tp, fp, fn = 84, 16, 36
precision = tp / (tp + fp)
recall = tp / (tp + fn)
f1 = 2 * precision * recall / (precision + recall)
print(f"precision {precision:.3f} recall {recall:.3f} F1 {f1:.3f}")
```

### Comparison

| Metric | Answers | Watch out for |
| --- | --- | --- |
| Accuracy | Fraction of all predictions correct | Majority class shortcuts on imbalanced data |
| Precision | Of flagged cases, how many are real | High precision can hide many misses |
| Recall | Of real cases, how many were flagged | High recall can flood reviewers with false alarms |
| F1 score | Balance of precision and recall | Hides which error dominates |
| Explained variance | Improvement over predicting the mean | Negative values are real findings, not bugs |


```oca-lab
{
  "id": "genl-2-1-urgent-class-metrics-branch",
  "type": "branch",
  "title": "Review the classifier change",
  "prompt": "Use ticket impact and comparison evidence to decide whether a model is ready for operational use.",
  "start": "headline",
  "nodes": {
    "headline": {
      "prompt": "A new support classifier scores 90% accuracy versus 88% for the existing model on 500 tickets. It misses 18 urgent tickets, while the existing model misses 7. What should lead the review?",
      "choices": [
        {
          "label": "Compare urgent-class recall and false-negative counts against the agreed risk threshold, with the confusion matrix and sample uncertainty visible.",
          "next": "decision",
          "verdict": "best",
          "outcome": "The review reflects the cost of urgent errors",
          "explain": "Overall accuracy weights each ticket equally and hides the operational cost of an urgent ticket labeled routine. The class-specific errors and uncertainty are directly relevant to readiness."
        },
        {
          "label": "Approve the new model because the overall accuracy increased by two percentage points.",
          "verdict": "avoid",
          "outcome": "A headline metric masks a high-impact regression",
          "explain": "The new model misses more than twice as many urgent tickets in this sample. Approval based on accuracy alone ignores the error type that can delay escalation."
        }
      ]
    },
    "decision": {
      "prompt": "Urgent recall is below the team's threshold, and the sample contains only 500 tickets from one month. What is the responsible next action?",
      "choices": [
        {
          "label": "Deploy broadly and monitor the weekly accuracy dashboard for movement.",
          "verdict": "avoid",
          "outcome": "The known urgent-ticket risk reaches production",
          "explain": "A broad rollout exposes users to a measured failure that already breaches the agreed threshold. Overall weekly accuracy may not surface a rare but costly urgent miss quickly."
        },
        {
          "label": "Keep the existing workflow, investigate urgent-ticket examples, and collect a larger time-spanning evaluation before reconsidering deployment.",
          "verdict": "best",
          "outcome": "The decision is bounded by the unresolved risk",
          "explain": "The current evidence does not meet the urgent-class requirement, and one month may not cover shifts in ticket mix. Reviewing errors and extending the sample address both gaps before a deployment decision."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Picking the metric after results: Post hoc metric shopping makes every model a winner. Agree the primary metric and selection rule before scoring.
- Accuracy on imbalanced data: Always predicting the majority class inflates accuracy while catching nothing. Use precision, recall, and counts.
- Means without spreads: Average scores hide catastrophic segments. Report distributions and per segment results.
- Ignoring judge variance: Model scored evaluations drift with the judge. Fix the judge, measure agreement, and state noise levels.
- Hiding negative results: Explained variance below zero or a losing baseline comparison is a finding. Report it; suppression destroys trust.
:::

:::exam-lens Exam focus
- Define loss functions and explained variance, and state what each punishes or compares against.
- Separate precision, recall, and F1 by which error each one prices.
- Explain honest comparison: frozen inputs, identical scoring, distributions, sample sizes, recorded configurations.
- Apply a pre-agreed selection rule that includes cost and latency ceilings beside the primary metric.
:::

## Summary

- Metrics are error costs written formally; choose them from the decision, before seeing results.
- Loss functions shape training; explained variance compares against predicting the mean.
- Precision prices false alarms, recall prices misses, and F1 balances them.
- Honest comparisons freeze inputs and scoring, then report spreads and sample sizes.
- Decisions recorded with rules and margins can be revisited; preferences cannot.
