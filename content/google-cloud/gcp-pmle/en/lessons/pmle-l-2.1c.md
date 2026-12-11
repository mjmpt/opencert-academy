---
id: pmle-l-2.1c
exam: gcp-pmle
exam_version: "English exam guide PDF at professional_machine_learning_engineer_exam_guide_english.pdf (PDF metadata created 2026-06-25; no version number printed). The certification page also links an older guide, professional_machine_learning_engineer_exam_guide_english_3.1_final.pdf (PDF metadata 2024-09-20, Vertex AI wording, different weights): which one applies to the live exam is to confirm."
objective_ids: [pmle-2.1]
lang: en
title: "Preparing labelled datasets: quality, balance, splits and loading paths"
summary: "['Label guides and versions are dataset assets.', 'Duplicates and group splits distort evaluation.', 'Rare classes need collection and per class review.', 'Splits should reflect future deployment data.', 'Imports must be reproducible from a manifest.']"
origin: ai-draft
sources:
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/machine-learning/datasets/overview
    title: "Overview of creating managed datasets on Gemini platform (Google Cloud)"
    checked: 2026-12-10
    expect: ["Overview of creating managed datasets"]
  - url: https://docs.cloud.google.com/bigquery/docs/loading-data-cloud-storage-csv
    title: "Load CSV data from Cloud Storage into BigQuery (Google Cloud)"
    checked: 2026-12-10
    expect: ["Load CSV data from Cloud Storage"]
  - url: https://docs.cloud.google.com/storage/docs/buckets
    title: "About Cloud Storage buckets (Google Cloud)"
    checked: 2026-12-10
    expect: ["About Cloud Storage buckets"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## Scenario

An insurer wants an AutoML image model for damage photos, but the photo bucket contains mislabelled examples, duplicate shots of the same vehicle and a rare damage type with only a handful of images. The data owner asks how to turn the bucket into a managed dataset worth training on: label definitions, duplicate handling, class balance checks, a test split from later claims, and a loading path from Cloud Storage or BigQuery that the team can rebuild next quarter.

## What you need to know

### Labels are a product with rules

A managed dataset for AutoML pairs examples with labels, and the label guide defines what each category means, what to do with ambiguous images and which cases to exclude. Annotator disagreement on the same photo is a signal to sharpen the guide, not noise to average away silently. Store the guide version with the dataset and record who labelled each batch. When definitions change, relabel or version the affected examples instead of mixing two definitions in one training set. Models faithfully learn the labelling process they are fed, including its inconsistencies.

Quality checks belong before training. Sample examples per label and eyeball them, check for duplicates that would place near identical photos in both train and test, and confirm that bounding box annotations exist for detection objectives. Duplicate handling matters more than it looks: the same vehicle photographed twice can appear in training and test under different filenames, inflating the evaluation estimate. Group aware splitting by vehicle or claim keeps near duplicates on one side of the split and gives operations a realistic quality estimate for new claims.

### Balance, splits and honest evaluation

Class imbalance shapes both training and metric choice. If minor damage is half the dataset and total loss is two percent, the model sees few total loss examples and the business cares most about exactly those. Options include collecting more rare examples, weighting classes where the training path supports it, and setting decision thresholds per class based on error costs. Splitting must reflect deployment: later claims in test, whole vehicles or claims grouped together, and every important segment represented in test even if it is small in training.

Record the split rule with the dataset. A manual split recorded in import files or a platform split chosen at creation both need a written rationale. Then evaluate per class, not only overall, and review the confusion pattern with the claims team. The question for the meeting is operational: which mistakes can the workflow absorb through human review, and which mistakes send a total loss vehicle back for a second inspection? That answer drives threshold and routing decisions more than a single headline metric does.

### Loading paths from storage and BigQuery

Examples reach a managed dataset from Cloud Storage files or from BigQuery tables, depending on data type and objective. CSV and JSON Lines import files can carry labels and, for detection, bounding boxes inline with storage references. Loading CSV data from Cloud Storage into BigQuery follows the standard load path with a schema you define or infer, and the same discipline applies to dataset imports: explicit schema, checked row counts, and a staging location you can inspect before training. Buckets used for training data need clear names, lifecycle expectations and access control, because those objects are production training inputs.

Treat the import as a versioned build step. Keep the source query or file manifest, the label guide version and the row counts per label in the dataset record. When new claims arrive, appending examples and retraining is a deliberate change with its own evaluation, not a silent refresh of the files under an existing dataset. Access control on the bucket and dataset follows least privilege for the labelling and training roles. The exam expects this dull rigour: most dataset failures in case studies are label, split or provenance failures, not algorithm failures.

## How it works in practice

Before any training, the data owner runs a balance and duplication check over the import manifest. The SQL below counts examples per label and flags repeated source hashes.

```sql
SELECT
  label,
  COUNT(*) AS examples,
  COUNT(DISTINCT image_hash) AS distinct_images
FROM `claims_ml.damage_import_manifest`
GROUP BY label
ORDER BY examples DESC;
```

Compare examples with distinct_images per label. A large gap means duplicates inflate that category, and the team should deduplicate or split by vehicle before training. Use the per label counts to decide collection effort for rare damage types and to set expectations for per class evaluation. Save the manifest query with the dataset record, since the next import should be reproducible from the same manifest definition plus a new date filter. Only after this check passes does the team create the managed dataset and import the files for training.

A worked check makes the abstract rules concrete. Suppose the manifest counts show minor damage at 5200 examples, major damage at 2100, glass at 900 and total loss at 140 distinct vehicles. The team now has three decisions with numbers attached. First, deduplication by vehicle reduces the effective total loss count further, so collection effort goes to total loss claims before any training budget is approved. Second, the test split reserves later claims for every label, including a minimum total loss quota, because a test set with twelve total loss vehicles cannot measure the class the business fears most. Third, confidence thresholds per class get reviewed with claims handlers using the confusion pattern from a trial model, not from the overall score. Each decision is recorded with the manifest query version, so next quarter the dataset grows by appending adjudicated claims under the same guide instead of restarting label archaeology. That continuity is what turns a one off import into a managed dataset asset that appreciates as the business labels more of its own work.

### Comparison

| Dataset risk | Check | Corrective action |
| --- | --- | --- |
| Label definitions drift | Sample per label against the guide | Version the guide and relabel |
| Duplicates across splits | Distinct hashes per label | Dedupe or group split by vehicle |
| Rare costly class | Per label counts and errors | Collect examples and review thresholds |
| Test rows from training period | Split rule recorded with dataset | Later period test split |
| Unrepeatable import | Manifest query saved | Version source and counts |

Dataset preparation is finished when a reviewer can rebuild the same dataset from the manifest, guide and split rule. That reproducibility is what separates a training asset from a folder of photos, and it is the standard the exam case studies implicitly demand.

## Common pitfalls

- Training on labels collected under two different definitions without noticing.
- Placing duplicate photos of one vehicle in both train and test.
- Judging rare defect quality from an overall score dominated by common classes.
- Importing files with no manifest, counts or label guide version.
- Appending new data to a dataset without reevaluating the trained model.

## Exam focus

- Define labels with a versioned guide and review disagreement.
- Deduplicate and split by group to avoid inflated estimates.
- Check class balance and evaluate per class.
- Record split rules and import manifests with the dataset.
- Load from storage or BigQuery through a checked path.

## Summary

- Label guides and versions are dataset assets.
- Duplicates and group splits distort evaluation.
- Rare classes need collection and per class review.
- Splits should reflect future deployment data.
- Imports must be reproducible from a manifest.
