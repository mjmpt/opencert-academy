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

## Scenario

An inference pilot passes accuracy tests in a notebook but misses its latency target when deployed. The model file is large, the first request after startup takes tens of seconds, and batching is disabled. Engineers suspect the GPU, but the evidence points to format conversion, startup loading, and batch configuration. Your report must separate model size, runtime overhead, and capacity sizing so the team fixes the serving path rather than buying hardware first.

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

Exam questions on this topic reward sequencing. First identify what is actually visible, then choose the tool that owns that layer, then state the verification step. Distractors usually swap those steps: they reinstall a driver to fix a scheduling quota, restart a pod to fix a power cap, or check a single node to prove fabric health. If you can name the owner of each layer and the command that reads it, the correct option is usually the one that keeps those layers separate.
A second habit protects the conclusion: separate what the tool measured from what the workload experienced. Device counters, pod states, and switch ports each describe one layer, and the user visible symptom lives at the join between layers. Writing the claim at the correct layer prevents the classic overstatement where a healthy link is reported as a healthy job, or a ready pod is reported as a serving model. Exam scenarios reward that precision because distractors routinely promote evidence from the wrong layer.

### Reading evidence and choosing safely

Read output literally. Fields such as utilisation, memory used, temperature, power draw, and fault codes each answer a narrow question, and none of them answers the others. A healthy utilisation value can hide a memory shortage, a running pod can still return application errors, and a link up state proves only that one port negotiated. Match each field to the claim you are making in the ticket, and you will avoid overstating what a single command proved.
Documentation is part of the fix, not paperwork after it. The next engineer inherits the command, the before and after values, and the layer that moved, which is enough to reproduce the reasoning without repeating the incident. Keep screenshots out of the record when a field or a counter proves the point, and state the expected condition in advance so success is judged against a criterion rather than recognised by vibes after the fact.

A useful habit on a production estate is to print the current value before changing it and to keep that output with the ticket. Tools in this lesson are mostly read only while investigating, so a repeated check is cheap insurance. Where a command can modify state, state the target node, pod, device, or queue in full rather than relying on defaults, because schedulers, cron jobs, and rescue sessions often start somewhere unexpected. Prefer explicit names in scripts and job specifications, quote values that may contain spaces, and check the exit code of the previous command before chaining the next one. Those small habits prevent the classic accident where a relative assumption writes the fix to the wrong node or an untested setting reaches a healthy queue.

## How it works in practice

Benchmark the converted engine on the serving host and record memory and utilisation alongside latency percentiles from the serving stack. The commands above are placeholders for that measured run on a host that has the tool installed.

```bash
trtexec --loadEngine=model.engine --bench --duration=30 --warmUp=1000 2>/dev/null || echo trtexec-measure-on-serving-host
nvidia-smi --query-gpu=memory.used,utilization.gpu --format=csv
```

The useful comparison is converted engine versus original checkpoint under the same request mix, including the first minute after startup. If conversion fixes startup and steady latency, the GPU was never the bottleneck. If conversion helps steady state but cold replicas still breach the budget, readiness gating and warm capacity are the missing pieces. Record precision, batch settings, and percentiles together, because any one number alone can hide the regression. This evidence also tells procurement whether the next purchase should be more serving replicas or simply a better serving configuration.

## Common pitfalls

- **Serving the raw training checkpoint.** Conversion and validation are part of deployment, not optional optimisation.
- **Choosing precision by habit.** The right format depends on measured accuracy loss for this model.
- **Maximising batch size alone.** Throughput gains can breach the latency budget for waiting requests.
- **Sending traffic to cold replicas.** Readiness must mean the model is loaded, not merely that the process started.
- **Sizing from peak vendor figures.** Measured rates on the real model decide replica counts.

## Exam focus

- For training and inference: sizing, precision, and serving paths, name the layer that owns the decision, such as hardware, driver, fabric, scheduler, or serving runtime, before choosing any tool or purchase.
- Distinguish what each metric proves on its own from the combination that supports the conclusion, and reject options that promote evidence from the wrong layer.
- Choose the mechanism that attacks the named bottleneck, whether that is device memory, fabric bandwidth, queueing, power, or model conversion, rather than the most powerful sounding option.
- State the verification command and the expected field or counter after the change, including the persistence or resubmission step where settings only apply to new work.
- Price decisions per useful outcome, such as per successful job, per served request, or per delivered training step, instead of per device or per port.

## Summary

- Model conversion: Build serving engines in the pipeline and test accuracy after conversion.
- Precision choices: Validate accuracy for each precision choice.
- Batching behaviour: Tune batch size against latency, not throughput alone.
- Startup and loading cost: Gate traffic on readiness, not process startup.
- Capacity from measured rates: Measure on your model, then size with headroom.
