---
id: aiio-l-2.4
exam: nca-aiio
exam_version: "not stated on the page"
objective_ids: [aiio-2.4]
lang: en
title: "On premises versus cloud AI infrastructure"
summary: "Weigh control, cost, capacity, data gravity, security, and portability for on premises and cloud AI infrastructure."
origin: ai-draft
sources:
  - url: https://www.nvidia.com/en-us/data-center/dgx-cloud/
    title: "NVIDIA DGX Cloud (NVIDIA)"
    checked: 2026-12-09
    expect: ["gpu", "training", "inference", "virtual"]
  - url: https://www.nvidia.com/en-us/data-center/
    title: "NVIDIA Data Center Platform (NVIDIA)"
    checked: 2026-12-09
    expect: ["gpu", "training", "inference", "ethernet"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A finance review demands a single answer on whether the AI estate should sit in the company data center or in cloud capacity. Engineering reports one experiment that was cheaper rented and another that was cheaper owned, and both sides suspect the other of cherry picking. Your comparison must separate steady state training from spiky experiments and from serving, then state the deciding factor for each pattern.

## What you need to know

### Core ideas for this decision


**Control and customisation**: On premises infrastructure gives direct control over hardware pairing, fabric topology, scheduling policy, and maintenance timing. That control suits steady large training estates, at the price of owning procurement, facilities, and lifecycle refresh. Choose owned capacity for steady state control.

**Elastic capacity**: Cloud capacity rents accelerator scale for experiments, peaks, and short programmes without a capital purchase or a facilities project. Elasticity is most valuable when demand is spiky or uncertain, and least valuable for a flat always busy training load. Rent for spikes, own for the steady baseline.

**Unit economics over time**: Owned hardware economics depend on utilisation, lifetime, power, and staff, while cloud economics depend on reservation terms, instance choice, and data egress. Comparing list prices without utilisation produces whichever answer the presenter prefers. Model cost per useful device hour for both.

| Pattern | Often favoured home | Deciding factor |
|---|---|---|
| Steady large training | On premises or reserved cloud | Utilisation and unit cost |
| Spiky experiments | Cloud rental | Elasticity and speed to start |
| Regulated datasets | Constrained region or on premises | Custody and audit duties |
| Global serving | Cloud or edge placement | Latency to users |

### How the pieces fit together

**Data gravity and egress**: Large datasets and checkpoint flows make moving workloads expensive when storage and compute sit apart. Data location can decide placement more strongly than device price, because egress charges and transfer time tax every experiment. Place compute near the data it trains on.

**Security and compliance placement**: Regulated data may require specific regions, tenancy, or on premises custody, and those constraints can remove options before cost is discussed. The placement decision record should state the constraint, not only the price result. Apply compliance constraints before cost models.

Good practice is to treat every change as a small experiment with a rollback thought through in advance. Note the current value before you touch it, prefer a dry run or a validation mode where the tool offers one, and keep a second terminal or session open when the change could affect running jobs. After the change, verify from a fresh shell rather than the shell that made the change, because cached environment, loaded libraries, and already open sessions can hide a mistake. Finish by confirming persistence across the expected restart path for drivers, services, and scheduled jobs.
That discipline also applies to neighbouring systems. A change that looks local on one node can alter shared drivers, fabric settings, or scheduler policy for every job that follows, so the ticket record should name the blast radius before the change is approved. Prefer the narrowest reversible step, keep the previous values in the ticket, and re-run the identical read only check afterwards. When the result disagrees with expectation, the comparison itself becomes the evidence for the next step rather than a fresh guessing round.

### Reading evidence and choosing safely

Document the verification in plain terms that another administrator can audit. State the command, the relevant line of output, and the expected condition. Avoid copying a full screen of output into a ticket when a utilisation field, a counter, or a single log line proves the point. If verification fails, the next step is to narrow the layer again rather than widening the change. Repeated broad changes destroy the evidence you need and are a favourite trap in scenario questions.
Capacity decisions deserve the same treatment. Record the assumption behind every number, such as batch size, precision, device draw, or request rate, so a reviewer can recompute the result when conditions change. Infrastructure that was sized for one model generation is routinely asked to carry the next, and the recorded assumptions are the only honest way to predict the impact. Put the assumption and the measurement source in the ticket together, never the bare conclusion alone.

A useful habit on a production estate is to print the current value before changing it and to keep that output with the ticket. Tools in this lesson are mostly read only while investigating, so a repeated check is cheap insurance. Where a command can modify state, state the target node, pod, device, or queue in full rather than relying on defaults, because schedulers, cron jobs, and rescue sessions often start somewhere unexpected. Prefer explicit names in scripts and job specifications, quote values that may contain spaces, and check the exit code of the previous command before chaining the next one. Those small habits prevent the classic accident where a relative assumption writes the fix to the wrong node or an untested setting reaches a healthy queue.

## How it works in practice

The numbers are illustrative placeholders for vendor quotes and measured utilisation. The structure is the lesson: divide the hourly rate by the useful fraction before comparing homes for a workload.

```bash
python3 - <<'PY'
# Illustrative break even framing: effective cost divides by useful hours
owned_rate=2.0; util_owned=0.75
cloud_rate=3.5; util_cloud=0.95
print('owned effective', round(owned_rate/util_owned,2))
print('cloud effective', round(cloud_rate/util_cloud,2))
PY
```

The two experiments in the ticket stopped being contradictory once utilisation entered the model. The steady job amortised owned hardware across busy hours, while the spiky experiment wasted owned capacity standing idle and won on rental. Data gravity and compliance then bound the choice for each pattern, so one estate wide answer was the wrong deliverable. The recommendation should therefore be a placement policy by workload pattern, with utilisation targets that trigger rebalancing as demand changes.

## Common pitfalls

- **Comparing list prices.** Utilisation decides the effective rate on both sides.
- **Moving compute away from data.** Egress and transfer time tax every run.
- **Renting steady load at spike prices.** Elasticity is wasted on flat demand.
- **Ignoring custody duties.** Regulated placement can remove options before costing.
- **Signing without exit terms.** Format and egress choices shape switching cost later.

## Exam focus

- For on premises versus cloud ai infrastructure, name the layer that owns the decision, such as hardware, driver, fabric, scheduler, or serving runtime, before choosing any tool or purchase.
- Distinguish what each metric proves on its own from the combination that supports the conclusion, and reject options that promote evidence from the wrong layer.
- Choose the mechanism that attacks the named bottleneck, whether that is device memory, fabric bandwidth, queueing, power, or model conversion, rather than the most powerful sounding option.
- State the verification command and the expected field or counter after the change, including the persistence or resubmission step where settings only apply to new work.
- Price decisions per useful outcome, such as per successful job, per served request, or per delivered training step, instead of per device or per port.

## Summary

- Control and customisation: Choose owned capacity for steady state control.
- Elastic capacity: Rent for spikes, own for the steady baseline.
- Unit economics over time: Model cost per useful device hour for both.
- Data gravity and egress: Place compute near the data it trains on.
- Security and compliance placement: Apply compliance constraints before cost models.
