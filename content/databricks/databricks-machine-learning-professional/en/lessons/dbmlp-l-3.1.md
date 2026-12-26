---
id: dbmlp-l-3.1
exam: databricks-machine-learning-professional
exam_version: Exam published September 30, 2025; guide updated September 30, 2025
objective_ids: [dbmlp-3.1]
lang: en
title: Roll out model versions with controlled traffic
summary: Compare blue-green replacement with canary traffic and use served entities to reduce risk during a Model Serving rollout.
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/machine-learning/model-serving/serve-multiple-models-to-serving-endpoint
    title: Serve multiple models to a model serving endpoint
    checked: '2026-12-19'
    expect: ["gradually roll out a new model version", "traffic split"]
  - url: https://docs.databricks.com/aws/en/machine-learning/model-serving/glossary
    title: Model Serving overview
    checked: '2026-12-19'
    expect: ["Served entity", "percentage of traffic"]
  - url: https://www.databricks.com/blog/2021/09/01/infrastructure-design-for-real-time-machine-learning-inference.html
    title: Infrastructure design for real-time machine learning inference
    checked: '2026-12-19'
    expect: ["Blue-green architecture", "switch the Lambda"]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Scenario
A payments company has a high-traffic fraud endpoint. A newly trained model is ready, but a full cutover could decline legitimate transactions if the new version has a defect. The serving team needs a rollout that keeps the current model available, increases exposure only after checks pass, and makes rollback a controlled configuration change.
:::

## What you need to know

### Blue-green replaces one complete path with another

A blue-green deployment maintains two production-capable paths. One version currently receives live traffic while a second path is prepared and validated. After the second path is ready, the routing layer switches traffic to it. The prior path remains available as a rollback target until the new path is accepted. For ML systems, the two paths may need compatible feature sources and preprocessing as well as model versions. Switching only the model while leaving an incompatible feature representation behind can produce incorrect predictions.

Blue-green can make cutover and rollback straightforward because traffic is directed to one path at a time. It may require duplicate serving capacity and careful synchronization of data or feature stores. The approach gives little gradual exposure if the switch is all at once. A team should test the new environment before routing production requests and define how quickly it can switch back.

### Canary exposes a candidate to a small share first

A canary rollout sends a small fraction of requests to a new version while most requests continue to use the current version. The team monitors candidate errors, latency, and model outcomes, then increases traffic in steps if evidence remains acceptable. If the candidate behaves poorly, traffic can be returned to the current version.

Databricks Model Serving can place multiple served entities on an endpoint and configure the percentage of incoming traffic routed to each. A served entity identifies a model or version and its compute configuration. Traffic splits are supported for custom models. The percentages must include all served entities and form a valid routing configuration. The team should verify endpoint readiness before increasing the new model's share.

Canary rollout supports gradual exposure and comparison using real traffic. It requires enough traffic and a reliable way to evaluate both versions. If labels arrive weeks later, immediate performance comparison may not be possible. Monitor endpoint health and prediction behavior while waiting for outcomes, but do not claim that unlabeled traffic proves model quality. Keep a minimum sample requirement for each step.

### Choose the strategy from risk and system shape

Blue-green suits a release where a second complete environment can be prepared and a controlled switch is practical. It is useful when the team needs a fast route back to a known configuration. The cost is keeping duplicate capacity and data paths ready. Canary suits a service where traffic can be split and the team wants evidence from progressive exposure. It requires careful metric attribution and sufficient traffic to assess the candidate.

These patterns can be combined. A team might prepare a blue environment, validate it with a canary share, then route all traffic to it after acceptance. They solve different parts of the rollout. Blue-green describes parallel environments and a cutover; canary describes staged exposure to a candidate. Select the pattern that fits the endpoint, data contract, business impact, and rollback time.

Before a rollout, verify model signature and input data compatibility, the correct feature lookup configuration, serving dependencies, access controls, and a representative test request. During rollout, watch error rate, latency, request rate, resource use, and model quality when labels permit. Define stop conditions before increasing traffic. The release plan should state who can pause or reverse the rollout.

| Strategy | Traffic pattern | Main advantage | Main operational cost |
|---|---|---|---|
| Blue-green | Switch from one complete path to another | Fast cutover and rollback target | Duplicate capacity and synchronized dependencies |
| Canary | Increase the candidate's share in stages | Limits exposure while gathering live evidence | Requires traffic, version-aware metrics, and staged decisions |
| Immediate replacement | Route all traffic to the new version at once | Simple final configuration | Highest exposure if a defect appears |

### Understand endpoint update behavior

For a multi-entity endpoint, the traffic configuration maps routes to served entity names and percentages. When changing a split through the CLI or REST API, include the full endpoint configuration required by the update. A traffic-only update can fail or omit settings that must remain. Start from the current configuration, preserve the served entities and settings being kept, then modify the route percentages.

Keep the old entity present while it remains a rollback target. After the rollout is complete and the team no longer needs the old version at the endpoint, a final configuration can remove it. Directly querying an entity at zero traffic may have different startup behavior if it scales down. Understand that behavior before relying on zero traffic as an always-warm rollback path.

## How it works in practice

The payments team deploys version 18 as the current entity and version 19 as a candidate. It starts with 95 percent of requests routed to version 18 and 5 percent to version 19. It labels all inference rows with the served model version, then checks candidate latency, error rate, prediction distribution, and matured fraud outcomes. The team requires a minimum number of candidate requests and no breach of its predefined service or quality limits before moving to 25 percent and then 50 percent.

```json
{
  "served_entities": [
    {
      "name": "fraud-v18",
      "entity_name": "main.payments.fraud_model",
      "entity_version": "18",
      "workload_size": "Small",
      "scale_to_zero_enabled": true
    },
    {
      "name": "fraud-v19",
      "entity_name": "main.payments.fraud_model",
      "entity_version": "19",
      "workload_size": "Small",
      "scale_to_zero_enabled": true
    }
  ],
  "traffic_config": {
    "routes": [
      { "served_entity_name": "fraud-v18", "traffic_percentage": 95 },
      { "served_entity_name": "fraud-v19", "traffic_percentage": 5 }
    ]
  }
}
```

The configuration is an example of the shape, not a complete command. The team reads the current endpoint configuration before updating it and retains other required settings. If version 19 breaches the stop condition, it sets the old version to 100 percent and the candidate to zero. If evidence supports completion, it routes all traffic to version 19 and later removes version 18 from the endpoint under the release process.

For a blue-green design, the team would prepare a separate endpoint and its compatible feature path, validate it in the target environment, and change the application or gateway route at the agreed cutover. The prior endpoint remains available for rollback during the release window. The choice depends on whether the extra path and routing control are operationally justified.

:::predict A new version receives 5% of traffic. It recorded 12 failures in 600 requests. The prior version recorded 57 failures in 11,400 requests. Which version has the larger failure rate?
The new version fails on 2% of requests versus 0.5% for the prior version. Compare those rates with the agreed rollout limits before increasing traffic. The raw counts conceal the smaller exposure.
:::

:::warning Common pitfalls
- **Increasing traffic before the candidate is ready.** Verify the model, dependencies, endpoint state, and request contract first.
- **Comparing metrics without version attribution.** Tag inference records and dashboards with the served entity or model version.
- **Using a tiny traffic share without enough requests to evaluate it.** Define minimum samples and an observation period.
- **Using unlabeled predictions as proof of quality.** Treat distribution changes as early signals and wait for appropriate outcomes.
- **Updating only traffic routes and dropping endpoint settings.** Start from the current full configuration when using programmatic updates.
- **Removing the old version before rollback is no longer needed.** Keep the fallback available through the defined acceptance window.
:::

:::exam-lens Exam focus
- Compare blue-green cutover with a gradual canary rollout.
- Use multiple served entities and traffic percentages for a controlled Model Serving rollout.
- Identify when endpoint readiness, model quality, latency, and error signals should stop a rollout.
- Preserve the current model as a rollback path until candidate acceptance.
- Attribute inference and monitoring results to the correct served model version.
:::

## Summary

- Blue-green keeps two complete paths ready and switches routing between them.
- Canary increases the candidate's traffic share in measured stages.
- Model Serving supports traffic routing across served entities for custom models.
- A safe rollout needs readiness checks, version-aware metrics, stop conditions, and rollback.
- Statistical quality evidence may lag behind endpoint health signals when labels arrive later.
- Retain the prior version until the release no longer requires it as a fallback.
