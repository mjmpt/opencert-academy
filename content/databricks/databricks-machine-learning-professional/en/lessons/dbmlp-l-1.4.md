---
id: dbmlp-l-1.4
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids: [dbmlp-1.4]
lang: en
title: Select compute scaling and training parallelism
summary: Compare vertical and horizontal scaling, then distinguish data parallel training from model parallel training and their communication costs.
origin: ai-draft
sources:
  - url: https://www.databricks.com/learn/certification/machine-learning-professional
    title: Databricks Certified Machine Learning Professional
    checked: '2026-12-19'
    expect: ["Databricks Certified Machine Learning Professional"]
  - url: https://docs.databricks.com/aws/en/machine-learning/train-model/distributed-training
    title: Distributed training
    checked: '2026-12-19'
    expect: ["Distributed training", "Ray"]
  - url: https://docs.databricks.com/aws/en/machine-learning/train-model/distributed-training/distributed-ml-for-spark-connect
    title: Train Spark ML models on Databricks Connect with pyspark.ml.connect
    checked: '2026-12-19'
    expect: ["pyspark.ml.connect", "distributed training"]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Scenario
A media company trains an image classifier whose input pipeline is fast but whose GPU is continuously busy. A separate language model job has weights too large for one accelerator. The platform team must decide whether to add capacity to a worker, add workers, divide examples across workers, or divide model computation across devices.
:::

## What you need to know

### Scale vertically when one worker is the limiting unit

Vertical scaling increases resources available to a worker, such as memory, CPU, or accelerator capacity. It can reduce pressure from an oversized local dataset or a model that needs more device memory. It may also reduce the number of distributed coordination steps when the workload can run on one larger machine. The tradeoff is that a larger worker can cost more, may be less available, and has a finite capacity ceiling.

Before resizing, identify the constrained resource. High CPU use with idle accelerators suggests a data pipeline or CPU bottleneck. Accelerator memory exhaustion points to model or batch memory requirements. Low utilization across all devices may indicate input stalls, inefficient code, or a coordination bottleneck. A larger node does not fix a serial algorithm or an external data source that cannot feed it.

### Scale horizontally when work can be partitioned

Horizontal scaling adds workers. It helps when independent examples, parameter trials, or tasks can be assigned to different workers. A data-parallel job divides training examples among workers. Each worker calculates updates from its partition, then the training system synchronizes or aggregates updates so that workers continue with a consistent model state.

Horizontal scaling has communication and coordination costs. If workers exchange large gradients frequently, network overhead can limit speedup. If one partition is much slower than the rest, all workers may wait at synchronization points. For a job dominated by data loading, additional workers can increase pressure on storage or network services. Measure throughput and time per training step as worker count changes.

Do not compare a one-worker and many-worker result only by elapsed time. Include setup time, data preparation, utilization, failure recovery, and total resource use. If the distributed job takes longer to initialize but processes a much larger dataset, it may still be the appropriate design. State the workload size and target completion time in the decision record.

### Data parallelism and model parallelism solve different limits

In data parallelism, each worker has a copy of the model and processes a different portion of the training data. This can increase throughput when the model fits on each worker and examples can be processed independently. The workers must communicate updates or gradients according to the framework's training method. A small global batch may also need adjustment when the number of workers changes, which can affect optimization behavior.

In model parallelism, the model's layers, components, or tensors are split across devices because one device cannot hold or compute the whole model efficiently. Each training example may involve several devices in sequence or through coordinated operations. Model parallelism addresses model size or computation structure. It can create more frequent communication between devices and makes the software and failure model more complex.

Some workloads combine both approaches. A model can be sharded across devices within a worker group, while data batches are distributed among groups. This can improve scale for very large models, but requires framework support and careful resource placement. Do not assume Spark ML's distributed DataFrame execution is equivalent to distributing a neural network's layers. The algorithm and framework determine what is actually parallelized.

| Symptom or constraint | First scaling question | Possible approach | Main tradeoff |
|---|---|---|---|
| Worker memory is insufficient for the current model or data | Can a larger worker fit the workload? | Vertical scale or reduce per-worker memory use | Higher per-worker cost and finite ceiling |
| Many examples can be processed independently | Can workers hold identical model state? | Data parallelism across workers | Gradient synchronization and skew |
| Model parameters do not fit on one device | Can the framework partition the model? | Model parallelism or supported sharding | More communication and implementation complexity |
| Low utilization despite more workers | Is the bottleneck data, serial code, or coordination? | Fix the bottleneck before scaling | Additional capacity may produce no gain |

### Compare Spark and Ray at the right boundary

Spark is suited to distributed data processing and algorithms designed for Spark's execution model. Ray provides a general distributed execution framework and is used by Ray Tune and other Python workloads. The exam guide asks candidates to compare Ray and Spark for training distribution. Compare their actual role in the workflow: data preparation, model fit, trial scheduling, and resource lifecycle. They are not interchangeable labels for a cluster.

If Spark prepares features and Ray trains a model, define how the training data crosses that boundary and how worker packages are installed. If Spark ML fits the model, use supported Spark algorithms and keep transformations in the DataFrame workflow where possible. If a Python framework needs Ray workers, plan its cluster and data access explicitly. Avoid moving a large DataFrame to the driver just to hand it to another framework.

## How it works in practice

The image classifier team records a baseline with one worker, including rows per second, accelerator utilization, memory use, and validation quality. It then doubles worker count while keeping the effective batch and optimizer behavior controlled. If throughput barely changes, it checks storage throughput, preprocessing CPU time, and synchronization waits before adding more workers. For the oversized language model, it confirms that the training framework supports model sharding and identifies which layers or tensors are partitioned.

```text
Baseline:
  workers: 1
  examples_per_second: 820
  accelerator_memory: 91 percent
  input_wait: 8 percent

Trial:
  workers: 4
  examples_per_second: 2650
  accelerator_memory: 77 percent
  synchronization_wait: 19 percent
```

The sample shows improved throughput but not a fourfold increase. The team examines whether the extra synchronization cost is acceptable. It also checks model quality, because changing the global batch or training schedule can change convergence. The values above are illustrative measurements, not Databricks service guarantees.

For group-specific jobs, the team may distribute groups as independent tasks, provided each group's data fits the worker memory. For hyperparameter search, it may run independent trials concurrently. Those forms of parallelism are not the same as splitting one model's layers across devices. The operational plan should name the unit that is distributed and the state shared between workers.

:::predict An image classifier fits on one worker, its accelerator stays busy, and doubling workers raises examples per second but adds synchronization wait. What should the team measure before scaling further?
Compare throughput, synchronization, input wait, resource use, and validation quality at each worker count while controlling the effective batch behavior. Continue horizontal scaling only if measured gains justify communication and total resource cost; do not assume linear speedup.
:::

:::warning Common pitfalls
- **Adding workers before measuring the bottleneck.** Profile CPU, memory, storage, accelerator, and communication use.
- **Expecting linear speedup.** Include synchronization, shuffle, startup, and data access costs in the measurement.
- **Confusing more data workers with a larger model.** Data parallelism replicates model state; model parallelism partitions it.
- **Assuming a model sharding option exists for every framework.** Verify support and version requirements in the selected framework's documentation.
- **Changing batch size without considering training behavior.** Re-evaluate the optimizer schedule and validation quality.
- **Moving distributed data through the driver.** Keep data transfer and memory limits explicit at framework boundaries.
:::

:::exam-lens Exam focus
- Choose vertical scaling when the per-worker resource limit is the main constraint.
- Choose horizontal scaling when independent work can be distributed and coordination costs are acceptable.
- Distinguish data parallelism from model parallelism by identifying what is partitioned.
- Compare Spark and Ray based on the workload component each framework executes.
- Use measured throughput and resource signals to decide whether additional compute will help.
:::

## Summary

- Vertical scaling gives a worker more resources; horizontal scaling adds workers.
- Data parallelism partitions examples while each worker maintains model state.
- Model parallelism partitions model computation or state across devices.
- Distributed training introduces communication, synchronization, data access, and skew costs.
- Spark and Ray have different execution models and should be compared by task boundary.
- Measure end-to-end throughput and model quality before selecting a scale strategy.
