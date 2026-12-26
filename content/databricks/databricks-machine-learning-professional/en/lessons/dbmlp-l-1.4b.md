---
id: dbmlp-l-1.4b
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids: [dbmlp-1.4]
lang: en
title: Match distributed training to model and accelerator limits
summary: Choose data-parallel or sharded model training from memory and throughput constraints, then account for communication and scaling costs.
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/machine-learning/ai-runtime/examples/gpu-ddp
    title: Distributed Data Parallel training
    checked: '2026-12-19'
    expect: [full model is replicated, data batches are split]
  - url: https://docs.databricks.com/aws/en/lakehouse-architecture/performance-efficiency/best-practices
    title: Best practices for performance efficiency
    checked: '2026-12-19'
    expect: [Vertical scaling, Horizontal scaling]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Scenario
A media team trains an image classifier on GPU compute. The model fits within one GPU, but the training epoch takes too long for the release schedule. A second team has a larger network that does not fit in one accelerator’s memory. Both teams request more GPUs, but their constraints differ. The platform engineer must choose a parallelism approach for each workload.
:::

## What you need to know

### Diagnose the bottleneck before scaling

Record the current workload shape before changing cluster size. Check model memory, batch memory, accelerator utilization, data input rate, host-to-device transfer, and synchronization time. A GPU that waits for input may benefit more from data-pipeline improvements than from additional accelerators. A model that fills the GPU memory cannot necessarily use a second GPU efficiently without a compatible distributed algorithm.

Vertical scaling adds resources to one machine, such as memory, CPUs, or accelerators. It is often the simplest way to give a single process more capacity, but machine sizes are finite and larger nodes cost more. Horizontal scaling adds machines to a distributed system. It can increase throughput when the training algorithm partitions work across workers, but introduces communication, scheduling, and network costs. More nodes do not make unsupported code distributed.

The distinction is important for model training. Increasing the number of GPU workers only helps when the framework, model, and data loader coordinate those workers. A single-process Python fit may continue to use one GPU even if the cluster has several. Use a documented distributed API and verify that each worker participates before comparing runtime.

### Use data parallel training when the model fits on each worker

Distributed Data Parallel training keeps a complete model replica on each GPU. The training data is split into batches across workers. Each worker calculates gradients for its batch, then the distributed training process synchronizes gradient updates so the replicas remain consistent. This design can improve throughput when the model fits in one GPU and the input pipeline can provide data to all workers.

The throughput gain is not guaranteed to be linear. Each step includes communication to synchronize updates. Small batches can spend a large fraction of time communicating. A slow input pipeline can leave some GPUs idle. Uneven data partitions can cause workers to wait for the slowest participant at a synchronization point. Measure examples per second, GPU utilization, and time per step as the worker count changes.

Data parallelism also changes batch semantics. If the per-worker batch size stays constant while worker count increases, the global batch grows. That can change optimization behavior and may require learning-rate or schedule adjustments. If the goal is only to reduce elapsed time while preserving the effective batch, divide the global batch across workers and check that the framework’s gradient accumulation and reduction behavior match the plan.

### Shard model state when one replica does not fit

When a model’s parameters, gradients, or optimizer state exceed one accelerator’s memory, a full model replica per worker is not sufficient. Framework approaches such as Fully Sharded Data Parallel or DeepSpeed can shard model state and distribute parts across devices. The exact memory saved and communication required depend on the selected strategy and model. The Databricks distributed training examples distinguish this case from DDP, where the model fits on one GPU.

Sharding may involve communication to gather portions of model state for computation and to synchronize updates. It can make a larger model trainable, but it does not remove all memory limits. Batch activations, optimizer state, temporary tensors, and sequence length still matter. Reduce per-device batch size or use gradient checkpointing only when supported and evaluated for the training code. Measure the actual memory high-water mark, not only the parameter count.

Model parallelism and data parallelism solve different limits. Model parallel approaches partition a model’s state or computation. Data parallel methods replicate the model and divide example batches. Some training systems combine both techniques. When a question states that one full model fits on a GPU and the concern is data throughput, DDP is a natural option. When the model itself is too large for one GPU, select a supported sharding method instead of replicating the full model.

### Include communication in the capacity plan

Distributed training exchanges data among workers. Network bandwidth, topology, gradient size, and synchronization frequency influence scaling. A cluster with many GPUs can be slower than a smaller cluster if workers spend too much time waiting for one another. Prefer a supported cluster configuration and test on a representative dataset. Compare a baseline, two workers, and a larger count while recording runtime and quality.

Resource limits can also appear outside the accelerator. Data loading may require CPU workers and storage throughput. A configuration that allocates all CPUs to GPU training may starve preprocessing. Large batches can exhaust host memory while being prepared. Keep CPU, GPU, and storage measurements in the same experiment record so the team can see which part limits throughput.

| Workload condition | Candidate approach | Verify |
|---|---|---|
| Model fits on each GPU, examples are the bottleneck | Data parallel training such as DDP | Worker participation, global batch, synchronization overhead |
| Model state exceeds one GPU memory | FSDP or DeepSpeed style sharding, when supported | Peak memory, communication, and model convergence |
| One process is limited by node memory or accelerator count | Vertical scaling to a larger node | Whether the model and runtime can use the added device |
| Input pipeline cannot feed current GPUs | Improve data loading and preprocessing | Input wait time and accelerator utilization |

## How it works in practice

The media team first profiles a representative training step. Model weights and optimizer state fit on one GPU, but accelerator utilization stays high and step time grows with the dataset. It tests a DDP example with two workers, keeps the effective global batch under review, and compares validation metrics. It then tests a larger worker count only if communication time remains acceptable.

```python
# Conceptual configuration for a framework's DDP entry point.
# Use the supported Databricks AI Runtime example for the selected framework.
training_config = {
    "strategy": "ddp",
    "num_workers": 2,
    "per_device_batch_size": 16,
    "metric": "validation_loss",
}
```

The second team runs a memory profile and confirms that a complete model replica does not fit on one GPU. It evaluates a framework-supported sharding method rather than increasing DDP replicas. The team records model size, peak accelerator memory, throughput, communication time, and validation score. If sharding fits but the input pipeline becomes the bottleneck, the team addresses data loading separately.

:::predict The second team’s complete model replica exceeds one GPU’s memory, while the image classifier fits on each GPU and is limited by example throughput. Should both teams add DDP workers?
Use DDP for the classifier if the framework and input path support it, while measuring synchronization and batch effects. For the oversized model, evaluate supported state sharding such as FSDP or DeepSpeed. DDP replicas do not solve a model that cannot fit on one accelerator.
:::

```oca-lab
{
  "id": "dbmlp-1-4b-parallelism-branch",
  "type": "branch",
  "title": "Match parallelism to the limiting resource",
  "start": "classifier",
  "nodes": {
    "classifier": {
      "prompt": "The image classifier fits on one GPU and spends most time computing. A two-worker trial increases examples per second but adds synchronization wait. What should the team evaluate next?",
      "choices": [
        {
          "label": "Assume four workers will produce exactly four times the throughput of one worker.",
          "verdict": "avoid",
          "outcome": "Communication and input costs are ignored",
          "explain": "Workers synchronize updates and depend on data delivery. Measure the scaling curve rather than treating worker count as a direct speed multiplier."
        },
        {
          "label": "Compare throughput, synchronization, input wait, effective batch behavior, and validation quality before adding more workers.",
          "verdict": "best",
          "outcome": "Scaling is decided from measured speed and model behavior",
          "explain": "A full replica fits on each GPU, so data parallelism may help. Its gain is not linear, and changing global batch behavior can affect convergence.",
          "next": "large-model"
        }
      ]
    },
    "large-model": {
      "prompt": "A second model's full replica exceeds one GPU's memory. Should the team use more DDP replicas as the first remedy?",
      "choices": [
        {
          "label": "Use DDP replicas because each extra GPU automatically divides the model state.",
          "verdict": "avoid",
          "outcome": "The full model may still fail to fit on every GPU",
          "explain": "DDP replicates the complete model and splits data batches. It does not shard an oversized model replica."
        },
        {
          "label": "Check framework support for model-state sharding, then measure peak memory, communication, and convergence on a representative run.",
          "verdict": "best",
          "outcome": "The remedy targets the model-memory constraint",
          "explain": "A supported sharding approach can distribute model state when one replica does not fit. The team still needs to measure memory and communication costs."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Adding workers to single-process code.** Confirm the training framework starts and uses each worker.
- **Using DDP when a full model cannot fit on one GPU.** Evaluate supported state sharding instead.
- **Assuming horizontal scaling is linear.** Measure synchronization, input wait, and throughput.
- **Ignoring global batch changes.** Recheck learning behavior when per-worker batch size and worker count change.
- **Looking only at model weights.** Gradients, optimizer state, activations, and temporary tensors also consume memory.
- **Scaling compute before profiling.** Fix the input or preprocessing bottleneck if accelerators are idle.
:::

:::exam-lens Exam focus
- Distinguish vertical scaling from horizontal scaling.
- Choose DDP when full model replicas fit and the workload benefits from split data batches.
- Choose a supported sharding design when model state does not fit on one accelerator.
- Account for synchronization, input throughput, batch semantics, and memory beyond weights.
- Verify distributed execution with measured worker use and validation results.
:::

## Summary

- Diagnose whether the limit is model memory, data throughput, or another pipeline stage.
- DDP replicates a complete model and splits data batches across workers.
- Sharded approaches distribute model state when a full replica does not fit.
- More workers add communication and do not guarantee proportional speedup.
- Record hardware use, batch configuration, runtime, and validation quality together.
