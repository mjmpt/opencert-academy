---
id: aiio-l-1.2b
exam: nca-aiio
exam_version: "not stated on the page"
objective_ids: [aiio-1.2]
lang: en
title: "Training and inference: sizing, precision, and serving paths"
summary: "Size memory and capacity for training and inference and explain compiled serving formats such as TensorRT engines."
origin: ai-draft
sources:
  - url: https://docs.nvidia.com/deeplearning/tensorrt/latest/index.html
    title: "NVIDIA TensorRT Documentation (NVIDIA Docs)"
    checked: 2026-12-09
    expect: ["gpu", "inference", "tensorrt", "cuda"]
  - url: https://docs.nvidia.com/deeplearning/frameworks/
    title: "NVIDIA Deep Learning Frameworks (NVIDIA Docs)"
    checked: 2026-12-09
    expect: ["gpu", "inference", "tensorrt", "cuda"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An inference pilot passes accuracy tests in a notebook but misses its latency target when deployed. The model file is large, the first request after startup takes tens of seconds, and batching is disabled. Engineers suspect the GPU, but the evidence points to format conversion, startup loading, and batch configuration. Your report must separate model size, runtime overhead, and capacity sizing so the team fixes the serving path rather than buying hardware first.
:::

## What you need to know

### Core ideas for this decision

**Model conversion**: A trained checkpoint is converted into an optimised engine for the serving runtime, a step TensorRT performs by fusing operations and selecting kernels for the target GPU. The converted engine is tied to its build environment, so conversion belongs in the deployment pipeline with validation. Build serving engines in the pipeline and test accuracy after conversion.

**Precision choices**: Reduced precision formats such as FP16 or INT8 lower memory use and can raise throughput, while training keeps the state needed for stable weight updates. The acceptable precision depends on accuracy tolerance, so it is a measured product decision rather than a universal default. Validate accuracy for each precision choice.

**Batching behaviour**: Serving systems group concurrent requests into batches to reuse GPU work, trading a small waiting delay for higher throughput. Batching limits must match the latency budget, because an oversized batch can improve a benchmark while breaching response time for early requests in the queue. Tune batch size against latency, not throughput alone.

| Knob | Helps throughput when | Risks |
|---|---|---|
| Larger batch | Requests queue in numbers | Tail latency grows |
| Reduced precision | Accuracy margin allows it | Output drift versus reference |
| Prebuilt engine | Startup must be fast | Engine tied to build target |
| Warm replicas | Traffic is spiky | Idle capacity cost |

### How the pieces fit together

**Startup and loading cost**: Loading parameters and building optimised kernels at startup can dominate the first requests after deployment. Warm replicas, prebuilt engines, and health readiness checks prevent cold replicas from receiving traffic before they can serve it. Gate traffic on readiness, not process startup.

**Capacity from measured rates**: Capacity should be derived from measured request rate, per replica throughput at target precision, and a headroom margin for spikes and maintenance. Vendor peak figures are a starting point for a test, not a capacity plan. Measure on your model, then size with headroom.

## How it works in practice

Benchmark the converted engine on the serving host and record memory and utilisation alongside latency percentiles from the serving stack. The commands above are placeholders for that measured run on a host that has the tool installed.

```bash
trtexec --loadEngine=model.engine --bench --duration=30 --warmUp=1000 2>/dev/null || echo trtexec-measure-on-serving-host
nvidia-smi --query-gpu=memory.used,utilization.gpu --format=csv
```

The useful comparison is converted engine versus original checkpoint under the same request mix, including the first minute after startup. If conversion fixes startup and steady latency, the GPU was never the bottleneck. If conversion helps steady state but cold replicas still breach the budget, readiness gating and warm capacity are the missing pieces. Record precision, batch settings, and percentiles together, because any one number alone can hide the regression. This evidence also tells procurement whether the next purchase should be more serving replicas or simply a better serving configuration.

:::warning Common pitfalls
- **Serving the raw training checkpoint.** Conversion and validation are part of deployment, not optional optimisation.
- **Choosing precision by habit.** The right format depends on measured accuracy loss for this model.
- **Maximising batch size alone.** Throughput gains can breach the latency budget for waiting requests.
- **Sending traffic to cold replicas.** Readiness must mean the model is loaded, not merely that the process started.
- **Sizing from peak vendor figures.** Measured rates on the real model decide replica counts.
:::

:::exam-lens Exam focus
A model that fits for inference may still run out of memory during training. Look for gradients, optimizer state and saved activations in the memory budget. If the failure begins at a repeatable batch size, compare peak memory during the same step. If a smaller batch also fails before any data reaches the device, investigate model loading and the runtime first. Record which allocation failed before recommending a larger accelerator.
:::

### Incident evidence: memory pressure has a different signature

A nightly fine tuning job fails after the batch size increases. The scheduler records a successful GPU allocation, the framework log reports an out of memory condition during the forward pass, and the previous smaller batch completed on the same node. A competing explanation is a device health fault, especially if a monitor also reports high utilization. Check whether the error is repeatable at the same allocation boundary and whether other jobs can use the device. Utilization is not a memory measure, and a successful allocation is not proof that the full training state fits.

Training memory includes model parameters, gradients, optimizer state, and activations. Batch size can raise activation memory even when model weights do not change. Compare the recorded batch, sequence or input dimensions, precision, checkpoint settings, and memory high water mark with the last successful run. Inspect scheduler allocation and device memory telemetry for the same interval. If the error follows the larger batch and memory approaches the device limit while unrelated small jobs remain healthy, capacity pressure is more plausible than hardware failure. If memory is available yet device resets appear in system logs, route the case to hardware and driver health review instead.

A safe next experiment changes one workload parameter on a test allocation, such as restoring the prior batch size, and records peak memory and step completion. Gradient accumulation may preserve an effective batch while reducing per step memory, but it changes runtime and must be validated for that job. Checkpointing helps recover from interruptions. It does not by itself make an oversized live batch fit. Scale out only after verifying that distributed communication and optimizer behaviour support it. Keep the accepted configuration in version control and verify the submitted job actually uses it, since editing a config file after submission cannot alter an already running process.

```oca-lab
{
  "id": "aiio-l-1.2b-branch-ops",
  "type": "branch",
  "title": "Find a batch size that fits",
  "prompt": "Evaluate a training run against its memory budget.",
  "start": "inspect",
  "nodes": {
    "inspect": {
      "prompt": "A batch of 16 completes a training step. At 32 the same model reaches the device memory limit and fails during allocation. No reset is logged. Which trial isolates the effect of batch size?",
      "choices": [
        {
          "label": "Keep the model and optimizer fixed and test a batch of 24 on the same GPU.",
          "verdict": "best",
          "outcome": "One independent variable changes between trials.",
          "explain": "The recorded memory high water mark can be compared with the last successful fine tuning run after changing only batch size.",
          "next": "verify"
        },
        {
          "label": "Try a batch of 24 while also changing precision and optimizer.",
          "verdict": "avoid",
          "outcome": "Three settings now differ from the baseline.",
          "explain": "Changing batch, precision, and optimizer settings together would not reveal which training state caused the allocation failure."
        }
      ]
    },
    "verify": {
      "prompt": "A batch of 24 starts successfully. How should the operator validate the trial?",
      "choices": [
        {
          "label": "Accept the startup script exit code as proof of capacity.",
          "verdict": "avoid",
          "outcome": "The script can finish before the first expensive allocation.",
          "explain": "A zero exit status does not show that the larger training state fits or that the job completed a step."
        },
        {
          "label": "Record peak device memory and step completion across successive representative steps.",
          "verdict": "best",
          "outcome": "The record shows the observed memory margin under training load.",
          "explain": "A repeated memory measurement and completed step test whether the approved batch configuration is viable."
        }
      ]
    }
  }
}
```

:::predict The larger fine tuning batch repeatedly fails with an out of memory error, device memory reaches its limit, a smaller batch succeeds on the same GPU, and no reset appears in system logs. What is the best first controlled change?
Restore the previously successful batch size in a test allocation and record peak memory and completion. This directly tests workload memory pressure while keeping the device and software stack constant.
:::

## Summary

- Model conversion: Build serving engines in the pipeline and test accuracy after conversion.
- Precision choices: Validate accuracy for each precision choice.
- Batching behaviour: Tune batch size against latency, not throughput alone.
- Startup and loading cost: Gate traffic on readiness, not process startup.
- Capacity from measured rates: Measure on your model, then size with headroom.
