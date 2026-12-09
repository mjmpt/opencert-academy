---
id: aiio-l-1.5
exam: nca-aiio
exam_version: "not stated on the page"
objective_ids: [aiio-1.5]
lang: en
title: "AI use cases and industries"
summary: "Map common AI use cases to industries and to the training, inference, data, and networking patterns each one needs."
origin: ai-draft
sources:
  - url: https://www.nvidia.com/en-us/industries/
    title: "NVIDIA Industries (NVIDIA)"
    checked: 2026-12-09
    expect: ["gpu", "training", "inference", "virtual"]
  - url: https://www.nvidia.com/en-us/ai/
    title: "NVIDIA AI (NVIDIA)"
    checked: 2026-12-09
    expect: ["gpu", "training", "inference", "data"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A consultancy review lists healthcare imaging, retail demand forecasting, factory inspection, and customer support chat as one AI programme with one infrastructure standard. Delivery leads disagree because each workload has different data sensitivity, latency, and accuracy needs. You must produce a use case map that ties each industry example to its data type, serving pattern, and infrastructure risk so procurement stops treating them as identical.

## What you need to know

### Core ideas for this decision


**Perception workloads**: Imaging and audio systems classify, detect, or transcribe signals in healthcare, manufacturing inspection, and media. They are data heavy at ingest, often batch oriented for training, and latency sensitive only at the point of inspection or diagnosis support. Plan ingest, labelling, and audit trails for perception data.

**Prediction on tabular and operational data**: Forecasting and risk scoring in retail, finance, and logistics often use structured records with periodic retraining. These workloads may need modest accelerators or none for training, while freshness and feature pipelines matter more than peak device count. Check whether tabular models actually need GPU training.

**Generative and language workloads**: Chat, summarisation, and content generation serve language models under latency and cost constraints, with token throughput as the measured unit. Capacity is expressed in concurrent requests and tokens per second rather than in training epochs. Size language serving by request rate and token budget.

| Use case | Training pattern | Serving pattern |
|---|---|---|
| Medical imaging | Batch on curated scans | Clinical system with audit |
| Factory inspection | Batch on image sets | Edge or line side inference |
| Demand forecast | Periodic tabular training | Scheduled scoring |
| Support assistant | Fine tuning plus evaluation | Latency bound chat serving |
| Autonomous systems | Large central training | Onboard real time inference |

### How the pieces fit together

**Robotics and edge inference**: Vehicles, robots, and factory cameras infer near the data source because links are slow, costly, or safety critical. Training stays centralised while inference moves to the edge, which splits the infrastructure into two different designs. Separate central training from distributed inference.

**Regulated industries**: Healthcare, finance, and public sector workloads add privacy, retention, and explanation duties that shape where data may train and where models may answer. Compliance design can decide cloud region, logging, and tenancy before any benchmark is run. Let regulation choose tenancy and region early.

Good practice is to treat every change as a small experiment with a rollback thought through in advance. Note the current value before you touch it, prefer a dry run or a validation mode where the tool offers one, and keep a second terminal or session open when the change could affect running jobs. After the change, verify from a fresh shell rather than the shell that made the change, because cached environment, loaded libraries, and already open sessions can hide a mistake. Finish by confirming persistence across the expected restart path for drivers, services, and scheduled jobs.
That discipline also applies to neighbouring systems. A change that looks local on one node can alter shared drivers, fabric settings, or scheduler policy for every job that follows, so the ticket record should name the blast radius before the change is approved. Prefer the narrowest reversible step, keep the previous values in the ticket, and re-run the identical read only check afterwards. When the result disagrees with expectation, the comparison itself becomes the evidence for the next step rather than a fresh guessing round.

### Reading evidence and choosing safely

Document the verification in plain terms that another administrator can audit. State the command, the relevant line of output, and the expected condition. Avoid copying a full screen of output into a ticket when a utilisation field, a counter, or a single log line proves the point. If verification fails, the next step is to narrow the layer again rather than widening the change. Repeated broad changes destroy the evidence you need and are a favourite trap in scenario questions.
Capacity decisions deserve the same treatment. Record the assumption behind every number, such as batch size, precision, device draw, or request rate, so a reviewer can recompute the result when conditions change. Infrastructure that was sized for one model generation is routinely asked to carry the next, and the recorded assumptions are the only honest way to predict the impact. Put the assumption and the measurement source in the ticket together, never the bare conclusion alone.

A useful habit on a production estate is to print the current value before changing it and to keep that output with the ticket. Tools in this lesson are mostly read only while investigating, so a repeated check is cheap insurance. Where a command can modify state, state the target node, pod, device, or queue in full rather than relying on defaults, because schedulers, cron jobs, and rescue sessions often start somewhere unexpected. Prefer explicit names in scripts and job specifications, quote values that may contain spaces, and check the exit code of the previous command before chaining the next one. Those small habits prevent the classic accident where a relative assumption writes the fix to the wrong node or an untested setting reaches a healthy queue.

## How it works in practice

A one page intake record per workload prevents the standardisation error in the ticket. The fields force the author to state data type, training place, serving place, latency, and regulation before hardware is discussed.

```bash
# Use case intake template (fill one row per workload before sizing)
cat <<'EOF'
workload: factory-inspection
industry: manufacturing
data: line-camera-images
training: central-batch-weekly
serving: edge-inference
latency_budget_ms: 100
regulated: false
EOF
```

With those six fields recorded, the four industry examples stop looking identical. Imaging needs governed datasets and audit, forecasting needs fresh features, language serving needs token capacity, and edge inspection needs device management away from the training cluster. Procurement can then buy shared components where they genuinely repeat, such as storage and scheduling, while keeping serving designs separate. The intake record also gives examiners and auditors a trace from business use case to infrastructure choice, which is exactly the mapping the objective tests.

## Common pitfalls

- **One standard design for every industry.** Data sensitivity and latency differ enough to change the architecture.
- **Assuming every model needs GPU training.** Small tabular models can train well on general purpose servers.
- **Ignoring labelling cost.** Perception workloads depend on curated, reviewed examples.
- **Placing regulated data by convenience.** Region and tenancy decisions belong at intake.
- **Confusing training and serving locations.** Edge inference with central training is a normal split, not a defect.

## Exam focus

- For ai use cases and industries, name the layer that owns the decision, such as hardware, driver, fabric, scheduler, or serving runtime, before choosing any tool or purchase.
- Distinguish what each metric proves on its own from the combination that supports the conclusion, and reject options that promote evidence from the wrong layer.
- Choose the mechanism that attacks the named bottleneck, whether that is device memory, fabric bandwidth, queueing, power, or model conversion, rather than the most powerful sounding option.
- State the verification command and the expected field or counter after the change, including the persistence or resubmission step where settings only apply to new work.
- Price decisions per useful outcome, such as per successful job, per served request, or per delivered training step, instead of per device or per port.

## Summary

- Perception workloads: Plan ingest, labelling, and audit trails for perception data.
- Prediction on tabular and operational data: Check whether tabular models actually need GPU training.
- Generative and language workloads: Size language serving by request rate and token budget.
- Robotics and edge inference: Separate central training from distributed inference.
- Regulated industries: Let regulation choose tenancy and region early.
