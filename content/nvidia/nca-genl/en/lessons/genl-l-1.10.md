---
id: genl-l-1.10
exam: nca-genl
exam_version: "not stated on the page"
objective_ids: [genl-1.10]
lang: en
title: "Traditional machine learning analyses in Python"
summary: "['Traditional models learn from engineered features; tool choice follows data shape and question.', 'Text becomes features through spaCy annotations assembled and scaled with NumPy.', 'Leakage control governs features, splits, and preprocessing order.', 'Temporal splits and naive baselines keep performance claims honest.', 'The deliverable is an auditable notebook summary tied to an operational decision.']"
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
## Scenario

A churn analysis request lands on your desk: predict which subscribers are likely to cancel, using account features in a spreadsheet and support tickets in text form. The senior data scientist expects a small, honest analysis: clean features with standard tools, train a modest model, and report performance with its limits. No LLM is required for this task, and reaching for one would be the first error.

## What you need to know

### Choosing the traditional tool

Traditional machine learning covers models that learn from structured features: regression, decision trees, random forests, and neural networks trained on numeric inputs. The toolkit in the objective, spaCy, NumPy, and Keras, illustrates the range. spaCy turns ticket text into counts, entities, and categories that become features. NumPy holds the numeric matrices and computes the array operations under every model. Keras builds neural networks in Python when relationships are too nonlinear for simpler models. Tool choice follows the data shape and the question. Tabular features with a few thousand rows usually favour tree based models or logistic regression, which train fast and explain themselves. Deep networks earn their complexity on images, audio, and raw text at scale. Reaching for the largest tool first is a career pattern, not an analysis strategy, and senior reviewers notice it immediately.

### Analysis workflow

A defensible analysis follows a fixed workflow. Define the target variable with precision: churn means cancelled within sixty days, measured at a stated snapshot date. Build features available before that snapshot to prevent leakage. Split data into training and test sets by time when the deployment is temporal, because random splits flatter models that memorise seasonal patterns. Fit the model, inspect errors by segment, and compare against a naive baseline such as predicting the majority class. Report metrics matched to the decision: if the retention team can contact only fifty accounts per week, precision at fifty matters more than global accuracy. Document seeds, package versions, and preprocessing steps. The analysis artefact is the notebook plus a one page summary a senior scientist can audit without rerunning anything.

### Text features with spaCy and NumPy

Ticket text enters the analysis through spaCy annotations. Entity counts, such as mentions of billing or cancellation near complaint words, become numeric features. Sentence splitting and tokenisation standardise the text. NumPy then assembles feature matrices and computes correlations, scaling, and train test splits with reproducible seeds. Scaling matters for models sensitive to feature magnitude, and it must be fitted on training data only, then applied to test data, or the test set leaks into preprocessing. Categorical features such as plan type need one hot or target encoding with care for rare categories. Every transformation is a potential leakage point, so the pipeline order deserves a written diagram in the notebook. Reviewers trust analyses whose transformation order they can inspect.

### From model to recommendation

A model score is not a recommendation. The analysis ends by translating performance into operational terms: how many true churners appear in the top fifty flagged accounts, what contacting them costs, and what to do when the score is uncertain. Segment results reveal where the model fails, for example new subscribers with short histories, and those segments often need different handling rather than more modelling. Limitations belong in the summary in plain language: data spans two quarters, price changes may shift behaviour, and text features depend on ticket logging discipline. Traditional analyses remain the backbone under LLM features, because routing, scoring, and evaluation all lean on the same fundamentals. Mastering them makes the LLM work around them faster and more honest.

### From notebook exploration to a defensible result

A notebook result becomes defensible when the path from raw data to claim can be replayed by someone else. Freeze the data snapshot or query that produced the records, and state row counts before and after every filter. Fit all preprocessing, including scaling and category encodings learned from data, on training records only, then apply the transforms to validation and production shaped inputs. For text features, keep the spaCy pipeline version and component settings beside the model artifact, since annotation changes alter features silently. Report a naive baseline beside every sophisticated model, and break errors down by segment so the team can see who the model serves badly. Save the notebook with executed outputs, but treat the exported model, feature list, and metric table as the real deliverables. Close with limitations in plain language: population covered, time window, leakage checks performed, and conditions that should trigger retraining. That package is what turns exploration into evidence.

## How it works in practice

Execute the churn analysis in miniature. First, define churn at a snapshot date and list every feature with the date it becomes available, rejecting anything measured after the snapshot. Second, extract ticket features with spaCy: complaint counts, billing entity mentions, and sentiment bearing terms per account. Third, assemble the matrix with NumPy, split by time, and fit scaling parameters on the training period only. Fourth, train a simple baseline and one stronger model, then compare precision in the top fifty flagged accounts, the number the retention team can actually contact. Fifth, write the one page summary: target definition, features, split method, metrics by segment, and limitations. The senior data scientist can audit every claim from the summary alone, which is the standard this objective sets.

```python
# Leakage safe scaling sketch with NumPy (illustrative)
import numpy as np

rng = np.random.default_rng(seed=7)
features = rng.normal(size=(200, 3))
train, test = features[:160], features[160:]

mean = train.mean(axis=0)
scale = train.std(axis=0)
train_scaled = (train-mean) / scale
test_scaled = (test-mean) / scale
print("train means after scaling:", train_scaled.mean(axis=0).round(3))
```

### Comparison

| Tool | Role in the analysis | Limits |
| --- | --- | --- |
| spaCy | Text annotations turned into features | Statistical models need domain adaptation |
| NumPy | Matrices, scaling, splits, correlations | No modelling judgement; it computes what it is given |
| Keras | Neural networks for nonlinear patterns | Data and compute hungry, weaker explanations |
| Tree models and logistic regression | Strong tabular baselines | Feature engineering still required |

## Common pitfalls

- Leakage through preprocessing: Scaling or encoding fitted on all data leaks test information into training. Fit transforms on training data only.
- Random splits on temporal data: Random splits let future patterns inform past predictions. Split by time for anything deployed over time.
- Largest tool first: A deep network on two thousand tabular rows adds cost without insight. Start with strong simple baselines.
- Global accuracy as the goal: Teams act on top ranked lists, not global scores. Report precision at the operationally reachable depth.
- Undocumented snapshot logic: Feature availability dates decide honesty. If reviewers cannot see them, the analysis is not defensible.

## Exam focus

- Match tools to data shape: spaCy for text features, NumPy for arrays and statistics, Keras for neural models when justified.
- Recite the workflow: target definition, leakage safe features, temporal splits, baselines, decision matched metrics.
- Explain leakage safe preprocessing: fit scaling and encodings on training data only.
- Translate scores into operational terms: precision at the contactable depth, segment failures, stated limitations.

## Summary

- Traditional models learn from engineered features; tool choice follows data shape and question.
- Text becomes features through spaCy annotations assembled and scaled with NumPy.
- Leakage control governs features, splits, and preprocessing order.
- Temporal splits and naive baselines keep performance claims honest.
- The deliverable is an auditable notebook summary tied to an operational decision.
