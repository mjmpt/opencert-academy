---
id: aiio-l-2.2
exam: nca-aiio
exam_version: "not stated on the page"
objective_ids: [aiio-2.2]
lang: en
title: "Scaling GPU infrastructure for different use cases"
summary: "Explain scaling out with nodes and fabric, scaling within a node, partitioning with MIG, and choosing scale for latency or throughput."
origin: ai-draft
sources:
  - url: https://www.nvidia.com/en-us/data-center/gb200-nvl72/
    title: "NVIDIA GB200 NVL72 (NVIDIA)"
    checked: 2026-12-09
    expect: ["gpu", "training", "inference", "cooling", "power"]
  - url: https://docs.nvidia.com/datacenter/tesla/mig-user-guide/
    title: "NVIDIA Multi-Instance GPU User Guide (NVIDIA Docs)"
    checked: 2026-12-09
    expect: ["gpu", "mig", "memory", "kubernetes"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A training programme doubles its device count and gets almost no speedup, while a serving team is told to double replicas for a latency problem that replicas cannot fix. Both teams used the same word, scale, for different mechanisms. Your scaling plan must separate intra node fabric, inter node fabric, device partitioning, and replica count, then assign each workload the mechanism that addresses its bottleneck.

## What you need to know

### Core ideas for this decision


**Scaling within a node**: NVLink class fabrics connect devices inside a node or rack scale system with high bandwidth and low latency, letting one job treat several devices as a tightly coupled pool. This is the fastest tier and the most limited in extent, so it suits tightly coupled training steps. Use intra node fabric for the tightest communication.

**Scaling across nodes**: InfiniBand or Ethernet fabrics join nodes into a cluster where jobs span many machines through collective libraries. Beyond a few nodes the fabric, topology, and failure handling dominate design, and efficiency falls if communication outgrows compute. Design the inter node fabric as a first class system.

**Partitioning with MIG**: Multi Instance GPU slices one device into isolated instances with defined compute and memory shares for smaller jobs or serving. Partitioning improves utilisation for small workloads while reducing peak capacity per tenant, so it trades maximum speed for packing efficiency. Partition for packing, not for peak training speed.

| Mechanism | Raises | Does not fix |
|---|---|---|
| More devices per node | Tight coupling pool size | Cross node communication |
| More nodes | Total training capacity | Per device memory fit |
| MIG partitions | Packing of small jobs | Peak single job speed |
| More replicas | Concurrent serving requests | Single request latency |

### How the pieces fit together

**Replica scaling for serving**: Inference scales by adding serving replicas behind a load balancer, which raises concurrent request capacity without making any single request faster. Latency per request still depends on model, batch, and device speed. Add replicas for concurrency, not single request latency.

**Bottleneck first scaling**: Each mechanism attacks a different limit: device memory, fabric bandwidth, queueing, or host feeding. Scaling the wrong resource raises cost while the measured bottleneck stays in place, which is the shared failure in the ticket. Name the bottleneck before choosing the scale mechanism.

Work in a fixed order: confirm the symptom, capture the current state with a read only command, make one small change, then repeat the same read only check to prove the state moved. That order matters because AI infrastructure reports different layers at once. A GPU can be present yet unused, a pod can be ready yet the training job can still fail, and a switch port can be up while the fabric route is wrong. Separating those layers prevents the common error of fixing the loudest symptom while leaving the cause untouched. Record the before and after output in the ticket, including the exact command, so a reviewer can reproduce the result without logging in again.
That discipline also applies to neighbouring systems. A change that looks local on one node can alter shared drivers, fabric settings, or scheduler policy for every job that follows, so the ticket record should name the blast radius before the change is approved. Prefer the narrowest reversible step, keep the previous values in the ticket, and re-run the identical read only check afterwards. When the result disagrees with expectation, the comparison itself becomes the evidence for the next step rather than a fresh guessing round.

### Reading evidence and choosing safely

Verification means more than seeing a zero exit code. Re-run the discovery command from the start of the ticket and compare fields, not just the headline. Check persistence where it matters: a driver setting that is not saved, a MIG profile that is not requested by the workload, or a route present only in one node will all pass a casual glance and fail later. Also check for side effects on the nearest neighbours, such as the other GPUs in the node, the other jobs in the queue, or the other tenants on the same fabric.
Capacity decisions deserve the same treatment. Record the assumption behind every number, such as batch size, precision, device draw, or request rate, so a reviewer can recompute the result when conditions change. Infrastructure that was sized for one model generation is routinely asked to carry the next, and the recorded assumptions are the only honest way to predict the impact. Put the assumption and the measurement source in the ticket together, never the bare conclusion alone.

A useful habit on a production estate is to print the current value before changing it and to keep that output with the ticket. Tools in this lesson are mostly read only while investigating, so a repeated check is cheap insurance. Where a command can modify state, state the target node, pod, device, or queue in full rather than relying on defaults, because schedulers, cron jobs, and rescue sessions often start somewhere unexpected. Prefer explicit names in scripts and job specifications, quote values that may contain spaces, and check the exit code of the previous command before chaining the next one. Those small habits prevent the classic accident where a relative assumption writes the fix to the wrong node or an untested setting reaches a healthy queue.

## How it works in practice

The topology view shows which devices share the fast intra node fabric on this host. The final line states the efficiency metric that exposes scaling waste: useful device hours per successful job.

```bash
nvidia-smi topo -m 2>/dev/null || echo topo-unavailable
kubectl get nodes -l gpu=true --show-labels 2>/dev/null | head
cat <<'EOF'
measure: utilised-device-hours per successful job
EOF
```

When doubling devices produced no speedup, the topology and the job placement matter more than the count. A job spread across the slow tier without regard to fabric locality pays communication costs on every step. Conversely, the serving team needed concurrent replicas, and no replica count fixes a slow single request caused by conversion or batch settings. Recording utilisation per successful job makes both errors visible in cost terms. Scaling plans should therefore state the mechanism, the bottleneck it attacks, and the metric that will prove it worked.

## Common pitfalls

- **Adding devices to a fabric bound job.** Communication time becomes the ceiling.
- **Expecting replicas to cut latency.** Replicas add concurrency, not per request speed.
- **Partitioning a large training job.** MIG slices reduce the memory and compute available to one job.
- **Ignoring topology placement.** The same device count performs differently across fabric tiers.
- **Scaling without a metric.** Device hours per successful job reveals waste that counts hide.

## Exam focus

- For scaling gpu infrastructure for different use cases, name the layer that owns the decision, such as hardware, driver, fabric, scheduler, or serving runtime, before choosing any tool or purchase.
- Distinguish what each metric proves on its own from the combination that supports the conclusion, and reject options that promote evidence from the wrong layer.
- Choose the mechanism that attacks the named bottleneck, whether that is device memory, fabric bandwidth, queueing, power, or model conversion, rather than the most powerful sounding option.
- State the verification command and the expected field or counter after the change, including the persistence or resubmission step where settings only apply to new work.
- Price decisions per useful outcome, such as per successful job, per served request, or per delivered training step, instead of per device or per port.

## Summary

- Scaling within a node: Use intra node fabric for the tightest communication.
- Scaling across nodes: Design the inter node fabric as a first class system.
- Partitioning with MIG: Partition for packing, not for peak training speed.
- Replica scaling for serving: Add replicas for concurrency, not single request latency.
- Bottleneck first scaling: Name the bottleneck before choosing the scale mechanism.
