---
id: pde-l-4.2
exam: gcp-pde
exam_version: "standard exam guide v4.2 (version taken from the PDF title; no date printed)"
objective_ids: [pde-4.2]
lang: en
title: "Preparing data for AI and ML: training datasets and feature pipelines"
summary: "Features must be eligible at the prediction moment. Time based splits mimic deployment and prevent future leakage. Point in time correctness removes training serving skew. Label windows need full observation periods. Versioned dataset pipelines make models reproducible."
origin: ai-draft
sources:
  - url: https://cloud.google.com/vertex-ai/docs/pipelines/introduction
    title: "Introduction to Vertex AI Pipelines (Google Cloud)"
    checked: 2026-12-10
    expect: ["pipelines"]
  - url: https://cloud.google.com/aiplatform/docs/training/overview
    title: "Training overview in Vertex AI (Google Cloud)"
    checked: 2026-12-10
    expect: ["training"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A churn model team receives a warehouse table and trains proudly for a week, then discovers leakage: a feature encodes the cancellation reason recorded after churn, the training rows include customers from the future sales period, and production scoring cannot reproduce the offline features because they were computed in a notebook. The ML lead asks the data engineer to rebuild preparation with time aware splits, point in time correct features, and a pipeline that produces training data and serving features from one definition.
:::

:::predict A feature called “days since last support contact” is computed from an event table containing a contact logged two days after the prediction timestamp. Training scores are unusually strong, while production cannot know that future event. Which dataset correction is essential?
Build the feature as of each prediction timestamp and exclude events recorded later, then evaluate with a time-based holdout. The high score could reflect model skill, but the future-dated event is direct leakage evidence.
:::

## What you need to know

### Prepare datasets with the serving path in mind

ML preparation starts from the prediction moment. The features available at scoring time define what training may use. A cancellation reason recorded after churn is unavailable at prediction time, so including it manufactures offline accuracy that evaporates in production. The dataset contract therefore states the prediction event, the label definition and observation window, and the features eligible at that moment. Warehouse tables feed training through versioned datasets or views that encode these rules, rather than through ad hoc notebook extracts. Vertex AI managed datasets and training datasets support this discipline, while the data engineering duty is the contract itself. Exam stems describe suspiciously perfect offline metrics followed by production failure. Leakage in time or target is almost always the intended diagnosis.

### Splits must respect time

Random splits leak the future into training. A churn model trained on randomly shuffled rows learns from next quarter behaviour while supposedly predicting last quarter customers. Time based splits reserve the most recent period for validation and test, mimicking the deployment direction. Customer grouped splits prevent the same customer appearing in train and test when identity memorisation inflates scores. Label windows need care as well: a customer labelled non churn needs a full observation window in which churn could have been observed, or recent rows carry false negative labels. The preparation pipeline encodes split rules as code with the dataset version, so retraining reproduces the same evaluation. Exam options that shuffle rows for convenience fail the future leakage test. Options that split by time, group by entity where needed, and respect label windows pass.

### Point in time features prevent skew

Feature computation must be point in time correct: the value used for a training row is the value known at that row prediction time, not the latest warehouse value today. A feature such as lifetime spend computed with future orders leaks future information into historical rows. Feature stores exist to solve exactly this, storing versioned feature values with event timestamps and serving either online latest values or historical point in time joins. Building such joins in pipeline code with as of logic achieves the same correctness without a dedicated store, at higher maintenance cost. Training serving skew, where offline and online features diverge, is a top production failure. The exam asks for one feature pipeline serving both paths. That sentence is the point in time contract in operational dress.

### Version datasets like code

ML datasets change as sources evolve, so preparation records dataset version, feature definitions, split rules, and source snapshots identifiers together. A model trained on dataset version twelve can be compared with version thirteen, and a production incident can trace the exact training rows behind a bad model. Schema changes follow contract discipline from earlier lessons, with breaking feature changes versioned rather than silently redefined. Sampling for large training sets must stay representative or be reweighted deliberately, because convenience samples teach biased models. Vertex AI Pipelines can orchestrate dataset creation as a tracked step. The exam value is reproducibility: preparation as a versioned pipeline, not a one off export that nobody can rebuild.

### Class imbalance and sampling choices in preparation

Preparation also decides how rare positive outcomes are represented. Churners at two percent of customers produce training sets where a model scores highly by predicting never churn, unless sampling, weighting, or threshold choices are made deliberately with evaluation metrics that expose the trade. Oversampling positives or undersampling negatives changes priors that serving must correct, and synthetic techniques need governance so invented rows never masquerade as observed customers in audit trails. Evaluation slices by segment reveal where the model fails silently for small groups. Exam stems rarely test algorithm theory here, they test whether preparation choices are recorded and justified rather than accidental defaults. The dataset contract should state sampling strategy, weighting, threshold policy ownership, and segment evaluation plan. Data engineers own these choices jointly with modellers because they materialise in dataset versions. A model review that cannot explain its training representation cannot defend its production behaviour.

## How it works in practice

The churn dataset builds point in time features with an as of join over feature history, then splits by month. The SQL below constructs training rows for one prediction date using only feature values effective on or before that date.

```sql
SELECT
  p.customer_id,
  p.prediction_date,
  f.tenure_days,
  f.spend_30d,
  CASE WHEN c.customer_id IS NULL THEN 0 ELSE 1 END AS churned_label
FROM `ml-prod-01.features.prediction_events` AS p
LEFT JOIN `ml-prod-01.features.customer_features_history` AS f
  ON f.customer_id = p.customer_id
 AND f.effective_date <= p.prediction_date
LEFT JOIN `ml-prod-01.labels.churn_labels` AS c
  ON c.customer_id = p.customer_id
 AND c.churn_date BETWEEN p.prediction_date AND DATE_ADD(p.prediction_date, INTERVAL 30 DAY)
WHERE p.prediction_date BETWEEN DATE '2026-01-01' AND DATE '2026-09-30'
QUALIFY ROW_NUMBER() OVER (
  PARTITION BY p.customer_id, p.prediction_date
  ORDER BY f.effective_date DESC
) = 1
```

The as of condition guarantees each training row sees features exactly as they existed on its prediction date, and the label window states the thirty day observation period explicitly. Validation rows come from October while training ends in September, so the evaluation respects deployment direction. The same history table serves online features at scoring time, removing the notebook divergence. Offline metrics drop to honest levels and production behaviour finally matches the test harness.

Documenting the churn dataset, the team records a two percent positive rate, capped undersampling with weights preserved, and evaluation slices by tenure band. A segment review exposes failures for new customers that global metrics hid, prompting feature work instead of threshold fiddling. The dataset version notes these decisions so the next model compares fairly. Auditors accept the representation as a recorded engineering choice rather than an accidental artefact of a notebook export.

### Comparison

| Preparation defect | Symptom | Correct pattern |
| --- | --- | --- |
| Target leakage | Perfect offline score, dead production | Features eligible at prediction time only |
| Future leakage | Model knows next quarter | Time based splits, future period held out |
| Point in time skew | Training features differ from serving | As of joins or feature store history |
| Unversioned extracts | Bad model cannot be reproduced | Dataset pipeline with recorded snapshot |

When offline metrics look too good, hunt leakage before tuning the model. The data engineer owns that hunt.

```oca-lab
{
  "id": "churn-feature-branch",
  "type": "branch",
  "title": "Repair temporal feature leakage",
  "prompt": "Use the case evidence to select the next administrative action.",
  "start": "evidence",
  "nodes": {
    "evidence": {
      "prompt": "A churn feature uses support contacts recorded up to seven days after each prediction timestamp. Offline metrics are strong, but production scores are lower. Which diagnosis fits the evidence?",
      "choices": [
        {
          "label": "Rebuild the feature point in time so each row uses only events available by its prediction timestamp, then rerun a time-based evaluation.",
          "next": "followup",
          "verdict": "best",
          "outcome": "The new score uses only information available at prediction time.",
          "explain": "The future events are direct leakage evidence. More capacity could deepen reliance on unavailable information rather than fix the training-serving mismatch."
        },
        {
          "label": "Increase model capacity first because the lower production score proves underfitting.",
          "verdict": "avoid",
          "outcome": "Future events still influence the offline score.",
          "explain": "A larger model can learn the leaked signal without improving live predictions."
        }
      ]
    },
    "followup": {
      "prompt": "The point-in-time feature is corrected, and a later evaluation still differs from production. The training sample also includes customers from a later calendar period than the deployment simulation. What should be corrected next?",
      "choices": [
        {
          "label": "Use chronological train and evaluation windows that reproduce deployment, and compare the same feature definitions and cutoffs in training and serving.",
          "verdict": "best",
          "outcome": "The comparison now follows deployment order.",
          "explain": "A random split can mix future patterns into training. A deployment-like chronological holdout tests temporal generalization and keeps the feature contract aligned."
        },
        {
          "label": "Randomly shuffle all dates again to make the training and evaluation groups equal in size.",
          "verdict": "avoid",
          "outcome": "Training can still include events later than evaluation examples.",
          "explain": "Balancing row counts cannot enforce the time boundary between training and evaluation."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Including post outcome fields such as cancellation reason as features.
- Random row splits that train on the future.
- Joining latest feature values onto historical training rows.
- Labelling recent customers before their observation window closes.
- Keeping training data as unversioned notebook exports.
:::

:::exam-lens Exam focus
- Define prediction moment, label window, and eligible features first.
- Split by time and entity group to prevent future leakage.
- Use point in time joins so training matches serving reality.
- Version datasets, features, and splits as reproducible pipeline outputs.
:::

## Summary

- Features must be eligible at the prediction moment.
- Time based splits mimic deployment and prevent future leakage.
- Point in time correctness removes training serving skew.
- Label windows need full observation periods.
- Versioned dataset pipelines make models reproducible.
