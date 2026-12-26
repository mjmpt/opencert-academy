---
id: pmle-l-3.2c
exam: gcp-pmle
exam_version: "Professional Machine Learning Engineer exam guide with Gemini Enterprise Agent Platform"
objective_ids: [pmle-3.2]
lang: en
title: "Distributed training for large models and data parallel workloads"
summary: "Data parallelism scales dataset throughput across workers. Model parallelism splits models too large for one device. Profiling picks the scaling lever. Checkpoints protect long runs from restarts. Distributed runs need their own quality comparison."
origin: ai-draft
sources:
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/machine-learning/training/distributed-training
    title: "Distributed training (Gemini platform)"
    checked: 2026-12-10
    expect: ["Distributed training"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/machine-learning/training/overview
    title: "Serverless training overview (Gemini platform)"
    checked: 2026-12-10
    expect: ["Serverless training overview"]
  - url: https://docs.cloud.google.com/compute/docs/gpus
    title: "GPU machine types (Compute Engine)"
    checked: 2026-12-10
    expect: ["GPU machine types"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A vision model training run now takes two days on one accelerator and the dataset has outgrown a single machine. The team lead proposes distributed training with data parallel workers, checkpointing and a shared staging location. The platform engineer must explain what parallelism buys, what it costs in communication and complexity, and which bottleneck evidence justifies the move instead of simply renting a larger machine.
:::


:::predict A single accelerator reports 91% device use and 6% input wait, while a two-worker trial cuts step time but changes effective batch size and worsens held out quality; what is the next defensible action?
Answer: Keep the single-worker result as the quality baseline, treat the distributed run as a changed training experiment, and test a justified batch or learning-rate configuration with checkpoints before comparing total cost and held out quality again.
:::

## What you need to know

### Parallelism patterns in plain terms

Data parallelism replicates the model across workers, gives each worker a shard of the dataset, and averages parameter updates so the workers train one logical model faster. Model parallelism splits a single model across devices when the model itself does not fit or compute efficiently on one device. Pipeline approaches combine both patterns for very large models. Most business workloads that outgrow one machine need data parallelism first, because the dataset grew while the model stayed modest. The platform distributed training documentation covers these patterns for training jobs on the Agent Platform.

Communication is the tax on parallelism. Workers exchange gradients or parameters through the training framework, and slow interconnects or oversized synchronisation steps can erase the speed gains. Batch size usually grows with worker count to keep devices busy, and learning rate behaviour changes with effective batch size, so a distributed run is a new experiment rather than a pure speed switch. Compare quality on held out data after the move. A faster run that quietly changes the optimisation dynamics can produce a worse model at higher cost.

### When one bigger machine is the right answer

Distributed training is not the first lever for every slow run. Input pipelines that cannot feed the accelerator, inefficient data loading from storage, and oversized logging can starve a single device while a bigger device would not help either. Profile the single machine run first: device utilisation, input wait time and step time breakdown tell you whether compute, data or synchronisation will dominate after scaling. If the model fits comfortably and input feeding is the bottleneck, fixing the data path beats adding workers.

Quotas and machine availability also shape the choice. Accelerator optimized machine types exist in specific forms and regions, and large distributed configurations need capacity planning ahead of the run. The scaling decision should include a costed comparison: hours on one large configuration versus hours across workers, including failed and restarted runs. Exam stems that mention a model too large for one device point to model parallelism, while stems that mention a huge dataset and a deadline point to data parallelism with checkpointing.

### Checkpoints, restarts and experiment hygiene

Long distributed runs fail in ordinary ways: a worker dies, storage hiccups, or a bad data shard poisons an epoch. Checkpointing periodically saves model and optimiser state so the job can resume without restarting from zero. Checkpoint locations live in the staging bucket or other configured storage with access for the job identity. Restart policy and checkpoint frequency trade storage and time cost against lost progress. For runs measured in days, that trade is usually worth paying, and the runbook should state the resume procedure before launch.

Distributed runs still belong in experiment tracking. Log worker count, effective batch size, parallelism pattern and hardware types beside parameters and metrics. A quality change after a parallelism change is then attributable, and the next team can reproduce the configuration. Keep the single machine baseline results for comparison. If distributed training delivers speed without quality loss at lower unit cost for the deadline, it earns its complexity. If it delivers neither, the honest answer is a bigger single machine or a better data path, recorded with the profiling evidence.

## How it works in practice

Before proposing workers, the engineer profiles one run and records where time goes. The snippet summarises the profile fields the team must fill before any scaling decision.

```python
profile = {
    "device_utilisation": 0.92,
    "input_wait_share": 0.08,
    "steps_per_second": 4.2,
    "dataset_shards": 64,
}
if profile["input_wait_share"] > 0.4:
    print("fix the data path before adding workers")
else:
    print("compute bound: evaluate data parallel workers")
```

The profile gates the scaling conversation. High device utilisation with low input wait means the accelerator is the bottleneck, so data parallel workers or a larger configuration deserve a costed trial. High input wait means workers would wait together, and the fix belongs in data loading, caching or shard layout. Record the profile beside the experiment run, then trial the distributed configuration with checkpoints enabled and compare wall clock time, quality on held out data and total cost against the single machine baseline. The comparison, not enthusiasm for parallelism, decides the production training shape.

Checkpoint economics illustrate why distributed design needs numbers rather than enthusiasm. A two day run checkpointing every epoch might lose at most one epoch of progress on failure, while checkpointing every few minutes can consume a measurable share of step time writing large optimiser states. The team measures checkpoint cost in a trial segment, then sets the interval so overhead stays a small single digit share of runtime while worst case lost work stays acceptable for the deadline. Storage location shapes the choice as well, because checkpoint writes compete with data reads on the same staging destination in poorly separated layouts. A dedicated checkpoint prefix with lifecycle rules keeps recovery artefacts available without confusing them with promotion artefacts. Restart procedure rehearsal matters more than interval theory: the team kills a trial run deliberately, resumes from checkpoint, and verifies that metrics and data order continue coherently. Runbooks that have never resumed a job by rehearsal discover their gaps at hour thirty of a real failure. Distributed training earns adoption when profiling, checkpoint economics and rehearsed recovery all show up in the trial record beside quality and total cost.

### Comparison

| Evidence | Likely bottleneck | First move |
| --- | --- | --- |
| High device use, low input wait | Compute bound | Trial data parallel workers |
| High input wait share | Data path starves device | Fix loading, caching or shards |
| Model does not fit one device | Memory bound | Model parallel pattern or bigger device |
| Long run lost to one failure | No resume path | Checkpointing and restart policy |
| Quality shifted after scaling | Effective batch changed | Retune and compare held out quality |

Profile first, parallelise second. The bottleneck evidence chooses between a bigger machine, a fixed data path and true distributed training, and each choice carries a different cost shape. Distributed training earns its complexity when compute bound scaling is measured, checkpointed and compared.

```oca-lab
{
  "id": "pmle-3-2c-scaling-decision-branch",
  "type": "branch",
  "title": "Decide whether worker scaling is justified",
  "start": "single_worker_profile",
  "nodes": {
    "single_worker_profile": {
      "prompt": "A single-device profile shows 92% utilisation and 7% input wait. The model fits in memory. Which trial is best justified?",
      "choices": [
        {
          "label": "Trial data parallel workers with a measured cost and quality comparison",
          "next": "distributed_result",
          "outcome": "The profile supports testing compute scaling while keeping promotion evidence.",
          "verdict": "best",
          "explain": "High device use and low input wait indicate compute pressure. A bounded data-parallel trial can test throughput, but must record worker count, effective batch, cost, and held out quality."
        },
        {
          "label": "Add workers without changing the run record or evaluation",
          "outcome": "A faster job would be difficult to compare and might change training behavior.",
          "verdict": "avoid",
          "explain": "Worker count can alter effective batch and optimisation behavior. Without tracked configuration and comparable quality evaluation, speed alone cannot justify promotion."
        }
      ]
    },
    "distributed_result": {
      "prompt": "The trial is faster, but held out quality falls and checkpoint writes add noticeable overhead. What is the next decision?",
      "choices": [
        {
          "label": "Keep the baseline and test batch and checkpoint settings as a new experiment",
          "outcome": "The next trial isolates changed training behavior and recovery overhead.",
          "verdict": "best",
          "explain": "The distributed configuration changed more than runtime. Retain the single-device result, test justified settings with checkpoint recovery, and compare total cost and held out quality before choosing."
        },
        {
          "label": "Promote because wall clock time improved",
          "outcome": "The decision ignores a quality regression and added run cost.",
          "verdict": "avoid",
          "explain": "A deadline gain does not erase the quality loss. Keep the baseline and investigate effective batch settings and checkpoint interval in a measured follow-up."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Adding workers to a run whose input path already starves one device.
- Assuming effective batch size changes have no quality effect.
- No checkpoints on multi day runs, so one failure restarts everything.
- Comparing distributed cost per hour instead of cost per finished run.
- Scaling without logging worker count and hardware in the run record.
:::

:::exam-lens Exam focus
- Distinguish data parallelism from model parallelism.
- Profile compute versus input bottlenecks before scaling.
- Account for communication tax and effective batch size.
- Checkpoint long runs with a stated resume path.
- Compare quality, time and total cost against baseline.
:::

## Summary

- Data parallelism scales dataset throughput across workers.
- Model parallelism splits models too large for one device.
- Profiling picks the scaling lever.
- Checkpoints protect long runs from restarts.
- Distributed runs need their own quality comparison.
