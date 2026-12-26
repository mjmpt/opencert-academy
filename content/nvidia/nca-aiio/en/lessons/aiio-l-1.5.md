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

:::brief Scenario
A consultancy review lists healthcare imaging, retail demand forecasting, factory inspection, and customer support chat as one AI programme with one infrastructure standard. Delivery leads disagree because each workload has different data sensitivity, latency, and accuracy needs. You must produce a use case map that ties each industry example to its data type, serving pattern, and infrastructure risk so procurement stops treating them as identical.
:::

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

:::warning Common pitfalls
- **One standard design for every industry.** Data sensitivity and latency differ enough to change the architecture.
- **Assuming every model needs GPU training.** Small tabular models can train well on general purpose servers.
- **Ignoring labelling cost.** Perception workloads depend on curated, reviewed examples.
- **Placing regulated data by convenience.** Region and tenancy decisions belong at intake.
- **Confusing training and serving locations.** Edge inference with central training is a normal split, not a defect.
:::

:::exam-lens Exam focus
Translate the business requirement into a measurable deadline and a failure mode. If an inspection decision must reach a conveyor controller within 100 ms, count camera capture, preprocessing, inference and the return path. A 40 ms model leaves only 60 ms for everything else. For a disconnected site, ask what continues to work while the WAN is unavailable. Training can still run centrally if the site retains an approved model and can process new frames locally. Include a safe fallback for uncertain results. Measure the full response time again with the WAN disconnected and a production-sized image queued behind another frame.
:::

### Incident evidence: workload labels do not determine placement

A hospital imaging team proposes central training on curated scans and an audited inference service. A factory team needs camera inspection results quickly at a line where connectivity is intermittent. Retail asks for daily demand forecasts from structured transactions, while customer support requests a language assistant with a response time target. A shared proposal puts all four on one central GPU cluster. The competing explanation is that shared operations could lower cost. That may be true for common identity, storage, and monitoring services, but it does not establish that data placement, serving location, or latency design should be identical.

Create a workload record for each case. Capture data type, source, sensitivity, retention, label quality, training cadence, serving location, peak load, and acceptable delay. For medical images, access controls and auditability shape the data pipeline and deployment review. For factory inspection, edge inference can avoid dependence on a remote round trip, while central systems still support model training and fleet updates. Retail forecasts may depend more on feature freshness and scheduled scoring than accelerator count. A support assistant needs request concurrency, token throughput, retrieval dependencies, and response quality evaluation.

Test the assumptions with a representative slice before committing a fleet design. Measure inference at the actual location and network conditions. Record whether the model can operate safely during a link interruption and how updates are staged. For regulated data, obtain the approved region and retention requirements before copying data to a shared environment. For tabular prediction, benchmark the current CPU path before assuming GPU training is beneficial. Shared infrastructure can still supply identity, artifact registry, job scheduling, and observability when boundaries are explicit. The decision is a portfolio of patterns with evidence, not a single “AI server” label applied to unlike operations.

:::predict Factory inspection must return a result within 100 ms, the line loses its WAN link for several minutes each shift, and central training already has a stable weekly pipeline. Where should inference run, and what evidence should validate the choice?
Run inference at the edge and validate end to end latency and continued operation during a controlled link interruption. Keep central training for the weekly pipeline, then verify the staged model update and device health through the managed fleet process.
:::

## Summary

- Perception workloads: Plan ingest, labelling, and audit trails for perception data.
- Prediction on tabular and operational data: Check whether tabular models actually need GPU training.
- Generative and language workloads: Size language serving by request rate and token budget.
- Robotics and edge inference: Separate central training from distributed inference.
- Regulated industries: Let regulation choose tenancy and region early.
