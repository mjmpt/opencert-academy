---
id: mla2-l-1.2b
exam: mla-c02
exam_version: "MLA-C02 exam guide (in use beginning 2026-09-29; ME1-C02 beta live)"
objective_ids: [mlac02-1.2]
lang: en
title: "Feature engineering and SageMaker Feature Store online and offline stores"
summary: "Apply numeric, categorical, and temporal feature transformations without data leakage and manage low-latency online and historical offline feature groups in Amazon SageMaker Feature Store."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/feature-store.html
    title: "Create, store, and share features with Feature Store (AWS)"
    checked: 2026-12-30
    expect: ["Amazon SageMaker Feature Store simplifies"]
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/data-wrangler.html
    title: "Prepare ML Data with Amazon SageMaker Data Wrangler (AWS)"
    checked: 2026-12-30
    expect: ["Amazon SageMaker Data Wrangler"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Training-serving skew incident
A credit-risk scoring team trains an XGBoost and neural network ensemble on historical loan applications using Spark SQL to compute `debt_to_income` and 30-day rolling inquiry counts. In production, the API engineering team re-implements those calculations in JavaScript inside an API service, accidentally using a 7-day rolling window and a slightly different log base. Offline AUC is 0.89, yet live approval calibration drifts immediately after launch. Centralizing feature definitions and serving them from **Amazon SageMaker Feature Store** removes duplicate feature code.
:::

## Core feature engineering transformations

Raw telemetry and database columns rarely feed directly into linear models, neural networks, or distance-based estimators. On MLA-C02, you select transformations tailored to both feature distribution and model family:

- **Standardization (Z-score scaling)**: Centers each numeric feature to mean 0 and unit variance (`(x-mean)/std_dev`). Essential for linear/logistic regression, support vector machines, k-means, k-NN, and neural networks using gradient descent so high-magnitude features (such as annual income in dollars) do not dominate small-range features (such as credit utilization ratio).
- **Normalization (Min-Max scaling)**: Rescales values into a fixed range such as `[0, 1]` (`(x-min)/(max-min)`). Useful when inputs require bounded ranges (for example, pixel intensities or neural network embeddings), though sensitive to extreme outliers. Robust scaling (centering on median and dividing by interquartile range) handles heavy outliers better.
- **Log transformation (`log1p`)**: Compresses right-skewed distributions (such as transaction amounts, page latency, or dwell times) toward Gaussian symmetry so linear layers and regression targets are not skewed by rare multi-million-dollar outliers.
- **Binning (discretization)**: Groups continuous variables (such as age or transaction value) into quantile or domain buckets so linear models capture non-linear thresholds without complex interaction terms.
- **Feature splitting and cyclical encoding**: Extracts hour-of-day, day-of-week, or domain tokens from timestamps and strings, encoding periodic features (like hour 23 next to hour 0) via `sin`/`cos` projections rather than raw integers.
- **Categorical encoding**: Uses **one-hot encoding** for low-cardinality nominal categories (fewer than ~15 unique values), **ordinal encoding** when natural rank order exists, and **target encoding** (strictly fit inside cross-validation folds) or **learned embeddings** for high-cardinality IDs (such as merchant ID or ZIP code).

| Transformation | Formula or mechanism | Best model families | Key leakage or outlier risk |
|---|---|---|---|
| **Standardization (Z-score)** | `(x-mean)/std` | Linear/logistic regression, SVM, neural nets, PCA | Fit `mean` and `std` on training split only |
| **Min-Max normalization** | `(x-min)/(max-min)` | Neural nets, bounded distance metrics | Single extreme outlier compresses all normal values |
| **Log transform (`log1p`)** | `ln(1 + x)` for `x >= 0` | Regression targets, skewed spend/count features | Undefined for negative numbers without shifting |
| **Quantile / uniform binning** | Bucket continuous range into discrete bins | Linear models, scorecard models | Loses fine-grained numeric precision within bins |
| **One-hot encoding** | Binary column per category | Linear models, neural nets | High cardinality explodes feature dimensionality |

:::warning Prevent data leakage during preprocessing
Never compute `mean`, `std`, `min`, `max`, quantile bin edges, or target-encoding averages across the full dataset before splitting into train, validation, and test sets. Always split first (or fit inside each cross-validation fold), fit scalers strictly on the **training partition**, and apply the saved scaler parameters (`transform` only) to validation, test, and live inference inputs.
:::

## SageMaker Feature Store: online vs offline stores

**Amazon SageMaker Feature Store** provides a centralized repository to define, store, discover, and serve **feature groups** across training and real-time inference, preventing training-serving skew. Each feature group is a table of records identified by two mandatory columns:

1. **Record identifier (`RecordIdentifierFeatureName`)**: The unique entity key, such as `customer_id` or `merchant_id`.
2. **Event time (`EventTimeFeatureName`)**: A timestamp (`String` ISO-8601 or `Fractional` Unix epoch) recording when the feature value became valid.

Feature Store supports two storage tiers inside the same feature group:

- **Online store**: Backed by low-latency managed storage for **single-digit millisecond** key lookups (`GetRecord` / `BatchGetRecord`) during real-time inference. The online store holds only the **latest** feature values per record identifier (unless configured with TTL expiration), keeping lookup latency flat regardless of historical depth.
- **Offline store**: Backed by **Amazon S3** in Apache Parquet (or Apache Iceberg) format and automatically registered in the **AWS Glue Data Catalog** for querying via Amazon Athena. The offline store is **append-only**, preserving every historical event-time version of a feature record so you can run **point-in-time (time-travel) joins** when assembling training datasets without leaking future feature values into past labels.

| Capability | Online store | Offline store |
|---|---|---|
| **Storage backing** | Managed low-latency key-value store | Customer Amazon S3 bucket (Parquet or Iceberg) |
| **History kept** | Latest value per `RecordIdentifier` (optional TTL) | Full append-only history indexed by `EventTime` |
| **Read latency** | Single-digit milliseconds (`GetRecord`) | Seconds to minutes (Athena, Spark, Glue queries) |
| **Primary workload** | Real-time inference endpoint enrichment | Model training, point-in-time joins, batch inference |
| **Write paths** | `PutRecord` (streaming/real-time) | `PutRecord` replicated asynchronously, or bulk S3 ingestion |

:::exam-lens Point-in-time correctness and online/offline selection
On MLA-C02, if a scenario requires **historical training reproducibility** (reconstructing a customer's feature state exactly as it existed on the day a loan was evaluated 6 months ago), use the **offline store** with `EventTime` filtering. If a scenario requires **sub-10 ms feature retrieval** for a live fraud endpoint without running live window aggregations at inference time, enable the **online store** and update features via streaming `PutRecord` calls from Lambda or Flink.
:::

## Ingesting and retrieving features via API and CLI

You populate Feature Store either through **streaming ingestion** (`PutRecord` API, which writes to the online store immediately and replicates asynchronously to the offline S3 store within minutes) or **batch ingestion** (using SageMaker Processing, Data Wrangler, or Feature Store Spark connectors to write large backfills directly into offline/online stores).

When creating a feature group, define explicit `FeatureDefinition` types (`Integral`, `Fractional`, or `String`) and attach tags or descriptions for cross-team feature discovery in SageMaker Studio:

```bash
# Inspect an existing SageMaker Feature Group schema and online/offline status
aws sagemaker describe-feature-group \
  --feature-group-name customer-credit-features-v2

# Retrieve the latest online feature vector for a single customer at inference time
aws sagemaker-featurestore-runtime get-record \
  --feature-group-name customer-credit-features-v2 \
  --record-identifier-value-as-string "cust-98412" \
  --feature-names debt_to_income inquiry_count_30d
```

For unified Python feature engineering (`@feature_processor`), SageMaker Feature Store tracks transformation code alongside ingestion schedules so the exact same Python preprocessing logic runs on batch Glue/Processing jobs and streaming updates.

:::predict Predict before checking: you call `PutRecord` twice for `customer_id = "cust-100"` with an older `EventTime` (`2026-12-01T10:00:00Z`) sent *after* a newer `EventTime` (`2026-12-02T10:00:00Z`) due to network retry lag. Which value remains in the **online** store?
The **newer** value (`2026-12-02T10:00:00Z`) stays in the online store. Feature Store compares `EventTime` on `PutRecord` and ignores out-of-order late writes whose `EventTime` is older than the currently stored online record, while still appending the historical record to the offline store.
:::

## Hands-on lab: compute Z-score and min-max feature scaling

Complete `scale_features` in Python to compute min-max normalization (`[0, 1]`) and Z-score standardization without hardcoding outputs. Click **Run & Check** to verify your scaling logic in the browser.

```oca-lab
{
  "id": "mla2-1-2b-feature-scaling",
  "type": "code",
  "lang": "python",
  "file": "scale_features.py",
  "title": "Compute min-max and Z-score feature scaling",
  "prompt": "Fix the min-max denominator and Z-score numerator/denominator so scale_features returns the normalized and standardized values rounded to 2 decimals.",
  "trademark": "Amazon Web Services and Amazon SageMaker AI are trademarks of Amazon.com, Inc. or its affiliates.",
  "hint": "Use (target-min_v)/(max_v-min_v) for min-max and (target-mean_v)/std_v for Z-score.",
  "starter": "def min_max_scale(vals, target):\n    min_v = min(vals)\n    max_v = max(vals)\n    # TODO: divide by (max_v-min_v)\n    mm = (target-min_v) / max_v\n    return int(mm * 100 + 0.5) / 100\n\ndef z_score_scale(vals, target):\n    n = len(vals)\n    mean_v = sum(vals) / n\n    sq_sum = 0\n    for x in vals:\n        sq_sum += (x-mean_v) ** 2\n    std_v = (sq_sum / n) ** 0.5\n    # TODO: subtract mean_v from target before dividing by std_v\n    zs = target / std_v\n    return int(zs * 100 + 0.5) / 100\n\nvals = [10, 20, 30, 40, 50]\nprint(min_max_scale(vals, 40), z_score_scale(vals, 40))\n",
  "tests": [
    {
      "name": "Correct min-max and Z-score calculation",
      "mustMatch": "max_v\\s*-\\s*min_v",
      "expectOutput": "0.75 0.71",
      "okMsg": "Min-max (0.75) and Z-score (0.71) match expected scaled values.",
      "failMsg": "Expected output '0.75 0.71'. Check (target-min_v)/(max_v-min_v) and (target-mean_v)/std_v."
    },
    {
      "name": "Subtracts mean in Z-score",
      "mustMatch": "\\(\\s*target\\s*-\\s*mean_v\\s*\\)\\s*/\\s*std_v",
      "failMsg": "Z-score must subtract mean_v from target before dividing by std_v."
    }
  ]
}
```

## Fixing the credit-risk skew incident

Moving the `debt_to_income` and 30-day rolling inquiry features into **Amazon SageMaker Feature Store** ends the training-serving drift:

- **Single feature definition**: Compute rolling windows once in Managed Flink or Spark/SageMaker Processing and publish them into a shared feature group keyed by `applicant_id` and `event_time`.
- **Training**: Query the **offline store** in S3 via Athena with point-in-time joins so historical labels match historical inquiry counts cleanly.
- **Live scoring**: Call `GetRecord` against the **online store** from the inference service instead of duplicating JavaScript aggregation code.
