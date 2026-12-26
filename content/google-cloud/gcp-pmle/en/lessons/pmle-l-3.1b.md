---
id: pmle-l-3.1b
exam: gcp-pmle
exam_version: "Professional Machine Learning Engineer exam guide with Gemini Enterprise Agent Platform"
objective_ids: [pmle-3.1]
lang: en
title: "Cost, complexity and latency trade offs in model design"
summary: "Unit cost at volume beats hourly price comparisons. Minimum replicas set a cost floor. Latency budgets come from the caller shape. Larger machines can lower cost per outcome. Complexity must buy measured quality."
origin: ai-draft
sources:
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/machine-learning/predictions/configure-compute
    title: "Configure compute resources for inference (Gemini platform)"
    checked: 2026-12-10
    expect: ["Configure compute resources for inference"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/machine-learning/predictions/autoscaling
    title: "Scale inference nodes by using autoscaling (Gemini platform)"
    checked: 2026-12-10
    expect: ["Scale inference nodes by using autoscaling"]
  - url: https://docs.cloud.google.com/bigquery/docs/best-practices-costs
    title: "Estimate and control costs in BigQuery (Google Cloud)"
    checked: 2026-12-10
    expect: ["Estimate and control costs"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A recommendation team proposes the largest model from a benchmark study. The finance lead asks what it costs per thousand recommendations at peak traffic, and product asks whether users will wait for its answers. The ML engineer builds a small cost and latency model: request volume, replica sizing, accelerator choice and batch versus online serving. The goal is a defensible configuration that meets the response deadline with margin, not the biggest model the team can describe.
:::


:::predict An online scoring service has a 150 ms response target, a sudden tenfold traffic peak, and features available from a low-latency store; offline batch output arrives after the decision is made, what serving shape and capacity evidence should the team validate?
Answer: Validate an online endpoint against peak request volume and the response target, including capacity and fallback behavior; a batch path cannot answer the interactive decision in time.
:::

## What you need to know

### Cost per prediction is the unit that matters

Model budgets become honest when expressed per prediction or per business outcome at expected volume. Endpoint cost scales with machine type, accelerator count and replica count over time, while API and foundation model cost scales with requests and token volume. Training cost scales with hardware hours and search breadth. Convert each candidate design into unit cost at forecast volume, including idle capacity, so finance compares like with like. A design that is cheap per hour and slow per request can cost more per outcome than a larger machine that finishes each request quickly.

Idle capacity is the quiet line item. Minimum replica counts, reserved training capacity and always on endpoints bill through quiet periods. Autoscaling reduces idle waste within the options the serving platform supports, but minimums still set a floor. State the floor cost beside the peak cost in every proposal. Exam options often hide the floor: a design with a low peak price and a high always on minimum loses to a leaner design at real traffic patterns.

### Latency budgets decide architecture

Online serving has a latency budget set by the caller: a checkout page, a control loop and a back office batch job tolerate very different waits. Larger models, longer contexts and CPU only inference can each break a tight budget. Accelerators and larger machines reduce latency while raising hourly cost, and the platform guidance notes that larger machines can lower overall cost when fewer replicas serve the same workload, particularly for accelerators. That sentence is the trade off in one line: hourly price is not unit cost, and unit cost is not latency. Evaluate all three.

Measure latency as a distribution under load, not as a single quiet period test. Queueing at peak traffic dominates tail latency for popular endpoints. Batch prediction removes the online latency constraint entirely by scoring stored data asynchronously, which suits backfills and daily scoring. Foundation model calls add network and generation time, so streaming responses improve perceived latency for interactive use. Choose the serving shape from the caller deadline first, then fit the model inside it.

### Complexity is a recurring cost

Custom architectures, bespoke feature pipelines and self managed serving bring recurring costs: upgrades, regressions, hiring and incident load. Managed training and serving reduce that burden at the price of less control. Complexity is justified when it buys measured quality the business values, for example a custom feature that lifts recall at the operating threshold. It is not justified by benchmark vanity. Price the complexity honestly by naming the owner and the maintenance tasks, such as retraining cadence and dependency updates.

The exam rewards the smaller design that meets the stated constraints. When two options pass quality and latency bars, pick the one with fewer moving parts and clearer operating ownership. Record the rejected larger option and the condition that would revive it, such as a quality gap appearing in production evaluation. That record prevents the next team from relitigating the decision without new evidence, and it frames complexity as a purchasable option rather than a default.

## How it works in practice

The engineer sketches the unit cost arithmetic in code so the team can change volume assumptions live. The numbers in the example are planning assumptions for the exercise, not published prices.

```python
# Planning assumptions for one candidate design
requests_per_peak_hour = 180000
replicas = 6
seconds_per_request = 0.05

capacity_per_replica_hour = 3600 / seconds_per_request
total_capacity = replicas * capacity_per_replica_hour
utilisation = requests_per_peak_hour / total_capacity
print(f"peak utilisation: {utilisation:.2f}")
print(f"headroom: {1 - utilisation:.2f}")
```

The arithmetic exposes the design question. At the assumed service time, six replicas run at a quarter of peak capacity, which suggests either fewer replicas or a smaller machine per replica, provided tail latency still passes under load. If utilisation approached the ceiling, the team would need more replicas, a faster machine type or a smaller model, each with a different cost shape. Run the same calculation for training hours and for foundation model token volume, then compare unit costs at the forecast monthly volume. The design conversation becomes numbers with assumptions attached, which is exactly the evidence a finance review needs.

A sensitivity pass protects the design from single point estimates. The engineer reruns the unit cost arithmetic at half and double the forecast volume, and at service times twenty percent slower than trial measurements. Designs that only work at the exact forecast are fragile, because traffic forecasts and measured service times both move. A shape with headroom at double volume may carry a higher hourly rate that finance accepts once the sensitivity table shows the alternative breaching latency at peak. Conversely, a design cheap at forecast volume and ruinous at double volume should trigger a scaling plan with trigger points, such as adding replicas at a stated traffic level or moving a workload to batch serving. Latency sensitivity matters equally: if p95 service time degrades under concurrent load, replica arithmetic based on quiet period timings understates capacity needs. Record the sensitivity assumptions beside the chosen configuration, then review them when traffic crosses the first trigger. This habit converts cost debates from competing point estimates into a shared map of where each design breaks, which is the information decision makers actually need.

### Comparison

| Lever | Cost effect | Latency effect |
| --- | --- | --- |
| Larger machine per replica | Higher hourly rate, fewer replicas needed | Lower latency per request |
| More replicas | Higher total hourly cost | Higher peak capacity, lower queueing |
| Accelerator per replica | Higher hourly rate | Faster suitable workloads |
| Batch instead of online | No always on endpoint for the job | No interactive deadline |
| Smaller model | Lower serving and training cost | Faster responses, quality risk |

No lever is free. The design task is to meet the latency budget at the lowest defensible unit cost and operating burden. Record utilisation assumptions beside the choice, because the same configuration stops being right when traffic grows into the headroom.

:::warning Common pitfalls
- Comparing hourly machine prices instead of cost per prediction at volume.
- Ignoring the always on minimum replica floor in total cost.
- Testing latency on an idle endpoint instead of under peak load.
- Adding model complexity without a measured quality need.
- Forgetting that batch serving removes the online latency constraint.
:::

:::exam-lens Exam focus
- Express design cost per prediction at forecast volume.
- Include minimum capacity floors in total cost.
- Budget latency from the caller deadline, then fit the model.
- Use larger machines or accelerators where unit cost falls.
- Prefer the simpler design that meets stated constraints.
:::

## Summary

- Unit cost at volume beats hourly price comparisons.
- Minimum replicas set a cost floor.
- Latency budgets come from the caller shape.
- Larger machines can lower cost per outcome.
- Complexity must buy measured quality.
