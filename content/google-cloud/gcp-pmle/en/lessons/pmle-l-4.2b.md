---
id: pmle-l-4.2b
exam: gcp-pmle
exam_version: "Professional Machine Learning Engineer exam guide with Gemini Enterprise Agent Platform"
objective_ids: [pmle-4.2]
lang: en
title: "Configuring inference compute: machine types, accelerators and co hosting"
summary: "Larger machines can lower total serving cost. Unit cost at target latency decides shapes. Accelerator value is workload specific. Headroom policy protects peak behaviour. Co hosting trades isolation for utilisation."
origin: ai-draft
sources:
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/machine-learning/predictions/configure-compute
    title: "Configure compute resources for inference (Gemini platform)"
    checked: 2026-12-10
    expect: ["Configure compute resources for inference"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/machine-learning/predictions/deploy-model-api
    title: "Deploy a model by using the gcloud CLI (Gemini Enterprise Agent Platform)"
    checked: 2026-12-10
    expect: ["Deploy a model by using the gcloud CLI"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/machine-learning/predictions/use-tpu
    title: "Deploy a model to Cloud TPU VMs (Gemini platform)"
    checked: 2026-12-10
    expect: ["Deploy a model to Cloud TPU VMs"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A document understanding endpoint misses its latency target on general purpose machines. The ML engineer trials a larger machine and an accelerator configuration, comparing latency, replica needs and hourly cost. Finance asks why a pricier machine might be cheaper overall. The team also asks whether two small models can share a deployment shape instead of paying for two idle endpoints, and what co hosting changes about isolation and upgrades.
:::

## What you need to know

### Machine type as a unit cost decision

The configure compute guidance for inference makes the central point directly: larger machines cost more per hour, yet can lower overall cost because fewer replicas serve the same workload, which is especially evident for accelerators that cost more per hour while providing lower latency. Unit cost per thousand predictions at the latency target is therefore the comparison metric, not the hourly rate. Trial each candidate shape at production shaped load, record latency percentiles and the replica count that held the target, then compute unit cost.

Accelerators only pay where the model uses them well. A tabular model with small matrix operations may gain little from a GPU attached to each replica while paying the accelerator premium on every replica hour. A vision or language model may gain an order of magnitude. Trial evidence decides. TPU machine types serve specific supported inference shapes where built in accelerators replace separate accelerator specification, following the TPU deployment documentation. Match the shape family to the framework path the model actually uses.

### Replica arithmetic and headroom

Replica count, machine size and per request service time combine into peak capacity. Size for the latency knee with headroom for growth and replica warmup, then verify by load test. Undersizing produces queueing that no autoscaling target can hide. Oversizing wastes quota and budget that other models need. Record the assumed service time and peak request rate in the deployment ticket so the next capacity review starts from stated assumptions rather than from folklore about the endpoint being fast enough.

Headroom policy deserves an explicit number. Teams often run endpoints hot to save cost, then discover that a single replica loss during peak breaches the latency target. A stated headroom rule, such as holding utilisation below a chosen ceiling at forecast peak, turns that discovery into a planned purchase. Revisit the rule when traffic forecasts change. Capacity arithmetic is boring and decisive, which is why the exam returns to it across the serving domain.

### Sharing resources across deployments

Model co hosting or shared deployment resources let multiple deployed models draw on a pooled resource shape instead of each paying for dedicated idle replicas. The platform documentation for sharing resources across deployments expresses the pool with its own dedicated resources, machine specification and replica bounds, and models deploy against the pool. Pooling fits families of small models with complementary traffic patterns, where the sum of peaks is steadier than each peak alone. It reduces idle waste and simplifies capacity accounting for a model fleet.

Sharing trades isolation. Models in a shared pool compete for the same capacity, so one model surge can starve its neighbours unless pool sizing includes combined peak scenarios. Upgrades and rollbacks also interact: changing the pool shape touches every tenant model. Keep pool membership deliberate, document the combined peak assumption, and load test the pool with simultaneous tenant surges. The exam presents co hosting as the answer when many small endpoints waste capacity, and dedicated resources as the answer when isolation or predictable neighbours matter more.

## How it works in practice

The team trials two shapes against the same load harness. The snippet records the comparison fields the lead requires before approving a more expensive machine type.

```python
trials = [
    {"shape": "n1-standard-4", "replicas": 8,
     "p95_ms": 410, "cost_per_1k": 0.90},
    {"shape": "accelerator-shape", "replicas": 3,
     "p95_ms": 180, "cost_per_1k": 0.70},
]
for trial in trials:
    meets = trial["p95_ms"] <= 250
    print(trial["shape"], "meets latency:", meets,
          "cost per 1k:", trial["cost_per_1k"])
```

The accelerator shape carries a higher hourly rate in the trial notes, yet three replicas hold the latency target while the general shape needs eight and still misses it. Unit cost per thousand predictions therefore favours the pricier machine, which is the documented trade off in action. Record the harness traffic shape, payloads and percentile method beside the trial, because a p95 from one harness cannot be compared with a p50 from another. Approve the shape whose unit cost wins at the latency target with headroom, and revisit when traffic forecasts move the replica arithmetic.

Co hosting decisions need neighbour analysis because pooled capacity couples otherwise independent models. The team lists each model traffic pattern by hour, marks correlated peaks such as end of month processing that strikes every tenant together, and sizes the pool for the combined scenario rather than the sum of averages. A load test then surges all tenants simultaneously while measuring per model latency, proving isolation expectations or exposing starvation early. Upgrade choreography follows the same coupling logic: changing the pool shape touches every model, so pool changes schedule like shared infrastructure with rollback for the pool itself. Admission rules can reserve capacity slices per tenant inside the pool where the platform pattern supports them, preventing one model batch job from consuming interactive headroom. Cost allocation reports per model usage from pool telemetry, keeping finance conversations honest. Dedicated endpoints remain right where isolation, compliance boundaries or unpredictable neighbours dominate. The exam expects this conditional judgement. Pooling is an optimisation for fleets of small models with tested combined peaks, not a default answer to endpoint counts, and its evidence lives in simultaneous surge tests rather than in average utilisation charts.

### Comparison

| Shape choice | Cost logic | Watch point |
| --- | --- | --- |
| Larger general machine | Fewer replicas for same load | Memory and CPU fit per replica |
| Accelerator per replica | Higher rate, lower latency and replica count | Only pays where kernels use it |
| TPU machine type | Built in accelerator, no separate spec | Framework path must support it |
| Shared resource pool | Idle capacity pooled across models | Neighbour surges compete |
| Dedicated replicas per model | Predictable isolation | Idle waste across quiet models |

Inference compute is unit economics under a latency constraint. Fewer, faster replicas often beat many cheap ones, accelerators pay only where the model uses them, and pooling trades isolation for utilisation. Load evidence at the target latency decides between shapes.

### Incident review: resolve the competing explanations

Two candidate machine shapes meet the same request volume, but the larger shape has a higher hourly price and lower observed tail latency. Comparing hourly price alone favours the smaller option, while comparing only peak latency favours the larger one. The operational decision needs both service and cost evidence. Run representative traffic with identical model version, concurrency, request mix and warmup conditions. Capture throughput, p50 and tail latency, memory pressure, accelerator utilisation, failures and total serving cost over the same interval. A larger machine can reduce replica count or avoid queueing, but only if the workload uses its additional resources. An accelerator that sits idle is cost without value. Co-hosting may improve utilisation, yet it couples failure and resource contention between deployments. Evaluate each service’s peak and isolation needs before sharing. Leave headroom for burst traffic and model loading; a shape that barely passes steady state can fail during a refresh. Choose the configuration that meets the latency objective with acceptable cost and a documented margin, then validate after deployment using version-labelled metrics.

:::predict The larger shape costs more per hour but halves tail latency in a test. What must be compared before choosing it?
Compare total cost at the required throughput alongside tail latency, utilisation, failures and headroom on matched workloads. The hourly rate alone misses replica efficiency, while latency alone ignores whether the gain is worth its cost.
:::

:::warning Common pitfalls
- Comparing hourly machine rates instead of cost per prediction.
- Attaching accelerators to models whose kernels cannot use them.
- Sizing replicas with no stated headroom rule.
- Pooling models without a combined peak load test.
- Comparing latency percentiles measured by different harnesses.
:::

:::exam-lens Exam focus
- Compute unit cost at the latency target per shape.
- Use accelerators where trial evidence shows gains.
- State peak capacity and headroom assumptions.
- Pool small models only with combined peak testing.
- Prefer dedicated resources where isolation matters.
:::

## Summary

- Larger machines can lower total serving cost.
- Unit cost at target latency decides shapes.
- Accelerator value is workload specific.
- Headroom policy protects peak behaviour.
- Co hosting trades isolation for utilisation.
