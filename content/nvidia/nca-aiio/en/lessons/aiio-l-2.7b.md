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

:::brief Scenario
A new fabric link flaps under load, jobs fail intermittently at a scale that single node tests never reached, and three teams each blame a different layer. Physical inspection finds marginal cabling, mixed firmware, and mismatched adapter settings across nodes. Your remediation plan must sequence physical checks, configuration consistency, and load validation so the fabric is proven rather than presumed healthy.
:::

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

:::warning Common pitfalls
- **Swapping parts before inspecting cables.** Marginal physical layers imitate software faults.
- **Tuning one host at a time.** Collective performance depends on every participant.
- **Accepting link up as proof.** Load and counters decide fabric health.
- **Changing firmware ad hoc.** Fabric changes need windows and rollback settings.
- **Blaming the job code early.** Read error counters before rewriting applications.
:::

:::exam-lens Exam focus
Read error counters as changes over a known interval. A port with a large historical total may be stable today. If only one node accumulates new errors during the same collective test, record both ends of its connection, the adapter identity, port settings and cable path. Ask the network owner to compare those details with a healthy peer. In an approved maintenance window, change one component at a time and repeat the original load. If the errors follow a cable to another port, the evidence points away from the original adapter. If they stay on the original port, keep the port and its configuration under review. After replacement, compare the error rate over an equivalent number of transferred bytes and record the final port mapping.
:::

## Case review: separate a bad path from configuration drift

One node in a training group intermittently reports link errors during a long collective. Short tests pass, and the switch reports the port as up. The adapter team suspects firmware mismatch. Facilities suspects a bent fibre. The application team reports that failures occur only when this node participates. These explanations are all plausible, but the scope is informative: a single participant and load-dependent errors put the physical path or that node's pairing ahead of a cluster-wide application defect. A port-up status does not settle the question because it says nothing about error growth under sustained traffic.

Capture the adapter identity, negotiated speed, firmware, switch port, cable type and route, and relevant error counters for the affected node and a healthy peer. Inspect connector cleanliness, bend radius, seating, and cable labels using the approved handling procedure. Compare configuration inventories before changing firmware. If errors increase with load on the affected path while the peer remains clean, replace or reseat only the identified cable in a maintenance window and repeat the same representative test. If the physical path is clean but settings differ, plan a controlled configuration correction across the required participants. If counters stay clean and the failure follows the workload rather than the node, return to process placement and software logs.

A useful acceptance record includes before and after counters, exact endpoints, the change made, and a sustained collective result. Link negotiation after reseating is necessary but insufficient. Similarly, a firmware version match does not prove that queue, routing, or loss settings agree. Compare the complete relevant configuration against the approved baseline and test with enough duration to reproduce the original symptom. Keep rollback steps available because adapter and switch changes affect other jobs sharing the fabric.

This resolution avoids replacing multiple components at once. If a cable correction removes the errors and the collective completes without the previous slowdown, record that evidence and continue monitoring. If it does not, restore the baseline where appropriate and move to the next evidence-supported layer. The sequence protects both diagnosis quality and production stability.

:::predict One node accumulates link errors only under sustained collective load, while a peer stays clean. Should the team update firmware on every adapter immediately?
No. Record and compare the affected path, inspect the cable and connectors, and compare firmware and settings with a healthy peer before making a scoped, approved change. A broad update would erase useful diagnostic separation and affect unrelated jobs.
:::

## Summary

- Adapter and switch pairing: Record speed and feature settings per host.
- Cabling and physical layer: Inspect and test the physical layer under load.
- Configuration consistency: Audit fabric settings as one system.
- Load validation: Validate with representative traffic and counters.
- Change control for fabric: Window fabric changes like power changes.
