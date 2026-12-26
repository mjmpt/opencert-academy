---
id: pcd-l-1.1d
exam: gcp-pcd
exam_version: "English exam guide PDF, no version number or date printed"
objective_ids: [gcp-pcd-1.1]
lang: en
title: "Set capacity limits without starving application requests"
summary: "Estimate Cloud Run capacity from concurrency, resource needs, downstream limits, and cost before a traffic increase."
origin: ai-draft
sources:
  - url: https://cloud.google.com/run/docs/about-instance-autoscaling
    title: "About instance autoscaling for Cloud Run services"
    checked: 2026-12-19
    expect: ["maximum number of instances", "maximum concurrent requests"]
  - url: https://cloud.google.com/run/docs/configuring/max-instances
    title: "Set maximum instances for services"
    checked: 2026-12-19
    expect: ["maximum number of instances", "limit the scaling"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A regional pharmacy has a Cloud Run API that reads customer and prescription data from a managed database. A marketing campaign is expected to triple requests for two hours. The application team can raise the service maximum, but the database connection pool is already near capacity during the evening peak. The change owner must estimate a safe limit, preserve response time, and avoid paying for excess idle capacity.
:::

## What you need to know

### Capacity is a chain, not a single instance count

The serving path includes the request handler, network, caches, database connections, and any external APIs. Adding application instances only increases the capacity of the application tier. It can overload a dependency that has a lower connection or request limit. Start by measuring where requests wait and which resource reaches its saturation point first.

Cloud Run services scale instances to handle demand. You can set minimum and maximum instance counts, and configure concurrency per instance. A maximum limits how far a service can scale. This helps control cost and protects backing services, but it can also leave requests queued or delayed when the cap is too low. The cap is therefore a safety control, not a guarantee of application capacity.

Estimate service throughput from representative load tests. If an instance safely handles 20 requests per second at the required latency, and the maximum is 30 instances, the nominal application capacity is 600 requests per second. This estimate is useful only if requests have similar cost and all downstream services can sustain the same rate. For mixed endpoints, load test the expensive path separately.

### Concurrency and CPU allocation affect behavior

Concurrency controls how many requests can be handled in parallel by one instance. Higher concurrency may improve utilization for I/O-bound code, but it can increase memory use, contention, and tail latency. CPU-heavy operations may perform better with fewer simultaneous requests per instance. Measure a representative payload and request mix before changing concurrency.

Cloud Run autoscaling uses signals such as average CPU utilization and request concurrency. It does not scale based on memory utilization. A memory leak or large working set therefore needs an explicit memory limit and operational monitoring. If your application uses CPU outside request processing, select the appropriate billing and minimum-instance settings so that background work receives CPU as expected.

The maximum instance setting is especially useful when a downstream system has a fixed connection budget. Calculate the worst-case number of database connections from instances multiplied by the per-instance pool size. Include rollout overlap, background work, migrations, and other clients. If that total exceeds the database budget, lower the instance cap, reduce pool sizes, or add a controlled queue.

### Cost and resilience pull in different directions

Minimum instances can reduce startup delay by keeping capacity available, but they incur ongoing cost. A low maximum may save money during a burst but create request latency or errors. Choose a service level and cost budget, then test whether the configuration meets both under expected traffic and failure conditions.

Set alerts for request latency, error rate, instance count, and dependency saturation. A service that hits its maximum instance count may be healthy if traffic is within the planned envelope. It is a warning if latency rises and the queue grows. Pair utilization signals with user-facing outcomes so operators can distinguish efficient high use from overload.

| Control | Helps with | Main tradeoff |
|---|---|---|
| Maximum instances | Limits cost and protects dependencies | Can cap throughput below demand |
| Minimum instances | Keeps warm capacity for lower startup latency | Costs more while demand is low |
| Request concurrency | Uses each instance more or less aggressively | Can increase contention and tail latency |
| Connection pool size | Bounds dependency connections per instance | Too small queues work, too large overloads the database |
| Queue or buffer | Absorbs temporary bursts | Adds delay and requires retry and idempotency design |

## How it works in practice

The team gathers request rate, latency percentiles, CPU, memory, instance count, database connection use, and error rates. They run a load test using the campaign's expected endpoint mix. The test begins with a known safe configuration. The team increases concurrency and instance limits one variable at a time, then checks whether the database or application becomes the bottleneck.

Suppose a Cloud Run instance's pool allows 12 database connections and the database reserves 360 connections for this API. A conservative upper bound is 30 instances before considering deployment overlap or other clients. If other applications use 120 connections and the service needs headroom, the API cap must be lower. A max of 20 instances would allow at most 240 connections from this pool.

```sh
gcloud run services update pharmacy-api \
  --region=us-central1 \
  --max=20 \
  --concurrency=40
```

The command illustrates the relevant service controls. The selected values must come from the team's tests and connection budget. The change owner also verifies minimum instances, CPU and memory settings, request timeout, and the database pool configuration. A maximum instance count does not resize the database or guarantee that requests will complete within the desired latency.

Before campaign traffic begins, the team tests with a production-like request rate and observes downstream usage. During the campaign, an operator checks whether the service is approaching its cap and whether latency or error rates are changing. If the cap is reached, the team can pause the campaign, use a queue for noninteractive work, or make a reviewed capacity change. It should not raise the cap blindly when the database is the constrained component.

:::warning Common pitfalls
- **Scaling only the web tier.** Check database, cache, and API capacity before raising instance limits.
- **Multiplying averages and calling it a guarantee.** Use representative load tests and keep headroom for variance.
- **Setting high concurrency for CPU-heavy handlers.** Measure latency and memory under the real request mix.
- **Ignoring deployment overlap.** Include old and new revisions and other clients in connection estimates.
- **Assuming the cap prevents every cost spike.** Review minimum instances, request volume, and billing behavior too.
- **Using instance count as the only health signal.** Pair it with latency, errors, and dependency saturation.
:::

:::exam-lens Exam focus
- Explain how maximum instances can limit cost and protect downstream services.
- Estimate dependency connections from instance and pool limits.
- Distinguish concurrency tuning from horizontal scaling.
- Select minimum and maximum instances based on latency, demand, and cost.
- Identify when a queue or workload split is safer than raising service capacity.
:::

:::predict The incident ticket reports: A Cloud Run service begins returning timeouts during a partner import. Instance count reaches the configured maximum, CPU is moderate, and the partner API dashboard shows a growing queue. Which evidence-led interpretation and next administrative action best separates the competing causes while limiting operational risk?
The growing partner queue and moderate CPU suggest requests may be waiting on network I/O, so simply raising the instance maximum could overload the partner further. Compare request duration, concurrency, pending requests, and partner response time, verify partner quotas, then test import isolation or lower parallelism before changing capacity.
:::

```oca-lab
{
  "id": "gcppcd-capacity-branch",
  "type": "branch",
  "title": "Choose an administrative response: capacity",
  "prompt": "An import service is at its maximum instance count with moderate CPU. Partner response time and queued requests both rose. Select an evidence-led capacity response.",
  "start": "triage",
  "nodes": {
    "triage": {
      "prompt": "What evidence should be compared before raising the maximum?",
      "choices": [
        {
          "label": "Raise the maximum immediately because CPU is below 100 percent.",
          "verdict": "avoid",
          "outcome": "More instances could send more requests to the quota-limited partner without relieving its queue.",
          "explain": "CPU alone misses I/O waits and may increase pressure on the already slow partner."
        },
        {
          "label": "Align request duration, concurrency, pending requests, partner latency, and partner quota over the same interval.",
          "next": "action",
          "verdict": "best",
          "outcome": "The aligned timeline shows whether instances are occupied while the partner is slow or quota-limited.",
          "explain": "This distinguishes compute limits from occupied concurrency and downstream throttling."
        }
      ]
    },
    "action": {
      "prompt": "The partner confirms a strict request quota. What change best protects interactive traffic?",
      "choices": [
        {
          "label": "Raise concurrency and retries together to drain the queue faster.",
          "verdict": "avoid",
          "outcome": "Increasing concurrency and retries sends more parallel and repeated calls to the partner, worsening the confirmed quota constraint.",
          "explain": "More parallel calls and retries can overload the constrained dependency."
        },
        {
          "label": "Bound import parallelism or isolate its workload, then test latency and queue behavior within the quota.",
          "verdict": "best",
          "outcome": "A bounded import leaves concurrency available for interactive traffic and keeps calls within the partner quota.",
          "explain": "The dependency is the limiting resource, so adding callers would amplify contention."
        }
      ]
    }
  }
}
```

## Case evidence and resolution

Maximum instances can constrain downstream pressure, but the same symptom can arise from slow requests occupying concurrency slots. The operator compares request duration, concurrency, pending requests, instance count, CPU, and partner response time over the same window. Moderate CPU does not rule out saturation when workers wait on network I/O. Increasing the maximum could improve service capacity, yet it may also send more simultaneous calls to a partner already showing a queue.

The immediate decision is to protect both customer traffic and the dependency. The team checks whether import requests share the same service and resource limits as interactive traffic, then considers isolating the import path or lowering its parallelism. It verifies partner quotas before increasing capacity. A controlled test changes concurrency or maximum instances independently and compares queue depth, latency, and error rate. The operator retains a rollback point and documents the partner limit as a capacity-chain constraint. A scale setting is not a substitute for understanding the slowest dependency.

## Summary

- Application capacity is bounded by the weakest dependency in the request path.
- Cloud Run maximum instances provide a useful cap but may limit throughput.
- Concurrency, CPU, memory, and connection pools must be tested together.
- Include rollout overlap and other clients in dependency budgets.
- Monitor user latency and dependency health before and during a traffic increase.
