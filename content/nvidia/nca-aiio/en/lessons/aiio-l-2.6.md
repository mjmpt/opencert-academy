---
id: aiio-l-2.6
exam: nca-aiio
exam_version: "not stated on the page"
objective_ids: [aiio-2.6]
lang: en
title: "Facility requirements for AI data centers"
summary: "Cover site selection, structural limits, electrical and cooling plant, fire and water safety, and room operations for AI facilities."
origin: ai-draft
sources:
  - url: https://www.nvidia.com/en-us/data-center/
    title: "NVIDIA Data Center Platform (NVIDIA)"
    checked: 2026-12-09
    expect: ["gpu", "training", "inference", "ethernet"]
  - url: https://www.nvidia.com/en-us/data-center/dgx-systems/
    title: "NVIDIA DGX Systems (NVIDIA)"
    checked: 2026-12-09
    expect: ["gpu", "training", "inference", "power", "cooling"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A leased hall looks ideal on rent per square metre until structural covers limit rack weight, the electrical service cannot grow, and the fire design predates liquid cooled racks. The project team needs a facility requirements list that a landlord engineer can price without discovering fatal gaps after contract signature. Your list must sequence structural, electrical, cooling, and safety checks in dependency order.

## What you need to know

### Core ideas for this decision


**Structural capacity**: Floor loading, ceiling height, and freight access decide whether dense racks and their cable trays can be installed and serviced at all. Weight limits that look generous for office floors can fail immediately under accelerated racks plus cooling plant. Verify floor loading with the heaviest planned row.

**Electrical service and growth**: Utility capacity, switchgear space, and distribution routes must cover day one load plus a credible growth step, with maintenance bypasses that keep critical load alive. A service sized exactly to the first order forces a second construction project for the first expansion. Design electrical headroom with the growth plan.

**Cooling plant and water**: Chillers or dry coolers, pipe routes, and condensate handling must match the chosen air or liquid method and its failure modes. Water near high value electronics demands leak detection and isolation procedures as part of the facility design. Design water paths with leak response included.

| Requirement | Verified by | Late discovery cost |
|---|---|---|
| Floor loading | Structural assessment | Rack refusal |
| Electrical headroom | Service study | Second construction project |
| Cooling capacity | Thermal design | Throttling and trips |
| Fire design | Code review | Approval refusal |
| Access and staging | Layout walkthrough | Unsafe maintenance |

### How the pieces fit together

**Fire and life safety**: Detection, suppression media compatible with the equipment, egress, and local code approvals bound what may be installed in the hall. Suppression choices made for a legacy room can be wrong for liquid cooled rows, so the safety design follows the cooling design. Review fire design after cooling choices.

**Room operations and access**: Loading routes, staging areas, spare parts storage, and separated work zones let maintenance happen without blocking live rows. Facilities that ignore operations space discover the cost during the first emergency repair at midnight. Plan staging and maintenance space explicitly.

Start from the management plane the exam expects you to name correctly. Hardware, firmware, driver, container runtime, orchestrator, and application are related but they are not interchangeable, and each layer fails in its own way. When output disagrees, trust the layer closest to the symptom: check device state for a GPU symptom, check pod state for a scheduling symptom, and check fabric counters for a network symptom. Change one layer at a time, use the native tool for that layer, and avoid editing generated configuration directly when a command is provided to manage it.
A second habit protects the conclusion: separate what the tool measured from what the workload experienced. Device counters, pod states, and switch ports each describe one layer, and the user visible symptom lives at the join between layers. Writing the claim at the correct layer prevents the classic overstatement where a healthy link is reported as a healthy job, or a ready pod is reported as a serving model. Exam scenarios reward that precision because distractors routinely promote evidence from the wrong layer.

### Reading evidence and choosing safely

When you verify, look for three agreements: the submitted configuration says what you intended, the running system reports the same value, and the user visible behaviour matches the ticket. Many AI settings are read once at job start, so a correct file with a stale job looks broken until the job is resubmitted, while a running setting that was never saved looks fixed until the next allocation. Naming which of those three agreements failed tells you whether to edit, resubmit, or restart, instead of repeating the same command and hoping the output changes.
Documentation is part of the fix, not paperwork after it. The next engineer inherits the command, the before and after values, and the layer that moved, which is enough to reproduce the reasoning without repeating the incident. Keep screenshots out of the record when a field or a counter proves the point, and state the expected condition in advance so success is judged against a criterion rather than recognised by vibes after the fact.

A useful habit on a production estate is to print the current value before changing it and to keep that output with the ticket. Tools in this lesson are mostly read only while investigating, so a repeated check is cheap insurance. Where a command can modify state, state the target node, pod, device, or queue in full rather than relying on defaults, because schedulers, cron jobs, and rescue sessions often start somewhere unexpected. Prefer explicit names in scripts and job specifications, quote values that may contain spaces, and check the exit code of the previous command before chaining the next one. Those small habits prevent the classic accident where a relative assumption writes the fix to the wrong node or an untested setting reaches a healthy queue.

## How it works in practice

The arithmetic converts a rack count and a per rack draw into the service size the landlord must confirm. Growth is applied before any contract language about capacity is accepted.

```bash
python3 - <<'PY'
# Facility intake arithmetic, illustrative constants only
racks=20; kw_per_rack=35; growth=0.25
load_kw=racks*kw_per_rack
print('day-one MW:', load_kw/1000)
print('with growth MW:', round(load_kw*(1+growth)/1000,2))
PY
```

The hall failed on sequencing rather than on any single number. Structural limits, electrical headroom, cooling plant, and fire approval each depend on decisions made in the others, so a rent based shortlist missed the fatal constraints. Pricing the facility from the heaviest row and the growth case exposes those constraints while negotiation is still possible. The same sequence protects the build schedule, because electrical and cooling construction lead times dominate the programme once equipment is ordered.

## Common pitfalls

- **Selecting by rent alone.** Structural and service limits can veto a cheap hall.
- **Sizing to day one only.** Growth construction beside live racks is slow and risky.
- **Treating water as plumbing only.** Leak detection belongs in the safety design.
- **Copying a legacy fire design.** Liquid cooled rows change the risk assessment.
- **Ignoring staging space.** Emergency work needs room to happen safely.

## Exam focus

- For facility requirements for ai data centers, name the layer that owns the decision, such as hardware, driver, fabric, scheduler, or serving runtime, before choosing any tool or purchase.
- Distinguish what each metric proves on its own from the combination that supports the conclusion, and reject options that promote evidence from the wrong layer.
- Choose the mechanism that attacks the named bottleneck, whether that is device memory, fabric bandwidth, queueing, power, or model conversion, rather than the most powerful sounding option.
- State the verification command and the expected field or counter after the change, including the persistence or resubmission step where settings only apply to new work.
- Price decisions per useful outcome, such as per successful job, per served request, or per delivered training step, instead of per device or per port.

## Summary

- Structural capacity: Verify floor loading with the heaviest planned row.
- Electrical service and growth: Design electrical headroom with the growth plan.
- Cooling plant and water: Design water paths with leak response included.
- Fire and life safety: Review fire design after cooling choices.
- Room operations and access: Plan staging and maintenance space explicitly.
