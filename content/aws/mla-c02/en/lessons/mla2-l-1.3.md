---
id: mla2-l-1.3
exam: mla-c02
exam_version: "MLA-C02 exam guide (in use beginning 2026-09-29; ME1-C02 beta live)"
objective_ids: [mlac02-1.3]
lang: en
title: "Data quality validation with Glue Data Quality and labeling with Ground Truth"
summary: "Automate schema, completeness, and anomaly rules with AWS Glue Data Quality and DataBrew, clean missing or duplicate records, and orchestrate human-in-the-loop labeling with Amazon SageMaker Ground Truth."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/glue/latest/dg/glue-data-quality.html
    title: "AWS Glue Data Quality (AWS)"
    checked: 2026-12-30
    expect: ["AWS Glue Data Quality"]
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/ground-truth.html
    title: "Amazon SageMaker Ground Truth (AWS)"
    checked: 2026-12-30
    expect: ["Amazon SageMaker AI"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Silent pipeline regression
An autonomous vehicle perception team retrains an object-detection and telemetry model every Friday. Unknown to the team, an upstream sensor firmware update begins emitting `-999` sentinel values for lidar distance and duplicate frame IDs on 12% of incoming records. Because the training script casts integers without validation rules, the Friday model passes training loss checks while degrading highway braking recall. Automated data quality gates and structured labeling workflows prevent corrupted training runs before compute is spent.
:::

## Validating data quality with AWS Glue Data Quality and DataBrew

Data validation catches schema drift, null spikes, sentinel outliers, and statistical distribution shifts *before* expensive training jobs launch. On AWS, **AWS Glue Data Quality** (built on the open-source Deequ framework using **Data Quality Definition Language, DQDL**) evaluates datasets directly against the **AWS Glue Data Catalog** or inside **AWS Glue ETL pipelines**.

Glue Data Quality offers two complementary workflows:

1. **Automated rule recommendation**: Point Glue Data Quality at a cataloged table in S3 and generate baseline DQDL rules automatically (checking row counts, column completeness, uniqueness, value ranges, and data types).
2. **Inline ETL pipeline gates and anomaly detection**: Embed `EvaluateDataQuality` transforms inside Glue jobs to assert deterministic rules (`IsComplete`, `IsUnique`, `ColumnValues`, `Mean`, `RowCount`) as well as dynamic **ML-based anomaly detection** (`DataFreshness`, historical trend bounds) that alert on sudden shifts without hardcoding static thresholds. Failed records can be quarantined to a dead-letter S3 prefix or halt the pipeline immediately before SageMaker training starts.

For analyst-driven datasets, **AWS Glue DataBrew** provides visual **data quality profiles** (computing missing value percentages, cardinality, skewness, correlation matrices, and PII indicators) alongside repeatable **ruleset validations** that publish Pass/Fail events to Amazon EventBridge. **SageMaker Model Monitor** (`DataQualityMonitor`) complements upstream Glue checks by capturing baseline statistics (`constraints.json` and `statistics.json` via Deequ containers) on training data so production inference payloads are checked against the exact same schema constraints later.

| Tool | Primary interface | Underlying check style | Best pipeline placement |
|---|---|---|---|
| **AWS Glue Data Quality** | DQDL rules in Catalog or Glue ETL | Deterministic assertions plus ML anomaly detection | Automated pre-training data lake gate and Spark ETL quarantine |
| **AWS Glue DataBrew** | Visual rulesets and profile reports | Interactive profiling, PII detection, EventBridge alerts | Analyst datasets and visual data cleansing governance |
| **SageMaker Model Monitor (baseline)** | Deequ processing container (`suggest_baseline`) | Training distribution `statistics.json` and `constraints.json` | Generating reference baselines for endpoint drift detection |

:::exam-lens Choosing where data quality gates run
If an exam question asks how to **automatically quarantine invalid rows or stop an ETL pipeline** when upstream S3 Parquet files break schema, uniqueness, or completeness thresholds, choose **AWS Glue Data Quality** with DQDL rules inside the Glue workflow. Use **DataBrew** when analysts need visual profiling and no-code validation rulesets.
:::

## Cleaning data: missing values, outliers, and deduplication

Once quality checks flag corrupted records, apply cleaning operations matched to the failure mechanism rather than blindly dropping rows:

- **Missing data imputation**: Distinguish missing completely at random from informative missingness. For numeric features, use **median imputation** when distributions contain heavy outliers (mean imputation pulls toward extreme values) or **KNN / iterative model-based imputation** when correlated features predict the missing column. Always add a binary **`_is_missing` indicator column** when absence itself carries predictive signal (such as missing credit history), and fit all imputation statistics strictly on the **training split** to prevent leakage.
- **Outlier handling**: Separate true sensor glitches (such as `-999` lidar distance or negative age) from valid rare extremes (such as $250,000 fraud transactions). Filter or replace impossible domain values as missing/NaN, and use **IQR fencing** (`Q1-1.5*IQR` to `Q3+1.5*IQR`), **Winsorization (clipping)** at the 1st/99th percentiles, or log transforms for valid heavy-tailed features.
- **Deduplication**: Duplicate records inflate apparent sample weight and cause silent **train-test leakage** when identical rows land in both training and test splits. Deduplicate deterministically by natural primary key plus latest timestamp (`ROW_NUMBER() OVER (PARTITION BY event_id ORDER BY ingested_at DESC)`) in Glue Spark or SQL, and run **near-duplicate detection** (MinHash / Locality-Sensitive Hashing or embedding similarity) over text corpora before fine-tuning foundation models so memorized boilerplate does not dominate validation metrics.

:::warning Sentinel values masquerading as valid numbers
Legacy pipelines frequently encode missing telemetry as `-1`, `-999`, or `9999-12-31`. Standard `IsComplete` null checks report **100% completeness** on `-999` because the field is non-null. Write explicit range rules in DQDL (such as `ColumnValues "lidar_distance_m" >= 0`) so sentinel codes fail validation immediately.
:::

## Labeling and annotating with Amazon SageMaker Ground Truth

Supervised ML and multimodal vision/NLP tasks require accurate labeled datasets. **Amazon SageMaker Ground Truth** (and **Ground Truth Plus** for fully managed turnkey labeling teams) orchestrates human annotation jobs across images, video frames, 3D point clouds, text, audio, and generative AI human evaluation/RLHF preferences.

Ground Truth supports three workforce types:

- **Private workforce**: Your own internal employees or domain SMEs (for confidential medical, financial, legal, or proprietary sensor data) authenticated via Amazon Cognito or OIDC/SAML.
- **Vendor-managed workforce**: Specialized third-party labeling firms listed on AWS Marketplace when domain expertise or NDAs are needed without in-house headcount.
- **Public workforce (Amazon Mechanical Turk)**: Crowd workers suited only for generic, non-confidential tasks (such as identifying street signs or general sentiment) where PII and proprietary IP are absent.

To reduce labeling costs by up to 70% on large datasets, enable **automated data labeling (active learning)** in Ground Truth. Ground Truth trains an active-learning model on an initial human-labeled batch, automatically labels high-confidence samples, and routes only **low-confidence or ambiguous samples** back to human annotators. You can also configure **worker consolidation** (requiring 3 to 5 independent workers per item using Expectation Maximization or Dawid-Skene weighting) so noisy individual clicks do not poison ground truth. When creating labeling jobs, choose the built-in task templates (bounding boxes, semantic segmentation, named entity recognition, text classification, or custom HTML/Liquid templates for domain workflows) and store manifest files (`output.manifest` in augmented JSON lines format) directly in S3 so SageMaker Training jobs can consume them using `ManifestS3Uri` without intermediate ETL conversions.

| Labeling requirement | Ground Truth workforce choice | Consolidation and cost control |
|---|---|---|
| **Proprietary sensor frames or clinical images** | Private workforce (Cognito / OIDC / SAML) | Multi-worker consolidation; strict VPC/S3 presigned URLs |
| **Domain-specific legal or multilingual corpus** | Vendor-managed AWS Marketplace workforce | NDA-backed SMEs; custom Liquid UI templates |
| **Public non-confidential sentiment or objects** | Amazon Mechanical Turk public workforce | Automated active learning plus 5-worker consensus |

```bash
# Evaluate a cataloged Glue table with a Glue Data Quality ruleset
aws glue start-data-quality-ruleset-evaluation-run \
  --data-source '{"GlueTable":{"DatabaseName":"ml_perception_db","TableName":"lidar_frames_curated"}}' \
  --role arn:aws:iam::111122223333:role/GlueDataQualityRole \
  --ruleset-names "lidar-completeness-range-v1"
```

Below is an example DQDL ruleset enforcing schema completeness, primary-key uniqueness, non-negative sensor ranges, and row-count sanity before SageMaker training launches:

```text
Rules = [
    IsComplete "frame_id",
    IsUnique "frame_id",
    ColumnValues "lidar_distance_m" between 0.0 and 250.0,
    Completeness "weather_condition" >= 0.98,
    RowCount > 100000
]
```

:::predict Predict before checking: a healthcare startup needs bounding-box annotations on 50,000 de-identified radiology X-rays and must ensure only board-certified radiologists under company SSO view the images. Which SageMaker Ground Truth workforce option fits?
A **private workforce** configured with your organization's OIDC or SAML identity provider (or Cognito group). Never route regulated clinical imagery to the public Mechanical Turk workforce, and use private (or vetted NDA vendor-managed) workforces when domain credentials and access controls are mandatory.
:::

## Preventing the Friday perception regression

Embedding **AWS Glue Data Quality** into the Thursday night ETL pipeline stops the silent regression before training begins:

- **Range and uniqueness rules**: DQDL `ColumnValues "lidar_distance_m" between 0.0 and 250.0` and `IsUnique "frame_id"` immediately flag the `-999` firmware bug and duplicate frame IDs.
- **Quarantine and alert**: Route failing records to an S3 quarantine prefix, fire an EventBridge alert to firmware engineering, and block the SageMaker Pipeline training step.
- **Targeted re-labeling**: Route ambiguous edge-case weather frames through **SageMaker Ground Truth** with a private engineering workforce and multi-annotator consolidation.
