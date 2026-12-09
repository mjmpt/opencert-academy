---
id: aiio-l-1.2
exam: nca-aiio
exam_version: "not stated on the page"
objective_ids: [aiio-1.2]
lang: en
title: "Training versus inference architecture requirements"
summary: "Compare training and inference by compute, memory, precision, latency, networking, and scaling needs."
origin: ai-draft
sources:
  - url: https://www.nvidia.com/en-us/learn/certification/ai-infrastructure-operations-associate/
    title: "NVIDIA AI Infrastructure and Operations Associate certification (NVIDIA)"
    checked: 2026-12-09
    expect: ["gpu", "training", "inference", "data center"]
  - url: https://docs.nvidia.com/deeplearning/tensorrt/latest/index.html
    title: "NVIDIA TensorRT Documentation (NVIDIA Docs)"
    checked: 2026-12-09
    expect: ["gpu", "inference", "tensorrt", "cuda"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A product team asks infrastructure to reuse the training cluster for a customer facing inference service before the next release. The training nodes are powerful but oversubscribed, cold start times are long, and the service level target is a few hundred milliseconds per request. You must explain which parts of the training architecture transfer, which parts do not, and what separate capacity and serving design the inference workload needs.

## What you need to know

### Core ideas for this decision


**Training compute pattern**: Training is throughput oriented batch work that runs large numbers of repeated operations over datasets for hours or days. It prefers many GPUs, high memory bandwidth, fast interconnects, and checkpoint storage, and it tolerates queueing because jobs are submitted in advance. Optimise training for throughput and utilisation over time.

**Inference latency pattern**: Inference serves individual requests under a latency budget, so tail latency, cold start, and request batching matter as much as raw throughput. A powerful but busy training node can be a poor inference target because sharing adds queueing delay to every request. Optimise inference for latency and predictable capacity.

**Memory behaviour**: Training must hold parameters, gradients, optimiser state, and activations, so memory demand grows with model and batch size during the run. Inference mainly holds parameters and the active batch, so a smaller memory footprint can serve the same model if quantisation and batching are chosen well. Size training memory for the full training state, not weights alone.

| Need | Training | Inference |
|---|---|---|
| Primary goal | Throughput on large batches | Latency per request |
| Scheduling | Queued batch jobs | Steady serving capacity |
| Memory | Parameters plus gradients and optimiser state | Parameters plus active batch |
| Failure handling | Checkpoint and resume | Redundant serving capacity |
| Networking | Collective communication at scale | Request routing and model loading |

### How the pieces fit together

**Precision and model format**: Training usually keeps higher precision state for stable updates, while inference often converts a trained model to a reduced precision or compiled serving format. Conversion is part of the deployment pipeline and must be validated against accuracy targets. Separate the training format from the serving format.

**Availability expectations**: Training jobs can checkpoint and restart, so brief interruptions are costly but recoverable. Inference services are expected to stay available, so capacity planning includes headroom, rolling updates, and graceful draining rather than checkpoint logic. Design inference capacity for continuous availability.

Good practice is to treat every change as a small experiment with a rollback thought through in advance. Note the current value before you touch it, prefer a dry run or a validation mode where the tool offers one, and keep a second terminal or session open when the change could affect running jobs. After the change, verify from a fresh shell rather than the shell that made the change, because cached environment, loaded libraries, and already open sessions can hide a mistake. Finish by confirming persistence across the expected restart path for drivers, services, and scheduled jobs.
That discipline also applies to neighbouring systems. A change that looks local on one node can alter shared drivers, fabric settings, or scheduler policy for every job that follows, so the ticket record should name the blast radius before the change is approved. Prefer the narrowest reversible step, keep the previous values in the ticket, and re-run the identical read only check afterwards. When the result disagrees with expectation, the comparison itself becomes the evidence for the next step rather than a fresh guessing round.

### Reading evidence and choosing safely

Document the verification in plain terms that another administrator can audit. State the command, the relevant line of output, and the expected condition. Avoid copying a full screen of output into a ticket when a utilisation field, a counter, or a single log line proves the point. If verification fails, the next step is to narrow the layer again rather than widening the change. Repeated broad changes destroy the evidence you need and are a favourite trap in scenario questions.
Capacity decisions deserve the same treatment. Record the assumption behind every number, such as batch size, precision, device draw, or request rate, so a reviewer can recompute the result when conditions change. Infrastructure that was sized for one model generation is routinely asked to carry the next, and the recorded assumptions are the only honest way to predict the impact. Put the assumption and the measurement source in the ticket together, never the bare conclusion alone.

A useful habit on a production estate is to print the current value before changing it and to keep that output with the ticket. Tools in this lesson are mostly read only while investigating, so a repeated check is cheap insurance. Where a command can modify state, state the target node, pod, device, or queue in full rather than relying on defaults, because schedulers, cron jobs, and rescue sessions often start somewhere unexpected. Prefer explicit names in scripts and job specifications, quote values that may contain spaces, and check the exit code of the previous command before chaining the next one. Those small habits prevent the classic accident where a relative assumption writes the fix to the wrong node or an untested setting reaches a healthy queue.

## How it works in practice

The calculation below is deliberately simple: divide peak requests by measured per replica throughput, add headroom, and round up. Measure per replica throughput on the serving stack rather than borrowing a training benchmark.

```bash
# Estimate serving replicas from a latency budget (illustrative sizing)
python3 - <<'PY'
req_per_sec=120
per_replica=40
headroom=0.30
replicas=int(req_per_sec/per_replica*(1+headroom))+1
print('replicas with headroom:', replicas)
PY
```

Training throughput numbers do not answer this question, because they measure large batch processing rather than request latency under the serving budget. The ticket should record the measured per replica rate, the peak request assumption, and the headroom choice, so capacity can be revisited when traffic changes. If the result exceeds the spare training capacity, that is evidence for separate inference capacity rather than evidence that the training team is misusing its cluster. The same method also exposes cold start cost: a replica that takes minutes to load a model cannot absorb a sudden traffic spike unless warm capacity already exists.

## Common pitfalls

- **Reusing training benchmarks for serving.** Large batch throughput does not predict per request latency.
- **Sizing memory from weights alone.** Training also stores gradients, optimiser state, and activations.
- **Ignoring tail latency.** Average response time can look fine while the slowest requests breach the budget.
- **Sharing nodes without isolation.** Neighbouring training jobs add queueing delay that serving cannot absorb.
- **Forgetting model conversion.** An unconverted training checkpoint is usually not the serving artefact.

## Exam focus

- For training versus inference architecture requirements, name the layer that owns the decision, such as hardware, driver, fabric, scheduler, or serving runtime, before choosing any tool or purchase.
- Distinguish what each metric proves on its own from the combination that supports the conclusion, and reject options that promote evidence from the wrong layer.
- Choose the mechanism that attacks the named bottleneck, whether that is device memory, fabric bandwidth, queueing, power, or model conversion, rather than the most powerful sounding option.
- State the verification command and the expected field or counter after the change, including the persistence or resubmission step where settings only apply to new work.
- Price decisions per useful outcome, such as per successful job, per served request, or per delivered training step, instead of per device or per port.

## Summary

- Training compute pattern: Optimise training for throughput and utilisation over time.
- Inference latency pattern: Optimise inference for latency and predictable capacity.
- Memory behaviour: Size training memory for the full training state, not weights alone.
- Precision and model format: Separate the training format from the serving format.
- Availability expectations: Design inference capacity for continuous availability.
