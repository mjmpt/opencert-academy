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

## Scenario

A training job runs fast on four nodes and collapses on sixteen, with step times dominated by synchronisation rather than maths. The network was sized from switch port counts and office traffic habits. Your requirements note must translate collective patterns into bandwidth, latency, and loss budgets, and state which traffic must be isolated from the fabric.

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

Good practice is to treat every change as a small experiment with a rollback thought through in advance. Note the current value before you touch it, prefer a dry run or a validation mode where the tool offers one, and keep a second terminal or session open when the change could affect running jobs. After the change, verify from a fresh shell rather than the shell that made the change, because cached environment, loaded libraries, and already open sessions can hide a mistake. Finish by confirming persistence across the expected restart path for drivers, services, and scheduled jobs.
That discipline also applies to neighbouring systems. A change that looks local on one node can alter shared drivers, fabric settings, or scheduler policy for every job that follows, so the ticket record should name the blast radius before the change is approved. Prefer the narrowest reversible step, keep the previous values in the ticket, and re-run the identical read only check afterwards. When the result disagrees with expectation, the comparison itself becomes the evidence for the next step rather than a fresh guessing round.

### Reading evidence and choosing safely

Document the verification in plain terms that another administrator can audit. State the command, the relevant line of output, and the expected condition. Avoid copying a full screen of output into a ticket when a utilisation field, a counter, or a single log line proves the point. If verification fails, the next step is to narrow the layer again rather than widening the change. Repeated broad changes destroy the evidence you need and are a favourite trap in scenario questions.
Capacity decisions deserve the same treatment. Record the assumption behind every number, such as batch size, precision, device draw, or request rate, so a reviewer can recompute the result when conditions change. Infrastructure that was sized for one model generation is routinely asked to carry the next, and the recorded assumptions are the only honest way to predict the impact. Put the assumption and the measurement source in the ticket together, never the bare conclusion alone.

A useful habit on a production estate is to print the current value before changing it and to keep that output with the ticket. Tools in this lesson are mostly read only while investigating, so a repeated check is cheap insurance. Where a command can modify state, state the target node, pod, device, or queue in full rather than relying on defaults, because schedulers, cron jobs, and rescue sessions often start somewhere unexpected. Prefer explicit names in scripts and job specifications, quote values that may contain spaces, and check the exit code of the previous command before chaining the next one. Those small habits prevent the classic accident where a relative assumption writes the fix to the wrong node or an untested setting reaches a healthy queue.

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

## Common pitfalls

- **Counting ports instead of traffic.** Collective volume decides the design.
- **Quoting peak bandwidth alone.** Tail latency stalls steps just as surely.
- **Leaving loss policy to defaults.** End to end settings must match.
- **Sharing planes accidentally.** Bursts cross over and stall unrelated traffic.
- **Tuning code on a network bound job.** Read fabric counters first.

## Exam focus

- For networking requirements for ai workloads, name the layer that owns the decision, such as hardware, driver, fabric, scheduler, or serving runtime, before choosing any tool or purchase.
- Distinguish what each metric proves on its own from the combination that supports the conclusion, and reject options that promote evidence from the wrong layer.
- Choose the mechanism that attacks the named bottleneck, whether that is device memory, fabric bandwidth, queueing, power, or model conversion, rather than the most powerful sounding option.
- State the verification command and the expected field or counter after the change, including the persistence or resubmission step where settings only apply to new work.
- Price decisions per useful outcome, such as per successful job, per served request, or per delivered training step, instead of per device or per port.

## Summary

- Collective communication: Model collective volume per training step.
- Bandwidth and latency budgets: Budget bandwidth and tail latency together.
- Lossless and congestion behaviour: Configure loss and congestion policy end to end.
- Traffic plane isolation: Isolate or engineer every shared link.
- Measurement of fabric health: Instrument fabric counters before tuning jobs.
