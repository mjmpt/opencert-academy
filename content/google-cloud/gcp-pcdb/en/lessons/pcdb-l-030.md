---
id: pcdb-l-030
exam: gcp-pcdb
exam_version: Exam guide v1.2
objective_ids:
- gcp-pcdb-2.4
lang: en
title: Size Bigtable capacity for changing workloads
summary: Select node scaling controls from CPU, storage, burst behavior, and cost evidence, then monitor whether
  capacity responds in time.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/bigtable/docs/autoscaling
  title: Autoscaling (Google Cloud Bigtable)
  checked: '2026-12-13'
  expect:
  - Bigtable autoscaling automatically adjusts cluster node counts
- url: https://docs.cloud.google.com/bigtable/docs/performance
  title: Understand performance (Google Cloud Bigtable)
  checked: '2026-12-13'
  expect:
  - adding more nodes improves performance by spreading the workload
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scenario
A media archive uses Bigtable for user activity lookups. Traffic is quiet overnight, grows during business hours, and spikes when a popular broadcast ends. The service team wants lower idle capacity without letting storage growth or evening demand push latency beyond its target. The database engineer must decide whether autoscaling fits and how to set its guardrails.
:::

## What you need to know

### Capacity has more than one driver

Bigtable stores data in a distributed key-value model and uses cluster nodes to serve and maintain workload. A node count chosen only from average CPU can miss storage pressure. Storage per node matters because larger per-node storage increases background maintenance work and can affect latency and throughput. A practical capacity review therefore looks at both compute load and stored data, along with request latency and throughput.

Bigtable autoscaling adjusts a cluster's node count using CPU utilization target, storage utilization target, minimum nodes, and maximum nodes. Each dimension can recommend a node count. The service uses the highest recommendation, so CPU demand or storage growth can independently drive scale-up. A configured maximum is a spending and capacity boundary. If the cluster reaches it while demand remains high, requests can still suffer high latency or fail. Select the maximum from a realistic peak requirement and review it against observed recommendations.

### Understand the response delay

Autoscaling is not an instantaneous answer to every spike. When new nodes are added, Bigtable rebalances data. During that period, the cluster still serves requests, but the added capacity may not immediately improve performance. Workloads with short, sharp bursts can peak and fall before new nodes finish balancing. For predictable events, raise a minimum or prepare capacity ahead of the event, then return to the normal floor after demand subsides. For sustained but variable traffic, autoscaling can reduce the need to manually adjust nodes.

A minimum node count prevents scale-down below the level an operator considers acceptable. A higher minimum can preserve headroom for a known load pattern, while increasing the always-provisioned baseline. A lower minimum can reduce idle cost but leaves more work for scale-up during a traffic increase. The correct value follows the service's latency and availability needs, not a universal rule.

### Tune targets from measurements

The CPU target controls how much utilization the autoscaler tolerates before adding nodes. A lower target can cause earlier scaling and preserve latency headroom, at the cost of more nodes. A higher target can keep fewer nodes provisioned while allowing more utilization. Storage target behavior is also relevant. If the workload is latency-sensitive, Google recommends keeping storage utilization lower than 60%; less sensitive workloads can choose 70% or more. Apply current product documentation when configuring exact values because supported features can depend on edition.

Autoscaling supports a maximum and minimum, but these bounds need observation after rollout. Compare the recommended node counts for CPU and storage with provisioned nodes. If actual provisioned capacity is consistently above recommendations, the minimum may be unnecessarily high. If the cluster repeatedly reaches the maximum, the cap may be too low for the workload. Keep dashboards and alerts for latency, CPU, storage, and node count so the team can distinguish insufficient headroom from a query or key-distribution issue.

### Compare scaling approaches

| Approach | Useful when | Limitation to plan for |
|---|---|---|
| Autoscaling | Demand or storage changes over sustained periods | Rebalancing means a delay before added nodes help fully |
| Manual node allocation | Load is steady and operators have reliable forecasts | Requires planned capacity changes and ongoing review |
| Higher minimum | Predictable peaks or bursty workload needs ready headroom | Idle nodes remain provisioned when demand is low |
| Higher maximum | Growth or failover may require more capacity | Allows a higher bill and does not guarantee capacity is available |

## How it works in practice

The database engineer reviews four weeks of Bigtable metrics and the broadcast calendar. Overnight CPU is low, but storage per node rises gradually. At broadcast end, request volume climbs sharply for a short period. The current cluster often scales after the spike starts, and the event is nearly over by the time rebalancing has distributed data. The team decides that autoscaling is useful for gradual daytime growth, but event capacity needs advance planning.

The engineer identifies a minimum node floor that supports normal traffic and an event maximum based on the busiest measured period plus planned growth. The team checks that the bounds meet current service constraints and budgets. It then lowers the CPU target only if latency evidence shows that earlier scale-out is needed, and configures a storage target appropriate to the latency sensitivity of the application. The settings are not copied from another cluster without checking its data volume and workload.

Before the next broadcast, operators raise the minimum node setting in the planned window. During the event they review node count, CPU, storage recommendations, and request latency. After demand returns to normal and the service is stable, they restore the ordinary minimum. The review asks whether the peak was handled with enough margin and whether any recommended count stayed above provisioned capacity. If storage recommendation drove scaling while CPU remained modest, the team investigates growth and per-node storage rather than treating the event as a compute spike.

A compact review record might be:

```text
Workload: activity lookups after scheduled broadcasts
Capacity signals: CPU recommendation, storage recommendation, latency
Routine policy: autoscaling within approved minimum and maximum
Event policy: raise minimum before scheduled peak, then restore it
Cost check: provisioned node-hours against forecast and service target
Follow-up: inspect key distribution if latency stays high at adequate capacity
```

This policy turns autoscaling into a controlled operating mechanism. It does not remove the need for workload tests. A skewed row-key pattern, inefficient request pattern, or poor client behavior can remain slow even after node count increases. Test representative keys and traffic, and use the service metrics to verify that added capacity addresses the observed bottleneck.

When reviewing a scale event, note its start and end time alongside the latency curve. This helps establish whether added nodes arrived before the workload recovered or after the peak had passed. Keep the workload and configuration details with the graph so the next event can be compared on the same basis. A short event can justify scheduled capacity changes even when autoscaling performs well for ordinary growth.

:::warning Common pitfalls
- **Sizing from CPU alone.** Storage per node can drive background work and latency. Review both CPU and storage recommendations.
- **Expecting nodes to eliminate an immediate burst.** Rebalancing takes time. Prepare for predictable peaks by adjusting the minimum in advance.
- **Setting an unlimited-feeling maximum.** The maximum is both a capacity ceiling and a cost boundary. Relate it to measured peak demand.
- **Ignoring time at the maximum.** A cluster pinned at its cap can remain overloaded. Review the cap when recommendations exceed it.
- **Assuming scale fixes every slow request.** Validate key distribution and request behavior after capacity changes.
:::

:::predict Bigtable latency spikes for eight minutes after each scheduled broadcast ends, but the autoscaler adds nodes only after the spike begins and balancing finishes near the end. Storage recommendation rises steadily while CPU returns to normal overnight. Which capacity change should the team test for the broadcast, and which signal must still guide routine scaling?
Test a planned increase to the minimum node count before the known broadcast window, then restore the routine floor when demand subsides. Continue tracking both storage and CPU recommendations because storage growth, not just event CPU, can require capacity. Autoscaling may help sustained daytime variation, but rebalancing makes it a delayed response to a short known burst.
:::

:::exam-lens Exam focus
- Explain how CPU and storage targets contribute independent node recommendations.
- Match autoscaling to sustained variable demand and plan ahead for short predictable bursts.
- Use minimum and maximum nodes as both performance and cost controls.
- Interpret provisioned count and recommendations when deciding whether to tune bounds.
:::

## Summary

- Bigtable autoscaling considers CPU and storage requirements.
- The highest node recommendation determines the needed cluster size within configured bounds.
- Rebalancing can delay the benefit of added nodes during short spikes.
- Minimum nodes preserve headroom; maximum nodes limit allowed capacity and spending.
- Measure latency, CPU, storage, and recommendations after tuning.
