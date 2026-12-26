---
id: pmle-l-3.3
exam: gcp-pmle
exam_version: "Professional Machine Learning Engineer exam guide with Gemini Enterprise Agent Platform"
objective_ids: [pmle-3.3]
lang: en
title: "Choosing training hardware: CPU, GPU and TPU machine shapes"
summary: "Workload shape and framework decide hardware fit. Machine shapes balance device, memory and input path. Quota and region constrain real schedules. Utilisation governs realised training cost. Evidence beats request order for scarce capacity."
origin: ai-draft
sources:
  - url: https://docs.cloud.google.com/compute/docs/gpus
    title: "GPU machine types (Compute Engine)"
    checked: 2026-12-10
    expect: ["GPU machine types"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/machine-learning/training/overview
    title: "Serverless training overview (Gemini platform)"
    checked: 2026-12-10
    expect: ["Serverless training overview"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/machine-learning/training/distributed-training
    title: "Distributed training (Gemini platform)"
    checked: 2026-12-10
    expect: ["Distributed training"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
Three teams request accelerators for next month. The tabular team wants GPUs for a gradient boosting run that finishes on CPU in an hour. The vision team needs GPU workers for image training that misses its deadline. A language team asks whether TPU machine types fit its training framework. The platform lead must allocate scarce accelerator capacity by workload evidence rather than by request order, and explain quota and region limits to the teams that lose out.
:::


:::predict Three requests compete for one GPU window: a tabular job already finishes on CPU in 50 minutes, a vision run is compute-bound at 93% utilisation and misses its deadline, and a TPU request has no framework compatibility trial; who has the strongest evidence for allocation?
Answer: The vision team has the strongest case, subject to shape memory fit and regional quota, because its trial demonstrates a compute-bound deadline problem. The tabular and TPU requests need workload-specific evidence before consuming scarce capacity.
:::

## What you need to know

### Accelerator fit by workload shape

GPUs accelerate parallel numeric work common in image, language and many neural network workloads, across a family of accelerator optimised machine types in Compute Engine and managed training. TPUs are specialised accelerators for tensor heavy training and inference shapes supported by the relevant frameworks and machine types. CPUs remain efficient for tabular algorithms, preprocessing heavy jobs and small models where accelerator overhead buys nothing. The GPU machine types documentation lists the available shapes so teams can match memory, accelerator count and interconnect expectations to their model.

Framework support decides as much as silicon. A team whose code path, libraries and checkpoint format run well on GPU should not migrate to TPU machine types for a marginal theoretical gain. Conversely, a workload already expressed for TPU shapes should not be forced onto GPUs by habit. Ask each team for evidence: device utilisation on a trial run, step time, memory footprint and framework path. Allocation by loudest request wastes the scarcest resource in the programme.

### Machine shapes, memory and interconnect

Machine type selection balances accelerator count, host memory, vCPU count for input processing and interconnect speed for distributed runs. A GPU rich shape with too little host memory or too few input workers starves during data loading. A balanced shape with fewer accelerators can finish a job sooner when the data path feeds it properly. For distributed training, interconnect bandwidth determines how painful synchronisation becomes at scale. Match the whole shape to the profile, not the accelerator name alone.

Memory fit is a hard constraint. Model parameters, optimiser state, activations and batches must fit device and host memory for the chosen configuration, or the job fails before tuning begins. Estimate memory needs from a trial run at reduced scale and record the headroom. Oversized shapes waste quota that other teams need, while undersized shapes fail expensively. The exam tests this matching habit with stems that give model size, dataset size and deadline, expecting the candidate to pick the shape that fits with headroom rather than the largest available name.

### Quota, region and scheduling reality

Accelerator capacity is quota governed and region specific. A shape available in one region may be unavailable or fully allocated in another, and quota increases take lead time. Training plans must check quota for the chosen shape and region before promising deadlines. Serverless training options manage provisioning within supported configurations, while custom shapes demand explicit capacity planning. Include quota checks in the project plan beside the model design, because a perfect hardware choice without capacity is a schedule slip waiting for its date.

Cost follows the shape, not the intention. Accelerator hours dominate most distributed training budgets, so utilisation matters as much as hourly rate. A job that keeps devices busy at high utilisation on a mid sized shape often beats a large shape idling through input waits. Record achieved utilisation and cost per finished run in the experiment record. Finance reviews reward teams that can show that arithmetic, and the next allocation round should use it as evidence rather than anecdote.

## How it works in practice

The allocation meeting uses a one row evidence table per team. The snippet encodes the rule the lead applies: accelerator requests need utilisation evidence from a trial.

```python
requests = [
    {"team": "tabular", "device": "cpu",
     "trial_utilisation": 0.85, "hourly_cost": 1.0},
    {"team": "vision", "device": "gpu",
     "trial_utilisation": 0.90, "hourly_cost": 6.0},
    {"team": "language", "device": "tpu",
     "trial_utilisation": 0.88, "hourly_cost": 8.0},
]
for req in requests:
    print(req["team"], req["device"],
          f"utilisation {req['trial_utilisation']:.0%}")
```

The table forces the allocation conversation onto evidence. The tabular team shows strong CPU utilisation with no accelerator trial, so its request for GPUs needs a benchmark showing a step time gain before scarce capacity moves. The vision and language teams show accelerator bound trials, which justify their shapes, subject to quota in the chosen region and memory fit. Record the trial identifiers beside the allocation decision. Teams that lose the round get a clear path: return with a profile showing the bottleneck the requested shape removes.

Quota planning deserves calendar discipline because accelerator scarcity rarely announces itself at project kickoff. The platform lead reviews upcoming training demand per region and shape alongside quota levels, then reserves or requests increases ahead of committed deadlines. Teams whose shapes are available share capacity through scheduling windows and utilisation evidence. Teams requesting scarce shapes without trial evidence wait behind profiled demand, which creates a healthy incentive to benchmark early. Region choice interacts with data placement and endpoint latency for serving shapes, so quota shopping across regions involves data movement and compliance review rather than a simple price comparison. Record quota assumptions in the project plan with the date checked, because quotas and allocations change. A plan that states the shape, region, quota identifier and check date gives the platform team something actionable. A plan that states only a machine family name gives everyone a debate. The exam scenario pattern is consistent here: deadlines fail on unaccompanied hardware names, while profiled shapes with quota evidence and memory headroom survive allocation review and actually start on schedule.

### Comparison

| Workload shape | Likely hardware | Evidence to demand |
| --- | --- | --- |
| Tabular boosting on CPU well | CPU machine type | Accelerator trial beats CPU step time |
| Image neural network training | GPU workers | Device utilisation and memory fit |
| Tensor heavy framework path | TPU machine type where supported | Framework and shape compatibility |
| Input starved job | Balanced shape, fixed data path | Input wait share measured |
| Multi worker run | Shape with strong interconnect | Synchronisation cost at scale |

Hardware allocation is an evidence exercise. Utilisation trials, memory fit, framework support and quota checks decide who gets scarce accelerators. The largest shape is rarely the right answer to an unprofiled request.

:::warning Common pitfalls
- Requesting GPUs for jobs that already finish efficiently on CPU.
- Ignoring host memory and input workers while choosing an accelerator shape.
- Promising deadlines before checking regional quota for the shape.
- Forcing a framework onto hardware its preferred path does not support.
- Comparing hourly rates instead of cost per finished run.
:::

:::exam-lens Exam focus
- Match CPU, GPU and TPU shapes to workload evidence.
- Demand utilisation and memory fit from trial runs.
- Check quota and region availability before promising dates.
- Balance host resources for the data path.
- Judge hardware by cost per finished run.
:::

## Summary

- Workload shape and framework decide hardware fit.
- Machine shapes balance device, memory and input path.
- Quota and region constrain real schedules.
- Utilisation governs realised training cost.
- Evidence beats request order for scarce capacity.
