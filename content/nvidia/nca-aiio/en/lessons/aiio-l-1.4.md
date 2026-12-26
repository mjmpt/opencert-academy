---
id: aiio-l-1.4
exam: nca-aiio
exam_version: "not stated on the page"
objective_ids: [aiio-1.4]
lang: en
title: "What drove recent AI improvement and adoption"
summary: "Explain the data, compute, algorithm, and cost drivers behind recent AI capability gains and wider adoption."
origin: ai-draft
sources:
  - url: https://www.nvidia.com/en-us/ai/
    title: "NVIDIA AI (NVIDIA)"
    checked: 2026-12-09
    expect: ["gpu", "training", "inference", "data"]
  - url: https://www.nvidia.com/en-us/learn/certification/ai-infrastructure-operations-associate/
    title: "NVIDIA AI Infrastructure and Operations Associate certification (NVIDIA)"
    checked: 2026-12-09
    expect: ["gpu", "training", "inference", "data center"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
Finance asks why AI infrastructure spending jumped in two years while the maths behind neural networks is decades old. The board pack needs a driver based explanation that separates model ideas from the data volume, accelerator supply, software maturity, and cloud delivery that made large training practical. Your answer must avoid hype language and tie each driver to an infrastructure purchasing consequence.
:::

## What you need to know

### Core ideas for this decision

**Data availability**: Large labelled and unlabelled datasets, plus sensing and logging that capture behaviour at scale, gave modern methods far more examples to learn from. Infrastructure had to grow storage, ingest pipelines, and dataset versioning so training data could be reproduced rather than treated as a one off folder. Fund data pipelines alongside accelerators.

**Accelerator compute**: GPUs and specialised systems made the repeated matrix operations of large models practical at a cost and speed general purpose processors could not match. The binding constraint shifted toward memory bandwidth, interconnect, and power rather than raw operation counts alone. Plan power and fabric with the accelerators.

**Algorithm and software maturity**: Better architectures, optimisers, libraries, and frameworks reduced the expertise needed to train large models and reuse pretrained components. Mature tooling moved the bottleneck from writing kernels to operating clusters reliably. Invest in platform tooling, not only hardware.

| Driver | Infrastructure consequence |
|---|---|
| More data | Storage, ingest, dataset governance |
| Faster accelerators | Power, cooling, fabric upgrades |
| Mature software | Platform engineering and support |
| Cloud delivery | Unit cost and egress controls |
| Pretrained models | Fine tuning and serving capacity |

### How the pieces fit together

**Cloud and managed delivery**: Cloud capacity removed the need to buy every accelerator before the first experiment, so adoption widened through rented capacity and managed services. The trade off moved to unit cost, data egress, and capacity reservation rather than capital purchase alone. Compare rented and owned capacity on unit economics.

**Cost per useful result**: Adoption followed falling cost for a given model quality, driven by all the factors above together. Procurement that tracks only device price misses utilisation, failure waste, and staffing cost, which dominate the real cost per trained model. Measure cost per successful job, not device price.

## How it works in practice

The figures are illustrative. The point is the denominator: wasted and idle accelerator hours raise the real cost per successful result even when the device price is fixed.

```bash
# Cost per successful training run: a driver based accounting view
python3 - <<'PY'
hours=500; rate=3.20; util=0.62; waste=0.08
gross=hours*rate
per_success=gross/((1-waste)*util)
print('gross', gross, 'effective per useful unit', round(per_success,2))
PY
```

A driver based answer to finance should show which lever each purchase moves. Extra accelerators raise peak capacity but do not fix low utilisation, repeated failed jobs, or missing dataset pipelines. Software and scheduling improvements raise the useful fraction of the same hardware, which is often the cheapest capacity available. Cloud rental changes the question from purchase timing to reservation and egress management. Recording those drivers in the business case prevents the next cycle from repeating a hardware only explanation when the bottleneck has moved.

### Read a funding comparison

Suppose a team completed 40 comparable training runs last month for $8,000 and 48 this month for $12,000. Throughput rose by 20 percent, but the cost per completed run rose from $200 to $250. Ask whether the new models met a stricter quality target before treating the extra spend as waste. If the acceptance criteria stayed fixed, separate compute spent on failed runs from time reserved without work. Those losses call for different changes.

:::warning Common pitfalls
- **Crediting algorithms alone.** Data, compute, and tooling had to arrive together before large models became routine.
- **Tracking device price only.** Idle and wasted accelerator time dominate unit economics.
- **Buying accelerators without power headroom.** Facility limits can strand purchased capacity.
- **Ignoring dataset operations.** Training quality and reproducibility depend on governed data pipelines.
- **Treating cloud rental as free of lock in.** Egress and format choices shape the real switching cost.
:::

:::exam-lens Exam focus
Separate the ingredients of model improvement from the conditions for adoption. More compute can shorten an experiment if the data is usable and the training code can keep the devices busy. A deployment also needs an accepted quality measure, affordable operation and a team that can maintain it. If a question supplies only procurement totals, look for evidence of the missing stages. Count completed experiments that meet the quality bar and check how many reach the intended users. For a pilot, compare those releases with the previous workflow over the same period and count reversions separately.
:::

### Incident evidence: explain adoption without a single cause

A finance review sees accelerator spending rise while the core mathematics of neural networks predates the current purchasing cycle. The first proposed explanation credits new algorithms alone. A second points to larger datasets and more available compute. A third argues cloud access and mature software lowered the entry cost for teams that could not operate a large cluster. The financial record includes increased storage and power bills, shorter experiment cycles, and more teams using managed capacity. Together these observations argue for interacting drivers rather than one breakthrough.

Separate capability from adoption. Data availability supplies examples and requires ingest, storage, governance, and reproducibility. Accelerators increase feasible compute but also require power, cooling, fabric, and operations staff. Algorithmic and software improvements can use that compute more effectively and make pretrained components easier to adapt. Cloud delivery changes the timing of access and shifts some capital cost into usage, reservation, and data movement charges. Each driver has a distinct evidence trail in the budget and platform telemetry.

To resolve the purchase question, compare cost per useful result across representative workloads. Include failed runs, idle time, utilization, storage, egress, and staffing assumptions. If accelerators increased but completed useful jobs did not, the evidence points toward utilization or pipeline constraints. If useful throughput rose while per-job cost remained acceptable, capacity may be justified. A short pilot with recorded workload and cost assumptions is stronger than extrapolating from a peak benchmark. Keep data pipeline and software investment visible beside hardware. This lets the next review determine whether adoption widened because hardware became faster, access became easier, or the whole operating system became more productive.

```oca-lab
{
  "id": "aiio-l-1.4-branch-ops",
  "type": "branch",
  "title": "Assess a request for more accelerators",
  "prompt": "Test the funding proposal against useful work completed.",
  "start": "inspect",
  "nodes": {
    "inspect": {
      "prompt": "A team doubled its accelerator inventory. Completed runs stayed flat. Queue logs show hours of unused reservations even for jobs with verified datasets. What should finance request for this cohort?",
      "choices": [
        {
          "label": "Pilot a shorter reservation window while keeping capacity and dataset versions fixed.",
          "verdict": "best",
          "outcome": "Finance can isolate how reservation policy affects usable capacity.",
          "explain": "The finance review can compare idle reservations and completed jobs after one utilization change without obscuring the cause.",
          "next": "verify"
        },
        {
          "label": "Buy more devices immediately and count the new inventory as a productivity gain.",
          "verdict": "avoid",
          "outcome": "The proposal increases spending without explaining the unused hours.",
          "explain": "Buying hardware while leaving dataset failures and idle reservations unresolved does not test the stated adoption constraint."
        }
      ]
    },
    "verify": {
      "prompt": "The pilot releases idle reservations earlier. What result would support applying the policy more widely?",
      "choices": [
        {
          "label": "Use the successful policy update as the sole acceptance criterion.",
          "verdict": "avoid",
          "outcome": "The policy is active but its economic impact remains unknown.",
          "explain": "A completed command does not show that useful model work increased or unit cost improved."
        },
        {
          "label": "Compare successful runs, idle hours and cost per completed run for equivalent workloads.",
          "verdict": "best",
          "outcome": "The review measures useful output against actual spending.",
          "explain": "Successful jobs and cost per useful result verify whether the funding change addressed the recorded constraint."
        }
      ]
    }
  }
}
```

:::predict Accelerator purchases doubled, but completed training jobs stayed flat; scheduler records show long idle reservations and repeated failures caused by unavailable versioned datasets. What should the next funding review prioritize?
Prioritize dataset pipeline reliability and reservation utilization, then measure successful job throughput and cost again. The evidence shows idle and failed capacity, so another hardware purchase is not yet supported.
:::

## Summary

- Data availability: Fund data pipelines alongside accelerators.
- Accelerator compute: Plan power and fabric with the accelerators.
- Algorithm and software maturity: Invest in platform tooling, not only hardware.
- Cloud and managed delivery: Compare rented and owned capacity on unit economics.
- Cost per useful result: Measure cost per successful job, not device price.
