---
id: awsdop-l-019
exam: aws-devops-pro
exam_version: DOP-C02
objective_ids:
- awsdop-3-2
lang: en
title: Select scaling signals that reflect business load
summary: Select scaling signals that reflect business load. Apply the business requirement to metric, capacity,
  and operational controls.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/as-scaling-target-tracking.html
  title: Target tracking scaling policies for Amazon EC2 Auto Scaling
  checked: '2026-12-13'
  expect:
  - automatically scales the capacity of your Auto Scaling group based on a target metric value
  - The metric must be a valid utilization metric
- url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/as-using-sqs-queue.html
  title: Scaling based on Amazon SQS
  checked: '2026-12-13'
  expect:
  - backlog per instance
  - acceptable latency value
- url: https://docs.aws.amazon.com/aws-certification/latest/devops-engineer-professional-02/devops-engineer-professional-02-domain3.html
  title: 'Content Domain 3: Resilient Cloud Solutions (AWS Certification)'
  checked: '2026-12-13'
  expect:
  - Implement solutions that are scalable to meet business requirements.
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
A ticketing service meets its CPU target but misses response-time objectives during a seasonal release. The platform team needs scaling signals that reflect actual work, with guardrails against noisy metrics and exhausted downstream dependencies.
:::

## What you need to know

### Start with the service objective
Scalability means serving changing demand while keeping the service inside agreed limits. The business requirement should be measurable: for example, keep checkout latency below its service objective while processing a launch surge. Instance count alone does not prove success. Pair capacity metrics with user-facing outcomes such as request latency, error rate, and completed transactions. A system can add instances successfully while a database connection limit or an external API remains saturated.

For each tier, identify the resource that becomes constrained first. A web tier may be CPU bound, while a worker tier may be limited by queue backlog or processing time. A database may need a different capacity plan from stateless application servers. Scaling the wrong tier can add cost without increasing completed work. Establish a baseline under representative load and observe how the candidate metric changes as capacity changes.

### Choose metrics that scale proportionally
EC2 Auto Scaling target tracking maintains a selected utilization or throughput target. Suitable metrics describe how busy each capacity unit is, or how much work each target handles. Average CPU can work when requests are distributed across instances. Application Load Balancer request count per target is useful when each target can process a predictable share. AWS documents that a custom metric should change proportionally with group size for target tracking to calculate capacity effectively.

Raw total demand is often a poor target tracking signal. Total requests may rise when new instances are added, so the metric does not fall as capacity increases. Queue depth has the same issue if interpreted alone. A queue can remain large while workers scale, even though the backlog per worker is improving. For asynchronous work, derive backlog per available worker or use a step policy whose thresholds explicitly account for queue depth and desired drain time.

Metric freshness affects reaction time. EC2 basic monitoring publishes many metrics at five-minute intervals; detailed monitoring provides one-minute intervals. Target tracking responds to observed data, so a delayed metric leaves a burst unaddressed longer. Custom metrics add flexibility but also add publication, dimensions, alarms, and operational ownership. Confirm that missing data, aggregation period, and statistic have the intended meaning before connecting a metric to a capacity action.

### Match the policy to workload behavior
Target tracking is a good fit when a stable average target represents useful capacity and the service can scale in and out safely. Step scaling is useful when different alarm bands should cause different capacity changes. Scheduled scaling handles known time patterns, such as a recurring batch window. Predictive scaling can forecast recurring patterns, but should be evaluated against historical behavior and paired with reactive capacity for unexpected peaks.

Scaling has delay. New instances need launch time, application initialization, and health checks before they serve traffic. Instance warmup prevents newly launched capacity from distorting aggregated metrics before it is ready. Scale-out should account for startup delay and queue or latency tolerance. Scale-in needs caution when requests are in flight or workers hold local state. Use graceful draining and ensure the minimum capacity supports baseline traffic and failure conditions.

Scaling bounds are business controls. Set minimum and maximum capacity based on the safe operating envelope, account quotas, database capacity, and budget. A maximum that is too low prevents the group from meeting demand. An unbounded maximum can overload downstream systems or exceed spending authorization. Scaling should be tested at the full dependency chain, not only against the compute tier.

## How it works in practice

### Worked signal review
The on-call team sees CPU at 38 percent while checkout p95 latency rises above its objective. First, compare request count per target, target health, database connection usage, and dependency latency over the same period. If requests per target rise as traffic rises, test target tracking on that per-target metric. If database connections are saturated, adding web instances may worsen the fault. The safe action may be a database limit change, a connection pool adjustment, or load shedding rather than more front-end capacity.

During a load test, record the time between crossing the metric threshold and healthy capacity joining service. Then measure whether the objective recovers before the error budget is exhausted. Repeat with scale-in to confirm that the policy removes capacity without terminating active work. Keep the workload model and alarms with the change record so a later operator can tell whether a policy regression came from code, traffic shape, or metric configuration.

## Comparison

| Signal or policy | Best fit | Watch point |
|---|---|---|
| CPU utilization target | Compute-bound, balanced requests | Can miss queue or database saturation |
| Requests per target | Web request load distributed across targets | Identify the correct target group |
| Queue backlog per worker | Asynchronous workloads | Include processing rate and message age |
| Scheduled capacity | Known recurring demand | Does not cover surprise peaks alone |

### Change-window checklist
Before enabling a new policy, confirm the metric namespace, dimensions, unit, period, and statistic. Verify that the alarm evaluates the intended population and that the scaling group uses the correct launch template and subnets. Check whether a capacity change affects licensing, connection pools, or per-node cache warming. Ensure there is an operational dashboard that shows both the scaling signal and user-visible service indicators.

Use a staged rollout. Begin with a test environment that receives representative synthetic traffic. If production is the only valid test, use a small controlled increase and an explicit rollback threshold. Keep the prior policy definition so the operator can restore it quickly. After rollout, inspect scale activities and correlate them with latency, errors, and completed work. If the policy fires but outcomes do not improve, pause capacity changes and inspect the bottleneck before raising the maximum. Scaling is a control loop, so an incorrectly chosen metric can repeatedly move the system in the wrong direction.


:::predict During a release surge, CPU stays near 38 percent while p95 latency rises and the database connection pool approaches its limit. Should the team increase the Auto Scaling group maximum?
Not yet. The evidence points to a possible database or connection bottleneck, and adding web instances could increase concurrent database demand. Compare requests per target, connection saturation, database latency, and completed transactions over the same interval. If the database is the constraint, address pooling or database capacity within its approved limits. Raise the compute maximum only after a representative test shows that additional healthy instances improve the service objective without exhausting dependencies.
:::
```oca-lab
{
  "id": "awsdop-019-scaling-branch",
  "type": "branch",
  "title": "Choose a scaling response",
  "start": "latency-signal",
  "nodes": {
    "latency-signal": {
      "prompt": "A ticket surge raises p95 latency, but CPU remains low and database connections approach their limit. What should the team inspect first?",
      "choices": [
        {
          "label": "Immediately increase the group maximum and add web instances.",
          "verdict": "avoid",
          "outcome": "More instances may increase demand on the saturated database.",
          "explain": "Capacity changes should address the measured bottleneck."
        },
        {
          "label": "Correlate per-target request load with database connections and latency.",
          "verdict": "best",
          "outcome": "The team checks whether compute or a downstream dependency limits service.",
          "explain": "Low CPU and saturated connections make indiscriminate scale-out risky.",
          "next": "capacity-action"
        }
      ]
    },
    "capacity-action": {
      "prompt": "Measurements show the database is saturated while each web target remains below its tested request capacity. What is the safer response?",
      "choices": [
        {
          "label": "Set an unbounded web capacity maximum to force latency down.",
          "verdict": "avoid",
          "outcome": "The dependency can receive more connections and fail further.",
          "explain": "Scaling bounds must protect downstream capacity and budget."
        },
        {
          "label": "Adjust the connection or database plan within approved limits, then remeasure the objective.",
          "verdict": "best",
          "outcome": "The response targets the constrained dependency and checks user-visible recovery.",
          "explain": "Scaling the web tier alone does not increase database capacity."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Scaling on total demand when the policy needs a per-capacity signal.
- Treating CPU as a universal proxy for user experience.
- Ignoring metric publication delay and instance warmup.
- Setting maximum capacity without checking quotas or dependencies.
- Scaling in without draining active work.
:::

:::exam-lens Exam focus
- Choose a metric that represents per-capacity utilization or throughput.
- Diagnose why added instances do not improve the business outcome.
- Compare reactive, scheduled, and forecast-based capacity decisions.
:::

## Summary

- Scaling signals should track the constrained resource and desired service outcome.
- Per-target or per-worker metrics often support better capacity decisions than total demand.
- Metric freshness, warmup, scaling bounds, and dependency limits shape the result.
- Verify scale-out and scale-in behavior under representative load.
