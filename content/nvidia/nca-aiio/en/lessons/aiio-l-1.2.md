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

:::brief Scenario
A product team asks infrastructure to reuse the training cluster for a customer facing inference service before the next release. The training nodes are powerful but oversubscribed, cold start times are long, and the service level target is a few hundred milliseconds per request. You must explain which parts of the training architecture transfer, which parts do not, and what separate capacity and serving design the inference workload needs.
:::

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

:::warning Common pitfalls
- **Reusing training benchmarks for serving.** Large batch throughput does not predict per request latency.
- **Sizing memory from weights alone.** Training also stores gradients, optimiser state, and activations.
- **Ignoring tail latency.** Average response time can look fine while the slowest requests breach the budget.
- **Sharing nodes without isolation.** Neighbouring training jobs add queueing delay that serving cannot absorb.
- **Forgetting model conversion.** An unconverted training checkpoint is usually not the serving artefact.
:::

:::exam-lens Exam focus
For training, compare time to reach the required quality on a defined dataset. For inference, check how long individual requests wait while the service sustains the expected arrival rate. A larger batch can increase completions per second while delaying the oldest request. When a question sets a percentile limit, use the measured percentile under the stated concurrency. An average from a quiet replica cannot establish compliance at peak load.
:::

### Incident evidence: throughput and response time diverge

A service migration ticket reports 120 requests per second at peak, a 250 millisecond response objective, p95 latency of 210 milliseconds when the training queue is empty, and p95 of 780 milliseconds when a large training job shares the node. GPU utilization remains high in both periods. One explanation is inadequate inference capacity. Another is contention from training. A third is model loading or batching behaviour that changes with traffic. High utilization alone cannot choose among them because it does not identify which process consumes time or whether requests wait for compute, memory, or queue slots.

Correlate request timestamps with queue depth, per replica throughput, model load events, and the training job schedule. Repeat the same serving test on an isolated inference replica while preserving the model, request mix, and measurement window. If isolated p95 returns near the 210 millisecond baseline, shared resource contention is strongly supported. If it remains high, inspect serving batch policy, model conversion, and cold starts. Keep the comparison fair by recording model version, precision, input size, concurrency, and cache state. Average latency can conceal the user visible tail, so retain percentile results and the agreed service threshold.

The operational decision follows the measured constraint. A latency bound endpoint needs reserved serving capacity and enough warm replicas to absorb expected peaks. Training can retain a throughput oriented pool with checkpoint and queue policies. Reusing an accelerator is reasonable only when isolation and measurements show the response objective still holds during realistic training load. Conversion to a serving format can improve efficiency, but it requires an accuracy evaluation against an agreed acceptance set. Do not lower precision solely because utilization is high. A utilization counter describes busy time, while the product requirement concerns timely, correct responses.

:::predict The same model and request mix meet a 250 ms p95 target on an isolated replica, but breach it at 780 ms only while a training job shares the node; request errors stay flat and model load time is unchanged. What should the capacity owner do next?
Separate or reserve inference capacity and repeat the production shaped load test with the training workload present only where isolation is intended. The isolated comparison implicates contention and queueing, so adding model conversion or changing precision is not yet supported by the evidence.
:::

## Summary

- Training compute pattern: Optimise training for throughput and utilisation over time.
- Inference latency pattern: Optimise inference for latency and predictable capacity.
- Memory behaviour: Size training memory for the full training state, not weights alone.
- Precision and model format: Separate the training format from the serving format.
- Availability expectations: Design inference capacity for continuous availability.
