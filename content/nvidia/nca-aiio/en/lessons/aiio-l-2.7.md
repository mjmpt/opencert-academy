---
id: aiio-l-2.7
exam: nca-aiio
exam_version: "not stated on the page"
objective_ids: [aiio-2.7]
lang: en
title: "Networking requirements for AI workloads"
summary: "Determine AI networking needs: collectives, bandwidth and latency, lossless behaviour, congestion, and separate traffic planes."
origin: ai-draft
sources:
  - url: https://www.nvidia.com/en-us/networking/products/infiniband/
    title: "NVIDIA InfiniBand Networking (NVIDIA)"
    checked: 2026-12-09
    expect: ["gpu", "training", "infiniband", "ethernet"]
  - url: https://www.nvidia.com/en-us/networking/
    title: "NVIDIA Networking (NVIDIA)"
    checked: 2026-12-09
    expect: ["gpu", "infiniband", "ethernet", "data center"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A training job runs fast on four nodes and collapses on sixteen, with step times dominated by synchronisation rather than maths. The network was sized from switch port counts and office traffic habits. Your requirements note must translate collective patterns into bandwidth, latency, and loss budgets, and state which traffic must be isolated from the fabric.
:::

## What you need to know

### Core ideas for this decision

**Collective communication**: Distributed training repeatedly synchronises gradients and activations through operations such as all reduce, which move large volumes in structured patterns. The pattern, not the average office load, decides fabric bandwidth and topology. Model collective volume per training step.

**Bandwidth and latency budgets**: Large transfers need sustained bandwidth, while many small synchronisation messages need low latency and predictable tails. A fabric can offer high peak bandwidth and still stall jobs through latency or congestion behaviour. Budget bandwidth and tail latency together.

**Lossless and congestion behaviour**: AI fabrics often run lossless or tightly managed congestion regimes so in flight data is not dropped into retransmission storms. Settings such as priority flow control and explicit congestion notification belong to the design, with matching configuration on adapters and switches. Configure loss and congestion policy end to end.

| Need | Training symptom when short |
|---|---|
| Bandwidth | Large collectives dominate step time |
| Low latency | Small message overheads accumulate |
| Loss control | Retransmits and stalls |
| Plane isolation | Checkpoint bursts stall steps |
| Counters | Misdiagnosed slowdowns |

### How the pieces fit together

**Traffic plane isolation**: Job collectives, storage flows, and management packets have different tolerance for delay and loss, so the design either separates planes physically or engineers sharing deliberately. Accidental sharing lets a checkpoint burst stall a synchronisation step. Isolate or engineer every shared link.

**Measurement of fabric health**: Port counters, congestion signals, and per job step timing show whether the fabric or the maths bounds performance. Without fabric counters, network bound jobs are routinely misdiagnosed as device or code problems. Instrument fabric counters before tuning jobs.

## How it works in practice

The requirements sketch replaces port counting with the four quantities the job actually spends. The measurement line is the acceptance test that proves the fabric can carry the planned job shape.

```bash
cat <<'EOF'
collectives: all-reduce-per-step
budget: bandwidth + tail-latency + loss-policy
planes: fabric / storage / management
measure: switch-counters + step-timing
EOF
```

The sixteen node collapse is the expected outcome of sizing a collective fabric as an office network. As node count grows, synchronisation volume and message counts grow with it, so a fabric that looked idle early becomes the ceiling. Writing bandwidth, latency, loss policy, and plane isolation into the requirements lets vendors quote a design that can be tested. Step timing plus switch counters then close the loop during acceptance, because a proven fabric shows its cost inside the job metrics rather than in a separate benchmark fantasy.

### Compare equivalent traffic windows

A switch chart averages five minutes of traffic. A ten-second burst at 90 Gb/s followed by 290 idle seconds contributes only 3 Gb/s to that average. If workers pause together for ten seconds, request finer sampling on the affected interfaces and match those intervals to the job trace. A low average across the entire rack can hide contention on a single shared path.

:::warning Common pitfalls
- **Counting ports instead of traffic.** Collective volume decides the design.
- **Quoting peak bandwidth alone.** Tail latency stalls steps just as surely.
- **Leaving loss policy to defaults.** End to end settings must match.
- **Sharing planes accidentally.** Bursts cross over and stall unrelated traffic.
- **Tuning code on a network bound job.** Read fabric counters first.
:::

:::exam-lens Exam focus
Separate connection state from application performance. A negotiated rate describes one link. Collective completion depends on the paths used by every worker during the exchange. If a checkpoint coincides with a slowdown, compare the affected ports with an idle interval of the same length and identify competing flows. Ask which measurement would change if the traffic were separated. A successful test should show both a shorter exchange and a checkpoint that still completes on time.
:::

## Case review: diagnose scaling before changing the fabric

A team reports that a model takes 42 seconds per step on four nodes and 71 seconds on sixteen. Device activity drops during synchronisation, and a checkpoint starts shortly before the slow interval. The fabric dashboard shows no link-down events, so the application owner argues that the network is healthy. The network engineer points to a peak bandwidth figure and concludes that the job must be inefficient. Neither claim follows from the available evidence. Link state proves negotiation, not low congestion; peak bandwidth does not show delivered throughput or tail latency under the job's traffic pattern.

Build one timeline from job phases, collective duration, checkpoint reads and writes, port utilisation, congestion indicators, and retransmission or error counters exposed by the deployed platform. Compare the same model and batch across node counts. If collective time grows while checkpoint traffic occupies a shared path, test isolation or scheduling of checkpoint work. If collective duration grows without storage activity and congestion indicators rise on a subset of paths, examine routing, topology, or load balance. If the fabric stays clear while device work is imbalanced, inspect rank placement and application behaviour. These are competing explanations that require different owners.

Do not begin by enabling every loss-control feature or changing thresholds globally. Congestion mechanisms need coordinated adapter and switch configuration, and an isolated change can worsen behaviour or make results incomparable. First document the current policy and the scope of any shared links. Then make the narrowest approved change in a maintenance window, preserve rollback values, and repeat the same workload. Acceptance requires a sustained improvement in step time plus counters that show the expected network effect; a single fast run can reflect cache state or normal variation.

The case is resolved when the team can explain the scaling cost using both workload timing and fabric evidence. Report whether bandwidth, latency, congestion, loss behaviour, or traffic sharing was binding, and identify any uncertainty that remains. That statement is more useful than labelling the network “fast” because a datasheet advertises a high line rate.

```oca-lab
{
  "id": "nca-aiio-27-collective-triage",
  "type": "branch",
  "title": "Triage scaling slowdown",
  "prompt": "Use timed job phases and fabric signals to choose the next diagnostic step.",
  "start": "timeline",
  "nodes": {
    "timeline": {
      "prompt": "At sixteen nodes, collective time rises during checkpoint writes. Link state stays up, but a shared path shows congestion. What is the best next action?",
      "choices": [
        {"label": "Reinstall the GPU driver across all nodes because utilization fell.", "verdict": "avoid", "outcome": "A symptom is treated without testing the path evidence", "explain": "Lower utilization can result from waiting on communication. The shared-path congestion and checkpoint timing should be isolated before a broad driver change."},
        {"label": "Align job and port timelines, then test checkpoint isolation or scheduling with the same workload and counters.", "next": "verify", "verdict": "best", "outcome": "The change addresses the observed contention", "explain": "The evidence links the slowdown to a shared path during writes. A controlled comparison can show whether reducing that interaction improves collective time."}
      ]
    },
    "verify": {
      "prompt": "After the controlled test, collective time improves in one run, but congestion counters were not saved and the result was not repeated. How should the ticket be closed?",
      "choices": [
        {"label": "Close it because the single run was faster.", "verdict": "avoid", "outcome": "The claimed cause and repeatability remain unverified", "explain": "One run can vary for reasons unrelated to the change, and missing counters prevent checking the predicted network effect. Repeat and preserve the evidence."},
        {"label": "Repeat the same workload, preserve phase timing and counters, and close only when improvement and expected path behaviour are reproducible.", "verdict": "best", "outcome": "The resolution has auditable evidence", "explain": "Repeated equivalent work tests the result while counters connect workload improvement to the intended fabric change. Document remaining uncertainty if the signals disagree."}
      ]
    }
  }
}
```

:::predict A port is up and its advertised line rate is high, yet collective time rises when checkpoint traffic starts. Does that establish that the fabric is healthy?
No. Align collective timing, checkpoint activity, utilisation, congestion, and error counters on the actual path. Link state and peak rate do not establish delivered performance under concurrent workload.
:::

## Summary

- Collective communication: Model collective volume per training step.
- Bandwidth and latency budgets: Budget bandwidth and tail latency together.
- Lossless and congestion behaviour: Configure loss and congestion policy end to end.
- Traffic plane isolation: Isolate or engineer every shared link.
- Measurement of fabric health: Instrument fabric counters before tuning jobs.
