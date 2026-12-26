---
id: cnpe-l-004
exam: cnpe
objective_ids:
- cnpe-1.2
lang: en
title: Trace platform cost to workloads
summary: Build a defensible cost view by joining billing, Kubernetes inventory, and ownership data.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/configuration/manage-resources-containers/
  title: Resource Management for Pods and Containers (Kubernetes)
  checked: '2026-12-13'
  expect:
  - The kube-scheduler uses this information to decide which node to place the Pod on
- url: https://kubernetes.io/docs/concepts/cluster-administration/node-autoscaling/
  title: Node Autoscaling
  checked: '2026-12-13'
  expect:
  - Node Autoscaling
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Current CNCF CNPE curriculum, unversioned
---

:::brief Scenario
A regional online retailer sees its monthly Kubernetes bill rise after a product launch. Finance has a cloud invoice, while the platform team has namespace usage charts. Neither view identifies which service owners should review the increase. The platform engineer must build a cost view that supports a careful right-sizing proposal without confusing allocated capacity with actual consumption.
:::

## What you need to know

### Cost has several layers

Cloud infrastructure charges usually accrue against underlying resources such as nodes, disks, load balancers, and network transfer. Kubernetes objects organize workloads, but a namespace is not necessarily a billing boundary. A cost report must connect infrastructure charges to the workloads that consume capacity. This is an allocation model. Its assumptions should be visible to finance and service owners.

Start with the invoice or provider cost export as the financial source of truth. Then obtain cluster inventory and time-series resource data. The invoice answers what was charged. Metrics answer when resources were used. Kubernetes requests describe what capacity the scheduler reserves for placement. These measures are related, but they are not interchangeable. An idle pod with a large request can consume allocated capacity and block other scheduling even when its CPU usage stays low.

### Requests, limits, and utilization

The scheduler uses requests when deciding whether a Pod fits on a node. A limit is enforced by the kubelet and runtime. CPU limits can throttle a container. Memory above its limit can result in an out-of-memory termination under pressure. Requests influence placement and resource accounting; they do not prove that the application continuously consumes that amount.

An allocation report can divide node cost among namespaces by their share of requested CPU and memory. Another method uses observed usage. Request-based allocation makes reserved capacity visible, while usage-based allocation may reward teams whose requests are inaccurate. Neither method alone captures every shared cost. Control-plane charges, shared gateways, observability, and idle capacity need an explicit rule, such as proportional allocation or a centrally owned overhead line.

### Build trustworthy attribution

Use stable labels for team, service, and environment, and verify that controllers propagate them to Pods. Map those labels to a maintained ownership catalog. Avoid inferring ownership from names because names change and may be reused. Record missing or invalid owners as an exception rather than silently assigning them to a random team.

For a monthly review, keep the time window, currency, cluster, and allocation formula consistent. Daily averages can hide short peaks that require expensive capacity. Compare both total spend and unit measures such as cost per thousand requests or per successful batch. A rising total can be healthy when traffic rises faster. Unit cost can expose inefficiency while demand remains flat.

| Measure | What it answers | Limitation |
|---|---|---|
| Provider invoice | What was charged | Usually lacks workload ownership |
| Resource request | What capacity is reserved for placement | Can be far above observed use |
| Runtime usage | What workloads consumed during a window | Does not include idle reserved capacity |
| Unit cost | Whether cost tracks useful output | Requires a reliable output measure |

## How it works in practice

The engineer exports daily costs by cluster and resource, then joins them to Kubernetes metrics by node and time. A simplified allocation worksheet might contain:

```text
cluster,node,namespace,team,cpu_request,memory_request,cpu_usage,cost
prod-a,node-7,checkout,payments,2,4Gi,0.35,18.40
prod-a,node-7,catalog,commerce,1,2Gi,0.72,9.20
```

The example is illustrative, not a billing format. The team documents whether `cost` is assigned by request share, usage share, or another agreed method. It then groups by team and compares this month with the prior period. A sudden change is traced back to node count, instance type, storage, and workload scheduling before any recommendation is made.

Suppose the payments namespace has 2 CPU requested and average usage of 0.35 CPU. That gap is a review signal, not an instruction to set the request to 0.35. The team checks peak windows, startup behavior, throttling, memory, and pending Pods. It proposes a smaller request in staging, observes representative load, and checks whether scheduling improves without latency or restart regressions. Cost is recalculated only after the change has stable evidence.

Keep the report reproducible. Store the query, metric window, label mapping version, and allocation rules with the monthly result. If a team label is missing, publish the amount in an unallocated bucket and open an ownership ticket. Do not edit historical records to make current labels appear retroactively accurate unless the mapping change is documented.

### Worked case: explain a monthly cost increase

The retailer's cost review finds that the production cluster charge rose from $24,000 to $27,600. The total alone cannot identify the cause. The analyst first fixes the comparison window to the same calendar days and currency, then separates compute, storage, network, and shared service charges. This avoids assigning a load balancer or persistent disk to a namespace merely because it happened to serve that namespace during one sample.

For compute, the team chooses request share as the primary allocation measure because its question is who reserved node capacity. During the representative period, checkout has 120 vCPU-hours of requested capacity and catalog has 60 vCPU-hours. If the attributable node pool cost is $18,000, checkout receives two thirds, or $12,000, and catalog receives one third, or $6,000. These are allocations under the team's published rule. They are not claims about exact marginal cloud charges. The analyst also calculates observed CPU usage share in a separate column. If checkout used only 18 vCPU-hours while catalog used 48, the difference between reserved and used share makes the right-sizing conversation concrete without silently changing the financial method.

The cost export is grouped by node pool and day, then reconciled to the invoice total before allocation. When a node is replaced during the month, its old and new identifiers remain separate rows with valid time intervals. A join that uses only today's node list could otherwise drop part of the month's cost. The analyst checks for unmatched node IDs, duplicate ownership records, and workloads whose labels changed during the period. Each should either be corrected from an authoritative history or left in a visible exception bucket.

Shared costs are handled in a second pass. The team lists cluster management, ingress, monitoring, and idle capacity separately. It chooses whether each item stays centrally owned or is distributed by an explicit driver such as request share. The driver must match the cost being allocated: network cost should not automatically be assigned by CPU request if network usage is measured and material. A policy can use different drivers for different cost types, but every change needs a documented effective date so month-to-month comparisons remain interpretable.

Finally, the analyst validates the model by summing allocated amounts plus central overhead and comparing them with the reconciled invoice. The result should equal the source total within known rounding and excluded-charge rules. The owner report includes both dollars and a unit measure, such as dollars per thousand successful orders. If total spend rises while unit cost falls, the launch may have increased demand efficiently. If both rise, the service owner can investigate infrastructure growth and application behavior separately. The review produces a measured question and an owner, rather than a blanket request to lower every resource request.

### Diagnostic follow-up: reconcile allocation with the invoice

The report's allocated total is $27,600, but the reconciled invoice is $28,100. Do not distribute the difference silently across namespaces. First check whether the windows, currency, excluded charges, and shared-cost rules match. Then inspect unmatched node identifiers, storage and network charges, and costs whose ownership mapping changed during the period. Put unresolved amounts in a visible central or unallocated bucket and open an ownership ticket. Correct the model only from an authoritative history and record the effective date.

A team also reports that its request-share allocation increased while its actual CPU use remained steady. That is not necessarily a billing error: request share answers who reserved capacity, while usage share answers who consumed measured CPU. Keep the two measures separately labeled and explain which financial question each one supports. Before proposing a workload change, inspect peak windows, memory, throttling, pending Pods, and service indicators. A lower request may change placement or autoscaler behavior and should be tested under representative load.

:::predict The allocated worksheet is $500 below the reconciled invoice total. What should be checked before assigning the difference to teams, and how should unresolved charges appear in the report?
Check matching time windows, currency, excluded charges, shared-cost rules, node IDs, and ownership mappings. Keep unresolved amounts in a visible central or unallocated bucket until authoritative ownership evidence is available; do not spread the difference silently.
:::

:::warning Common pitfalls
- Treating invoice totals as workload costs. Add a documented allocation method.
- Calling requests actual usage. Display both values and their time windows.
- Ignoring shared infrastructure. Show overhead separately or explain how it is allocated.
- Using mutable names as ownership keys. Prefer controlled labels and a catalog.
- Reducing requests from averages alone. Inspect peaks and scheduling events first.
:::

:::exam-lens Exam focus
- Distinguish billed cost, allocated capacity, and observed resource use.
- Explain why requests affect scheduling and cost attribution.
- Identify metadata needed to assign costs to service owners.
- Choose unit measures that connect spend with platform output.
:::

## Summary

- Invoices establish charges; workload data supports allocation.
- Requests reserve scheduling capacity but do not equal consumption.
- Labels and an ownership catalog make attribution auditable.
- Shared and idle capacity need an explicit cost treatment.
- A right-sizing proposal needs peak and reliability evidence.
