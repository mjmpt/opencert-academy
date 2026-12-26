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

:::brief Scenario
A training programme doubles its device count and gets almost no speedup, while a serving team is told to double replicas for a latency problem that replicas cannot fix. Both teams used the same word, scale, for different mechanisms. Your scaling plan must separate intra node fabric, inter node fabric, device partitioning, and replica count, then assign each workload the mechanism that addresses its bottleneck.
:::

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

### Reading evidence and choosing safely

#### Case review: adding capacity made neither symptom better

A training job doubles its device count, but its step time barely changes. In the same change window, a serving team doubles replicas because users report slow individual responses. The training dashboard shows high communication time after placement across additional nodes. The serving dashboard shows each request spends most of its time in model execution, with queue depth already low. The shared request to “scale” hides two different bottlenecks.

For training, one explanation is that the additional devices were faulty or unavailable. Another is that the job is communication-bound because it now spends more time exchanging data across the inter-node fabric. Confirm device visibility and job placement first, then compare compute time, collective wait, and topology before and after the change. In this case, all devices are active, but collective wait increased. The added nodes raise theoretical capacity while the communication path erases most of the benefit. The resolution is to review placement and fabric behavior, and to test a topology or scale configuration that reduces communication cost. More devices alone do not repair a constrained collective path.

For serving, replicas can absorb more concurrent requests, but they do not normally make one request execute faster. Here, queue depth was already low and request time is dominated by model execution. The replica change adds cost without resolving the observed single-request latency. The team should profile model execution, input processing, batching behavior, and device fit for the actual request shape. If the goal changes to handling more simultaneous requests, replica count can be evaluated against throughput and queueing measures. If small independent jobs leave device resources unused, MIG partitioning may improve packing, while reducing the resources available to each instance. It is not a way to increase one large job’s peak capacity.

Choose the scale mechanism from the measured limit. NVLink class intra-node communication serves tightly coupled devices within a system; InfiniBand or Ethernet connects nodes and must be designed for collective traffic; MIG partitions a device for isolated smaller workloads; replicas increase serving concurrency. A controlled comparison should hold workload shape and software configuration steady, report successful work per device-hour, and include latency distribution for serving. The revised plan in this case changes training placement only after fabric evidence and profiles model execution before requesting more serving capacity. It records distinct success criteria because training step time and request latency are not interchangeable measures.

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

:::warning Common pitfalls
- **Adding devices to a fabric bound job.** Communication time becomes the ceiling.
- **Expecting replicas to cut latency.** Replicas add concurrency, not per request speed.
- **Partitioning a large training job.** MIG slices reduce the memory and compute available to one job.
- **Ignoring topology placement.** The same device count performs differently across fabric tiers.
- **Scaling without a metric.** Device hours per successful job reveals waste that counts hide.
:::

:::exam-lens Exam focus
For a fixed training problem, compare the ratio of elapsed times with the ratio of device counts. Doubling devices for a speedup of 1.5 gives 75 percent scaling efficiency. Inspect communication and synchronization time before buying another node.
:::

## Summary

:::predict The training job uses all added devices but spends more time waiting on collectives across nodes. The serving queue is shallow, and individual request time is dominated by model execution. Which two investigations match these separate symptoms?
Review training topology and inter-node fabric behavior to reduce collective wait. Profile the serving model execution and request path because additional replicas chiefly increase concurrency and do not directly shorten an individual request. Keep separate measures for training step time and serving latency.
:::

- Scaling within a node: Use intra node fabric for the tightest communication.
- Scaling across nodes: Design the inter node fabric as a first class system.
- Partitioning with MIG: Partition for packing, not for peak training speed.
- Replica scaling for serving: Add replicas for concurrency, not single request latency.
- Bottleneck first scaling: Name the bottleneck before choosing the scale mechanism.
