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

## Scenario

A dashboard shows GPU utilisation at 98 percent while training throughput falls, and the team debates replacing devices based on one crowded graph. Memory pressure, thermal throttling, and a neighbouring process are all visible in other views nobody opened. Your monitoring criteria must define each measure, pair it with its companions, and state the decision each combination supports.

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

Good practice is to treat every change as a small experiment with a rollback thought through in advance. Note the current value before you touch it, prefer a dry run or a validation mode where the tool offers one, and keep a second terminal or session open when the change could affect running jobs. After the change, verify from a fresh shell rather than the shell that made the change, because cached environment, loaded libraries, and already open sessions can hide a mistake. Finish by confirming persistence across the expected restart path for drivers, services, and scheduled jobs.
That discipline also applies to neighbouring systems. A change that looks local on one node can alter shared drivers, fabric settings, or scheduler policy for every job that follows, so the ticket record should name the blast radius before the change is approved. Prefer the narrowest reversible step, keep the previous values in the ticket, and re-run the identical read only check afterwards. When the result disagrees with expectation, the comparison itself becomes the evidence for the next step rather than a fresh guessing round.

### Reading evidence and choosing safely

Document the verification in plain terms that another administrator can audit. State the command, the relevant line of output, and the expected condition. Avoid copying a full screen of output into a ticket when a utilisation field, a counter, or a single log line proves the point. If verification fails, the next step is to narrow the layer again rather than widening the change. Repeated broad changes destroy the evidence you need and are a favourite trap in scenario questions.
Capacity decisions deserve the same treatment. Record the assumption behind every number, such as batch size, precision, device draw, or request rate, so a reviewer can recompute the result when conditions change. Infrastructure that was sized for one model generation is routinely asked to carry the next, and the recorded assumptions are the only honest way to predict the impact. Put the assumption and the measurement source in the ticket together, never the bare conclusion alone.

A useful habit on a production estate is to print the current value before changing it and to keep that output with the ticket. Tools in this lesson are mostly read only while investigating, so a repeated check is cheap insurance. Where a command can modify state, state the target node, pod, device, or queue in full rather than relying on defaults, because schedulers, cron jobs, and rescue sessions often start somewhere unexpected. Prefer explicit names in scripts and job specifications, quote values that may contain spaces, and check the exit code of the previous command before chaining the next one. Those small habits prevent the classic accident where a relative assumption writes the fix to the wrong node or an untested setting reaches a healthy queue.

## How it works in practice

The three queries sample performance, ownership, and error state in one pass. Record them together during a slow run so combinations, not single fields, drive the decision.

```bash
nvidia-smi --query-gpu=utilization.gpu,memory.used,memory.total,temperature.gpu,power.draw,clocks.sm --format=csv
nvidia-smi --query-compute-apps=pid,process_name,used_memory --format=csv
nvidia-smi -q -d ECC 2>/dev/null | head -n 30
```

The falling throughput at high utilisation stops being mysterious once clocks and process ownership join the picture. Thermal limits lower the clock while kernels stay busy, memory pressure stalls steps between kernels, and a neighbouring process can own the memory that the dashboard attributed to the job. Each combination points to a different owner: facilities for heat, job sizing for memory, scheduling for contention, and hardware for rising errors. Monitoring criteria should therefore be written as combinations with decisions attached, which is exactly what an exam scenario tests.

## Common pitfalls

- **Reading utilisation alone.** Busy kernels at low clocks still deliver little.
- **Ignoring clock speed.** Throttling hides behind steady utilisation.
- **Missing process ownership.** Neighbour work explains many device mysteries.
- **Watching averages only.** Error counters and tails carry the health story.
- **Replacing hardware from one graph.** Combinations decide drains and replacements.

## Exam focus

- For key measures and criteria for monitoring gpus, name the layer that owns the decision, such as hardware, driver, fabric, scheduler, or serving runtime, before choosing any tool or purchase.
- Distinguish what each metric proves on its own from the combination that supports the conclusion, and reject options that promote evidence from the wrong layer.
- Choose the mechanism that attacks the named bottleneck, whether that is device memory, fabric bandwidth, queueing, power, or model conversion, rather than the most powerful sounding option.
- State the verification command and the expected field or counter after the change, including the persistence or resubmission step where settings only apply to new work.
- Price decisions per useful outcome, such as per successful job, per served request, or per delivered training step, instead of per device or per port.

## Summary

- Utilisation and its limits: Pair utilisation with throughput and clocks.
- Memory capacity and pressure: Trend memory against batch and model changes.
- Temperature, power, and clocks: Read temperature, power, and clocks as one signal.
- Error and ECC counters: Trend error counters as device health evidence.
- Process and tenant state: Attribute memory and faults to processes.
