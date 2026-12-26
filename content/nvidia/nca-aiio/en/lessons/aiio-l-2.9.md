---
id: aiio-l-2.9
exam: nca-aiio
exam_version: "not stated on the page"
objective_ids: [aiio-2.9]
lang: en
title: "High speed network options and use cases"
summary: "Compare InfiniBand, tuned Ethernet with RoCE, NVLink tiers, and storage or management networks by use case and trade off."
origin: ai-draft
sources:
  - url: https://www.nvidia.com/en-us/networking/products/infiniband/
    title: "NVIDIA InfiniBand Networking (NVIDIA)"
    checked: 2026-12-09
    expect: ["gpu", "training", "infiniband", "ethernet"]
  - url: https://www.nvidia.com/en-us/networking/products/ethernet/
    title: "NVIDIA Ethernet Networking (NVIDIA)"
    checked: 2026-12-09
    expect: ["gpu", "inference", "ethernet", "power"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A procurement cycle asks for the fastest network and rejects every option that costs more than office switches. Training architects respond that the cheapest fabric makes accelerators idle. Your options paper must compare fabric choices by collective efficiency, distance, skills, and total cost, then recommend a tier the finance team can defend without stranding device investment.
:::

## What you need to know

### Core ideas for this decision

**Scale up NVLink domains**: NVLink class interconnects create a high bandwidth domain inside a node or rack scale unit where devices share memory access paths at very low latency. Large domains reduce the need for network collectives across that boundary, at the price of system scale limits. Use NVLink domains to shrink network traffic.

**InfiniBand scale out fabrics**: InfiniBand fabrics deliver low latency RDMA collectives across many nodes as a coherent switched system with managed routing. They suit large tightly coupled training where step time is fabric sensitive and the operator accepts a dedicated fabric skill set. Choose InfiniBand for fabric sensitive training at scale.

**Ethernet with RoCE scale out**: Tuned Ethernet carrying RoCE reuses familiar switching and operations while engineering loss behaviour for RDMA traffic. Its appeal is operational continuity, and its risk is that untuned segments quietly degrade collectives. Choose tuned Ethernet when operations continuity matters.

| Option | Best at | Watch cost |
|---|---|---|
| NVLink domain | Intra system coupling | System scale boundary |
| InfiniBand | Large scale collectives | Dedicated fabric skills |
| Tuned Ethernet RoCE | Familiar operations | Tuning discipline |
| Separate storage plane | Dataset delivery | Extra ports and switches |

### How the pieces fit together

**Storage and management networks**: Parallel storage and management traffic need their own bandwidth and latency design, separate from the collective fabric budget. Sizing them as afterthoughts starves datasets and job control even when the accelerator fabric is excellent. Budget storage and management planes separately.

**Total cost framing**: The cheapest fabric is expensive when it idles accelerators that cost far more per hour. Options should be priced per successful training step at the target scale, including tuning labour and failure waste. Price fabrics per useful training step.

## How it works in practice

The arithmetic charges idle accelerator time to the fabric decision. A fabric that raises busy fraction from the lower figure to the higher one pays for itself in device hours before any other benefit is counted.

```bash
python3 - <<'PY'
# Illustrative: fabric that idles accelerators raises cost per step
device_rate=4.0; busy=0.55
print('effective device rate at 55 percent busy:', round(device_rate/busy,2))
print('effective device rate at 90 percent busy:', round(device_rate/0.90,2))
PY
```

The procurement framing error was comparing switch prices against a budget line while the cost sat inside accelerator hours. Once the options paper prices each fabric by cost per successful step at target scale, the ranking changes and the finance discussion becomes concrete. InfiniBand and tuned Ethernet then compete on delivered efficiency and operational fit rather than on cable price, while NVLink domains shrink the traffic either fabric must carry. Storage and management planes complete the design, because a fast collective fabric fed by slow storage still starves the job.

:::predict Evidence: a distributed training run spans many nodes, collective time dominates each step, and the proposed Ethernet design has no documented loss or congestion tuning. Which design should the review evaluate first, and what must it verify?
Evaluate a managed InfiniBand fabric first for this fabric-sensitive workload, while comparing a tuned Ethernet with RoCE option only if its end-to-end loss and congestion design is documented. Measure collective efficiency at target scale and include operator skills and cost per successful step.
:::

```oca-lab
{
  "id": "nca-aiio-2.9-fabric-choice",
  "type": "branch",
  "start": "evidence",
  "nodes": {
    "evidence": {
      "prompt": "A multi-node training job is slow. Collective time dominates, and storage throughput and accelerator health meet their recorded targets. Which fabric action is best supported?",
      "choices": [
        {
          "label": "Compare target-scale InfiniBand with an engineered RoCE design using collective measurements",
          "next": "cost",
          "outcome": "The comparison tests the likely fabric bottleneck at the workload's actual scale.",
          "verdict": "best",
          "explain": "The evidence isolates collective communication. Both fabric options need measured performance and operational requirements."
        },
        {
          "label": "Replace the storage network first",
          "outcome": "The suspected collective bottleneck remains unmeasured and unchanged.",
          "verdict": "avoid",
          "explain": "Storage already meets its recorded target, while collective time dominates the step."
        }
      ]
    },
    "cost": {
      "prompt": "At target scale, both fabric options meet throughput needs. What should the procurement note use to compare their cost?",
      "choices": [
        {
          "label": "Switch purchase price per port alone",
          "outcome": "The estimate omits accelerator idle time and operational effort.",
          "verdict": "avoid",
          "explain": "A low port price does not show the cost of delivered training work."
        },
        {
          "label": "Cost per successful training step, including device hours and fabric operations",
          "outcome": "The comparison reflects useful output and the costs that support it.",
          "verdict": "best",
          "explain": "Pricing by delivered work accounts for accelerator utilisation and the operating skills required."
        }
      ]
    }
  },
  "title": "Choose a fabric for distributed training"
}
```

### Calculate the cost of a completed run

A lab needs to finish a fixed set of 12,000 training steps in a four-hour reservation. Two candidate fabrics connect the same number and type of accelerators. Both vendors provide port speeds, but the purchasing team has requested a workload trial. Keep the model, global batch size, placement constraints, precision and checkpoint schedule fixed. Otherwise a step on one cluster may represent less useful work than a step on the other.

In the first trial, cluster A completes 1,000 representative steps in 900 seconds. Cluster B needs 1,100 seconds. At those sustained rates, A needs 10,800 seconds for the training steps, or three hours. B needs 13,200 seconds, or three hours and forty minutes. The team also measured 30 minutes per run for staging, startup and final output outside the timed steps. With that allowance A fits in three and a half hours. B needs four hours and ten minutes. A seemingly small difference in collective performance now affects whether the team can deliver within one reservation.

Assume that A costs $180 per cluster hour and B costs $150, both billed for exact elapsed time. With an extended reservation, B would cost $625 for the run, compared with $630 for A. The five-dollar difference matters less than the missed deadline if the scheduler cannot extend a booking. Ask whether an interrupted run can resume, how much progress it would lose, and when the team could get another allocation. Do not assign a restart penalty without those answers.

The trial also needs variability data. Repeat it with the usual mix of neighbouring jobs and check whether slow exchanges coincide with checkpoint writes. Compare the longest runs with the four-hour limit. If A meets the deadline only on an empty cluster, the buyer still lacks evidence that either design can support the production schedule. Attach the timing breakdown and the reservation assumptions to the recommendation so another team can reuse the measurements under a different deadline.

:::warning Common pitfalls
- **Buying the cheapest switches.** Idle accelerators cost more than the saving.
- **Treating NVLink as the whole fabric.** Scale out traffic still needs a network.
- **Assuming Ethernet needs no tuning.** RoCE performance depends on loss engineering.
- **Forgetting storage planes.** Dataset delivery can bound the job.
- **Benchmarking at small scale.** Fabric rankings change as jobs span nodes.
:::

:::exam-lens Exam focus
The workload determines the comparison. A tightly synchronized training job can lose time on every exchange, while independent inference replicas may communicate very little. Measure with the intended number of workers and the actual message sizes. Include the engineering effort required to operate each candidate fabric and the cost of missed reservations. A port price comparison omits the devices waiting during a slow exchange. Use complete runs that satisfy the deadline as the denominator when delivery time is a condition of acceptance. If the deadline can move, recompute the comparison with the actual extension cost and the next available booking.
:::

## Summary

- Scale up NVLink domains: Use NVLink domains to shrink network traffic.
- InfiniBand scale out fabrics: Choose InfiniBand for fabric sensitive training at scale.
- Ethernet with RoCE scale out: Choose tuned Ethernet when operations continuity matters.
- Storage and management networks: Budget storage and management planes separately.
- Total cost framing: Price fabrics per useful training step.
