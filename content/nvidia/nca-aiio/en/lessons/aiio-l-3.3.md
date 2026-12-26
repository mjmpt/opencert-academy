---
id: aiio-l-3.3
exam: nca-aiio
exam_version: "not stated on the page"
objective_ids: [aiio-3.3]
lang: en
title: "Key measures and criteria for monitoring GPUs"
summary: "Use utilisation, memory, temperature, power, clocks, ECC and error counters, and process state to judge GPU health and efficiency."
origin: ai-draft
sources:
  - url: https://www.nvidia.com/en-us/learn/certification/ai-infrastructure-operations-associate/
    title: "NVIDIA AI Infrastructure and Operations Associate certification (NVIDIA)"
    checked: 2026-12-09
    expect: ["gpu", "training", "inference", "data center"]
  - url: https://docs.nvidia.com/dgx/
    title: "NVIDIA DGX Documentation (NVIDIA Docs)"
    checked: 2026-12-09
    expect: ["gpu", "training", "data center", "power"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A dashboard shows GPU utilisation at 98 percent while training throughput falls, and the team debates replacing devices based on one crowded graph. Memory pressure, thermal throttling, and a neighbouring process are all visible in other views nobody opened. Your monitoring criteria must define each measure, pair it with its companions, and state the decision each combination supports.
:::

## What you need to know

### Core ideas for this decision

**Utilisation and its limits**: GPU utilisation reports the fraction of sampled time that kernels were active, not how much useful math completed. High utilisation with falling throughput points toward memory stalls, thermal clocks, or contention rather than toward healthy saturation. Pair utilisation with throughput and clocks.

**Memory capacity and pressure**: Used and total device memory show fit for the current workload, while repeated allocation failures at growth points reveal sizing limits. Pressure that grows across steps can indicate leaks or batch growth that capacity planning must catch early. Trend memory against batch and model changes.

**Temperature, power, and clocks**: Temperature, power draw, and SM clock together reveal thermal or power throttling, where clocks fall to protect the device. A utilisation graph without clocks hides the slowdown mechanism entirely. Read temperature, power, and clocks as one signal.

| Measure | Healthy reading requires | Decision it supports |
|---|---|---|
| Utilisation | Throughput and clocks | Saturated or stalled |
| Memory used | Batch and model context | Fit or pressure |
| Temperature and clocks | Power draw together | Throttling or normal |
| Error counters | Trend over time | Drain and replace |
| Process usage | Tenant schedule | Contention or owner fault |

### How the pieces fit together

**Error and ECC counters**: Error correcting code counters, XID fault logs, and retired page information report hardware distress that utilisation never shows. Rising error rates change the decision from tuning to draining and replacing the device. Trend error counters as device health evidence.

**Process and tenant state**: Per process memory and compute accounting shows which workload owns device pressure on shared nodes. Without process attribution, one tenant fault is routinely misread as a device fault. Attribute memory and faults to processes.

## How it works in practice

The three queries sample performance, ownership, and error state in one pass. Record them together during a slow run so combinations, not single fields, drive the decision.

```bash
nvidia-smi --query-gpu=utilization.gpu,memory.used,memory.total,temperature.gpu,power.draw,clocks.sm --format=csv
nvidia-smi --query-compute-apps=pid,process_name,used_memory --format=csv
nvidia-smi -q -d ECC 2>/dev/null | head -n 30
```

The falling throughput at high utilisation stops being mysterious once clocks and process ownership join the picture. Thermal limits lower the clock while kernels stay busy, memory pressure stalls steps between kernels, and a neighbouring process can own the memory that the dashboard attributed to the job. Each combination points to a different owner: facilities for heat, job sizing for memory, scheduling for contention, and hardware for rising errors. Monitoring criteria should therefore be written as combinations with decisions attached, which is exactly what an exam scenario tests.

### Worked metric review: make the slowdown decision from aligned samples

Use this synthetic five minute sample from one training device: GPU utilisation stays between 96 and 99 percent, throughput falls from 42 to 31 training steps per minute, SM clock samples decline during the same interval, temperature approaches the device's recorded thermal limit, memory use remains stable at 68 percent of total, and the process query shows only the expected training process. No single field is a complete diagnosis. Together, the falling throughput, lower clocks, high temperature, stable memory, and absence of another process support a thermal investigation ahead of a memory sizing change or tenant contention claim.

The operator should capture each metric over the same time window. A utilization sample from the current minute cannot be compared safely with a temperature average from an hour earlier. Record device identity, job ID, node, timestamp, and the measurement interval with the CSV output. Compare the affected device with another device running the same job only when the workloads and collection periods are comparable. If the peer's clocks and throughput remain stable at lower temperature, that contrast strengthens the thermal hypothesis, but it does not identify a cooling fault by itself. Facilities and platform owners should review their respective signals.

A different pattern leads elsewhere. Suppose memory used grows after each batch increase and allocation failures occur at the same steps, while temperature and clocks remain stable. That evidence supports reviewing model and batch sizing. The appropriate next decision is to inspect the workload's allocation pattern and capacity requirement, not to drain hardware solely because the GPU is busy. If a second process appears in the process query and the device memory total rises at the same time, attribute the pressure before changing the first job. Process names and memory values connect device-level symptoms to a tenant owner.

Hardware error evidence needs its own trend. A single counter snapshot is less useful than repeated samples tied to one device and a defined period. If ECC or XID evidence rises on one GPU while peer devices remain stable, follow the site's device health procedure and assess whether that device should be drained. Normal average utilization does not negate an error trend. Conversely, a high utilization number without an error trend is not proof of hardware failure.

The operational note should state the symptom, paired signals, conclusion strength, and next verification. For the sample above, say that thermal throttling is the leading explanation because the clock decline and near-limit temperature coincide with the throughput drop, while memory and process evidence do not currently support the competing hypotheses. Then state what facilities and platform will check and when samples will be compared again. This wording preserves uncertainty and assigns the next action without converting correlation into certainty.

:::predict Evidence: GPU utilisation remains near 98 percent, training throughput falls, SM clocks drop, temperature is near the device recorded thermal limit, and no second compute process is present. What does the combined evidence support?
It supports investigating thermal throttling as the leading cause of the throughput decline. Capture temperature, power, clocks, and throughput over the same interval and route the thermal finding through the facility and platform runbooks; utilisation alone would not establish healthy performance.
:::

```oca-lab
{
  "id": "nca-aiio-3.3-gpu-health",
  "type": "branch",
  "start": "slowdown",
  "nodes": {
    "slowdown": {
      "prompt": "Utilisation is high, throughput is down, SM clocks have fallen, temperature is near the recorded thermal limit, and no other compute process is present. Which evidence-based lead should be investigated?",
      "choices": [
        {
          "label": "Thermal throttling, using time-aligned temperature, power, clocks, and throughput",
          "next": "errors",
          "outcome": "The review tests the mechanism that matches the observed clock drop and thermal reading.",
          "verdict": "best",
          "explain": "High utilisation does not prove useful throughput. Falling clocks with near-limit temperature support a thermal investigation."
        },
        {
          "label": "A second tenant's memory contention",
          "outcome": "The proposed cause conflicts with the process evidence collected for this interval.",
          "verdict": "avoid",
          "explain": "No second compute process is present, and the evidence points to clocks and temperature."
        }
      ]
    },
    "errors": {
      "prompt": "ECC and XID counters rise across repeated samples on one device, while neighbouring devices remain stable. What is the appropriate next operational decision?",
      "choices": [
        {
          "label": "Follow the device health procedure to assess draining and replacement",
          "outcome": "The device is evaluated using its persistent error trend and the approved health process.",
          "verdict": "best",
          "explain": "Repeated hardware error evidence supports a health escalation, not a conclusion based on utilisation."
        },
        {
          "label": "Ignore the counters because average GPU utilisation is normal",
          "outcome": "A persistent health signal remains unaddressed.",
          "verdict": "avoid",
          "explain": "Utilisation does not invalidate ECC or XID evidence."
        }
      ]
    }
  },
  "title": "Diagnose a training throughput drop"
}
```

:::warning Common pitfalls
- **Reading utilisation alone.** Busy kernels at low clocks still deliver little.
- **Ignoring clock speed.** Throttling hides behind steady utilisation.
- **Missing process ownership.** Neighbour work explains many device mysteries.
- **Watching averages only.** Error counters and tails carry the health story.
- **Replacing hardware from one graph.** Combinations decide drains and replacements.
:::

:::exam-lens Exam focus
High utilization describes activity during the sample. It cannot tell you how many examples the GPU processed. Compare the workload rate with clock frequency, temperature, power and the recorded reason for any limit. A hot device doing less work per second can still appear continuously busy.
:::

## Summary

- Utilisation and its limits: Pair utilisation with throughput and clocks.
- Memory capacity and pressure: Trend memory against batch and model changes.
- Temperature, power, and clocks: Read temperature, power, and clocks as one signal.
- Error and ECC counters: Trend error counters as device health evidence.
- Process and tenant state: Attribute memory and faults to processes.
