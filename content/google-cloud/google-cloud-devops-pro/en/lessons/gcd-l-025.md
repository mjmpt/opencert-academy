---
id: gcd-l-025
exam: google-cloud-devops-pro
exam_version: Exam guide live November 23, 2026
objective_ids:
- gcd-3.2
lang: en
title: Capacity as a service lifecycle decision
summary: Capacity as a service lifecycle decision. Apply the operational controls through evidence, bounded changes,
  and measured feedback.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/run/docs/about-instance-autoscaling
  title: About instance autoscaling in Cloud Run services
  checked: '2026-12-13'
  expect:
  - Cloud Run autoscaling adjusts the number of container instances
  - custom CPU and concurrency targets
  - maximum instances limit is a limit for each revision
- url: https://docs.cloud.google.com/run/docs/configuring/min-instances
  title: Set minimum instances for services
  checked: '2026-12-13'
  expect:
  - minimum number of container instances
  - service-level minimum instances
  - best-effort target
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
A ticket review at a regional ticketing company finds that its order API has predictable weekday peaks, a nightly quiet period, and frequent cold-start complaints after long idle windows. The service owner wants to reduce latency without paying for a permanently oversized fleet. The team must connect lifecycle signals to capacity settings and define how it will know whether the change helped.
:::

## What you need to know

### Capacity follows a lifecycle
Capacity is the ability to serve demand at an acceptable latency and error rate. It includes compute, concurrency, downstream connection pools, quotas, and the time needed to become ready. A service can have spare CPU and still be capacity constrained if its database connection pool is exhausted or each request holds a worker for too long. Capacity work therefore starts with the user-facing service level indicators (SLIs), such as successful request ratio and latency, then examines the resource that limits them.

The lifecycle begins before launch. A team estimates ordinary and peak demand, validates assumptions with load tests, and chooses a safe initial operating envelope. During operation, it observes actual demand and failure modes. It then changes configuration or architecture, measures the effect, and records the result for the next planning cycle. This feedback loop is continuous improvement: an autoscaler is one control in the loop, not a substitute for review. A queue that grows while CPU remains low may need a concurrency or downstream design change rather than more CPU.

### Cloud Run scaling controls
Cloud Run adjusts container instances for a service revision using incoming work and CPU utilization. Its autoscaling combines metrics-based and on-demand mechanisms. CPU and request concurrency are scaling drivers, and operators can tune target thresholds and minimum and maximum instance limits. Scaling from zero is driven by on-demand scaling. A sudden burst may still meet a short period where no instance is available, so autoscaling is not a latency guarantee.

Minimum instances address readiness and cold-start behavior. They keep a configured floor warm, but they are a best-effort target and can be restarted. Service-level minimum instances apply to the service and can be changed without creating a revision. Revision-level minimums are attached to a revision. When traffic is split, service-level minimum capacity is apportioned across serving revisions. Tagged revisions with revision-level minimums can remain active even without ordinary traffic, so clean up temporary tags and account for their idle capacity.

A maximum is a guardrail, not a reservation. It limits a revision's instance count, and a service with several revisions can use more instances in aggregate because the bound applies per revision. A low maximum can protect a database from connection storms but can also create request failures when traffic exceeds the cap. A high maximum does not guarantee that all instances can start immediately. Choose the bound using both service demand and downstream limits.

### Feedback and signals
Use a combination of demand, saturation, and outcome signals. Request rate describes arrivals; concurrency shows work in flight; CPU and memory show resource pressure; latency and errors show user impact. For a service with a queue or database, include queue age, connection use, and dependency errors. A rising request rate alone does not prove that more instances are needed. A rising latency with low CPU can point to blocking I/O or a saturated dependency.

Set an SLO around the user-visible outcome, then treat an error budget as a decision input for release pace and reliability work. If the service is consuming budget quickly, pause risky changes and investigate. If it is healthy but cold starts dominate a small set of requests, test a modest minimum instance count and measure latency and idle instance behavior. Make one controlled change at a time so the team can attribute the result.

Capacity review also includes demand forecasts and lifecycle events. A holiday sale, a backfill, a planned migration, or a new customer can shift the load shape. Before a known event, load test the expected request mix and check quotas, database capacity, and maximum instance settings. After the event, compare predicted and actual demand. Keep a record of assumptions, the observed peak, and any saturation point. This turns the next estimate into evidence rather than guesswork.

### Comparison

| Control | What it changes | Useful when | Limitation to check |
|---|---|---|---|
| Minimum instances | Warm serving capacity | Startup latency matters | Best effort, has idle cost |
| Maximum instances | Upper instance bound per revision | Protecting a dependency | Can cap service throughput |
| Concurrency target | Work assigned per instance | Requests are lightweight or costly | Bad target can overload app or waste capacity |
| CPU target | Average CPU pressure used for scaling | CPU is a meaningful bottleneck | Does not reveal a slow dependency |

## How it works in practice

The ticketing service receives 80 requests per second at a typical weekday peak. During a load test, request latency rises while CPU remains moderate and each instance reports high in-flight request concurrency. The team first checks database connection use and confirms it remains below its tested limit. It then evaluates whether a lower concurrency target would add instances sooner. It avoids raising the maximum until the database owner confirms connection headroom.

For a service that needs a warm floor, an operator can configure service-level minimum instances. The exact deployment command should follow the selected gcloud release and the team’s release process; the console exposes the service scaling setting. A safe change record states the current value, proposed value, expected latency effect, cost observation, and rollback condition. The documented CLI form for a service-level minimum is:

```sh
gcloud run services update checkout-api --min 2
```

The team runs a canary load test, watches request latency, instance count, concurrency, and database connections, then compares results with the baseline. It tests a quiet period too. If the warm floor does not improve the tail latency that matters, it reverts the setting. If the floor improves readiness but leaves dependency latency unchanged, it records that distinction and addresses the dependency separately.

For a GKE workload, the team can use a HorizontalPodAutoscaler (HPA) for replicas. HPA can use resource metrics such as CPU or memory, or custom and external metrics. HPA does not add cluster nodes. If newly requested Pods remain pending because nodes lack room, the team must review node capacity and cluster autoscaling separately. Pod requests matter because utilization targets are interpreted in relation to declared resource requests. Missing or unrealistic requests can make a scaling signal misleading.

A useful review packet includes a graph of the SLI, the saturation signal, the workload configuration, the tested load profile, and the downstream limit. It states the expected direction of change and a threshold that triggers reversal. For example, the team might stop a trial if database connection use crosses its approved ceiling or the error ratio rises above the SLO guardrail. After the change, compare equal time windows and similar traffic conditions. Do not claim success from a lower average latency if the worst user requests or errors became worse.

:::warning Common pitfalls
- **Treating a minimum as guaranteed uptime capacity.** It is a best-effort warm target. Keep health checks and redundancy appropriate to the service.
- **Increasing the maximum without checking dependencies.** More instances can amplify database or API pressure. Validate downstream limits first.
- **Using CPU as the only signal.** Include concurrency, queue age, latency, errors, and dependency saturation where relevant.
- **Confusing Pod and node scaling.** HPA changes workload replicas. Cluster autoscaling addresses node pools in Standard clusters.
- **Leaving test revision tags active.** Review tags and revision-level minimums after experiments to avoid unintended active capacity.
:::

:::exam-lens Exam focus
- Distinguish warm minimum capacity from a maximum safety bound.
- Select scaling signals that represent the actual bottleneck.
- Explain why autoscaling does not remove the need to test quotas and dependencies.
- Separate GKE Pod replica scaling from cluster node scaling.
- Use observed service outcomes to feed the next capacity decision.
:::

:::predict After a Cloud Run minimum-instance change, p95 latency improves at morning peak but cost rises overnight; request volume is unchanged and cold-start complaints fall. Should the owner revert immediately based only on the cost increase?
No. Compare the full service objective, cold-start frequency, instance utilization, and cost over representative peak and idle periods. The cost rise is real, but the improved latency and reduced cold starts are also measured outcomes. Confirm whether the selected minimum is needed for the agreed response target, then tune it against a documented cost and latency tradeoff. A coincident traffic explanation is weakened by unchanged request volume.
:::

## Summary

- Capacity planning begins with user outcomes and the constrained resource.
- Cloud Run scales revisions using demand signals and configurable bounds.
- Minimum instances can reduce startup latency but remain best effort.
- GKE HPA changes Pods, while cluster autoscaling manages nodes.
- Measure the result against a baseline and record the next improvement.
