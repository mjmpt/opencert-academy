---
id: genl-l-1.5
exam: nca-genl
exam_version: "not stated on the page"
objective_ids: [genl-1.5]
lang: en
title: "Machine learning fundamentals for LLM work"
summary: "Features are measurable inputs available at decision time; leakage from future information destroys honest scores. Train, validation, and test sets have separate jobs, and the test set is used once. Cross validation rotates validation folds so small datasets still yield stable estimates. Model comparison needs shared inputs, error aware metrics, and recorded configurations. Overfitting memorises training data; generalisation to fresh data is the goal every split protects."
origin: ai-draft
sources:
  - url: https://docs.nvidia.com/deeplearning/frameworks/
    title: "NVIDIA Deep Learning Frameworks (NVIDIA)"
    checked: 2026-12-10
    expect: ["pytorch", "tensorflow"]
  - url: https://www.nist.gov/itl/ai-risk-management-framework
    title: "AI Risk Management Framework (NIST)"
    checked: 2026-12-10
    expect: ["ai risk management framework"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
An LLM summarizer project stalls because nobody can say whether the new model is actually better than the old one. The team has a pile of scores from a single test file, no feature definitions for the routing classifier that picks the model size, and strong opinions instead of evidence. The senior data scientist asks you to lay out the fundamentals the team should have applied first.
:::

## What you need to know

### Features and feature engineering

A feature is a measurable property of an input that a model can use. In classic machine learning, engineers design features by hand: counts, ratios, timestamps, categories converted to numbers. Feature engineering covers creating, cleaning, and encoding these inputs. For text, features range from word counts and readability scores to embeddings produced by a neural model. For LLM systems, feature thinking still applies around the model: prompt length, document type, language, customer tier, and retrieval scores all feed routing and evaluation decisions. Good features are stable, available at decision time, and honest about leakage. A feature computed from information that only exists after the outcome, such as refund issued flags predicting churn, leaks the future into training and produces fantasy accuracy that collapses in production.

### Training, validation, and test discipline

Supervised learning trains on labelled examples and generalises to new inputs. The dataset is split into training data for fitting, validation data for choices such as model selection and thresholds, and test data for the final untouched estimate. Using the test set to make choices contaminates it: after enough peeks, the test score describes the team tuning process rather than the model. Cross validation strengthens small datasets by rotating which fold acts as validation, so every record serves in validation once and the estimate averages several runs. It costs compute and bookkeeping, and it repays both with estimates that survive contact with new data. For LLM evaluation, the same discipline applies with prompt sets: tune prompts on a development set, then judge once on a held out set.

### Model comparison

Model comparison needs a shared task, a shared dataset, and metrics matched to the cost of errors. Accuracy alone misleads when classes are imbalanced: a classifier that always predicts the majority class can score highly while catching nothing. Precision and recall separate the cost of false alarms from the cost of misses, and teams choose between them based on which error hurts more. Loss functions express the same idea during training by penalising wrong predictions with different weights. For LLM outputs, comparison adds faithfulness, groundedness, and instruction following measures, often scored by a judge model or human raters on a fixed set. Compare candidates on identical inputs with identical limits, record the full configuration, and prefer the simplest model that meets the requirement. A bigger model that wins by a margin inside measurement noise has not won anything.

### Overfitting and generalisation

Overfitting happens when a model memorises training specifics instead of learning transferable patterns. Symptoms include excellent training scores and poor scores on fresh data. Causes include too many features for the data volume, training for too long, and tuning against the test set. Defences include held out validation, cross validation, simpler models, regularisation, and more representative data. Underfitting is the opposite failure: the model is too simple or too poorly trained to capture the pattern, and both training and test scores stay low. Generalisation is the whole point of machine learning, and every technique in this lesson exists to protect it. The mature habit is suspicion: any score without a described split, a baseline, and a metric rationale is marketing, not evidence.

### Always run the trivial baseline first

Every model comparison should start with the trivial baseline that needs no training at all. For classification, that baseline predicts the majority class or a sensible rule based on one obvious field. For regression style tasks, it predicts the mean or a constant rating. For routing and scoring tasks around LLMs, it can be a fixed heuristic such as always using the smaller model. The baseline does two jobs at once. It exposes imbalanced data, where a useless model can post an impressive accuracy figure, and it sets the minimum bar any sophisticated candidate must clear to justify its cost and complexity. Report candidate scores as improvement over baseline, in the units decision makers care about, alongside latency and cost. A candidate that barely beats the trivial baseline has not earned deployment, however elegant its architecture. Senior data scientists respect baseline discipline because it converts enthusiasm into arithmetic.

## How it works in practice

Apply the fundamentals to the summarizer dispute. First, freeze a development set for prompt and model choices and a separate test set that nobody tunes against. Second, define the comparison metrics before running anything: faithfulness, presence of decisions and deadlines, and length discipline, each scored the same way for both models. Third, run both models on identical transcripts with identical length limits and record latency and cost per transcript. Fourth, where a classifier routes transcripts by length and type, list its features and check each one for leakage. Fifth, report the comparison with confidence intervals or at least score distributions, not only averages. The bigger model may still win, but now the win is evidence the team can defend in a budget meeting, and the routing features give the next improvement a concrete place to start.

```python
# Three fold cross validation sketch with plain lists (illustrative)
records = list(range(12))
folds = [records[i::3] for i in range(3)]

for k, fold in enumerate(folds):
    train = [r for j, f in enumerate(folds) if j != k for r in f]
    print(f"fold {k}: train size {len(train)}, validation size {len(fold)}")
```

### Comparison

| Concept | Purpose | Classic mistake |
| --- | --- | --- |
| Feature engineering | Turn raw inputs into usable signals without leakage | Using future information as a feature |
| Validation split | Choose models and thresholds honestly | Tuning on the test set |
| Cross validation | Stable estimates on small datasets | One lucky split reported as truth |
| Precision and recall | Separate false alarm cost from missed case cost | Accuracy only on imbalanced data |
| Overfitting control | Protect generalisation to fresh data | Memorising training specifics |

```oca-lab
{
  "id": "genl-1-5-split-integrity",
  "type": "branch",
  "title": "Repair the evaluation split",
  "prompt": "Choose an evaluation plan using the observed customer overlap and the deployment decision.",
  "start": "partition",
  "nodes": {
    "partition": {
      "prompt": "A routing model has 96 percent accuracy, but the same customers appear in training and test rows. What is the next defensible step?",
      "choices": [
        {"label": "Rebuild partitions by customer group, keep the test set untouched during selection, and compare against a simple baseline.", "verdict": "best", "next": "metrics", "outcome": "The evaluation reduces identity leakage", "explain": "Grouping prevents records from one customer teaching the model about that customer before evaluation. Keeping the test set untouched preserves an independent final check."},
        {"label": "Keep the random split and add more model layers to improve the score further.", "verdict": "avoid", "outcome": "The source of optimistic evaluation remains", "explain": "More capacity can memorize customer-specific patterns and widen the gap between test results and real deployment. Fix the partition before changing model complexity."}
      ]
    },
    "metrics": {
      "prompt": "The grouped evaluation is complete. Errors are costly when urgent requests route to the wrong queue. Which report best supports the operational decision?",
      "choices": [
        {"label": "Report the chosen error-sensitive metrics, confusion counts, performance by request segment, and the baseline on the same held-out groups.", "verdict": "best", "outcome": "The team can see both overall and costly failure modes", "explain": "Metrics should reflect the cost of missed urgent work. Segment results and a shared baseline help reviewers judge practical value beyond one headline score."},
        {"label": "Report only the highest average accuracy from the model search and omit segment counts for brevity.", "verdict": "avoid", "outcome": "The decision hides operationally important errors", "explain": "Average accuracy can conceal a weak urgent-request segment and model selection may overfit repeated validation. Show error counts and relevant segment behavior."}
      ]
    }
  }
}
```

:::warning Common pitfalls
- Tuning on the test set: Repeated peeking turns the test set into training data. Freeze it and judge once at the end.
- Accuracy on imbalanced data: A majority class shortcut scores well and catches nothing. Report precision, recall, and the confusion counts.
- Leaky features: Features derived from outcomes leak the future and inflate scores. Every feature must exist before the decision it informs.
- One split, strong conclusions: A single lucky split misleads. Cross validation or repeated splits give estimates with known stability.
- Comparing models on different inputs: Different prompts, lengths, or limits make the comparison meaningless. Identical conditions or no conclusion.
:::

:::exam-lens Exam focus
- Define feature engineering and name leakage as its cardinal sin: no feature may use information from after the decision point.
- Explain train, validation, and test roles, and why the test set must stay untouched during tuning.
- Describe cross validation as rotated validation folds that stabilise estimates on small datasets.
- Choose metrics by error cost: precision for false alarms, recall for misses, and loss functions that weight errors during training.
:::

:::predict A routing classifier scores 96 percent on a random test split. Inspection shows each customer has multiple rows, and rows for the same customer appear in both train and test. Can the team use this score to approve deployment?

No. Customer overlap leaks identity-specific information across the split and makes the score optimistic. Group records by customer so a customer appears in only one partition, preserve the deployment time boundary if relevant, and evaluate against a baseline with metrics suited to the decision.
:::

## Summary

- Features are measurable inputs available at decision time; leakage from future information destroys honest scores.
- Train, validation, and test sets have separate jobs, and the test set is used once.
- Cross validation rotates validation folds so small datasets still yield stable estimates.
- Model comparison needs shared inputs, error aware metrics, and recorded configurations.
- Overfitting memorises training data; generalisation to fresh data is the goal every split protects.
