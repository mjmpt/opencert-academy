---
id: aiio-l-2.3
exam: nca-aiio
exam_version: "not stated on the page"
objective_ids: [aiio-2.3]
lang: en
title: "Power and cooling in the AI data center"
summary: "Explain rack power density, UPS and distribution, air and liquid cooling, thermal monitoring, and failure consequences for AI halls."
origin: ai-draft
sources:
  - url: https://www.nvidia.com/en-us/data-center/dgx-systems/
    title: "NVIDIA DGX Systems (NVIDIA)"
    checked: 2026-12-09
    expect: ["gpu", "training", "inference", "power", "cooling"]
  - url: https://www.nvidia.com/en-us/data-center/gb200-nvl72/
    title: "NVIDIA GB200 NVL72 (NVIDIA)"
    checked: 2026-12-09
    expect: ["gpu", "training", "inference", "cooling", "power"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A hall designed for general server racks refuses a new training row because the power strips and cooling capacity were sized for a different era. The facilities team must translate accelerator draw into rack density, cooling method, and monitoring points before the hardware order is placed. Your note must show the arithmetic and the failure mode each control protects against.

## What you need to know

### Core ideas for this decision


**Rack power density**: AI racks draw far more power per rack than general purpose rows because accelerators concentrate compute in a small volume. Planning in average building load hides the local limit that actually trips first, so density per rack and per row is the planning unit. Plan power per rack and per row, not per building.

**Power distribution and protection**: Utility feed, UPS, switchgear, and rack PDUs must carry the accelerated load with headroom for peaks and for the loss of one feed. Training jobs that vanish mid run on a power event lose hours of work, so distribution design is job protection as well as safety. Design feeds for peaks and for single feed loss.

**Air cooling limits**: Forced air cooling suits moderate densities where airflow volume and aisle containment can carry the heat away. Beyond those densities the required air volume becomes impractical and hot spots form even when average temperatures look acceptable. Match the cooling method to rack density.

| Density band | Typical method | Watch point |
|---|---|---|
| Moderate racks | Contained air cooling | Hot spots at row ends |
| High racks | On demand air plus monitoring | Air volume limits |
| Very high racks | Direct liquid cooling | Leak detection and coolant care |

### How the pieces fit together

**Liquid cooling**: Direct liquid cooling routes coolant to cold plates on hot components and removes heat with far less air movement, enabling the densest racks. It adds manifolds, leak detection, and coolant maintenance to facilities work, so the method choice is an operations commitment. Treat liquid cooling as an operating system, not an accessory.

**Thermal monitoring and throttling**: Sensors track inlet, device, and coolant temperatures, and devices reduce clocks when limits approach, protecting hardware at the cost of throughput. A workload that slows without errors often needs a thermal explanation checked before software theories. Read temperature and clocks together under load.

Start from the management plane the exam expects you to name correctly. Hardware, firmware, driver, container runtime, orchestrator, and application are related but they are not interchangeable, and each layer fails in its own way. When output disagrees, trust the layer closest to the symptom: check device state for a GPU symptom, check pod state for a scheduling symptom, and check fabric counters for a network symptom. Change one layer at a time, use the native tool for that layer, and avoid editing generated configuration directly when a command is provided to manage it.
A second habit protects the conclusion: separate what the tool measured from what the workload experienced. Device counters, pod states, and switch ports each describe one layer, and the user visible symptom lives at the join between layers. Writing the claim at the correct layer prevents the classic overstatement where a healthy link is reported as a healthy job, or a ready pod is reported as a serving model. Exam scenarios reward that precision because distractors routinely promote evidence from the wrong layer.

### Reading evidence and choosing safely

When you verify, look for three agreements: the submitted configuration says what you intended, the running system reports the same value, and the user visible behaviour matches the ticket. Many AI settings are read once at job start, so a correct file with a stale job looks broken until the job is resubmitted, while a running setting that was never saved looks fixed until the next allocation. Naming which of those three agreements failed tells you whether to edit, resubmit, or restart, instead of repeating the same command and hoping the output changes.
Documentation is part of the fix, not paperwork after it. The next engineer inherits the command, the before and after values, and the layer that moved, which is enough to reproduce the reasoning without repeating the incident. Keep screenshots out of the record when a field or a counter proves the point, and state the expected condition in advance so success is judged against a criterion rather than recognised by vibes after the fact.

A useful habit on a production estate is to print the current value before changing it and to keep that output with the ticket. Tools in this lesson are mostly read only while investigating, so a repeated check is cheap insurance. Where a command can modify state, state the target node, pod, device, or queue in full rather than relying on defaults, because schedulers, cron jobs, and rescue sessions often start somewhere unexpected. Prefer explicit names in scripts and job specifications, quote values that may contain spaces, and check the exit code of the previous command before chaining the next one. Those small habits prevent the classic accident where a relative assumption writes the fix to the wrong node or an untested setting reaches a healthy queue.

## How it works in practice

The arithmetic is deliberately transparent: eight devices at an illustrative draw plus host and overhead gives the rack figure, and the row budget then yields a rack count. Replace the constants with vendor figures for the actual hardware during design.

```bash
python3 - <<'PY'
devices=8; watts_per_device=700; host_watts=800; other_watts=400
rack_watts=devices*watts_per_device+host_watts+other_watts
print('illustrative rack draw watts:', rack_watts)
print('racks on 100 kW row budget:', 100000//rack_watts)
PY
nvidia-smi --query-gpu=temperature.gpu,power.draw,clocks.sm --format=csv
```

The facilities error in the ticket was planning from building averages while the binding constraint sat at rack and row level. The calculation forces the conversation into kilowatts per rack, where cooling method and distribution choices become unavoidable. The device query adds the operational half: temperature, power draw, and clocks together show whether the installed system is protecting itself by slowing down. Procurement should therefore freeze the power and cooling design before the hardware arrival date, because retrofitting a hall around delivered racks is the expensive path.

## Common pitfalls

- **Planning from building averages.** Rack and row density trip before totals do.
- **Sizing for idle draw.** Peaks under training load decide feed and cooling capacity.
- **Ignoring throttling signals.** Slow clocks with high temperature point at cooling, not code.
- **Adding liquid cooling without operations.** Coolant care and leak response become permanent duties.
- **Forgetting single feed loss.** Distribution must survive the failure it is meant to absorb.

## Exam focus

- For power and cooling in the ai data center, name the layer that owns the decision, such as hardware, driver, fabric, scheduler, or serving runtime, before choosing any tool or purchase.
- Distinguish what each metric proves on its own from the combination that supports the conclusion, and reject options that promote evidence from the wrong layer.
- Choose the mechanism that attacks the named bottleneck, whether that is device memory, fabric bandwidth, queueing, power, or model conversion, rather than the most powerful sounding option.
- State the verification command and the expected field or counter after the change, including the persistence or resubmission step where settings only apply to new work.
- Price decisions per useful outcome, such as per successful job, per served request, or per delivered training step, instead of per device or per port.

## Summary

- Rack power density: Plan power per rack and per row, not per building.
- Power distribution and protection: Design feeds for peaks and for single feed loss.
- Air cooling limits: Match the cooling method to rack density.
- Liquid cooling: Treat liquid cooling as an operating system, not an accessory.
- Thermal monitoring and throttling: Read temperature and clocks together under load.
