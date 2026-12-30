---
id: mla2-l-2.2
exam: mla-c02
exam_version: "MLA-C02 exam guide (in use beginning 2026-09-29; ME1-C02 beta live)"
objective_ids: [mlac02-2.2]
lang: en
title: "Training traditional ML models on SageMaker AI, distributed training, and AMT"
summary: "Configure SageMaker AI built-in algorithms and script mode frameworks, choose data-parallel or model-parallel distributed training, tune hyperparameters with Automatic Model Tuning, and control overfitting."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/automatic-model-tuning.html
    title: "Automatic model tuning with SageMaker AI (AWS)"
    checked: 2026-12-30
    expect: ["Automatic model tuning with SageMaker AI"]
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/sm-distributed-training.html
    title: "Distributed Training in Amazon SageMaker AI (AWS)"
    checked: 2026-12-30
    expect: ["Amazon SageMaker AI"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Slow GPU cluster and stalled tuning search
A computer-vision and fraud modeling team hits two training bottlenecks in the same sprint. A 7-billion-parameter model crashes with CUDA Out-Of-Memory (OOM) errors even when spread across 4 `ml.p4d.24xlarge` instances using standard PyTorch DDP, while a separate XGBoost hyperparameter search exhausts its 100-job budget without beating the baseline because search ranges are linear across four orders of magnitude. Choosing the right distributed strategy and tuning search parameters solves both issues.
:::

## SageMaker AI built-in algorithms and script mode

On Amazon SageMaker AI, you choose between **built-in algorithms**, **framework script mode**, and **bring-your-own-container (BYOC)**:

- **Built-in algorithms**: Pre-packaged, AWS-optimized Docker images for **XGBoost**, **LightGBM**, **CatBoost**, **Linear Learner**, **DeepAR**, **Random Cut Forest**, **K-Means**, **Factorization Machines**, and **BlazingText**. You supply S3 data channels and a hyperparameters map with zero training code to maintain. Built-in XGBoost supports distributed multi-instance training out of the box and accepts CSV or Parquet/LibSVM inputs depending on mode.
- **Script mode**: Runs your custom Python training script (`train.py`) inside AWS-maintained Deep Learning Containers (PyTorch, TensorFlow, Hugging Face, XGBoost, scikit-learn) without maintaining custom Dockerfiles. SageMaker injects environment variables (`SM_MODEL_DIR` for `/opt/ml/model`, `SM_CHANNEL_TRAIN` for `/opt/ml/input/data/train`, `SM_NUM_GPUS`, `SM_HOSTS`) and installs any packages listed in `requirements.txt` located in `source_dir`.
- **Managed Spot Training**: Adds `use_spot_instances=True` and `max_wait` (greater than `max_run`) alongside `checkpoint_s3_uri` so SageMaker saves periodic model weights to S3 and resumes interrupted Spot jobs cleanly at up to 70% to 90% compute savings.

## Distributed training: data parallelism vs model parallelism

Single-GPU training bottlenecks either because **training time on millions of samples is too slow** (compute-bound) or because **the model weights, gradients, and optimizer states exceed one GPU's VRAM** (memory-bound). SageMaker AI provides two distinct distributed training libraries:

1. **SageMaker Distributed Data Parallel (`smdistributed.dataparallel` / PyTorch DDP / FSDP)**: Splits each global mini-batch across multiple GPUs and multiple nodes. Every GPU holds a copy of the model (or shards parameters via **FSDP**, Fully Sharded Data Parallel, and ZeRO stages), computes local forward/backward passes on its data shard, and synchronizes gradients across nodes using fast EFA (Elastic Fabric Adapter) networking via NCCL `AllReduce`. Use **data parallelism** when the model fits in GPU memory (or fits with FSDP sharding) and you want faster epoch throughput.
2. **SageMaker Distributed Model Parallel (`smdistributed.modelparallel`)**: Partitions huge neural network layers and tensors across multiple GPUs (pipeline parallelism across stages and tensor parallelism splitting individual layers) when a single GPU cannot hold the model even at batch size 1.

| Bottleneck symptom | Correct distributed strategy | How scaling works | Key AWS instance requirement |
|---|---|---|---|
| **Single GPU handles model fine, epochs take 14 hours** | Data parallelism (DDP / `smdistributed.dataparallel`) | Replicates model across GPUs; splits data batches; AllReduce gradients | Multi-GPU / multi-node (`ml.p4d`, `ml.p5`, `ml.g5`) with EFA |
| **Model weights + optimizer states OOM on 1 GPU** | Model parallelism (`smdistributed.modelparallel`) or FSDP | Shards model layers/tensors/optimizer states across GPUs | High-bandwidth NVLink + EFA GPU instances |
| **Tree training on 400 GB Parquet is slow on 1 CPU host** | Distributed XGBoost / Spark ML | Splits data rows/histograms across multiple CPU instances | Memory-optimized or compute CPU cluster (`ml.m5`, `ml.c5`) |

:::exam-lens Data parallel vs model parallel triggers
When an MLA-C02 scenario states **"the model fails with out-of-memory errors during the forward pass even with batch size 1"**, choose **model parallelism** (or FSDP / tensor parallelism). When the scenario states **"training completes on one GPU but takes too long across 50 million images"**, choose **data parallelism** paired with `ShardedByS3Key` (or WebDataset sharding) and EFA-enabled GPU instances.
:::

## Hyperparameter optimization with Automatic Model Tuning (AMT)

Instead of manually submitting trial-and-error jobs, **SageMaker Automatic Model Tuning (AMT)** launches multiple training jobs to optimize a declared objective metric (such as `validation:auc` Maximize or `validation:rmse` Minimize).

Choose the right AMT search strategy and parameter scaling:

- **Bayesian optimization (default)**: Uses Gaussian process regression over prior completed jobs to pick promising next hyperparameter tuples. Ideal for expensive deep learning or XGBoost jobs with continuous/integer ranges and small `max_parallel_jobs` (2 to 5 parallel workers per wave so Bayesian updates learn between waves).
- **Hyperband**: Allocates small epoch budgets to many configurations, terminates poor performers early (`EarlyStoppingType="Auto"`), and promotes top candidates to full epochs. Best for iterative neural networks with many epochs where poor runs show weak early validation curves.
- **Random search / Grid search**: Evaluates independent random points or exhaustive grids; scales cleanly to high `max_parallel_jobs` because trials do not wait for prior results.

Tune fundamental hyperparameters systematically:
- **Learning rate (`eta`) and regularization (`alpha`, `lambda`)**: Search on **Logarithmic** scaling (`[0.001, 0.3]`), never Linear scaling, so small values near `0.001` receive adequate resolution.
- **Batch size and learning rate coupling**: Increasing global batch size across distributed GPUs typically requires scaling learning rate (linear or square-root rule) plus warmup steps to keep gradient updates stable.
- **Epochs and early stopping**: Monitor training vs validation loss each epoch. **Overfitting** (low training loss, rising validation loss) calls for higher dropout, L1/L2 regularization, early stopping, smaller `max_depth`, or more diverse training data. **Underfitting** (both training and validation loss remain high) calls for greater model capacity, lower regularization, engineered interaction features, or more training steps.
- **Catastrophic forgetting**: When sequentially fine-tuning a neural network or FM on narrow new examples, mix a small replay subset of original general examples or apply **LoRA / low learning rates + cosine decay** so earlier capabilities are not overwritten.

```python
from sagemaker.tuner import HyperparameterTuner, ContinuousParameter, IntegerParameter

tuner = HyperparameterTuner(
    estimator=xgb_estimator,
    objective_metric_name="validation:auc",
    objective_type="Maximize",
    strategy="Bayesian",
    hyperparameter_ranges={
        "eta": ContinuousParameter(0.01, 0.3, scaling_type="Logarithmic"),
        "max_depth": IntegerParameter(3, 10),
        "subsample": ContinuousParameter(0.5, 1.0),
        "min_child_weight": ContinuousParameter(1.0, 10.0, scaling_type="Logarithmic"),
    },
    max_jobs=30,
    max_parallel_jobs=3,
    early_stopping_type="Auto",
)
```

Notice `early_stopping_type="Auto"` and `max_parallel_jobs=3` with `max_jobs=30`: AMT runs 10 sequential Bayesian waves of 3 jobs each and stops unpromising jobs early based on intermediate CloudWatch logs emitted by the training container.

:::warning Parallelism kills Bayesian exploration
Setting `max_jobs=20` and `max_parallel_jobs=20` with `strategy="Bayesian"` launches all 20 jobs simultaneously before **any** prior validation metric is available, turning Bayesian optimization into blind random search. Keep `max_parallel_jobs` small (2 to 4) for Bayesian tuning or switch to **Hyperband** / **Random** when maximizing parallel speed.
:::

:::predict Predict before checking: your XGBoost training job achieves `train:auc = 0.994` and `validation:auc = 0.712` at `max_depth = 12`, `subsample = 1.0`, and `reg_lambda = 0`. Which direction should your next hyperparameter adjustments move?
The model is severely **overfitting**. Lower `max_depth` (for example, 4 to 7), reduce `subsample` and `colsample_bytree` (0.6 to 0.8), raise `min_child_weight`, increase L1/L2 penalties (`alpha` and `lambda`), and enable **early stopping** on validation AUC.
:::

## Hands-on lab: validate an AMT tuning job configuration

Review and fix the SageMaker Automatic Model Tuning YAML configuration below so Bayesian search receives logarithmic resolution on learning rate `eta`, stops weak jobs early, and avoids launching all trials in one blind wave.

```oca-lab
{
  "id": "mla2-2-2-amt-config",
  "type": "code",
  "lang": "yaml",
  "file": "hpo_config.yaml",
  "title": "Configure SageMaker Automatic Model Tuning (AMT)",
  "prompt": "Update Strategy to Bayesian, set EarlyStoppingType to Auto, set eta ScalingType to Logarithmic, and reduce MaxParallelTrainingJobs to 3 so Bayesian updates learn between waves.",
  "trademark": "Amazon Web Services and Amazon SageMaker AI are trademarks of Amazon.com, Inc. or its affiliates.",
  "hint": "Change Strategy: Bayesian, TrainingJobEarlyStoppingType: Auto, MaxParallelTrainingJobs: 3, and ScalingType: Logarithmic for eta.",
  "starter": "HyperParameterTuningJobConfig:\n  Strategy: Random\n  TrainingJobEarlyStoppingType: Off\n  ResourceLimits:\n    MaxNumberOfTrainingJobs: 30\n    MaxParallelTrainingJobs: 30\n  HyperParameterTuningJobObjective:\n    Type: Maximize\n    MetricName: validation:auc\n  ParameterRanges:\n    ContinuousParameterRanges: [\n      { Name: eta, MinValue: \"0.001\", MaxValue: \"0.3\", ScalingType: Linear }\n    ]\n",
  "tests": [
    {
      "name": "Uses Bayesian tuning strategy",
      "mustMatch": "Strategy:\\s*Bayesian",
      "failMsg": "Set Strategy to Bayesian so AMT learns from completed trials."
    },
    {
      "name": "Enables Auto early stopping",
      "mustMatch": "TrainingJobEarlyStoppingType:\\s*Auto",
      "failMsg": "Enable TrainingJobEarlyStoppingType: Auto to stop unpromising trials early."
    },
    {
      "name": "Limits parallel jobs for sequential Bayesian learning",
      "mustMatch": "MaxParallelTrainingJobs:\\s*[1-5]\\b",
      "failMsg": "Keep MaxParallelTrainingJobs between 1 and 5 (for example, 3) so Bayesian waves use prior results."
    },
    {
      "name": "Uses Logarithmic scaling for learning rate eta",
      "mustMatch": "ScalingType:\\s*Logarithmic",
      "failMsg": "Set ScalingType: Logarithmic on eta so values across 0.001 to 0.3 are sampled evenly."
    }
  ]
}
```

## Resolving the sprint bottlenecks

Applying both distributed and tuning fixes clears the sprint block:

- **7B model OOM**: Switch from plain DDP to **SageMaker Model Parallelism** (or PyTorch **FSDP** across EFA-enabled `ml.p4d.24xlarge` instances) and enable gradient checkpointing + `bf16` mixed precision.
- **Stalled XGBoost search**: Replace blind parallel linear search with **Bayesian** AMT (`max_parallel_jobs=3`, `early_stopping_type="Auto"`) and **Logarithmic** scaling on `eta` and `min_child_weight`.
