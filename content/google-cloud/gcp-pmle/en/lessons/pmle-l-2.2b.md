---
id: pmle-l-2.2b
exam: gcp-pmle
exam_version: "Professional Machine Learning Engineer exam guide with Gemini Enterprise Agent Platform"
objective_ids: [pmle-2.2]
lang: en
title: "The prototyping workflow: baselines, small experiments and clean promotion"
summary: "Baselines turn modelling into measured improvement. Clean state makes notebook results believable. Frozen tables make runs reproducible. Thresholds connect scores to operating cost. Error clusters guide the next data fix."
origin: ai-draft
sources:
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/notebooks/workbench/introduction
    title: "Introduction to Agent Platform Workbench (Google Cloud)"
    checked: 2026-12-10
    expect: ["Introduction to Agent Platform Workbench"]
  - url: https://docs.cloud.google.com/bigquery/docs/model-overview
    title: "Model creation workflow in BigQuery ML (Google Cloud)"
    checked: 2026-12-10
    expect: ["Model creation workflow"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/machine-learning/evaluation/introduction
    title: "Model evaluation in Gemini platform (Google Cloud)"
    checked: 2026-12-10
    expect: ["Model evaluation in Gemini platform"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A pricing team has a notebook that sometimes beats the current price book and sometimes crashes on a missing column. The product manager asks for a model next month. The ML engineer proposes a disciplined prototype sprint: reproduce the current price book as a baseline, build one clean feature table, train one simple model, evaluate on later quotes, and only then consider complexity. The team needs a workflow that converts notebook exploration into a promotion candidate without heroics.
:::


:::predict The churn prototype reports stronger ranking on a random split, but the latest month is absent from evaluation and the largest misses cluster among customers with recent support contacts; what should the lead require before approval?
Answer: Compare the baseline and candidate on the same later time period, inspect the support-contact error cluster with domain staff, and record whether it needs a feature change or an accepted limitation before a scripted rerun is considered for promotion.
:::

## What you need to know

### Baseline first, always

A baseline is the simplest defensible predictor: the current price book rule, the recent average, or the majority outcome. It converts modelling from a contest of opinions into a measured improvement claim. Build the baseline on the same evaluation rows as every candidate model, so the comparison is honest. In notebook work, implement the baseline in the same feature table and scoring path as the model, not in a separate spreadsheet with subtly different rows. Many prototype arguments dissolve when both approaches face identical later period data.

Baselines also expose data problems early. If the recent average forecast is hard to beat, the signal may be weak, the labels may be noisy, or the feature table may leak less than the notebook claimed. Each of those findings saves the team from tuning a phantom. Record baseline metrics in the experiment log from day one. When a stakeholder later asks what the model buys, the answer is a measured delta over the baseline on future data, stated in business units such as price error or missed defaults.

### Small experiments with clean state

Prototyping speed comes from small, clean experiments: one feature table, one split rule, one model change per run. Restart the kernel and run top to bottom before trusting a notebook result, because out of order cell execution hides dependencies that production code will not have. Keep data reads in the notebook identical to the queries the pipeline will run, including date filters and point in time joins. A prototype that reads a hand cleaned local file cannot promote, however impressive its metrics look in the session.

Version the artefacts a run depends on: feature table definition, label definition, split dates and code version. Store outputs with those identifiers so a result can be reproduced or challenged. When an experiment wins, the promotion candidate is the scripted version of that run, executed fresh, tracked in the experiment service and evaluated on the held out period. Notebook exploration finds the direction. Scripted reruns prove the result was never an artefact of session state.

### Evaluating like the business will judge

Offline metrics need translation into business consequences before promotion. For pricing, report error in currency units and the share of quotes where the model would have moved the price enough to change the outcome. For churn, report how many true churners the save team catches at the offer budget they actually have. Thresholds turn probabilities into actions, so prototype evaluation should sweep the operating threshold and show cost at each setting. A model with a lovely ranking metric can still lose money at the only threshold the business can staff.

Error review closes the prototype. Sample the largest misses and read them with domain staff. Pricing misses that cluster on a new vehicle type point to missing segments in training. Churn misses that cluster among customers who contacted support point to a feature the table lacks. Each cluster becomes either a data fix, a feature addition or an accepted limitation recorded in the model card. Promotion without an error review ships unknowns; promotion after one ships known limits with owners.

## How it works in practice

The sprint notebook follows a fixed cell order: load the frozen feature table, score the baseline, train the simple model, evaluate both on the later period, then sample errors. The snippet evaluates the baseline rule in SQL so the comparison shares rows exactly.

```sql
SELECT
  AVG(ABS(final_price - baseline_price)) AS baseline_mae,
  COUNT(*) AS evaluated_quotes
FROM `pricing_ml.evaluation_quotes`
WHERE quote_date >= DATE '2026-10-01';
```

The baseline metric is computed over the evaluation window before any model is trained. Later cells in the notebook train the candidate and compute the matching error over the same evaluation_quotes table, so the improvement claim rests on identical rows. If the candidate cannot beat the baseline mean absolute error, the sprint result is still valuable: the team has learned the current feature table carries little pricing signal and redirects effort to data collection. Record both numbers, the split dates and the feature table version in the experiment log before the review meeting.

Threshold economics deserve one worked pass because notebooks often stop at ranking metrics that never reach a business decision. Suppose the save team can staff 4000 retention offers per month. The prototype evaluation should therefore report recall and precision at the threshold that flags roughly 4000 customers on the evaluation cohort, scaled to cohort size, rather than at the default probability cutoff the framework chooses. At that operating point the team can state cost per true churner caught and offers spent per segment. A model with a better ranking score overall can lose at the staffable threshold if its probabilities cluster poorly near the cutoff, and the threshold sweep exposes that before promotion. Error sampling then follows the same operating point: review false negatives the budget missed and false positives the budget wasted, clustered by tenure and contact channel. Clusters that match a missing feature become the next data task, while clusters that match an accepted limitation stay documented. This sequence converts notebook exploration into an operating proposal with a budget, a threshold and known failure modes. Promotion reviewers can then approve a decision system rather than admire a metric.

### Comparison

| Prototype step | Artefact produced | Promotion test |
| --- | --- | --- |
| Baseline on evaluation rows | Baseline metric in business units | Model must beat it on later data |
| Clean feature table | Versioned table definition | Script reads identical rows |
| Small model experiment | Tracked run with parameters | Reruns fresh without session state |
| Threshold sweep | Cost at staffable settings | Action fits the operating budget |
| Error review | Miss clusters with owners | Known limits recorded before launch |

The workflow converts exploration into evidence. Baselines, frozen tables, tracked reruns and business unit metrics are the four artefacts a promotion review should demand, and a notebook that produces all four has done its job.

:::warning Common pitfalls
- Starting with a complex model and no baseline to beat.
- Trusting notebook results produced by out of order cell execution.
- Prototyping on hand cleaned files the pipeline cannot reproduce.
- Reporting ranking metrics without the operating threshold and its cost.
- Promoting without reviewing the largest errors with domain staff.
:::

:::exam-lens Exam focus
- Build the baseline on identical evaluation rows.
- Restart and run notebooks top to bottom before trusting results.
- Version feature tables, labels and split dates.
- Translate metrics into business units and threshold costs.
- Review errors by cluster before promotion.
:::

## Summary

- Baselines turn modelling into measured improvement.
- Clean state makes notebook results believable.
- Frozen tables make runs reproducible.
- Thresholds connect scores to operating cost.
- Error clusters guide the next data fix.
