---
id: otca-l-022
exam: cncf-otca
exam_version: Current public CNCF OTCA curriculum, checked 2026-12-13
objective_ids:
- cncf-otca-3.3
lang: en
title: Scaling Collector capacity without breaking collection
summary: Scale stateless receivers, scrapers, and stateful components according to their different workload behavior.
origin: ai-draft
sources:
- url: https://opentelemetry.io/docs/collector/scaling/
  title: Scaling the Collector (OpenTelemetry)
  checked: '2026-12-13'
  expect:
  - otelcol_exporter_queue_size
  - Scaling stateless collectors and using load balancers
  - Scaling the Scrapers
  - Scaling Stateful Collectors
- url: https://opentelemetry.io/docs/collector/architecture/
  title: Collector architecture (OpenTelemetry)
  checked: '2026-12-13'
  expect:
  - pipelines
  - Running as a gateway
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
A retail platform sees telemetry volume triple during a seasonal promotion. The Collector gateway fleet reports growing exporter queues, while Prometheus scrape completion is approaching the configured interval. The operations lead needs to decide which tier to scale, whether more replicas will help, and how to keep scraping and trace processing correct.
:::

## What you need to know

### Scale the constrained part of the path

The Collector can receive, process, and export traces, metrics, and logs, but those signals do not always have the same workload shape. A stateless OTLP receiver tier may scale well by adding replicas and distributing incoming traffic. A scraping receiver actively polls targets, so duplicate replicas with identical targets may perform duplicate work. A stateful processor, such as tail sampling, retains information across incoming data and needs coordination before replicas are added.

Start with evidence. Identify the signal and component under pressure, then compare volume, CPU, memory, queue behavior, scrape duration, and backend health. A queue can grow because Collector workers are insufficient, the backend is slow, or the network path is saturated. Add replicas only when the constrained tier can use more capacity.

The scaling documentation describes `otelcol_exporter_queue_size` and `otelcol_exporter_queue_capacity` as useful indicators. A queue approaching capacity means export is not keeping up with receipt. The guide suggests considering scale-up around 60 to 70 percent of capacity and scaling down only when utilization remains low, while keeping a resilient minimum. Treat these as guidance, not universal thresholds. Workload, queue settings, memory limits, and recovery objectives determine safe triggers.

The `memory_limiter` processor can refuse data when memory pressure reaches its configured boundary. The Collector exposes refusal metrics, including signal-specific variants such as `otelcol_processor_refused_spans`. Frequent refusals indicate that the pipeline is under pressure, but the response should include memory and workload analysis. Scale-up may help a horizontally scalable pipeline; correcting an oversized batch, leak, or excessive input may be necessary first.

### Stateless receivers and load balancing

Most Collector components are stateless for scaling purposes. A common pattern is multiple Collector replicas behind a load balancer. This distributes new traffic and provides an opportunity to route around an unhealthy instance. It does not make every processor or receiver safe to replicate. The configuration and data semantics still matter.

For OTLP over gRPC, connections can remain open for a long time. A Layer 4 load balancer may select one backend for the connection and leave it there. Adding replicas then may not spread an existing client's traffic. The scaling guide recommends a gRPC-aware Layer 7 load balancer for this common case. Verify actual distribution with backend-level traffic and latency observations rather than assuming that replica count implies balanced load.

A central tier can be separated by signal or function. A stateless log receiver cluster can scale independently from traces. Split tiers when workload or failure needs justify extra endpoints and ownership.

### Scrapers require sharding

Prometheus receivers scrape configured targets. If every replica loads the same target list, each replica may scrape all targets. This duplicates work and can produce out-of-order samples or excess load on monitored systems. To scale scraping, partition targets so each scraper owns a distinct subset, or use a target allocation mechanism supported by the deployment.

Shards can use separate configurations, such as one namespace or label set per Collector. This requires updating partitions as targets change. The OpenTelemetry Operator can deploy a Target Allocator to distribute targets. Verify intended scraper ownership and assignment after replica changes.

Scrape duration gives another signal. If the time needed to scrape all assigned targets often gets close to the scrape interval, collection is at risk of falling behind. Add scraper capacity by redistributing targets, not by cloning identical full target lists. Check target discovery, scrape errors, and sample freshness after each change.

### Stateful processors need a design first

Some components hold state that is meaningful to correctness. Tail sampling, for example, needs spans from a trace to make a decision about that trace. Sending related spans to arbitrary Collector replicas can split the decision context. A stateful tier may need consistent routing, state distribution, or another architecture that preserves the required grouping. Increasing replicas alone does not solve the data affinity problem.

Before scaling a stateful processor, identify its state, lifetime, and routing key. Determine data assignment during rollout and how the component behaves when an instance fails. If the design cannot preserve state or routing, choose another processing boundary.

| Workload | Scaling approach | Key check |
|---|---|---|
| Stateless OTLP receiver | Add replicas and distribute traffic | Connections actually reach multiple healthy replicas |
| Prometheus scraper | Shard targets or allocate them dynamically | No accidental duplicate scraping |
| Tail sampling or other stateful processing | Design routing and state behavior first | Related data reaches the required state owner |
| Slow exporter or backend | Diagnose the downstream bottleneck | More Collectors will not overload the backend |

## How it works in practice

The retail team inspects queue size and capacity, enqueue failures, refused spans, send failures, backend latency, and scrape duration. The queue is near its limit, but send failures are rising and the backend reports ingestion delays. This points downstream, so the team avoids doubling the fleet and pushing more requests at an unhealthy backend.

They compare rates over the same time window. Let the queue capacity be 20,000 items and the sustained queue size be 13,000. The utilization is 13,000 divided by 20,000, or 65 percent. This is a reason to investigate and consider scaling, not proof that Collector CPU is the bottleneck. They check whether all gateway replicas show the same queue trend. If only one replica is high, traffic distribution or a slow connection may be responsible. If all rise together, the exporter or backend is a stronger suspect.

Next, the team checks Prometheus scrape duration by shard. Two shards finish near the configured interval, while other shards finish comfortably earlier. They move a subset of targets from the busy shards and validate sample freshness. If they instead add identical replicas without sharding, each replica would poll the same endpoints and add load without increasing unique target coverage.

For the OTLP gateway tier, the team adds capacity after confirming backend recovery and balanced gRPC traffic. They increase replicas gradually and observe per-instance requests, queue depth, memory, and export latency. A canary tests the route before expansion. They retain failure capacity and avoid scaling down on a short quiet interval.

The change record captures the symptom, tier, replica count, target assignment, backend health, and rollback condition. Future seasonal comparisons can then relate traffic to queue and scrape behavior.

### Interpreting a rising queue

Consider two possible observations. In the first, the Collector queue grows, Collector CPU is high, exporters are not reporting permanent send failures, and the backend is healthy. More stateless Collector capacity or exporter workers may improve throughput, subject to tested memory and backend limits. In the second, the queue grows while backend send failures rise and backend ingestion latency increases. More Collector workers may increase pressure on the backend. The first action is to investigate and restore downstream capacity or reduce the incoming load safely.

Queue growth should also be interpreted with memory. Increasing queue capacity may absorb a short delay, but queued data consumes resources and does not fix a sustained rate mismatch. A larger queue only postpones rejection when input persistently exceeds export. Set thresholds and capacity with expected bursts and loss policy in mind.

### Capacity incident: isolate the saturated stage

A regional ticketing service reports that trace search is several minutes behind during the morning shift. The service owners report normal request latency, while the Collector dashboard shows exporter queue occupancy rising from 18 percent to 91 percent over twelve minutes. Receiver accepted-span counts remain close to the prior hour, processor error counts are zero, and the backend status page reports no broad incident. Three explanations remain plausible: a sudden traffic increase, a slow network path from the Collector, or an exporter destination that is throttling writes.

The operator compares the same five-minute intervals across three gateway instances. Incoming spans per second changed by less than four percent. Two instances show stable queues and the third has both increasing send latency and repeated retryable response errors. This weakens the traffic-volume explanation. A network probe from that host resolves the expected destination and completes a connection, which rules out a basic DNS or port failure but does not prove that the backend accepts writes. The exporter logs show the destination response and retry delay, while receiver and processor counters continue to advance.

The team checks the deployment diff and finds no endpoint or credential change. Backend operators confirm a temporary write throttling event for that tenant. The resolution is to preserve the bounded retry behavior, coordinate the tenant limit correction, and monitor queue slope and dropped spans. The operator does not scale every Collector: adding replicas would not fix a shared destination limit and could increase offered load. After the limit is corrected, send latency falls, the queue drains, and fresh traces become searchable. The incident record includes the stable ingress rate, isolated instance, backend response, and recovery evidence. This evidence-based conclusion distinguishes a constrained destination from insufficient receiver capacity.

:::predict A queue rises on one gateway while ingress remains flat and peer gateways are stable. What evidence should decide whether to add Collector replicas or investigate the destination?
Compare exporter response and send-latency evidence with queue slope and receiver rate. A shared destination throttle will not be corrected by adding replicas; stable ingress and isolated exporter failures point downstream.
:::

:::warning Common pitfalls
- **Scaling every receiver identically.** Separate stateless push ingestion from scrape jobs and stateful processing.
- **Cloning a Prometheus target list.** Shard targets or allocate them so each endpoint has intentional ownership.
- **Trusting a replica count.** Check actual per-replica traffic, especially with long-lived gRPC connections.
- **Adding workers during backend saturation.** Diagnose backend and network limits before increasing export pressure.
- **Treating a larger queue as a permanent fix.** A queue handles a bounded delay, not a sustained capacity deficit.
- **Scaling down after a short quiet period.** Use sustained observations and preserve the minimum capacity needed for resilience.
:::

:::exam-lens Exam focus
- Decide whether the bottleneck is Collector compute, scraping, exporter throughput, network, or backend capacity.
- Choose horizontal replicas for a stateless tier when traffic can be distributed effectively.
- Explain why scraper targets must be sharded and stateful processing needs routing or coordination.
- Interpret queue and refusal metrics as evidence, then identify what additional checks are required.
:::

## Summary

- Scale the constrained component, not automatically the whole Collector deployment.
- Stateless receivers commonly use replicas and a protocol-aware load balancer.
- Scrapers need distinct target assignments to avoid duplicate work.
- Stateful processors require a plan for data affinity and state behavior.
- Rising queues can indicate Collector limits or downstream trouble, so inspect the complete path.
