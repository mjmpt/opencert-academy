---
id: aiio-l-2.7b
exam: nca-aiio
exam_version: "not stated on the page"
objective_ids: [aiio-2.7]
lang: en
title: "AI networking in practice: adapters, switches, and cabling"
summary: "Choose adapters, switches, cables, and configuration consistency for AI fabrics and validate links before production jobs."
origin: ai-draft
sources:
  - url: https://www.nvidia.com/en-us/networking/
    title: "NVIDIA Networking (NVIDIA)"
    checked: 2026-12-09
    expect: ["gpu", "infiniband", "ethernet", "data center"]
  - url: https://www.nvidia.com/en-us/networking/products/infiniband/
    title: "NVIDIA InfiniBand Networking (NVIDIA)"
    checked: 2026-12-09
    expect: ["gpu", "training", "infiniband", "ethernet"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A new fabric link flaps under load, jobs fail intermittently at a scale that single node tests never reached, and three teams each blame a different layer. Physical inspection finds marginal cabling, mixed firmware, and mismatched adapter settings across nodes. Your remediation plan must sequence physical checks, configuration consistency, and load validation so the fabric is proven rather than presumed healthy.

## What you need to know

### Core ideas for this decision


**Adapter and switch pairing**: Network adapters in hosts and switching in the fabric must agree on speed, features, and firmware behaviour for the AI traffic profile. A nominally compatible pairing can still underperform when feature settings diverge between nodes. Record speed and feature settings per host.

**Cabling and physical layer**: Fibre type, cable length, connector cleanliness, and bend handling decide error rates that appear only under sustained load. Intermittent scale failures often trace to the physical layer that benchmarks with short bursts never exercised. Inspect and test the physical layer under load.

**Configuration consistency**: Queue, loss, and routing settings must match across every participating node and switch, because one divergent host can degrade a collective for all participants. Drift audits belong in change control for fabric gear. Audit fabric settings as one system.

| Check | Order | Evidence |
|---|---|---|
| Physical layer | First | Error counters under load |
| Pairing and firmware | Second | Setting inventory per host |
| Consistency audit | Third | Diff against golden settings |
| Load validation | Last | Collective test with counters |

### How the pieces fit together

**Load validation**: Acceptance should run representative collective traffic and error counters over time, not a single link up check. Flapping under load is evidence about the whole physical and configuration chain, and it must be reproduced before parts are swapped. Validate with representative traffic and counters.

**Change control for fabric**: Firmware and setting changes on fabric components affect every running and queued job, so they belong in maintenance windows with rollback captured. Ad hoc tuning on one node is a common cause of cluster wide mystery slowdowns. Window fabric changes like power changes.

Exam questions on this topic reward sequencing. First identify what is actually visible, then choose the tool that owns that layer, then state the verification step. Distractors usually swap those steps: they reinstall a driver to fix a scheduling quota, restart a pod to fix a power cap, or check a single node to prove fabric health. If you can name the owner of each layer and the command that reads it, the correct option is usually the one that keeps those layers separate.
A second habit protects the conclusion: separate what the tool measured from what the workload experienced. Device counters, pod states, and switch ports each describe one layer, and the user visible symptom lives at the join between layers. Writing the claim at the correct layer prevents the classic overstatement where a healthy link is reported as a healthy job, or a ready pod is reported as a serving model. Exam scenarios reward that precision because distractors routinely promote evidence from the wrong layer.

### Reading evidence and choosing safely

Read output literally. Fields such as utilisation, memory used, temperature, power draw, and fault codes each answer a narrow question, and none of them answers the others. A healthy utilisation value can hide a memory shortage, a running pod can still return application errors, and a link up state proves only that one port negotiated. Match each field to the claim you are making in the ticket, and you will avoid overstating what a single command proved.
Documentation is part of the fix, not paperwork after it. The next engineer inherits the command, the before and after values, and the layer that moved, which is enough to reproduce the reasoning without repeating the incident. Keep screenshots out of the record when a field or a counter proves the point, and state the expected condition in advance so success is judged against a criterion rather than recognised by vibes after the fact.

A useful habit on a production estate is to print the current value before changing it and to keep that output with the ticket. Tools in this lesson are mostly read only while investigating, so a repeated check is cheap insurance. Where a command can modify state, state the target node, pod, device, or queue in full rather than relying on defaults, because schedulers, cron jobs, and rescue sessions often start somewhere unexpected. Prefer explicit names in scripts and job specifications, quote values that may contain spaces, and check the exit code of the previous command before chaining the next one. Those small habits prevent the classic accident where a relative assumption writes the fix to the wrong node or an untested setting reaches a healthy queue.

## How it works in practice

The sequence matters because physical faults distort every higher layer measurement. Fix the chain from the cable upward, then prove the result under representative collective load.

```bash
cat <<'EOF'
fabric-checks:
  physical: connectors-length-bends
  settings: speed-queues-loss-routing
  firmware: adapters-and-switches
  validate: collectives-under-load-with-counters
EOF
```

The flapping link in the ticket had three contributing layers, and repairing only the loudest one would have left the others to fail later. Physical inspection removes the error source that load exposes, the settings audit removes divergence between hosts, and the load test proves the repaired chain rather than the repaired component. Capturing golden settings converts the fix into a repeatable audit for the next change. Until that validation passes, large jobs should stay off the degraded fabric, because intermittent collective failures waste more device time than a planned pause.

## Common pitfalls

- **Swapping parts before inspecting cables.** Marginal physical layers imitate software faults.
- **Tuning one host at a time.** Collective performance depends on every participant.
- **Accepting link up as proof.** Load and counters decide fabric health.
- **Changing firmware ad hoc.** Fabric changes need windows and rollback settings.
- **Blaming the job code early.** Read error counters before rewriting applications.

## Exam focus

- For ai networking in practice: adapters, switches, and cabling, name the layer that owns the decision, such as hardware, driver, fabric, scheduler, or serving runtime, before choosing any tool or purchase.
- Distinguish what each metric proves on its own from the combination that supports the conclusion, and reject options that promote evidence from the wrong layer.
- Choose the mechanism that attacks the named bottleneck, whether that is device memory, fabric bandwidth, queueing, power, or model conversion, rather than the most powerful sounding option.
- State the verification command and the expected field or counter after the change, including the persistence or resubmission step where settings only apply to new work.
- Price decisions per useful outcome, such as per successful job, per served request, or per delivered training step, instead of per device or per port.

## Summary

- Adapter and switch pairing: Record speed and feature settings per host.
- Cabling and physical layer: Inspect and test the physical layer under load.
- Configuration consistency: Audit fabric settings as one system.
- Load validation: Validate with representative traffic and counters.
- Change control for fabric: Window fabric changes like power changes.
